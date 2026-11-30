/**
 * The level-up burst's pure half (plan-vertical-slice.md PF6, F54): when it
 * fires and how it moves, tested without a renderer. LevelUpBurstFx draws it.
 * Every number here is a [PLACEHOLDER], tuned by eye.
 */

/** How long one burst lives, in ms. [PLACEHOLDER] */
export const BURST_MS = 900;

/** Motes thrown outward per burst. [PLACEHOLDER] */
export const MOTE_COUNT = 10;

/** How far the ring travels, in token radii past the token's edge. [PLACEHOLDER] */
const RING_TRAVEL = 2.2;

/** How far a mote travels, in token radii. [PLACEHOLDER] */
const MOTE_FROM = 0.8;
const MOTE_TRAVEL = 2.6;

/** The share of the burst the opening flash takes. [PLACEHOLDER] */
const FLASH_SHARE = 0.3;

/**
 * Did this wire value raise the level? `prev` null = the first value this game
 * object has seen, which only seeds: a player walking into view (a new game
 * object) or the own player joining must not burst. The server sends no event
 * for a level-up, so the rise IS the event.
 */
export function levelRose(prev: number | null, next: number): boolean {
    return prev !== null && next > prev;
}

export function burstProgress(elapsedMs: number): number {
    return Math.min(1, Math.max(0, elapsedMs / BURST_MS));
}

function easeOut(t: number): number {
    return 1 - (1 - t) * (1 - t);
}

/** Ring radius in token radii: from the token's edge outward. */
export function ringRadiusFactor(t: number): number {
    return 1 + RING_TRAVEL * easeOut(t);
}

export function ringAlpha(t: number): number {
    return 1 - t;
}

export function flashAlpha(t: number): number {
    return t >= FLASH_SHARE ? 0 : 1 - t / FLASH_SHARE;
}

/** Mote `index`'s offset from the token centre, in px. */
export function moteOffset(index: number, count: number, t: number, sizePx: number): { x: number, y: number } {
    const angle = (index / count) * Math.PI * 2;
    const r = sizePx * (MOTE_FROM + MOTE_TRAVEL * easeOut(t));
    return {x: Math.cos(angle) * r, y: Math.sin(angle) * r};
}
