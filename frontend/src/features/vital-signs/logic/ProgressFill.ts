// ProgressFill is the one fill mechanism behind every HUD progress bar
// (plan-code-health.md C5): the vital-sign bars, the cast bar and the flight
// bar used to ship three hand-rolled indicator writers (scale here, width
// twice in HUD.ts). Scale, not width, so the fill never triggers layout; the
// bar's LESS gives the .indicator `width: 100%` and a left-edge
// transform-origin, and whether the write animates is the sheet's decision
// (the vital bars transition over 33 ms, the XP bar's rises over longer,
// cast/flight deliberately jump).
//
// The container carries `.rising` while the last write grew the fill, so a
// sheet can animate rises only: the XP bar's level-up drop must jump, never
// drain backwards (PO 2026-12-05).
export class ProgressFill {
    private readonly container: HTMLElement;
    private readonly indicator: HTMLElement;
    private fraction = 0;

    constructor(container: HTMLElement) {
        this.container = container;
        this.indicator = container.querySelector('.indicator');
    }

    /** @param fraction 0.0 - 1.0 */
    setFraction(fraction: number) {
        this.container.classList.toggle('rising', fraction >= this.fraction);
        this.fraction = fraction;
        this.indicator.style.scale = (fraction * 100).toFixed(2) + '% 1';
    }
}
