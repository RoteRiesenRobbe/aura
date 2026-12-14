import {t} from '../../../localization/logic/Locale';
import '../assets/HUD.less';
import * as Conversation from '../../../conversation/logic/Conversation';
import * as Journal from '../../../journal/logic/Journal';
import * as QuestTracker from '../../../journal/logic/QuestTracker';
import * as Help from '../../../help/logic/Help';
import * as MobileMenu from './MobileMenu';
import * as Spellbook from './Spellbook';
import * as AppearancePanel from './AppearancePanel';
import * as HudTiles from './HudTiles';
import * as Interact from '../../../interact/logic/Interact';
import * as Utilities from '../../../utilities/logic/Utilities';
import * as Mobile from '../../logic/Mobile';
import * as Preloading from '../../../core/logic/Preloading';
import {BasicConfig as Constants} from '../../../../client-data/BasicConfig';
import {
    skillDefinition,
    skillDisplayName,
    skillIcon, skillPackIcon,
    skillMaxLevel,
    skillCategory,
    skillPointCost,
    SkillCategory,
    campTraits,
    campTraitTotal,
} from '../../../../client-data/Skills';
import {createIconToken, hasGlyph} from './IconToken';
import {createSweepMemory, sweepFraction} from './CooldownSweep';
import {attachSkillTooltips, attachTooltips, hideTooltip, setAvailableCampPoints, setAvailableSkillPoints, showEffectTooltip, showTooltip, tooltipAnchor} from './SkillTooltip';
import {showsPassiveHint, slotClickAction} from './PassiveHint';
import {setMenuBreadcrumb} from './MenuBreadcrumb';
import {alwaysOnTenants, applyOwnEffects, createTrayState, fractionLeft, OwnEffectData, secondsLeft, Tenant, tooltipLevel, TrayState} from './BuffTray';
import {clearNode, isUndefined, playCssAnimation} from '../../../common/logic/Utils';
import * as AlertBanner from '../../alert-banner/logic/AlertBanner';
import {VitalSignBar} from '../../../vital-signs/logic/VitalSignBar';
import {ProgressFill} from '../../../vital-signs/logic/ProgressFill';
import {IGame} from "../../../core/logic/IGame";
import {UserInteraceDomReadyEvent} from '../../../core/logic/Events';
import {VitalSign} from '../../../vital-signs/logic/VitalSigns';
import {InputMessage} from '../../../backend/logic/messages/outgoing/InputMessage';
import {DEACTIVATE_AURA_SLOT} from '../../../backend/logic/messages/outgoing/ActiveAuraSlot';
import {EquipMessage} from '../../../backend/logic/messages/outgoing/EquipMessage';
import {SpendSkillPointMessage} from '../../../backend/logic/messages/outgoing/SpendSkillPointMessage';
import {RespecMessage} from '../../../backend/logic/messages/outgoing/RespecMessage';
import * as Zoom from '../../../camera/logic/Zoom';
import * as Flight from '../../../flight/logic/Flight';
import SimpleBar from 'simplebar';

let Game: IGame = null;

let rootElement: HTMLElement;
let cycleIcon = require('../assets/cycle-icon.svg?raw');

let spellbookListElement: HTMLElement;
let auraLoadoutElement: HTMLElement;
let auraSlotListElement: HTMLElement;
let passiveLoadoutElement: HTMLElement;
let passiveSlotListElement: HTMLElement;
let cooldownLoadoutElement: HTMLElement;
let cooldownSlotListElement: HTMLElement;

// Latest cooldown slot state from the server; gates the activate-on-click.
let currentCooldownSlots: number[] = [];
let currentCooldownRemaining: number[] = [];

// The icon bar's cooldown wedge needs a fraction, and the wire carries only the
// ticks left — this remembers the length each running cooldown started at
// (CooldownSweep, UI pass C5).
const cooldownSweep = createSweepMemory();

// The buff tray (plan-buff-tray.md C2): the pure tenant set, the two boxes it
// renders into, and the last snapshot tick (the clock a hovered circle's time
// line is read against).
const buffTray = createTrayState();
// The always-on circles (passives, the active aura's drawbacks), derived from
// the loadout on every snapshot and drawn after the timed ones (BuffTray.ts).
let buffAlwaysOn: TrayState = createTrayState();
let buffTrayElement: HTMLElement | null = null;
let buffBeneficialBox: HTMLElement | null = null;
let buffHarmfulBox: HTMLElement | null = null;
let buffTrayTick = 0;

// Current level of every spellbook-known skill, kept by updateSpellbook.
// Feeds the hover tooltips (spellbook entries AND loadout slots — a slotted
// skill's level is its spellbook level).
const currentSkillLevels = new Map<number, number>();

function skillLevelOf(skillId: number): number {
    // An ability the book lists is at least level 1; a campfire trait starts
    // at 0, which is the absence of its entry (plan-campfire-traits D5).
    return currentSkillLevels.get(skillId) ?? (skillCategory(skillId) === 'camp' ? 0 : 1);
}

let selectedSkillId: number | null = null;
// The unspent-points badge and the glow live on the OPEN BUTTONS since C3:
// one per layout (the desktop tile under the map, the ☰ sheet's row), because
// the panel they used to sit in can be shut when the point arrives. The
// desktop tile's is a number pill (PF3 F12); the book's own count is the
// strip's text (PF3 F4), shown at 0 too.
let skillPointsBadgeElements: HTMLElement[] = [];
let skillPointsPillElements: HTMLElement[] = [];
let skillPointsTextElement: HTMLElement | null = null;
let spellbookButtonElements: HTMLElement[] = [];
// Latest unspent-skill-point count from the server; gates the spend buttons.
let currentSkillPoints = 0;
// The campfire tab (plan-campfire-traits CT2): its own list beside
// #spellbookList, its own points pool and its own badge on the open buttons
// and the tab. The rebuild key is everything a row shows, so the per-tick
// call rebuilds nothing until a level, the pool or the catalog moves.
let campTraitListElement: HTMLElement | null = null;
let campPointsTextElement: HTMLElement | null = null;
let campPointsBadgeElements: HTMLElement[] = [];
let currentCampPoints = 0;
let renderedCampPoints = -1;
let knownCampTraitKey = '';

// Latest positional aura-slot contents from the server (skill id per slot, 0 = empty).
// Source of truth for the activate-vs-empty check in the slot pointerdown handler.
let currentAuraSlots: number[] = [];
// The same for the passive slots (change-only on the wire, so kept here): the
// unslot click, the first-passive hint and the drawback circles read it.
let currentPassiveSlots: number[] = [];
let passiveHintElement: HTMLElement | null = null;
// The server's active aura slot (-1 = none), kept for the buff tray's
// drawback circle. Unlike activeSlotIndex it never carries the optimistic click.
let serverActiveAuraSlot = -1;
// Optimistically-highlighted active slot in the new panel; client-side only in 1a.
let activeSlotIndex: number | null = null;

let vitalSignsBars: { [key: string]: VitalSignBar };
let combatIndicatorElement: HTMLElement;
let healthBarTextElement: HTMLElement;
let xpBarTextElement: HTMLElement;
let shieldIndicatorElement: HTMLElement;
let castBarElement: HTMLElement;
let castBarFill: ProgressFill;
let castBarTextElement: HTMLElement;
let flightBarElement: HTMLElement;
let flightBarFill: ProgressFill;
let flightBarTextElement: HTMLElement;

Preloading.renderPartial(require('../assets/HUD.html'), () => {
    rootElement = document.getElementById('gameUI');
    // Stamped here, not in setup(): #gameUI is still hidden at this point, so
    // the desktop layout never flashes before the mobile class lands.
    Mobile.apply();
    UserInteraceDomReadyEvent.trigger(rootElement);
});

export function setup(game) {
    Game = game;

    setupVitalSigns();
    setupZoomControl();
    setupSpellbook();
    setupPendingSelectionEscape();
    setupAuraLoadout();
    setupPassiveLoadout();
    setupCooldownLoadout();
    setupBuffTray();
    Utilities.setup();
    Conversation.setup();
    Journal.setup();
    QuestTracker.setup();
    Help.setup();
    AppearancePanel.setup();
    HudTiles.setup();
    MobileMenu.setup();
    Interact.setupButton();
}

// Zoom control: steps through the fixed-FOV zoom levels (camera/logic/Zoom.ts).
// The camera reads the level every frame, so a click applies on the next frame.
function setupZoomControl() {
    const inButton = document.getElementById('zoomInButton');
    const outButton = document.getElementById('zoomOutButton');
    const levelDisplay = document.getElementById('zoomLevelDisplay');

    const render = () => {
        levelDisplay.textContent = String(Zoom.getLevelNumber());
        inButton.classList.toggle('inactive', !Zoom.canZoomIn());
        outButton.classList.toggle('inactive', !Zoom.canZoomOut());
    };

    // pointerdown, not click — MouseManager's mousedown preventDefault
    // suppresses synthetic click events on HUD elements.
    inButton.addEventListener('pointerdown', () => {
        Zoom.zoomIn();
        render();
    });
    outButton.addEventListener('pointerdown', () => {
        Zoom.zoomOut();
        render();
    });

    render();
    // Published so the flight lock can re-render the buttons: taking off makes
    // both directions unavailable (the zoom override), and this is the only
    // path that puts that on screen. Presses were the sole trigger until now.
    renderZoomControl = render;
}

// Set by setupZoomControl; undefined until the HUD is wired.
let renderZoomControl: (() => void) | undefined;


function setupVitalSigns() {
    vitalSignsBars = {
        health: new VitalSignBar(document.getElementById('healthBar'), VitalSign.health),
        xp: new VitalSignBar(document.getElementById('xpBar'), VitalSign.xp),
    };
    combatIndicatorElement = document.getElementById('combatIndicator');
    healthBarTextElement = document.querySelector('#healthBar .barText');
    xpBarTextElement = document.querySelector('#xpBar .barText');
    shieldIndicatorElement = document.querySelector('#healthBar .shieldIndicator');
    castBarElement = document.getElementById('castBar');
    castBarFill = castBarElement ? new ProgressFill(castBarElement) : null;
    castBarTextElement = castBarElement?.querySelector('.barText');
    flightBarElement = document.getElementById('flightBar');
    flightBarFill = flightBarElement ? new ProgressFill(flightBarElement) : null;
    flightBarTextElement = flightBarElement?.querySelector('.barText');
}

// updateCastBar renders the owning player's running cast (skill-vocab
// chunk 4, bare rendering): fill = elapsed fraction, text = skill name +
// remaining seconds (ticks × the server tick interval, the cooldown
// convention — never a rounded 33, see Constants.SERVER_TICKRATE). All-zero
// hides the bar — no cast, or the cast was canceled/completed.
//
// A baseline-utility cast (downtime C1) rides the same bar: one cast at a
// time server-side, so at most one of skillId/utilityKind is nonzero. Only
// the label source differs — a utility is no catalog skill, so
// skillDisplayName cannot name it.
export function updateCastBar(skillId: number, ticksLeft: number, ticksTotal: number,
                              utilityKind: number = 0) {
    if (!castBarElement) {
        return;
    }
    const casting = (skillId > 0 || utilityKind > 0) && ticksTotal > 0;
    castBarElement.classList.toggle('casting', casting);
    if (!casting) {
        return;
    }
    const progress = Math.min(Math.max(1 - ticksLeft / ticksTotal, 0), 1);
    castBarFill.setFraction(progress);
    const name = utilityKind > 0 ? Utilities.utilityDisplayName(utilityKind) : skillDisplayName(skillId);
    castBarTextElement.textContent =
        t('hud.cast-bar', {name, secs: ticksLeft * Constants.SERVER_TICKRATE / 1000});
}

// updateCampCharges renders the Camp button's charge counter (downtime C2).
// Thin pass-through so Backend keeps talking to one HUD surface, the way it
// does for every other panel.
export function updateCampCharges(charges: number, level: number) {
    // The charges trait's term (plan-campfire-traits D8, L4), read from the
    // retained levels: the snapshot's spellbook fields are change-only.
    Utilities.updateCampCharges(charges, level, campTraitTotal('charges', skillLevelOf));
}

// updateCombatIndicator shows/hides the red "In combat" text next to the zoom control
// while the own player is in combat (Character.in_combat) — the same window
// during which the server locks loadout editing.
export function updateCombatIndicator(inCombat: boolean) {
    combatLocked = inCombat;
    if (!combatIndicatorElement) {
        return;
    }
    combatIndicatorElement.classList.toggle('hidden', !inCombat);
}

// combatLocked mirrors Character.in_combat — the window during which the server
// rejects loadout edits. Client-side we short-circuit equip clicks with a
// warning banner instead of letting the request travel and get silently
// dropped.
let combatLocked = false;

// rejectEquipInCombat blocks a loadout edit while in combat, showing the reason
// in the alert banner. Returns true when the edit was blocked. Only equip
// (re-slotting) is locked — switching the active aura and firing cooldowns stay
// available mid-fight.
//
// Feedback pass B item 7: this used to be a floating text over the local
// character, which the playtester never noticed (the eyes are on the panel
// being clicked, not on the avatar). The banner is the established
// "read this" surface.
function rejectEquipInCombat(): boolean {
    if (!combatLocked) {
        return false;
    }
    AlertBanner.show(t('hud.refusal.loadout-in-combat'), 'warning');
    return true;
}

// rejectWhileFlying blocks an ability-bar interaction mid-flight, showing the
// reason in the alert banner. Returns true when the interaction was blocked.
// The mirror of rejectEquipInCombat above — the same idea about a different
// server rule (plan-flight-paths.md §4.2: input discarded whole, utilities
// refused).
//
// ⚑ It reads the Flight module rather than a local flag. `in_combat` has
// nowhere else to live, so combatLocked has to mirror it; `flying` has a home
// four surfaces already share, and a second copy here could only drift.
//
// ⚑ Covers CLICKS AND HOTKEYS BOTH, because every entry point funnels through
// the handlers this sits in — the keyboard goes through hotkeyAuraSlot /
// hotkeyCooldownSlot, the mouse through the slot-list listeners, and both
// reach the same toggleAuraSlot / activateCooldownSlot. Gating Controls alone
// would have locked the keyboard and left the mouse working.
function rejectWhileFlying(): boolean {
    if (!Flight.isFlying()) {
        return false;
    }
    AlertBanner.show(t('hud.refusal.abilities-while-flying'), 'warning');
    return true;
}

// updateFlight renders everything the HUD shows about a flight: the greyed
// ability bar (the VISIBLE REASON half of the lock — dimming without the guard
// above would be a dimmed bar that still worked, and the guard without the
// dimming would be presses that silently did nothing, the exact failure mode
// feedback pass B item 7 recorded), the locked zoom buttons, and the progress
// bar. Called every tick from the owning player's update; the per-flight edges
// are detected here so nothing outside this file has to know about them.
//
// The bar is deliberately the cast bar's shape and second convention (ticks ×
// SERVER_TICKRATE, one decimal) so a flight timer and a cast timer read as one
// system.
//
// ⚑ It cannot name the destination. `Character.flight_dest` is a POSITION, not
// an id (§4.4, a deliberate choice — the map resolves id→pos itself), and
// campfire ids are bare `spawnpoint-N` with no authored display name. §4.5's
// "flying to X — Ns" was written before that call; the ETA is the half that
// exists.
export function updateFlight(flying: boolean, ticksLeft: number) {
    if (flying !== flightHudShown) {
        flightHudShown = flying;
        document.getElementById('actionBars')?.classList.toggle('flightLocked', flying);
        flightBarElement?.classList.toggle('flying', flying);
        // Takeoff owns the progress denominator, so an interrupted flight (a
        // mid-air WARP grounds you without the countdown ever reaching zero)
        // cannot leave the next flight's bar starting part-full.
        flightTicksTotal = 0;
        // Both zoom directions report unavailable while the override is on, and
        // this is the only path that puts that on screen — presses were its
        // sole trigger until now.
        renderZoomControl?.();
    }
    if (!flying || !flightBarElement) {
        return;
    }

    // Progress against the longest remainder seen this flight: the duration is
    // never on the wire (only the arrival tick is), and a flight's first
    // snapshot carries its full remainder.
    if (ticksLeft > flightTicksTotal) {
        flightTicksTotal = ticksLeft;
    }
    const progress = flightTicksTotal > 0
        ? Math.min(Math.max(1 - ticksLeft / flightTicksTotal, 0), 1)
        : 0;
    flightBarFill.setFraction(progress);
    flightBarTextElement.textContent =
        t('hud.flying-bar', {secs: ticksLeft * Constants.SERVER_TICKRATE / 1000});
}

// What the HUD is currently showing, for edge detection only — never a second
// answer to "am I flying" (Flight owns that).
let flightHudShown = false;
let flightTicksTotal = 0;

// setupRespecButton wires the spellbook's reset-all (round-7 item 8). The
// confirm is a two-press arm — the first press turns the button into
// "Confirm?", the second within the window sends — rather than a native
// confirm(), which would freeze the render loop mid-game. pointerdown, not
// click: MouseManager preventDefaults mousedown, so click never fires on HUD
// panels (the documented gotcha).
//
// `camp` wires the campfire tab's own reset (plan-campfire-traits R21): traits
// only, and NOT combat-locked, because a trait changes the next camp placed,
// never anything equipped (the server's handleRespec agrees).
function setupRespecButton(button: HTMLElement, camp: boolean = false) {
    if (!button) {
        return;
    }
    let armed: ReturnType<typeof setTimeout> | null = null;
    const disarm = () => {
        if (armed !== null) {
            clearTimeout(armed);
            armed = null;
        }
        button.textContent = t('spellbook.respec.label');
        button.classList.remove('armed');
    };
    button.addEventListener('pointerdown', (e) => {
        e.stopPropagation();
        if (!camp && rejectEquipInCombat()) {
            disarm();
            return;
        }
        if (armed === null) {
            button.textContent = t('spellbook.respec.confirm');
            button.classList.add('armed');
            armed = setTimeout(disarm, 4000);
            return;
        }
        disarm();
        new RespecMessage(camp).send();
    });
}

// updateShield renders the absorb segment on the health bar. Both fractions
// come from shieldBarSegments (N1): the bar's denominator is total effective
// HP, so the segment sits directly after the health fill and always fits —
// healthFraction + shieldFraction <= 1 by construction. The old slide-left
// anchoring (shield sliding back over a full HP fill so it stayed visible)
// was only needed while the pool was the denominator; do not reintroduce it.
export function updateShield(healthFraction: number, shieldFraction: number) {
    if (!shieldIndicatorElement) {
        return;
    }
    if (!(shieldFraction > 0)) {
        shieldIndicatorElement.style.display = 'none';
        return;
    }
    shieldIndicatorElement.style.display = 'block';
    shieldIndicatorElement.style.left = `${healthFraction * 100}%`;
    shieldIndicatorElement.style.width = `${shieldFraction * 100}%`;
}

// pulseAuraMetronome pops the beat pip on the active aura slot (N5/D3): the
// own player calls it when a tick of their active aura lands (the beat is
// inferred client-side — Character.setAuraTick / BeatDetector own the
// inference and its switch-reset guard; this only renders). The pip itself is
// only visible on .activeSlot, so an inactive loadout shows no metronome.
export function pulseAuraMetronome() {
    const pip = auraSlotListElement?.querySelector('.auraSlot.activeSlot .beatPip') as HTMLElement | null;
    if (pip) {
        playCssAnimation(pip, 'beatPulse');
    }
}

// updateBarTexts renders the absolute numbers over the HUD bars each tick:
// Focus as current/max, XP as within-level progress toward the next level
// (server-authoritative — resets to 0/needed on level-up, and on death only
// while game.player.deathXPLoss is on; off since 2026-12-05).
//
// Both bars carry an explicit prefix. The XP one came from feedback pass B
// item 5 (the playtester did not recognise the bare "12/40" as an experience
// bar at all); the Focus one from F7 — the resource is spent by every tooltip
// in the game and had no name anywhere on screen to spend.
export function updateBarTexts(health: number, maxHealth: number, xpInLevel: number, xpForNextLevel: number) {
    if (healthBarTextElement) {
        healthBarTextElement.textContent = t('hud.bar.focus.text', {health, max: maxHealth});
    }
    if (xpBarTextElement) {
        xpBarTextElement.textContent = t('hud.bar.xp.text', {xp: xpInLevel, next: xpForNextLevel});
    }
}

export function show() {
    rootElement.classList.remove('hidden');
    Game.domElement.focus();
    Game.miniMap.start();
}

export function hide() {
    rootElement.classList.add('hidden');
    // Dock the map before stopping it. Every path through here — death,
    // disconnect, back to character-select — ends the world this map is of, so
    // coming back to a full-screen map still covering the game would be a
    // state the player never asked for and did not leave behind.
    Game.miniMap.close();
    Game.miniMap.stop();
}

export function getRootElement() {
    return rootElement;
}


export function getVitalSignBar(vitalSign: string): VitalSignBar {
    return vitalSignsBars[vitalSign];
}

export function getMinimapContainer(): Element {
    return document.querySelector('#minimap > .wrapper');
}

/**
 * The full-screen map overlay (plan-world-map.md C1, D5) — the second home of
 * the ONE map canvas, which MiniMap reparents between this and the minimap
 * container above. Returns the panel rather than its `.wrapper` because the
 * caller needs both: the panel to un-hide, the wrapper to size the canvas to.
 */
export function getWorldMapPanel(): Element {
    return document.getElementById('worldMap');
}

export function getChat(): HTMLElement {
    return document.getElementById('chat');
}

function setupSpellbook() {
    spellbookListElement = document.getElementById('spellbookList');
    // Queried here rather than owned by Spellbook.ts: that module owns the
    // book's structure, this one owns what the points count SAYS, and the
    // badge is the second half of that sentence.
    skillPointsBadgeElements = [...document.querySelectorAll('.skillPointsBadge')] as HTMLElement[];
    skillPointsPillElements = [...document.querySelectorAll('.skillPointsPill')] as HTMLElement[];
    skillPointsTextElement = document.getElementById('skillPointsText');
    spellbookButtonElements = [...document.querySelectorAll('.spellbookOpenButton')] as HTMLElement[];
    setupRespecButton(document.getElementById('respecButton'));
    setupRespecTooltips();
    setupCampTraits();
    // Explicit init: the HUD partial lands after DOMContentLoaded, so
    // simplebar's data-attribute auto-init never sees it. SimpleBar's own
    // MutationObserver tracks the list re-renders in updateSpellbook.
    // ⚑ KEPT at C3 although pages replaced scrolling as the way to read a long
    // book: a page still has to fit a short viewport, and the alternative was
    // a list that silently overflows its panel. It is overflow safety now, not
    // the reading mechanism.
    new SimpleBar(document.getElementById('spellbookScroll'), { autoHide: false });
    attachSkillTooltips(spellbookListElement, skillLevelOf);
    spellbookListElement.addEventListener('pointerdown', (e) => {
        const target = e.target as HTMLElement;
        const li = target.closest('li') as HTMLElement;
        if (!li || !li.dataset.skillId) return;
        const id = Number(li.dataset.skillId);

        // Spend/unspend buttons take precedence over the select-for-equip
        // logic below; the server re-validates every request.
        const spendBtn = target.closest('.spendBtn');
        if (spendBtn) {
            if (currentSkillPoints > 0 && !spendBtn.classList.contains('inactive')) {
                new SpendSkillPointMessage(id).send();
            }
            return;
        }
        const unspendBtn = target.closest('.unspendBtn');
        if (unspendBtn) {
            if (!unspendBtn.classList.contains('inactive')) {
                new SpendSkillPointMessage(id, true).send();
            }
            return;
        }

        // A character entry has no slot to go into (plan-character-entries D1).
        if (skillCategory(id) === 'character') return;

        // Opened from an empty slot (R27/R37): a row of that slot's kind goes
        // straight in. A row from another tab selects as usual.
        const bookTarget = Spellbook.openedFor();
        if (bookTarget && bookTarget.category === skillCategory(id)) {
            equipIntoTarget(id, bookTarget.category as SkillCategory, bookTarget.slot);
            return;
        }

        if (selectedSkillId === id) {
            clearEquipSelection();
        } else {
            selectedSkillId = id;
            spellbookListElement.querySelectorAll('li').forEach(el => el.classList.remove('selected'));
            li.classList.add('selected');
            // Only the panel matching the skill's category invites the equip click.
            auraLoadoutElement.classList.toggle('hasPendingSkill', skillCategory(id) === 'aura');
            passiveLoadoutElement.classList.toggle('hasPendingSkill', skillCategory(id) === 'passive');
            cooldownLoadoutElement.classList.toggle('hasPendingSkill', skillCategory(id) === 'cooldown');

            // Mobile: the book is full-screen, and the slots it equips into
            // are behind it, so a selection has to hand the screen to
            // wherever the matching slots live (C3, D4). Aura and cooldown
            // tiles are on the world screen, so the book simply closes; the
            // PASSIVE slots are in the ☰ sheet, so the sheet comes up instead
            // (opening it closes the book through the registry). Desktop needs
            // neither - the loadout panels sit beside the open book there.
            if (Mobile.isMobile()) {
                if (skillCategory(id) === 'passive') {
                    MobileMenu.openSheet();
                } else {
                    Spellbook.close();
                }
            }
        }
    });

    Spellbook.setup();
}

// tryEquipPending installs a pending spellbook selection into `slot`, and is
// the single implementation of the click-to-bind flow (feedback pass C item 1)
// — shared by the three slot-click handlers and the slot hotkeys, so keyboard
// and mouse can never drift apart on the combat lock or the category rule.
//
// Returns true when the interaction was consumed by the equip flow, so callers
// skip their activate branch. A category mismatch also consumes: while a
// passive is pending, clicking an aura slot must not silently fire that aura
// (the server derives the target slot array from the skill, so the send would
// equip somewhere the player never pointed at).
function tryEquipPending(category: SkillCategory, slot: number): boolean {
    if (selectedSkillId === null) {
        return false;
    }
    if (skillCategory(selectedSkillId) !== category) {
        return true;
    }
    if (rejectEquipInCombat()) {
        return true;
    }
    // ⚑ The flight lock covers equipping too, and that is a UI ruling rather
    // than a server rule: EquipMessage is its own ClientMessageBody, so the
    // takeoff input discard (§4.2) never sees it and the server would accept
    // it. A greyed-out bar that still re-slots on click is the inconsistency —
    // one lock, one reading, and nothing is lost by waiting out the flight.
    if (rejectWhileFlying()) {
        return true;
    }
    new EquipMessage(selectedSkillId, slot).send();
    clearEquipSelection();
    return true;
}

// equipIntoTarget sends the equip for a book opened from an empty slot
// (R27/R37), through the same locks as every other equip. The book stays the
// player's: on desktop it stays open beside the slots, on the phone it hands
// the screen back to where the slot lives, as a selection does.
function equipIntoTarget(skillId: number, category: SkillCategory, slot: number) {
    Spellbook.clearTargetSlot();
    selectedSkillId = skillId;
    tryEquipPending(category, slot);
    // A refused equip (combat, flight) leaves the pick behind: drop it, the
    // banner already said why.
    if (selectedSkillId !== null) {
        clearEquipSelection();
    }
    if (Mobile.isMobile()) {
        if (category === 'passive') {
            MobileMenu.openSheet();
        } else {
            Spellbook.close();
        }
    }
}

// openBookForSlot is an empty slot's click with nothing picked (R27/R37).
function openBookForSlot(category: SkillCategory, slot: number) {
    Spellbook.openOn(category as Spellbook.SpellbookTab, slot);
}

// cancelEquipSelection drops a pending selection from outside the panel
// (Controls binds it to Escape). Without an escape hatch a pending skill the
// player changed their mind about keeps swallowing every slot hotkey press.
export function cancelEquipSelection() {
    if (selectedSkillId === null) {
        return;
    }
    clearEquipSelection();
}

function setupAuraLoadout() {
    auraLoadoutElement = document.getElementById('auraLoadout');
    auraSlotListElement = document.getElementById('auraSlotList');
    attachSkillTooltips(auraSlotListElement, skillLevelOf);
    auraSlotListElement.addEventListener('pointerdown', (e) => {
        const li = (e.target as HTMLElement).closest('li') as HTMLElement;
        if (!li || li.dataset.slot === undefined) return;
        const slot = Number(li.dataset.slot);

        if (tryEquipPending('aura', slot)) return;

        if (e.button === 0 && slotClickAction('aura', currentAuraSlots[slot] ?? 0) === 'open-book') {
            openBookForSlot('aura', slot);
            return;
        }
        toggleAuraSlot(slot);
    });
}

// toggleAuraSlot activates the given aura slot, or deactivates the aura when
// the slot is already active (→ Nothing). Empty slots (skill id 0) do
// nothing. The highlight set here is optimistic (instant feedback); the
// server-authoritative active_aura_slot overwrites it every tick
// (updateActiveAuraSlot), and the on-character ring follows
// Character.active_skill_id. Shared by slot clicks and hotkeys 1–3.
function toggleAuraSlot(slot: number) {
    if (rejectWhileFlying()) {
        return;
    }
    if (currentAuraSlots[slot] === 0 || currentAuraSlots[slot] === undefined) {
        return;
    }

    const input = new InputMessage();
    if (activeSlotIndex === slot) {
        input.activeAuraSlot = DEACTIVATE_AURA_SLOT;
        input.send();
        pendingSlot = null;
        pendingSlotUntil = Date.now() + PENDING_SLOT_GRACE_MS;
        clearActiveSlotHighlight();
    } else {
        input.activeAuraSlot = slot;
        input.send();
        pendingSlot = slot;
        pendingSlotUntil = Date.now() + PENDING_SLOT_GRACE_MS;
        setActiveSlotHighlight(slot);
    }
}

// Optimistic-highlight grace (C2 PO finding 2026-07-17): after a slot click,
// snapshots still carry the OLD active slot for a tick or two — blindly
// applying them made the selector flicker old→new. During the grace window,
// authoritative values that don't confirm the pending choice are ignored;
// confirmation or expiry ends the window (expiry = the command really was
// lost, so the server value wins again).
let pendingSlot: number | null | undefined = undefined;
let pendingSlotUntil = 0;
const PENDING_SLOT_GRACE_MS = 400;

// hotkeyAuraSlot is the keyboard entry point (Controls, keys 1–3). With a
// skill selected in the spellbook the key BINDS instead of activating —
// decision 6's "click skill → press slot key" half.
export function hotkeyAuraSlot(slot: number) {
    if (tryEquipPending('aura', slot)) return;
    toggleAuraSlot(slot);
}

// hotkeyCooldownSlot is the keyboard entry point (Controls, Q/E/F); binds a
// pending cooldown skill before it fires anything, like hotkeyAuraSlot.
export function hotkeyCooldownSlot(slot: number) {
    if (tryEquipPending('cooldown', slot)) return;
    activateCooldownSlot(slot);
}

function setupPassiveLoadout() {
    passiveLoadoutElement = document.getElementById('passiveLoadout');
    passiveSlotListElement = document.getElementById('passiveSlotList');
    passiveHintElement = document.getElementById('passiveHint');
    attachSkillTooltips(passiveSlotListElement, skillLevelOf);
    passiveSlotListElement.addEventListener('pointerdown', (e) => {
        const li = (e.target as HTMLElement).closest('li') as HTMLElement;
        if (!li || li.dataset.slot === undefined) return;
        const slot = Number(li.dataset.slot);

        // Passives have no activate branch: all equipped passives are always
        // on. A pending pick equips; with nothing picked an empty slot opens
        // the book (R27) and a filled one empties (R28). No slot hotkey exists
        // for them, so passives stay click-only.
        if (tryEquipPending('passive', slot)) return;

        // The two new actions answer the primary button only: a right or
        // middle click on a slot must not empty it or open the book.
        if (e.button !== 0) return;
        const occupant = currentPassiveSlots[slot] ?? 0;
        if (slotClickAction('passive', occupant) === 'open-book') {
            openBookForSlot('passive', slot);
            return;
        }
        if (rejectEquipInCombat() || rejectWhileFlying()) return;
        new EquipMessage(occupant, slot, true).send();
    });
}

function setupCooldownLoadout() {
    cooldownLoadoutElement = document.getElementById('cooldownLoadout');
    cooldownSlotListElement = document.getElementById('cooldownSlotList');
    attachSkillTooltips(cooldownSlotListElement, skillLevelOf);
    cooldownSlotListElement.addEventListener('pointerdown', (e) => {
        const li = (e.target as HTMLElement).closest('li') as HTMLElement;
        if (!li || li.dataset.slot === undefined) return;
        const slot = Number(li.dataset.slot);

        // Equip branch: a pending cooldown skill installs into this slot.
        if (tryEquipPending('cooldown', slot)) return;

        // An empty slot with nothing picked opens the book on its tab (R37).
        if (e.button === 0 && slotClickAction('cooldown', currentCooldownSlots[slot] ?? 0) === 'open-book') {
            openBookForSlot('cooldown', slot);
            return;
        }

        // Activate branch: clicking an occupied, ready slot fires it — the
        // same wire signal as the hotkeys. The server re-validates anyway.
        activateCooldownSlot(slot);
    });
}

// activateCooldownSlot fires an occupied, ready cooldown slot. Shared by
// slot clicks and the Q/E/F hotkeys; the server re-validates every request.
function activateCooldownSlot(slot: number) {
    if (rejectWhileFlying()) return;
    if ((currentCooldownSlots[slot] ?? 0) === 0) return;
    if ((currentCooldownRemaining[slot] ?? 0) > 0) return;
    const input = new InputMessage();
    input.cooldownActivations = [slot];
    input.send();
}

// setActiveSlotHighlight marks one slot active in the panel (optimistic, client-side).
function setActiveSlotHighlight(slot: number) {
    activeSlotIndex = slot;
    if (!auraSlotListElement) return;
    auraSlotListElement.querySelectorAll('.auraSlot').forEach(el => el.classList.remove('activeSlot'));
    const li = auraSlotListElement.querySelector(`.auraSlot[data-slot="${slot}"]`);
    if (li) li.classList.add('activeSlot');
}

// clearActiveSlotHighlight drops the active-slot highlight (optimistic Nothing state).
function clearActiveSlotHighlight() {
    activeSlotIndex = null;
    if (!auraSlotListElement) return;
    auraSlotListElement.querySelectorAll('.auraSlot').forEach(el => el.classList.remove('activeSlot'));
}

// While a spellbook selection is pending, any key that is not a legal bind for
// it clears the selection (intake round 7 item 9) — movement excepted, so
// repositioning never costs the selection. This must stay a WHITELIST, not
// clear-on-anything: the slot hotkeys are rAF-sampled by Controls, so this
// keydown handler runs before the "1" that should BIND the pending aura is
// ever sampled — clearing here would kill the equip the key was pressed for.
const MOVEMENT_KEY_CODES = new Set(
    ['KeyW', 'KeyA', 'KeyS', 'KeyD', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight']);
const BIND_KEY_CODES: { [category in SkillCategory]: Set<string> } = {
    aura: new Set(['Digit1', 'Digit2', 'Digit3']),
    cooldown: new Set(['KeyQ', 'KeyR', 'KeyF']),
    passive: new Set(), // passives bind by click only — every non-movement key clears
    camp: new Set(), // a campfire trait never binds (plan-campfire-traits D5)
    character: new Set(), // nor does a character entry (plan-character-entries D1)
};

function setupPendingSelectionEscape() {
    window.addEventListener('keydown', (e: KeyboardEvent) => {
        if (selectedSkillId === null) return;
        // Typing (chat, console) is not slot input.
        const target = e.target as HTMLElement;
        if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA')) return;
        // A bare modifier is not a button press in this flow.
        if (e.key === 'Shift' || e.key === 'Control' || e.key === 'Alt' || e.key === 'Meta') return;
        if (MOVEMENT_KEY_CODES.has(e.code)) return;
        if (BIND_KEY_CODES[skillCategory(selectedSkillId)].has(e.code)) return;
        clearEquipSelection();
    });
}

function clearEquipSelection() {
    selectedSkillId = null;
    spellbookListElement.querySelectorAll('li').forEach(el => el.classList.remove('selected'));
    auraLoadoutElement.classList.remove('hasPendingSkill');
    passiveLoadoutElement.classList.remove('hasPendingSkill');
    cooldownLoadoutElement.classList.remove('hasPendingSkill');
}

// Previous tick's spellbook contents, used to detect fresh unlocks for the
// one-shot glow. null = no baseline yet — the first snapshot after load
// establishes it without glow, even when it's empty. Empty is a real state
// (peasant start owns nothing), so it must NOT double as the sentinel:
// otherwise the first skill ever learned (Harvest) reads as the baseline
// and its unlock banner is swallowed.
let knownSpellbookIds: number[] | null = null;
// Previous tick's per-skill levels, parallel to knownSpellbookIds; level
// changes trigger a list rebuild but never the unlock glow.
let knownSpellbookLevels: number[] = [];
// Previous tick's unspent point count. Part of the rebuild key since the +
// buttons grey on affordability (L9): a level-up hands out a point without
// touching ids or levels, and the buttons it makes affordable would otherwise
// stay greyed until the next unrelated spellbook change.
let knownSpellbookPoints = -1;

function sameIds(a: number[], b: number[]) {
    return a.length === b.length && a.every((id, i) => id === b[i]);
}

// updateSkillPointsDisplay keeps the open buttons' badges and the panel's
// hasPoints class (which lights up the spend buttons) in sync with the server
// count. Since C3 the buttons carry the class too, for the glow that says there
// is something to spend while the book is shut.
function updateSkillPointsDisplay(points: number) {
    currentSkillPoints = points;
    // The hover tooltips show their next-level preview only while the point is
    // there to spend, so they need the same live count the + buttons grey on.
    // Pushed rather than pulled: SkillTooltip cannot import this module back.
    setAvailableSkillPoints(points);
    for (const badge of skillPointsBadgeElements) {
        badge.textContent = t('spellbook.points-badge', {points});
        badge.classList.toggle('hidden', points <= 0);
    }
    for (const pill of skillPointsPillElements) {
        pill.textContent = t('spellbook.skill-points-pill', {points});
        pill.classList.toggle('hidden', points <= 0);
    }
    if (skillPointsTextElement) {
        skillPointsTextElement.textContent = t('spellbook.skill-points.text', {points});
    }
    refreshOpenButtonGlow();
    document.getElementById('spellbook').classList.toggle('hasPoints', points > 0);
}

// The open buttons glow while EITHER pool has something to spend (PO
// 2026-11-15, CT2): a campfire point waits in the same book. `#spellbook
// .hasPoints` stays ability-only - it is what undims #spellbookList's +.
function refreshOpenButtonGlow() {
    for (const button of spellbookButtonElements) {
        button.classList.toggle('hasPoints', currentSkillPoints > 0 || currentCampPoints > 0);
    }
}

function setupCampTraits() {
    campTraitListElement = document.getElementById('campTraitList');
    campPointsTextElement = document.getElementById('campPointsText');
    campPointsBadgeElements = [...document.querySelectorAll('.campPointsBadge')] as HTMLElement[];
    if (!campTraitListElement) {
        return;
    }
    attachSkillTooltips(campTraitListElement, skillLevelOf);
    // + and − only: a trait is never equipped (D5), so a row press selects
    // nothing. The server re-validates every request (pool, cap, floor).
    campTraitListElement.addEventListener('pointerdown', (e) => {
        const target = e.target as HTMLElement;
        const li = target.closest('li') as HTMLElement;
        if (!li || !li.dataset.skillId) return;
        const id = Number(li.dataset.skillId);
        const button = target.closest('.spendBtn, .unspendBtn');
        if (!button || button.classList.contains('inactive')) return;
        new SpendSkillPointMessage(id, button.classList.contains('unspendBtn')).send();
    });
    setupRespecButton(document.getElementById('campRespecButton'), true);
}

// Both Resets share the points strip (PF3 F4), so one delegated hover serves
// them. The game tooltip, never a native title (PO 2026-08-03, 2026-10-23).
function setupRespecTooltips() {
    const strip = document.getElementById('spellbookStrip');
    if (!strip) {
        return;
    }
    attachTooltips(strip, '#respecButton, #campRespecButton', (entry) => showTooltip(entry, entry.id === 'campRespecButton'
        ? {
            title: t('spellbook.respec.label'),
            subtitle: t('tooltip.category.camp'),
            description: t('spellbook.camp-respec.tooltip'),
            lines: [],
        }
        : {
            title: t('spellbook.respec.label'),
            subtitle: '',
            description: t('spellbook.respec.title'),
            lines: [],
        }));
}

// updateCampPoints is called every tick with the unspent campfire points
// (plan-campfire-traits D4, ungated on the wire). Cheap when nothing moved:
// renderCampTraits keys its rebuild.
export function updateCampPoints(points: number) {
    currentCampPoints = points;
    // The DOM only when the count moves; -1 at start so the first 0 renders.
    if (points !== renderedCampPoints) {
        renderedCampPoints = points;
        setAvailableCampPoints(points);
        if (campPointsTextElement) {
            campPointsTextElement.textContent = t('spellbook.camp-points.text', {points});
        }
        for (const badge of campPointsBadgeElements) {
            badge.textContent = t('spellbook.camp-points-badge', {points});
            badge.classList.toggle('hidden', points <= 0);
        }
        refreshOpenButtonGlow();
    }
    renderCampTraits();
}

// renderCampTraits lists every trait the CATALOG holds (D5: all six, at 0
// when unbought), not the spellbook's entries. Levels come from
// currentSkillLevels, which updateSpellbook keeps. A row has the ability
// row's anatomy (token, .skillName, − level +) so it reads as one book.
function renderCampTraits() {
    if (!campTraitListElement) return;
    const traits = campTraits();
    const key = `${currentCampPoints}|` + traits.map((def) => `${def.id}:${skillLevelOf(def.id)}`).join(',');
    if (key === knownCampTraitKey) return;
    knownCampTraitKey = key;

    campTraitListElement.innerHTML = '';
    for (const def of traits) {
        const level = skillLevelOf(def.id);
        const li = document.createElement('li');
        li.dataset.skillId = String(def.id);
        li.dataset.category = 'camp';
        li.appendChild(createIconToken(skillIcon(def.id), def.displayName, skillPackIcon(def.id)));

        const name = document.createElement('span');
        name.className = 'skillName';
        name.textContent = def.displayName;
        li.appendChild(name);

        const controls = document.createElement('span');
        controls.className = 'skillControls';
        const unspendBtn = document.createElement('button');
        unspendBtn.className = 'unspendBtn';
        unspendBtn.textContent = '−';
        // ⚑ The floor of a GRANTED trait (R22: a free level 1) is not on the
        // wire; no content grants one today, so 0 is the floor the client
        // knows, and the server refuses anything below the real one.
        unspendBtn.classList.toggle('inactive', level <= 0);
        controls.appendChild(unspendBtn);

        const levelBadge = document.createElement('span');
        levelBadge.className = 'skillLevel';
        levelBadge.textContent = `${level}/${def.maxLevel}`;
        controls.appendChild(levelBadge);

        // A flat 1 point a level (R5), so the + never prints a cost.
        const spendBtn = document.createElement('button');
        spendBtn.className = 'spendBtn';
        spendBtn.textContent = '+';
        spendBtn.classList.toggle('inactive', level >= def.maxLevel || currentCampPoints < 1);
        controls.appendChild(spendBtn);
        li.appendChild(controls);

        campTraitListElement.appendChild(li);
    }
    // The tab shows once the pane has rows (the catalog can land after the
    // first snapshot), so the structure re-reads them.
    Spellbook.refresh();
}

// updateSpellbook is called every tick in PLAYING state with the full list of
// discovered skill IDs, their levels (positionally parallel), and the unspent
// point count. An empty id array clears the list. Rebuilds the DOM only when
// ids or levels actually changed, so the unlock animation is not restarted by
// the per-tick calls.
export function updateSpellbook(ids: number[], levels: number[], points: number) {
    if (!spellbookListElement) return;
    updateSkillPointsDisplay(points);
    if (knownSpellbookIds !== null
        && sameIds(ids, knownSpellbookIds) && sameIds(levels, knownSpellbookLevels)
        && points === knownSpellbookPoints) return;

    const isBaseline = knownSpellbookIds === null;
    const known = new Set(knownSpellbookIds ?? []);
    let anyUnlock = false;
    // The breadcrumb trail's input (UI pass C4b), and since 2026-09-06 the
    // row glow's too - Spellbook plays it off the unseen set, so this diff is
    // the ONE source of "new": it is what makes the join/respawn baseline
    // all-seen, and a second one computed anywhere else would lose that
    // property the first time the two disagreed.
    const newlyUnlocked: number[] = [];

    const entries = ids.map((id, i) => ({id, level: levels[i] ?? 1}));
    currentSkillLevels.clear();
    for (const {id, level} of entries) {
        currentSkillLevels.set(id, level);
    }
    const sections: { category: string, title: string }[] = [
        {category: 'aura', title: t('skill-kind.auras')},
        {category: 'passive', title: t('skill-kind.passives')},
        {category: 'cooldown', title: t('skill-kind.cooldowns')},
        // Permanent entries (plan-character-entries D7): no slot, no level to
        // buy, so no spend controls and no equip selection below.
        {category: 'character', title: t('skill-kind.character')},
    ];

    spellbookListElement.innerHTML = '';
    for (const section of sections) {
        const sectionEntries = entries.filter(e => skillCategory(e.id) === section.category);
        // Empty sections stay invisible — among other things this avoids
        // hinting at not-yet-discovered content (zero-hint policy).
        if (sectionEntries.length === 0) continue;

        const header = document.createElement('li');
        header.className = 'sectionHeader';
        header.textContent = section.title;
        spellbookListElement.appendChild(header);

        for (const {id, level} of sectionEntries) {
            const maxLevel = skillMaxLevel(id);

            const li = document.createElement('li');
            li.dataset.skillId = String(id);
            // The row's own category, stamped so Spellbook.ts can tab and page
            // the list without a second lookup into the skills catalog.
            li.dataset.category = section.category;

            // The icon token (UI pass C4) sits BEFORE the name. Prepending a
            // span changes no selector the verify suite uses - `.skillName`,
            // `.spendBtn` and the row's own dataset all stay where they were -
            // which is why the 32-script sweep survives this chunk untouched.
            const displayName = skillDisplayName(id);
            li.appendChild(createIconToken(skillIcon(id), displayName, skillPackIcon(id)));

            const name = document.createElement('span');
            name.className = 'skillName';
            name.textContent = displayName;
            li.appendChild(name);

            if (section.category === 'character') {
                if (!isBaseline && !known.has(id)) {
                    anyUnlock = true;
                    newlyUnlocked.push(id);
                }
                spellbookListElement.appendChild(li);
                continue;
            }

            const controls = document.createElement('span');
            controls.className = 'skillControls';

            const unspendBtn = document.createElement('button');
            unspendBtn.className = 'unspendBtn';
            unspendBtn.textContent = '−';
            unspendBtn.classList.toggle('inactive', level <= 1);
            controls.appendChild(unspendBtn);

            const levelBadge = document.createElement('span');
            levelBadge.className = 'skillLevel';
            levelBadge.textContent = `${level}/${maxLevel}`;
            controls.appendChild(levelBadge);

            // The + button shows what the NEXT level costs and greys when it
            // cannot be afforded (L9). Before the D10 curve every level cost
            // one point, so "you have points" and "you can buy this" were the
            // same question and the button only ever greyed at the cap — an
            // unaffordable spend was refused server-side with a log line the
            // player never saw. With a variable cost that silence would be the
            // normal case, not an edge one.
            const nextCost = skillPointCost(maxLevel, level + 1);
            const spendBtn = document.createElement('button');
            spendBtn.className = 'spendBtn';
            spendBtn.textContent = level >= maxLevel ? '+' : `+${nextCost}`;
            spendBtn.classList.toggle('inactive', level >= maxLevel || points < nextCost);
            if (level < maxLevel) {
                spendBtn.title = t('spellbook.spend-cost.title', {cost: nextCost});
            }
            controls.appendChild(spendBtn);

            li.appendChild(controls);

            if (selectedSkillId === id) {
                li.classList.add('selected');
            }
            if (!isBaseline && !known.has(id)) {
                anyUnlock = true;
                newlyUnlocked.push(id);
                // The discovery banner is now server-authored (it carries the
                // unlock source — plan-unlock-attribution.md) and arrives on the
                // EntityMessage/Unlock channel. Here we only record the
                // discovery and drive the unlockPulse below; level changes and
                // the join/respawn baseline still never pulse. ⚑ No `.unlocked`
                // stamp on the row any more - a stamped one-shot replays on
                // every display toggle; Spellbook.applyTrail PLAYS it instead.
            }
            spellbookListElement.appendChild(li);
        }
    }

    if (anyUnlock) {
        playCssAnimation(document.getElementById('spellbook'), 'unlockPulse');
        // The same one-shot on the WAY IN while the book is shut (feedback
        // 2026-09-02, ruled B): the panel's own flash is invisible by
        // construction then, and the C4b trail alone read as "no VFX". Only
        // on the entry points that are actually on screen - on the phone the
        // desktop button is display:none and the sheet's row is hidden until
        // the sheet opens; an animation on a hidden element fires no events,
        // so the class would linger and the flash would fire whenever the
        // element next became visible, at an unbounded delay.
        if (!Spellbook.isOpen()) {
            const menuButton = document.getElementById('mobileMenuButton');
            for (const button of [...spellbookButtonElements, menuButton]) {
                if (button && button.getClientRects().length > 0) {
                    playCssAnimation(button, 'unlockPulse');
                }
            }
        }
    }

    // Recording only - the refresh below is what puts the trail on screen.
    Spellbook.noteUnlocked(newlyUnlocked);

    // The rows are new objects, so the tab and the page have to be re-applied
    // to them (the selectedSkillId discipline above, one level up). The page
    // index clamps in there - a respec can shorten the list under the reader.
    Spellbook.refresh();

    knownSpellbookIds = ids.slice();
    knownSpellbookLevels = levels.slice();
    knownSpellbookPoints = points;

    // A bought or refunded trait arrives as a spellbook level change.
    renderCampTraits();
}

// updateActiveAuraSlot applies the server-authoritative active aura slot
// (GameState.active_aura_slot) each tick; -1 = Nothing. It overwrites the
// optimistic click highlight within a tick, making the server the source of
// truth for the panel from spawn on.
export function updateActiveAuraSlot(slot: number) {
    serverActiveAuraSlot = slot;
    if (pendingSlot !== undefined) {
        const server: number | null = slot >= 0 ? slot : null;
        if (server === pendingSlot || Date.now() > pendingSlotUntil) {
            pendingSlot = undefined;
        } else {
            // Stale tick during the click grace window — keep the optimistic
            // highlight instead of flickering back.
            return;
        }
    }
    if (slot >= 0) {
        setActiveSlotHighlight(slot);
    } else {
        clearActiveSlotHighlight();
    }
}

// renderSlotToken keeps a slot's glyph (UI pass C5) in sync with the skill it
// holds, and owns `data-skill-id` — the attribute the tooltips resolve against
// and the one the empty-slot dim is keyed off in CSS.
//
// ⚑ It RIDES A DIFF. All three loadout paths run once per snapshot (~30/s), and
// rebuilding an inline SVG that often is pure churn: the token is replaced only
// when the slot actually changes hands. The one extra trigger is the catalog
// arriving late — a token built before /skills answered is a letter fallback,
// and without the second condition it would stay a letter for the session.
function renderSlotToken(li: HTMLElement, skillId: number) {
    const next = String(skillId);
    const existing = li.querySelector(':scope > .ink-token');
    const stale = !!existing
        && existing.classList.contains('letterFallback')
        && hasGlyph(skillIcon(skillId), skillPackIcon(skillId));
    if (li.dataset.skillId === next && !stale) {
        return;
    }
    li.dataset.skillId = next;
    existing?.remove();
    if (skillId !== 0) {
        li.insertBefore(createIconToken(skillIcon(skillId), skillDisplayName(skillId), skillPackIcon(skillId)),
            li.firstChild);
    }
}

function setupBuffTray() {
    buffTrayElement = document.getElementById('buffTray');
    if (!buffTrayElement) return;
    buffBeneficialBox = buffTrayElement.querySelector('.buffBox.beneficial');
    buffHarmfulBox = buffTrayElement.querySelector('.buffBox.harmful');
    // Desktop: hover, the loadout slots' wiring (D12); the MouseManager
    // pointerdown gotcha does not touch hover. Phone: a held press of 500 ms
    // [PLACEHOLDER] opens it and lifting closes it (D12, C3).
    attachTooltips(buffTrayElement, '.buffCircle', showBuffCircleTooltip, Mobile.isMobile() ? 500 : undefined);
    // The phone puts the tray under the Focus/XP bars (D8, D21). Moved into
    // #vitalSigns so it follows the bars' height wherever the rem/vh sizing
    // lands them, instead of a top offset that would have to repeat it.
    if (Mobile.isMobile()) {
        document.getElementById('vitalSigns')?.appendChild(buffTrayElement);
    }
}

function buffTenantOf(circle: HTMLElement): Tenant | undefined {
    const key = circle.dataset.key;
    for (const t of [...buffTray.beneficial, ...buffTray.harmful, ...buffAlwaysOn.beneficial, ...buffAlwaysOn.harmful]) {
        if (t.key === key) return t;
    }
    return undefined;
}

// The level the tooltip scales to (plan-buff-tray.md §3.4, Q1 as proposed):
// the own spellbook level for the player's own skills, and skillLevelOf's
// fallback of 1 for a skill cast by someone else, which the client never
// knows the level of. A campfire rest buff is the exception: the server sends
// the level it was granted at (the camp owner's, plan-campfire-traits CT3).
function showBuffCircleTooltip(circle: HTMLElement) {
    const tenant = buffTenantOf(circle);
    if (!tenant) {
        hideTooltip();
        return;
    }
    showEffectTooltip(circle, tenant.skillId, tooltipLevel(tenant, skillLevelOf(tenant.skillId)), buffTimeLine(tenant));
}

// The tooltip's time line (§9 P6). A circle an aura keeps up has no countdown
// to name while the aura holds it (PO look 2026-10-04), so it says so; once
// the aura lets go, and for every timed circle, it is the seconds left.
function buffTimeLine(tenant: Tenant): string {
    if (tenant.permanent) {
        return 'permanent';
    }
    if (tenant.sustained && tenant.leavingAt === undefined) {
        return 'while in range';
    }
    return `${secondsLeft(tenant, buffTrayTick)} s left`;
}

// "Is this skill an aura?" for BuffTray's sustained rule. Asked of the
// definition, not skillCategory(): that accessor falls back to 'aura' while
// the catalog is still in flight, which would call every circle sustained.
function isAuraSkill(skillId: number): boolean {
    return skillDefinition(skillId)?.category === 'aura';
}

/**
 * Repaint the buff tray from this snapshot (plan-buff-tray.md C2).
 *
 * Runs on EVERY snapshot like updateCooldownLoadout, and for the same reason:
 * the wedges count down off the tick. `effects` is undefined on a tick
 * without the owner block (the set is unchanged and only ages) and [] when
 * the block rode with nothing on the player (BuffTray.ts header). The DOM
 * changes only when the tenant set does; a quiet tick costs one custom
 * property per circle.
 */
export function updateBuffTray(effects: OwnEffectData[] | undefined, tick: number) {
    if (!buffBeneficialBox || !buffHarmfulBox) return;
    buffTrayTick = tick;
    applyOwnEffects(buffTray, effects, tick, isAuraSkill);
    const activeAura = serverActiveAuraSlot >= 0 ? (currentAuraSlots[serverActiveAuraSlot] ?? 0) : 0;
    buffAlwaysOn = alwaysOnTenants(activeAura, currentPassiveSlots, skillDefinition, skillLevelOf);
    updatePassiveHint();
    // Timed first, so the always-on circles sit at the OUTER end of each box (P5).
    renderBuffBox(buffBeneficialBox, [...buffTray.beneficial, ...buffAlwaysOn.beneficial], tick);
    renderBuffBox(buffHarmfulBox, [...buffTray.harmful, ...buffAlwaysOn.harmful], tick);

    // A tooltip open on a circle follows the countdown: re-rendered only when
    // its time line would change, and closed when its circle has gone.
    const anchor = tooltipAnchor();
    if (anchor && anchor.classList.contains('buffCircle')) {
        const tenant = buffTenantOf(anchor);
        if (!tenant || !anchor.isConnected) {
            hideTooltip();
        } else if (anchor.dataset.timeLine !== buffTimeLine(tenant)) {
            showBuffCircleTooltip(anchor);
        }
    }
}

// renderBuffBox makes `box`'s children match `tenants` in order (newest first,
// which the stylesheet puts at the inner end). A known key keeps its element,
// a new one gets a fresh circle inserted at its index, and whatever is left
// past the end has left the set. Then every circle takes its wedge angle.
function renderBuffBox(box: HTMLElement, tenants: Tenant[], tick: number) {
    for (let i = 0; i < tenants.length; i++) {
        const t = tenants[i];
        let el = box.children[i] as HTMLElement | undefined;
        if (!el || el.dataset.key !== t.key) {
            const existing = box.querySelector(`:scope > [data-key="${t.key}"]`) as HTMLElement | null;
            el = existing ?? createBuffCircle(t);
            box.insertBefore(el, box.children[i] ?? null);
        }
        // The same late-catalog repair renderSlotToken makes: a circle built
        // before /skills answered is a letter until the glyph can be drawn.
        const token = el.querySelector(':scope > .ink-token');
        if (token?.classList.contains('letterFallback') && hasGlyph(skillIcon(t.skillId), skillPackIcon(t.skillId))) {
            token.replaceWith(createBuffToken(t.skillId));
        }
        el.classList.toggle('harmful', t.harmful);
        // Read by the verify suite: a circle an aura keeps up, one whose aura
        // has let go and that is sweeping out (the server no longer has it),
        // and an always-on one.
        el.classList.toggle('sustained', t.sustained);
        el.classList.toggle('leaving', t.leavingAt !== undefined);
        el.classList.toggle('permanent', t.permanent === true); // an always-on circle (D9)
        el.dataset.kinds = String(t.kinds);
        el.style.setProperty('--gone', `${((1 - fractionLeft(t, tick)) * 360).toFixed(1)}deg`);
    }
    while (box.children.length > tenants.length) {
        box.lastElementChild!.remove();
    }
}

function createBuffToken(skillId: number): HTMLElement {
    return createIconToken(skillIcon(skillId), skillDisplayName(skillId), skillPackIcon(skillId));
}

function createBuffCircle(t: Tenant): HTMLElement {
    const el = document.createElement('div');
    el.className = 'buffCircle';
    el.dataset.key = t.key;
    el.dataset.skillId = String(t.skillId);
    el.dataset.skillName = skillDisplayName(t.skillId);
    el.dataset.caster = String(t.caster);
    el.appendChild(createBuffToken(t.skillId));
    const sweep = document.createElement('span');
    sweep.className = 'buffSweep';
    el.appendChild(sweep);
    return el;
}

export function updateAuraLoadout(slots: number[]) {
    if (!auraSlotListElement) return;
    currentAuraSlots = slots;
    for (let i = 0; i < slots.length; i++) {
        const li = auraSlotListElement.querySelector(`.auraSlot[data-slot="${i}"]`) as HTMLElement;
        if (!li) continue;
        const label = li.querySelector('.slotLabel') as HTMLElement;
        label.textContent = slots[i] !== 0 ? skillDisplayName(slots[i]) : t('hud.slot.empty');
        renderSlotToken(li, slots[i]);
        // Re-apply the optimistic highlight after the per-tick text re-render.
        // Never highlight an empty slot (guards against a slot emptied while active).
        li.classList.toggle('activeSlot', activeSlotIndex === i && slots[i] !== 0);
    }
}

// updatePassiveLoadout renders the server-authoritative passive slot contents.
// No active state — all equipped passives are always on.
//
// ⚑ Since C5 the name goes on `.slotLabel`, not the li's bare textContent (D1
// normalised the passive slots onto the family's contract). Writing textContent
// on the li would ALSO wipe the icon token out of it once per snapshot.
export function updatePassiveLoadout(slots: number[]) {
    currentPassiveSlots = slots;
    if (!passiveSlotListElement) return;
    for (let i = 0; i < slots.length; i++) {
        const li = passiveSlotListElement.querySelector(`.passiveSlot[data-slot="${i}"]`) as HTMLElement;
        if (!li) continue;
        const label = li.querySelector('.slotLabel') as HTMLElement;
        label.textContent = slots[i] !== 0 ? skillDisplayName(slots[i]) : t('hud.slot.empty');
        renderSlotToken(li, slots[i]);
    }
}

// updatePassiveHint shows the first-passive hint (R27) while the player owns a
// passive and has none slotted: the first passive slot pulses (.hintPulse,
// the breadcrumb trail's look under its own name: `.breadcrumb` means "an
// unseen spell this way") and the bubble shows. On the phone the slots sit in the ☰ sheet, so
// the ☰ pulses while the sheet is shut (R38). Runs on every snapshot from
// updateBuffTray, so the sheet opening or shutting is picked up a tick later.
function updatePassiveHint() {
    if (!passiveSlotListElement) return;
    const on = showsPassiveHint(knownSpellbookIds ?? [], currentPassiveSlots,
        (id) => skillCategory(id) === 'passive');
    passiveSlotListElement.querySelector('.passiveSlot[data-slot="0"]')?.classList.toggle('hintPulse', on);
    passiveHintElement?.classList.toggle('hidden', !on);
    setMenuBreadcrumb('passive-hint', on && Mobile.isMobile() && !MobileMenu.isOpen());
}

// updateCooldownLoadout renders the server-authoritative cooldown slots and
// their remaining time (ticks × the server tick interval), which doubles as the
// fired/ready state.
/**
 * Repaint the cooldown bar.
 *
 * ⚑ `slots` is optional because the slot vector is CHANGE-ONLY on the wire
 * since plan-server-performance.md chunk 3, while `remainingTicks` is not (its
 * L3 exemption: it moves every tick a cooldown runs). Passing undefined means
 * "the loadout did not change" and reuses the cached slots — which is what
 * keeps this path running on EVERY snapshot, as the sweep below requires.
 * Gating the whole call on the slots arriving froze the countdown and the
 * conic wedge at whatever they read when the loadout last changed.
 */
export function updateCooldownLoadout(slots: number[] | undefined, remainingTicks: number[]) {
    if (!cooldownSlotListElement) return;
    if (slots !== undefined) {
        currentCooldownSlots = slots;
    }
    slots = currentCooldownSlots;
    currentCooldownRemaining = remainingTicks;
    for (let i = 0; i < slots.length; i++) {
        const li = cooldownSlotListElement.querySelector(`.cooldownSlot[data-slot="${i}"]`) as HTMLElement;
        if (!li) continue;
        const label = li.querySelector('.slotLabel') as HTMLElement;
        const cd = li.querySelector('.cdRemaining') as HTMLElement;
        label.textContent = slots[i] !== 0 ? skillDisplayName(slots[i]) : t('hud.slot.empty');
        renderSlotToken(li, slots[i]);
        const remaining = remainingTicks[i] ?? 0;
        // Whole seconds, the board's "4s": the digits sit INSIDE a 52px circle
        // now, where a tenths place is noise the player cannot act on.
        cd.textContent = remaining > 0
            ? t('hud.slot.cooldown-seconds', {secs: Math.ceil(remaining * Constants.SERVER_TICKRATE / 1000)}) : '';
        // The digits render at glyph scale, where three tabular characters is
        // what a 46px inner circle holds. The catalog's longest cooldowns run to
        // four ("140s" for Call for Aid), so those step down a size. Keyed off
        // the string that was just written rather than off the tick count: the
        // thing that has to fit is the rendered text.
        cd.classList.toggle('longCd', cd.textContent.length > 3);
        li.classList.toggle('onCooldown', remaining > 0);
        // The conic wedge (C5). No rAF and no second clock: this path already
        // runs on every snapshot, and the fraction comes from the pure
        // CooldownSweep memory rather than a catalog-derived duration.
        li.style.setProperty('--cd-sweep',
            `${(sweepFraction(cooldownSweep, i, slots[i], remaining) * 360).toFixed(1)}deg`);
    }
}

