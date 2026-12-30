// Keep standalone URLs and benchmark variants while sharing one gallery entry.
export const groups = [
  { title: 'Crowd movement', names: ['example-crowd-2d', 'example-crowd-3d'], labels: ['2D', '3D'] },
  { title: 'Pathfinding', names: ['example-pathfinding-2d', 'example-pathfinding-3d'], labels: ['2D', '3D'] },
  { title: 'Rigid bodies', names: ['example-physics-2d', 'example-physics-3d'], labels: ['2D', '3D'] },
  { title: 'Ray casting', names: ['example-raycasting-2d', 'example-raycasting-3d'], labels: ['2D', '3D'] },
  { title: 'Starter scenes', names: ['example-template', 'example-template-3d'], labels: ['2D', '3D'] },
  {
    title: 'Light transport',
    names: ['example-raytracing', 'example-pathtracing'],
    labels: ['Ray tracing', 'Path tracing'],
  },
  {
    title: 'Voxel global illumination',
    names: ['example-vxgi', 'example-svogi', 'example-sdfgi', 'example-probe-gi'],
    labels: ['VXGI', 'SVOGI', 'SDFGI', 'Probes'],
  },
];
export const groupFor = (name) => groups.find((group) => group.names.includes(name));
