// mesh_transfer.js: copies a NavigationMesh built in JavaScript into the memory of a WebAssembly scene.
//
// The scene exports reserveMesh(polygonCount, linkCount, cornerCount, locatorColumns, locatorRows, locatorEntryCount,
// inverseCellSize), which allocates the arrays (navigation_mesh.bokki, reserve) and names them with registerBuffers,
// and bufferAddress(identifier).

export const MESH_ARRAY_NAMES = [
  'polygonFirstLink', 'linkTargets', 'linkPortals', 'polygonFirstCorner', 'polygonCorners', 'polygonPlanes',
  'polygonComponents', 'locatorFirst', 'locatorPolygons',
];

/**
 * @param {import('../core/wasm_loader.js').WasmModule} module
 * @param {any} mesh a NavigationMesh
 * @param {number} firstIdentifier the arena identifier of the first mesh array
 */
export function copyMeshIntoModule(module, mesh, firstIdentifier) {
  const { exports } = module;
  exports.reserveMesh(mesh.polygonCount, mesh.linkCount, mesh.cornerCount, mesh.locatorColumns, mesh.locatorRows,
    mesh.locatorPolygons.length, mesh.locatorInverseCellSize);
  MESH_ARRAY_NAMES.forEach((name, index) => {
    module.write(mesh[name], exports.bufferAddress(firstIdentifier + index));
  });
}
