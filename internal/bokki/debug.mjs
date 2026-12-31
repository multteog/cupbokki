const debugHooks = ((map) => ({
  async verify(source) {
    if (source instanceof WebAssembly.Module) throw new TypeError("Debug builds require Wasm bytes or a URL");
    if (!globalThis.crypto?.subtle) throw new Error("Debug builds require Web Crypto (HTTPS or localhost)");
    const hash = new Uint8Array(await crypto.subtle.digest("SHA-256", source));
    if (Array.from(hash, b => b.toString(16).padStart(2, "0")).join("") !== map.sha256)
      throw new Error("The Wasm binary does not match its debug map");
  },
  annotate(error) {
    if (!(error instanceof WebAssembly.RuntimeError) || !Object.isExtensible(error)) return;
    const frame = /wasm-function\[(\d+)\]:0x([0-9a-f]+)/i.exec(error.stack ?? "");
    if (!frame) return;
    const offset = parseInt(frame[2], 16);
    const fn = map.functions?.find(f => f.index === Number(frame[1]));
    if (!fn || offset >= fn.end) return;
    const entry = fn.entries?.findLast(e => e.offset <= offset);
    if (!entry) return;
    error.bokki = {...entry, offset, file: fn.file, function: fn.name};
    error.message += " at " + fn.file + ":" + entry.line + ":" + entry.column +
      " (" + fn.name + (entry.trap ? ", " + entry.trap : "") + ")";
  }
}))(/*SOURCE_MAP*/);
