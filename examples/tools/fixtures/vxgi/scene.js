import { lightingScene } from '../../../engine/lighting/scene.js';
import { solve } from './kernel.js';

export const sceneDefinition = lightingScene('vxgi', 'VXGI · Voxel cones', solve);
