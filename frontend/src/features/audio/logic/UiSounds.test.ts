import {beforeEach, describe, expect, it, vi} from 'vitest';

const play = vi.fn();
const added = vi.hoisted(() => [] as { alias: string; src: string }[]);
vi.mock('@pixi/sound', () => ({
    sound: {exists: () => true, play: (id: string) => play(id)},
}));
vi.mock('../../core/logic/Preloading', () => ({registerPreload: () => undefined}));
vi.mock('pixi.js', () => ({
    Assets: {add: (a: { alias: string; src: string }) => added.push(a), load: () => Promise.resolve()},
}));

import {GameSettings} from '../../game-settings/logic/GameSettings';
import {playUi, uiSoundRequests} from './UiSounds';

// plan-vertical-slice.md PF6 (F54): muted is the default (plan-audio.md R1),
// and a muted client does not even ask the mixer for a sound.
describe('playUi', () => {
    beforeEach(() => play.mockClear());

    it('asks for nothing while muted', () => {
        GameSettings.get().audio.masterMuted = true;
        const before = uiSoundRequests().levelUp ?? 0;
        playUi('levelUp');
        expect(play).not.toHaveBeenCalled();
        expect(uiSoundRequests().levelUp ?? 0).toBe(before);
    });

    it('plays the level-up one-shot while unmuted, and counts it', () => {
        GameSettings.get().audio.masterMuted = false;
        const before = uiSoundRequests().levelUp ?? 0;
        playUi('levelUp');
        // ⚑ PLACEHOLDER: level-up plays the spellbook-open file (PF6).
        expect(play).toHaveBeenCalledWith('uiPanelOpen');
        expect(uiSoundRequests().levelUp).toBe(before + 1);
    });
});

// Pixi's loader loads a file address once, and @pixi/sound registers it under
// only the first alias that reaches the loader: a second alias for the same
// file is never registered and plays nothing. The level-up placeholder did
// exactly that to the panel-open sound (2026-12-06).
describe('UI sound files', () => {
    it('registers each file under exactly one alias', () => {
        const srcs = added.map(a => a.src);
        expect(srcs.length).toBeGreaterThan(0);
        expect(new Set(srcs).size).toBe(srcs.length);
    });
});
