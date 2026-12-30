import { lightingScene } from '../../../engine/lighting/scene.js';
import { solve } from './kernel.js';

export const sceneDefinition = lightingScene('probe-gi', 'Voxel probes · Directional light', solve);
