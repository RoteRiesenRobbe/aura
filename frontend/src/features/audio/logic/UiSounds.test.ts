import {beforeEach, describe, expect, it, vi} from 'vitest';

const play = vi.fn();
vi.mock('@pixi/sound', () => ({
    sound: {exists: () => true, play: (id: string) => play(id)},
}));
vi.mock('../../core/logic/Preloading', () => ({registerPreload: () => undefined}));
vi.mock('pixi.js', () => ({Assets: {add: () => undefined, load: () => Promise.resolve()}}));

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
        expect(play).toHaveBeenCalledWith('levelUp');
        expect(uiSoundRequests().levelUp).toBe(before + 1);
    });
});
