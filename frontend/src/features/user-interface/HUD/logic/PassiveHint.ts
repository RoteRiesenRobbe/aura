/**
 * The first-passive hint (plan-playtest-round-2 R27): while the player owns a
 * passive and has none slotted, the first passive slot pulses and a bubble
 * points at it. Derived on every snapshot, nothing persisted: slotting any
 * passive ends it, emptying the last slot brings it back.
 */
export function showsPassiveHint(spellbookIds: readonly number[],
                                 passiveSlots: readonly number[],
                                 isPassive: (skillId: number) => boolean): boolean {
    if (passiveSlots.some((id) => id !== 0)) {
        return false;
    }
    return spellbookIds.some(isPassive);
}

/**
 * What a click on a loadout slot does when nothing is picked in the spellbook
 * (R27, R28, R37). `occupant` is the slot's skill id, 0 when empty.
 *
 * - an empty slot opens the spellbook on its kind's tab (all three kinds, R37);
 * - a filled passive slot empties (R28);
 * - a filled aura or cooldown slot keeps its old meaning (activate / fire).
 */
export type SlotClick = 'open-book' | 'unslot' | 'use';

export function slotClickAction(category: 'aura' | 'passive' | 'cooldown', occupant: number): SlotClick {
    if (occupant === 0) {
        return 'open-book';
    }
    return category === 'passive' ? 'unslot' : 'use';
}
