(module
  (type (;0;) (func (param i32 i32) (result i32)))
  (type (;1;) (func (param i32 i32 i32) (result i32)))
  (type (;2;) (func))
  (type (;3;) (func (param i64) (result i64)))
  (type (;4;) (func (param i64)))
  (type (;5;) (func (result i64)))
  (type (;6;) (func (result f64)))
  (type (;7;) (func (param i32) (result i32)))
  (type (;8;) (func (param i32 i32)))
  (type (;9;) (func (param i32 i32) (result i64)))
  (type (;10;) (func (result i32)))
  (func $fnv1a (;0;) (type 0) (param $data.address i32) (param $data.length i32) (result i32)
    (local $hash i32)
    (local $index i32)
    i32.const -2128831035
    local.set $hash
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $data.length
        i32.ge_u
        br_if 1
        local.get $hash
        local.get $index
        local.get $data.address
        i32.add
        i32.load8_u
        i32.xor
        i32.const 16777619
        i32.mul
        local.set $hash
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $hash
  )
  (func $murmur3 (;1;) (type 1) (param $data.address i32) (param $data.length i32) (param $seed i32) (result i32)
    (local $hash i32)
    (local $index i32)
    (local $k i32)
    (local i32)
    (local $k1 i32)
    (local $remaining i32)
    local.get $seed
    local.set $hash
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        i32.const 4
        i32.add
        local.get $data.length
        i32.gt_u
        br_if 1
        local.get $data.address
        local.get $index
        i32.add
        i32.load
        local.set $k
        local.get $hash
        local.get $k
        local.set 6
        local.get 6
        i32.const -862048943
        i32.mul
        local.set 6
        local.get 6
        i32.const 15
        i32.rotl
        local.set 6
        local.get 6
        i32.const 461845907
        i32.mul
        local.set 6
        local.get 6
        i32.xor
        local.set $hash
        local.get $hash
        i32.const 13
        i32.rotl
        local.set $hash
        local.get $hash
        i32.const 5
        i32.mul
        i32.const -430675100
        i32.add
        local.set $hash
        local.get $index
        i32.const 4
        i32.add
        local.set $index
        br 0
      end
    end
    i32.const 0
    local.set $k1
    local.get $data.length
    local.get $index
    i32.sub
    local.set $remaining
    local.get $remaining
    i32.const 3
    i32.eq
    if
      local.get $k1
      local.get $index
      i32.const 2
      i32.add
      local.get $data.address
      i32.add
      i32.load8_u
      i32.const 16
      i32.shl
      i32.xor
      local.set $k1
    end
    local.get $remaining
    i32.const 2
    i32.ge_u
    if
      local.get $k1
      local.get $index
      i32.const 1
      i32.add
      local.get $data.address
      i32.add
      i32.load8_u
      i32.const 8
      i32.shl
      i32.xor
      local.set $k1
    end
    local.get $remaining
    i32.const 1
    i32.ge_u
    if
      local.get $k1
      local.get $index
      local.get $data.address
      i32.add
      i32.load8_u
      i32.xor
      local.set $k1
      local.get $hash
      local.get $k1
      local.set 6
      local.get 6
      i32.const -862048943
      i32.mul
      local.set 6
      local.get 6
      i32.const 15
      i32.rotl
      local.set 6
      local.get 6
      i32.const 461845907
      i32.mul
      local.set 6
      local.get 6
      i32.xor
      local.set $hash
    end
    local.get $hash
    local.get $data.length
    i32.xor
    local.set $hash
    local.get $hash
    local.get $hash
    i32.const 16
    i32.shr_u
    i32.xor
    local.set $hash
    local.get $hash
    i32.const -2048144789
    i32.mul
    local.set $hash
    local.get $hash
    local.get $hash
    i32.const 13
    i32.shr_u
    i32.xor
    local.set $hash
    local.get $hash
    i32.const -1028477387
    i32.mul
    local.set $hash
    local.get $hash
    local.get $hash
    i32.const 16
    i32.shr_u
    i32.xor
    local.set $hash
    local.get $hash
  )
  (func $buildCrc (;2;) (type 2)
    (local $n i32)
    (local $c i32)
    (local $k i32)
    i32.const 0
    local.set $n
    block
      loop
        local.get $n
        i32.const 256
        i32.ge_u
        br_if 1
        local.get $n
        local.set $c
        i32.const 0
        local.set $k
        block
          loop
            local.get $k
            i32.const 8
            i32.ge_u
            br_if 1
            local.get $c
            i32.const 1
            i32.and
            if
              i32.const -306674912
              local.get $c
              i32.const 1
              i32.shr_u
              i32.xor
              local.set $c
            else
              local.get $c
              i32.const 1
              i32.shr_u
              local.set $c
            end
            local.get $k
            i32.const 1
            i32.add
            local.set $k
            br 0
          end
        end
        local.get $n
        i32.const 2
        i32.shl
        local.get $c
        i32.store offset=65552
        local.get $n
        i32.const 1
        i32.add
        local.set $n
        br 0
      end
    end
    i32.const 1
    global.set $crcReady
  )
  (func $crc32 (;3;) (type 0) (param $data.address i32) (param $data.length i32) (result i32)
    (local $crc i32)
    (local $index i32)
    global.get $crcReady
    i32.eqz
    if
      call $buildCrc
    end
    i32.const -1
    local.set $crc
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $data.length
        i32.ge_u
        br_if 1
        local.get $crc
        local.get $index
        local.get $data.address
        i32.add
        i32.load8_u
        i32.xor
        i32.const 255
        i32.and
        i32.const 2
        i32.shl
        i32.load offset=65552
        local.get $crc
        i32.const 8
        i32.shr_u
        i32.xor
        local.set $crc
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $crc
    i32.const -1
    i32.xor
  )
  (func $splitmix (;4;) (type 3) (param $x i64) (result i64)
    local.get $x
    i64.const -7046029254386353131
    i64.add
    local.set $x
    local.get $x
    local.get $x
    i64.const 30
    i64.shr_u
    i64.xor
    i64.const -4658895280553007687
    i64.mul
    local.set $x
    local.get $x
    local.get $x
    i64.const 27
    i64.shr_u
    i64.xor
    i64.const -7723592293110705685
    i64.mul
    local.set $x
    local.get $x
    local.get $x
    i64.const 31
    i64.shr_u
    i64.xor
  )
  (func $seedRandom (;5;) (type 4) (param $seed i64)
    i32.const 65536
    local.get $seed
    call $splitmix
    i64.store
    i32.const 65544
    i32.const 65536
    i64.load
    call $splitmix
    i64.store
  )
  (func $nextRandom (;6;) (type 5) (result i64)
    (local $s0 i64)
    (local $s1 i64)
    (local $result i64)
    i32.const 65536
    i64.load
    local.set $s0
    i32.const 65544
    i64.load
    local.set $s1
    local.get $s0
    local.get $s1
    i64.add
    i64.const 17
    i64.rotl
    local.get $s0
    i64.add
    local.set $result
    local.get $s1
    local.get $s0
    i64.xor
    local.set $s1
    i32.const 65536
    local.get $s0
    i64.const 49
    i64.rotl
    local.get $s1
    i64.xor
    local.get $s1
    i64.const 21
    i64.shl
    i64.xor
    i64.store
    i32.const 65544
    local.get $s1
    i64.const 28
    i64.rotl
    i64.store
    local.get $result
  )
  (func $nextUnit (;7;) (type 6) (result f64)
    call $nextRandom
    i64.const 11
    i64.shr_u
    f64.convert_i64_u
    f64.const 1.1102230246251565e-16
    f64.mul
  )
  (func $nextBelow (;8;) (type 7) (param $limit i32) (result i32)
    (local $product i64)
    local.get $limit
    i32.eqz
    if
      i32.const 0
      return
    end
    call $nextRandom
    i64.const 32
    i64.shr_u
    local.get $limit
    i64.extend_i32_u
    i64.mul
    local.set $product
    local.get $product
    i64.const 32
    i64.shr_u
    i32.wrap_i64
  )
  (func $shuffle (;9;) (type 8) (param $items.address i32) (param $items.length i32)
    (local $index i32)
    (local $other i32)
    (local i64)
    (local $held i32)
    local.get $items.length
    local.set $index
    block
      loop
        local.get $index
        i32.const 1
        i32.le_u
        br_if 1
        block (result i32)
          local.get $index
          i32.eqz
          if
            i32.const 0
            br 1
          end
          call $nextRandom
          i64.const 32
          i64.shr_u
          local.get $index
          i64.extend_i32_u
          i64.mul
          local.set 4
          local.get 4
          i64.const 32
          i64.shr_u
          i32.wrap_i64
        end
        local.set $other
        local.get $index
        i32.const 1
        i32.sub
        local.set $index
        local.get $index
        i32.const 2
        i32.shl
        local.get $items.address
        i32.add
        i32.load
        local.set $held
        local.get $index
        i32.const 2
        i32.shl
        local.get $items.address
        i32.add
        local.get $other
        i32.const 2
        i32.shl
        local.get $items.address
        i32.add
        i32.load
        i32.store
        local.get $other
        i32.const 2
        i32.shl
        local.get $items.address
        i32.add
        local.get $held
        i32.store
        br 0
      end
    end
  )
  (func $hash64 (;10;) (type 9) (param $data.address i32) (param $data.length i32) (result i64)
    (local $hash i64)
    (local $index i32)
    i64.const -3750763034362895579
    local.set $hash
    i32.const 0
    local.set $index
    block
      loop
        local.get $index
        local.get $data.length
        i32.ge_u
        br_if 1
        local.get $hash
        local.get $index
        local.get $data.address
        i32.add
        i32.load8_u
        i64.extend_i32_u
        i64.xor
        local.set $hash
        local.get $hash
        i64.const 1099511628211
        i64.mul
        local.set $hash
        local.get $index
        i32.const 1
        i32.add
        local.set $index
        br 0
      end
    end
    local.get $hash
    call $splitmix
  )
  (func $buffer (;11;) (type 10) (result i32)
    i32.const 66576
  )
  (memory $memory (;0;) 2)
  (global $crcReady (;0;) (mut i32) (i32.const 0))
  (export "memory" (memory $memory))
  (export "fnv1a" (func $fnv1a))
  (export "murmur3" (func $murmur3))
  (export "crc32" (func $crc32))
  (export "seedRandom" (func $seedRandom))
  (export "nextRandom" (func $nextRandom))
  (export "nextUnit" (func $nextUnit))
  (export "nextBelow" (func $nextBelow))
  (export "shuffle" (func $shuffle))
  (export "hash64" (func $hash64))
  (export "buffer" (func $buffer))
  (data (;0;) (i32.const 65536) "\15|J\7f\b9y7\9e\b9\e5\e4\1cmGX\bf")
)
