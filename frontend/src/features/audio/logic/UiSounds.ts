/**
 * UI one-shots: a panel opening and closing (plan-audio.md lane C, taken early
 * for the spellbook and the journal, 2026-10-28). Flat, never positioned (R8).
 *
 * Two rules worth knowing before editing:
 *
 *   · ⚑ The panels never import this file. It listens to PanelExclusivity's
 *     change feed, so Spellbook.ts keeps running under a plain jsdom fixture
 *     with no PixiJS and no audio file in its graph. A panel joins by adding a
 *     line to PANEL_SOUNDS and calling notifyClosed on its close paths.
 *   · ⚑ A close the registry causes (another panel took the screen) is silent:
 *     the player hears the panel that opened, not two sounds on top of each
 *     other.
 *
 * The id table here is the seed of C1's sound table; C1 takes it over (and the
 * SFX channel) without the panels changing.
 */

import {sound} from '@pixi/sound';
import * as PIXI from 'pixi.js';
import {registerPreload} from '../../core/logic/Preloading';
import {GameSettings} from '../../game-settings/logic/GameSettings';
import * as PanelExclusivity from '../../user-interface/logic/PanelExclusivity';

/**
 * One alias per file. ⚑ Never list a file twice: Pixi's loader loads an
 * address once and @pixi/sound registers it under only the first alias to
 * reach the loader, so a second alias stays silent (the level-up placeholder
 * silenced the panel-open sound this way, 2026-12-06). Reuse goes in SOUNDS.
 */
const FILES = {
    uiPanelOpen: require('../assets/sfx_interface_spellbook_open.wav'),
    uiPanelClose: require('../assets/sfx_interface_spellbook_close.wav'),
};

/** Which loaded file each sound plays. */
const SOUNDS = {
    uiPanelOpen: 'uiPanelOpen',
    uiPanelClose: 'uiPanelClose',
    // The own player's level-up, flat (R8). ⚑ PLACEHOLDER (PO 2026-11-30,
    // plan-vertical-slice.md PF6): the spellbook-open file; when the
    // composer's level-up file lands (R9), add it to FILES and point this at it.
    levelUp: 'uiPanelOpen',
} satisfies Record<string, keyof typeof FILES>;

type UiSoundId = keyof typeof SOUNDS;

/** Which family members are heard, and with what. */
const PANEL_SOUNDS: Partial<Record<PanelExclusivity.PanelId, { open: UiSoundId; close: UiSoundId }>> = {
    spellbook: {open: 'uiPanelOpen', close: 'uiPanelClose'},
    journal: {open: 'uiPanelOpen', close: 'uiPanelClose'},
};

for (const [id, src] of Object.entries(FILES)) {
    PIXI.Assets.add({alias: id, src});
    // noinspection JSIgnoredPromiseFromCall
    registerPreload(PIXI.Assets.load(id));
}

/** How many times each id was asked of the mixer, for the dev console. */
const requests: Partial<Record<UiSoundId, number>> = {};

/**
 * Play a UI sound. Before its file has loaded this is silent, never a throw.
 * ⚑ While muted nothing is asked of the mixer at all (plan-audio.md R1, the
 * same rule as Music.ts): the mixer would silence it, but a muted client has
 * no business starting sounds.
 */
export function playUi(id: UiSoundId) {
    if (GameSettings.get().audio.masterMuted) {
        return;
    }
    const file = SOUNDS[id];
    if (sound.exists(file)) {
        requests[id] = (requests[id] ?? 0) + 1;
        sound.play(file);
    }
}

export function uiSoundRequests(): Partial<Record<UiSoundId, number>> {
    return {...requests};
}

PanelExclusivity.onChange((change) => {
    const sounds = PANEL_SOUNDS[change.id];
    if (!sounds || change.replaced) {
        return;
    }
    playUi(change.open ? sounds.open : sounds.close);
});
