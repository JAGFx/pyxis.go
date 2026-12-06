import { Controller } from '@hotwired/stimulus';

type OverlayEvent = CustomEvent<{ target: string }>;

// An overlay opens and closes on the overlay:open and overlay:close events naming its id, dispatched on the document.
export default class OverlayController extends Controller<HTMLElement> {
    static values = { open: { type: Boolean, default: false } };

    declare openValue: boolean;

    connect(): void {
        document.addEventListener('overlay:open', this.handleOpen);
        document.addEventListener('overlay:close', this.handleClose);
        this.updateVisibility();
    }

    // An overlay swapped out while open, as an item after its action, must not leave the page marked as covered.
    disconnect(): void {
        document.removeEventListener('overlay:open', this.handleOpen);
        document.removeEventListener('overlay:close', this.handleClose);
        if (this.openValue) {
            document.body.classList.remove('overlay-active');
        }
    }

    open(): void {
        this.openValue = true;
        this.updateVisibility();
        this.dispatch('opened', { detail: { overlay: this.element } });
    }

    close(): void {
        this.openValue = false;
        this.updateVisibility();
        this.dispatch('closed', { detail: { overlay: this.element } });
    }

    private readonly handleOpen = (event: Event): void => {
        if ((event as OverlayEvent).detail.target === this.element.id) {
            this.open();
        }
    };

    private readonly handleClose = (event: Event): void => {
        if ((event as OverlayEvent).detail.target === this.element.id) {
            this.close();
        }
    };

    private updateVisibility(): void {
        this.element.classList.toggle('overlay--open', this.openValue);
        this.element.classList.toggle('overlay--closed', !this.openValue);
        document.body.classList.toggle('overlay-active', this.openValue);
    }
}
