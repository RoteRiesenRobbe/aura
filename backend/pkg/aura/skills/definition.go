package skills

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/factions"
)

type SkillID int

func (s SkillID) String() string {
	return fmt.Sprintf("SkillID(%d)", s)
}

type SkillCategory int

const (
	SkillCategoryNone SkillCategory = iota
	SkillCategoryActiveAura
	SkillCategoryPassive
	SkillCategoryCooldown
	// SkillCategoryCamp is a campfire trait (camp.go, plan-campfire-traits D2).
	SkillCategoryCamp
	// SkillCategoryCharacter is a permanent slotless entry (character.go,
	// plan-character-entries D1).
	SkillCategoryCharacter
)

var skillCategoryMap = map[string]SkillCategory{
	"active_aura": SkillCategoryActiveAura,
	"passive":     SkillCategoryPassive,
	"cooldown":    SkillCategoryCooldown,
	"camp":        SkillCategoryCamp,
	"character":   SkillCategoryCharacter,
}

type EffectType int

const (
	EffectTypeNone EffectType = iota
	EffectTypeDamageAura
	EffectTypeHealAura
	EffectTypeStatMultiplier
	EffectTypeInstantDamage
	EffectTypeSlowAura
	EffectTypeSelfHeal
	EffectTypeResistAura
	EffectTypeResistPassive
	EffectTypeDotAura
	EffectTypeInstantDot
	EffectTypeSpawn
	EffectTypeTaunt
	EffectTypeDetaunt
	EffectTypeLightAura
	EffectTypeShieldAura
	EffectTypeInstantShield
	EffectTypeRecall
	EffectTypeHotAura
	EffectTypeInstantHot
	EffectTypeRevive
	EffectTypeDash
	EffectTypeTickRate
	EffectTypeCalm
	EffectTypeCharm
	EffectTypeSpeedBurst
	EffectTypeLifestealBurst
	EffectTypeRetaliateSlow
	EffectTypeRetaliateDamage
	EffectTypeRetaliateBurst
	EffectTypeStun
	EffectTypeInstantResist
	EffectTypeSpeedAura
	EffectTypeSpawnAtAnchor
	EffectTypeProjectile
	EffectTypeInstantSlow
	EffectTypeStatAura
	EffectTypeInstantStat
	EffectTypeCharge
	EffectTypeEmpower
	EffectTypeFear
	EffectTypeStealth
)

// HasVisibleTickCadence reports whether an active-aura effect produces a
// periodic on-ring HIT worth drawing a tick indicator for (skill-vocab chunk
// 6). Only the five output auras qualify: damage/heal land a visible event each
// tick, dot/hot re-apply on their authored cadence, and shield re-applies its
// absorb pool on its own. State + visual effects (slow, resist, light) re-apply
// too — often at interval 1 — but show no per-tick hit, so an indicator would
// just strobe; those report the wire 0 (no indicator) instead. Instants are not
// auras and have no cadence to indicate.
//
// shield_aura was missing here until the round-5 playtest fix (2026-07-26):
// a RallyDrummer's ring gave no read on when the next shield lands. It had
// fallen to the default alongside the state effects, but neither half of that
// justification holds for shields — RallyDrum and WarbannerShield are authored
// tickInterval 30 (1 s), not 1, and a shield application is visible: the absorb
// pool refills and the pip is already on the bar.
func HasVisibleTickCadence(t EffectType) bool {
	switch t {
	case EffectTypeDamageAura, EffectTypeHealAura, EffectTypeDotAura, EffectTypeHotAura, EffectTypeShieldAura:
		return true
	default:
		return false
	}
}

// ParseEffectType resolves an authored effect-type name to its EffectType, the
// mobs.ParseRole shape. Reports false for an unknown name rather than a zero
// value that would silently read as damage_aura.
//
// It exists so a caller outside the loader can talk about effect types in the
// authored vocabulary without keeping a second copy of the table — which is the
// §35 duplication class. Its first caller is the cost-drain content guard,
// which reads api/shared-constants.json's charge-trigger taxonomy (authored as
// "dot_aura", …) and has to reach the enum from it.
func ParseEffectType(name string) (EffectType, bool) {
	t, ok := effectTypeMap[name]
	return t, ok
}

var effectTypeMap = map[string]EffectType{
	"damage_aura":     EffectTypeDamageAura,
	"heal_aura":       EffectTypeHealAura,
	"stat_multiplier": EffectTypeStatMultiplier,
	"instant_damage":  EffectTypeInstantDamage,
	"slow_aura":       EffectTypeSlowAura,
	"self_heal":       EffectTypeSelfHeal,
	"resist_aura":     EffectTypeResistAura,
	"resist_passive":  EffectTypeResistPassive,
	"dot_aura":        EffectTypeDotAura,
	"instant_dot":     EffectTypeInstantDot,
	"spawn":           EffectTypeSpawn,
	"taunt":           EffectTypeTaunt,
	"detaunt":         EffectTypeDetaunt,
	"light_aura":      EffectTypeLightAura,
	"shield_aura":     EffectTypeShieldAura,
	"instant_shield":  EffectTypeInstantShield,
	"recall":          EffectTypeRecall,
	"hot_aura":        EffectTypeHotAura,
	"instant_hot":     EffectTypeInstantHot,
	"revive":          EffectTypeRevive,
	"dash":            EffectTypeDash,
	"tick_rate":       EffectTypeTickRate,
	"calm":            EffectTypeCalm,
	"charm":           EffectTypeCharm,
	"speed_burst":     EffectTypeSpeedBurst,
	"lifesteal_burst": EffectTypeLifestealBurst,
	"retaliate_slow":  EffectTypeRetaliateSlow,
	// The catalog's wire name comes from this table by reversal
	// (catalog.go reverseNames), so the client's tooltip switch reads
	// "retaliate_damage" the moment this entry exists. No generated code.
	"retaliate_damage": EffectTypeRetaliateDamage,
	"retaliate_burst":  EffectTypeRetaliateBurst,
	"stun":             EffectTypeStun,
	// The resist row's cooldown cell (plan-effect-types.md D5): the generic
	// instant twin of resist_aura, filling the dispatch grid's one empty resist
	// slot. Invulnerability is its first content, but it opens ordinary timed
	// resist cooldowns as free content too, which is why it beat a bespoke
	// invulnerability type.
	"instant_resist": EffectTypeInstantResist,
	// The speed row's AURA cell (plan-effect-types.md C4/D8): the same
	// SpeedParams payload speed_burst carries, delivered as a field instead of
	// as a cast. Ally-facing only — the caster is excluded by construction (D9)
	// and dragging an enemy is slow_aura's axis, not this one.
	"speed_aura": EffectTypeSpeedAura,
	// spawn's remote twin (plan-portal-spells.md D4): the same SpawnParams
	// payload, placed at the caster's BOUND CAMPFIRE instead of beside the
	// caster. It is a second type rather than a placement key on `spawn`
	// because the placement decides the precondition too - an anchored spawn
	// cannot fire at all without a bound fire, while FireTotem must keep
	// firing for a character who has never seen one.
	"spawn_at_anchor": EffectTypeSpawnAtAnchor,
	// spawn's THROWN twin (plan-prototype-projectile.md D2): the same
	// SpawnParams payload, placed forwardUnits ahead of the caster along their
	// last walking direction instead of beside them, with the spawned entity's
	// own cooldown loadout armed to armTicks so it detonates on its own. A third
	// type rather than a placement key for spawn_at_anchor's reason: the
	// placement decides the payload (a throw needs a distance and an arming
	// delay, a summon beside you needs neither).
	"projectile": EffectTypeProjectile,
	// The slow row's cooldown cell (plan-aura-drawbacks.md C2, D3), the
	// instant_resist twin: slow_aura's SlowParams payload delivered by a
	// one-shot, capped query circle with an authored lifetime instead of a
	// field re-applied every beat.
	"instant_slow": EffectTypeInstantSlow,
	// Stat buffs and debuffs on others (plan-effect-types-round-2.md C1, D11):
	// the resist pair's shape with the stat_multiplier payload. One aura, one
	// cooldown; the sign of the bonus decides buff or debuff.
	"stat_aura":    EffectTypeStatAura,
	"instant_stat": EffectTypeInstantStat,
	// Charge (plan-effect-types-round-2.md C3, D18): the nearest enemy in a
	// search radius, then a dash to contact along dash's stepped probe.
	"charge": EffectTypeCharge,
	// Empower next cast (plan-effect-types-round-2.md C4, D7, D20): arms the
	// caster's next cooldown with any mix of instant, free, crit and a factor.
	"empower": EffectTypeEmpower,
	// Fear (plan-effect-types-round-2.md C5, D22): a moving stun. The target
	// runs from the caster and cannot cast; it shares stun's hard-CC ladder.
	"fear": EffectTypeFear,
	// Stealth (plan-effect-types-round-2.md C6, D1-D3): self-only, hidden from
	// mobs until the cap runs out or damage moves HP either way.
	"stealth": EffectTypeStealth,
}

// Selector decides which of the in-range candidates a capped effect actually
// affects (roadmap.md item 11). It only matters once maxTargets caps the
// set — an uncapped effect hits everything in range regardless of selector.
type Selector int

const (
	SelectorNearest      Selector = iota // default: closest to the caster
	SelectorLowestHealth                 // most-wounded by current/max ratio
	SelectorAll                          // explicit AoE-all, ignores maxTargets
)

// selectorMap parses the JSON `selector` field. Absent → nearest (the default
// for every aura and heal — positioning steers the single target).
var selectorMap = map[string]Selector{
	"":              SelectorNearest,
	"nearest":       SelectorNearest,
	"lowest_health": SelectorLowestHealth,
	"all":           SelectorAll,
}

// DamageTagPhysical is the reserved default damage tag (item 11 Phase 2).
// Damage effects with no explicit `damageTags` are normalized to it at parse
// time, so armor-style resistance (a "physical" entry in a resistance map)
// applies to untyped damage like any other tag.
const DamageTagPhysical = "physical"

// The two vocabularies (plan-numbers-rewrite D4). They used to be ONE — a hit
// carried `damageTags` and a `gatedDamageTags` bool decided whether the target's
// resistance map was read as mitigation or as a lock. That overload is what let
// "a turnip resists everything except harvest" be written in the same words as
// "a wolf takes half damage from fire", when they are not the same idea at all:
// one is a resistance, the other is a lock and key.
//
// Splitting them means each gets the validation it actually wants, and — the
// point — neither can be typo'd into the other. `damageTags: ["harvst"]` used
// to be a skill that silently hit nothing; now it does not load.

// DamageTypes is the CLOSED vocabulary a damage payload may declare. Closed
// because these are the axis builds and mob resistances are balanced against:
// an unknown type is a typo, not an extension point.
//
// ⚑ `frost` and `nature` ship with no skill carrying them (D4, accepted
// deliberately) — the Slow/Calm line reads as frost and the wildlife line as
// nature once later content fills them in.
var DamageTypes = map[string]bool{
	"physical": true,
	"fire":     true,
	"frost":    true,
	"nature":   true,
	"poison":   true,
	"bleed":    true,
	// miasma is the swamp's rot (content-zone-7-swamp.md C1): only the world
	// deals it, so a mob immune to it shrugs off the bog and loses nothing a
	// player build leans on.
	"miasma": true,
}

// GateKeys is the CLOSED vocabulary of lock-and-key tags (GDD §5 chore gates).
// A gated effect names exactly one; a mob opts in by listing it in
// `factors.gateKeys`. Nothing else can be damaged by that effect at all — which
// is why the key is not a damage type and never touches resistance math.
var GateKeys = map[string]bool{
	"chop":    true,
	"harvest": true,
	"smash":   true,
}

// validateDamageTypes rejects anything outside the closed vocabulary, naming
// what was authored — the whole value of closing the list.
func validateDamageTypes(tags []string) error {
	for _, tag := range tags {
		if !DamageTypes[tag] {
			if GateKeys[tag] {
				return fmt.Errorf("damageTags: %q is a GATE KEY, not a damage type — author it as gateKey", tag)
			}
			return fmt.Errorf("damageTags: unknown damage type %q", tag)
		}
	}
	return nil
}

// Supported stat_multiplier stat names. A stat listed here must actually be
// applied somewhere (movementSpeed: core/input.go; maxHealth:
// player.PoolFactor) — accepting an unapplied stat would be a silent
// no-op, which is why unknown names hard-fail at load.
const (
	StatMovementSpeed   = "movementSpeed"
	StatMaxHealth       = "maxHealth"
	StatDamageReduction = "damageReduction" // applied in player.takeDamage
	StatCritChance      = "critChance"      // applied in sys.rollHitDamage (§4.3 amendment, backlog §23)
	StatDamageDealt     = "damageDealt"     // applied at sys' outgoing-damage base sites (Strong, triage 2026-07-21)
	// StatCostReduction is the first stat that modifies an INPUT rather than an
	// output (plan-numbers-rewrite D13): every other one scales what the actor
	// deals, takes or moves — this one scales what an effect costs to use,
	// applied in sys.effectCostHP. It is the build answer to resource costs
	// other than not paying them.
	StatCostReduction = "costReduction"
	// StatThreat multiplies the threat the holder writes onto a mob's table:
	// threat × (1 + bonus), applied in Mob.noteThreat
	// (plan-effect-types-round-2.md D8, D15).
	StatThreat = "threat"
)

var validStats = map[string]bool{
	StatMovementSpeed:   true,
	StatMaxHealth:       true,
	StatDamageReduction: true,
	StatCritChance:      true,
	StatDamageDealt:     true,
	StatCostReduction:   true,
	StatThreat:          true,
}

// statsOnOthers are the stats stat_aura and instant_stat may grant
// (plan-effect-types-round-2.md D9): the four with a read site that takes the
// buff store beside Derived (DerivedStats.WithBuffs). Pool, cost and movement
// are refused: pool needs a mid-fight clamp rule, cost only matters to whoever
// pays, and movement on others already exists (speed_aura, slows).
var statsOnOthers = map[string]bool{
	StatDamageDealt:     true,
	StatDamageReduction: true,
	StatCritChance:      true,
	StatThreat:          true,
}

// ValidStat reports whether name is a stat_multiplier stat the fold applies.
// For builders that construct a StatParams without the JSON loader (the sim's
// selfModifier), so an unknown name is an error there too, not a silent drop.
func ValidStat(name string) bool { return validStats[name] }

// EffectDef holds the parameters of one effect within a skill: the shared
// core (geometry, cadence, targeting) plus exactly ONE per-type payload —
// the pointer matching Type is non-nil, every other one nil. Parsing
// enforces the invariant and hard-fails any JSON key the effect type does
// not read (see effectKeys); code constructing an EffectDef directly (tests)
// must uphold it too.
// The json tags on EffectDef, SkillDefinition, and the payload structs are
// the skill-catalog wire shape (GET /skills, plan-ui-polish chunk 1). They
// live on the real structs — not a DTO — so a new field can't silently miss
// the catalog: an untagged field still marshals (under its Go name), it just
// looks off, which is a review-visible smell instead of missing data.
type EffectDef struct {
	Type EffectType `json:"type"`

	// Geometry: effect radius — the aura sensor size, or the one-shot query
	// circle of an instant_damage burst.
	Radius         float32 `json:"radius"`
	RadiusPerLevel float32 `json:"radiusPerLevel"`

	// Cadence: every how many ticks an active-aura effect fires. Always >= 1
	// after parsing (absent → 1); negative PerLevel = faster at higher
	// levels, effective interval floored at 1. Not valid on cooldown-fired
	// or equip-time effects — they have no tick cadence.
	TickInterval         int `json:"tickInterval"`
	TickIntervalPerLevel int `json:"tickIntervalPerLevel"`

	// Targeting: Selector orders candidates when MaxTargets caps the set
	// (0 = uncapped AoE-all); the flags gate RELATIVE to the caster's faction
	// (plan-effect-foundations F8/Step 1) — same faction by TargetsAllies,
	// other faction by TargetsEnemies — so the same skill retargets correctly
	// when its caster's faction differs or flips (mob loadouts, future charm/
	// summons). Placeables have no faction; damage effects reach them via
	// TargetsStructures only. Flags also drive the sensor/query masks.
	Selector           Selector `json:"selector"`
	MaxTargets         int      `json:"maxTargets"`
	MaxTargetsPerLevel int      `json:"maxTargetsPerLevel"`
	TargetsEnemies     bool     `json:"targetsEnemies"`
	TargetsAllies      bool     `json:"targetsAllies"`
	TargetsStructures  bool     `json:"targetsStructures"`

	// TargetFactionMask is the owning skill's resolved faction allowlist,
	// stamped here at load (see SkillDefinition.TargetFactionMask — it is
	// authored once, on the skill). 0 = unrestricted; a non-zero mask narrows
	// eligibility to exactly those factions in eligibleByTargetFlags.
	//
	// Server-only, like its skill-level twin: `json:"-"` because /skills
	// marshals this struct verbatim and the client has no use for bits it
	// cannot decode (backlog §27.3.6).
	TargetFactionMask uint64 `json:"-"`

	// Resource cost: the share of the caster's MAX health one application of
	// this effect costs (plan-numbers-rewrite D5/D7). It lives on the effect
	// rather than on a payload type so ANY effect type can be priced — damage,
	// slow, shield, summon, speed_burst — and a skill's total cost is the sum
	// of its effects' costs, each charged on its own tick interval. Fraction of
	// max is the one cost model (D7): scale-invariant by construction, so a
	// cost can never go free as the pool grows ~26× over 30 levels.
	//
	// 0 = free, and free is a real design position, not an absence (D6/D16b:
	// Damage and the utility skills are permanently free).
	CostFractionOfMax         float32 `json:"costFractionOfMax"`
	CostFractionOfMaxPerLevel float32 `json:"costFractionOfMaxPerLevel"`

	// Per-type payloads — exactly one non-nil, matching Type.
	Damage   *DamageParams   `json:"damage,omitempty"`   // damage_aura, instant_damage
	Heal     *HealParams     `json:"heal,omitempty"`     // heal_aura
	SelfHeal *SelfHealParams `json:"selfHeal,omitempty"` // self_heal
	Slow     *SlowParams     `json:"slow,omitempty"`     // slow_aura
	Resist   *ResistParams   `json:"resist,omitempty"`   // resist_aura, resist_passive
	Stat     *StatParams     `json:"stat,omitempty"`     // stat_multiplier
	Dot      *DotParams      `json:"dot,omitempty"`      // dot_aura, instant_dot
	Spawn    *SpawnParams    `json:"spawn,omitempty"`    // spawn
	Threat   *ThreatParams   `json:"threat,omitempty"`   // taunt, detaunt
	Shield   *ShieldParams   `json:"shield,omitempty"`   // shield_aura, instant_shield
	Hot      *HotParams      `json:"hot,omitempty"`      // hot_aura, instant_hot
	Revive   *ReviveParams   `json:"revive,omitempty"`   // revive
	Dash     *DashParams     `json:"dash,omitempty"`     // dash
	TickRate *TickRateParams `json:"tickRate,omitempty"` // tick_rate
	Speed    *SpeedParams    `json:"speed,omitempty"`    // speed_burst
	Calm     *CalmParams     `json:"calm,omitempty"`     // calm
	Charm    *CharmParams    `json:"charm,omitempty"`    // charm

	Lifesteal *LifestealParams `json:"lifesteal,omitempty"` // lifesteal_burst
	Retaliate *RetaliateParams `json:"retaliate,omitempty"` // retaliate_slow
	Stun      *StunParams      `json:"stun,omitempty"`      // stun

	// Its own field, never folded into Retaliate: the two payloads share a
	// trigger and nothing else, and one nullable field answering "which
	// retaliate is this" would be a type tag the Type already carries.
	RetaliateDamage *RetaliateDamageParams `json:"retaliateDamage,omitempty"` // retaliate_damage
	RetaliateBurst  *RetaliateBurstParams  `json:"retaliateBurst,omitempty"`  // retaliate_burst
	Empower         *EmpowerParams         `json:"empower,omitempty"`         // empower
	// Fear holds for a duration like a stun, so it carries the stun's payload
	// shape under its own name (C5).
	Fear    *StunParams    `json:"fear,omitempty"`    // fear
	Stealth *StealthParams `json:"stealth,omitempty"` // stealth
	Light   *LightParams   `json:"light,omitempty"`   // light_aura
}

// LightParams is the light_aura payload (plan-lightmap.md L2): the colour the
// light draws in, 0xRRGGBB. 0 = unauthored, which the client draws white
// (today's look); a black light is refused at load, so 0 never means black.
// Flicker (L7, D12) wobbles the drawn light, presentation only; absent =
// steady.
type LightParams struct {
	Color   uint32 `json:"color"`
	Flicker bool   `json:"flicker"`
}

// ParseLightColor reads a light_aura's "#rrggbb" into 0xRRGGBB. Absent = 0,
// the unauthored white. ⛔ "#000000" is refused: a black light lights nothing,
// and the wire's 0 must stay free to mean "unauthored".
func ParseLightColor(raw string) (uint32, error) {
	if raw == "" {
		return 0, nil
	}
	if len(raw) != 7 || raw[0] != '#' {
		return 0, fmt.Errorf("color: want \"#rrggbb\", got %q", raw)
	}
	v, err := strconv.ParseUint(raw[1:], 16, 32)
	if err != nil {
		return 0, fmt.Errorf("color: want \"#rrggbb\", got %q", raw)
	}
	if v == 0 {
		return 0, fmt.Errorf("color: a light cannot be black (#000000)")
	}
	return uint32(v), nil
}

// StealthParams is the stealth payload (C6, D1): the cap on how long the
// caster stays hidden if nothing breaks it first.
type StealthParams struct {
	DurationTicks int `json:"durationTicks"`
}

// CostFractionAt is the level-scaled share of the caster's max health one
// application of this effect costs, floored at 0 (an authored negative
// PerLevel makes the effect cheaper with level, never a refund).
func (e *EffectDef) CostFractionAt(level int) float32 {
	cost := Scaled(e.CostFractionOfMax, e.CostFractionOfMaxPerLevel, level)
	if cost < 0 {
		cost = 0
	}
	return cost
}

// ThreatParams is the taunt / detaunt payload (mob-depth chunk 7). Margin is
// the head start a taunt sets above the mob's current max threat (force-to-top,
// decided v1); detaunt is a single-entry removal and ignores it.
type ThreatParams struct {
	Margin float32 `json:"margin"`
}

// DamageParams is the damage_aura / instant_damage payload: absolute HP
// dealt per hit (item 11 Phase 1).
type DamageParams struct {
	HP         float32 `json:"hp"`
	HPPerLevel float32 `json:"hpPerLevel"`

	// Damage tags for resistances (item 11 Phase 2). Arbitrary strings by
	// design (bespoke tags like "boss_x_lava" compose with general ones like
	// "fire"). Always non-empty after parsing: absent → [DamageTagPhysical].
	Tags []string `json:"tags"`

	// GateKey turns this payload into a lock-and-key hit (content pass C1,
	// GDD §5 chore gate; the vocabulary split is D4): it damages ONLY targets
	// whose authored `factors.gateKeys` name this key, and nothing else in the
	// world — no resistance entry required on any other mob. Empty = ordinary
	// damage. This is what makes Harvest pop turnips and nothing else.
	//
	// ⚑ A gated payload carries NO damage types, and that is not an omission:
	// its targets are an explicit list, so mitigation has nothing to say about
	// it. Authoring both hard-fails.
	GateKey string `json:"gateKey"`

	// Per-hit percentage variance band (item 11 Phase 3): each hit rolls
	// uniform in [center×(1−v), center×(1+v)] around the level-scaled
	// amount. 0 = static (the default); valid range 0 <= v < 1. The roll
	// happens before the target's mitigation (decision C3).
	Variance float32 `json:"variance"`

	// Mob casters only: damage dealt to structures (placeables) per tick.
	// Structures read this via MobTouches double dispatch.
	StructureDamageFraction float32 `json:"structureDamageFraction"`

	// Damage vocabulary (plan-skill-vocab chunk 1) — all optional (F2), zero =
	// inert. Composition order is F6 §3.1: base × berserker × execute × crit,
	// then the variance roll, then the target's mitigation.
	//
	// Execute: hits on targets whose health ratio is strictly below
	// ExecuteBelowFraction are multiplied by ExecuteBonusFactor. Deterministic,
	// per target, evaluated at hit time. Authored as a pair.
	ExecuteBelowFraction float32 `json:"executeBelowFraction"`
	ExecuteBonusFactor   float32 `json:"executeBonusFactor"`

	// Berserker: outgoing damage × (1 + max × (1 − casterHealthRatio)) — the
	// caster's missing HP scales the whole application. The acting entity's own
	// HP counts (a summon rages on ITS wounds, not the owner's; §4.2 parallel).
	BerserkerMaxBonusFactor float32 `json:"berserkerMaxBonusFactor"`

	// Crit: the ONE sanctioned, upside-only combat RNG (§4.3 decided
	// 2026-07-13; v2 PO 2026-07-20): each hit rolls the effect's (level-scaled)
	// authored chance PLUS the acting caster's own crit chance (character base
	// + critChance stat), after execute/berserker and before variance. A crit
	// multiplies by CritFactor, or the global default factor when none is
	// authored (sys.defaultCritFactor). Crit-flagged damage lands on the
	// target's crit_taken wire accumulator. Chance may be authored alone;
	// a factor needs an authored chance source.
	CritChance         float32 `json:"critChance"`
	CritChancePerLevel float32 `json:"critChancePerLevel"`
	CritFactor         float32 `json:"critFactor"`

	// Lifesteal: the hit's recipient (the living Source, else the toucher)
	// heals LifestealFraction × damage DEALT — shield-absorbed included,
	// overkill excluded (F6 §3.1/9).
	LifestealFraction float32 `json:"lifestealFraction"`
}

// HPAt is the level-scaled damage center in absolute HP (pre-variance-roll).
func (p *DamageParams) HPAt(level int) float32 {
	return Scaled(p.HP, p.HPPerLevel, level)
}

// CritChanceAt is the effect's authored crit chance at a skill level
// (base + (L−1)×perLevel), before the caster's own chance adds on top
// (§4.3 v2).
func (p *DamageParams) CritChanceAt(level int) float32 {
	return Scaled(p.CritChance, p.CritChancePerLevel, level)
}

// ExecuteMultiplier is the per-target execute bonus: ExecuteBonusFactor while
// the target's health ratio is strictly below the threshold, else 1. Neutral
// when execute is not authored.
func (p *DamageParams) ExecuteMultiplier(targetHealthRatio float32) float32 {
	if p.ExecuteBonusFactor == 0 || targetHealthRatio >= p.ExecuteBelowFraction {
		return 1
	}
	return p.ExecuteBonusFactor
}

// BerserkerMultiplier is the caster-side missing-HP bonus:
// 1 + max × (1 − casterHealthRatio), ratio clamped to [0, 1]. Neutral when
// berserker is not authored.
func (p *DamageParams) BerserkerMultiplier(casterHealthRatio float32) float32 {
	if p.BerserkerMaxBonusFactor == 0 {
		return 1
	}
	if casterHealthRatio > 1 {
		casterHealthRatio = 1
	}
	if casterHealthRatio < 0 {
		casterHealthRatio = 0
	}
	return 1 + p.BerserkerMaxBonusFactor*(1-casterHealthRatio)
}

// HealParams is the heal_aura payload: absolute HP healed per tick (item 11
// Phase 1). Heals roll their variance per hit like damage does (decision C1).
// FractionOfMax (triage item 13) is the percent-of-max heal used by the
// campfire: > 0 heals that fraction of the TARGET's max HP instead of the flat
// HP (mutually exclusive with HP), so a campfire restores the same share of
// every pool.
//
// ⚑ The caster's self-cost used to live HERE, as an absolute `selfDamageHp`
// that rode casterPowerScale. It moved onto EffectDef.CostFractionOfMax in the
// numbers rewrite (D5/D7) — pricing belongs to the effect, not to one payload
// type, or only heals can ever cost anything.
type HealParams struct {
	HP         float32 `json:"hp"`
	HPPerLevel float32 `json:"hpPerLevel"`

	FractionOfMax         float32 `json:"fractionOfMax"`
	FractionOfMaxPerLevel float32 `json:"fractionOfMaxPerLevel"`

	Variance float32 `json:"variance"`
}

// HPAt is the level-scaled heal center in absolute HP (pre-variance-roll).
func (p *HealParams) HPAt(level int) float32 {
	return Scaled(p.HP, p.HPPerLevel, level)
}

// FractionAt is the level-scaled percent-of-max heal fraction (triage item 13);
// 0 when unset. The apply site multiplies it by the target's max HP.
func (p *HealParams) FractionAt(level int) float32 {
	return Scaled(p.FractionOfMax, p.FractionOfMaxPerLevel, level)
}

// SelfHealParams is the self_heal payload (cooldown heal on the caster).
// FractionOfMax > 0 heals that fraction of the caster's max HP, overriding
// the flat HealHP (the heal cooldown scales with max HP); the fraction grows
// by FractionOfMaxPerLevel per level (absolute, e.g. 0.20 → 0.25 → 0.30).
type SelfHealParams struct {
	HealHP         float32 `json:"healHp"`
	HealHPPerLevel float32 `json:"healHpPerLevel"`

	FractionOfMax         float32 `json:"fractionOfMax"`
	FractionOfMaxPerLevel float32 `json:"fractionOfMaxPerLevel"`

	Variance float32 `json:"variance"`
}

// SlowParams is the slow_aura payload: movement-speed reduction applied to
// every slowable target in range (no selector/cap — a slow aura is a zone).
// instant_slow carries it too (plan-aura-drawbacks.md C2).
type SlowParams struct {
	Fraction         float32 `json:"fraction"`
	FractionPerLevel float32 `json:"fractionPerLevel"`

	// DurationTicks is the lifetime one application grants, authored on
	// instant_slow only; 0 on slow_aura, which derives its lifetime from the
	// cadence (the ResistParams.DurationTicks convention). Served under the
	// same `slow` key, so the client reads both forms from one shape.
	DurationTicks         int `json:"durationTicks"`
	DurationTicksPerLevel int `json:"durationTicksPerLevel"`
}

// TicksAt is instant_slow's level-scaled lifetime, floored at 1, the
// RetaliateParams.TicksAt rule. The loader already refuses a duration below 1
// at any level; the floor keeps the firing site honest regardless.
func (p *SlowParams) TicksAt(level int) int {
	return max(Scaled(p.DurationTicks, p.DurationTicksPerLevel, level), 1)
}

// FractionAt is the level-scaled slow fraction; the apply site clamps it to
// [0, 1].
func (p *SlowParams) FractionAt(level int) float32 {
	return Scaled(p.Fraction, p.FractionPerLevel, level)
}

// ResistParams is the resist_aura / resist_passive payload: tag resistance
// granted to targets (item 11 Phase 2). Factor is the incoming-damage
// multiplier for each covered tag (0.5 = takes half, 0 = immune);
// negative FactorPerLevel = stronger per level. TargetsSelf (resist_aura
// only) also buffs the caster — without consuming a MaxTargets slot.
type ResistParams struct {
	Tags           []string `json:"tags"`
	Factor         float32  `json:"factor"`
	FactorPerLevel float32  `json:"factorPerLevel"`
	TargetsSelf    bool     `json:"targetsSelf"`

	// DurationTicks is the buff lifetime one application grants, the
	// ShieldParams convention: authored on instant_resist only, 0 on the aura
	// and passive forms, which derive theirs from the cadence (or, with
	// BuffLifetimeMatchesInterval, from the cadence exactly).
	DurationTicks int `json:"durationTicks"`

	// BuffLifetimeMatchesInterval drops the aura form's +1 (plan-effect-types.md
	// D7, resist_aura only): the buff then expires exactly as re-application
	// arrives, so at base cadence every cycle opens a NEW stream and the aura
	// pays for it, while a tick_rate haste arrives early enough to refresh a
	// live buff for free. It is a pricing lever, not a duration knob: the one
	// way to make a permanent grant cost per cycle without inventing a second
	// cost model. Default false keeps every skill authored before it
	// byte-identical.
	BuffLifetimeMatchesInterval bool `json:"buffLifetimeMatchesInterval"`
}

// FactorAt is the level-scaled resistance multiplier, floored at 0.
func (p *ResistParams) FactorAt(level int) float32 {
	factor := Scaled(p.Factor, p.FactorPerLevel, level)
	if factor < 0 {
		factor = 0
	}
	return factor
}

// ShieldParams is the shield_aura / instant_shield payload (plan-skill-vocab
// chunk 2): an absorb pool granted to eligible targets, drained by incoming
// post-mitigation damage before HP. shield_aura re-applies it every effect
// tick (lifetime interval + 1, the aura convention — a top-up while in
// range); instant_shield applies it once on cooldown activation with its own
// DurationTicks lifetime. TargetsSelf also buffs the caster — without
// consuming a MaxTargets slot (the resist_aura convention).
type ShieldParams struct {
	HP            float32 `json:"hp"`
	HPPerLevel    float32 `json:"hpPerLevel"`
	DurationTicks int     `json:"durationTicks"` // instant_shield only; 0 on shield_aura
	TargetsSelf   bool    `json:"targetsSelf"`
}

// HPAt is the level-scaled absorb pool size, floored at 0.
func (p *ShieldParams) HPAt(level int) float32 {
	hp := Scaled(p.HP, p.HPPerLevel, level)
	if hp < 0 {
		hp = 0
	}
	return hp
}

// DotParams is the dot_aura / instant_dot payload (effect foundations
// Step 2): a damage-over-time debuff applied to eligible targets. dot_aura
// re-applies it every effect tick (refresh — continuous burn while in
// range); instant_dot applies it once on cooldown activation via a one-shot
// query circle (the instant_damage delivery). Either way the debuff then
// runs on the TARGET, independent of the aura or the caster's presence:
// TickCount damage events of HP each, one every Interval game ticks.
type DotParams struct {
	HP         float32 `json:"hp"`
	HPPerLevel float32 `json:"hpPerLevel"`

	// Same semantics as DamageParams: tags for resistances (absent →
	// [DamageTagPhysical]) and a per-event variance roll before mitigation.
	Tags     []string `json:"tags"`
	Variance float32  `json:"variance"`

	TickCount int `json:"tickCount"` // number of damage events per application
	Interval  int `json:"interval"`  // game ticks between events
}

// HPAt is the level-scaled per-event damage center in absolute HP
// (pre-variance-roll).
func (p *DotParams) HPAt(level int) float32 {
	return Scaled(p.HP, p.HPPerLevel, level)
}

// DurationTicks is the buff lifetime of one application: long enough for all
// TickCount events at Interval cadence, +1 to survive the tick boundary (the
// aura lifetime convention — aging runs at tick start, acting mid-tick).
func (p *DotParams) DurationTicks() int {
	return p.TickCount*p.Interval + 1
}

// HotParams is the hot_aura / instant_hot payload (plan-skill-vocab chunk 3):
// the DotParams twin, but restoring HP instead of dealing it and carrying no
// damage tags (heals are not mitigated). hot_aura re-applies it every effect
// tick to wounded allies in range — the buff's own duration outlasts the aura
// cadence, so it keeps healing after the target leaves range (case 1). The
// instant_hot cooldown applies it once to the caster (TargetsSelf) and/or
// allies in range (TargetsAllies) — cases 2 and 3.
type HotParams struct {
	HP         float32 `json:"hp"`
	HPPerLevel float32 `json:"hpPerLevel"`

	// FractionOfMax > 0 heals that share of the TARGET's max HP per event
	// instead of the flat HP (plan-numbers-rewrite D14) — the field HealParams
	// has carried since triage item 13, mirrored onto the heal-over-time twin.
	// It is what stops a HoT becoming dead content as the pool grows ~26% per
	// level: Recover's 36 flat HP is a full heal at level 1 and a rounding
	// error at level 30. Mutually exclusive with HP (L11) — a heal event is one
	// or the other, never both.
	FractionOfMax         float32 `json:"fractionOfMax"`
	FractionOfMaxPerLevel float32 `json:"fractionOfMaxPerLevel"`

	Variance float32 `json:"variance"`

	TickCount int `json:"tickCount"` // number of heal events per application
	Interval  int `json:"interval"`  // game ticks between events

	TargetsSelf bool `json:"targetsSelf"` // instant_hot: also heals the caster (aura form is allies-implicit)
}

// HPAt is the level-scaled per-event heal center in absolute HP
// (pre-variance-roll).
func (p *HotParams) HPAt(level int) float32 {
	return Scaled(p.HP, p.HPPerLevel, level)
}

// FractionAt is the level-scaled share of the target's max HP one heal event
// restores; the fraction grows by FractionOfMaxPerLevel (absolute) per level,
// the HealParams.FractionAt convention.
func (p *HotParams) FractionAt(level int) float32 {
	return Scaled(p.FractionOfMax, p.FractionOfMaxPerLevel, level)
}

// DurationTicks is the buff lifetime of one application (the DotParams rule).
func (p *HotParams) DurationTicks() int {
	return p.TickCount*p.Interval + 1
}

// ReviveParams is the revive payload (plan-skill-vocab §3.6): a cooldown-fired
// query circle (Radius/RadiusPerLevel on the effect) that collects the nearest
// player corpse and rebuilds its owner at the corpse with HealthFraction of max
// HP. No target flags — corpses sit on the Viewport layer, reached by a
// dedicated mask.
type ReviveParams struct {
	HealthFraction float32 `json:"healthFraction"`
}

// DashParams is the dash payload (plan-skill-vocab §3.8). Direction was decided
// at chunk-5 start to be the caster's last movement vector, superseding the
// doc's original "facing direction" — Aura characters are non-turning icons
// with no facing/camera rotation, so the movement vector (current if pressed,
// else the last recorded one) is the only aim available. Distance is the
// world-unit displacement (scaled per level); the actual travel is clamped by a
// stepped static-collision probe so a dash never tunnels a blocking prop or the
// border.
type DashParams struct {
	Distance         float32 `json:"distance"`
	DistancePerLevel float32 `json:"distancePerLevel"`
}

// TickRateParams is the tick_rate payload (plan-skill-vocab chunk 6): a
// cooldown-fired, self-targeted haste / tick-slow. Factor scales the caster's
// OWN aura cadence for DurationTicks game ticks — < 1 hastes, > 1 slows. The
// buff composes multiplicatively with any other tick_rate source and is floored
// at 1 tick at EffectiveTickInterval. Self-only: no target flags, no radius.
type TickRateParams struct {
	Factor        float32 `json:"factor"`
	DurationTicks int     `json:"durationTicks"`
}

// SpeedParams is the payload BOTH speed forms carry — speed_burst (a cast) and
// speed_aura (a field). Factor scales movement for the buff's lifetime; > 1
// sprints, < 1 drags.
//
// The two forms read it differently, which is the whole of D8's "extend, don't
// add a type" ruling:
//   - speed_burst authors its own lifetime (DurationTicks, level-scaled) and
//     delivers to TargetsSelf, to allies in a query circle (EffectDef.
//     TargetsAllies), or to both.
//   - speed_aura leaves the duration at 0: an aura's buff lifetime comes from
//     its tick cadence (interval + 1, the standard convention), computed rather
//     than authored, and it delivers to allies only.
//
// ⚑ TargetsSelf lives HERE rather than on EffectDef beside TargetsAllies, and
// that is the shipped convention, not an accident: every payload that can reach
// its own caster (Resist, Shield, Hot) carries its own flag, because "the
// caster" is not a faction and the eligibility predicate that reads the EffectDef
// flags never sees them (D8's execution wrinkle).
type SpeedParams struct {
	Factor                float32 `json:"factor"`
	FactorPerLevel        float32 `json:"factorPerLevel"`
	DurationTicks         int     `json:"durationTicks"`
	DurationTicksPerLevel int     `json:"durationTicksPerLevel"`
	TargetsSelf           bool    `json:"targetsSelf"`
}

// LifestealParams is the lifesteal_burst payload (plan-resource-costs-feedback
// R3 / §5.6): for DurationTicks game ticks, the caster leeches Fraction of the
// damage its hits actually deal, on top of whatever the effect itself authors.
// Self-only — no target flags, no radius — exactly like speed_burst and
// tick_rate, the two bursts it is modelled on.
//
// It exists because Reaper carried lifesteal as a permanent rider next to
// berserker, and the two multiplied: berserker scales damage with health
// MISSING, lifesteal returns a share of that damage, so the lower Reaper's
// caster went the faster it healed back up. Splitting the rider out turns a loop
// into a choice — the leech is now something you spend a cooldown and a resource
// cost on, for six seconds, while berserker keeps the low-health identity.
type LifestealParams struct {
	Fraction              float32 `json:"fraction"`
	FractionPerLevel      float32 `json:"fractionPerLevel"`
	DurationTicks         int     `json:"durationTicks"`
	DurationTicksPerLevel int     `json:"durationTicksPerLevel"`
}

// FractionAt is the level-scaled share of damage dealt that comes back as
// healing, floored at 0 — a negative leech is not a thing the damage path can
// express (ApplyLifesteal early-returns on it).
func (p *LifestealParams) FractionAt(level int) float32 {
	f := Scaled(p.Fraction, p.FractionPerLevel, level)
	if f < 0 {
		return 0
	}
	return f
}

// TicksAt is the level-scaled buff lifetime, floored at 1 — the SpeedParams
// firing-site rule, kept here so both callers cannot drift.
func (p *LifestealParams) TicksAt(level int) int {
	ticks := Scaled(p.DurationTicks, p.DurationTicksPerLevel, level)
	if ticks < 1 {
		ticks = 1
	}
	return ticks
}

// RetaliateParams is the retaliate_slow payload (plan-cc-and-retaliation.md
// C2): while the passive is equipped, every mob that damages the wearer is
// slowed by Fraction for DurationTicks.
//
// It is the lifesteal_burst shape read from the other side. That comment calls
// lifesteal "a scalar leech fraction plus a lifetime; it projects nothing and
// targets nobody; it changes what the caster's own hits do while it is up" —
// swap "own hits" for "hits taken" and this is that. Which is also why the
// duration is authored rather than derived: slow_aura takes its buff lifetime
// from tickInterval + 1, and a passive has no cadence.
//
// ⚑ Its authored fraction is subject to the strongest-slow-wins rule like every
// other slow, so a high-rank retaliate can mask a low-rank Slow aura the
// wearer is also running. That is a build interaction, not a bug — but it is
// what a playtester reports as "my Slow does nothing".
type RetaliateParams struct {
	Fraction              float32 `json:"fraction"`
	FractionPerLevel      float32 `json:"fractionPerLevel"`
	DurationTicks         int     `json:"durationTicks"`
	DurationTicksPerLevel int     `json:"durationTicksPerLevel"`
}

// FractionAt is the level-scaled slow fraction, floored at 0 and capped at 1 —
// the apply site's clamp brought here so both the tooltip and the trigger read
// one rule.
func (p *RetaliateParams) FractionAt(level int) float32 {
	f := Scaled(p.Fraction, p.FractionPerLevel, level)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

// TicksAt is the level-scaled buff lifetime, floored at 1 — the SpeedParams /
// LifestealParams firing-site rule, kept identical so the three cannot drift.
func (p *RetaliateParams) TicksAt(level int) int {
	ticks := Scaled(p.DurationTicks, p.DurationTicksPerLevel, level)
	if ticks < 1 {
		ticks = 1
	}
	return ticks
}

// RetaliateDamageParams is the retaliate_damage payload (plan-effect-types.md
// C2, D3): while the passive is equipped, every mob that damages the wearer
// takes HP back, tagged for the target's own mitigation.
//
// It is RetaliateParams with the CC axis swapped for a damage one, and the
// swap is the whole design: a slow is a state you push onto an attacker, a
// reflect is a hit you deal it. D4 makes that literal — the reflect goes out
// through the ordinary player-to-mob damage entry, so it builds threat, makes
// the wearer a participant, and a reflect-only kill pays XP and kill credit
// like any other kill. A bare health deduction was explicitly rejected.
//
// ⚑ There is no lifetime here, and the missing field is the difference between
// the twins. A slow has to say how long it lasts; damage lands and is over.
//
// ⚑ The reflect is RAW AUTHORED DAMAGE: no crit roll, no lifesteal, and it does
// NOT compose the wearer's DamageDealtBonus (see DerivedStats.DamageDealtBonus).
// A passive reflecting a passive is not the entity acting, so the stats that
// scale what the wearer DOES stay out of it. Whether the Strong passive ought
// to scale a reflect is an open PO tuning question, recorded, not decided.
type RetaliateDamageParams struct {
	HP         float32 `json:"hp"`
	HPPerLevel float32 `json:"hpPerLevel"`

	// Damage tags for the ATTACKER's resistances: a fire-immune mob takes
	// nothing from a fire shield. Always non-empty after parsing (absent →
	// [DamageTagPhysical]), the damage_aura rule, because a reflect is
	// ordinary damage and "matches nothing" is not a damage type.
	Tags []string `json:"tags"`
}

// DamageAt is the level-scaled reflect, floored at 0 — the RetaliateParams
// FractionAt rule, kept here so the trigger site and the tooltip read one
// formula (a negative perLevel may scale the reflect away, never invert it).
func (p *RetaliateDamageParams) DamageAt(level int) float32 {
	hp := Scaled(p.HP, p.HPPerLevel, level)
	if hp < 0 {
		return 0
	}
	return hp
}

// CalmParams is the calm payload (plan-faction-flips chunk 2, D7): how long a
// hit mob stays out of combat. There is no strength axis — a mob is calmed or
// it is not — so duration is the whole payload, and the only thing skill level
// scales. All values [PLACEHOLDER].
type CalmParams struct {
	DurationTicks         int `json:"durationTicks"`
	DurationTicksPerLevel int `json:"durationTicksPerLevel"`
}

// CharmParams is the charm payload (plan-faction-flips chunk 3): how long the
// hit mob fights for its charmer before reverting. Like calm there is no
// strength axis — a mob is charmed or it is not — so duration is the whole
// payload. What the pet HITS FOR is never authored here: a charmed mob keeps
// its own level and its own output (D2), which is the difference between charm
// and a summon. All values [PLACEHOLDER].
type CharmParams struct {
	DurationTicks         int `json:"durationTicks"`
	DurationTicksPerLevel int `json:"durationTicksPerLevel"`
}

// SpawnParams is the spawn payload (effect foundations Step 3 / mob-depth
// chunk 1): a cooldown-fired summon of an owned, caster-aligned mob. Two
// scaling sources compose (chunk-1 decision): the SUMMON SKILL's level scales
// the TTL (and the spawn site equips the summon's loadout at that level);
// the OWNER's player level scales body and output.
//
// The BODY half is no longer authored here: a summon stands at its owner's
// level, so its pool is the ordinary baseMaxHealth × f(level) every actor's
// pool is (plan-entity-model.md chunk 1b). The former maxHealthPerOwnerLevel
// knob was retired with it — an authored key the engine ignores is worse than
// no key. PowerPerOwnerLevel survives as what it always was: a LINEAR
// per-skill specialization knob on output, on top of the curve rather than
// standing in for it. Power never touches CC parameters (slow
// fraction/duration ride only the summon's own skill levels).
type SpawnParams struct {
	MobName string `json:"mobName"`

	TTLTicks         int `json:"ttlTicks"`
	TTLTicksPerLevel int `json:"ttlTicksPerLevel"`

	PowerPerOwnerLevel float32 `json:"powerPerOwnerLevel"`

	// RequiresAnchor joins this spawn to the anchor-required set: the press is
	// refused with ActivationRejectedNoAnchor unless the caster is bound to a
	// campfire, checked at the press AND again at cast completion like recall's
	// (plan-portal-spells.md §10 item 6).
	//
	// ⭐ AN OPT-IN, not a property of the effect type, and that is the whole
	// reason it is authored at all: a portal's DESTINATION is the caster's bound
	// fire, so casting one unbound produces a door to nowhere - while FireTotem
	// fires the same effect type and must keep working for a character who has
	// never seen a campfire. The gate belongs to the content, not to `spawn`.
	RequiresAnchor bool `json:"requiresAnchor,omitempty"`

	// Follows is the spell's statement that this summon is a PET
	// (plan-summon-follows.md D1): the summon builder copies it onto a runtime
	// flag on the spawned mob, and the mob's follow check reads that flag beside
	// charm's leader link. Absent means false, which is every totem, every
	// portal and every thrown bomb. It is authored on the SPELL, not on the mob,
	// so any mob in the picker can be summoned as a companion.
	Follows bool `json:"follows,omitempty"`

	// ForwardUnits and ArmTicks are the PROJECTILE placement's two extra knobs
	// (plan-prototype-projectile.md D2), unauthorable on either spawn form: how
	// far ahead of the caster the thrown entity lands, and how long its own
	// burst cooldown is held down before it can fire. Both live here rather than
	// in a struct of their own so the thrown twin shares spawn's payload whole -
	// which is what buys it the boot-time spawnMob resolution and the catalog
	// entry for free (the spawn_at_anchor precedent). All values [PLACEHOLDER].
	ForwardUnits float32 `json:"forwardUnits,omitempty"`
	ArmTicks     int     `json:"armTicks,omitempty"`

	// SummonLoadout is the summon's authored skill loadout as catalog
	// references, attached by mobs.RegistryFromFS once the mob registry can
	// resolve MobName (mobs load after skills). It exists for the /skills
	// catalog: the tooltip cannot say what a totem DOES from the spawn effect
	// alone, and the /mobs catalog deliberately omits loadouts (zero-hint
	// policy). Exposing them HERE is the minimal carve-out — only mobs a
	// spawn effect references, only through the summoning skill's entry. The
	// authored levels are a floor: the spawn site raises them to the summon
	// skill's level (RaiseLoadoutLevels).
	SummonLoadout []SummonSkillRef `json:"summonLoadout,omitempty"`
	// SummonOnDeath is the summon's death triggers, attached beside the
	// loadout for the same reason (plan-effect-types-round-2.md C7): the
	// tooltip says what a bursting totem does when it ends. Authored levels,
	// never raised: a death trigger fires at the level its mob file names.
	SummonOnDeath []SummonSkillRef `json:"summonOnDeath,omitempty"`
}

// SummonSkillRef points a spawn payload at one of its summon's skills by
// catalog id — the client resolves it against the same /skills payload it is
// already holding.
type SummonSkillRef struct {
	SkillID SkillID `json:"skillId"`
	Level   int     `json:"level"`
}

// TTLAt is the summon lifetime in ticks at the given SKILL level, floored at 1.
func (p *SpawnParams) TTLAt(level int) int {
	ttl := Scaled(p.TTLTicks, p.TTLTicksPerLevel, level)
	if ttl < 1 {
		ttl = 1
	}
	return ttl
}

// NOTE: there is deliberately no PowerAt(ownerLevel) helper here. It existed
// until R5 and computing the multiplier at the spawn site is exactly what froze
// a summon's output at its spawn level — the spawn site now hands over the RATE
// and Mob.SummonPower derives the multiplier live from the owner.

// StatParams is the stat_multiplier payload: an additive bonus to the named
// stat (see validStats — every stat needs a hand-placed application site).
type StatParams struct {
	Name          string  `json:"name"`
	Bonus         float32 `json:"bonus"`
	BonusPerLevel float32 `json:"bonusPerLevel"`

	// TargetsSelf (stat_aura, instant_stat) also buffs the caster, outside the
	// target cap, the ResistParams rule.
	TargetsSelf bool `json:"targetsSelf,omitempty"`
	// DurationTicks is the buff lifetime one instant_stat grants; 0 on the
	// aura (it derives its lifetime from the cadence) and on stat_multiplier.
	DurationTicks int `json:"durationTicks,omitempty"`
}

// BonusAt is the level-scaled additive stat bonus.
func (p *StatParams) BonusAt(level int) float32 {
	return Scaled(p.Bonus, p.BonusPerLevel, level)
}

// EmpowerParams is the empower payload (plan-effect-types-round-2.md C4, D7):
// what the caster's NEXT cooldown gains, and how long the offer stands. Each
// skill authors any mix of the four; Factor 0 means no factor.
type EmpowerParams struct {
	Instant       bool    `json:"instant,omitempty"` // skips the cast time
	Free          bool    `json:"free,omitempty"`    // costs nothing
	Crit          bool    `json:"crit,omitempty"`    // every hit crits (DoTs never crit, L11)
	Factor        float32 `json:"factor,omitempty"`  // multiplies the damage and healing of that cast
	DurationTicks int     `json:"durationTicks"`
}

// DamageFactor is the multiplier the empowered cast applies, 1 when the
// skill authors none.
func (p EmpowerParams) DamageFactor() float32 {
	if p.Factor == 0 {
		return 1
	}
	return p.Factor
}

// GrantsEmpower reports whether this skill is an empower skill. Its own cast
// never reads or spends an empower (L1): the buff it applies is for the next.
func (d *SkillDefinition) GrantsEmpower() bool {
	for _, e := range d.Effects {
		if e.Type == EffectTypeEmpower {
			return true
		}
	}
	return false
}

type SkillDefinition struct {
	ID   SkillID `json:"id"`
	Name string  `json:"name"`

	// DisplayName is the human-facing name shown in the client (spellbook,
	// tooltips, banners): the optional authored `displayName` JSON override,
	// else derived from Name by CamelCase→spaces (plan-ui-polish chunk 1).
	// Always non-empty after parsing.
	DisplayName string `json:"displayName"`

	// Icon is the game-icons.net path ("author/name", e.g. "lorc/broadsword")
	// of the glyph the client renders for this skill (UI pass C4). Authored on
	// every api/skills definition and served verbatim; the vendored SVG set and
	// the CC BY attribution are both derivable from these values alone, which is
	// why the path travels rather than a client-side name-to-icon table.
	//
	// ⚑ EMPTY on mob-embedded skills (api/skills/mobs) by ruling D1: they are in
	// the catalog but never render a spellbook row, so they author no icon. The
	// client accessor treats "" exactly like a missing entry.
	Icon string `json:"icon"`

	// PackIcon names an entry of frontend/src/client-data/icons/pack-manifest.json:
	// the licensed PONETI icon the client draws INSTEAD of Icon when the build
	// carries the atlases (README "Icons (PONETI pack)", THIRD_PARTY.md). Optional;
	// Icon stays the fallback on every build without them, so a skill is never
	// worse off for naming one. Served verbatim, validated only for shape here
	// (skill_icon_content_test.go); PackIcons.test.ts pins it against the manifest.
	PackIcon string `json:"packIcon"`

	// Description is the standalone design-ruling prose the client used to
	// hardcode in its per-effect-type tooltip switch (UI pass C8, ruling D1),
	// moved out of code and into content: one optional authored sentence or two
	// per skill, served verbatim, rendered by the client as a single block under
	// the tooltip subtitle. Prose ONLY by the same ruling - it carries no live
	// or scaled numbers and there is no template system, so every
	// number-bearing tooltip line stays auto-generated and survives a retune.
	//
	// One field, shared with C11's flavor descriptions (D3): C11 authors more
	// of these, it does not add a second field.
	//
	// ⚑ omitempty: a skill with nothing authored serves NO key at all, and the
	// client renders no block (unlike Icon, which serves as the empty string).
	// ⚑ Skill-level only. `description` inside an effect object is rejected at
	// load by the effect key allowlist, deliberately.
	Description string `json:"description,omitempty"`

	Category SkillCategory `json:"category"`
	MaxLevel int           `json:"maxLevel"`

	// Legacy marks proving-grounds-only content (step-7 A.5): kept for the
	// legacy zone, sim presets and tests, but never referenced by the live
	// world — loaders warn when live content points at a legacy def.
	Legacy bool `json:"legacy"`

	// Zero for non-cooldown skills.
	CooldownTicks         int `json:"cooldownTicks"`
	CooldownTicksPerLevel int `json:"cooldownTicksPerLevel"`

	// Cast time (plan-skill-vocab chunk 4): ticks the activation winds up
	// before the skill fires and the cooldown is consumed. 0 (the default) =
	// today's instant behavior. Deliberate acts (movement, aura switch,
	// another cooldown) always cancel a cast; damage cancels ONLY when
	// CastInterruptedByDamage is set — casts are combat vocabulary, the
	// damage-interrupt is Recall-style opt-in (chunk-4 start decision).
	// NOTE: the mob fire path ignores cast time — mobs never author castTicks;
	// hard-fail is cheap to add when a boss wants telegraphed casts.
	CastTicks               int  `json:"castTicks"`
	CastTicksPerLevel       int  `json:"castTicksPerLevel"`
	CastInterruptedByDamage bool `json:"castInterruptedByDamage"`

	// TargetFactionMask is the authored `targetFactions` name list resolved to
	// a faction bitmask at content load (plan-faction-flips chunk 2, D8): the
	// closed set of factions this skill may reach. 0 = unrestricted, which is
	// every skill authored before this existed.
	//
	// ⭐ Authored on the SKILL (PO ruling) but STAMPED onto each of the skill's
	// effects below, because the runtime gate belongs in eligibleByTargetFlags
	// — the one predicate every targeted effect already passes through. A
	// per-apply-site copy is exactly how the mayHarm gate warns it gets
	// forgotten. Authoring vocabulary is what the ruling fixes; where the
	// resolved bits are carried is an implementation detail.
	//
	// ⚑ Server-only (`json:"-"`, backlog §27.3.6). /skills marshals this struct
	// verbatim, so until the pin below the resolved bits shipped to a client
	// that had zero readers for them and could not have decoded them anyway —
	// the faction registry is boot-only and the bits depend on registry load
	// order. TargetFactions (the display names) is what travels.
	TargetFactionMask uint64 `json:"-"`

	// TargetFactions is the same allowlist as DISPLAY NAMES, in authoring
	// order — what the tooltip prints, and the reason it exists at all: the
	// /skills catalog marshals this struct verbatim, so the mask reaches the
	// client already, but a bitmask is undecodable there (the faction registry
	// is boot-only server state, and the bits depend on registry load order).
	// Resolved names travel; bits do not.
	//
	// Skill-level only — deliberately NOT stamped onto the effects the way the
	// mask is. The mask is stamped because the runtime gate lives per effect;
	// this is presentation, and the scope is a property of the SKILL (D8).
	TargetFactions []string `json:"targetFactions,omitempty"`

	// Visual is the authored `visual` block, nil when the skill authors none
	// (plan-skill-vfx.md C0). See visual.go for the vocabulary and the rules.
	//
	// ⚑ omitempty and public on purpose: GET /skills marshals this struct
	// verbatim, so the client's renderer reads the layers straight off the
	// catalog and a skill with no dressing serves no key at all.
	Visual *VisualDef `json:"visual,omitempty"`

	// CampTrait is the authored `campTrait` block, set exactly when Category is
	// SkillCategoryCamp (camp.go). omitempty: every other skill serves no key.
	CampTrait *CampTraitDef `json:"campTrait,omitempty"`
	// Capability is what a character entry lets its owner do (character.go,
	// plan-character-entries D2). omitempty: every other skill serves no key.
	Capability Capability `json:"capability,omitempty"`

	Effects []EffectDef `json:"effects"`
}

// --- private JSON parsing types ---

type effectDef struct {
	Type string `json:"type"`

	Radius         float32 `json:"radius"`
	RadiusPerLevel float32 `json:"radiusPerLevel"`

	// Color is light_aura's "#rrggbb" (plan-lightmap.md L2); Flicker its
	// optional wobble (L7).
	Color   string `json:"color"`
	Flicker bool   `json:"flicker"`

	CostFractionOfMax         float32 `json:"costFractionOfMax"`
	CostFractionOfMaxPerLevel float32 `json:"costFractionOfMaxPerLevel"`

	DamageHP         float32  `json:"damageHP"`
	DamageHPPerLevel float32  `json:"damageHPPerLevel"`
	TargetsEnemies   bool     `json:"targetsEnemies"`
	TargetsAllies    bool     `json:"targetsAllies"`
	DamageTags       []string `json:"damageTags"` // absent → [physical] on damage effects
	GateKey          string   `json:"gateKey"`    // lock-and-key hit; mutually exclusive with damageTags

	Variance float32 `json:"variance"` // 0 = static; only on damage/heal amounts

	Selector           string `json:"selector"`
	MaxTargets         int    `json:"maxTargets"`
	MaxTargetsPerLevel int    `json:"maxTargetsPerLevel"`

	StructureDamageFraction float32 `json:"structureDamageFraction"`
	TargetsStructures       bool    `json:"targetsStructures"`

	HealHP         float32 `json:"healHP"`
	HealHPPerLevel float32 `json:"healHPPerLevel"`

	HealFractionOfMax         float32 `json:"healFractionOfMax"`
	HealFractionOfMaxPerLevel float32 `json:"healFractionOfMaxPerLevel"`

	ResistTags           []string `json:"resistTags"`
	ResistFactor         float32  `json:"resistFactor"`
	ResistFactorPerLevel float32  `json:"resistFactorPerLevel"`
	TargetsSelf          bool     `json:"targetsSelf"`
	// instant_resist authors its buff lifetime outright, the
	// shieldDurationTicks convention: a cooldown has no cadence to derive one
	// from. The key allowlist keeps it off the aura and passive forms.
	ResistDurationTicks int `json:"resistDurationTicks"`
	// resist_aura only (D7): drop the +1 so the buff expires as re-application
	// arrives. See ResistParams.BuffLifetimeMatchesInterval.
	BuffLifetimeMatchesInterval bool `json:"buffLifetimeMatchesInterval"`

	SlowFraction         float32 `json:"slowFraction"`
	SlowFractionPerLevel float32 `json:"slowFractionPerLevel"`
	// retaliate_slow authors its buff lifetime OUTRIGHT, unlike slow_aura,
	// which derives it from tickInterval + 1. A passive has no cadence to
	// derive from.
	SlowDurationTicks         int `json:"slowDurationTicks"`
	SlowDurationTicksPerLevel int `json:"slowDurationTicksPerLevel"`

	// retaliate_burst authors its own share + lifetime rather than reusing the
	// slow keys: this one is a share of a HIT, not a share of a movement rate,
	// and spelling them alike would invite authoring one where the other is
	// read. Its damage type rides the shared damageTags key (PO ruling 2).
	ReflectFraction              float32 `json:"reflectFraction"`
	ReflectFractionPerLevel      float32 `json:"reflectFractionPerLevel"`
	ReflectDurationTicks         int     `json:"reflectDurationTicks"`
	ReflectDurationTicksPerLevel int     `json:"reflectDurationTicksPerLevel"`

	StunTicks         int `json:"stunTicks"`         // stun: how long the target is held
	StunTicksPerLevel int `json:"stunTicksPerLevel"` // stun: added per skill level

	FearTicks         int `json:"fearTicks"`         // fear: how long the target runs
	FearTicksPerLevel int `json:"fearTicksPerLevel"` // fear: added per skill level

	StealthDurationTicks int `json:"stealthDurationTicks"` // stealth: the cap on how long it lasts

	TickInterval         *int `json:"tickInterval"` // nil → default 1
	TickIntervalPerLevel int  `json:"tickIntervalPerLevel"`

	Stat              string  `json:"stat"`
	StatBonus         float32 `json:"statBonus"`
	StatBonusPerLevel float32 `json:"statBonusPerLevel"`
	// instant_stat authors its buff lifetime outright, resistDurationTicks'
	// convention.
	StatDurationTicks int `json:"statDurationTicks"`

	DotTicks        int `json:"dotTicks"`        // damage events per application
	DotTickInterval int `json:"dotTickInterval"` // game ticks between events

	ExecuteBelowFraction    float32 `json:"executeBelowFraction"`
	ExecuteBonusFactor      float32 `json:"executeBonusFactor"`
	BerserkerMaxBonusFactor float32 `json:"berserkerMaxBonusFactor"`
	CritChance              float32 `json:"critChance"`
	CritChancePerLevel      float32 `json:"critChancePerLevel"`
	CritFactor              float32 `json:"critFactor"`
	LifestealFraction       float32 `json:"lifestealFraction"`

	SpawnMob           string  `json:"spawnMob"`
	TTLTicks           int     `json:"ttlTicks"`
	TTLTicksPerLevel   int     `json:"ttlTicksPerLevel"`
	PowerPerOwnerLevel float32 `json:"powerPerOwnerLevel"`
	RequiresAnchor     bool    `json:"requiresAnchor"`
	Follows            bool    `json:"follows"`      // spawn: the summon follows and fights for its caster
	ForwardUnits       float32 `json:"forwardUnits"` // projectile: throw distance ahead of the caster
	ArmTicks           int     `json:"armTicks"`     // projectile: ticks before the carried burst may fire

	ThreatMargin float32 `json:"threatMargin"` // taunt: head start above the current top

	ShieldHP            float32 `json:"shieldHP"`
	ShieldHPPerLevel    float32 `json:"shieldHPPerLevel"`
	ShieldDurationTicks int     `json:"shieldDurationTicks"` // instant_shield only

	HotTicks        int `json:"hotTicks"`        // heal events per hot application
	HotTickInterval int `json:"hotTickInterval"` // game ticks between hot events

	ReviveHealthFraction float32 `json:"reviveHealthFraction"` // revive: fraction of max HP restored

	DashDistance         float32 `json:"dashDistance"`         // dash: world-unit displacement
	DashDistancePerLevel float32 `json:"dashDistancePerLevel"` // dash: displacement added per level

	TickRateFactor        float32 `json:"tickRateFactor"`        // tick_rate: cadence multiplier (<1 haste, >1 slow)
	TickRateDurationTicks int     `json:"tickRateDurationTicks"` // tick_rate: buff lifetime in game ticks

	SpeedFactor                float32 `json:"speedFactor"`                // speed_burst: movement multiplier (>1 sprint, <1 drag)
	SpeedFactorPerLevel        float32 `json:"speedFactorPerLevel"`        // speed_burst: multiplier added per level
	SpeedDurationTicks         int     `json:"speedDurationTicks"`         // speed_burst: buff lifetime in game ticks
	SpeedDurationTicksPerLevel int     `json:"speedDurationTicksPerLevel"` // speed_burst: lifetime added per level

	// lifesteal_burst reuses the damage payload's lifestealFraction key — it is
	// the same quantity (a share of damage dealt that comes back), just granted
	// for a while instead of welded to one effect. The per-type key allowlist is
	// what keeps the two from being authorable in the same place.
	LifestealFractionPerLevel float32 `json:"lifestealFractionPerLevel"` // lifesteal_burst: leech added per level
	LifestealDurationTicks    int     `json:"lifestealDurationTicks"`    // lifesteal_burst: buff lifetime in game ticks
	LifestealDurationPerLevel int     `json:"lifestealDurationTicksPerLevel"`

	CalmTicks         int `json:"calmTicks"`         // calm: ticks out of combat
	CalmTicksPerLevel int `json:"calmTicksPerLevel"` // calm: per skill level

	CharmTicks         int `json:"charmTicks"`         // charm: ticks fighting for the charmer
	CharmTicksPerLevel int `json:"charmTicksPerLevel"` // charm: per skill level

	EmpowerInstant       bool    `json:"empowerInstant"`       // empower: the next cooldown skips its cast time
	EmpowerFree          bool    `json:"empowerFree"`          // empower: the next cooldown costs nothing
	EmpowerCrit          bool    `json:"empowerCrit"`          // empower: the next cooldown's hits all crit
	EmpowerFactor        float32 `json:"empowerFactor"`        // empower: multiplies the next cooldown's damage and healing
	EmpowerDurationTicks int     `json:"empowerDurationTicks"` // empower: how long the offer stands
}

type skillDefinition struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"` // absent → derived CamelCase→spaces
	Icon        string `json:"icon"`        // absent → no glyph (mob-embedded skills, UI pass C4)
	PackIcon    string `json:"packIcon"`    // absent → the glyph alone (README "Icons (PONETI pack)")
	Description string `json:"description"` // absent → no prose block (UI pass C8, D1)
	Category    string `json:"category"`
	MaxLevel    int    `json:"maxLevel"`
	Legacy      bool   `json:"legacy"` // absent → live content (step-7 A.5)

	CooldownTicks         int `json:"cooldownTicks"`
	CooldownTicksPerLevel int `json:"cooldownTicksPerLevel"`

	CastTicks               int  `json:"castTicks"`
	CastTicksPerLevel       int  `json:"castTicksPerLevel"`
	CastInterruptedByDamage bool `json:"castInterruptedByDamage"`

	// Faction names this skill is allowed to reach (plan-faction-flips D8).
	TargetFactions []string `json:"targetFactions"`

	// Kept raw for the same reason the effects are: the per-layer key
	// allowlist (visual.go) can only hard-fail a key the kind does not read if
	// it still sees the authored object.
	Visual json.RawMessage `json:"visual"`

	// Kept raw so the category can decide whether it is legal (camp.go).
	CampTrait json.RawMessage `json:"campTrait"`

	// Only a character entry may name one (character.go).
	Capability string `json:"capability"`

	// Kept raw so mapping can hard-fail keys the effect type does not read
	// (see effectKeys).
	Effects []json.RawMessage `json:"effects"`
}

// Shared key groups for the effectKeys allowlist.
var (
	// keysCost is allowed on EVERY effect type and therefore lives outside
	// effectKeys (plan-numbers-rewrite D5): pricing is a property of the
	// effect, not of a payload, and the PO requirement behind that ruling is
	// that a cost must not be hard-coded per effect type. Adding it to each of
	// the ~25 entries below would have been the same rule spelled 25 times,
	// with a new effect type silently unpriceable until someone remembered.
	keysCost        = []string{"costFractionOfMax", "costFractionOfMaxPerLevel"}
	keysGeometry    = []string{"radius", "radiusPerLevel"}
	keysCadence     = []string{"tickInterval", "tickIntervalPerLevel"}
	keysCapped      = []string{"selector", "maxTargets", "maxTargetsPerLevel"}
	keysTargetFlags = []string{"targetsEnemies", "targetsAllies"}
	// The damage-vocabulary keys (execute/berserker/crit/lifesteal, chunk 1)
	// ride only here — dots are deliberately excluded in v1 (§3.3; add to
	// keysDotPayload + DotParams when content wants a burning execute).
	keysDamagePayload = []string{
		"damageHP", "damageHPPerLevel", "damageTags", "gateKey", "variance", "targetsStructures", "structureDamageFraction",
		"executeBelowFraction", "executeBonusFactor", "berserkerMaxBonusFactor", "critChance", "critChancePerLevel", "critFactor", "lifestealFraction",
	}
	keysResistPayload = []string{"resistTags", "resistFactor", "resistFactorPerLevel"}
	keysStatPayload   = []string{"stat", "statBonus", "statBonusPerLevel"}
	keysDotPayload    = []string{"damageHP", "damageHPPerLevel", "damageTags", "variance", "dotTicks", "dotTickInterval"}
	keysShieldPayload = []string{"shieldHP", "shieldHPPerLevel"}
	// Hot reuses the heal HP/variance keys (heal HP is heal HP) plus its own
	// cadence, the dot twin (plan-skill-vocab chunk 3).
	keysHotPayload = []string{"healHP", "healHPPerLevel", "healFractionOfMax", "healFractionOfMaxPerLevel",
		"variance", "hotTicks", "hotTickInterval"}
)

// effectKeys lists every JSON key each effect type actually reads (besides
// "type"). Parsing hard-fails on any other key: unknown keys (typos, stale
// renames like the pre-unification "additivePerLevel", which json.Unmarshal
// would silently drop) and known keys on a type whose behavior ignores them
// (silent no-ops otherwise) fail identically. Adding an effect type means
// adding its entry here — no other type's list changes.
var effectKeys = map[EffectType][]string{
	EffectTypeDamageAura: mergeKeys(keysGeometry, keysCadence, keysCapped, keysTargetFlags, keysDamagePayload),
	// No cadence: instant_damage fires on cooldown activation, not per tick.
	EffectTypeInstantDamage: mergeKeys(keysGeometry, keysCapped, keysTargetFlags, keysDamagePayload),
	// No target flags: heal auras target allies implicitly (mob support
	// behaviors lift the player-only capability with roadmap item 7).
	EffectTypeHealAura: mergeKeys(keysGeometry, keysCadence, keysCapped,
		[]string{"healHP", "healHPPerLevel",
			"healFractionOfMax", "healFractionOfMaxPerLevel", "variance"}),
	EffectTypeSelfHeal: {"healHP", "healHPPerLevel", "healFractionOfMax", "healFractionOfMaxPerLevel", "variance"},
	// No selector/cap: a slow aura is a zone — it slows everything in range.
	EffectTypeSlowAura: mergeKeys(keysGeometry, keysCadence, keysTargetFlags,
		[]string{"slowFraction", "slowFractionPerLevel"}),
	// buffLifetimeMatchesInterval rides the AURA form alone (D7): it is a
	// cadence lever, and the passive has no cadence while the instant form
	// authors its lifetime outright, so on either it would be a silent no-op.
	EffectTypeResistAura: mergeKeys(keysGeometry, keysCadence, keysCapped, keysTargetFlags,
		keysResistPayload, []string{"targetsSelf", "buffLifetimeMatchesInterval"}),
	// The resist pair's instant twin (plan-effect-types.md D5), mirroring
	// instant_shield exactly: no cadence, its own authored buff lifetime, and
	// the target flags plus targetsSelf.
	EffectTypeInstantResist: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		keysResistPayload, []string{"resistDurationTicks", "targetsSelf"}),
	// Equip-time folds into DerivedStats — no geometry, cadence, or targeting.
	EffectTypeResistPassive:  keysResistPayload,
	EffectTypeStatMultiplier: keysStatPayload,
	// The resist pair's shape over the stat payload (plan-effect-types-round-2.md
	// D11).
	EffectTypeStatAura: mergeKeys(keysGeometry, keysCadence, keysCapped, keysTargetFlags,
		keysStatPayload, []string{"targetsSelf"}),
	EffectTypeInstantStat: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		keysStatPayload, []string{"statDurationTicks", "targetsSelf"}),
	EffectTypeDotAura: mergeKeys(keysGeometry, keysCadence, keysCapped, keysTargetFlags, keysDotPayload),
	// No cadence: instant_dot applies once on cooldown activation.
	EffectTypeInstantDot: mergeKeys(keysGeometry, keysCapped, keysTargetFlags, keysDotPayload),
	// No geometry/cadence/targeting: a spawn fires at the caster's position on
	// cooldown activation — placement is the spawn site's business.
	EffectTypeSpawn: {"spawnMob", "ttlTicks", "ttlTicksPerLevel", "powerPerOwnerLevel", "requiresAnchor", "follows"},
	// The remote twin (plan-portal-spells.md D4/C2). ⭐ THREE KEYS ARE
	// DELIBERATELY MISSING from spawn's row above, and their absence is the
	// documentation:
	//   - `requiresAnchor`: the anchor gate is this TYPE's, not the content's.
	//     Without a bound fire there is nowhere to place the summon at all, so
	//     an authored flag could only suggest the gate were optional. The opt-in
	//     exists on plain `spawn` solely because anchor-free content shares that
	//     type; here it would be a lie, and the allowlist turns it into a boot
	//     failure instead of a silent no-op.
	//   - `powerPerOwnerLevel`: nothing placed at a campfire fights. Add it the
	//     day an anchored summon does, and re-derive its scaling then.
	//   - `follows`: a portal is a door. It is planted at a fixed place on
	//     purpose, so a pet flag could only ever contradict the placement
	//     (plan-summon-follows.md §4, L4).
	EffectTypeSpawnAtAnchor: {"spawnMob", "ttlTicks", "ttlTicksPerLevel"},
	// The THROWN twin (plan-prototype-projectile.md D2). Its two own keys are
	// the placement (`forwardUnits`) and the fuse (`armTicks`); FOUR of spawn's
	// are deliberately missing, each for a reason the allowlist turns into a
	// boot failure instead of a silent no-op:
	//   - `requiresAnchor`: a throw needs a direction, never a campfire.
	//   - `powerPerOwnerLevel`: what the thrown thing does is its OWN authored
	//     burst, fired from its own loadout - the summon-output knob reaches
	//     nothing here. Add it the day a projectile carries a scaled aura.
	//   - `ttlTicksPerLevel`: the throw skills are maxLevel 1 in the prototype,
	//     so a per-level slope could only ever read as dead authoring.
	//   - `follows`: a bomb is a bomb. It is thrown to a spot and detonates
	//     there; a pet flag on it would be a leak, not a feature
	//     (plan-summon-follows.md §4, L4).
	EffectTypeProjectile: {"spawnMob", "forwardUnits", "ttlTicks", "armTicks"},
	// Threat ops (chunk 7): a query circle (geometry) of enemy mobs; taunt
	// carries a threatMargin, detaunt is a bare single-entry removal.
	EffectTypeTaunt:   mergeKeys(keysGeometry, keysTargetFlags, []string{"threatMargin"}),
	EffectTypeDetaunt: mergeKeys(keysGeometry, keysTargetFlags),
	// Rendering-only (chunk 3): pure geometry — no payload, no targeting, no
	// cadence, no apply path. The radius streams as the wire light_radius.
	EffectTypeLightAura: mergeKeys(keysGeometry, []string{"color", "flicker"}),
	// Shield pair (chunk 2), mirroring resist_aura's shape. The aura form
	// derives its buff lifetime from the cadence (interval + 1); only the
	// instant form carries an authored shieldDurationTicks.
	EffectTypeShieldAura: mergeKeys(keysGeometry, keysCadence, keysCapped, keysTargetFlags,
		keysShieldPayload, []string{"targetsSelf"}),
	EffectTypeInstantShield: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		keysShieldPayload, []string{"shieldDurationTicks", "targetsSelf"}),
	// Recall (chunk 4): no payload at all — the destination is the caster's
	// campfire anchor (ConnectionStateSystem), the cast time is a skill-def
	// field. Any key beyond "type" hard-fails.
	EffectTypeRecall: {},
	// Hot pair (chunk 3), mirroring the shield pair's shape. The aura form is
	// allies-implicit (no target flags, like heal_aura) and derives its
	// re-apply cadence from keysCadence; the instant form carries the target
	// flags + targetsSelf like instant_shield. Both author the buff's own
	// heal cadence (hotTicks/hotTickInterval).
	EffectTypeHotAura: mergeKeys(keysGeometry, keysCadence, keysCapped, keysHotPayload),
	EffectTypeInstantHot: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		keysHotPayload, []string{"targetsSelf"}),
	// Revive (chunk 3): a query circle (geometry) of player corpses + the
	// fraction of max HP the revived player returns with. Corpses carry no
	// faction, so no target flags.
	EffectTypeRevive: mergeKeys(keysGeometry, []string{"reviveHealthFraction"}),
	// Dash (chunk 5): a bare displacement — no geometry (the collision query is
	// a stepped probe, not an authored radius), no targeting, no cadence.
	// Distance is the only payload; direction is the caster's movement vector,
	// read at fire time.
	EffectTypeDash: {"dashDistance", "dashDistancePerLevel"},
	// Tick-rate (chunk 6): a self-targeted haste / tick-slow — a bare scalar
	// factor plus a lifetime. No geometry, no targeting, no cadence (it MODIFIES
	// cadence rather than having one).
	EffectTypeTickRate: {"tickRateFactor", "tickRateDurationTicks"},
	// Speed burst (Swift as a cooldown): a scalar factor plus a lifetime, both
	// level-scaled. Since C4 it also carries the geometry, cap and target flags
	// the ALLY form needs — a one-shot query circle on the instant_hot
	// template. Still no cadence: it fires on cooldown activation.
	//
	// ⚑ targetsEnemies is deliberately absent. A speed BUFF aimed at an enemy is
	// content nobody asked for, and the drag direction is slow_aura's axis; the
	// pair kept narrow means no eligibility question about who "mayHarm" here.
	// ⚑ "radius" in this list puts the type under the generic zero-radius gate,
	// which the shipped radius-less Swift would fail — see the carve-out at the
	// bottom of mapEffect and speedParams' own conditional gate.
	EffectTypeSpeedBurst: mergeKeys(keysGeometry, keysCapped,
		[]string{"speedFactor", "speedFactorPerLevel",
			"speedDurationTicks", "speedDurationTicksPerLevel",
			"targetsAllies", "targetsSelf"}),
	// Speed aura (plan-effect-types.md C4): the burst's field form. Geometry +
	// cadence + cap + the one target flag it honors, and NO duration keys — an
	// aura's buff lifetime is its tick interval + 1, computed rather than
	// authored (the resist_aura/shield_aura convention). No targetsSelf either:
	// D9 keeps the caster out of its own in-range set, which is the risk/reward
	// the design note asked for.
	EffectTypeSpeedAura: mergeKeys(keysGeometry, keysCadence, keysCapped,
		[]string{"targetsAllies", "speedFactor", "speedFactorPerLevel"}),
	// Lifesteal burst (R3 / §5.6): the damage-side twin of speed_burst — a
	// scalar leech fraction plus a lifetime. It projects nothing and targets
	// nobody; it changes what the caster's own hits do while it is up.
	EffectTypeLifestealBurst: {"lifestealFraction", "lifestealFractionPerLevel",
		"lifestealDurationTicks", "lifestealDurationTicksPerLevel"},
	// Retaliate slow (plan-cc-and-retaliation.md C2): the lifesteal_burst
	// shape read from the OTHER side — a scalar fraction plus a lifetime that
	// changes what happens when the wearer is HIT, rather than what the
	// wearer's own hits do. It projects nothing and targets nobody, so it
	// takes no geometry, no cadence and no target flags; a passive has no
	// circle. The fraction keys are slow_aura's on purpose — same axis, same
	// scaling, so content reads the same in both places.
	EffectTypeRetaliateSlow: {"slowFraction", "slowFractionPerLevel",
		"slowDurationTicks", "slowDurationTicksPerLevel"},
	// Retaliate damage (plan-effect-types.md C2): the twin above with a damage
	// payload. Its list is NARROWER than keysDamagePayload by three
	// deliberate omissions, not by oversight. No gateKey: a lock-and-key hit
	// names the targets it may touch, and a reflect never chooses — it answers
	// whoever hit you. No variance: it is a property of a swing the wearer
	// takes, and the reflect has no swing of its own to roll. No structure keys: a wall cannot damage you, so it can never be
	// the attacker. What is left is the amount, its slope and its damage type.
	EffectTypeRetaliateDamage: {"damageHP", "damageHPPerLevel", "damageTags"},
	// Retaliate burst (PO 2026-08-17): the PERCENTAGE reflect, and structurally
	// a lifesteal_burst rather than a second FireShield: activation puts a
	// timed buff up, and the buff is what the hit site reads. No cadence, and
	// no damageHP: it authors a SHARE of the incoming hit, never an amount.
	// damageTags rides along because PO ruling 2 puts the reflect's damage type
	// on the SKILL rather than mirroring whatever hit you.
	//
	// Since plan-effect-types-round-2.md C2 (D16) it takes the speed_burst
	// shape: targetsSelf, targetsAllies and a capped query circle, so thorns
	// can go on an ally. Never targetsEnemies: a reflect is a buff. The radius
	// gate is speed_burst's carve-out (the self-only form authors none).
	EffectTypeRetaliateBurst: mergeKeys(keysGeometry, keysCapped,
		[]string{"reflectFraction", "reflectFractionPerLevel",
			"reflectDurationTicks", "reflectDurationTicksPerLevel", "damageTags",
			"targetsAllies", "targetsSelf"}),
	// Calm (plan-faction-flips chunk 2): a query circle of enemy mobs, each
	// dropped out of combat for the authored duration. No cadence (it fires on
	// cooldown activation) and no selector/cap on purpose — calm is a DISENGAGE
	// tool, and a pack aggros as a pack, so it takes everything in the circle
	// (PO 2026-07-28). The faction allowlist that decides WHICH mobs are
	// eligible is authored on the skill, not here (D8).
	EffectTypeCalm: mergeKeys(keysGeometry, keysTargetFlags,
		[]string{"calmTicks", "calmTicksPerLevel"}),
	// Charm (plan-faction-flips chunk 3): the same query circle as calm, but
	// CAPPED — D3 makes it maxTargets/selector territory (an instant that takes
	// the nearest eligible mob), because "walk to the one you want" is the whole
	// skill expression under the GDD's no-targeting rule. The faction allowlist
	// deciding WHICH mobs are charmable is authored on the skill (D8).
	EffectTypeCharm: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		[]string{"charmTicks", "charmTicksPerLevel"}),
	// Stun (plan-cc-and-retaliation.md C3): charm's shape — a query circle,
	// capped and selector-picked, because the GDD forbids target-clicking and
	// "walk to the one you want" IS the targeting. ⚑ No slow keys: a stun is
	// not a strong slow, and authoring slowFraction here would be exactly the
	// root/stun conflation the effect exists to end.
	EffectTypeStun: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		[]string{"stunTicks", "stunTicksPerLevel"}),
	// Instant slow (plan-aura-drawbacks.md C2): stun's capped query circle with
	// slow_aura's fraction keys and retaliate_slow's authored lifetime, the one
	// spelling of the slow axis wherever content meets it. No cadence (it fires
	// on activation) and no targetsSelf (a self-slow is a drawback, authored as
	// a stat_multiplier on an aura).
	EffectTypeInstantSlow: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		[]string{"slowFraction", "slowFractionPerLevel", "slowDurationTicks", "slowDurationTicksPerLevel"}),
	// Charge (C3, D18): the search radius alone. The pick is fixed (the
	// nearest enemy), so no selector, cap or target flags; the distance is
	// wherever that enemy stands.
	EffectTypeCharge: keysGeometry,
	// Empower (C4, D20): self-only, so no geometry, cadence or targeting.
	EffectTypeEmpower: {"empowerInstant", "empowerFree", "empowerCrit", "empowerFactor", "empowerDurationTicks"},
	// Fear (C5): stun's capped query circle with its own duration keys.
	EffectTypeFear: mergeKeys(keysGeometry, keysCapped, keysTargetFlags,
		[]string{"fearTicks", "fearTicksPerLevel"}),
	// Stealth (C6): self-only, its cap alone.
	EffectTypeStealth: {"stealthDurationTicks"},
}

// factionScopedEffects are the effect types whose skill MUST author a
// targetFactions allowlist (plan-faction-flips D8). The requirement is the
// guard, not a convenience: skill-level JSON is parsed without
// DisallowUnknownFields, so a typo'd `targetFaction` key would vanish silently
// and the effect would reach EVERY faction — the widest possible failure, and
// invisible. Making the allowlist mandatory turns that typo into a boot error.
var factionScopedEffects = map[EffectType]bool{
	EffectTypeCalm:  true,
	EffectTypeCharm: true,
}

// effectCategories is the skill CATEGORY each effect type is legal on, and the
// third thing the loader refuses that the JSON shape cannot express (after the
// key allowlist and the faction allowlist).
//
// ⭐ Why it has to exist (PO finding 2026-09-12): a `stat_multiplier` authored
// on an active aura loads clean and does NOTHING. The rule was real but lived
// only inside three switch statements that each drop what they do not handle:
//
//   - sys.applyAuraEffect ticks the eight OUTPUT auras; light_aura is not one
//     of them because it is read as a radius (EquippedSkill.LightRadius), not
//     applied.
//   - sys.fireCooldown (activation) handles the 21 cast effects.
//   - SkillComponent.recomputeDerived folds the four equip-time passives. It
//     walked PassiveSlots ONLY, which is exactly why the PO's stat bonus on an
//     aura reached nothing; since plan-aura-drawbacks.md C1 it also folds the
//     ACTIVE aura's stat_multiplier effects (and nothing else of an aura's),
//     so that authoring is now legal and live.
//
// A default: that silently ignores an effect is the right runtime shape (the
// alternative is a panic in the tick loop), so the guard belongs at load time
// where a content mistake still has an author looking at it. All 105 shipped
// skill files fit this table exactly, measured before it was written.
//
// light_aura and stat_multiplier are the two types two categories share: the
// active aura lights (or folds its stat bonus) while it is the one switched on,
// and every equipped passive does alongside it (SkillComponent.LightRadius and
// recomputeDerived walk both). A cooldown cannot carry either - both are read
// per equipped skill, never per cast.
var effectCategories = map[EffectType][]SkillCategory{
	// The eight output auras sys.applyAuraEffect dispatches, plus light.
	EffectTypeDamageAura: {SkillCategoryActiveAura},
	EffectTypeHealAura:   {SkillCategoryActiveAura},
	EffectTypeSlowAura:   {SkillCategoryActiveAura},
	EffectTypeResistAura: {SkillCategoryActiveAura},
	EffectTypeDotAura:    {SkillCategoryActiveAura},
	EffectTypeShieldAura: {SkillCategoryActiveAura},
	EffectTypeHotAura:    {SkillCategoryActiveAura},
	EffectTypeSpeedAura:  {SkillCategoryActiveAura},
	EffectTypeStatAura:   {SkillCategoryActiveAura},
	EffectTypeLightAura:  {SkillCategoryActiveAura, SkillCategoryPassive},

	// The cast effects, fired on activation.
	EffectTypeSelfHeal:       {SkillCategoryCooldown},
	EffectTypeSpawn:          {SkillCategoryCooldown},
	EffectTypeSpawnAtAnchor:  {SkillCategoryCooldown},
	EffectTypeProjectile:     {SkillCategoryCooldown},
	EffectTypeTaunt:          {SkillCategoryCooldown},
	EffectTypeDetaunt:        {SkillCategoryCooldown},
	EffectTypeInstantShield:  {SkillCategoryCooldown},
	EffectTypeInstantResist:  {SkillCategoryCooldown},
	EffectTypeCalm:           {SkillCategoryCooldown},
	EffectTypeStun:           {SkillCategoryCooldown},
	EffectTypeInstantSlow:    {SkillCategoryCooldown},
	EffectTypeInstantStat:    {SkillCategoryCooldown},
	EffectTypeCharm:          {SkillCategoryCooldown},
	EffectTypeRecall:         {SkillCategoryCooldown},
	EffectTypeInstantHot:     {SkillCategoryCooldown},
	EffectTypeRevive:         {SkillCategoryCooldown},
	EffectTypeDash:           {SkillCategoryCooldown},
	EffectTypeTickRate:       {SkillCategoryCooldown},
	EffectTypeSpeedBurst:     {SkillCategoryCooldown},
	EffectTypeLifestealBurst: {SkillCategoryCooldown},
	EffectTypeRetaliateBurst: {SkillCategoryCooldown},
	EffectTypeCharge:         {SkillCategoryCooldown},
	EffectTypeEmpower:        {SkillCategoryCooldown},
	EffectTypeFear:           {SkillCategoryCooldown},
	EffectTypeStealth:        {SkillCategoryCooldown},
	EffectTypeInstantDamage:  {SkillCategoryCooldown},
	EffectTypeInstantDot:     {SkillCategoryCooldown},

	// The folds recomputeDerived reads. stat_multiplier also folds from the
	// ACTIVE aura while it is switched on (plan-aura-drawbacks.md D1).
	EffectTypeStatMultiplier:  {SkillCategoryActiveAura, SkillCategoryPassive},
	EffectTypeResistPassive:   {SkillCategoryPassive},
	EffectTypeRetaliateSlow:   {SkillCategoryPassive},
	EffectTypeRetaliateDamage: {SkillCategoryPassive},
}

// legalCategoryNames lists, in the fixture's sorted order, the authored
// category names an effect type may appear under. Names rather than enums
// because both readers are humans: the loader's refusal text and the editor's
// generated vocabulary.
// indefiniteArticle keeps the refusal readable for the one category that
// starts with a vowel. The editor's flag line words it identically.
func indefiniteArticle(category string) string {
	if category != "" && strings.ContainsRune("aeiou", rune(category[0])) {
		return "an"
	}
	return "a"
}

func legalCategoryNames(t EffectType) []string {
	names := make([]string, 0, len(effectCategories[t]))
	for _, c := range effectCategories[t] {
		names = append(names, skillCategoryNames[c])
	}
	slices.Sort(names)
	return names
}

func mergeKeys(groups ...[]string) []string {
	var merged []string
	for _, g := range groups {
		merged = append(merged, g...)
	}
	return merged
}

// renamedEffectKeys maps retired JSON keys to a hint naming their successor,
// so a stale key fails with the migration target instead of a bare rejection.
var renamedEffectKeys = map[string]string{
	"targetsMobs":      "targetsEnemies/targetsAllies (faction-relative since effect foundations Step 1)",
	"targetsPlayers":   "targetsEnemies/targetsAllies (faction-relative since effect foundations Step 1)",
	"additivePerLevel": "statBonus/statBonusPerLevel (level-scaling unification)",
	"damageFraction":   "damageHP (absolute HP, item 11 Phase 1)",
	"healFraction":     "healHP (absolute HP, item 11 Phase 1)",
	"maxHealthPerOwnerLevel": "(nothing) — the key is retired: a summon stands at its " +
		"owner's level, so its pool is its own baseMaxHealth × f(level) " +
		"(plan-entity-model.md chunk 1b); delete it",
}

// validateEffectKeys hard-fails any JSON key outside the effect type's
// allowlist. Keys are checked in sorted order so the first error is
// deterministic.
func validateEffectKeys(typeName string, effectType EffectType, raw map[string]json.RawMessage) error {
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	allowed := effectKeys[effectType]
	for _, k := range keys {
		if k == "type" || slices.Contains(keysCost, k) || slices.Contains(allowed, k) {
			continue
		}
		if hint, ok := renamedEffectKeys[k]; ok {
			return fmt.Errorf("effect %q: field %q was renamed to %s", typeName, k, hint)
		}
		return fmt.Errorf("effect %q: field %q is not valid on this effect type", typeName, k)
	}
	return nil
}

func parseSkillDefinition(data []byte) (*skillDefinition, error) {
	var s skillDefinition
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// resolveTargetFactions turns the authored faction NAMES into the bitmask the
// runtime gate tests (plan-faction-flips D8). Names, not bits, are the
// authoring vocabulary; bits, not names, are what exists at runtime — the
// faction registry is boot-only, so this conversion has exactly one chance to
// happen and every anomaly aborts the boot, like every other content loader.
//
// ⚑ This is why skills now load AFTER factions (cmd/aurad/aurad.go): before
// chunk 2 the order was the other way round, and no skill needed a faction.
// It returns the display names alongside the mask, in authoring order: the
// same registry walk answers both, and the tooltip needs words where the gate
// needs bits.
func resolveTargetFactions(names []string, fr factions.Registry) (uint64, []string, error) {
	if len(names) == 0 {
		return 0, nil, nil
	}
	if fr == nil {
		return 0, nil, fmt.Errorf("targetFactions authored but no faction registry available")
	}
	var mask uint64
	display := make([]string, 0, len(names))
	for _, name := range names {
		def, err := fr.GetByName(name)
		if err != nil {
			return 0, nil, fmt.Errorf("targetFactions: %w", err)
		}
		mask |= factions.Bit(def.ID)
		display = append(display, def.DisplayName)
	}
	return mask, display, nil
}

func (s *skillDefinition) mapToSkillDefinition(fr factions.Registry) (*SkillDefinition, error) {
	category, ok := skillCategoryMap[s.Category]
	if !ok {
		return nil, fmt.Errorf("unknown skill category: %q", s.Category)
	}

	targetFactionMask, targetFactionNames, err := resolveTargetFactions(s.TargetFactions, fr)
	if err != nil {
		return nil, fmt.Errorf("skill %q: %w", s.Name, err)
	}

	if s.CastTicks < 0 {
		return nil, fmt.Errorf("skill %q: castTicks must be >= 0, got %v", s.Name, s.CastTicks)
	}
	// The flag on an instant skill would silently never apply — hard-fail
	// like the no-scaling guards.
	if s.CastInterruptedByDamage && s.CastTicks == 0 {
		return nil, fmt.Errorf("skill %q: castInterruptedByDamage requires castTicks > 0", s.Name)
	}

	visual, err := parseVisual(s.Visual, s.Category)
	if err != nil {
		return nil, fmt.Errorf("skill %q: %w", s.Name, err)
	}

	campTrait, err := parseCampTrait(s.CampTrait, category)
	if err != nil {
		return nil, fmt.Errorf("skill %q: %w", s.Name, err)
	}

	capability, err := parseCharacterEntry(s.Capability, category, s.MaxLevel)
	if err != nil {
		return nil, fmt.Errorf("skill %q: %w", s.Name, err)
	}

	effects := make([]EffectDef, 0, len(s.Effects))
	for _, rawEffect := range s.Effects {
		effect, err := mapEffect(rawEffect)
		if err != nil {
			return nil, fmt.Errorf("skill %q: %w", s.Name, err)
		}
		// An effect on a category that never dispatches it loads clean and
		// does nothing (see effectCategories for the three switches that used
		// to hold this rule alone).
		if !slices.Contains(effectCategories[effect.Type], category) {
			return nil, fmt.Errorf("skill %q: effect type %q is not legal on %s %s skill (legal on: %s)",
				s.Name, effectTypeNames[effect.Type], indefiniteArticle(s.Category), s.Category,
				strings.Join(legalCategoryNames(effect.Type), ", "))
		}
		if effect.Type == EffectTypeStatMultiplier && category == SkillCategoryActiveAura {
			if err := checkWhileActiveBounds(effect.Stat, s.MaxLevel, "stat_multiplier on an active aura"); err != nil {
				return nil, fmt.Errorf("skill %q: %w", s.Name, err)
			}
		}
		if err := checkSlowBounds(effect, s.MaxLevel); err != nil {
			return nil, fmt.Errorf("skill %q: %w", s.Name, err)
		}
		if err := checkStatOnOthersBounds(effect, s.MaxLevel); err != nil {
			return nil, fmt.Errorf("skill %q: %w", s.Name, err)
		}
		// A faction-scoped effect without an allowlist would reach every
		// faction — see factionScopedEffects for why that is a hard-fail and
		// not a permissive default.
		if factionScopedEffects[effect.Type] && targetFactionMask == 0 {
			return nil, fmt.Errorf("skill %q: effect type %v requires a non-empty targetFactions allowlist", s.Name, effect.Type)
		}
		effect.TargetFactionMask = targetFactionMask
		if err := checkOverTimeLifetime(effect, s.MaxLevel); err != nil {
			return nil, fmt.Errorf("skill %q: %w", s.Name, err)
		}
		effects = append(effects, effect)
	}
	if err := checkAppliedHasAnOverTimeEffect(visual, effects); err != nil {
		return nil, fmt.Errorf("skill %q: %w", s.Name, err)
	}

	displayName := s.DisplayName
	if displayName == "" {
		displayName = DeriveDisplayName(s.Name)
	}

	return &SkillDefinition{
		ID:                      SkillID(s.ID),
		Name:                    s.Name,
		DisplayName:             displayName,
		Icon:                    s.Icon,
		PackIcon:                s.PackIcon,
		Description:             s.Description,
		Category:                category,
		MaxLevel:                s.MaxLevel,
		Legacy:                  s.Legacy,
		CooldownTicks:           s.CooldownTicks,
		CooldownTicksPerLevel:   s.CooldownTicksPerLevel,
		CastTicks:               s.CastTicks,
		CastTicksPerLevel:       s.CastTicksPerLevel,
		CastInterruptedByDamage: s.CastInterruptedByDamage,
		TargetFactionMask:       targetFactionMask,
		TargetFactions:          targetFactionNames,
		Visual:                  visual,
		CampTrait:               campTrait,
		Capability:              capability,
		Effects:                 effects,
	}, nil
}

// checkOverTimeLifetime enforces the property an over-time AURA is held together
// by: its buff must outlive the gap between re-applications, at every level.
//
// dot_aura and hot_aura keep a target under their effect by REFRESHING it — the
// aura re-applies every tickInterval and each application resets a buff whose own
// lifetime is dotTicks × dotTickInterval, authored independently. Author the
// lifetime shorter than the cadence and a debuff the player reads as permanent
// becomes a blinking one: it expires, the target is briefly free, and it returns
// on the next application. Nothing else fails — the skill loads, the tooltip is
// right, and the symptom is a flickering icon.
//
// Scope, both halves deliberate:
//
//   - Only the AURA forms. instant_dot and instant_hot fire once per cast and
//     have no re-apply cadence, so a short burn there is the authored intent.
//   - Only this pair. resist_aura, slow_aura and shield_aura derive their
//     lifetime as effectiveTickInterval + 1 at the apply site (sys/skills.go),
//     so the refresh structurally outruns the expiry whatever the cadence — this
//     is the one place the two numbers are independent, and therefore the one
//     place the property is authorable at all.
//
// Checked at maxLevel because tickIntervalPerLevel scales the cadence while the
// lifetime is flat: the realistic content mistake is a per-level cadence tweak
// that is correct at the level it was eyeballed.
func checkOverTimeLifetime(e EffectDef, maxLevel int) error {
	var lifetime int
	switch e.Type {
	case EffectTypeDotAura:
		lifetime = e.Dot.DurationTicks()
	case EffectTypeHotAura:
		lifetime = e.Hot.DurationTicks()
	default:
		return nil
	}
	if maxLevel < 1 {
		maxLevel = 1
	}
	if interval := EffectiveTickInterval(e, maxLevel, 1); lifetime <= interval {
		return fmt.Errorf(
			"effect type %v: the buff lifetime (%d ticks) must outlast the re-apply cadence (%d ticks at level %d), "+
				"or the effect expires between applications and blinks instead of holding",
			e.Type, lifetime, interval, maxLevel)
	}
	return nil
}

// mapEffect parses one effect object: resolve the type, hard-fail any JSON
// key the type does not read, then build the shared core + the type's payload.
func mapEffect(raw json.RawMessage) (EffectDef, error) {
	var e effectDef
	if err := json.Unmarshal(raw, &e); err != nil {
		return EffectDef{}, err
	}
	effectType, ok := effectTypeMap[e.Type]
	if !ok {
		return EffectDef{}, fmt.Errorf("unknown effect type: %q", e.Type)
	}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return EffectDef{}, err
	}
	if err := validateEffectKeys(e.Type, effectType, keys); err != nil {
		return EffectDef{}, err
	}

	return e.mapToEffectDef(effectType)
}

// mapToEffectDef builds the public EffectDef: the shared core plus exactly
// one per-type payload.
func (e *effectDef) mapToEffectDef(effectType EffectType) (EffectDef, error) {
	selector, ok := selectorMap[e.Selector]
	if !ok {
		return EffectDef{}, fmt.Errorf("unknown selector: %q", e.Selector)
	}

	// TickInterval is a *int so absent (→ default 1) stays distinguishable from
	// authored. An authored 0 or negative is a cadence the engine cannot honour,
	// so it hard-fails rather than being silently rewritten to 1 (backlog
	// §27.3.3) — a coerced value is exactly the kind of engine-ignored input the
	// rest of this file rejects.
	tickInterval := 1
	if e.TickInterval != nil {
		if *e.TickInterval <= 0 {
			return EffectDef{}, fmt.Errorf("tickInterval: must be > 0 when authored, got %d", *e.TickInterval)
		}
		tickInterval = *e.TickInterval
	}

	// The cost rides every effect type (keysCost), so it is validated here
	// rather than in a payload builder. A cost of a full pool or more would
	// make the effect unusable at any health — the apply sites clamp (auras)
	// or reject (cooldowns) rather than kill, so such a value is a content bug
	// that reads as a silently dead skill.
	if e.CostFractionOfMax < 0 {
		return EffectDef{}, fmt.Errorf("costFractionOfMax: must be >= 0, got %v", e.CostFractionOfMax)
	}
	if e.CostFractionOfMax >= 1 {
		return EffectDef{}, fmt.Errorf("costFractionOfMax: must be < 1 (a cost of the whole pool can never be paid), got %v", e.CostFractionOfMax)
	}

	def := EffectDef{
		Type:                      effectType,
		Radius:                    e.Radius,
		RadiusPerLevel:            e.RadiusPerLevel,
		CostFractionOfMax:         e.CostFractionOfMax,
		CostFractionOfMaxPerLevel: e.CostFractionOfMaxPerLevel,
		TickInterval:              tickInterval,
		TickIntervalPerLevel:      e.TickIntervalPerLevel,
		Selector:                  selector,
		MaxTargets:                e.MaxTargets,
		MaxTargetsPerLevel:        e.MaxTargetsPerLevel,
		TargetsEnemies:            e.TargetsEnemies,
		TargetsAllies:             e.TargetsAllies,
		TargetsStructures:         e.TargetsStructures,
	}

	var err error
	switch effectType {
	case EffectTypeDamageAura, EffectTypeInstantDamage:
		def.Damage, err = e.damageParams()
	case EffectTypeHealAura:
		def.Heal, err = e.healParams()
	case EffectTypeSelfHeal:
		def.SelfHeal, err = e.selfHealParams()
	case EffectTypeSlowAura:
		def.Slow = &SlowParams{Fraction: e.SlowFraction, FractionPerLevel: e.SlowFractionPerLevel}
	case EffectTypeInstantSlow:
		def.Slow = &SlowParams{
			Fraction:              e.SlowFraction,
			FractionPerLevel:      e.SlowFractionPerLevel,
			DurationTicks:         e.SlowDurationTicks,
			DurationTicksPerLevel: e.SlowDurationTicksPerLevel,
		}
	case EffectTypeResistAura, EffectTypeResistPassive, EffectTypeInstantResist:
		def.Resist, err = e.resistParams(effectType)
	case EffectTypeStatMultiplier, EffectTypeStatAura, EffectTypeInstantStat:
		def.Stat, err = e.statParams(effectType)
	case EffectTypeDotAura, EffectTypeInstantDot:
		def.Dot, err = e.dotParams()
	case EffectTypeSpawn, EffectTypeSpawnAtAnchor:
		// One payload for both placements (D4). The shared struct is what makes
		// the remote twin nearly free: items/mobs validateSpawnEffects resolves
		// spawnMob (and attaches the summon loadout) off `Spawn != nil`, and the
		// /skills catalog emits it under the same key the client tooltip reads.
		def.Spawn, err = e.spawnParams()
	case EffectTypeProjectile:
		// Same payload again (plan-prototype-projectile.md D2), so the thrown
		// twin inherits the boot-time spawnMob resolution with it.
		def.Spawn, err = e.projectileParams()
	case EffectTypeTaunt:
		def.Threat, err = e.tauntParams()
	case EffectTypeDetaunt:
		def.Threat = &ThreatParams{} // single-entry removal, no margin
	case EffectTypeShieldAura, EffectTypeInstantShield:
		def.Shield, err = e.shieldParams(effectType)
	case EffectTypeHotAura, EffectTypeInstantHot:
		def.Hot, err = e.hotParams()
	case EffectTypeRevive:
		def.Revive, err = e.reviveParams()
	case EffectTypeDash:
		def.Dash, err = e.dashParams()
	case EffectTypeTickRate:
		def.TickRate, err = e.tickRateParams()
	case EffectTypeSpeedBurst, EffectTypeSpeedAura:
		def.Speed, err = e.speedParams(effectType)
	case EffectTypeLifestealBurst:
		def.Lifesteal, err = e.lifestealParams()
	case EffectTypeRetaliateSlow:
		def.Retaliate, err = e.retaliateParams()
	case EffectTypeRetaliateDamage:
		def.RetaliateDamage, err = e.retaliateDamageParams()
	case EffectTypeRetaliateBurst:
		def.RetaliateBurst, err = e.retaliateBurstParams()
	case EffectTypeStun:
		def.Stun, err = e.stunParams()
	case EffectTypeCalm:
		def.Calm, err = e.calmParams()
	case EffectTypeCharm:
		def.Charm, err = e.charmParams()
	case EffectTypeEmpower:
		def.Empower, err = e.empowerParams()
	case EffectTypeFear:
		def.Fear, err = e.fearParams()
	case EffectTypeStealth:
		if e.StealthDurationTicks < 1 {
			err = fmt.Errorf("stealthDurationTicks: must be >= 1, got %v", e.StealthDurationTicks)
		} else {
			def.Stealth = &StealthParams{DurationTicks: e.StealthDurationTicks}
		}
	case EffectTypeLightAura:
		// Geometry plus a colour and a flicker (plan-lightmap.md L2, L7): the
		// radius streams as the wire light_radius, the rest as light_color and
		// light_flicker.
		var color uint32
		color, err = ParseLightColor(e.Color)
		def.Light = &LightParams{Color: color, Flicker: e.Flicker}
	case EffectTypeRecall, EffectTypeCharge:
		// Payload-less by design: recall's destination is the caster's
		// campfire anchor and charge's is the nearest enemy inside its radius.
		// Both intentionally leave every payload nil.
	default:
		// A type in effectTypeMap but absent from this switch would parse into
		// an EffectDef with every payload nil — the exact invariant the struct
		// doc-comment says parsing enforces, silently violated. Hard-fail so a
		// new EffectType can't ship a nil-payload no-op (§27.3.1).
		return EffectDef{}, fmt.Errorf("effect type %v has no payload mapping", effectType)
	}
	if err != nil {
		return EffectDef{}, err
	}

	// Geometry types sense through a radius — a zero-radius aura reaches
	// nothing, a silent no-op the per-payload guards above don't catch. Gate
	// on the allowlist so only radius-reading types are checked (passives,
	// spawns, dashes, recall carry no geometry). Placed after the switch so a
	// more specific payload error wins (§27.3.2).
	//
	// ⚑ speed_burst is the one carve-out (C4): it reads "radius" because its
	// ALLY form projects a query circle, but the shipped self-only form (Swift)
	// reaches only the caster and authors no radius at all. Gating it here would
	// hard-fail Swift at boot the moment the key joined its allowlist — the
	// landmine C4 was warned about. Its conditional gate lives in speedParams,
	// where the flag that turns the circle on is in scope.
	// retaliate_burst took the same shape in plan-effect-types-round-2.md C2,
	// so it shares the carve-out; its gate lives in retaliateBurstParams.
	if effectType != EffectTypeSpeedBurst && effectType != EffectTypeRetaliateBurst &&
		slices.Contains(effectKeys[effectType], "radius") && def.Radius <= 0 {
		return EffectDef{}, fmt.Errorf("effect type %v: radius must be > 0 (an aura with no radius reaches nothing)", effectType)
	}

	return def, nil
}

// damageParams builds the damage payload, normalizing absent tags to
// [DamageTagPhysical] (Phase 2: no "matches nothing" damage).
func (e *effectDef) damageParams() (*DamageParams, error) {
	// A gated payload is a lock and key: its targets are the mobs that name its
	// key, so it declares no damage type and never enters resistance math.
	// Authoring both is a category error and hard-fails rather than picking one.
	tags := e.DamageTags
	if e.GateKey != "" {
		if !GateKeys[e.GateKey] {
			if DamageTypes[e.GateKey] {
				return nil, fmt.Errorf("gateKey: %q is a DAMAGE TYPE, not a gate key — author it as damageTags", e.GateKey)
			}
			return nil, fmt.Errorf("gateKey: unknown gate key %q", e.GateKey)
		}
		if len(tags) > 0 {
			return nil, fmt.Errorf("gateKey: a gated hit declares no damageTags (its targets are an explicit list, so mitigation cannot apply)")
		}
	} else if len(tags) == 0 {
		tags = []string{DamageTagPhysical}
	} else if err := validateTags("damageTags", tags); err != nil {
		return nil, err
	} else if err := validateDamageTypes(tags); err != nil {
		return nil, err
	}

	if err := validateVariance(e.Variance); err != nil {
		return nil, err
	}

	// A damage effect with no direct damage AND no structure damage does
	// nothing — hard-fail like the dot/shield no-scaling guards. A siege aura
	// (0 direct HP but a structureDamageFraction > 0) stays valid: it still
	// damages placeables (§27.3.2).
	if e.DamageHP == 0 && e.DamageHPPerLevel == 0 && e.StructureDamageFraction == 0 {
		return nil, fmt.Errorf("damage: no damage authored (damageHP, damageHPPerLevel, structureDamageFraction all 0)")
	}

	// Damage vocabulary (chunk 1). Execute is authored as a pair — a lone
	// threshold is a silent no-op, a lone factor is unanchored; both hard-fail
	// like the other no-scaling guards.
	if (e.ExecuteBelowFraction != 0) != (e.ExecuteBonusFactor != 0) {
		return nil, fmt.Errorf("execute: executeBelowFraction and executeBonusFactor must be authored together")
	}
	if e.ExecuteBelowFraction < 0 || e.ExecuteBelowFraction > 1 {
		return nil, fmt.Errorf("executeBelowFraction: must be in [0, 1], got %v", e.ExecuteBelowFraction)
	}
	if e.ExecuteBonusFactor < 0 {
		return nil, fmt.Errorf("executeBonusFactor: must be >= 0, got %v", e.ExecuteBonusFactor)
	}
	if e.BerserkerMaxBonusFactor < 0 {
		return nil, fmt.Errorf("berserkerMaxBonusFactor: must be >= 0, got %v", e.BerserkerMaxBonusFactor)
	}
	// Crit v2 (§4.3 amendment, PO 2026-07-20): chance may be authored alone —
	// it adds to the caster's own crit chance and rolls at the global default
	// factor. A factor with no authored chance source stays invalid.
	if e.CritFactor != 0 && e.CritChance == 0 && e.CritChancePerLevel == 0 {
		return nil, fmt.Errorf("crit: critFactor requires an authored critChance or critChancePerLevel")
	}
	if e.CritChance < 0 || e.CritChance > 1 {
		return nil, fmt.Errorf("critChance: must be in [0, 1], got %v", e.CritChance)
	}
	if e.CritChancePerLevel < 0 {
		return nil, fmt.Errorf("critChancePerLevel: must be >= 0, got %v", e.CritChancePerLevel)
	}
	if e.CritFactor < 0 {
		return nil, fmt.Errorf("critFactor: must be >= 0, got %v", e.CritFactor)
	}
	if e.LifestealFraction < 0 {
		return nil, fmt.Errorf("lifestealFraction: must be >= 0, got %v", e.LifestealFraction)
	}

	return &DamageParams{
		HP:                      e.DamageHP,
		HPPerLevel:              e.DamageHPPerLevel,
		Tags:                    tags,
		GateKey:                 e.GateKey,
		Variance:                e.Variance,
		StructureDamageFraction: e.StructureDamageFraction,
		ExecuteBelowFraction:    e.ExecuteBelowFraction,
		ExecuteBonusFactor:      e.ExecuteBonusFactor,
		BerserkerMaxBonusFactor: e.BerserkerMaxBonusFactor,
		CritChance:              e.CritChance,
		CritChancePerLevel:      e.CritChancePerLevel,
		CritFactor:              e.CritFactor,
		LifestealFraction:       e.LifestealFraction,
	}, nil
}

func (e *effectDef) healParams() (*HealParams, error) {
	if err := validateVariance(e.Variance); err != nil {
		return nil, err
	}
	// Flat HP and percent-of-max are mutually exclusive (triage item 13): a heal
	// tick is one or the other, never both. Keeps the apply-site branch total.
	if e.HealFractionOfMax > 0 && e.HealHP > 0 {
		return nil, fmt.Errorf("heal_aura: healHP and healFractionOfMax are mutually exclusive (flat XOR percent-of-max)")
	}
	// A heal that restores nothing (no flat HP, no percent-of-max) is a silent
	// no-op — hard-fail like the hot guard (§27.3.2).
	if e.HealHP == 0 && e.HealHPPerLevel == 0 && e.HealFractionOfMax == 0 && e.HealFractionOfMaxPerLevel == 0 {
		return nil, fmt.Errorf("heal_aura: no heal authored (healHP, healHPPerLevel, healFractionOfMax, healFractionOfMaxPerLevel all 0)")
	}
	return &HealParams{
		HP:                    e.HealHP,
		HPPerLevel:            e.HealHPPerLevel,
		FractionOfMax:         e.HealFractionOfMax,
		FractionOfMaxPerLevel: e.HealFractionOfMaxPerLevel,
		Variance:              e.Variance,
	}, nil
}

func (e *effectDef) selfHealParams() (*SelfHealParams, error) {
	if err := validateVariance(e.Variance); err != nil {
		return nil, err
	}
	// Same no-op guard as heal_aura: a self_heal cooldown that restores
	// nothing is unauthorable (§27.3.2, evened out with heal_aura).
	if e.HealHP == 0 && e.HealHPPerLevel == 0 && e.HealFractionOfMax == 0 && e.HealFractionOfMaxPerLevel == 0 {
		return nil, fmt.Errorf("self_heal: no heal authored (healHP, healHPPerLevel, healFractionOfMax, healFractionOfMaxPerLevel all 0)")
	}
	return &SelfHealParams{
		HealHP:                e.HealHP,
		HealHPPerLevel:        e.HealHPPerLevel,
		FractionOfMax:         e.HealFractionOfMax,
		FractionOfMaxPerLevel: e.HealFractionOfMaxPerLevel,
		Variance:              e.Variance,
	}, nil
}

func (e *effectDef) resistParams(effectType EffectType) (*ResistParams, error) {
	if len(e.ResistTags) == 0 {
		return nil, fmt.Errorf("resistTags: required on resist effects")
	}
	if err := validateTags("resistTags", e.ResistTags); err != nil {
		return nil, err
	}
	// The wildcard is the whole list or nothing. Mixed with named tags it would
	// double-apply on those tags' own hits (the buff store multiplies once per
	// matching entry), so ["*", "fire"] at 0.5 would take a pure fire hit down
	// to 0.25 while every other hit halved: an asymmetry nobody authors on
	// purpose and nothing would report.
	if len(e.ResistTags) > 1 && slices.Contains(e.ResistTags, ResistWildcard) {
		return nil, fmt.Errorf("resistTags: %q must be the only entry (a wildcard beside named tags applies twice to those tags)", ResistWildcard)
	}
	if e.ResistFactor < 0 {
		return nil, fmt.Errorf("resistFactor: must be >= 0, got %v", e.ResistFactor)
	}
	// The instant form requires its authored buff lifetime (the shieldParams
	// rule); the aura and passive forms derive theirs, and the allowlist
	// already rejects the key there.
	if effectType == EffectTypeInstantResist && e.ResistDurationTicks < 1 {
		return nil, fmt.Errorf("resistDurationTicks: must be >= 1, got %v", e.ResistDurationTicks)
	}
	return &ResistParams{
		Tags:                        e.ResistTags,
		Factor:                      e.ResistFactor,
		FactorPerLevel:              e.ResistFactorPerLevel,
		TargetsSelf:                 e.TargetsSelf,
		DurationTicks:               e.ResistDurationTicks,
		BuffLifetimeMatchesInterval: e.BuffLifetimeMatchesInterval,
	}, nil
}

// dotParams builds the dot payload. Tags normalize like damage tags; the
// cadence fields are required — a dot with no events (or no spacing) is
// unauthorable rather than a silent no-op, mirroring the stat guard.
func (e *effectDef) dotParams() (*DotParams, error) {
	tags := e.DamageTags
	if len(tags) == 0 {
		tags = []string{DamageTagPhysical}
	} else if err := validateTags("damageTags", tags); err != nil {
		return nil, err
	} else if err := validateDamageTypes(tags); err != nil {
		return nil, err
	}
	if err := validateVariance(e.Variance); err != nil {
		return nil, err
	}
	if e.DamageHP == 0 && e.DamageHPPerLevel == 0 {
		return nil, fmt.Errorf("dot: no damage authored (damageHP and damageHPPerLevel both 0)")
	}
	if e.DotTicks < 1 {
		return nil, fmt.Errorf("dotTicks: must be >= 1, got %v", e.DotTicks)
	}
	if e.DotTickInterval < 1 {
		return nil, fmt.Errorf("dotTickInterval: must be >= 1, got %v", e.DotTickInterval)
	}
	return &DotParams{
		HP:         e.DamageHP,
		HPPerLevel: e.DamageHPPerLevel,
		Tags:       tags,
		Variance:   e.Variance,
		TickCount:  e.DotTicks,
		Interval:   e.DotTickInterval,
	}, nil
}

// spawnParams builds the spawn payload. The mob name resolves against the mob
// registry at boot (mobs load after skills — see mobs.RegistryFromFS); here we
// only reject the unauthorable: no mob, a non-positive base TTL (an instantly
// expiring summon), or negative owner-level scaling (the fields are buffs).
func (e *effectDef) spawnParams() (*SpawnParams, error) {
	if e.SpawnMob == "" {
		return nil, fmt.Errorf("spawn: spawnMob is required")
	}
	if e.TTLTicks < 1 {
		return nil, fmt.Errorf("ttlTicks: must be >= 1, got %v", e.TTLTicks)
	}
	if e.PowerPerOwnerLevel < 0 {
		return nil, fmt.Errorf("powerPerOwnerLevel: must be >= 0, got %v", e.PowerPerOwnerLevel)
	}
	return &SpawnParams{
		MobName:            e.SpawnMob,
		TTLTicks:           e.TTLTicks,
		TTLTicksPerLevel:   e.TTLTicksPerLevel,
		PowerPerOwnerLevel: e.PowerPerOwnerLevel,
		RequiresAnchor:     e.RequiresAnchor,
		Follows:            e.Follows,
	}, nil
}

// projectileParams builds the thrown payload: spawn's validation plus the two
// throw-only bounds. A zero forwardUnits would author the aim fallback (the
// projectile at the caster's feet) as if it were a choice, which is the one
// placement the throw exists to avoid; a negative arming delay is not a delay.
// armTicks 0 is legal and means "armed on arrival".
func (e *effectDef) projectileParams() (*SpawnParams, error) {
	p, err := e.spawnParams()
	if err != nil {
		return nil, err
	}
	if e.ForwardUnits <= 0 {
		return nil, fmt.Errorf("forwardUnits: must be > 0, got %v", e.ForwardUnits)
	}
	if e.ArmTicks < 0 {
		return nil, fmt.Errorf("armTicks: must be >= 0, got %v", e.ArmTicks)
	}
	p.ForwardUnits = e.ForwardUnits
	p.ArmTicks = e.ArmTicks
	return p, nil
}

// shieldParams builds the shield payload. A both-zero pool is a do-nothing
// buff and hard-fails like the dot/stat no-scaling guards; the instant form
// requires its authored buff lifetime (the aura form derives it from the
// cadence, and the allowlist already rejects the key there).
func (e *effectDef) shieldParams(effectType EffectType) (*ShieldParams, error) {
	if e.ShieldHP < 0 {
		return nil, fmt.Errorf("shieldHP: must be >= 0, got %v", e.ShieldHP)
	}
	if e.ShieldHP == 0 && e.ShieldHPPerLevel == 0 {
		return nil, fmt.Errorf("shield: no pool authored (shieldHP and shieldHPPerLevel both 0)")
	}
	if effectType == EffectTypeInstantShield && e.ShieldDurationTicks < 1 {
		return nil, fmt.Errorf("shieldDurationTicks: must be >= 1, got %v", e.ShieldDurationTicks)
	}
	return &ShieldParams{
		HP:            e.ShieldHP,
		HPPerLevel:    e.ShieldHPPerLevel,
		DurationTicks: e.ShieldDurationTicks,
		TargetsSelf:   e.TargetsSelf,
	}, nil
}

// hotParams builds the hot payload, the dotParams twin: the cadence fields are
// required (a hot with no events or no spacing is unauthorable rather than a
// silent no-op) and some heal must be authored. No tags — heals aren't
// mitigated.
func (e *effectDef) hotParams() (*HotParams, error) {
	if err := validateVariance(e.Variance); err != nil {
		return nil, err
	}
	// Flat HP and percent-of-max are mutually exclusive (L11), the rule
	// heal_aura already carries: a heal event is one or the other, so the
	// apply-site branch stays total and authoring both hard-fails instead of
	// silently picking one.
	if e.HealFractionOfMax > 0 && e.HealHP > 0 {
		return nil, fmt.Errorf("hot: healHP and healFractionOfMax are mutually exclusive (flat XOR percent-of-max)")
	}
	if e.HealHP == 0 && e.HealHPPerLevel == 0 && e.HealFractionOfMax == 0 && e.HealFractionOfMaxPerLevel == 0 {
		return nil, fmt.Errorf("hot: no heal authored (healHP, healHPPerLevel, healFractionOfMax, healFractionOfMaxPerLevel all 0)")
	}
	if e.HotTicks < 1 {
		return nil, fmt.Errorf("hotTicks: must be >= 1, got %v", e.HotTicks)
	}
	if e.HotTickInterval < 1 {
		return nil, fmt.Errorf("hotTickInterval: must be >= 1, got %v", e.HotTickInterval)
	}
	return &HotParams{
		HP:                    e.HealHP,
		HPPerLevel:            e.HealHPPerLevel,
		FractionOfMax:         e.HealFractionOfMax,
		FractionOfMaxPerLevel: e.HealFractionOfMaxPerLevel,
		Variance:              e.Variance,
		TickCount:             e.HotTicks,
		Interval:              e.HotTickInterval,
		TargetsSelf:           e.TargetsSelf,
	}, nil
}

// reviveParams builds the revive payload. The health fraction is required and
// must land in (0, 1] — a 0 revive spawns an instantly-dead player, a > 1 one
// overheals past max.
func (e *effectDef) reviveParams() (*ReviveParams, error) {
	if e.ReviveHealthFraction <= 0 || e.ReviveHealthFraction > 1 {
		return nil, fmt.Errorf("reviveHealthFraction: must be in (0, 1], got %v", e.ReviveHealthFraction)
	}
	return &ReviveParams{HealthFraction: e.ReviveHealthFraction}, nil
}

// dashParams builds the dash payload. Distance must be strictly positive — a
// zero-distance dash is a do-nothing cooldown. DistancePerLevel may be zero for
// a flat dash.
func (e *effectDef) dashParams() (*DashParams, error) {
	if e.DashDistance <= 0 {
		return nil, fmt.Errorf("dashDistance: must be > 0, got %v", e.DashDistance)
	}
	return &DashParams{Distance: e.DashDistance, DistancePerLevel: e.DashDistancePerLevel}, nil
}

// tickRateParams builds the tick_rate payload. Factor must be strictly positive
// and not 1 (a factor of 1 is a no-op cooldown; 0 or negative is nonsensical for
// a cadence multiplier). DurationTicks must be positive — a zero-lifetime buff
// expires before it can act.
func (e *effectDef) tickRateParams() (*TickRateParams, error) {
	if e.TickRateFactor <= 0 {
		return nil, fmt.Errorf("tickRateFactor: must be > 0, got %v", e.TickRateFactor)
	}
	if e.TickRateFactor == 1 {
		return nil, fmt.Errorf("tickRateFactor: 1 is a no-op (neither haste nor slow)")
	}
	if e.TickRateDurationTicks <= 0 {
		return nil, fmt.Errorf("tickRateDurationTicks: must be > 0, got %v", e.TickRateDurationTicks)
	}
	return &TickRateParams{Factor: e.TickRateFactor, DurationTicks: e.TickRateDurationTicks}, nil
}

// empowerParams builds the empower payload (C4, D7). It must grant something
// and stand for at least a tick; a factor is a multiplier, so it is above 0
// and not exactly 1 (a no-op).
func (e *effectDef) empowerParams() (*EmpowerParams, error) {
	if !e.EmpowerInstant && !e.EmpowerFree && !e.EmpowerCrit && e.EmpowerFactor == 0 {
		return nil, fmt.Errorf("empower: grants nothing (author empowerInstant, empowerFree, empowerCrit or empowerFactor)")
	}
	if e.EmpowerFactor < 0 || e.EmpowerFactor == 1 {
		return nil, fmt.Errorf("empowerFactor: must be > 0 and not 1, got %v", e.EmpowerFactor)
	}
	if e.EmpowerDurationTicks <= 0 {
		return nil, fmt.Errorf("empowerDurationTicks: must be > 0, got %v", e.EmpowerDurationTicks)
	}
	return &EmpowerParams{
		Instant: e.EmpowerInstant, Free: e.EmpowerFree, Crit: e.EmpowerCrit,
		Factor: e.EmpowerFactor, DurationTicks: e.EmpowerDurationTicks,
	}, nil
}

// speedParams builds the payload both speed forms share, branching on the form
// like resistParams and shieldParams do (C4/D8).
//
// The BURST is validated on the tickRateParams rules: a factor of 0 or below is
// nonsense (it would stop or reverse its target), exactly 1 is a silent no-op
// cast, and a zero lifetime is a buff that expires before it is ever read. It
// must also name somebody — a cast that reaches neither the caster nor any ally
// is the no-op the allowlist posture forbids — and, once it names allies, it
// must carry the circle those allies are found in.
//
// The AURA is stricter in one place and looser in another. Stricter: its factor
// must be ABOVE 1. A sub-1 "speed" aura would drag the allies it is pointed at,
// which is slow_aura's axis and the opposite of what this type means; there is
// no content reading for it, so it hard-fails rather than shipping as a trap.
// Looser: it authors no lifetime at all (the allowlist has no duration key), so
// the zero-duration check is skipped — the cadence supplies the lifetime.
//
// Per-level scaling stays unconstrained on both: a negative perLevel is a
// legitimate authoring choice (a burst that trades speed for duration), and the
// firing sites floor the scaled values.
func (e *effectDef) speedParams(effectType EffectType) (*SpeedParams, error) {
	if effectType == EffectTypeSpeedAura {
		if e.SpeedFactor <= 1 {
			return nil, fmt.Errorf("speedFactor: must be > 1 on a speed_aura (a sub-1 factor drags the allies it is pointed at — author slow_aura instead), got %v", e.SpeedFactor)
		}
		if !e.TargetsAllies {
			return nil, fmt.Errorf("targetsAllies: a speed_aura reaches allies or nobody (the caster is excluded by construction)")
		}
	} else {
		if e.SpeedFactor <= 0 {
			return nil, fmt.Errorf("speedFactor: must be > 0, got %v", e.SpeedFactor)
		}
		if e.SpeedFactor == 1 {
			return nil, fmt.Errorf("speedFactor: 1 is a no-op (neither faster nor slower)")
		}
		if e.SpeedDurationTicks <= 0 {
			return nil, fmt.Errorf("speedDurationTicks: must be > 0, got %v", e.SpeedDurationTicks)
		}
		// Checked AFTER the payload rules so the more specific error still wins
		// (§27.3.2), and before the radius gate below because "who does this
		// reach" is the question the radius only then answers.
		if !e.TargetsSelf && !e.TargetsAllies {
			return nil, fmt.Errorf("targetsSelf: a speed_burst must name somebody — author targetsSelf, targetsAllies, or both (a cast that reaches nobody is a no-op)")
		}
		// The ally half projects a one-shot query circle; a circle with no
		// radius reaches nobody. The self half projects nothing, so the generic
		// zero-radius gate is carved out for this type and the condition lives
		// here instead — see the gate at the bottom of mapEffect.
		if e.TargetsAllies && e.Radius <= 0 {
			return nil, fmt.Errorf("radius: must be > 0 when a speed_burst targets allies (a query circle with no radius reaches nobody)")
		}
	}
	return &SpeedParams{
		Factor:                e.SpeedFactor,
		FactorPerLevel:        e.SpeedFactorPerLevel,
		DurationTicks:         e.SpeedDurationTicks,
		DurationTicksPerLevel: e.SpeedDurationTicksPerLevel,
		TargetsSelf:           e.TargetsSelf,
	}, nil
}

// lifestealParams builds the lifesteal_burst payload on the speedParams rules:
// a leech of 0 or below is a cooldown that does nothing, and a zero lifetime is
// a buff that expires before a single hit can read it. Unlike speed there is no
// no-op value to exclude at the top end — a leech of 1 (full damage back) is a
// legitimate, if strong, authoring choice. Per-level scaling is unconstrained;
// the firing site floors both scaled values (LifestealParams.FractionAt/TicksAt).
func (e *effectDef) lifestealParams() (*LifestealParams, error) {
	if e.LifestealFraction <= 0 {
		return nil, fmt.Errorf("lifestealFraction: must be > 0, got %v", e.LifestealFraction)
	}
	if e.LifestealDurationTicks <= 0 {
		return nil, fmt.Errorf("lifestealDurationTicks: must be > 0, got %v", e.LifestealDurationTicks)
	}
	return &LifestealParams{
		Fraction:              e.LifestealFraction,
		FractionPerLevel:      e.LifestealFractionPerLevel,
		DurationTicks:         e.LifestealDurationTicks,
		DurationTicksPerLevel: e.LifestealDurationPerLevel,
	}, nil
}

// retaliateParams builds the retaliate_slow payload on the lifestealParams
// rules: a fraction of 0 or below is a passive that does nothing, and a zero
// lifetime is a slow that expires before a movement step can read it. There is
// no no-op at the top end either — a fraction of 1 stops the attacker dead,
// which is a legitimate (if strong) authoring choice and NOT a stun: movement
// and aura cadence run on independent paths, so a fully-slowed mob keeps
// swinging. Per-level scaling is unconstrained; the firing site floors both
// scaled values (RetaliateParams.FractionAt/TicksAt).
func (e *effectDef) retaliateParams() (*RetaliateParams, error) {
	if e.SlowFraction <= 0 {
		return nil, fmt.Errorf("slowFraction: must be > 0, got %v", e.SlowFraction)
	}
	if e.SlowDurationTicks <= 0 {
		return nil, fmt.Errorf("slowDurationTicks: must be > 0, got %v", e.SlowDurationTicks)
	}
	return &RetaliateParams{
		Fraction:              e.SlowFraction,
		FractionPerLevel:      e.SlowFractionPerLevel,
		DurationTicks:         e.SlowDurationTicks,
		DurationTicksPerLevel: e.SlowDurationTicksPerLevel,
	}, nil
}

// retaliateDamageParams builds the retaliate_damage payload on the
// retaliateParams rule at the amount end (a reflect of 0 or below is a passive
// that does nothing) and on the damageParams rule at the tag end: the closed
// damage-type vocabulary is validated, and absent tags normalize to
// [DamageTagPhysical] rather than reaching a resistance map that answers
// nothing. Per-level scaling is unconstrained; DamageAt floors the result.
func (e *effectDef) retaliateDamageParams() (*RetaliateDamageParams, error) {
	if e.DamageHP <= 0 {
		return nil, fmt.Errorf("damageHP: must be > 0, got %v", e.DamageHP)
	}
	tags := e.DamageTags
	if len(tags) == 0 {
		tags = []string{DamageTagPhysical}
	} else if err := validateTags("damageTags", tags); err != nil {
		return nil, err
	} else if err := validateDamageTypes(tags); err != nil {
		return nil, err
	}
	return &RetaliateDamageParams{
		HP:         e.DamageHP,
		HPPerLevel: e.DamageHPPerLevel,
		Tags:       tags,
	}, nil
}

// RetaliateBurstParams is the retaliate_burst payload (PO 2026-08-17): for
// DurationTicks, every hit taken bounces Fraction of the incoming damage back
// at whoever landed it.
//
// It is LifestealParams read from the other side, and the symmetry is exact:
// lifesteal is a share of the damage you deal coming back as healing, this is a
// share of the damage you take going back out as damage. Both are scalar plus
// lifetime, both are self-buffs a cooldown puts up, both leave through a store
// the hit site reads rather than through the effect that authored them.
//
// Three PO rulings are baked in here and at the trigger site:
//
//   - The share applies to the PRE-MITIGATION incoming hit, the damage as the
//     mob authored it. That keeps the mitigated-hit-still-retaliates convention
//     the passive already had, and it stops a tanky build from weakening its own
//     reflect by being hard to hurt.
//   - Tags are AUTHORED HERE, never mirrored from the incoming hit (the
//     FireShield convention), so the attacker's own resistances answer a damage
//     type the skill chose. Always non-empty after parsing.
//   - Level scales the share only. The window is flat, the Bloodthirst rule:
//     level buys strength, not uptime.
//
// ⚑ Like the flat reflect, what goes out is RAW: no crit, no lifesteal, no
// DamageDealtBonus (see DerivedStats.DamageDealtBonus). The share is of the
// INCOMING hit, and scaling that by the wearer's own damage stats would price
// one hit by two entities' numbers.
type RetaliateBurstParams struct {
	Fraction              float32  `json:"fraction"`
	FractionPerLevel      float32  `json:"fractionPerLevel"`
	DurationTicks         int      `json:"durationTicks"`
	DurationTicksPerLevel int      `json:"durationTicksPerLevel"`
	Tags                  []string `json:"tags"`
	// TargetsSelf puts the reflect on the caster (Retribution); the ally half
	// rides EffectDef.TargetsAllies (plan-effect-types-round-2.md C2, D16).
	// Here rather than on EffectDef for SpeedParams' reason.
	TargetsSelf bool `json:"targetsSelf"`
}

// FractionAt is the level-scaled share, floored at 0 with NO upper cap — the
// LifestealParams rule, not the slow one. A reflect above 1 returns more than
// it took: strong, but coherent authored content, where a slow above 1 would be
// meaningless.
func (p *RetaliateBurstParams) FractionAt(level int) float32 {
	f := Scaled(p.Fraction, p.FractionPerLevel, level)
	if f < 0 {
		return 0
	}
	return f
}

// TicksAt is the level-scaled window, floored at 1 — the SpeedParams /
// LifestealParams / RetaliateParams rule, kept identical so the four cannot
// drift.
func (p *RetaliateBurstParams) TicksAt(level int) int {
	ticks := Scaled(p.DurationTicks, p.DurationTicksPerLevel, level)
	if ticks < 1 {
		ticks = 1
	}
	return ticks
}

// retaliateBurstParams builds the retaliate_burst payload on the lifestealParams
// rules at the scalar end (a zero share is a cast that does nothing, a zero
// window is a buff that expires before a hit can read it) and on the
// retaliateDamageParams rule at the tag end (closed vocabulary, absent
// normalizes to physical).
func (e *effectDef) retaliateBurstParams() (*RetaliateBurstParams, error) {
	if e.ReflectFraction <= 0 {
		return nil, fmt.Errorf("reflectFraction: must be > 0, got %v", e.ReflectFraction)
	}
	if e.ReflectDurationTicks <= 0 {
		return nil, fmt.Errorf("reflectDurationTicks: must be > 0, got %v", e.ReflectDurationTicks)
	}
	tags := e.DamageTags
	if len(tags) == 0 {
		tags = []string{DamageTagPhysical}
	} else if err := validateTags("damageTags", tags); err != nil {
		return nil, err
	} else if err := validateDamageTypes(tags); err != nil {
		return nil, err
	}
	// The speedParams gates (plan-effect-types-round-2.md C2, D16): absent
	// flags mean false, so a burst naming neither reaches nobody; and the ally
	// half's query circle needs a radius the self-only form never authors.
	if !e.TargetsSelf && !e.TargetsAllies {
		return nil, fmt.Errorf("targetsSelf: a retaliate_burst must name somebody: author targetsSelf, targetsAllies, or both (a cast that reaches nobody is a no-op)")
	}
	if e.TargetsAllies && e.Radius <= 0 {
		return nil, fmt.Errorf("radius: must be > 0 when a retaliate_burst targets allies (a query circle with no radius reaches nobody)")
	}
	return &RetaliateBurstParams{
		Fraction:              e.ReflectFraction,
		FractionPerLevel:      e.ReflectFractionPerLevel,
		DurationTicks:         e.ReflectDurationTicks,
		DurationTicksPerLevel: e.ReflectDurationTicksPerLevel,
		Tags:                  tags,
		TargetsSelf:           e.TargetsSelf,
	}, nil
}

// StunParams is the stun payload (plan-cc-and-retaliation.md C3, D6): how long
// the target is held. Like calm and charm there is no strength axis — an entity
// is stunned or it is not — so duration is the whole payload and the only thing
// skill level scales.
//
// ⚑ A stun is NOT a 100 % slow. Movement and aura cadence run on independent
// paths, so a fully-slowed mob stands still and keeps swinging — that is a
// ROOT. The stun suppresses casting too, and both halves are answered by the
// one Buffs.Stunned() read so they cannot expire apart.
type StunParams struct {
	DurationTicks         int `json:"durationTicks"`
	DurationTicksPerLevel int `json:"durationTicksPerLevel"`
}

// TicksAt is the level-scaled hold, floored at 1 — the calm/charm rule: a
// negative perLevel can scale the duration away entirely, and one tick of stun
// is still a cast that did something, where 0 would be a buff entry that
// expires before anything reads it.
func (p *StunParams) TicksAt(level int) int {
	ticks := Scaled(p.DurationTicks, p.DurationTicksPerLevel, level)
	if ticks < 1 {
		ticks = 1
	}
	return ticks
}

// stunParams builds the stun payload on the charmParams rule: a zero-tick stun
// is a cast that applies nothing.
func (e *effectDef) stunParams() (*StunParams, error) {
	if e.StunTicks < 1 {
		return nil, fmt.Errorf("stunTicks: must be >= 1, got %v", e.StunTicks)
	}
	return &StunParams{DurationTicks: e.StunTicks, DurationTicksPerLevel: e.StunTicksPerLevel}, nil
}

// fearParams builds the fear payload on the stunParams rule.
func (e *effectDef) fearParams() (*StunParams, error) {
	if e.FearTicks < 1 {
		return nil, fmt.Errorf("fearTicks: must be >= 1, got %v", e.FearTicks)
	}
	return &StunParams{DurationTicks: e.FearTicks, DurationTicksPerLevel: e.FearTicksPerLevel}, nil
}

// calmParams builds the calm payload. A calm of zero ticks is a cast that
// applies nothing — the same silent no-op every other duration guard here
// rejects. A negative perLevel is legal (calm may shorten as it levels, and
// the apply site floors the effective duration at 1).
func (e *effectDef) calmParams() (*CalmParams, error) {
	if e.CalmTicks < 1 {
		return nil, fmt.Errorf("calmTicks: must be >= 1, got %v", e.CalmTicks)
	}
	return &CalmParams{DurationTicks: e.CalmTicks, DurationTicksPerLevel: e.CalmTicksPerLevel}, nil
}

// charmParams builds the charm payload, the calmParams twin: a zero-tick charm
// would flip a mob's allegiance and hand it straight back, which is worse than
// a no-op — it is a visible one.
func (e *effectDef) charmParams() (*CharmParams, error) {
	if e.CharmTicks < 1 {
		return nil, fmt.Errorf("charmTicks: must be >= 1, got %v", e.CharmTicks)
	}
	return &CharmParams{DurationTicks: e.CharmTicks, DurationTicksPerLevel: e.CharmTicksPerLevel}, nil
}

// tauntParams builds the taunt payload. Margin must be strictly positive — a
// force-to-top that merely equals the current top loses retention's lower-ID
// tiebreak (the chunk-7 handoff: exceed, don't match), so a zero margin is a
// silent no-op and hard-fails like the other no-scaling guards.
func (e *effectDef) tauntParams() (*ThreatParams, error) {
	if e.ThreatMargin <= 0 {
		return nil, fmt.Errorf("threatMargin: must be > 0, got %v", e.ThreatMargin)
	}
	return &ThreatParams{Margin: e.ThreatMargin}, nil
}

func (e *effectDef) statParams(effectType EffectType) (*StatParams, error) {
	name := effectTypeNames[effectType]
	if !validStats[e.Stat] {
		return nil, fmt.Errorf("%s: unknown stat %q", name, e.Stat)
	}
	if effectType != EffectTypeStatMultiplier && !statsOnOthers[e.Stat] {
		return nil, fmt.Errorf("%s: stat %q cannot be granted to others (damageDealt, damageReduction, critChance or threat)", name, e.Stat)
	}
	// A both-zero stat_multiplier does nothing — hard-fail rather than load a
	// do-nothing passive.
	if e.StatBonus == 0 && e.StatBonusPerLevel == 0 {
		return nil, fmt.Errorf("%s: no scaling authored (statBonus and statBonusPerLevel both 0)", name)
	}
	// The instant form requires its authored buff lifetime (the resistParams
	// rule); the allowlist keeps the key off the other two.
	if effectType == EffectTypeInstantStat && e.StatDurationTicks < 1 {
		return nil, fmt.Errorf("statDurationTicks: must be >= 1, got %v", e.StatDurationTicks)
	}
	return &StatParams{
		Name:          e.Stat,
		Bonus:         e.StatBonus,
		BonusPerLevel: e.StatBonusPerLevel,
		TargetsSelf:   e.TargetsSelf,
		DurationTicks: e.StatDurationTicks,
	}, nil
}

// checkStatOnOthersBounds holds stat_aura and instant_stat to their range at
// EVERY level (plan-effect-types-round-2.md D12, L13): the while-active
// bounds (damage taken caps at 2x), and never zero, because a zero buffs
// nothing and the sign is what picks buff or debuff. Per level, the
// checkSlowBounds reason: a slope can walk a legal level 1 out of range.
func checkStatOnOthersBounds(e EffectDef, maxLevel int) error {
	if e.Type != EffectTypeStatAura && e.Type != EffectTypeInstantStat {
		return nil
	}
	for level := 1; level <= maxLevel; level++ {
		if e.Stat.BonusAt(level) == 0 {
			return fmt.Errorf("%s %s: bonus is 0 at level %d", effectTypeNames[e.Type], e.Stat.Name, level)
		}
	}
	return checkWhileActiveBounds(e.Stat, maxLevel, effectTypeNames[e.Type])
}

// whileActiveBounds is the legal range of a stat_multiplier's bonus on an
// ACTIVE AURA, at every level (plan-aura-drawbacks.md §3.1 item 5,
// [PLACEHOLDER] numbers). Movement and pool stop at -0.9, because -1 is a stun
// or a dead pool through the back door; the two reductions stop at -1, so
// damage taken and cost cap at 2x. +1 is the ceiling everywhere (fully
// mitigated, free). damageDealt and critChance are deliberately absent: neither
// has a degenerate value. The PASSIVE form is not bounded here (A8): a passive
// loads any non-zero bonus, as it always has.
var whileActiveBounds = map[string][2]float32{
	StatMovementSpeed:   {-0.9, 1},
	StatMaxHealth:       {-0.9, 1},
	StatDamageReduction: {-1, 1},
	StatCostReduction:   {-1, 1},
}

func checkWhileActiveBounds(p *StatParams, maxLevel int, label string) error {
	bound, ok := whileActiveBounds[p.Name]
	if !ok {
		return nil
	}
	for level := 1; level <= maxLevel; level++ {
		if b := p.BonusAt(level); b < bound[0] || b > bound[1] {
			return fmt.Errorf("%s %s: bonus %v at level %d is outside [%v, %v]",
				label, p.Name, b, level, bound[0], bound[1])
		}
	}
	return nil
}

// checkSlowBounds holds both slow payloads to their legal range at EVERY level
// 1..maxLevel (plan-aura-drawbacks.md C2): the fraction in (0, 1], and on
// instant_slow the lifetime >= 1. Checked per level at load, like the
// while-active bounds, because a perLevel slope can walk a legal level-1 value
// out of range, and the apply site would otherwise clamp it silently.
//
// slow_aura never had a load-time bound (applySlowAura clamps at runtime).
// Nothing shipped comes near it (the plan's L8 census: 0.5 at most), so the
// bound refuses no file; it exists because the player door made a slow of 1
// reachable on a player.
func checkSlowBounds(e EffectDef, maxLevel int) error {
	if e.Type != EffectTypeSlowAura && e.Type != EffectTypeInstantSlow {
		return nil
	}
	maxLevel = max(maxLevel, 1)
	for level := 1; level <= maxLevel; level++ {
		if f := e.Slow.FractionAt(level); f <= 0 || f > 1 {
			return fmt.Errorf("%s: slowFraction %v at level %d is outside (0, 1]", effectTypeNames[e.Type], f, level)
		}
		if e.Type != EffectTypeInstantSlow {
			continue
		}
		if d := Scaled(e.Slow.DurationTicks, e.Slow.DurationTicksPerLevel, level); d < 1 {
			return fmt.Errorf("instant_slow: slowDurationTicks %d at level %d must be >= 1", d, level)
		}
	}
	return nil
}

// validateTags rejects empty and duplicate tag entries (shared by damageTags
// and resistTags).
func validateTags(field string, tags []string) error {
	seen := make(map[string]bool, len(tags))
	for _, tag := range tags {
		if tag == "" {
			return fmt.Errorf("%s: empty tag", field)
		}
		if seen[tag] {
			return fmt.Errorf("%s: duplicate tag %q", field, tag)
		}
		seen[tag] = true
	}
	return nil
}

// validateVariance bounds the per-hit variance band (item 11 Phase 3):
// v >= 1 would allow a zero-or-negative roll.
func validateVariance(v float32) error {
	if v < 0 || v >= 1 {
		return fmt.Errorf("variance: must be in [0, 1), got %v", v)
	}
	return nil
}
