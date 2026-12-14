import {describe, expect, it} from 'vitest';
import {showsPassiveHint, slotClickAction} from './PassiveHint';

describe('first-passive hint (plan-playtest-round-2 R27)', () => {
    const passives = new Set([46, 47]);
    const isPassive = (id: number) => passives.has(id);

    it('shows while a passive is owned and no passive slot is filled', () => {
        expect(showsPassiveHint([1, 46], [0, 0, 0], isPassive)).toBe(true);
    });

    it('ends as soon as any passive is slotted, in any slot', () => {
        expect(showsPassiveHint([1, 46, 47], [0, 0, 47], isPassive)).toBe(false);
    });

    it('never shows without a passive in the spellbook', () => {
        expect(showsPassiveHint([1, 2], [0, 0, 0], isPassive)).toBe(false);
        expect(showsPassiveHint([], [], isPassive)).toBe(false);
    });

    it('comes back when the last passive is unslotted (R28)', () => {
        expect(showsPassiveHint([46], [46, 0, 0], isPassive)).toBe(false);
        expect(showsPassiveHint([46], [0, 0, 0], isPassive)).toBe(true);
    });
});

describe('slot click with nothing picked (R27, R28, R37)', () => {
    it('opens the book from an empty slot of every kind', () => {
        expect(slotClickAction('aura', 0)).toBe('open-book');
        expect(slotClickAction('passive', 0)).toBe('open-book');
        expect(slotClickAction('cooldown', 0)).toBe('open-book');
    });

    it('empties a filled passive slot', () => {
        expect(slotClickAction('passive', 46)).toBe('unslot');
    });

    it('keeps using a filled aura or cooldown slot', () => {
        expect(slotClickAction('aura', 1)).toBe('use');
        expect(slotClickAction('cooldown', 20)).toBe('use');
    });
});
