import { Controller } from '@hotwired/stimulus';

// A long press, by touch or with the main mouse button, opens the overlay named by the target value.
export default class OverlayTriggerLongPressController extends Controller<HTMLElement> {
    static values = { target: String, duration: { type: Number, default: 400 } };

    declare targetValue: string;
    declare durationValue: number;

    private timer: number | undefined;
    private pressed = false;

    connect(): void {
        this.element.addEventListener('touchstart', this.start, { passive: false });
        this.element.addEventListener('touchend', this.end);
        this.element.addEventListener('touchcancel', this.end);
        this.element.addEventListener('mousedown', this.start);
        this.element.addEventListener('mouseup', this.end);
        this.element.addEventListener('mouseleave', this.end);
        this.element.addEventListener('contextmenu', this.preventContextMenu);
    }

    disconnect(): void {
        window.clearTimeout(this.timer);
        this.element.removeEventListener('touchstart', this.start);
        this.element.removeEventListener('touchend', this.end);
        this.element.removeEventListener('touchcancel', this.end);
        this.element.removeEventListener('mousedown', this.start);
        this.element.removeEventListener('mouseup', this.end);
        this.element.removeEventListener('mouseleave', this.end);
        this.element.removeEventListener('contextmenu', this.preventContextMenu);
    }

    private readonly start = (event: Event): void => {
        if (event instanceof MouseEvent && event.button !== 0) {
            return;
        }

        this.pressed = false;
        window.clearTimeout(this.timer);
        this.timer = window.setTimeout(() => {
            this.pressed = true;
            document.dispatchEvent(new CustomEvent('overlay:open', { detail: { target: this.targetValue } }));
        }, this.durationValue);
    };

    // The release ending a long press must not also click what lies under the finger.
    private readonly end = (event: Event): void => {
        window.clearTimeout(this.timer);
        if (this.pressed && event.type !== 'touchcancel') {
            event.preventDefault();
            event.stopPropagation();
        }
        this.pressed = false;
    };

    private readonly preventContextMenu = (event: Event): void => {
        event.preventDefault();
        event.stopPropagation();
    };
}
