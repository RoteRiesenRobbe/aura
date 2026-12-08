import {describe, expect, it} from 'vitest';
import {swallowsLabels} from './LabelDarkness';

// plan-playtest-round-2.md R7 (F24): a name, the E badge and a quest mark are
// as visible as the token. Partial darkness (Gloom 0.55, Canopy 0.35, Storm
// Sky 0.28) leaves the token readable, so it leaves its labels readable too.
describe('labels in darkness (R7)', () => {
    it('keeps labels where there is no darkness', () => {
        expect(swallowsLabels(0)).toBe(false);
    });

    it('keeps labels in partial darkness, where the token still shows', () => {
        for (const darkness of [0.28, 0.35, 0.55, 0.99]) {
            expect(swallowsLabels(darkness)).toBe(false);
        }
    });

    it('hides labels in full darkness, where the token is unseen', () => {
        expect(swallowsLabels(1)).toBe(true);
    });
});
