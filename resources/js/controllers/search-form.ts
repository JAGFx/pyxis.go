import { Controller } from '@hotwired/stimulus';

// The menu's search panel: it unfolds above the menu's buttons, which hide until it folds back.
export default class SearchFormController extends Controller<HTMLElement> {
    static targets = ['panel', 'action'];

    declare readonly hasPanelTarget: boolean;
    declare readonly panelTarget: HTMLElement;
    declare readonly actionTargets: HTMLElement[];

    private opened = false;

    toggle(): void {
        if (this.opened) {
            this.close();
        } else {
            this.open();
        }
    }

    open(): void {
        if (!this.hasPanelTarget) {
            return;
        }

        this.opened = true;
        this.panelTarget.inert = false;
        this.panelTarget.style.height = `${this.panelTarget.scrollHeight}px`;
        this.panelTarget.style.opacity = '1';
        this.hideActions(true);
    }

    close(): void {
        if (!this.hasPanelTarget) {
            return;
        }

        this.opened = false;
        this.panelTarget.inert = true;
        this.panelTarget.style.height = '0px';
        this.panelTarget.style.opacity = '0';
        this.hideActions(false);
    }

    private hideActions(hidden: boolean): void {
        for (const action of this.actionTargets) {
            action.classList.toggle('opacity-0', hidden);
            action.classList.toggle('pointer-events-none', hidden);
            action.classList.add('transition-all', 'duration-800', 'ease-in-out');
            action.inert = hidden;
        }
    }
}
