import {Container, Graphics, Ticker} from 'pixi.js';
import {LEVEL_UP_GOLD} from '../../../client-data/Theme';
import {
    burstProgress,
    flashAlpha,
    MOTE_COUNT,
    moteOffset,
    ringAlpha,
    ringRadiusFactor,
} from './LevelUpBurstMath';

/**
 * The level-up burst on a character's token (plan-vertical-slice.md PF6, F54):
 * a flash, a gold ring and motes thrown outward, about a second, on ANY
 * player whose level rises in view (PO 2026-11-30). The rise comes from the
 * per-snapshot `level` every character already carries: wire NONE.
 *
 * ⚑ On the token's `aboveArt`, NOT on the skill-FX layer: that one draws below
 * the darkness and answers to the density slider and the budget, so a level-up
 * in a cave could draw nothing. Same idiom as AscensionChannelFx: Graphics
 * primitives, a shared-ticker callback, cheap to delete.
 *
 * ⚑ PLACEHOLDER ART until the entity-presentation art pass says otherwise.
 */

const MOTE_CORE = 0xfff6d8;

/** Bursts started since the page loaded, for the dev console (harness). */
let started = 0;

export function levelUpBurstsStarted(): number {
    return started;
}

export class LevelUpBurstFx {
    private root: Container = null;
    private ring: Graphics = null;
    private flash: Graphics = null;
    private motes: Graphics[] = [];
    private sizePx = 0;
    private startedAtMs = 0;

    constructor(private readonly parent: Container) {
    }

    /** Start a burst; a second level-up while one runs starts it over. */
    play(sizePx: number) {
        this.stop();
        started++;
        this.sizePx = sizePx;
        this.startedAtMs = performance.now();

        const root = new Container();
        this.flash = new Graphics()
            .circle(0, 0, sizePx * 1.2)
            .fill({color: MOTE_CORE, alpha: 0.6});
        root.addChild(this.flash);

        // Drawn at radius 1 px and scaled, so the stroke is redrawn per frame
        // instead: a scaled stroke would thicken as the ring grows.
        this.ring = new Graphics();
        root.addChild(this.ring);

        this.motes = [];
        for (let i = 0; i < MOTE_COUNT; i++) {
            const g = new Graphics()
                .circle(0, 0, sizePx * 0.32)
                .fill({color: LEVEL_UP_GOLD, alpha: 0.35})
                .circle(0, 0, sizePx * 0.15)
                .fill({color: MOTE_CORE, alpha: 0.95});
            this.motes.push(g);
            root.addChild(g);
        }

        this.root = root;
        this.parent.addChild(root);
        Ticker.shared.add(this.animate, this);
        this.animate();
    }

    /** Drop everything. Safe to call when nothing is running. */
    stop() {
        if (this.root === null) {
            return;
        }
        Ticker.shared.remove(this.animate, this);
        if (!this.root.destroyed) {
            this.parent.removeChild(this.root);
            this.root.destroy({children: true});
        }
        this.root = null;
        this.ring = null;
        this.flash = null;
        this.motes = [];
    }

    // ⚑ The destroyed check is the teardown when the character goes away
    // underneath a running burst (AscensionChannelFx's reason): it never
    // leaks a ticker callback.
    private animate = () => {
        if (this.root === null || this.root.destroyed) {
            this.stop();
            return;
        }
        const t = burstProgress(performance.now() - this.startedAtMs);
        if (t >= 1) {
            this.stop();
            return;
        }
        const s = this.sizePx;
        this.flash.alpha = flashAlpha(t);
        this.ring.clear()
            .circle(0, 0, s * ringRadiusFactor(t))
            .stroke({color: LEVEL_UP_GOLD, width: Math.max(2, s * 0.18), alpha: ringAlpha(t)});
        const alpha = ringAlpha(t);
        for (let i = 0; i < this.motes.length; i++) {
            const {x, y} = moteOffset(i, this.motes.length, t, s);
            this.motes[i].position.set(x, y);
            this.motes[i].alpha = alpha;
        }
    };
}
