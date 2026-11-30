import {describe, expect, it} from 'vitest';
import {
    BURST_MS,
    burstProgress,
    flashAlpha,
    levelRose,
    MOTE_COUNT,
    moteOffset,
    ringAlpha,
    ringRadiusFactor,
} from './LevelUpBurstMath';

describe('levelRose', () => {
    it('only seeds on the first wire value: a player walking into view never bursts', () => {
        expect(levelRose(null, 12)).toBe(false);
    });

    it('fires when the level climbs', () => {
        expect(levelRose(4, 5)).toBe(true);
        // Two levels in one snapshot (a big XP grant) are one burst.
        expect(levelRose(4, 6)).toBe(true);
    });

    it('stays quiet on the same level, so a second caller per snapshot cannot double it', () => {
        expect(levelRose(5, 5)).toBe(false);
    });

    it('stays quiet when the level drops (a new character on the same object)', () => {
        expect(levelRose(9, 1)).toBe(false);
    });
});

describe('burst timeline', () => {
    it('runs from 0 to 1 over BURST_MS and clamps outside it', () => {
        expect(burstProgress(-5)).toBe(0);
        expect(burstProgress(0)).toBe(0);
        expect(burstProgress(BURST_MS / 2)).toBeCloseTo(0.5);
        expect(burstProgress(BURST_MS)).toBe(1);
        expect(burstProgress(BURST_MS * 3)).toBe(1);
    });

    it('grows the ring outward from the token edge, never shrinking', () => {
        expect(ringRadiusFactor(0)).toBe(1);
        let last = 0;
        for (let t = 0; t <= 1.0001; t += 0.05) {
            const r = ringRadiusFactor(t);
            expect(r).toBeGreaterThanOrEqual(last);
            last = r;
        }
        expect(ringRadiusFactor(1)).toBeGreaterThan(2);
    });

    it('has faded every part out by the end', () => {
        expect(ringAlpha(1)).toBe(0);
        expect(flashAlpha(1)).toBe(0);
        expect(ringAlpha(0)).toBeGreaterThan(0.5);
        expect(flashAlpha(0)).toBeGreaterThan(0.5);
    });

    it('flashes only at the start', () => {
        expect(flashAlpha(0.5)).toBe(0);
    });

    it('throws the motes outward, evenly around the token', () => {
        const size = 20;
        const start = moteOffset(0, MOTE_COUNT, 0, size);
        const end = moteOffset(0, MOTE_COUNT, 1, size);
        expect(Math.hypot(end.x, end.y)).toBeGreaterThan(Math.hypot(start.x, start.y));
        const quarter = moteOffset(MOTE_COUNT / 4, MOTE_COUNT, 1, size);
        // A quarter of the way round is a right angle from mote 0.
        expect(end.x * quarter.x + end.y * quarter.y).toBeCloseTo(0);
    });
});
