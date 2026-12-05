import {t} from '../../localization/logic/Locale';
import {Character} from '../../game-objects/logic/Character';
import {hpToDisplay} from '../../game-objects/logic/_GameObject';
import {StatusEffect} from '../../game-objects/logic/StatusEffect';
import {Controls} from '../../controls/logic/Controls';
import {Camera} from '../../camera/logic/Camera';
import {DamageState, VitalSigns, VitalSignValues} from '../../vital-signs/logic/VitalSigns';
import {isDefined} from '../../common/logic/Utils';
import * as HUD from '../../user-interface/HUD/logic/HUD';
import * as AppearancePanel from '../../user-interface/HUD/logic/AppearancePanel';
import * as AlertBanner from '../../user-interface/alert-banner/logic/AlertBanner';
import {MiniMap} from '../../map/logic/MiniMap';
import {PlayerCreatedEvent, PlayerDamagedEvent} from '../../core/logic/Events';
import * as DarknessOverlay from '../../darkness/logic/DarknessOverlay';
import {setLocalPlayerLevel} from '../../../client-data/Mobs';
import {BRAND, LEVEL_UP_GOLD} from '../../../client-data/Theme';
import {setLocalPlayerMaxHealth} from '../../../client-data/Skills';
import {shieldBarSegments} from '../../game-objects/logic/ShieldBarMath';
import * as Flight from '../../flight/logic/Flight';
import * as SkillFx from '../../skill-fx/logic/SkillFx';
import {playUi} from '../../audio/logic/UiSounds';
import './PlayerJuice';

export class Player {
    character: Character;
    controls: Controls;
    camera: Camera;
    vitalSigns: VitalSigns;
    private readonly miniMap: MiniMap;
    private lastLevel: number | null = null;

    /** The level the server last sent; null before the first snapshot. */
    get level(): number | null {
        return this.lastLevel;
    }

    constructor(id: number, x: number, y: number, name: string, miniMap: MiniMap) {
        this.character = new Character(id, x, y, name, true);
        this.character.visibleOnMinimap = true;

        this.controls = new Controls(this.character);

        this.camera = new Camera(this.character);
        this.miniMap = miniMap;
        miniMap.add(this.character);
        miniMap.setPlayerCharacter(this.character);

        this.vitalSigns = new VitalSigns();
    }

    init() {
        PlayerCreatedEvent.trigger(this);
    }

    updateFromBackend(entity) {
        if (isDefined(entity.position)) {
            this.character.setPosition(entity.position.x, entity.position.y);
        }

        let damageState: DamageState = DamageState.None;
        if (entity.statusEffects.includes(StatusEffect.Damaged)) {
            damageState = DamageState.OneTime;
            PlayerDamagedEvent.trigger({player: this, damageState: damageState});
        } else if (entity.statusEffects.includes(StatusEffect.DamagedAmbient)) {
            damageState = DamageState.Continuous;
            PlayerDamagedEvent.trigger({player: this, damageState: damageState});
        }

        if (entity.statusEffects.includes(StatusEffect.BurstFired)) {
            this.character.showBurstRing(entity.burstRadius);
        }

        // Health is absolute HP now (item 11 Phase 1); the HUD bar works in a
        // 0..MAXIMUM_VALUES.health scale, so feed it the health fraction.
        // The fraction's denominator is total effective HP (N1,
        // shieldBarSegments) — with a shield up that exceeds the pool, the
        // health segment shrinks so health + shield together read as one bar.
        const {healthFraction, shieldFraction} = shieldBarSegments(
            entity.health ?? 0, entity.shieldHp ?? 0, entity.maxHealth ?? 0);
        let newVitalSigns: VitalSignValues = {
            health: Math.round(healthFraction * VitalSigns.MAXIMUM_VALUES.health),
            xp: Math.round((entity.levelProgress || 0) * VitalSigns.MAXIMUM_VALUES.xp),
        };
        this.vitalSigns.updateFromBackend(newVitalSigns, damageState);
        // Absolute numbers over the HUD bars (health + XP toward next level).
        HUD.updateBarTexts(
            entity.health ?? 0,
            entity.maxHealth ?? 0,
            entity.xpInLevel ?? 0,
            entity.xpForNextLevel ?? 0,
        );
        if (isDefined(entity.health)) {
            this.character.setHealth(entity.health, entity.maxHealth);
        }
        // The own worn look (plan-appearance.md C3), as everyone else sees it.
        if (isDefined(entity.portrait)) {
            this.character.setLook(entity.portrait, entity.ring);
            // ...and the Appearance panel shows it as worn (C4).
            AppearancePanel.setOwnLook(entity.portrait, entity.ring);
        }
        if (isDefined(entity.maxHealth)) {
            // The skill tooltip needs the real pool to show what a resource cost
            // will actually charge: the server floors every positive cost at
            // 1 HP, so on a small pool the authored fraction understates it.
            setLocalPlayerMaxHealth(entity.maxHealth);
        }
        // Shield segment on the HUD bar + own overhead bar (skill-vocab
        // chunk 2); 0 hides both.
        if (isDefined(entity.shieldHp)) {
            HUD.updateShield(healthFraction, shieldFraction);
            this.character.setShield(entity.shieldHp, entity.maxHealth);
        }
        if (isDefined(entity.auraCategory)) {
            this.character.setAuraCategories(entity.auraCategory);
        }
        // The own token's state (plan-entity-presentation.md R8, D7): the
        // whole mask, so it shows the TYPES of its effects on the medallion
        // and fades when stealthed, while the buff tray (plan-buff-tray.md
        // D10) lists the spells. The second of the three input doors; the
        // first, every other entity, is EntityManager's.
        if (isDefined(entity.appliedEffects)) {
            this.character.setAppliedEffects(entity.appliedEffects);
        }
        if (isDefined(entity.auraRadius)) {
            this.character.setAuraRadius(entity.auraRadius);
        }
        // Own bare aura tick indicator (skill-vocab chunk 6): the wire cadence
        // + phase drive the orbiting dot, so a haste visibly speeds up your own
        // ring. Fed after setAuraRadius so the ring radius is set. Since N5 the
        // landed beat also drives the HUD metronome on the active aura slot —
        // the rhythm stays readable where the eyes are while switching loadout.
        if (isDefined(entity.auraTickInterval)) {
            const beatLanded = this.character.setAuraTick(
                entity.auraTickInterval, entity.auraTickPhase, entity.activeSkillId ?? 0);
            if (beatLanded) {
                HUD.pulseAuraMetronome();
            }
        }
        // Own light hole in the darkness overlay (chunk 3), marked `own` so the
        // overlay applies the sight floor to it and to nothing else.
        //
        // ⭐ The floor USED TO BE APPLIED HERE as `Math.max(..., 40)` and moved
        // into the overlay at A2, because `sight` made it authorable: it is now
        // `DEFAULT_PROFILE.sight`, resolved per frame at the player's position
        // and eased across boundaries (D7 — `max(wire, sight)`, so a region can
        // only ever make you see MORE). ⛔ Flooring again here would pin the
        // hole at the old constant and silently cap every authored `sight`
        // below it, which no test would catch because both numbers are right.
        if (isDefined(entity.lightRadius)) {
            DarknessOverlay.setLightRadius(this.character, entity.lightRadius, true, entity.lightColor ?? 0,
                entity.lightFlicker ?? false);
        }
        if (isDefined(entity.level)) {
            // Level-up notification: the server sends no event, so the
            // Character detects the rise from the per-tick value (and plays
            // the token burst for everyone, plan-vertical-slice.md PF6). The
            // first snapshot after join/respawn only seeds it: no banner.
            // Fires here (before HUD.updateSpellbook in Backend), so on a
            // milestone level the "Level N!" banner queues ahead of the
            // "New skill" unlock banner from the same tick.
            if (this.character.setLevel(entity.level)) {
                AlertBanner.show(t('player.level-banner', {level: entity.level}), 'levelup');
                this.character.showFloatingText(t('player.level-up'), LEVEL_UP_COLOR, LEVEL_UP_SIZE_FACTOR);
                // Own player only, flat (plan-audio.md R8); nothing while muted.
                playUi('levelUp');
            }
            this.lastLevel = entity.level;
            // Mob nameplates tint by their distance from THIS level, so every
            // visible mob re-reads it on the next frame (feedback pass C
            // item 2) — levelling up recolours the world around you.
            setLocalPlayerLevel(entity.level);
        }

        // ⚑ Damage, crit, "Immune" and heal numbers over the own character
        // are Backend's now (plan-skill-vfx.md C1), drawn per attributed hit
        // event instead of from a per-tick aggregate. The cost and XP numbers
        // below stay here: they are the own player's by definition and have no
        // source to attribute.
        //
        // Resource spent (round-7 item 7): blue, so paying a cost never reads
        // as being attacked — before this, a cost was only the bar dropping.
        if (entity.costPaid > 0) {
            this.character.showFloatingNumber(hpToDisplay(entity.costPaid), 'cost');
        }
        if (entity.xpGained > 0) {
            this.character.showFloatingNumber(entity.xpGained, 'xp');
        }
        // The fire's panel rows, own player only. Bind & Restock and Restock
        // confirm over the character; Fly opens the map as a departure board.
        if (entity.campfireBound) {
            this.character.showFloatingText(t('player.bound-restocked'), BRAND);
        } else if (entity.campRestocked) {
            this.character.showFloatingText(t('player.restocked'), BRAND);
        }
        if (entity.flightOffered) {
            this.miniMap.openForFlight();
        }
        // In-combat indicator: shown while the recent-combat window is open
        // (also the window during which loadout editing is locked server-side).
        HUD.updateCombatIndicator(!!entity.inCombat);
    }

    remove() {
        // Leaving the world grounds the client (plan-flight-paths.md C3): death
        // and disconnect both come through here, and the server resolves a
        // dropped flight to arrival (D14) rather than replaying it. Without
        // this, a re-join would spend its first tick zoomed out with a greyed
        // ability bar until the first snapshot corrected it.
        Flight.reset();
        // Every live skill effect and every wind-up glow goes with the world
        // (plan-skill-vfx.md §7.1): the prototype's lesson is that without
        // this, a bolt in flight and an ambient layer outlive the corpse.
        SkillFx.reset();
        HUD.updateFlight(false, 0);
        // The own character is added to the minimap here rather than through
        // the entity snapshot, so nothing else will ever take it off again.
        // Until CLEAR_MINIMAP_ON_DEATH was turned off, the wholesale clear on
        // death hid this: without it, every death left a frozen player dot
        // behind and the respawned character added a second one.
        this.miniMap.remove(this.character);
        this.character.remove();
        this.controls.destroy();
        this.camera.destroy();
        this.vitalSigns.destroy();
    }
}


// Level-up overhead flash: gold matching the banner's unlock/levelup color,
// crit-sized. ⚑ The +XP number beside it is 1.5× since 2026-12-05, so the
// two now read nearly the same size.
const LEVEL_UP_COLOR = LEVEL_UP_GOLD;
const LEVEL_UP_SIZE_FACTOR = 1.6;
