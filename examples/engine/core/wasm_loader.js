// wasm_loader.js: fetches and instantiates one WebAssembly module made by cupbokki,
// supplies the host imports, and hands out typed-array views onto its linear memory
// that survive memory growth. Works in the browser and in Node (no DOM use).

const PAGE_BYTES = 65536;

/**
 * Builds the default host import object. A bokki scene that wants them declares
 *
 *     import environment "env" {
 *         void log(u8[] message);
 *         void logNumber(f64 value);
 *         f64 now();
 *     }
 *
 * Imports a scene does not declare are simply ignored by the engine.
 *
 * @param {() => WebAssembly.Memory} getMemory returns the module's memory once it exists
 * @param {(text: string) => void} [write] where log lines go; default console.log
 * @returns {{ env: Record<string, Function> }}
 */
export function createHostImports(getMemory, write = (text) => console.log(text)) {
  const decoder = new TextDecoder();
  return {
    env: {
      log(address, length) {
        const bytes = new Uint8Array(getMemory().buffer, address >>> 0, length >>> 0);
        // TextDecoder refuses views on shared or growable buffers in some engines: copy first.
        write(decoder.decode(bytes.slice()));
      },
      logNumber(value) {
        write(String(value));
      },
      now() {
        return performance.now();
      },
    },
  };
}

/**
 * Reads the bytes of a module. A URL (or string) is fetched; bytes are used as they are.
 *
 * @param {string | URL | ArrayBuffer | Uint8Array} source
 * @returns {Promise<ArrayBuffer | Uint8Array>}
 */
async function readModuleBytes(source) {
  if (source instanceof ArrayBuffer || ArrayBuffer.isView(source)) {
    return source;
  }
  const response = await fetch(source, { cache: 'no-store' });
  if (!response.ok) {
    throw new Error(`cannot load ${source}: HTTP ${response.status}. Run "node examples/tools/build.js" first.`);
  }
  return response.arrayBuffer();
}

/**
 * A loaded WebAssembly module with helpers for its linear memory.
 */
export class WasmModule {
  /**
   * @param {WebAssembly.Instance} instance
   */
  constructor(instance) {
    /** @type {WebAssembly.Instance} */
    this.instance = instance;
    /** @type {Record<string, any>} every export of the module; functions are called directly */
    this.exports = instance.exports;
    /** @type {WebAssembly.Memory} cupbokki always exports the memory under this name */
    this.memory = instance.exports.memory;
    this.encoder = new TextEncoder();
    this.decoder = new TextDecoder();
  }

  /**
   * Creates a view onto linear memory. The view dies when the memory grows;
   * long-lived views belong in a {@link MemoryViewSet}.
   *
   * @template {Int8Array|Uint8Array|Int16Array|Uint16Array|Int32Array|Uint32Array|Float32Array|Float64Array} T
   * @param {{ new(buffer: ArrayBuffer, byteOffset: number, length: number): T }} ArrayType
   * @param {number} address byte address; i32 results of exports may be negative and are fixed here
   * @param {number} length element count
   * @returns {T}
   */
  view(ArrayType, address, length) {
    return new ArrayType(this.memory.buffer, address >>> 0, length);
  }

  /**
   * Copies a typed array into linear memory at an address the module owns.
   *
   * @param {ArrayBufferView} source
   * @param {number} address
   */
  write(source, address) {
    const bytes = new Uint8Array(source.buffer, source.byteOffset, source.byteLength);
    new Uint8Array(this.memory.buffer, address >>> 0, bytes.length).set(bytes);
  }

  /**
   * Encodes a string as UTF-8 into linear memory. bokki strings are (address, length)
   * pairs without a terminating zero, so pass both numbers to the export.
   *
   * @param {string} text
   * @param {number} address where to write; the module must own at least capacity bytes there
   * @param {number} capacity
   * @returns {number} the byte length written
   */
  writeString(text, address, capacity) {
    const target = new Uint8Array(this.memory.buffer, address >>> 0, capacity);
    const { read, written } = this.encoder.encodeInto(text, target);
    if (read < text.length) {
      throw new Error(`string of ${text.length} characters does not fit into ${capacity} bytes`);
    }
    return written;
  }

  /**
   * Decodes a UTF-8 string from linear memory.
   *
   * @param {number} address
   * @param {number} length byte length
   * @returns {string}
   */
  readString(address, length) {
    return this.decoder.decode(new Uint8Array(this.memory.buffer, address >>> 0, length >>> 0).slice());
  }

  /**
   * @returns {number} current size of the linear memory in bytes
   */
  memoryBytes() {
    return this.memory.buffer.byteLength;
  }
}

/**
 * Named typed-array views onto a module's memory that are re-created when
 * `memory.buffer` changes (memory.grow detaches the old ArrayBuffer) or when
 * {@link MemoryViewSet#invalidate} is called (after the module re-allocated).
 * Reading a view costs one identity comparison, so renderers may read every frame.
 */
export class MemoryViewSet {
  /**
   * @param {WasmModule} module
   */
  constructor(module) {
    this.module = module;
    /** @type {Map<string, { ArrayType: any, address: () => number, length: () => number }>} */
    this.definitions = new Map();
    /** @type {Map<string, ArrayBufferView>} */
    this.views = new Map();
    this.buffer = null;
  }

  /**
   * Declares a view. Address and length are asked again whenever views are re-created.
   *
   * @param {string} name
   * @param {any} ArrayType typed-array constructor
   * @param {() => number} address byte address in linear memory
   * @param {() => number} length element count (the capacity, not the live count)
   */
  define(name, ArrayType, address, length) {
    this.definitions.set(name, { ArrayType, address, length });
    this.views.delete(name);
  }

  /**
   * Forgets every view; the next read asks the module for addresses and lengths again.
   */
  invalidate() {
    this.views.clear();
  }

  /**
   * @param {string} name
   * @returns {any} the current view; never keep it across a call into the module
   */
  get(name) {
    const currentBuffer = this.module.memory.buffer;
    if (currentBuffer !== this.buffer) {
      this.buffer = currentBuffer;
      this.views.clear();
    }
    let view = this.views.get(name);
    if (view === undefined) {
      const definition = this.definitions.get(name);
      if (definition === undefined) {
        throw new Error(`no memory view named "${name}"`);
      }
      view = this.module.view(definition.ArrayType, definition.address(), definition.length());
      this.views.set(name, view);
    }
    return view;
  }
}

/**
 * Fetches (or takes) the bytes of a .wasm file and instantiates it.
 *
 * @param {string | URL | ArrayBuffer | Uint8Array} source URL in the browser, bytes in Node
 * @param {Record<string, Record<string, Function>>} [extraImports] merged over the default "env" imports
 * @returns {Promise<WasmModule>}
 */
export async function loadWasmModule(source, extraImports = {}) {
  let memory = null;
  const imports = createHostImports(() => memory);
  for (const [moduleName, fields] of Object.entries(extraImports)) {
    imports[moduleName] = { ...(imports[moduleName] ?? {}), ...fields };
  }
  const bytes = await readModuleBytes(source);
  const { instance } = await WebAssembly.instantiate(bytes, imports);
  if (!(instance.exports.memory instanceof WebAssembly.Memory)) {
    throw new Error('the module does not export "memory"');
  }
  memory = instance.exports.memory;
  return new WasmModule(instance);
}

export { PAGE_BYTES };
