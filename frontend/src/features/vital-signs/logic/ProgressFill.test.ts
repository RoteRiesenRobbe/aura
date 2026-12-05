import {describe, expect, it} from 'vitest';
import {ProgressFill} from './ProgressFill';

// The shared fill mechanism (plan-code-health.md C5 item 2): one class drives
// the .indicator of every HUD progress bar (vital signs, cast bar, flight
// bar) via the scale property. Style READ-BACK on purpose — jsdom's computed
// styles are unreliable for `scale`.

const build = () => {
    const node = document.createElement('div');
    const indicator = document.createElement('div');
    indicator.className = 'indicator';
    node.appendChild(indicator);
    return {fill: new ProgressFill(node), indicator, node};
};

describe('ProgressFill', () => {
    it('scales the indicator to the fraction', () => {
        const {fill, indicator} = build();
        fill.setFraction(0.5);
        expect(indicator.style.scale).toBe('50.00% 1');
    });

    it('renders empty at 0', () => {
        const {fill, indicator} = build();
        fill.setFraction(0);
        expect(indicator.style.scale).toBe('0.00% 1');
    });

    it('renders full at 1', () => {
        const {fill, indicator} = build();
        fill.setFraction(1);
        expect(indicator.style.scale).toBe('100.00% 1');
    });
});

// The XP bar fills slowly so a glance after a kill catches the change
// (PO 2026-12-05), but a level-up DROPS the progress, and a slow drop would
// drain the bar backwards under the "Level up!". The fill marks its bar
// `.rising` on a rise; the sheet animates only while it is on, so a fall jumps.
describe('ProgressFill rise marker', () => {
    it('marks a rising fill', () => {
        const {fill, node} = build();
        fill.setFraction(0.4);
        expect(node.classList.contains('rising')).toBe(true);
    });

    it('clears the mark when the fill falls (a level-up)', () => {
        const {fill, node} = build();
        fill.setFraction(0.9);
        fill.setFraction(0.1);
        expect(node.classList.contains('rising')).toBe(false);
    });

    it('marks the next rise again after a fall', () => {
        const {fill, node} = build();
        fill.setFraction(0.9);
        fill.setFraction(0.1);
        fill.setFraction(0.3);
        expect(node.classList.contains('rising')).toBe(true);
    });
});
