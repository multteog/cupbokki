import { lightingScene } from '../../../engine/lighting/scene.js';
import { solve } from './kernel.js';

export const sceneDefinition = lightingScene('svogi', 'SVOGI · Sparse octree', solve);
