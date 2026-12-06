package sim

import (
	"fmt"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/lang"
	"math"
	"math/rand"
	"net/http"

	"github.com/EngoEngine/ecs"
	"github.com/google/uuid"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/cfg"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model/constant"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model/mob"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model/player"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model/vitals"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/quests"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/sys"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/sys/statuseffects"
)

// TicksPerSecond re-exports the game's tick rate for metric conversion.
const TicksPerSecond = constant.TicksPerSecond

// World is one deterministic fight world: the real ECS systems in their
// real priority order (StatusEffects → Mob → Physics → Update → Skill), a
// real player and one or more real mobs, no net/websocket/scoreboard layer.
type World struct {
	game   *simGame
	Player model.PlayerEntity
	Mob    *mob.Mob // = Mobs[0]; the 1v1 read the chunk-1/2 call sites use
	Mobs   []*mob.Mob
}

// NewWorld builds the world for a scenario. All fight-relevant RNG (the
// mobs' spawn-HP rolls and the SkillSystem's variance/crit rolls) derives
// from seed, so the same (scenario, seed) pair replays the same fight. The
// mobs' own rngs (salt 0 here, since the harness never calls mob.SeedProcess)
// only drive behaviors a fight never reaches (idle wander rolls, kill-unlock
// rolls — no unlocks are declared).
func NewWorld(sc Scenario, seed int64) *World {
	packSize := sc.PackSize
	if packSize < 1 {
		packSize = 1
	}

	rng := rand.New(rand.NewSource(seed))
	// Fixed draw order — reordering these would silently change every result
	// under a given seed: mobSysSeed, skillSeed, then one spawn-HP roll per
	// mob in index order (a pack of 1 replays the chunk-1 sequence exactly).
	mobSysSeed := rng.Int63()
	skillSeed := rng.Int63()
	mobHPs := make([]vitals.VitalSign, packSize)
	for i := range mobHPs {
		mobHPs[i] = vitals.VitalSign(vitals.HP(vitals.RollVariance(sc.Mob.MaxHealth, sc.Mob.MaxHealthVariance, rng)))
	}

	regenTick := sc.RegenTick
	if regenTick <= 0 {
		regenTick = DefaultRegenTick
	}

	registry := soloRegistry{sc.Player.Aura.definition(1, "Harvest")}
	if cd := sc.Player.Cooldown; cd != nil {
		if cd.Def.ID == registry[0].ID {
			panic(fmt.Sprintf("sim: cooldown %q shares skill ID %d with the synthetic aura", cd.Def.Name, cd.Def.ID))
		}
		registry = append(registry, cd.Def)
	}

	g := &simGame{
		entities: make(map[uint64]model.BasicEntity),
		config: &cfg.GameConfig{
			// [PLACEHOLDER] arena size; only the border wall reads it, and a
			// 1v1 at the center never touches the wall.
			Bounds: cfg.Bounds{Width: 60, Height: 40},
			// The value the LIVE game always runs on: every non-test NewMob
			// caller passes g.Config().MobChaseIntoAuraMargin, which
			// core/gameconf.go normalizes to 0.2 for any non-positive conf
			// value. Mirroring the normalizer, not the JSON literal, is what
			// keeps the harness predicting the game it tunes (H1a).
			MobChaseIntoAuraMargin: 0.2,
			PlayerConfig: cfg.PlayerConfig{
				// Out-of-combat regen, gated off during combat so it never
				// moves a fight — the chunk-4 chain runner's recovery knob.
				HealthGainTick: regenTick,
				BaseHealth:     sc.Player.MaxHealth,
				// The zero-value LevelCurve is neutral (f = 1 everywhere,
				// curve.F): the synthetic player is level 1 and stays there
				// (mob XP is 0), and the fixture generator (PlayerAt/MobAt)
				// models f by scaling the explicit numbers instead — the live
				// multiplier must not double-apply on top.
				LevelUpXPBase:         300,
				LevelUpXPGrowthFactor: 1.2,
				// Character-base crit (§4.3 v2) — the real SkillSystem reads
				// it off the player's config exactly like the live game.
				CritChance: sc.Player.CritChance,
			},
		},
		// The synthetic aura rides the start-loadout name player.New looks up
		// (Harvest — né TurnipPull — since the C1 peasant start) — the payload is still the
		// scenario's damage aura, only the lookup name follows the live game.
		registry: registry,
	}

	// The minimal real system set, added exactly like core.NewGameWith —
	// ecs.World orders them by priority (StatusEffects 101 → Mob 20 →
	// Physics 0 → Update -50 → Skill -65).
	p := sys.NewPhysicsSystem()
	g.AddSystem(p)

	wall := phy.NewInvAABB(phy.VEC2F_ZERO, g.config.Bounds.Width, g.config.Bounds.Height)
	wall.Shape().Layer = int(model.LayerBorderCollision)
	p.AddStaticBody(ecs.NewBasic(), wall)

	g.AddSystem(sys.NewMobSystem(g, mobSysSeed, nil, p.Space()))
	g.AddSystem(sys.NewUpdateSystem())

	sk := sys.NewSkillSystem(p.Space(), g)
	sk.SeedRNG(skillSeed)
	g.AddSystem(sk)

	g.AddSystem(statuseffects.NewStatusEffectsSystem())

	// The real player. Its skill registry holds exactly the synthetic aura
	// under the "Harvest" name.
	pl := player.New(g, nopClient{}, "sim-player")
	pl.SetPosition(phy.VEC2F_ZERO)
	// The start loadout is empty since triage item 11 (Harvest is now the
	// Farmer's teaching, not a spawn freebie), so the sim equips its synthetic
	// aura to slot 0 itself — the def the solo registry serves under "Harvest".
	harvest, err := g.Skills().GetByName("Harvest")
	if err != nil {
		panic(err) // the solo registry is built with this def — cannot happen
	}
	pl.SkillComponent().EquipAura(0, harvest, 1)
	pl.SkillComponent().Discover(harvest.ID)
	// Fresh spawns no longer auto-activate the start aura (PO 2026-07-17);
	// the sim's fighting player switches it on explicitly — TTD keeps
	// "nothing active" so an idle player does not fight back.
	if sc.PlayerAuraActive {
		pl.SkillComponent().SetActiveAura(0)
	}
	if cd := sc.Player.Cooldown; cd != nil {
		pl.SkillComponent().EquipCooldown(0, cd.Def, cd.Level)
		pl.SkillComponent().Discover(cd.Def.ID)
	}
	g.AddEntity(pl)

	// The real mobs, from synthetic definitions (one per mob — each def
	// carries that mob's rolled spawn-HP pool and variance 0). EntityType
	// "Wolf" only satisfies the wire-type lookup — nothing in a headless run
	// reads it. The pack spawns on an evenly-spaced ring of radius
	// StartDistance; mob 0 lands at (d, 0), exactly the 1v1 spawn. Mobs still
	// have no mob-vs-mob collision, so the ring mainly synchronizes arrival —
	// they do steer softly apart since round 6, but from a spread ring that
	// changes nothing measurable (the matrix is byte-identical across it).
	// The scenario's role is authored, so an unknown one is a bad scenario, not
	// a default to fall back on — a silent creature here would turn a pinned
	// turret into a mob that never fights back and quietly move every number
	// the harness exists to produce (chunk 2, L9).
	role, ok := mobs.ParseRole(sc.Mob.Role)
	if !ok {
		panic(fmt.Sprintf("sim: mob role %q is not one of %s", sc.Mob.Role, mobs.RoleNames()))
	}

	pack := make([]*mob.Mob, packSize)
	for i := range pack {
		def := &mobs.MobDefinition{
			ID:         mobs.MobID(1000 + i),
			Role:       role,
			Name:       "SimMob",
			EntityType: "Wolf",
			Factors: mobs.Factors{
				BaseMaxHealth:        uint32(mobHPs[i]),
				Speed:                sc.Mob.Speed,
				FleeBelowHealthRatio: sc.Mob.FleeBelowHealthRatio,
				XPFactor:             0, // no XP: the player must not level mid-measurement
			},
			Body:   mobs.Body{Radius: sc.Mob.BodyRadius, AggroRadius: sc.Mob.AggroRadius},
			Skills: []mobs.MobSkill{{Def: sc.Mob.Aura.definition(skills.SkillID(2+i), "SimMobAura"), Level: 1}},
		}
		mb := mob.NewMob(def, g.config.MobChaseIntoAuraMargin, p.Space())
		angle := 2 * math.Pi * float64(i) / float64(packSize)
		mb.SetPosition(phy.Vec2f{
			X: sc.StartDistance * float32(math.Cos(angle)),
			Y: sc.StartDistance * float32(math.Sin(angle)),
		})
		g.AddEntity(mb)
		pack[i] = mb
	}

	return &World{game: g, Player: pl, Mob: pack[0], Mobs: pack}
}

// Step advances the world one fixed tick, at the same dt the live loop uses.
func (w *World) Step() {
	w.pressCooldown()
	w.game.World.Update(constant.StepMillis)
	w.game.tick++
}

// pressCooldown is the sim player's one input: cooldown slot 0, pressed when
// it is ready and a living mob stands within its reach, so no cast is wasted
// into thin air (the live player path consumes a cooldown fired at nothing).
func (w *World) pressCooldown() {
	sc := w.Player.SkillComponent()
	es := sc.CooldownSlots[0]
	if es == nil || sc.SlotCooldownRemaining(0) > 0 || len(sc.PendingCooldowns) > 0 {
		return
	}
	reach := es.EffectiveRadius()
	at := w.Player.Position()
	for _, m := range w.Mobs {
		if m.Health() > 0 && m.Position().DistanceTo(at) <= reach {
			sc.RequestCooldownActivation(0)
			return
		}
	}
}

// simGame is the sim's model.Game: just enough for the systems and entity
// constructors the harness drives. No net layer, no join queue, no loop.
type simGame struct {
	ecs.World
	tick     uint64
	config   *cfg.GameConfig
	registry skills.Registry
	entities map[uint64]model.BasicEntity
}

var _ model.Game = (*simGame)(nil)

func (g *simGame) Ticks() uint64           { return g.tick }
func (g *simGame) Config() *cfg.GameConfig { return g.config }
func (g *simGame) Skills() skills.Registry { return g.registry }
func (g *simGame) Bounds() (float32, float32) {
	return g.config.Bounds.Width, g.config.Bounds.Height
}

// Mobs is unused by the sim's system set (no spawn effect in chunk 1); nil
// keeps an accidental dependency loud.
func (g *simGame) Mobs() mobs.Registry { return nil }

// Quests is nil by design: the sim has no quest content, and a nil-registry
// ledger still counts kills without advancing anything (plan-quests.md C1).
func (g *simGame) Quests() quests.Registry { return nil }

// Handler / Loop belong to the net layer the sim deliberately does not
// stand up (plan §2).
func (g *simGame) Handler(func(*http.Request) bool) http.Handler { panic("sim: no net layer") }
func (g *simGame) Loop()                                         { panic("sim: the runner drives ticks via World.Step") }

func (g *simGame) GetEntity(id uint64) (model.BasicEntity, error) {
	e, ok := g.entities[id]
	if !ok {
		return nil, fmt.Errorf("entity with id %d not found", id)
	}
	return e, nil
}

// AddEntity mirrors core/game.go's routing for the two entity kinds a
// chunk-1 world contains.
func (g *simGame) AddEntity(e model.BasicEntity) {
	g.entities[e.Basic().ID()] = e

	switch v := e.(type) {
	case model.PlayerEntity:
		for _, system := range g.Systems() {
			switch s := system.(type) {
			case *sys.PhysicsSystem:
				s.AddEntity(v)
			case *sys.UpdateSystem:
				s.AddUpdateable(v)
			case *statuseffects.StatusEffectsSystem:
				s.Add(v, v)
			case *sys.SkillSystem:
				s.AddEntity(v)
			}
		}
	case model.MobEntity:
		for _, system := range g.Systems() {
			switch s := system.(type) {
			case *sys.PhysicsSystem:
				s.AddEntity(v)
			case *sys.MobSystem:
				s.AddEntity(v)
			case *statuseffects.StatusEffectsSystem:
				s.Add(v, v)
			case *sys.SkillSystem:
				s.AddEntity(v)
			}
		}
	default:
		panic(fmt.Sprintf("sim: unsupported entity type %T", e))
	}
}

func (g *simGame) RemoveEntity(e ecs.BasicEntity) {
	delete(g.entities, e.ID())
	g.World.RemoveEntity(e)
}

// soloRegistry is a skills.Registry over exactly one definition — the
// synthetic player aura, registered under the name player.New looks up.
// soloRegistry serves the player's skills: the synthetic aura first, then an
// authored cooldown when the scenario carries one.
type soloRegistry []*skills.SkillDefinition

func (r soloRegistry) Get(id skills.SkillID) (*skills.SkillDefinition, error) {
	for _, def := range r {
		if def.ID == id {
			return def, nil
		}
	}
	return nil, fmt.Errorf("skill ID %d not found", id)
}

func (r soloRegistry) GetByName(name string) (*skills.SkillDefinition, error) {
	for _, def := range r {
		if def.Name == name {
			return def, nil
		}
	}
	return nil, fmt.Errorf("skill %q not found", name)
}

func (r soloRegistry) All() []*skills.SkillDefinition {
	return r
}

// nopClient satisfies model.Client for the headless player: no queued
// messages, sends vanish.
type nopClient struct{}

func (nopClient) NextInput() *model.PlayerInput               { return nil }
func (nopClient) NextJoin() *model.Join                       { return nil }
func (nopClient) NextCheat() *model.Cheat                     { return nil }
func (nopClient) NextChatMessage() *model.ChatMessage         { return nil }
func (nopClient) NextEquip() *model.EquipSkill                { return nil }
func (nopClient) NextSpendSkillPoint() *model.SpendSkillPoint { return nil }
func (nopClient) NextRespawn() *model.Respawn                 { return nil }
func (nopClient) NextInteract() *model.Interact               { return nil }
func (nopClient) NextAbandonQuest() *model.AbandonQuest       { return nil }
func (nopClient) NextRespec() *model.Respec                   { return nil }
func (nopClient) NextUseUtility() *model.UseUtility           { return nil }
func (nopClient) NextStartFlight() *model.StartFlight         { return nil }
func (nopClient) SendMessage([]byte) error                    { return nil }
func (nopClient) SendUnlock(uint64, lang.Message) error       { return nil }
func (nopClient) SendJournal(lang.Message) error              { return nil }
func (nopClient) Close()                                      {}
func (nopClient) UUID() uuid.UUID                             { return uuid.Nil }

func (nopClient) NextSelectAppearance() *model.SelectAppearance { return nil }
