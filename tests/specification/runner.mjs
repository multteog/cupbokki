'use strict'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const commands = JSON.parse(readFileSync(new URL('./commands.json', import.meta.url), 'utf8'))
const references = new Map()
const instances = new Map()
const imports = Object.create(null)
const spectest = imports.spectest = {
  table: new WebAssembly.Table({element:'anyfunc', initial:10, maximum:20}),
  memory: new WebAssembly.Memory({initial:1, maximum:2})
}
for (const name of ['print','print_i32','print_i64','print_f32','print_f64','print_i32_f32','print_f64_f64'])
  spectest[name] = () => {}
for (const [value, initial] of Object.entries({i32:666,i64:666n,f32:666.6,f64:666.6}))
  spectest['global_'+value] = new WebAssembly.Global({value}, initial)

function integer(text) {
  return (text.startsWith('-') ? -1n : 1n) * BigInt(text.replace(/^[-+]/,'').replaceAll('_',''))
}

// Round an exact ratio once, including the subnormal range.
function floating(text, width) {
  const fraction = width === 32 ? 23n : 52n
  const bias = width === 32 ? 127n : 1023n
  const sign = text.startsWith('-') ? 1n << BigInt(width-1) : 0n
  const infinity = (2n*bias+1n) << fraction
  const magnitude = text.replace(/^[-+]/,'').replaceAll('_','')
  if (magnitude === 'inf') return sign | infinity
  if (magnitude.startsWith('nan')) {
    const payload = magnitude === 'nan' ? 1n << (fraction-1n) : BigInt(magnitude.slice(4))
    return sign | infinity | payload
  }
  const hexadecimal = magnitude.startsWith('0x')
  const [mantissa, exponent='0'] = magnitude.split(hexadecimal ? /[pP]/ : /[eE]/)
  const places = (mantissa.split('.')[1] || '').length
  const power = BigInt(exponent) - BigInt(places * (hexadecimal ? 4 : 1))
  let numerator = BigInt(mantissa.replace('.',''))
  if (!numerator) return sign
  const base = hexadecimal ? 2n : 10n
  if (power > 0n) numerator *= base ** power
  let denominator = power < 0n ? base ** -power : 1n
  let scale = BigInt(numerator.toString(2).length - denominator.toString(2).length)
  if (scale < 0n ? (numerator << -scale) < denominator : numerator < (denominator << scale)) scale--
  if (scale < 1n-bias) scale = 1n-bias
  if (scale > bias) return sign | infinity
  if (scale < fraction) numerator <<= fraction-scale
  else denominator <<= scale-fraction
  let rounded = numerator / denominator
  const twice = 2n * (numerator % denominator)
  if (twice > denominator || (twice === denominator && rounded % 2n)) rounded++
  return sign | (((scale+bias-1n) << fraction) + rounded)
}

function bits(kind, text, width) {
  return kind === 'f' ? floating(text,width) : BigInt.asUintN(width,integer(text))
}

function argument([type, literal, ...lanes]) {
  switch (type) {
    case 'ref.null': return [null]
    case 'ref.extern': {
      const key = integer(literal)
      if (!references.has(key)) references.set(key,{})
      return [references.get(key)]
    }
    case 'v128.const': {
      const width = parseInt(literal.slice(1))
      assert.equal(lanes.length*width,128)
      const value = lanes.reduceRight((result,lane) =>
        (result << BigInt(width)) | bits(literal[0],lane,width),0n)
      return [BigInt.asIntN(64,value), BigInt.asIntN(64,value >> 64n)]
    }
    default: {
      const width = parseInt(type.slice(1))
      const value = BigInt.asIntN(width,bits(type[0],literal,width))
      return [width === 32 ? Number(value) : value]
    }
  }
}

function matchesLane(value, kind, text, width) {
  if (text === 'nan:canonical' || text === 'nan:arithmetic') {
    const quiet = floating('nan',width)
    const magnitude = BigInt.asUintN(width-1,value)
    return text === 'nan:canonical' ? magnitude === quiet : (magnitude & quiet) === quiet
  }
  return bits(kind,text,width) === value
}

function matches(value, [type,literal,...lanes]) {
  if (type === 'either') return [literal,...lanes].some(choice => matches(value,choice))
  if (type === 'ref.func') return typeof value === 'function'
  if (type.startsWith('ref.')) return value === argument([type,literal])[0]
  if (type === 'v128.const') {
    const width = parseInt(literal.slice(1))
    return lanes.length*width === 128 && lanes.every((lane,index) =>
      matchesLane(BigInt.asUintN(width,value >> BigInt(width*index)),literal[0],lane,width))
  }
  const width = parseInt(type.slice(1))
  if (typeof value !== (width === 32 ? 'number' : 'bigint')) return false
  return matchesLane(BigInt.asUintN(width,BigInt(value)),type[0],literal,width)
}

function compile(encoded) {
  const bytes = Buffer.from(encoded,'base64')
  assert(WebAssembly.validate(bytes),'engine rejected module')
  return new WebAssembly.Module(bytes)
}

function invoke([operation,...terms]) {
  const name = terms[0].startsWith('$') && typeof terms[1] === 'string' ? terms.shift() : ''
  const field = terms.shift()
  const {instance,bridges} = instances.get(name)
  const target = instance.exports[field]
  if (operation === 'get') return [target.value]
  assert.equal(operation,'invoke')
  const parameters = terms.flatMap(argument)
  const bridge = bridges?.[field]
  if (bridge && Object.hasOwn(bridges,field)) {
    bridge.run ??= new WebAssembly.Instance(compile(bridge.Bytes),{host:{target}}).exports.run
    const output = [bridge.run(...parameters)].flat()
    return bridge.Results.map(type => {
      const low = output.shift()
      return type === 'v128' ? BigInt.asUintN(64,low) | (output.shift() << 64n) : low
    })
  }
  const output = target(...parameters)
  return output === undefined ? [] : [output].flat()
}

function execute({Kind,Name,Bytes,Original,Terms,Bridges}) {
  if (Original) compile(Original)
  if (Bytes) {
    const compiled = compile(Bytes)
    const instantiate = () => new WebAssembly.Instance(compiled,imports)
    if (Kind === 'assert_unlinkable') return assert.throws(instantiate,WebAssembly.LinkError)
    if (Kind === 'assert_trap') return assert.throws(instantiate,WebAssembly.RuntimeError)
    const entry = {instance:instantiate(),bridges:Bridges}
    instances.set('',entry)
    if (Name) instances.set(Name,entry)
    return
  }
  if (!Terms) return
  const [,action,...expected] = Terms
  switch (Kind) {
    case 'register': imports[action] = instances.get(expected[0] || '').instance.exports; break
    case 'invoke': invoke(Terms); break
    case 'assert_trap': assert.throws(() => invoke(action), WebAssembly.RuntimeError); break
    case 'assert_exhaustion': assert.throws(() => invoke(action), RangeError); break
    case 'assert_return': {
      const results = invoke(action)
      assert.equal(results.length,expected.length)
      expected.forEach((term,index) => assert(matches(results[index],term),
        'received '+String(results[index])+' for '+JSON.stringify(term)))
      break
    }
    default: throw Error('unknown command '+Kind)
  }
}

const failures = {}
commands.forEach((command,index) => {
  try { execute(command) }
  catch (failure) { failures[index] = String(failure).replaceAll('\n',' ') }
})
console.log(JSON.stringify(failures))

