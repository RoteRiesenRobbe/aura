// Skill catalog (plan-ui-polish chunk 1): metadata for every skill — display
// name, category, max level, and the full effect numbers for tooltips —
// fetched once at startup from the aurad HTTP sidecar (GET /skills). The
// server serves its PARSED registry, so this stays correct through every
// balance retune and `-content` iteration. This replaces the three
// hand-maintained maps that used to live here (name/maxLevel/category).
//
// Until the fetch lands (or if it fails) the accessors degrade to fallbacks:
// names render as "Skill #<id>", tooltips simply don't show. The game never
// blocks on the catalog.

import {contentCatalogUrl} from '../features/backend/logic/Urls';
// The enum file directly, not the AuraApi barrel: the barrel drags the whole
// wire-binding graph (and its flatbuffers dependency) into this catalog
// module, which only needs the three named values.
import {ActivationRejection} from '../../../api/schema/js/aura-api/activation-rejection';
import {tKey} from '../features/localization/logic/Locale';

// 'camp' is a campfire trait (plan-campfire-traits D2): bought from its own
// pool, never equipped, and listed by no ability section of the spellbook.
export type SkillCategory = 'aura' | 'passive' | 'cooldown' | 'camp' | 'character';

// --- catalog wire types (mirror of the Go skills.SkillDefinition JSON) ---

export interface DamageParams {
    hp: number;
    hpPerLevel: number;
    tags: string[];
    // The lock-and-key tag (D4): non-empty means this payload damages ONLY mobs
    // that name the key, and it carries no damage types at all.
    gateKey: string;
    variance: number;
    structureDamageFraction: number;
    executeBelowFraction: number;
    executeBonusFactor: number;
    berserkerMaxBonusFactor: number;
    critChance: number;
    critChancePerLevel: number;
    critFactor: number;
    lifestealFraction: number;
}

export interface HealParams {
    hp: number;
    hpPerLevel: number;
    fractionOfMax: number;
    fractionOfMaxPerLevel: number;
    variance: number;
}

export interface SelfHealParams {
    healHp: number;
    healHpPerLevel: number;
    fractionOfMax: number;
    fractionOfMaxPerLevel: number;
    variance: number;
}

export interface SlowParams {
    fraction: number;
    fractionPerLevel: number;
    // instant_slow only: the granted slow's own lifetime, the ShieldParams
    // convention. 0 or absent on the aura form, which derives its lifetime
    // from the tick cadence.
    durationTicks?: number;
    durationTicksPerLevel?: number;
}

export interface ResistParams {
    // A single "*" entry is the reserved wildcard: it covers every damage tag,
    // which at factor 0 is invulnerability (plan-effect-types.md C3).
    tags: string[];
    factor: number;
    factorPerLevel: number;
    targetsSelf: boolean;
    // instant_resist only: the granted buff's own lifetime, the ShieldParams
    // convention. 0 on the aura and passive forms, which derive theirs from
    // the tick cadence.
    durationTicks: number;
    // resist_aura only (plan-effect-types.md D7): the buff lives exactly one
    // tick interval instead of interval + 1, so it lapses before every
    // re-application and the aura is charged each cycle rather than once per
    // new target. The tooltip's cost-trigger wording branches on it.
    buffLifetimeMatchesInterval: boolean;
}

export interface StatParams {
    name: string;
    bonus: number;
    bonusPerLevel: number;
    // stat_aura / instant_stat only (plan-effect-types-round-2.md C1): also
    // buffs the caster; and the instant form's own buff lifetime. Both are
    // omitted from the catalog when unset.
    targetsSelf?: boolean;
    durationTicks?: number;
}

export interface DotParams {
    hp: number;
    hpPerLevel: number;
    tags: string[];
    variance: number;
    tickCount: number;
    interval: number;
}

export interface SpawnParams {
    mobName: string;
    ttlTicks: number;
    ttlTicksPerLevel: number;
    // No maxHealthPerOwnerLevel: entity-model chunk 1b made a summon's HP fully
    // derived from the OWNER's live level, and retired the key server-side — the
    // loader now hard-fails on it, so it can never appear in this payload again.
    powerPerOwnerLevel: number;
    // The summon's authored skill loadout as catalog references, attached
    // server-side at boot (skills.SpawnParams.SummonLoadout) — the tooltip's
    // only way to say what the summon does. The levels are a floor: the spawn
    // site raises them to the summon skill's level.
    summonLoadout?: SummonSkillRef[];
    // The summon's death triggers (plan-effect-types-round-2.md C7), at their
    // authored levels; omitted when it has none.
    summonOnDeath?: SummonSkillRef[];
    // The spell's statement that this summon is a PET (plan-summon-follows.md
    // D1): it trails its caster and takes its fights. A hand mirror of the Go
    // struct with no completeness pin behind it (plan L5).
    follows?: boolean;
    // The PROJECTILE placement's two extra knobs (plan-prototype-projectile.md
    // D2), absent on both spawn forms: how far ahead of the caster the thrown
    // entity lands, and how long its own burst is held down before it may fire.
    // Optional here because the server omits them on a plain summon.
    forwardUnits?: number;
    armTicks?: number;
}

export interface SummonSkillRef {
    skillId: number;
    level: number;
}

export interface ThreatParams {
    margin: number;
}

export interface ShieldParams {
    hp: number;
    hpPerLevel: number;
    durationTicks: number;
    targetsSelf: boolean;
}

export interface HotParams {
    hp: number;
    hpPerLevel: number;
    // Percent-of-max healing per event, mutually exclusive with hp (D14 —
    // Recover is the first content to use it; the server hard-fails on both).
    fractionOfMax: number;
    fractionOfMaxPerLevel: number;
    variance: number;
    tickCount: number;
    interval: number;
    targetsSelf: boolean;
}

export interface ReviveParams {
    healthFraction: number;
}

export interface DashParams {
    distance: number;
    distancePerLevel: number;
}

// The empower payload (plan-effect-types-round-2.md C4): what the caster's
// next cooldown gains. The three flags and the factor are omitted when unset.
export interface EmpowerParams {
    instant?: boolean;
    free?: boolean;
    crit?: boolean;
    factor?: number;
    durationTicks: number;
}

export interface TickRateParams {
    factor: number;
    durationTicks: number;
}

// The payload BOTH speed forms carry (plan-effect-types.md C4): speed_burst
// (a cast) and speed_aura (a field).
export interface SpeedParams {
    factor: number;
    factorPerLevel: number;
    // speed_burst only: the granted buff's own lifetime, the ShieldParams
    // convention. 0 on the aura form, which derives its lifetime from the
    // tick cadence.
    durationTicks: number;
    durationTicksPerLevel: number;
    // speed_burst only: the cast also carries the CASTER. Required rather than
    // optional (the ResistParams/ShieldParams convention) — Go marshals the
    // field on both forms, and it is false on every speed_aura by construction:
    // that type has no such key, because D9 keeps a haste field's caster out of
    // its own in-range set.
    targetsSelf: boolean;
}

// The lifesteal_burst payload (Bloodthirst): for a window, a share of the damage
// the caster's hits deal comes back as healing. The damage-side twin of
// SpeedParams — same scalar-plus-lifetime shape, read at a different site.
export interface LifestealParams {
    fraction: number;
    fractionPerLevel: number;
    durationTicks: number;
    durationTicksPerLevel: number;
}

// The retaliate_slow payload (FrostShield): while equipped, every mob that
// damages the wearer is slowed by fraction for durationTicks. The LifestealParams
// shape read from the other side — same scalar-plus-lifetime, triggered by being
// hit rather than by hitting.
export interface RetaliateParams {
    fraction: number;
    fractionPerLevel: number;
    durationTicks: number;
    durationTicksPerLevel: number;
}

// The retaliate_damage payload (FireShield): while equipped, every mob that
// damages the wearer takes hp back, tagged for its own resistances. The
// RetaliateParams twin with the CC axis swapped for a damage one — and with no
// lifetime, because damage lands and is over.
//
// ⚑ Its own field rather than a second shape on `retaliate`: the two payloads
// share a trigger and nothing else.
export interface RetaliateDamageParams {
    hp: number;
    hpPerLevel: number;
    tags: string[];
}

// The retaliate_burst payload (Retribution): for durationTicks, a share of every
// hit taken bounces back at the attacker as damage of the authored type. The
// LifestealParams twin read from the hit side — same scalar-plus-lifetime shape,
// plus the tags, because what comes back is damage somebody has to resist.
export interface RetaliateBurstParams {
    fraction: number;
    fractionPerLevel: number;
    durationTicks: number;
    durationTicksPerLevel: number;
    tags: string[];
    // The caster wears it too (plan-effect-types-round-2.md C2); the ally
    // half rides the effect's targetsAllies.
    targetsSelf: boolean;
}

export interface CalmParams {
    durationTicks: number;
    durationTicksPerLevel: number;
}

// The stun payload (Paralyze): how long the target is held — movement AND
// casting. Shaped like CalmParams/CharmParams because a stun has no strength
// axis: an entity is held or it is not.
export interface StunParams {
    durationTicks: number;
    durationTicksPerLevel: number;
}

export interface CharmParams {
    durationTicks: number;
    durationTicksPerLevel: number;
}

export interface SkillEffect {
    type: string;
    // What one application of this effect costs its caster, as a share of the
    // caster's max HP (plan-numbers-rewrite D5/D7). It lives on the EFFECT, not
    // on a payload type, so any effect can be priced; a skill's total cost is
    // the sum of its effects', each charged on its own cadence.
    costFractionOfMax: number;
    costFractionOfMaxPerLevel: number;
    radius: number;
    radiusPerLevel: number;
    tickInterval: number;
    tickIntervalPerLevel: number;
    selector: string;
    maxTargets: number;
    maxTargetsPerLevel: number;
    targetsEnemies: boolean;
    targetsAllies: boolean;
    targetsStructures: boolean;
    damage?: DamageParams;
    heal?: HealParams;
    selfHeal?: SelfHealParams;
    slow?: SlowParams;
    resist?: ResistParams;
    stat?: StatParams;
    dot?: DotParams;
    spawn?: SpawnParams;
    threat?: ThreatParams;
    shield?: ShieldParams;
    hot?: HotParams;
    revive?: ReviveParams;
    dash?: DashParams;
    tickRate?: TickRateParams;
    speed?: SpeedParams;
    lifesteal?: LifestealParams;
    retaliate?: RetaliateParams;
    retaliateDamage?: RetaliateDamageParams;
    retaliateBurst?: RetaliateBurstParams;
    calm?: CalmParams;
    charm?: CharmParams;
    stun?: StunParams;
    empower?: EmpowerParams;
    // A fear's hold has the stun's shape (plan-effect-types-round-2.md C5).
    fear?: StunParams;
    // The stealth cap (plan-effect-types-round-2.md C6).
    stealth?: {durationTicks: number};
}

// --- the visual vocabulary (plan-skill-vfx.md C0/C2a) -----------------------

/**
 * One authored VFX layer. The nine `kind` names are ENGINE code and closed -
 * `strike`, `projectile`, `beam`, `cast-pose`, `orbit`, `emitter`, `wave`,
 * `lunge`, `maul` (SkillFxKinds pins them against api/skill-vocabulary.json; the hit
 * mark `impact` is the engine's own and no file names it); everything else
 * is a parameter, and which parameters a kind reads is that kind's business.
 *
 * ⚑ A hand mirror of the Go `skills.VisualLayer`, with no completeness pin
 * behind it (the SpawnParams.follows convention): a key the server starts
 * serving and this interface does not name simply never reaches a layer.
 */
export interface VisualLayer {
    kind: string;
    /**
     * 'ambient' | 'fired' | 'hit' | 'applied' - which moment spawns this layer.
     * `applied` (§12h) = an over-time effect applied or refreshed on the victim;
     * it anchors exactly like `hit` and differs only in WHEN it fires
     */
    on: string;
    /**
     * the PNG this layer draws, named without its extension: `"arrow"` draws
     * `features/skill-fx/assets/bodies/arrow.png` (C3a, §12f.2 - the folder is
     * the contract, there is no atlas). Absent, or a name the folder does not
     * hold → the kind's procedural placeholder
     */
    body?: string;
    /** '#rrggbb', overriding the damage-type palette */
    tint?: string;
    scale?: number;
    ms?: number;
    /** projectile: px/s */
    speed?: number;
    /** beam: stroke width in px */
    width?: number;
    /** strike: thrust | swing | overhead · beam: flash | extend · maul: bite | pincer | gore | claw | kick */
    curve?: string;
    /** orbit / emitter: how many bodies */
    count?: number;
    /** emitter: swirl | rise | burst */
    motion?: string;
    /** beam: draw one tick's victims as caster→v1→v2→v3 instead of a fan */
    chain?: boolean;
}

export interface VisualDef {
    layers: VisualLayer[];
}

export interface SkillDefinition {
    id: number;
    name: string;
    displayName: string;
    // The game-icons.net path ("author/name") of this skill's glyph, authored in
    // api/skills and served verbatim (UI pass C4). EMPTY on mob-embedded skills,
    // which are in the catalog but never render a row - skillIcon treats "" and
    // a missing catalog entry the same way.
    icon: string;
    // The pack-manifest name of the icon-pack art drawn INSTEAD of `icon` when
    // this build carries the atlases (README "Icons (PONETI pack)"); EMPTY when
    // the skill authors none. `icon` stays the fallback everywhere.
    packIcon: string;
    category: SkillCategory;
    maxLevel: number;
    legacy: boolean;
    cooldownTicks: number;
    cooldownTicksPerLevel: number;
    castTicks: number;
    castTicksPerLevel: number;
    castInterruptedByDamage: boolean;

    // targetFactions is the skill's faction allowlist as DISPLAY NAMES, in
    // authoring order — absent on every unscoped skill (the server omits it).
    // The catalog also carries the resolved bitmask, but that is server-side
    // runtime state: the bits depend on faction registry load order and there
    // is no faction catalog here to decode them against. Names travel.
    targetFactions?: string[];

    // The skill's standalone design-ruling prose (UI pass C8, D1): the
    // sentences that describe what a mechanic DOES and cannot be derived from
    // any authored number - "Any damage breaks it", "it turns on you when the
    // charm ends". Authored as content per skill and served on the catalog
    // JSON, so it is absent on every skill that has none (the targetFactions
    // convention above).
    //
    // Prose-only by the same ruling: it may never carry a live or scaled
    // number. Every number-bearing line stays auto-generated, which is what
    // keeps the tooltip correct through a retune.
    description?: string;

    // The skill's authored VFX (plan-skill-vfx.md C0). Absent on every skill
    // that authors none, and that is the whole rule: a skill with no `visual`
    // draws nothing, by PO ruling - there is no engine default.
    visual?: VisualDef;

    // A campfire trait's authored block (plan-campfire-traits D2), present
    // exactly on the camp category. PerLevel is in the kind's own unit: ticks
    // of camp lifetime, camp-aura levels, charges, or a stat fraction.
    campTrait?: CampTraitDef;

    effects: SkillEffect[];
}

export interface CampTraitDef {
    kind: string;
    stat?: string;
    perLevel: number;
}

// LevelCurve mirrors the Go curve.Curve served alongside the definitions
// (skills.Catalog). Growth 0 means "no curve known" and is neutral — the same
// un-configured-curve convention curve.F uses server-side.
export interface LevelCurve {
    growth: number;
    maxLevel: number;
}

// --- catalog state + fetch ---

const catalog = new Map<number, SkillDefinition>();
// ⚑ The SAME definitions, keyed the other way. Everything on the game wire
// refers to a skill by id, but a bloodline unlock is stored and served as the
// registry NAME (plan-ascension.md D17) — one durable string instead of an id
// that only means anything next to a loaded catalog.
const byName = new Map<string, SkillDefinition>();
let levelCurve: LevelCurve = {growth: 0, maxLevel: 0};

// The server's category vocabulary → the client's (the HUD panels and equip
// guards say 'aura').
export const CATEGORY_MAP: { [server: string]: SkillCategory } = {
    active_aura: 'aura',
    passive: 'passive',
    cooldown: 'cooldown',
    camp: 'camp',
    // A permanent slotless entry (plan-character-entries D1): its own
    // spellbook tab, never selectable for a slot.
    character: 'character',
};

export function loadSkillCatalog(): Promise<void> {
    return fetch(contentCatalogUrl('skills'))
        .then(response => {
            if (!response.ok) {
                throw new Error(`GET /skills returned ${response.status}`);
            }
            return response.json();
        })
        .then((payload: { curve?: LevelCurve, skills: any[] }) => {
            levelCurve = payload.curve ?? {growth: 0, maxLevel: 0};
            catalog.clear();
            byName.clear();
            for (const def of payload.skills) {
                const resolved = {
                    ...def,
                    category: CATEGORY_MAP[def.category] ?? 'aura',
                };
                catalog.set(def.id, resolved);
                byName.set(def.name, resolved);
            }
        })
        .catch(error => {
            console.warn('Skill catalog unavailable — falling back to placeholder names', error);
        });
}

// Fetched once at startup; the accessors below degrade gracefully until then.
loadSkillCatalog();

// --- accessors (same signatures as the retired hand-sync maps) ---

export function skillDefinition(id: number): SkillDefinition | undefined {
    return catalog.get(id);
}

/**
 * Upsert one definition into the catalog, by id AND by name, as if the server
 * had served it (plan-skill-vfx.md §12f.7). The PREVIEW / TEST SEAM: the dev-only
 * VFX preview page registers a synthetic skill through it, and vitest uses it to
 * stand a skill up without a fetch. The game never calls it; its catalog comes
 * from GET /skills alone.
 *
 * ⚑ A later `loadSkillCatalog()` clears the whole catalog, a registered
 * definition included: this is a seam for pages that never load the real one.
 */
export function registerSkillDefinition(def: SkillDefinition): void {
    const previous = catalog.get(def.id);
    if (previous && byName.get(previous.name) === previous) {
        // Renamed under the same id: the old name must not keep answering.
        byName.delete(previous.name);
    }
    catalog.set(def.id, def);
    byName.set(def.name, def);
}

/**
 * Every skill the catalog holds, mob-embedded ones included, in the order the
 * server served them. EMPTY until the fetch lands, which is also how a caller
 * asks "is the catalog up yet" (the C4 stress driver refuses to start on an
 * empty answer rather than round-robin over nothing).
 */
export function allSkillDefinitions(): SkillDefinition[] {
    return [...catalog.values()];
}

export function skillDisplayName(id: number): string {
    return catalog.get(id)?.displayName ?? `Skill #${id}`;
}

/**
 * The human-facing name for a skill named by its REGISTRY NAME rather than its
 * id — which is how a bloodline unlock travels (D17).
 *
 * ⚑ THE FALLBACK IS THE RAW KEY, DELIBERATELY, and it must not become a
 * CamelCase split. `skills.DeriveDisplayName` computes that rule server-side
 * *"so the client never re-implements it"*, and the handful of skills that
 * author an override — "Call for Aid", "Damage-Burst", "Long-Range Strike",
 * "Hold the Line" — are exactly the ones a client-side copy would get wrong.
 * Degrading to the identifier is what `skillDisplayName` above already does.
 */
export function skillDisplayNameFor(name: string): string {
    return byName.get(name)?.displayName ?? name;
}

/**
 * The glyph path for a skill's icon token (UI pass C4), or null when there is
 * none to draw: the catalog fetch has not landed or failed, the id is unknown,
 * or the definition authors no icon (every mob-embedded skill, by ruling D1).
 *
 * Null is the caller's cue to fall back to the initial-letter token, the same
 * degrade discipline `skillDisplayName` uses - a missing catalog never blanks a
 * row, it just makes it plainer.
 */
export function skillIcon(id: number): string | null {
    return catalog.get(id)?.icon || null;
}

/** The skill's icon-pack name (Skills `packIcon`), or null: the glyph then draws. */
export function skillPackIcon(id: number): string | null {
    return catalog.get(id)?.packIcon || null;
}

export function skillMaxLevel(id: number): number {
    return catalog.get(id)?.maxLevel ?? 1;
}

// The D10 escalating skill-point curve (plan-numbers-rewrite), mirroring
// skills.PointCost: the first half of a skill's OWN levels cost 1 point, the
// third quarter 2, the last quarter 3, thresholds rounded up. Level 1 is free
// on unlock, so the first purchased level is 2.
//
// ⚑ Cross-language mirror (L2): the thresholds are authored in
// api/shared-constants.json and both sides assert against it
// (SharedConstants.test.ts here, cmd/aurad/shared_constants_test.go there).
// The server is still the authority — this only decides what the + button
// SHOWS, and an out-of-sync client can at worst mislabel a spend the server
// then refuses.
export const SKILL_POINT_COST = {
    tier1Points: 1,
    tier2Points: 2,
    tier3Points: 3,
    tier2AboveFraction: 0.5,
    tier3AboveFraction: 0.75,
};

export function skillPointCost(maxLevel: number, level: number): number {
    if (level <= 1 || level > maxLevel) {
        return 0;
    }
    if (level <= Math.ceil(SKILL_POINT_COST.tier2AboveFraction * maxLevel)) {
        return SKILL_POINT_COST.tier1Points;
    }
    if (level <= Math.ceil(SKILL_POINT_COST.tier3AboveFraction * maxLevel)) {
        return SKILL_POINT_COST.tier2Points;
    }
    return SKILL_POINT_COST.tier3Points;
}

// powerScaleAt is f(character level) — the number-inflation multiplier the
// server applies to every HP-valued output (casterPowerScale, GDD §5).
// Mirrors curve.F exactly, including both of its degenerate cases: an
// un-configured curve is neutral, and levels below 1 clamp to the baseline.
//
// Neutral-on-failure is deliberate: if the catalog fetch never lands, the
// tooltip reproduces exactly its pre-round-4 behaviour (authored values, no
// curve) rather than inventing a factor or refusing to render.
export function powerScaleAt(characterLevel: number): number {
    if (levelCurve.growth <= 0) {
        return 1;
    }
    return Math.pow(levelCurve.growth, Math.max(1, characterLevel) - 1);
}

// The local player's max Focus pool, mirrored here by Player.updateFromBackend
// — the setLocalPlayerLevel precedent, kept in this module because the only
// reader is the skill tooltip.
//
// ⚑ It is what lets a cost be shown as the number it actually is (R1/F6). The
// server prices a cost as a fraction of the max pool and charges it through
// vitals.HP, so the fraction alone is not what the player pays: it is floored
// at 1 point while the pool is small (0.26 % of a 100-point pool is charged as
// 1, and 12 of the 20 costed aura effects are floored somewhere in character
// levels 1–12) and it is reduced by the cost-reduction passive below. Both
// corrections are implicit once the tooltip shows absolute points.
//
// Defaults to 0, which reads as "not known yet" and falls the cost lines back
// to the authored percentage: a tooltip opened before the first snapshot is
// merely imprecise, never wrong.
let localPlayerMaxHealth = 0;

export function setLocalPlayerMaxHealth(maxHealth: number) {
    localPlayerMaxHealth = maxHealth;
}

export function getLocalPlayerMaxHealth(): number {
    return localPlayerMaxHealth;
}

// The cost-reduction multiplier the server applies to every cost this player
// pays (GameState.cost_factor, R1/F2): 1 = no reduction, 0.8 = pays 80 %.
// Mirrored by Backend from every snapshot.
//
// ⚑ Before R1 the client had no knowledge of this whatsoever — the passive
// worked and was invisible, which is exactly what the PO reported after the
// feel pass. Neutral 1 is both the wire default and the pre-snapshot value.
let localPlayerCostFactor = 1;

export function setLocalPlayerCostFactor(costFactor: number) {
    localPlayerCostFactor = costFactor;
}

export function getLocalPlayerCostFactor(): number {
    return localPlayerCostFactor;
}

// The outgoing-damage multiplier the server applies to every point of damage
// this player deals (GameState.damage_factor, round-7 item 5): 1 = no bonus,
// 1.1 = Strong at +10 %. The costFactor mirror's twin — before it, Strong
// worked and was invisible, the exact defect R1 fixed for Discipline.
let localPlayerDamageFactor = 1;

export function setLocalPlayerDamageFactor(damageFactor: number) {
    localPlayerDamageFactor = damageFactor;
}

export function getLocalPlayerDamageFactor(): number {
    return localPlayerDamageFactor;
}

// roundHP mirrors the server's vitals.HP: round half up to a whole point, and
// never round a positive amount away to nothing. Every absolute Focus number
// the UI shows goes through it, so what the tooltip promises is what the health
// bar loses.
//
// ⚑ This is live server arithmetic restated in a second language — the drift
// class §35 spent a chunk closing — so it is pinned against
// api/shared-constants.json by BOTH sides (SharedConstants.test.ts and
// backend/cmd/aurad/shared_constants_test.go).
export function roundHP(amount: number): number {
    if (amount <= 0) {
        return 0;
    }
    return Math.max(1, Math.trunc(amount + 0.5));
}

// Unknown IDs default to 'aura' — the most common category; keeps a skill
// with a missing catalog entry visible (shows up, equips into an aura slot
// server-checked) instead of hiding it entirely.
export function skillCategory(id: number): SkillCategory {
    return catalog.get(id)?.category ?? 'aura';
}

// Rejection reason → feedback text key (skill-vocab chunk 4, §3.5; text in
// frontend.arb since plan-vertical-slice.md PF4): keyed by the wire
// ActivationRejection enum (§35 C4b: server.fbs is the single authored home,
// values pinned there); rendered as floating text over the own character.
// Skills.test.ts asserts every enum member has a key and every key a text.
export const ActivationRejectionKeys: { [reason: number]: string } = {
    [ActivationRejection.NoAnchor]: 'hud.refusal.no-anchor',
    [ActivationRejection.NoTarget]: 'hud.refusal.no-target',
    [ActivationRejection.NotEnoughResource]: 'hud.refusal.not-enough-focus',
    [ActivationRejection.NoCharges]: 'hud.refusal.no-charges',
    // Also stamped once, with skill id 0, the tick a stun lands on the player.
    [ActivationRejection.Stunned]: 'hud.refusal.stunned',
    // Also stamped once, with skill id 0, the tick a fear lands on the player.
    [ActivationRejection.Feared]: 'hud.refusal.feared',
};

// How many Camp charges a character of this level may hold (plan-downtime.md
// D9). PINNED to api/shared-constants.json's campChargeCap block, which the Go
// side reads too — the cap is deliberately NOT a wire field, so both languages
// compute it and SharedConstants.test.ts holds them together.
const CAMP_CHARGE_CAP_BASE = 1;      // [PLACEHOLDER]
const CAMP_CHARGE_CAP_PER_LEVELS = 7; // [PLACEHOLDER]

//
// `chargesTotal` is the charges trait's term (plan-campfire-traits D8, L4):
// campTraitTotal('charges', …), truncated like the Go player.CampChargeCap's
// int(). Defaults to 0 so the level curve alone stays pinned on its own.
export function campChargeCap(level: number, chargesTotal: number = 0): number {
    return CAMP_CHARGE_CAP_BASE + Math.floor(Math.max(level, 0) / CAMP_CHARGE_CAP_PER_LEVELS)
        + Math.trunc(Math.max(chargesTotal, 0));
}

// The campfire traits the catalog holds, by id (plan-campfire-traits D5): the
// spellbook lists them from HERE, not from the player's spellbook, because an
// unbought trait has no spellbook entry and is still shown, at 0.
export function campTraits(): SkillDefinition[] {
    return [...catalog.values()]
        .filter((def) => def.category === 'camp' && def.campTrait)
        .sort((a, b) => a.id - b.id);
}

// Σ perLevel × level over every trait of one kind: the client twin of the Go
// SkillComponent.CampTraitTotal. `levelOf` answers 0 for an unbought trait.
export function campTraitTotal(kind: string, levelOf: (id: number) => number): number {
    let total = 0;
    for (const def of campTraits()) {
        if (def.campTrait.kind === kind) {
            total += def.campTrait.perLevel * Math.max(levelOf(def.id), 0);
        }
    }
    return total;
}

export function activationRejectionMessage(reason: number): string {
    return tKey(ActivationRejectionKeys[reason] ?? 'hud.refusal.generic');
}
