import { show } from '../engine/lab/display.js';
import { roomView } from '../engine/lighting/view.js';
import { sceneDefinition } from './scene.js';

show(sceneDefinition, import.meta.url, roomView);
