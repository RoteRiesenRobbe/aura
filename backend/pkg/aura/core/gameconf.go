package core

import (
	"math"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/appearance"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/ascension"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/cfg"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/mapfog"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model/constant"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model/player"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/quests"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/world"
)

type Configuration func(g *cfg.GameConfig) error

func Config(conf *cfg.Config) Configuration {
	return func(g *cfg.GameConfig) error {
		g.TotalDayCycleSeconds = conf.Game.TotalDayCycleSeconds
		g.DayTimeSeconds = conf.Game.DayTimeSeconds
		g.MobChaseIntoAuraMargin = conf.Game.MobChaseIntoAuraMargin
		g.MobWakeMargin = conf.Game.Mob.WakeMargin
		g.MobSleepMargin = conf.Game.Mob.SleepMargin

		// D7's respawn grace (plan-playtest-round-2.md RT3). [PLACEHOLDER] 5 s.
		graceSeconds := conf.Game.Mob.RespawnGraceSeconds
		if graceSeconds <= 0 {
			graceSeconds = 5
		}
		g.MobRespawnGraceTicks = int(math.Round(float64(graceSeconds) * constant.TicksPerSecond))

		g.PlayerConfig.HealthGainTick = conf.Game.Player.HealthGainTick
		g.PlayerConfig.WalkingSpeedPerTick = conf.Game.Player.WalkingSpeedPerTick
		g.PlayerConfig.FlightSpeedFactor = conf.Game.Player.FlightSpeedFactor
		g.PlayerConfig.BaseHealth = conf.Game.Player.BaseHealth
		g.PlayerConfig.LevelCurve = conf.LevelCurve()
		g.PlayerConfig.LevelUpXPBase = conf.Game.Player.LevelUpXPBase
		g.PlayerConfig.LevelUpXPGrowthFactor = conf.Game.Player.LevelUpXPGrowthFactor
		g.PlayerConfig.SkillPointsPerLevel = conf.Game.Player.SkillPointsPerLevel
		g.PlayerConfig.CritChance = conf.Game.Player.CritChance
		g.PlayerConfig.DeathXPLoss = conf.Game.Player.DeathXPLoss

		// Copied raw: CombatConfig's accessors normalize the zero value, so
		// defaulting here as well would be the same knob enforced two ways.
		g.CombatConfig.DefaultCritFactor = conf.Game.Combat.DefaultCritFactor
		g.CombatConfig.HealerThreatFactor = conf.Game.Combat.HealerThreatFactor
		g.CombatConfig.PresenceRadius = conf.Game.Combat.PresenceRadius
		if g.PlayerConfig.SkillPointsPerLevel <= 0 {
			g.PlayerConfig.SkillPointsPerLevel = 1
		}
		// No LevelCurve defaulting here: cfg.ReadConfig is the single default
		// point, so the player curve can never diverge from the mob registry's
		// tier+baseline derivation (both read the same conf values). A zero
		// curve (hand-built configs in tests/sim) is neutral by curve.F.
		if g.PlayerConfig.BaseHealth <= 0 {
			g.PlayerConfig.BaseHealth = 100 // [PLACEHOLDER] item 11 Phase 1
		}
		// Defaulting must be TOTAL (§35 C1 L1): the environment confs omit the
		// whole player block by design, so an absent key is the normal case,
		// not an authoring mistake. Values restate conf.default.json exactly.
		if g.PlayerConfig.HealthGainTick <= 0 {
			g.PlayerConfig.HealthGainTick = 0.00033 // ≈1%/s, regen lock Session ③ FINAL
		}
		if g.PlayerConfig.WalkingSpeedPerTick <= 0 {
			g.PlayerConfig.WalkingSpeedPerTick = 0.05
		}
		if g.PlayerConfig.FlightSpeedFactor <= 0 {
			// ≈2.8× walk (D8) — cut from 4× by the PO's first in-air pass
			// 2026-08-05 ("too fast"). [PLACEHOLDER]
			g.PlayerConfig.FlightSpeedFactor = 2.8
		}
		if g.PlayerConfig.LevelUpXPBase == 0 {
			g.PlayerConfig.LevelUpXPBase = 300
		}
		if g.PlayerConfig.LevelUpXPGrowthFactor <= 1.0 {
			g.PlayerConfig.LevelUpXPGrowthFactor = 1.2
		}
		if g.MobChaseIntoAuraMargin <= 0 {
			g.MobChaseIntoAuraMargin = 0.2
		}
		// Dormancy's wake volume (plan-world-scale.md D6). Defaulted here for
		// the same total-defaulting reason as everything above: the environment
		// confs omit the whole mob block by design.
		//
		// ⚑ The wake floor is player.FlightViewportScale, NOT 1. L8's original
		// containment argument reasoned about Zoom.ts's fixed ground field of
		// view and concluded the widest obtainable view sits inside the 20 × 12
		// AOI — but a FLYING player's server-side AOI is itself scaled, so the
		// thing the wake volume has to contain is bigger than the ground AOI.
		// Flight is the binding case, and it is a [PLACEHOLDER] that has already
		// been retuned twice (2.5 → 1.75 → 1.2).
		if g.MobWakeMargin <= player.FlightViewportScale {
			g.MobWakeMargin = 1.7
		}
		// Hysteresis is a band, not an inversion. ⚑ The SLEEP margin is what
		// sets the steady-state awake population — a woken mob does not sleep
		// again until it leaves THIS box — so it, not wakeMargin, is the
		// perf knob (measured 2026-08-30: 2.2 → 1.9 is −26 % awake and −17 %
		// tick across 10…150 players). The band it leaves is what a player must
		// walk to toggle a mob; 0.2 ≈ 2 u ≈ 1.3 s on foot, and thrash is cheap
		// since phy.SleepShape made the transition O(1).
		// Absent → the built-in default, which is what both conf.default.json
		// files restate. ⚑ It must be a LITERAL, not wakeMargin + the band:
		// float32(1.7) + 0.2 is 1.9000001, not the authored 1.9, and
		// TestTrackedConfs_ResolveToIdenticalGameTuning compares the resolved
		// tuning bit-for-bit — the same trap healthGainTick documents above.
		if g.MobSleepMargin == 0 {
			g.MobSleepMargin = 1.9
		}
		// Hysteresis is a band, not an inversion: an authored value at or below
		// the wake margin is repaired to a band above it.
		if g.MobSleepMargin <= g.MobWakeMargin {
			g.MobSleepMargin = g.MobWakeMargin + 0.2
		}

		return nil
	}
}

func Registries(m mobs.Registry) Configuration {
	return func(g *cfg.GameConfig) error {
		g.MobRegistry = m
		return nil
	}
}

func SkillRegistry(r skills.Registry) Configuration {
	return func(g *cfg.GameConfig) error {
		g.SkillRegistry = r
		return nil
	}
}

func MilestoneUnlocks(unlocks []skills.MilestoneUnlock) Configuration {
	return func(g *cfg.GameConfig) error {
		g.MilestoneUnlocks = unlocks
		return nil
	}
}

// AscensionCatalog installs the ascension reward catalog (plan-ascension.md C1).
func AscensionCatalog(c ascension.Catalog) Configuration {
	return func(g *cfg.GameConfig) error {
		g.AscensionCatalog = c
		return nil
	}
}

// Appearance installs the look catalog (plan-appearance.md C3).
func Appearance(c appearance.Catalog) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Appearance = c
		return nil
	}
}

func Recipes(r skills.RecipeRegistry) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Recipes = r
		return nil
	}
}

func QuestRegistry(r quests.Registry) Configuration {
	return func(g *cfg.GameConfig) error {
		g.QuestRegistry = r
		return nil
	}
}

func Tokens(t []string) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Tokens = t
		return nil
	}
}

// Bounds installs the PRIMARY zone's rectangle — what rides the wire as
// Welcome.map_width/map_height and what randomSpawnPosition falls back to. It
// is NOT the extent of the loaded world when several zones are placed; see
// Walls, and cfg.GameConfig.Bounds for why a union would be wrong.
func Bounds(width, height float32) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Bounds = cfg.Bounds{Width: width, Height: height}
		return nil
	}
}

// Walls installs one border rectangle per loaded zone. Separate from Bounds for
// the same reason Spawns is separate from the zone: the game takes resolved
// geometry, and by this point world.Place has already applied every Origin and
// proven the rectangles cannot reach each other (plan-underworld.md U1).
//
// ⚑ Absent or empty falls back to a single wall around Bounds, which is what
// every test that builds a game without a zone relies on.
func Walls(walls []cfg.PlacedBounds) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Walls = walls
		return nil
	}
}

func ZoneName(name string) Configuration {
	return func(g *cfg.GameConfig) error {
		g.ZoneName = name
		return nil
	}
}

// ZoneNames installs every loaded zone's stem, primary first, for the client to
// know which of the zone files it already bundles are real this boot
// (plan-underworld.md U2).
func ZoneNames(names []string) Configuration {
	return func(g *cfg.GameConfig) error {
		g.ZoneNames = names
		return nil
	}
}

func Spawns(spawns []world.Spawn) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Spawns = spawns
		return nil
	}
}

// ZoneAnchors installs the named-anchor lookup an anchor-mode travel_to row
// delivers to (plan-underworld.md U3). Resolved content, the Spawns precedent.
func ZoneAnchors(anchors map[string]world.Point) Configuration {
	return func(g *cfg.GameConfig) error {
		g.ZoneAnchors = anchors
		return nil
	}
}

// AreaEffects installs the effect-bearing shapes an area effect acts through
// (plan-area-effects.md E2). Resolved, PLACED content — the Spawns precedent,
// and the ordering matters: these carry world coordinates, so they must be
// collected after world.Place.
func AreaEffects(areas []world.PlacedAreaEffect) Configuration {
	return func(g *cfg.GameConfig) error {
		g.AreaEffects = areas
		return nil
	}
}

// ExitAreas installs the touch exits the PassageSystem moves players through
// (plan-passages.md P4), in world coordinates.
func ExitAreas(areas []world.ExitArea) Configuration {
	return func(g *cfg.GameConfig) error {
		g.ExitAreas = areas
		return nil
	}
}

// Regions installs the places a reach objective tests arrival against
// (plan-region-identity.md R2). PLACED content: collect after world.Place.
func Regions(regions map[string][]world.PlacedRegion) Configuration {
	return func(g *cfg.GameConfig) error {
		g.Regions = regions
		return nil
	}
}

// PathCorridors installs the blocking paths' collision shapes. Separate from
// the zone itself for the same reason Spawns is: the game takes resolved
// content, not a file.
func PathCorridors(corridors []world.Corridor) Configuration {
	return func(g *cfg.GameConfig) error {
		g.PathCorridors = corridors
		return nil
	}
}

// zoneNamesOrPrimary is the zone-stem list that rides the Welcome: the loaded
// set when there is one, else just the primary. Never empty, because a client
// that receives no stems at all would render no terrain and blame itself.
func zoneNamesOrPrimary(gc *cfg.GameConfig) []string {
	if len(gc.ZoneNames) > 0 {
		return gc.ZoneNames
	}
	if gc.ZoneName == "" {
		return nil
	}
	return []string{gc.ZoneName}
}

// MapFogDark installs the darkness mask the map reveal obeys
// (plan-map-fog-darkness.md C1). PLACED content: bake after world.Place.
func MapFogDark(mask *mapfog.DarkMask) Configuration {
	return func(g *cfg.GameConfig) error {
		g.MapFogDark = mask
		return nil
	}
}
