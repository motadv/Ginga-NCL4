import { boot } from './boot.js';
import { installDebugPanels } from './debug-ui.js';

boot({ installPanels: installDebugPanels });
