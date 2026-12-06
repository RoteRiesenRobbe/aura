// Package sim is the balancing / what-if explorer (docs/archive/plan-sim-harness.md):
// it builds a minimal deterministic world, drives the REAL ECS systems
// headlessly (no re-modeled combat math), and reports outcome metrics as
// distributions over N seeded runs. Chunk 1: explicit-input 1v1 TTK / TTD.
package sim

import (
	"fmt"
	"slices"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// AuraSpec is one synthetic damage aura, given as explicit numbers — the
// "these numbers" half of the tool's number→outcome question. It maps onto a
// real skills.SkillDefinition carrying a damage_aura effect, a dot_aura
// effect, or both.
type AuraSpec struct {
	DamageHP     float32 `json:"damageHP"`     // absolute HP per hit (pre-roll center)
	TickInterval int     `json:"tickInterval"` // game ticks between hits (min 1)
	Radius       float32 `json:"radius"`       // aura reach in world units
	Variance     float32 `json:"variance"`     // per-hit ± band, 0 = static
	CritChance   float32 `json:"critChance"`   // per-hit crit roll, 0 = never
	CritFactor   float32 `json:"critFactor"`   // crit damage multiplier (pair with CritChance)
	MaxTargets   int     `json:"maxTargets"`   // nearest-N cap; 0 = uncapped (the chunk-3 matrix axis)

	// DotTicks > 0 adds a dot_aura payload (C8 full-roster presets): each
	// application deals DotHP per event, DotTicks events, one every
	// DotTickInterval game ticks — running on the TARGET independent of the
	// aura (the tail keeps ticking after leaving range). TickInterval stays
	// the application cadence; dots carry no crit (DotParams has none).
	//
	// DotHP defaults to DamageHP, the long-standing dot-only shorthand every
	// roster preset uses. Setting BOTH to non-zero gives the aura a direct hit
	// AND a dot from one application — WarlordCleave's sweep+bleed, the
	// GiantSpider's bite+venom — and the spec then maps onto TWO effects.
	//
	// The two payloads may run at different cadences and target counts, as
	// authored content does; DotApplyInterval and DotMaxTargets default to the
	// direct hit's TickInterval / MaxTargets when unset. They may NOT differ in
	// radius: the live entity owns one aura sensor sized to the max radius
	// across effects, and selection filters by that sensor.
	DotHP    float32 `json:"dotHP,omitempty"`
	DotTicks int     `json:"dotTicks,omitempty"`
	// DotTickInterval is the dot's own event cadence once applied — and thus
	// its SUSTAINED rate, since a refresh extends the duration without
	// resetting the acting accumulator (skills.Buffs.ApplyDot).
	DotTickInterval int `json:"dotTickInterval,omitempty"`
	// DotApplyInterval is how often the aura re-applies the dot; 0 = the
	// direct hit's TickInterval. It governs the dot's UPTIME, not its rate.
	DotApplyInterval int `json:"dotApplyInterval,omitempty"`
	// DotMaxTargets caps the dot's nearest-N selection; 0 = MaxTargets.
	DotMaxTargets int `json:"dotMaxTargets,omitempty"`

	// CostFractionOfMax is what one application of the DIRECT payload costs its
	// caster, as a share of their max HP (plan-numbers-rewrite D15). Without
	// it the battery would be blind to the pass's main change: player costs
	// reduce effective throughput, so TTK/TTD would read unchanged while the
	// real game got slower (L8) — and D3 makes "the pacing band held" the
	// acceptance claim.
	//
	// The real cost path runs: the sim player is a real *player, so it is a
	// costPayer, and the never-kill clamp applies exactly as in the live game.
	// A dot-only spec prices the dot instead (there is no direct effect to
	// carry it).
	CostFractionOfMax float32 `json:"costFractionOfMax,omitempty"`
	// DotCostFractionOfMax prices the dot payload separately on a spec that
	// carries both; 0 = the dot is free, the D5 "sum of the effects' costs"
	// rule with one term authored.
	DotCostFractionOfMax float32 `json:"dotCostFractionOfMax,omitempty"`

	// SelfModifier is the aura's while-active self modifier
	// (plan-aura-drawbacks.md D6): stat name to bonus, folded onto the
	// synthetic definition as stat_multiplier effects, so the caster's real
	// SkillComponent folds it while the aura is on, exactly as the live game
	// does. A negative bonus is a drawback. ⚑ The loader's active-aura bounds
	// are NOT applied here: the sim is a what-if tool and may price a value
	// content could not author.
	SelfModifier map[string]float32 `json:"selfModifier,omitempty"`
}

// Validate reports an unknown SelfModifier stat name, which would otherwise
// fold into nothing.
func (a AuraSpec) Validate() error {
	for name := range a.SelfModifier {
		if !skills.ValidStat(name) {
			return fmt.Errorf("selfModifier: unknown stat %q", name)
		}
	}
	return nil
}

// HasDirect reports whether the spec carries a direct-hit payload. A dot-only
// spec (the shorthand) leaves DamageHP as the DOT's per-event HP, so a direct
// hit only exists once DotHP names the dot payload separately.
func (a AuraSpec) HasDirect() bool {
	return a.DamageHP > 0 && (a.DotTicks <= 0 || a.DotHP > 0)
}

// DotPayloadHP is the dot's per-event HP: DotHP when named, else the
// dot-only shorthand where DamageHP IS the dot.
func (a AuraSpec) DotPayloadHP() float32 {
	if a.DotHP > 0 {
		return a.DotHP
	}
	return a.DamageHP
}

// DotApplyCadence is the dot effect's application interval, defaulting to the
// aura's own TickInterval.
func (a AuraSpec) DotApplyCadence() int {
	if a.DotApplyInterval > 0 {
		return a.DotApplyInterval
	}
	return a.TickInterval
}

// DotTargetCap is the dot's nearest-N cap, defaulting to the aura's own.
func (a AuraSpec) DotTargetCap() int {
	if a.DotMaxTargets > 0 {
		return a.DotMaxTargets
	}
	return a.MaxTargets
}

// definition builds the real skill definition the ECS runs. Direct
// construction mirrors what the JSON loader would produce for the same
// numbers (Selector zero value = nearest, nil tags = untagged damage).
func (a AuraSpec) definition(id skills.SkillID, name string) *skills.SkillDefinition {
	interval := a.TickInterval
	if interval < 1 {
		interval = 1
	}
	// Both payloads share the aura's RADIUS: the live entity sizes ONE sensor
	// to the max radius across effects (skills.EquippedSkill.EffectiveRadius)
	// and target selection filters by that sensor, not per effect — so
	// divergent radii are not modellable, and the harness rejects them in
	// authored content (auraSpecOf). Cadence and target count may differ.
	base := skills.EffectDef{
		Radius:         a.Radius,
		TickInterval:   interval,
		TargetsEnemies: true,
		MaxTargets:     a.MaxTargets,
	}

	var effects []skills.EffectDef
	if a.HasDirect() || a.DotTicks <= 0 {
		direct := base
		direct.Type = skills.EffectTypeDamageAura
		direct.CostFractionOfMax = a.CostFractionOfMax
		direct.Damage = &skills.DamageParams{
			HP:         a.DamageHP,
			Variance:   a.Variance,
			CritChance: a.CritChance,
			CritFactor: a.CritFactor,
		}
		effects = append(effects, direct)
	}
	if a.DotTicks > 0 {
		dotInterval := a.DotTickInterval
		if dotInterval < 1 {
			dotInterval = 1
		}
		applyInterval := a.DotApplyCadence()
		if applyInterval < 1 {
			applyInterval = 1
		}
		dot := base
		dot.Type = skills.EffectTypeDotAura
		dot.TickInterval = applyInterval
		dot.MaxTargets = a.DotTargetCap()
		// A dot-only spec has no direct effect to carry the cost, so the
		// single authored value prices the one payload that exists.
		dot.CostFractionOfMax = a.DotCostFractionOfMax
		if !a.HasDirect() && a.DotTicks > 0 {
			dot.CostFractionOfMax = a.CostFractionOfMax
		}
		dot.Dot = &skills.DotParams{
			HP:        a.DotPayloadHP(),
			Variance:  a.Variance,
			TickCount: a.DotTicks,
			Interval:  dotInterval,
		}
		effects = append(effects, dot)
	}

	if err := a.Validate(); err != nil {
		panic(err) // callers validate first (the explorer's runRequest); a CLI typo stops here
	}
	// Sorted, so the effect order (and so the fold's float summation order)
	// is the same every run.
	stats := make([]string, 0, len(a.SelfModifier))
	for name := range a.SelfModifier {
		stats = append(stats, name)
	}
	slices.Sort(stats)
	for _, name := range stats {
		effects = append(effects, skills.EffectDef{
			Type: skills.EffectTypeStatMultiplier,
			Stat: &skills.StatParams{Name: name, Bonus: a.SelfModifier[name]},
		})
	}

	return &skills.SkillDefinition{
		ID:       id,
		Name:     name,
		Category: skills.SkillCategoryActiveAura,
		MaxLevel: 1,
		Effects:  effects,
	}
}

// PlayerSpec is the synthetic player build: an absolute HP pool plus one
// damage aura. Regen is the real combat-gated player regen and never fires
// mid-fight, so it is not a chunk-1 knob (the chain runner in chunk 4 models
// recovery explicitly).
type PlayerSpec struct {
	MaxHealth int      `json:"maxHealth"`
	Aura      AuraSpec `json:"aura"`
	// CritChance is the character-base crit chance (§4.3 v2, PO 2026-07-20):
	// a flat per-hit chance on every direct hit, additive with the aura's
	// authored chance, rolling at the default ×2 factor when the aura has no
	// authored factor. 0 = none — the sim stays explicit-input; scenarios
	// mirroring the live game set the conf value (0.05).
	CritChance float32 `json:"critChance,omitempty"`
	// Cooldown is one authored cooldown in slot 0, nil = none. The sim presses
	// it the moment it is ready and a mob stands in its reach, the best a
	// player can do with it (plan-vertical-slice.md VS4: the heir's gifts).
	Cooldown *CooldownSpec `json:"cooldown,omitempty"`
}

// CooldownSpec is a real authored cooldown at a level. Unlike AuraSpec it is
// not synthetic: Def runs through the SkillSystem as loaded, so any cooldown
// effect the game fires (instant damage, instant dot) is measured as played.
// Name and Level are what the report shows.
type CooldownSpec struct {
	Name  string                  `json:"name"`
	Level int                     `json:"level"`
	Def   *skills.SkillDefinition `json:"-"`
}

// MobSpec is the synthetic mob: pool, movement/acquisition geometry and one
// damage aura. The spawn-HP variance is rolled by the RUN's seeded rng (not
// the mob's own entity-ID-seeded rng) so distributions are reproducible
// under a fixed base seed.
type MobSpec struct {
	MaxHealth         float32 `json:"maxHealth"`
	MaxHealthVariance float32 `json:"maxHealthVariance"` // spawn roll band, 0 = exact
	// Role is the authored actor role (mobs.Role): "" = creature, "structure"
	// = the aura is always on. ⚑ It must be stated, never inferred from Speed
	// (plan-entity-model.md chunk 2, landmine L9): this harness is where TTK,
	// kills/hour and the XP bands come from, so a mob that quietly stops
	// fighting back moves the level curve rather than failing a test.
	Role                 string   `json:"role"`
	Speed                float32  `json:"speed"` // chase speed factor, 0 = stationary
	BodyRadius           float32  `json:"bodyRadius"`
	AggroRadius          float32  `json:"aggroRadius"`
	FleeBelowHealthRatio float32  `json:"fleeBelowHealthRatio"` // 0 = never flees
	Aura                 AuraSpec `json:"aura"`
}

// Outcome is how a fight ended.
type Outcome string

const (
	OutcomeMobDied    Outcome = "mob_died"
	OutcomePlayerDied Outcome = "player_died"
	OutcomeTimeout    Outcome = "timeout"
)

// Scenario is one fight arrangement: explicit combatants, their starting
// distance, and which ending is the measured metric. TTK and TTD are the two
// chunk-1 instances; Pack is the chunk-3 one.
type Scenario struct {
	Name             string     `json:"name"`
	Player           PlayerSpec `json:"player"`
	Mob              MobSpec    `json:"mob"`
	PlayerAuraActive bool       `json:"playerAuraActive"` // false = idle player (TTD)
	StartDistance    float32    `json:"startDistance"`    // player at origin, mobs on a ring of radius d (mob 0 at (d, 0))
	MaxTicks         int        `json:"maxTicks"`         // timeout guard
	Primary          Outcome    `json:"primary"`          // the metric-defining ending
	// PackSize is the number of identical mobs (0/1 = single); OutcomeMobDied
	// then means the WHOLE pack died.
	PackSize int `json:"packSize,omitempty"`
	// RegenTick is the player's out-of-combat regen as a fraction of max HP
	// per tick; 0 = the game default. Combat-gated, so it never moves a
	// fight — it is the chunk-4 recovery knob.
	RegenTick float32 `json:"regenTick,omitempty"`
}

// DefaultRegenTick mirrors conf.default.json's healthGainTick — FINAL per the
// C8 regen settlement (PO 2026-07-19): base regen stays ~1%/s so recovery
// skills/campfires remain meaningful accelerators (self-heal L1 ≈ +42% pace).
const DefaultRegenTick = 0.00033

// DefaultMaxTicks caps a fight at 120 simulated seconds [PLACEHOLDER] —
// far above the GDD working targets (TTK ~8 s, TTD ~20-25 s), so a timeout
// reads as "these numbers do not resolve", itself a finding.
const DefaultMaxTicks = 120 * TicksPerSecond

// TTK is the "player kills a mob" scenario: both auras run; the metric is
// the mob's death. A player death instead is reported, not measured.
func TTK(p PlayerSpec, m MobSpec, startDistance float32) Scenario {
	return Scenario{
		Name:             "TTK",
		Player:           p,
		Mob:              m,
		PlayerAuraActive: true,
		StartDistance:    startDistance,
		MaxTicks:         DefaultMaxTicks,
		Primary:          OutcomeMobDied,
	}
}

// TTD is the "idle player is killed" scenario: the player's aura is off
// (ActiveAuraSlot -1), the player never fights back; the metric is the
// player's death.
func TTD(p PlayerSpec, m MobSpec, startDistance float32) Scenario {
	return Scenario{
		Name:             "TTD",
		Player:           p,
		Mob:              m,
		PlayerAuraActive: false,
		StartDistance:    startDistance,
		MaxTicks:         DefaultMaxTicks,
		Primary:          OutcomePlayerDied,
	}
}

// Pack is the "player clears a homogeneous pack" scenario: packSize copies
// of one mob on a ring at startDistance, player at origin fighting back; the
// metric is the whole pack's death. Reproducibility keeps the chunk-1/2
// contract: mobs must aggro (startDistance ≤ AggroRadius) or be structures —
// idle wander draws from the mobs' own entity-ID-seeded rngs.
func Pack(p PlayerSpec, m MobSpec, packSize int, startDistance float32) Scenario {
	return Scenario{
		Name:             "PACK",
		Player:           p,
		Mob:              m,
		PlayerAuraActive: true,
		StartDistance:    startDistance,
		MaxTicks:         DefaultMaxTicks,
		Primary:          OutcomeMobDied,
		PackSize:         packSize,
	}
}
