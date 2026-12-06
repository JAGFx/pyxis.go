import { type ActionEvent, Controller } from '@hotwired/stimulus';

export default class OverlayTriggerClickController extends Controller {
    triggerOpen(event: ActionEvent): void {
        document.dispatchEvent(new CustomEvent('overlay:open', { detail: { target: event.params.target } }));
    }
}
