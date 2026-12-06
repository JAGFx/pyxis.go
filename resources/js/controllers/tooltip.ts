import { Controller } from '@hotwired/stimulus';
import Tooltip from 'flowbite/lib/esm/components/tooltip';
import type { TooltipInterface } from 'flowbite/lib/esm/components/tooltip/interface';
import type { TooltipOptions } from 'flowbite/lib/esm/components/tooltip/types';

// A click shows Flowbite's tooltip. It is made when its element connects and destroyed when it leaves, so an element
// swapped by htmx brings its own; Flowbite's own initialization, on page load only, is not imported.
export default class TooltipController extends Controller<HTMLElement> {
    static targets = ['tip'];
    static values = { placement: { type: String, default: 'bottom' } };

    declare readonly tipTarget: HTMLElement;
    declare placementValue: NonNullable<TooltipOptions['placement']>;

    private tooltip: TooltipInterface | undefined;

    connect(): void {
        this.tooltip = new Tooltip(this.tipTarget, this.element, {
            placement: this.placementValue,
            triggerType: 'click',
        });
    }

    disconnect(): void {
        this.tooltip?.destroyAndRemoveInstance();
    }
}
