import { Application } from '@hotwired/stimulus';

import OverlayController from './controllers/overlay';
import OverlayTriggerClickController from './controllers/overlay-trigger-click';

const app = Application.start();
app.register('overlay', OverlayController);
app.register('overlay-trigger-click', OverlayTriggerClickController);
