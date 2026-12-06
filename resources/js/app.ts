import { Application } from '@hotwired/stimulus';
import htmx from 'htmx.org';

import OverlayController from './controllers/overlay';
import OverlayTriggerClickController from './controllers/overlay-trigger-click';
import OverlayTriggerLongPressController from './controllers/overlay-trigger-long-press';
import SearchFormController from './controllers/search-form';
import TooltipController from './controllers/tooltip';

declare global {
    interface Window {
        htmx: typeof htmx;
    }
}

// A form failing validation comes back as a 422 with its errors, to swap in place (the docs' views guide).
htmx.config.responseHandling.unshift({ code: '422', swap: true });
// A page missing from htmx's history cache is reloaded whole: the handlers answer HX-Request with a fragment.
htmx.config.historyRestoreAsHxRequest = false;

document.addEventListener('htmx:configRequest', (event) => {
    const token = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content;
    if (token) {
        (event as CustomEvent<{ headers: Record<string, string> }>).detail.headers['X-CSRF-TOKEN'] = token;
    }
});

window.htmx = htmx;

const app = Application.start();
app.register('overlay', OverlayController);
app.register('overlay-trigger-click', OverlayTriggerClickController);
app.register('overlay-trigger-long-press', OverlayTriggerLongPressController);
app.register('search-form', SearchFormController);
app.register('tooltip', TooltipController);
