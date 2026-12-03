import {formatList, formatNumber, t, tKey} from '../../../localization/logic/Locale';
// Ability hover tooltips (plan-ui-polish chunk 1): stats-only condensed
// info, auto-generated from the skill catalog so it stays correct through
// every balance retune. PO rulings 2026-07-21: FULL detail — every authored
// mechanic gets a line, unauthored fields show nothing — and the tooltip is
// anchored to the hovered element (not cursor-following).
//
// Values scale along BOTH of the game's axes (round-4 tooltip fix):
//   · the SKILL level, rendered with a next-level preview ("14.7 → 16.8")
//     while the next level is below the cap AND affordable right now, so the
//     preview only appears when it answers a decision the player can act on;
//   · the CHARACTER level, via the caller-supplied power scale — the same
//     f(L) the server multiplies HP-valued output by (casterPowerScale).
// Modelling only the first is what made Rejuvenation read "4" on a level-30
// character it was actually healing for ~107. PO ruling 2026-07-25: show the
// absolute number the player will actually see.

import {
    CampTraitDef,
    DamageParams,
    SkillDefinition,
    SkillEffect,
    SummonSkillRef,
    getLocalPlayerCostFactor,
    getLocalPlayerDamageFactor,
    getLocalPlayerMaxHealth,
    powerScaleAt,
    roundHP,
    skillDefinition,
    skillPointCost,
} from '../../../../client-data/Skills';
import {getLocalPlayerLevel, mobDisplayName} from '../../../../client-data/Mobs';
import {AURA_CATEGORY_COLORS} from '../../../game-objects/logic/AuraRings';
import {BasicConfig} from '../../../../client-data/BasicConfig';
import {cssHex, FOCUS_COLOR_CSS} from '../../../../client-data/Theme';

// One server tick in ms, derived from the pinned tick rate (1000/30 = 33.333;
// shared-constants.json ticksPerSecond). The private `33` this replaces made
// every duration in the tooltip read ~1% short (plan-code-health.md C2).
const TICK_MS = BasicConfig.SERVER_TICKRATE;

// --- pure formatting (unit-testable, no DOM) ---

// labelColor (CSS color) tints the line's leading "Label:" part — the PO pick
// 2026-07-21: effect main lines carry their aura-ring/pip category color so
// the tooltip vocabulary matches the in-world rings.
export interface TooltipLine {
    text: string;
    labelColor?: string;
}

export interface TooltipContent {
    title: string;
    subtitle: string;
    // The skill's authored prose block (C8 D1), rendered under the subtitle and
    // above the numbers (D2). Optional because it is authored per skill and
    // absent on most of them - and because the utility tooltips build a
    // TooltipContent of their own that has no such field to fill.
    description?: string;
    lines: TooltipLine[];
}

// Effect type → the shared ring/pip color table (AuraRings.ts). Types without
// an entry (spawn, taunt, recall, dash, …) stay in the neutral text color.
//
// Partial BY DESIGN, so C8 pins it as a PARTITION: these keys plus
// NEUTRAL_EFFECT_TYPES below must together be exactly the authored effect-type
// list in api/shared-constants.json (SharedConstants.test.ts). A new type then
// fails vitest until somebody has decided its tint - including the decision to
// leave it neutral.
export const EFFECT_COLOR_KEYS: { [type: string]: keyof typeof AURA_CATEGORY_COLORS } = {
    damage_aura: 'damage', instant_damage: 'damage',
    dot_aura: 'dot', instant_dot: 'dot',
    heal_aura: 'heal', self_heal: 'heal', hot_aura: 'heal', instant_hot: 'heal',
    shield_aura: 'shield', instant_shield: 'shield',
    slow_aura: 'slow', retaliate_slow: 'slow', stun: 'slow', instant_slow: 'slow', fear: 'slow',
    // Coloured as damage, not as a passive's absence of colour: this table
    // tints the line by WHAT THE EFFECT DOES, so the tooltip vocabulary matches
    // the in-world rings and pips. (The server's aura_category map answers a
    // different question — what ring to draw — and a reflect draws none.)
    retaliate_damage: 'damage', retaliate_burst: 'damage',
    resist_aura: 'resist', resist_passive: 'resist', instant_resist: 'resist',
    light_aura: 'light',
    // Both speed forms, on the same green as the haste RING and the hastened
    // ally's PIP (C4). ⚑ speed_burst is coloured here for the first time: it had
    // no key while no `speed` colour existed, and leaving it out now would have
    // rendered the aura green and its own cooldown twin in neutral text.
    speed_aura: 'speed', speed_burst: 'speed',
};

// The other half of the partition: effect types deliberately left in the
// neutral text colour, because there is no ring or pip whose vocabulary they
// would be matching. Two kinds of member - placements and movement (spawn,
// spawn_at_anchor, projectile, recall, dash, revive), and effects whose subject
// is the player's own bookkeeping rather than a field in the world
// (stat_multiplier, tick_rate, taunt, detaunt, calm, charm, lifesteal_burst).
//
// ⚑ `stun` is NOT here: it is tinted `slow` on purpose, the CC vocabulary.
export const NEUTRAL_EFFECT_TYPES: string[] = [
    'stat_multiplier', 'spawn', 'spawn_at_anchor', 'projectile',
    'taunt', 'detaunt', 'recall', 'revive', 'dash', 'tick_rate',
    'calm', 'charm', 'lifesteal_burst',
    // A stat buff or debuff on others (plan-effect-types-round-2.md C1) has no
    // ring colour; its pip colours are its own, not a category's.
    'stat_aura', 'instant_stat',
    // Charge (C3) is movement, like dash.
    'charge',
    // Empower (C4) changes the caster's own next cast.
    'empower',
    // Stealth (C6) hides the caster; its look is the token's alpha.
    'stealth',
];

// The Focus color (F7): the health bar's own fill (vitalSigns.less
// @focus-color), so a cost line points at the bar it drains. The resource has a
// name AND a color code now — that was the whole ask; a tooltip saying "Costs
// you" in neutral text made spending look like just another stat. Since C6 the
// keyword lives in Theme.ts, pinned against the LESS side.

function effectColor(type: string): string | undefined {
    const key = EFFECT_COLOR_KEYS[type];
    if (key === undefined) {
        return undefined;
    }
    return cssHex(AURA_CATEGORY_COLORS[key]);
}

function scaled(base: number, perLevel: number, level: number): number {
    return base + perLevel * (level - 1);
}

// Trims float noise: up to 2 decimals, no trailing zeros.
function fmt(n: number): string {
    // toFixed first keeps the shipped rounding; Intl then writes the digits in
    // the player's locale (de "1,5"), never grouping (en stays "1500").
    return formatNumber(parseFloat(n.toFixed(2)), {maximumFractionDigits: 2, useGrouping: false});
}

// hpFmt renders an absolute Focus amount the way the server deals it —
// roundHP, the client's mirror of vitals.HP. Without it a scaled heal would
// read "106.99" for a 107-point tick: precise, and still not what lands.
function hpFmt(n: number): string {
    return String(roundHP(n));
}

function pct(fraction: number): string {
    return t('tooltip.unit.percent', {n: fmt(fraction * 100)});
}

function ticksToSecs(ticks: number): string {
    return t('tooltip.unit.seconds', {n: fmt(ticks * TICK_MS / 1000)});
}

// prog renders a level-scaled value as "current → next" while a next level
// exists and actually changes it, else just the current value.
//
// ⚑ `maxLevel` here is the PREVIEW cap, not necessarily the skill's max level:
// formatSkillTooltip passes the current level when no point can be spent, which
// suppresses every "→" in the tooltip at once. See its previewMax.
//
// `scale` is the character-level power scale and defaults to neutral, so the
// decision "does this line ride f(character level)?" stays visible at every
// call site rather than hidden in here — casterPowerScale multiplies HP-side
// output ONLY, and this is the client-side mirror of that boundary.
function prog(base: number, perLevel: number, level: number, maxLevel: number,
              render: (n: number) => string = fmt, scale: number = 1): string {
    const current = render(scaled(base, perLevel, level) * scale);
    if (perLevel !== 0 && level < maxLevel) {
        const next = render(scaled(base, perLevel, level + 1) * scale);
        if (next !== current) {
            return t('tooltip.progression', {current, next});
        }
    }
    return current;
}

const CATEGORY_LABELS: { [category: string]: string } = {
    aura: t('tooltip.category.aura'),
    passive: t('tooltip.category.passive'),
    cooldown: t('tooltip.category.cooldown'),
    camp: t('tooltip.category.camp'),
    character: t('tooltip.category.character'),
};

// One entry per stat the server dispatches in recomputeDerived — a stat
// missing here renders its raw JSON key on screen (how Discipline shipped
// reading "costReduction: +6%", round-7 item 10).
// Pinned exhaustively against api/shared-constants.json's statNames
// (SharedConstants.test.ts, C8), which the Go twin asserts against
// skills.validStats - so a new stat cannot land label-less.
export const STAT_LABELS: { [stat: string]: string } = {
    movementSpeed: t('tooltip.stat.movement-speed'),
    maxHealth: t('tooltip.stat.max-health'),
    damageReduction: t('tooltip.stat.damage-taken'),
    critChance: t('tooltip.stat.crit-chance'),
    damageDealt: t('tooltip.stat.damage-dealt'),
    costReduction: t('tooltip.stat.costs'),
    threat: t('tooltip.stat.threat'),
};

// The subtractive stats (server: value × (1 − bonus)) phrase as what the
// player pays/takes with the −X% shape the resist lines already use — one
// reduction vocabulary across passives and resists (PO 2026-08-02, item 10).
const REDUCTION_STATS = new Set(['damageReduction', 'costReduction']);

// Pinned as a PARTITION against api/shared-constants.json's selectors (C8):
// this table plus SELECTORS_PHRASED_ELSEWHERE must be the whole set.
export const SELECTOR_LABELS: { [selector: string]: string } = {
    nearest: t('tooltip.selector.nearest'),
    lowest_health: t('tooltip.selector.most-wounded'),
};

// The selectors this table deliberately has no label for: `all` takes the
// "Targets: all X in range" branch in targetsLine, which phrases it as a
// sentence rather than as a count's adjective, so it must never reach the
// table.
export const SELECTORS_PHRASED_ELSEWHERE: string[] = ['all'];

// A gate key (D4: the aura damages ONLY mobs that name the key) rendered as
// what the player DOES with it. Feedback pass B item 5: "Only affects targets
// vulnerable to: smash" left the playtester with no idea Pickaxe is the key to
// the tunnel's boulders. An unmapped key falls back to the passive phrasing
// rather than inventing a verb.
// Pinned exhaustively against api/shared-constants.json's gateKeys (C8) -
// the CLOSED set skills.GateKeys, so the fallback below is unreachable for
// served data and stays only as the degrade path.
export const GATE_KEY_LINES: { [key: string]: string } = {
    smash: t('tooltip.gate.smash'),
    harvest: t('tooltip.gate.harvest'),
    chop: t('tooltip.gate.chop'),
};

function gatedLine(key: string): string {
    return GATE_KEY_LINES[key] ?? t('tooltip.gate.other', {key});
}

// Damage type codes are a closed list (skills.DamageTypes, whose Go test pins
// a damage-type.<code> name for each); several join as a locale list
// ("fire and poison", "Feuer und Gift"). An unknown code shows as itself.
function damageTypes(tags: string[]): string {
    return formatList(tags.map(tag => tKey('damage-type.' + tag, undefined, tag)));
}

// Aura-form effects with a real tick cadence; every other type's
// tickInterval is just the parse default and means nothing.
// ⚑ Hand-maintained, and nothing fails when it is short: an aura type missing
// here simply renders no cadence at all, so "refreshed every 1s" quietly stops
// being said. speed_aura joined it with the type itself (plan-effect-types.md
// C4) — the aura's line looked finished without it.
// ⚑ No longer silently short: C8 pins this set == the costChargeTrigger key
// set in api/shared-constants.json, exhaustive both ways. The aura-form types
// with a real cadence are exactly the chargeable ones, and a new one now fails
// vitest here instead of quietly rendering no cadence.
export const TICKING_TYPES = new Set([
    'damage_aura', 'heal_aura', 'dot_aura', 'hot_aura',
    'slow_aura', 'resist_aura', 'shield_aura', 'speed_aura', 'stat_aura',
]);

// The rendered tick cadence of an aura-form effect, with its next-level
// preview; null when the effect has no real cadence (non-ticking type, or
// interval 1 = continuous). One function so the collapse decision in
// formatSkillTooltip and the suffixes in effectBlock can never disagree on
// what "the same cadence" means.
function effectIntervalString(effect: SkillEffect, level: number, maxLevel: number): string | null {
    if (!TICKING_TYPES.has(effect.type) || effect.tickInterval <= 1) {
        return null;
    }
    return prog(effect.tickInterval, effect.tickIntervalPerLevel, level, maxLevel,
        (ticks) => ticksToSecs(Math.max(1, ticks)));
}

// What a cost line says about WHEN it is taken, for the five types that do not
// pay on every application.
//
// ⚑ R2 (plan-resource-costs-feedback §5.2) made these charge only for work
// DONE — they report new-vs-refresh out of the buff store and are charged off
// that answer — while R1's cost wording was written before it and kept printing
// the effect's tick cadence. So Warbanner read "Costs you: 1 Focus every 1.32s"
// for a shield the server bills per refill, and Immolate "every 0.66s" for a dot
// it bills per ignition. The number was right and the sentence around it was a
// leftover from the previous pass.
//
// Phrased as WHEN, never as per-what: a cost is charged once per APPLICATION
// (§3.5), so an aura that ignites two enemies in one tick pays once, and "per
// enemy set alight" would be a different and wrong promise.
//
// The cadence is not lost — it still rides the effect's own line, which reads
// "refreshed every 1.32s" for all five. Only the COST line stops claiming it.
//
// Exhaustive against api/shared-constants.json in both directions
// (SharedConstants.test.ts), so a new chargeable type cannot land with the
// wrong sentence, and the Go content guard reads the same taxonomy.
export const COST_TRIGGER_TEXT: { [type: string]: string } = {
    dot_aura: t('tooltip.when.alight'),
    hot_aura: t('tooltip.when.reaches-new'),
    resist_aura: t('tooltip.when.reaches-new'),
    slow_aura: t('tooltip.when.catches-new'),
    shield_aura: t('tooltip.when.shield'),
    // Byte-identical to hot_aura/resist_aura's line, and deliberately so: the
    // three share one rule (a fresh buff on somebody is work, a refresh at the
    // same value is not), so they should share one sentence.
    speed_aura: t('tooltip.when.reaches-new'),
    stat_aura: t('tooltip.when.reaches-new'),
};

// The cost trigger for ONE effect: the type's wording, unless the effect
// authors a variant that charges at a different moment than its type normally
// does.
//
// There is exactly one such variant (plan-effect-types.md D7): a resist_aura
// with `buffLifetimeMatchesInterval` drops the standard interval + 1 buff
// lifetime, so the buff lapses just before every re-application and each cycle
// is genuinely new work. The type's default line ("when it reaches someone
// new") is precisely the sentence that stops being true: such an aura keeps
// charging for the same target, forever, as long as it is held.
//
// ⚑ Read off the SERVED payload, never off a skill id or a name: the flag rides
// the catalog with the rest of the resist params, so the next skill authored
// this way gets the right line with no second edit here. And the branch lives
// here rather than in COST_TRIGGER_TEXT because that table is keyed by type and
// pinned exhaustively against api/shared-constants.json; this is an authoring
// variant WITHIN a type, which the shared taxonomy has no way to express.
function costTriggerText(effect: SkillEffect): string | undefined {
    if (effect.type === 'resist_aura' && effect.resist?.buffLifetimeMatchesInterval) {
        return t('tooltip.when.reapplies');
    }
    return COST_TRIGGER_TEXT[effect.type];
}

function targetsLine(effect: SkillEffect, level: number, maxLevel: number): string | null {
    const groups: string[] = [];
    if (effect.targetsEnemies) groups.push(t('tooltip.group.enemies'));
    if (effect.targetsAllies) groups.push(t('tooltip.group.allies'));
    // The heal/hot aura forms carry no flags — they are allies-implicit.
    if (groups.length === 0 && (effect.type === 'heal_aura' || effect.type === 'hot_aura')) {
        groups.push(t('tooltip.group.allies'));
    }
    if (effect.targetsStructures) groups.push(t('tooltip.group.structures'));
    if (groups.length === 0) {
        return null;
    }
    const who = groups.join(' + ');
    if (effect.maxTargets > 0 && effect.selector !== 'all') {
        const count = prog(effect.maxTargets, effect.maxTargetsPerLevel, level, maxLevel);
        const selector = SELECTOR_LABELS[effect.selector] ?? effect.selector;
        return t('tooltip.targets.count', {selector, count, who});
    }
    return t('tooltip.targets.all', {who});
}

// The extras are all relative multipliers (crit %, variance, execute,
// berserker, lifesteal) or damage-type text — casterPowerScale touches none
// of them, so this whole function is power-scale-free on purpose.
function damageExtraLines(damage: DamageParams, level: number, maxLevel: number, lines: string[]) {
    // ⚑ The gate key is checked FIRST and `tags` is not touched on that branch.
    // A gated payload carries no damage types (D4), so Go marshals its nil Tags
    // slice as JSON `null` — reading .length on it throws, and it would throw
    // inside a tooltip for a skill every new player is taught.
    if (damage.gateKey) {
        lines.push(gatedLine(damage.gateKey));
    } else {
        const nonPhysical = damage.tags.length > 1 || damage.tags[0] !== 'physical';
        if (nonPhysical) {
            lines.push(t('tooltip.damage-type', {types: damageTypes(damage.tags)}));
        }
    }
    if (damage.variance > 0) {
        lines.push(t('tooltip.variance', {pct: pct(damage.variance)}));
    }
    if (damage.critChance > 0 || damage.critChancePerLevel > 0) {
        const factor = damage.critFactor > 0 ? t('tooltip.crit.factor', {factor: fmt(damage.critFactor)}) : '';
        lines.push(t('tooltip.crit.line', {chance: prog(damage.critChance, damage.critChancePerLevel, level, maxLevel, pct), factor}));
    }
    if (damage.executeBonusFactor > 0) {
        lines.push(t('tooltip.execute', {factor: fmt(damage.executeBonusFactor), pct: pct(damage.executeBelowFraction)}));
    }
    if (damage.berserkerMaxBonusFactor > 0) {
        lines.push(t('tooltip.berserker', {pct: pct(damage.berserkerMaxBonusFactor)}));
    }
    if (damage.lifestealFraction > 0) {
        lines.push(t('tooltip.lifesteal', {pct: pct(damage.lifestealFraction)}));
    }
    if (damage.structureDamageFraction > 0) {
        lines.push(t('tooltip.structure-damage', {pct: pct(damage.structureDamageFraction)}));
    }
}

// One effect's rendered output: its main + extra lines (the first line
// carries the aura-category label color), and the generic geometry lines
// keyed by kind so formatSkillTooltip can dedupe identical ones across a
// multi-effect skill (Warbanner's four auras share one radius/cadence/
// targets — printing them four times was pure noise).
type GenericKind = 'radius' | 'targets';

// What a costed effect hands back instead of printing its own line (N2/D5):
// the rendered charge trigger IS the grouping key, so effects charged at the
// same moment merge into one "Costs you" line at the skill level.
interface EffectCostEntry {
    when: string;
    fraction: number;
    fractionPerLevel: number;
}

interface EffectBlock {
    lines: TooltipLine[];
    generics: Partial<Record<GenericKind, string>>;
    cost?: EffectCostEntry;
}

// How a cost renders (R1/F6, superseding the 2026-07-29 "percentage alone"
// ruling): the ABSOLUTE number of Focus points the server will take, computed
// from the live pool and the player's cost-reduction multiplier.
//
// ⚑ This is what makes both of the server's corrections legible instead of
// merely true. A cost is charged through vitals.HP, so it is floored at 1 point
// while the pool is small — Immolate authors 0.26 % and takes 1 % of a
// 100-point pool — and it is scaled by the cost-reduction passive, which the
// client could not see at all before R1. Neither needs explaining once the
// number shown is the number charged.
//
// The returned renderer takes the level-scaled fraction (what prog() hands it)
// and returns the number alone; its unit is the caller's suffix, so a
// next-level preview reads "1 → 2 Focus" rather than repeating the unit.
// A pool of 0 means "no snapshot yet" and falls back to the authored
// percentage: imprecise beats invented.
//
// ⚑ sum() adds the ROUNDED per-effect amounts, never rounding the summed
// fraction (N2): the server bills each effect separately through vitals.HP,
// which floors a positive cost at 1 — on a level-1 pool Warbanner's damage
// (0.0184 → 2) and heal (0.003533 → 1) really cost 3, while rounding the
// summed fraction would print 2. This is the INVERSE of the cooldown path
// below (cooldownCostHP deducts once and rounds once), so the two must not
// be "unified". The percentage fallback has no rounding, so there the sum of
// fractions is exact.
interface CostRenderer {
    render: (fraction: number) => string;
    sum: (fractions: number[]) => string;
    unit: string;
}

function costRenderer(maxHealth: number, costFactor: number): CostRenderer {
    if (maxHealth <= 0) {
        return {
            render: pct,
            sum: (fractions) => pct(fractions.reduce((total, f) => total + f, 0)),
            unit: t('tooltip.unit.of-max-focus'),
        };
    }
    const one = (fraction: number) => roundHP(fraction * maxHealth * costFactor);
    return {
        render: (fraction: number) => String(one(fraction)),
        sum: (fractions) => String(fractions.reduce((total, f) => total + one(f), 0)),
        unit: t('tooltip.unit.focus'),
    };
}

// "Also heals you" is only correct alongside ally targeting (F10). Recover
// targets the caster and nobody else, so "Also" promised a second effect that
// does not exist. The shield and resist lines carry the same word in the same
// shape — one helper, rather than three chances to get it wrong.
function selfTargetLine(effect: SkillEffect, verb: 'applies' | 'shields' | 'heals'): string {
    return effect.targetsAllies ? t('tooltip.also-self', {verb}) : t('tooltip.self', {verb});
}

function effectBlock(effect: SkillEffect, level: number, maxLevel: number, powerScale: number,
                     isCosted: boolean, suppressCadence: boolean,
                     damageFactor: number = 1, spawnCount: number = 1,
                     whileActive: boolean = false): EffectBlock {
    const lines: string[] = [];
    // Overrides the type's category color on the first line (a drawback).
    let labelColor: string | undefined;

    // Cadence folds into the main line instead of its own "Ticks every" line
    // (PO text-size pass 2026-07-21): hit auras read "every Xs", state/
    // over-time auras "refreshed every Xs". Interval 1 (continuous) shows
    // nothing but the hit auras' "per tick".
    //
    // N2 exception: when every ticking effect of the skill shares one beat,
    // the caller suppresses these suffixes and the cadence prints once at the
    // bottom instead. The cost trigger below is computed BEFORE the
    // suppression — "when am I charged" stays tied to the amount either way.
    const interval = effectIntervalString(effect, level, maxLevel);
    const cadence = interval !== null ? t('tooltip.every', {interval})
        : (TICKING_TYPES.has(effect.type) ? t('tooltip.per-tick') : '');
    const trigger = costTriggerText(effect);
    const when = trigger ? ` ${trigger}` : cadence;
    const suppressed = suppressCadence && interval !== null;
    const perTick = suppressed ? '' : cadence;
    const refresh = interval !== null && !suppressed ? t('tooltip.refreshed', {interval}) : '';

    switch (effect.type) {
        case 'damage_aura':
        case 'instant_damage':
            // damageFactor rides only the damage lines (here and the dot case
            // below) — the server applies casterDamageFactor at the damage
            // base-composition sites, never to heals, shields or CC.
            lines.push(t('tooltip.damage', {amount: prog(effect.damage.hp, effect.damage.hpPerLevel, level, maxLevel, hpFmt, powerScale * damageFactor), perTick}));
            damageExtraLines(effect.damage, level, maxLevel, lines);
            break;
        case 'heal_aura': {
            const heal = effect.heal;
            if (heal.fractionOfMax > 0) {
                // Curve-free by construction: max HP already carries f(L),
                // which is why the server skips powerScale on this branch too.
                lines.push(t('tooltip.heal.pct', {amount: prog(heal.fractionOfMax, heal.fractionOfMaxPerLevel, level, maxLevel, pct), perTick}));
            } else {
                lines.push(t('tooltip.heal.flat', {amount: prog(heal.hp, heal.hpPerLevel, level, maxLevel, hpFmt, powerScale), perTick}));
            }
            if (heal.variance > 0) lines.push(t('tooltip.variance', {pct: pct(heal.variance)}));
            break;
        }
        case 'self_heal': {
            const selfHeal = effect.selfHeal;
            if (selfHeal.fractionOfMax > 0) {
                // Curve-free, as above.
                lines.push(t('tooltip.heal-self.pct', {amount: prog(selfHeal.fractionOfMax, selfHeal.fractionOfMaxPerLevel, level, maxLevel, pct)}));
            } else {
                lines.push(t('tooltip.heal-self.flat', {amount: prog(selfHeal.healHp, selfHeal.healHpPerLevel, level, maxLevel, hpFmt, powerScale)}));
            }
            if (selfHeal.variance > 0) lines.push(t('tooltip.variance', {pct: pct(selfHeal.variance)}));
            break;
        }
        case 'slow_aura':
            lines.push(t('tooltip.slow.aura', {amount: prog(effect.slow.fraction, effect.slow.fractionPerLevel, level, maxLevel, pct), refresh}));
            break;
        case 'instant_slow': {
            // The slow_aura line with the instant_shield duration in place of
            // the cadence. Both halves go through prog(), the speed_burst
            // rule; who and how many ride the shared radius/targets lines.
            const slow = effect.slow;
            const share = prog(slow.fraction, slow.fractionPerLevel, level, maxLevel, pct);
            const duration = prog(slow.durationTicks ?? 0, slow.durationTicksPerLevel ?? 0, level, maxLevel, ticksToSecs);
            lines.push(t('tooltip.slow.timed', {share, duration}));
            break;
        }
        case 'resist_aura':
        case 'resist_passive':
        case 'instant_resist': {
            const resist = effect.resist;
            // "*" is the reserved wildcard tag (skills/resist.go), not a damage
            // type: it covers every tag there is, so it must never reach the
            // player as the literal symbol.
            const subject = resist.tags.length === 1 && resist.tags[0] === '*'
                ? t('tooltip.all-damage') : damageTypes(resist.tags);
            // Only the instant form carries its own lifetime, the instant_shield
            // shape; the aura form's cadence rides `refresh` instead.
            const duration = effect.type === 'instant_resist' ? t('tooltip.for-duration', {duration: ticksToSecs(resist.durationTicks)}) : '';
            // Factor is the incoming-damage multiplier (0.5 = takes half,
            // 0 = immune, 1.2 = takes a fifth more); render as the delta
            // players think in. A skill authors one side of 1 across its whole
            // level range (skills/resist.go semantics), so the current level's
            // factor picks the phrasing. Sign-on-first-value mirrors the ward
            // shape.
            const factor = scaled(resist.factor, resist.factorPerLevel, level);
            if (factor > 1) {
                const renderAmplification = (value: number) => pct(value - 1);
                lines.push(t('tooltip.resist.vulnerable', {subject, amount: prog(resist.factor, resist.factorPerLevel, level, maxLevel, renderAmplification), duration, refresh}));
            } else if (factor <= 0) {
                // Immunity says what it is. "−100% damage taken" is arithmetic;
                // nothing landing is the thing the player is buying.
                lines.push(t('tooltip.resist.immune', {subject, duration, refresh}));
            } else {
                const renderReduction = (value: number) => pct(1 - Math.max(0, value));
                lines.push(t('tooltip.resist.reduce', {subject, amount: prog(resist.factor, resist.factorPerLevel, level, maxLevel, renderReduction), duration, refresh}));
            }
            if (resist.targetsSelf) lines.push(selfTargetLine(effect, 'applies'));
            break;
        }
        case 'stat_multiplier':
        case 'stat_aura':
        case 'instant_stat': {
            const stat = effect.stat;
            const label = STAT_LABELS[stat.name] ?? stat.name;
            // The signed change the player feels: a reduction stat's label is
            // what they take/pay, so its bonus reads inverted. A negative bonus
            // (a drawback, plan-aura-drawbacks.md D2) is then "Damage taken:
            // +25%", not a doubled sign.
            const felt = (n: number) => REDUCTION_STATS.has(stat.name) ? -n : n;
            const sign = (n: number) => felt(n) < 0 ? '−' : '+';
            const current = scaled(stat.bonus, stat.bonusPerLevel, level);
            const lead = sign(current);
            // Sign on the first value only, the ward shape; a next value
            // carries its own sign only when it crosses zero.
            const render = (n: number) => (sign(n) === lead ? '' : sign(n)) + pct(Math.abs(n));
            // An active aura's modifier holds only while it is on (D1); the
            // instant form lasts its own lifetime, the aura form re-applies.
            let scope = whileActive ? t('tooltip.while-active') : '';
            if (effect.type === 'instant_stat') scope = t('tooltip.for-duration', {duration: ticksToSecs(stat.durationTicks ?? 0)});
            if (effect.type === 'stat_aura') scope = refresh;
            lines.push(t('tooltip.stat-line', {label, lead, amount: prog(stat.bonus, stat.bonusPerLevel, level, maxLevel, render), scope}));
            // A drawback is a price, so it wears the cost line's Focus color.
            // Only on the caster's own modifier: a debuff cast on an enemy is
            // not something the caster pays.
            if (current < 0 && effect.type === 'stat_multiplier') {
                labelColor = FOCUS_COLOR_CSS;
            }
            if (stat.targetsSelf) lines.push(selfTargetLine(effect, 'applies'));
            break;
        }
        case 'dot_aura':
        case 'instant_dot': {
            const dot = effect.dot;
            const duration = ticksToSecs(dot.tickCount * dot.interval);
            lines.push(t('tooltip.dot', {amount: prog(dot.hp, dot.hpPerLevel, level, maxLevel, hpFmt, powerScale * damageFactor), hits: fmt(dot.tickCount), duration, refresh}));
            const nonPhysical = dot.tags.length > 1 || dot.tags[0] !== 'physical';
            if (nonPhysical) lines.push(t('tooltip.damage-type', {types: damageTypes(dot.tags)}));
            if (dot.variance > 0) lines.push(t('tooltip.variance', {pct: pct(dot.variance)}));
            break;
        }
        case 'spawn':
        case 'spawn_at_anchor': {
            const spawn = effect.spawn;
            // The mob catalog serves the display name (§35 C4a) — the client
            // does not re-derive it; before the catalog loads, the raw name.
            // spawnCount > 1 is the Call-for-Aid dedupe: three identical spawn
            // effects read "Summons 3× Soldier Companion", not three lines.
            const count = spawnCount > 1 ? t('tooltip.count-times', {count: fmt(spawnCount)}) : '';
            // ⭐ The ONE thing the remote twin says differently
            // (plan-portal-spells.md D11): where it puts what it summons.
            // Everything else about the line is shared, because everything else
            // about the effect is: it is the same SpawnParams payload.
            const where = effect.type === 'spawn_at_anchor' ? t('tooltip.at-campfire') : '';
            lines.push(t('tooltip.summons', {count, mob: mobDisplayName(spawn.mobName), where, duration: prog(spawn.ttlTicks, spawn.ttlTicksPerLevel, level, maxLevel, ticksToSecs)}));
            // A pet, or a thing left standing where it was placed
            // (plan-summon-follows.md D1) - the difference the player feels
            // most, and nothing else in the tooltip says it.
            if (spawn.follows) {
                lines.push(t('tooltip.follows'));
            }
            if (spawn.powerPerOwnerLevel > 0) {
                lines.push(t('tooltip.summon-power', {pct: pct(spawn.powerPerOwnerLevel)}));
            }
            break;
        }
        case 'projectile': {
            // The THROWN twin (plan-prototype-projectile.md D2). It says the
            // two things the placement adds and nothing else: everything about
            // WHAT lands is the shared spawn payload, rendered by the loadout
            // lines below the block exactly as a summon's are.
            const spawn = effect.spawn;
            lines.push(t('tooltip.throws', {mob: mobDisplayName(spawn.mobName), distance: fmt(spawn.forwardUnits ?? 0), duration: prog(spawn.ttlTicks, spawn.ttlTicksPerLevel, level, maxLevel, ticksToSecs)}));
            // The fuse is the whole feel of the ability - "drop it and back
            // off" only reads if the player knows how long they have.
            lines.push(t('tooltip.arms', {duration: ticksToSecs(spawn.armTicks ?? 0)}));
            break;
        }
        case 'taunt':
            lines.push(t('tooltip.taunt'));
            break;
        case 'detaunt':
            lines.push(t('tooltip.detaunt'));
            break;
        case 'light_aura':
            // Feedback pass B item 5: "Emits light" did not read as "this is
            // your light source in the dark" — say what it is for.
            lines.push(t('tooltip.light'));
            break;
        case 'shield_aura':
        case 'instant_shield': {
            const shield = effect.shield;
            let line = t('tooltip.shield', {amount: prog(shield.hp, shield.hpPerLevel, level, maxLevel, hpFmt, powerScale)});
            if (effect.type === 'instant_shield') {
                line += t('tooltip.for-duration', {duration: ticksToSecs(shield.durationTicks)});
            }
            lines.push(line + refresh);
            if (shield.targetsSelf) lines.push(selfTargetLine(effect, 'shields'));
            break;
        }
        case 'recall':
            lines.push(t('tooltip.recall'));
            break;
        case 'hot_aura':
        case 'instant_hot': {
            const hot = effect.hot;
            const duration = ticksToSecs(hot.tickCount * hot.interval);
            if (hot.fractionOfMax > 0) {
                // Curve-free, as on the heal branches: max HP already carries
                // f(L), so the server skips powerScale here too. Recover is the
                // first content to take this branch (D14) — before it, a
                // fractional HoT would have rendered "Heal over time: 0".
                lines.push(t('tooltip.hot.pct', {amount: prog(hot.fractionOfMax, hot.fractionOfMaxPerLevel, level, maxLevel, pct), hits: fmt(hot.tickCount), duration, refresh}));
            } else {
                lines.push(t('tooltip.hot.flat', {amount: prog(hot.hp, hot.hpPerLevel, level, maxLevel, hpFmt, powerScale), hits: fmt(hot.tickCount), duration, refresh}));
            }
            if (hot.targetsSelf) lines.push(selfTargetLine(effect, 'heals'));
            break;
        }
        case 'revive':
            lines.push(t('tooltip.revive', {pct: pct(effect.revive.healthFraction)}));
            break;
        case 'dash':
            lines.push(t('tooltip.dash', {distance: prog(effect.dash.distance, effect.dash.distancePerLevel, level, maxLevel)}));
            break;
        case 'charge':
            // The search distance is the generic Radius line below.
            lines.push(t('tooltip.charge'));
            break;
        case 'empower': {
            // One line naming what the next cooldown gains. "Hits" because a
            // DoT never crits (plan-effect-types-round-2.md L11).
            const empower = effect.empower;
            const gains: string[] = [];
            if (empower.instant) gains.push('instant cast');
            if (empower.free) gains.push('free');
            if (empower.crit) gains.push('its hits always crit');
            if (empower.factor) gains.push(`${fmt(empower.factor)}× damage and healing`);
            lines.push(`Your next cooldown within ${ticksToSecs(empower.durationTicks)}: ${gains.join(', ')}`);
            break;
        }
        case 'calm': {
            // Say what it is FOR, like light_aura: "calms enemies" reads as a
            // damage-free nothing. The break condition (any damage ends it,
            // your own aura included) is standalone ruling prose and rides the
            // skill's authored description since C8 (D1).
            const calm = effect.calm;
            lines.push(t('tooltip.calm', {duration: prog(calm.durationTicks, calm.durationTicksPerLevel, level, maxLevel, ticksToSecs)}));
            break;
        }
        case 'charm': {
            // The duration is the generated half. The two things a player
            // cannot see anywhere else - a charmed mob is a pet at ITS OWN
            // level (which is why charming an elite is worth a two-minute
            // cooldown), and it turns on you when the timer runs out (D11/L-F)
            // - are ruling prose and ride the skill's description since C8 (D1).
            const charm = effect.charm;
            lines.push(t('tooltip.charm', {duration: prog(charm.durationTicks, charm.durationTicksPerLevel, level, maxLevel, ticksToSecs)}));
            break;
        }
        case 'speed_burst': {
            // Both halves scale, so both go through prog() — the whole point of
            // the re-role is that the sprint gets longer AND faster with levels,
            // which the passive it replaced could not express.
            const speed = effect.speed;
            // The × rides the per-value renderer, not the joined string, or the
            // next-level preview reads "1.5 → 1.6×" with only one unit.
            const pace = prog(speed.factor, speed.factorPerLevel, level, maxLevel, n => t('tooltip.times', {n: fmt(n)}));
            const duration = prog(speed.durationTicks, speed.durationTicksPerLevel, level, maxLevel, ticksToSecs);
            // Who moves is authored since C4, and saying it is not decoration:
            // the caster of an ally-facing burst does NOT move faster, so the
            // shipped "Move …" sentence would have been a plain lie on it. The
            // self-only branch renders Swift byte-identically.
            const mover = speed.targetsSelf
                ? (effect.targetsAllies ? 'selfAndAllies' : 'self')
                : 'allies';
            lines.push(t('tooltip.speed-burst', {mover, pace, duration}));
            break;
        }
        case 'speed_aura':
            // The field form (plan-effect-types.md C4). Rendered on the
            // slow_aura pattern rather than the burst's sentence: an aura has no
            // lifetime of its own to name, so the cadence it re-applies at is
            // the second fact, and `refresh` carries it. Who it reaches rides
            // the shared targets line, which reads it off targetsAllies for
            // free — and the caster's exclusion (D9) is invisible here on
            // purpose, being a property of eligibility rather than of the
            // authored numbers.
            lines.push(t('tooltip.speed', {amount: prog(effect.speed.factor, effect.speed.factorPerLevel, level, maxLevel, n => t('tooltip.times', {n: fmt(n)})), refresh}));
            break;
        case 'stun': {
            // The duration line spells out that the target cannot ACT on
            // purpose: "Stuns for 3s" leaves a reader to guess whether it can
            // still attack, and the answer (no) is the entire difference
            // between this and a root. It is number-bearing, so it stays
            // generated; that damage does not break the hold is ruling prose
            // and rides the skill's description since C8 (D1).
            const stun = effect.stun;
            const held = prog(stun.durationTicks, stun.durationTicksPerLevel, level, maxLevel, ticksToSecs);
            lines.push(t('tooltip.stun', {held}));
            break;
        }
        case 'stealth':
            // D1 + D2 in one line: what it does, how long, and what ends it.
            lines.push(`Hides you from monsters for up to ${ticksToSecs(effect.stealth.durationTicks)}; they forget you. Dealing or taking damage ends it`);
            break;
        case 'fear': {
            // The stun line's shape: say it runs AND that it cannot act
            // (plan-effect-types-round-2.md C5, D22).
            const fear = effect.fear;
            const held = prog(fear.durationTicks, fear.durationTicksPerLevel, level, maxLevel, ticksToSecs);
            lines.push(`Fears its target for ${held}: it runs from you and cannot attack or use abilities`);
            break;
        }
        case 'retaliate_slow': {
            // Worded from the wearer's side, because that is who reads it: the
            // trigger is being hit, and the effect lands on someone else. Both
            // halves go through prog() even though the duration is authored
            // flat today — a retune that gives it a curve should not need this
            // line edited (the flat case renders as one value anyway).
            const retaliate = effect.retaliate;
            const share = prog(retaliate.fraction, retaliate.fractionPerLevel, level, maxLevel, pct);
            const duration = prog(retaliate.durationTicks, retaliate.durationTicksPerLevel, level, maxLevel, ticksToSecs);
            // That being hit is enough (it fires even off a fully absorbed
            // hit) is ruling prose and rides the description since C8 (D1).
            lines.push(t('tooltip.retaliate-slow', {share, duration}));
            break;
        }
        case 'retaliate_damage': {
            // The retaliate_slow line with an amount instead of a fraction, and
            // one line it does not need: the damage TYPE, which is what decides
            // whether the attacker shrugs the whole thing off. Physical stays
            // silent, the damage_aura rule.
            //
            // ⚑ No powerScale and no damageFactor here, unlike every other
            // damage line. The server reflects RAW AUTHORED DAMAGE — it never
            // passes the damage base-composition sites — so scaling it would
            // print a number that is never dealt.
            const reflect = effect.retaliateDamage;
            const amount = prog(reflect.hp, reflect.hpPerLevel, level, maxLevel, hpFmt);
            // Same trigger sentence as retaliate_slow, and same disposition:
            // ruling prose, on the description since C8 (D1).
            lines.push(t('tooltip.reflect', {amount}));
            if (reflect.tags.length > 1 || reflect.tags[0] !== 'physical') {
                lines.push(t('tooltip.damage-type', {types: damageTypes(reflect.tags)}));
            }
            break;
        }
        case 'retaliate_burst': {
            // The lifesteal_burst line inverted. WHICH damage the share is
            // taken from - the hit as the mob threw it, before this player's
            // own mitigation - is the fact a reader must have to price the
            // skill against a tanky build; it is ruling prose and rides the
            // skill's description since C8 (D1).
            //
            // ⚑ No powerScale and no damageFactor, like every reflect line: a
            // share is not an amount, and the server scales neither.
            const burst = effect.retaliateBurst;
            const share = prog(burst.fraction, burst.fractionPerLevel, level, maxLevel, pct);
            const window = prog(burst.durationTicks, burst.durationTicksPerLevel, level, maxLevel, ticksToSecs);
            // Thorns on others (plan-effect-types-round-2.md C2): the ally form
            // names its wearer; who that is rides the shared targets line. The
            // self-only form (Retribution) keeps its line unchanged.
            if (effect.targetsAllies) {
                lines.push(t('tooltip.thorns.other', {window, share}));
                if (burst.targetsSelf) lines.push(selfTargetLine(effect, 'applies'));
            } else {
                lines.push(t('tooltip.thorns.self', {window, share}));
            }
            if (burst.tags.length > 1 || burst.tags[0] !== 'physical') {
                lines.push(t('tooltip.damage-type', {types: damageTypes(burst.tags)}));
            }
            break;
        }
        case 'lifesteal_burst': {
            // The leech scales with level, the window deliberately does not —
            // the PO fixed it at six seconds, so only the fraction goes through
            // prog(). Worded as "of the damage you deal" rather than a bare
            // percentage because the number is meaningless without the base it
            // is a share of.
            const lifesteal = effect.lifesteal;
            const share = prog(lifesteal.fraction, lifesteal.fractionPerLevel, level, maxLevel, pct);
            // That it rides whichever aura is on is ruling prose and lives on
            // the skill's description since C8 (D1).
            lines.push(t('tooltip.lifesteal-burst', {share, duration: ticksToSecs(lifesteal.durationTicks)}));
            break;
        }
        case 'tick_rate': {
            const tickRate = effect.tickRate;
            const speed = tickRate.factor < 1
                ? t('tooltip.tick-rate.faster', {n: fmt(1 / tickRate.factor)})
                : t('tooltip.tick-rate.slower', {n: fmt(tickRate.factor)});
            lines.push(t('tooltip.tick-rate.line', {speed, duration: ticksToSecs(tickRate.durationTicks)}));
            break;
        }
        default:
            // Server data can't be compile-exhausted — the warn is the
            // tripwire for a new effect type missing its lines.
            console.warn(`SkillTooltip: unknown effect type "${effect.type}"`);
            lines.push(`(${effect.type})`);
    }

    const generics: EffectBlock['generics'] = {};
    // ⭐ DISTANCE IS SPELLED " m" EVERYWHERE (PO ruling 2026-08-19). World units
    // are what the server thinks in; "3u" is correct and unreadable, and the
    // three places that print a distance each said something different - "3u"
    // on the throw, "5 units" on the dash, a bare number here. A metre is the
    // right lie: a humanoid body is radius 0.3, so a unit is about a person
    // wide. Keep any new distance line on this spelling.
    if (effect.radius > 0) {
        generics.radius = t('tooltip.radius', {radius: prog(effect.radius, effect.radiusPerLevel, level, maxLevel)});
    }
    const targets = targetsLine(effect, level, maxLevel);
    if (targets) {
        generics.targets = targets;
    }

    const color = labelColor ?? effectColor(effect.type);
    const rendered: TooltipLine[] = lines.map((text, i) =>
        i === 0 && color ? {text, labelColor: color} : {text});

    // The cost is handed back rather than rendered here (N2/D5): effects
    // charged at the same trigger merge into one line at the skill level.
    // What keys the merge is the CHARGE TRIGGER, not the tick cadence — the
    // two are only the same thing for damage and heal auras, which pay on
    // every application. See COST_TRIGGER_TEXT.
    return {
        lines: rendered,
        generics,
        cost: isCosted
            ? {when, fraction: effect.costFractionOfMax, fractionPerLevel: effect.costFractionOfMaxPerLevel}
            : undefined,
    };
}

const GENERIC_KINDS: GenericKind[] = ['radius', 'targets'];

// The summon's own effects, rendered beneath the Summons line (round-7 item 3):
// each loadout skill runs through the SAME effectBlock every ability uses, so
// a retune of the totem's aura re-renders here for free. Three mirrors of the
// server, each pinned by test:
//   · the level is the authored loadout level raised to the summon skill's
//     level, clamped to the loadout skill's own max (RaiseLoadoutLevels);
//   · HP output composes f(owner level) × (1 + powerPerOwnerLevel × (L − 1))
//     (casterPowerScale × SummonPower) — effectBlock keeps that scale off
//     radii, fractions and CC, exactly as the server does;
//   · the player's damageFactor is NOT passed: Strong multiplies the PLAYER's
//     output, and the caster here is the summon.
// previewMax is pinned to the level so no nested "→" renders — the loadout
// levels only move through the summon skill, whose own lines keep the preview.
// An unresolvable ref (catalog gap) degrades to the bare Summons line.
//
// The summon's death triggers (plan-effect-types-round-2.md C7) follow under a
// "When it ends:" line, at their AUTHORED levels: the server fires them at the
// level the mob file names and never raises them.
function summonLoadoutLines(spawn: SkillEffect['spawn'], skillLevel: number, powerScale: number,
                            playerLevel: number,
                            resolveSkill: (id: number) => SkillDefinition | undefined): TooltipLine[] {
    const summonPower = playerLevel > 0 ? scaled(1, spawn.powerPerOwnerLevel, playerLevel) : 1;
    const out = summonSkillLines(spawn.summonLoadout ?? [], skillLevel, powerScale * summonPower, resolveSkill);
    const onDeath = summonSkillLines(spawn.summonOnDeath ?? [], 0, powerScale * summonPower, resolveSkill);
    if (onDeath.length > 0) {
        out.push({text: '↳ When it ends:'}, ...onDeath);
    }
    return out;
}

// summonSkillLines renders summon skill refs through effectBlock. raiseTo is
// the summon skill's level the loadout is raised to (0 = authored level only).
function summonSkillLines(refs: SummonSkillRef[], raiseTo: number, scale: number,
                          resolveSkill: (id: number) => SkillDefinition | undefined): TooltipLine[] {
    const out: TooltipLine[] = [];
    for (const ref of refs) {
        const def = resolveSkill(ref.skillId);
        if (!def) continue;
        const level = Math.max(ref.level, Math.min(raiseTo, def.maxLevel));
        for (const effect of def.effects) {
            if (effect.type === 'spawn') continue; // a summon summoning: render one level deep only
            const block = effectBlock(effect, level, level, scale, false, false);
            for (const line of block.lines) {
                out.push({text: t('tooltip.sub-line', {line: line.text}), labelColor: line.labelColor});
            }
            for (const kind of GENERIC_KINDS) {
                if (block.generics[kind] !== undefined) {
                    out.push({text: t('tooltip.sub-line', {line: block.generics[kind]})});
                }
            }
        }
    }
    return out;
}

// powerScale is f(character level), maxHealth is the live Focus pool and
// costFactor the player's cost-reduction multiplier — all passed in rather than
// read here so the whole formatter stays pure and DOM-free (and testable at
// both ends of the curve without a loaded catalog). maxHealth 0 means
// "unknown", and falls the cost lines back to the authored percentage.
//
// showNextLevel is whether the caller can actually buy the next level right now
// (PO 2026-08-01: the same affordability rule the + button greys on). The
// next-level preview answers exactly one question — "what does the point I am
// about to spend get me?" — so with no point to spend it is noise, and a
// tooltip is the wrong place to advertise numbers the player cannot reach yet.
// playerLevel feeds the summon-power composition only (summonLoadoutLines); 0
// means "no snapshot yet" and leaves the multiplier neutral. resolveSkill is
// injected so the formatter stays pure — the app passes the catalog lookup,
// tests pass fixtures, and the default keeps every existing call site working.
// A campfire trait's one number line (plan-campfire-traits CT2), generated from
// the served campTrait block: a trait has no effects, and its total is
// perLevel × level, which is prog() with perLevel as the base (level 0 renders
// 0). The heal trait counts camp-aura LEVELS, not a percent: the aura's own
// numbers live on its catalog entry, and restating one here would drift.
function campTraitLine(trait: CampTraitDef, level: number, previewMax: number): string {
    const signed = (render: (n: number) => string) => (n: number) => `+${render(n)}`;
    const amount = (render: (n: number) => string) =>
        prog(trait.perLevel, trait.perLevel, level, previewMax, signed(render));
    switch (trait.kind) {
        case 'duration':
            return t('tooltip.camp-trait.duration', {amount: amount(ticksToSecs)});
        case 'heal':
            return t('tooltip.camp-trait.heal', {amount: amount(fmt)});
        case 'charges':
            return t('tooltip.camp-trait.charges', {amount: amount(fmt)});
        default:
            return t('tooltip.camp-trait.buff', {stat: STAT_LABELS[trait.stat] ?? trait.stat, amount: amount(pct)});
    }
}

export function formatSkillTooltip(def: SkillDefinition, level: number, powerScale: number,
                                   maxHealth: number = 0, costFactor: number = 1,
                                   showNextLevel: boolean = true,
                                   damageFactor: number = 1,
                                   playerLevel: number = 0,
                                   resolveSkill: (id: number) => SkillDefinition | undefined = skillDefinition): TooltipContent {
    const cost = costRenderer(maxHealth, costFactor);
    // One cap gates every "→" in the tooltip, because every level-scaled value
    // renders through prog() and prog() previews only while level < cap. Capping
    // at the current level is therefore the whole feature — no per-line work,
    // and a new effect type inherits the gating for free.
    //
    // It is a RENDERING cap only: the subtitle below still reads def.maxLevel,
    // so the player keeps seeing how far the skill can go.
    const previewMax = showNextLevel ? def.maxLevel : level;
    // N2 cadence collapse: when MORE THAN ONE ticking effect renders the same
    // cadence (post-R3 the normal case — every multi-effect aura is on one
    // beat), the per-line suffixes come off and the beat prints once at the
    // bottom with the shared generics. A single ticking effect keeps its
    // inline cadence: "Damage: 14 every 1.32s" reads better than a two-line
    // split, and the 2026-07-21 no-"Ticks every"-line ruling still binds
    // there.
    const intervals = def.effects
        .map(effect => effectIntervalString(effect, level, previewMax))
        .filter(interval => interval !== null);
    const sharedCadence = intervals.length > 1 && intervals.every(i => i === intervals[0])
        ? intervals[0] : null;
    // Where the cost lines go follows how the cost is CHARGED (D8 + D5): an
    // aura pays per effect, grouped by charge trigger below; a cooldown pays
    // the SUM of its effects once on cast, so it prints once beside the
    // cooldown — three summon effects at 2 % each must not read as "2 %"
    // three times when the cast takes 6 %.
    const perEffectCost = def.category !== 'cooldown';
    // Identical spawn effects collapse into one counted "Summons 3× …" line
    // (round-7 item 3's Call-for-Aid half). Only spawns dedupe — they are the
    // one type authored as repeats-meaning-multiples — and the cost machinery
    // is unaffected: every summon is a cooldown today, and the per-cast sum
    // below reads def.effects, never this list.
    const renderEffects: { effect: SkillEffect, count: number }[] = [];
    const spawnGroups = new Map<string, { effect: SkillEffect, count: number }>();
    for (const effect of def.effects) {
        // ⚑ Deliberately 'spawn' ALONE, not its remote twin: the dedupe exists
        // for Call-for-Aid's three identical squad members, and the key is the
        // PAYLOAD, which both types share, so folding spawn_at_anchor in here
        // would let a skill authoring both placements of one mob collapse two
        // different lines into one.
        if (effect.type === 'spawn') {
            const key = JSON.stringify([effect.spawn, effect.costFractionOfMax, effect.costFractionOfMaxPerLevel]);
            const group = spawnGroups.get(key);
            if (group) {
                group.count++;
                continue;
            }
            const entry = {effect, count: 1};
            spawnGroups.set(key, entry);
            renderEffects.push(entry);
            continue;
        }
        renderEffects.push({effect, count: 1});
    }
    const blocks = renderEffects.map(({effect, count}) => {
        const block = effectBlock(effect, level, previewMax, powerScale,
            perEffectCost && scaled(effect.costFractionOfMax, effect.costFractionOfMaxPerLevel, level) > 0,
            sharedCadence !== null, damageFactor, count, def.category === 'aura');
        // Both placements carry the same payload, so both get the loadout
        // lines. Omitting the remote one would lose an anchored summon's
        // abilities silently the day one has any (plan-portal-spells.md D11).
        if (effect.type === 'spawn' || effect.type === 'spawn_at_anchor' || effect.type === 'projectile') {
            // Right after the Summons line, before the summon-power line.
            block.lines.splice(1, 0,
                ...summonLoadoutLines(effect.spawn, level, powerScale, playerLevel, resolveSkill));
        }
        return block;
    });

    // A generic kind is shared when every effect that renders it renders it
    // identically — then it prints once at the bottom instead of per effect.
    // Kinds that differ between effects stay inside their effect's block.
    const isShared: { [kind in GenericKind]?: boolean } = {};
    for (const kind of GENERIC_KINDS) {
        const rendered = blocks.map(b => b.generics[kind]).filter(text => text !== undefined);
        isShared[kind] = rendered.length > 0 && rendered.every(text => text === rendered[0]);
    }

    const lines: TooltipLine[] = [];
    for (const block of blocks) {
        lines.push(...block.lines);
        for (const kind of GENERIC_KINDS) {
            if (!isShared[kind] && block.generics[kind] !== undefined) {
                lines.push({text: block.generics[kind]});
            }
        }
    }
    for (const kind of GENERIC_KINDS) {
        if (isShared[kind]) {
            lines.push({text: blocks.find(b => b.generics[kind] !== undefined).generics[kind]});
        }
    }
    // The shared beat, once (N2). Deliberately NOT a GenericKind: an unshared
    // cadence renders as an inline suffix, not as a per-block line, so the
    // radius/targets machinery (which prints unshared kinds inside blocks)
    // would double-print it.
    if (sharedCadence !== null) {
        lines.push({text: t('tooltip.ticks-every', {interval: sharedCadence})});
    }

    // Cost lines, grouped by charge trigger (N2/D5) in first-appearance
    // order. One combined per-tick figure was offered and rejected (D5):
    // Warbanner's damage and heal really are charged every beat, but its
    // shield only when one goes up or is refilled and its slow is free — one
    // number would claim a price the server does not charge, reintroducing
    // exactly the discrepancy 194036c8 closed.
    const costGroups = new Map<string, EffectCostEntry[]>();
    for (const block of blocks) {
        if (!block.cost) continue;
        const group = costGroups.get(block.cost.when);
        if (group) group.push(block.cost);
        else costGroups.set(block.cost.when, [block.cost]);
    }
    for (const [when, entries] of costGroups) {
        const fractionsAt = (l: number) =>
            entries.map(e => Math.max(0, scaled(e.fraction, e.fractionPerLevel, l)));
        // prog()'s preview semantics on a summed value: show "cur → next" only
        // below the preview cap and only when the endpoints render apart.
        const current = cost.sum(fractionsAt(level));
        let amount = current;
        if (level < previewMax) {
            const next = cost.sum(fractionsAt(level + 1));
            if (next !== current) {
                amount = t('tooltip.progression', {current, next});
            }
        }
        lines.push({text: t('tooltip.costs', {amount, unit: cost.unit, when}), labelColor: FOCUS_COLOR_CSS});
    }

    // The faction scope is a property of the SKILL, not of any one effect
    // (plan-faction-flips D8: authored on the skill, then stamped onto its
    // effects purely so the runtime gate can read it per effect). So it renders
    // HERE, beside cooldown and cast time, and never as a case in the per-effect
    // switch — that switch is where it would become per-spell hardcoding.
    //
    // ⭐ The consequence is the acceptance test: a NEW faction-scoped skill, or
    // an existing one rescoped to another faction, needs no frontend change at
    // all. Same property L-L pins server-side, one layer up.
    //
    // The Set only collapses EXACT repeats — two distinct factions that share a
    // display name (`predator` and `wildlife_predator` are both "Predators")
    // would otherwise print the same word twice.
    if (def.targetFactions?.length) {
        lines.push({text: t('tooltip.affects', {factions: formatList([...new Set(def.targetFactions)])})});
    }
    if (def.category === 'cooldown') {
        const castCost = (l: number) => def.effects.reduce(
            (sum, e) => sum + Math.max(0, scaled(e.costFractionOfMax, e.costFractionOfMaxPerLevel, l)), 0);
        if (castCost(level) > 0) {
            // prog() scales one base+perLevel pair; a summed cost needs the sum
            // evaluated at each level, so the sum itself is passed as the base
            // with its own per-level delta.
            // The slope stays measured across the REAL level range — previewMax
            // decides whether a next value is shown, never what it would be.
            const step = def.maxLevel > 1 ? (castCost(def.maxLevel) - castCost(1)) / (def.maxLevel - 1) : 0;
            // The conversion to points happens on the SUM here, not per effect:
            // a cooldown pays every effect in one deduction, so cooldownCostHP
            // totals the raw fractions and rounds once (sys/skill_cost.go).
            // Rounding per effect would print 3 points for three 0.2 % summons
            // that cost 1.
            lines.push({
                text: t('tooltip.costs-per-cast', {amount: prog(castCost(1), step, level, previewMax, cost.render), unit: cost.unit}),
                labelColor: FOCUS_COLOR_CSS,
            });
        }
    }
    if (def.cooldownTicks > 0) {
        lines.push({text: t('tooltip.cooldown', {duration: prog(def.cooldownTicks, def.cooldownTicksPerLevel, level, previewMax, ticksToSecs)})});
    }
    if (def.castTicks > 0) {
        const interrupt = def.castInterruptedByDamage ? t('tooltip.interrupted') : '';
        lines.push({text: t('tooltip.cast-time', {duration: prog(def.castTicks, def.castTicksPerLevel, level, previewMax, ticksToSecs), interrupt})});
    }
    if (def.campTrait) {
        lines.push({text: campTraitLine(def.campTrait, level, previewMax)});
    }
    return {
        title: def.displayName,
        // A character entry has no levels (plan-character-entries D1): its
        // kind alone, no "Lv 1/1".
        subtitle: def.category === 'character'
            ? CATEGORY_LABELS.character
            : t('tooltip.subtitle', {category: CATEGORY_LABELS[def.category] ?? def.category, level: fmt(level), max: fmt(def.maxLevel)}),
        // Straight through: the field is prose by ruling, so nothing here
        // scales, formats or level-previews it.
        description: def.description,
        lines,
    };
}

// --- shared tooltip element + delegated hover wiring ---

let tooltipElement: HTMLElement | null = null;
let currentAnchor: HTMLElement | null = null;

// Unspent skill points, pushed in by HUD.updateSkillPointsDisplay every time
// the server count changes. Only the next-level preview reads it.
let availableSkillPoints = 0;

// Unspent campfire points, pushed in the same way (plan-campfire-traits CT2).
let availableCampPoints = 0;

export function setAvailableCampPoints(points: number) {
    availableCampPoints = points;
}

export function setAvailableSkillPoints(points: number) {
    availableSkillPoints = points;
}

function ensureTooltipElement(): HTMLElement {
    if (!tooltipElement) {
        tooltipElement = document.createElement('div');
        // ⚑ The id says "skill" but the element is shared: the baseline-utility
        // buttons render through it too since 2026-08-03. Kept as-is because
        // five browser harnesses and the stylesheet key on it, and the rename
        // would buy nothing but the name.
        tooltipElement.id = 'skillTooltip';
        tooltipElement.classList.add('hidden');
        document.body.appendChild(tooltipElement);
    }
    return tooltipElement;
}

export function hideTooltip() {
    currentAnchor = null;
    tooltipElement?.classList.add('hidden');
}

/** The element the tooltip is open on, or null. The buff tray re-renders a hovered circle's time line off it. */
export function tooltipAnchor(): HTMLElement | null {
    return currentAnchor;
}

// showEffectTooltip is the buff tray's hover (plan-buff-tray.md D12/D14): the
// skill's own tooltip at the given level, with NO next-level preview (a circle
// is not a spend surface), plus one appended time line the tray words (§9 P6:
// "12 s left", or "while in range" for a circle an aura keeps up). The line
// shown is stamped on the anchor so the tray can re-render only when it would
// change.
export function showEffectTooltip(anchor: HTMLElement, skillId: number, level: number, timeLine: string) {
    const def = skillDefinition(skillId);
    if (!def) {
        hideTooltip();
        return;
    }
    const content = formatSkillTooltip(def, level, powerScaleAt(getLocalPlayerLevel()),
        getLocalPlayerMaxHealth(), getLocalPlayerCostFactor(), false,
        getLocalPlayerDamageFactor(), getLocalPlayerLevel());
    content.lines.push({text: timeLine});
    anchor.dataset.timeLine = timeLine;
    showTooltip(anchor, content);
}

function showSkillTooltip(anchor: HTMLElement, skillId: number, level: number) {
    const def = skillDefinition(skillId);
    if (!def) {
        // Catalog not loaded (or fetch failed) — names fall back, tooltips
        // simply don't show.
        hideTooltip();
        return;
    }
    // getLocalPlayerLevel lives in the mob catalog because the nameplate
    // difficulty tint (its first consumer) already owned the mob side; it is
    // live-updated from every snapshot by Player.updateFromBackend.
    // "Can I buy the next level right now?" — deliberately the affordability
    // rule the + button already greys on (HUD.updateSpellbook), not the weaker
    // "do I hold any point at all": levels cost 1–3 points on the D10 curve, so
    // the two answers differ, and a preview showing while the button is dead
    // would be advertising a spend the player cannot make.
    // A campfire trait is bought from its own pool at a flat 1 point a level
    // (plan-campfire-traits R5), never through the ability cost curve (L2).
    const nextCost = skillPointCost(def.maxLevel, level + 1);
    const canSpend = def.category === 'camp'
        ? level < def.maxLevel && availableCampPoints >= 1
        : nextCost > 0 && availableSkillPoints >= nextCost;
    showTooltip(anchor, formatSkillTooltip(def, level, powerScaleAt(getLocalPlayerLevel()),
        getLocalPlayerMaxHealth(), getLocalPlayerCostFactor(), canSpend,
        getLocalPlayerDamageFactor(), getLocalPlayerLevel()));
}

// showTooltip renders any TooltipContent beside an anchor. Split out of the
// skill path so the baseline-utility buttons render through the SAME element,
// styling and placement as every ability (PO 2026-08-03: the native title=
// tooltip they had before read as a bug, because it was the only hover in the
// HUD that looked like the browser instead of the game).
export function showTooltip(anchor: HTMLElement, content: TooltipContent) {
    currentAnchor = anchor;
    const element = ensureTooltipElement();

    element.innerHTML = '';
    const title = document.createElement('div');
    title.className = 'tooltipTitle';
    title.textContent = content.title;
    element.appendChild(title);
    const subtitle = document.createElement('div');
    subtitle.className = 'tooltipSubtitle';
    subtitle.textContent = content.subtitle;
    element.appendChild(subtitle);
    // D2: the plain-language "what does this do" sits between the subtitle and
    // the numbers - the reverse of the WoW flavour-text-at-the-bottom
    // convention, chosen because this game documents no mechanic anywhere else.
    // Rendered only when authored, so an undescribed skill keeps today's
    // spacing exactly.
    if (content.description) {
        const description = document.createElement('div');
        description.className = 'tooltipDescription';
        description.textContent = content.description;
        element.appendChild(description);
    }
    for (const {text, labelColor} of content.lines) {
        const line = document.createElement('div');
        line.className = 'tooltipLine';
        const colon = text.indexOf(':');
        if (labelColor && colon > 0) {
            // "Damage: 6 → 7.2" — tint the label, keep the numbers neutral
            // (PO pick: colored label only).
            const label = document.createElement('span');
            label.className = 'tooltipLabel';
            label.style.color = labelColor;
            label.textContent = text.slice(0, colon + 1);
            line.appendChild(label);
            line.appendChild(document.createTextNode(text.slice(colon + 1)));
        } else if (labelColor) {
            // Colon-free main lines ("Emits light") tint whole.
            line.style.color = labelColor;
            line.textContent = text;
        } else {
            line.textContent = text;
        }
        element.appendChild(line);
    }

    // Anchored placement (PO pick): beside the element, flipped left when it
    // would overflow, clamped to the viewport. The two spacing knobs live in
    // the sheet (#skillTooltip --tooltip-gap/--tooltip-margin, C6) so they are
    // tunable from CSS; the fallbacks cover jsdom and a missing sheet.
    element.classList.remove('hidden');
    const style = getComputedStyle(element);
    const gapRead = parseFloat(style.getPropertyValue('--tooltip-gap'));
    const marginRead = parseFloat(style.getPropertyValue('--tooltip-margin'));
    const gap = Number.isFinite(gapRead) ? gapRead : 8;
    const margin = Number.isFinite(marginRead) ? marginRead : 4;
    const rect = anchor.getBoundingClientRect();
    const width = element.offsetWidth;
    const height = element.offsetHeight;
    let x = rect.right + gap;
    if (x + width > window.innerWidth - margin) {
        x = rect.left - width - gap;
    }
    x = Math.max(margin, x);
    let y = Math.min(rect.top, window.innerHeight - height - margin);
    y = Math.max(margin, y);
    element.style.left = `${x}px`;
    element.style.top = `${y}px`;
}

// attachTooltips wires delegated hover handling onto a container whose entries
// match `selector`. Hover works on pointerenter semantics via pointerover/out —
// the MouseManager pointerdown gotcha does not affect hover events.
//
// `show` is called with the hovered entry and decides what to render; it is a
// callback rather than a content value because both callers need the CURRENT
// state at hover time (a skill's level, a utility's charge count), not the
// state at wiring time.
//
// `holdMs` swaps hover for a HELD press (the buff tray on the phone,
// plan-buff-tray.md D12): a plain tap opens nothing, a press held `holdMs`
// opens the tooltip, and lifting, sliding off or the browser cancelling the
// touch closes it. Opt-in per container on purpose: the spellbook and the
// loadout lists keep their phone behaviour.
export function attachTooltips(container: HTMLElement, selector: string,
                               show: (entry: HTMLElement) => void, holdMs?: number) {
    if (holdMs !== undefined) {
        attachHoldTooltips(container, selector, show, holdMs);
        return;
    }
    container.addEventListener('pointerover', (e) => {
        const entry = (e.target as HTMLElement).closest(selector) as HTMLElement | null;
        if (!entry || !container.contains(entry)) {
            return;
        }
        if (entry === currentAnchor) {
            return; // still on the same entry, moving between its children
        }
        show(entry);
    });
    container.addEventListener('pointerout', (e) => {
        const entry = (e.target as HTMLElement).closest(selector);
        const goingTo = e.relatedTarget as HTMLElement | null;
        if (entry && goingTo && entry.contains(goingTo)) {
            return; // moving within the same entry
        }
        hideTooltip();
    });
    // Clicks re-render lists and equip/activate — the anchored element may
    // vanish under the pointer, so drop the tooltip.
    container.addEventListener('pointerdown', hideTooltip);
}

// A press that moves further than this is a drag, not a hold. [PLACEHOLDER]
const HOLD_SLOP_PX = 8;

function attachHoldTooltips(container: HTMLElement, selector: string,
                            show: (entry: HTMLElement) => void, holdMs: number) {
    let timer: ReturnType<typeof setTimeout> | undefined;
    let pressed = false; // a press began on an entry and has not ended
    let startX = 0;
    let startY = 0;
    const release = () => {
        if (!pressed) {
            return;
        }
        pressed = false;
        clearTimeout(timer);
        timer = undefined;
        hideTooltip();
    };
    container.addEventListener('pointerdown', (e) => {
        release();
        const entry = (e.target as HTMLElement).closest(selector) as HTMLElement | null;
        if (!entry || !container.contains(entry)) {
            return;
        }
        pressed = true;
        startX = e.clientX;
        startY = e.clientY;
        timer = setTimeout(() => {
            timer = undefined;
            if (entry.isConnected) {
                show(entry);
            }
        }, holdMs);
    });
    container.addEventListener('pointermove', (e) => {
        if (pressed && Math.hypot(e.clientX - startX, e.clientY - startY) > HOLD_SLOP_PX) {
            release();
        }
    });
    container.addEventListener('pointerup', release);
    container.addEventListener('pointercancel', release);
    // A long press is the browser's context-menu gesture on Android (~500 ms).
    container.addEventListener('contextmenu', (e) => e.preventDefault());
}

// attachSkillTooltips is attachTooltips over the catalog: the spellbook and the
// three loadout slot lists, whose entries carry data-skill-id.
export function attachSkillTooltips(container: HTMLElement, levelOf: (skillId: number) => number) {
    attachTooltips(container, '[data-skill-id]', (entry) => {
        const skillId = Number(entry.dataset.skillId);
        if (!skillId) {
            hideTooltip();
            return;
        }
        showSkillTooltip(entry, skillId, levelOf(skillId));
    });
}
