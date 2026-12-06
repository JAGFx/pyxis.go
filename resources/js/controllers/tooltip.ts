import { Controller } from '@hotwired/stimulus';
import Tooltip from 'flowbite/lib/esm/components/tooltip';
import type { TooltipInterface } from 'flowbite/lib/esm/components/tooltip/interface';
import type { TooltipOptions } from 'flowbite/lib/esm/components/tooltip/types';

// Each tooltip registers with Flowbite under an id of its own: when htmx swaps an element, the new tooltip connects
// before the old one leaves, and under their shared element id the old one would unregister the new one.
let made = 0;

// A click shows Flowbite's tooltip. It is made when its element connects and destroyed when it leaves, so an element
// swapped by htmx brings its own; Flowbite's own initialization, on page load only, is not imported.
export default class TooltipController extends Controller<HTMLElement> {
    static targets = ['tip'];
    static values = { placement: { type: String, default: 'bottom' } };

    declare readonly tipTarget: HTMLElement;
    declare placementValue: NonNullable<TooltipOptions['placement']>;

    private tooltip: TooltipInterface | undefined;

    connect(): void {
        made += 1;
        this.tooltip = new Tooltip(
            this.tipTarget,
            this.element,
            { placement: this.placementValue, triggerType: 'click' },
            { id: `${this.tipTarget.id}-${made}`, override: false },
        );
    }

    disconnect(): void {
        this.tooltip?.destroyAndRemoveInstance();
    }
}
