import { lightingScene } from '../engine/lighting/scene.js';
import { solve } from './kernel.js';

export const sceneDefinition = lightingScene('sdfgi', 'SDFGI · Distance field', solve);
