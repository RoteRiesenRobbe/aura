package cfg

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/curve"
)

type Server struct {
	Port        int    `json:"port"`
	TlsHost     string `json:"tlsHost"`
	FrontendDir string `json:"frontendDir"`

	// AllowedOrigins is the browser-origin allowlist guarding both the WebSocket
	// handshake and the credentialed /api endpoints (backlog §43).
	//
	// ⚑ Usually EMPTY, and that is correct: a TLS deployment derives
	// https://<tlsHost> automatically and -dev allows loopback on any port, so
	// this exists for the case neither covers — a second front-end host, or a
	// staging origin. Origins are not secrets, so conf.json is the right home
	// (unlike AURA_DB_URL and AURA_JWT_KEY, which are not).
	AllowedOrigins []string `json:"allowedOrigins"`

	// BugReportsPath is the file the server copy of bug reports appends to
	// (plan-bug-report.md D12). Relative paths resolve against the working
	// directory. Required: aurad refuses to boot without it.
	//
	// ⚑ LIVE: /var/lib/state/bug-reports.jsonl. The unit runs with
	// DynamicUser=yes, so its StateDirectory is the only durable place it may
	// write, and /opt/aurad/ is rsynced with --delete on every deploy.
	BugReportsPath string `json:"bugReportsPath"`
}

type Config struct {
	Server Server `json:"server"`
	Game   struct {
		// StartZone names the PRIMARY zone by file stem (e.g. "world" for
		// world.json) — the one a fresh character spawns in, whose bounds ride
		// the wire as map_width/map_height, and which names the world on the
		// Welcome (plan-underworld.md U1/L13).
		//
		// ⭐ IT DOES NOT SELECT WHAT LOADS. Every .json in api/zones/ loads,
		// always; the directory is the zone list. This is the one thing about
		// the set that the files cannot say themselves, which is why it is the
		// only zone key left in the conf. The -start-zone flag overrides it.
		//
		// Empty is legal only when the directory holds exactly one zone.
		StartZone              string  `json:"startZone"`
		TotalDayCycleSeconds   uint64  `json:"totalDayCycleSeconds"`
		DayTimeSeconds         uint64  `json:"dayTimeSeconds"`
		MobChaseIntoAuraMargin float32 `json:"mobChaseIntoAuraMargin"`
		Player                 struct {
			// constant for out-of-combat health regen
			HealthGainTick float32 `json:"healthGainTick"`

			//
			WalkingSpeedPerTick float32 `json:"walkingSpeedPerTick"`
			// FlightSpeedFactor multiplies WalkingSpeedPerTick for
			// campfire-to-campfire flight (plan-flight-paths.md D8) — a
			// factor rather than an absolute so a walk-speed retune moves
			// flight with it. [PLACEHOLDER 4]
			FlightSpeedFactor float32 `json:"flightSpeedFactor"`
			BaseHealth        int     `json:"baseHealth"`
			// LevelGrowth + MaxLevel define f(character level) =
			// levelGrowth^(L-1) — the number-inflation curve (GDD §5,
			// [WORKING LOCK 2026-07-16]: 1.12 × 30). Replaced the linear
			// maxHealthLevelGainFraction in C0.
			LevelGrowth           float64 `json:"levelGrowth"`
			MaxLevel              int     `json:"maxLevel"`
			LevelUpXPBase         uint32  `json:"levelUpXPBase"`
			LevelUpXPGrowthFactor float32 `json:"levelUpXPGrowthFactor"`

			// KillXP prices one mob death for one participant, anchored to
			// THAT participant's level (plan-xp-formula.md). It sits in the
			// player block beside the level-up requirement it is calibrated
			// against — killXP.growth == levelUpXPGrowthFactor is what makes
			// kills-per-level flat across the span.
			//
			// ⚑ An absent block is not an absent economy: curve.DefaultKillXP
			// is the source of truth and mob.SetKillXP normalizes back to it,
			// so a conf predating this (the live server's, §35) keeps paying.
			// [PLACEHOLDER — C2 calibrates]
			KillXP              curve.KillXP `json:"killXP"`
			SkillPointsPerLevel int          `json:"skillPointsPerLevel"`
			// CritChance is the flat base crit chance every player character
			// has (§4.3 v2, PO 2026-07-20) [PLACEHOLDER 0.05]; skill-authored
			// chance and the critChance passive stat add on top.
			CritChance float32 `json:"critChance"`

			// DeathXPLoss turns on the death penalty that drops the XP
			// gathered inside the current level (never a level). Absent →
			// false: OFF by PO ruling 2026-12-05, the loss on death is the
			// respawn at another place.
			DeathXPLoss bool `json:"deathXPLoss"`

			// MaxAliveCharacters is how many characters an account may have
			// alive at once — the character-select slot count (8a chunk 1c).
			// [PLACEHOLDER 3]
			//
			// ⚑ An APPLICATION concern by design: nothing in the schema bounds
			// slot_index, because the cap is a config knob while the database
			// invariant is only "at most one alive character per slot".
			// ⚑ RAISING it is safe; LOWERING it strands anyone sitting in a slot
			// the UI no longer renders (plan-accounts-frontend.md §9 item 2).
			MaxAliveCharacters int `json:"maxAliveCharacters"`
		} `json:"player"`

		// Mob mirrors the player block's vocabulary for stats both entity kinds
		// have (backlog §27.2.3). Same names, same units, different block — so
		// unifying them later is a rename, not a redesign (§31).
		Mob struct {
			// HealthGainTick is out-of-combat regen as a fraction of the mob's
			// max pool per tick — the SAME unit as player.healthGainTick.
			// Absent → the built-in default (full pool in 5 s). [PLACEHOLDER]
			HealthGainTick float32 `json:"healthGainTick"`
			// WalkingSpeedPerTick is the base movement step in world units per
			// tick, multiplied by each mob's factors.speed — the SAME unit as
			// player.walkingSpeedPerTick, deliberately NOT the same value
			// (0.055 vs 0.05; every authored factors.speed is tuned against
			// it). Absent → the built-in default. [PLACEHOLDER]
			WalkingSpeedPerTick float32 `json:"walkingSpeedPerTick"`
			// WakeMargin / SleepMargin size mob dormancy's wake volume as
			// multiples of the AOI box (plan-world-scale.md D6) — see
			// cfg.GameConfig for the full note. Absent → the built-in
			// defaults. [PLACEHOLDER]
			WakeMargin  float32 `json:"wakeMargin"`
			SleepMargin float32 `json:"sleepMargin"`
			// DamageFactor / HealthFactor are version B's hidden difficulty
			// (plan-playtest-versions.md D2): they multiply a hostile world
			// mob's outgoing damage and its pool. Absent → 1, which is version
			// A; only the live devops/conf.json ever authors them. [PLACEHOLDER]
			DamageFactor float32 `json:"damageFactor"`
			HealthFactor float32 `json:"healthFactor"`
			// CrowdPerAttacker / CrowdCap are version B's crowd resistance
			// (plan-playtest-versions.md D8): a hostile mob takes less damage
			// for each extra player on its threat table, step per player up to
			// the cap (clamped to 0.9 at mob.SetCrowd). Absent → 0, which is
			// version A (off). [PLACEHOLDER]
			CrowdPerAttacker float32 `json:"crowdPerAttacker"`
			CrowdCap         float32 `json:"crowdCap"`
			// RespawnGraceSeconds is how long a freshly respawned mob ignores
			// players unless hit (plan-playtest-round-2.md D7, F28). Absent or
			// ≤ 0 → the built-in 5 s. [PLACEHOLDER]
			RespawnGraceSeconds float32 `json:"respawnGraceSeconds"`
		} `json:"mob"`

		// Combat holds factors that apply to every acting entity (player, mob,
		// summon) rather than to one kind — see cfg.CombatConfig.
		Combat struct {
			DefaultCritFactor  float32 `json:"defaultCritFactor"`
			HealerThreatFactor float32 `json:"healerThreatFactor"`
			PresenceRadius     float32 `json:"presenceRadius"`
		} `json:"combat"`
	} `json:"game"`
}

// LevelCurve builds f(character level) from the conf pair. THE single
// construction point: the player stat scale, the mob registry's tier+baseline
// derivation and the /skills catalog all read the same curve, and three
// hand-written `curve.Curve{Growth: …, MaxLevel: …}` literals are exactly how
// one of them quietly keeps an old growth after a retune (GDD §5 one-knob
// rule). ReadConfig has already defaulted both fields, so this needs none.
func (c *Config) LevelCurve() curve.Curve {
	return curve.Curve{Growth: c.Game.Player.LevelGrowth, MaxLevel: c.Game.Player.MaxLevel}
}

// reads the config from file
func ReadConfig(filename string) (*Config, error) {
	dat, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return ParseConfig(dat, filename)
}

// ParseConfig is ReadConfig without the file: it parses, warns about unknown
// keys, defaults and validates, exactly as a boot would. label names the bytes
// in the unknown-key warning.
//
// ⚑ It exists because `aurad -validate` must resolve a config WITHOUT writing
// one (spell builder C2, PO ruling 2026-09-11): boot falls back to writing
// conf.default.json to disk when no conf is present, and a validation run that
// leaves a file behind is a validation run with a side effect. Validate parses
// the same embedded default bytes in memory instead, through this function, so
// the two paths cannot resolve differently.
func ParseConfig(data []byte, label string) (*Config, error) {
	// parse config
	config := &Config{}
	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	// Unknown keys WARN, they never fail the boot (§35 D2): a hard fail on a
	// deployed or local conf would block the next boot for zero gain, while
	// the warning gives the same drift signal. The struct parse above
	// succeeded, so the map parse inside UnknownKeys cannot fail.
	unknown, _ := UnknownKeys(data)
	for _, key := range unknown {
		slog.Warn("unknown config key — not a config key; delete it, or prefix it with _ to keep it as a comment",
			slog.String("key", key), slog.String("file", label))
	}

	// The overworld is the start zone unless a conf says otherwise. Defaulted
	// here like every other knob (§35 D1) so an absent key and a key restating
	// the default resolve identically — the property the shrink-to-deltas
	// confs depend on, and the reason conf.docker.json can stay a pure delta.
	if config.Game.StartZone == "" {
		config.Game.StartZone = "world"
	}
	// Default if values are missing
	if config.Game.TotalDayCycleSeconds <= 0 {
		config.Game.TotalDayCycleSeconds = 600
	}
	if config.Game.DayTimeSeconds <= 0 {
		config.Game.DayTimeSeconds = 400
	}
	// f(L) curve defaults [WORKING LOCK 2026-07-16]. Defaulted HERE — the
	// single point both consumers read through — because the curve feeds two
	// places that must never diverge: the player-side PlayerConfig.LevelCurve
	// and the mob registry's tier+baseline derivation (C0, GDD §5 one-knob
	// rule).
	if config.Game.Player.LevelGrowth <= 0 {
		config.Game.Player.LevelGrowth = curve.Default().Growth
	}
	if config.Game.Player.MaxLevel <= 0 {
		config.Game.Player.MaxLevel = curve.Default().MaxLevel
	}
	// Version A is the conf without the difficulty block (plan-playtest-versions
	// D1), so an absent factor must read 1, never the zeroed 0.
	if config.Game.Mob.DamageFactor <= 0 {
		config.Game.Mob.DamageFactor = 1
	}
	if config.Game.Mob.HealthFactor <= 0 {
		config.Game.Mob.HealthFactor = 1
	}
	if config.Game.Player.CritChance <= 0 {
		config.Game.Player.CritChance = 0.05
	}
	// Defaulted here, like every other player knob, so an absent key and a key
	// restating the default resolve identically (§35 D1) — the property the
	// shrink-to-deltas confs depend on.
	if config.Game.Player.MaxAliveCharacters <= 0 {
		config.Game.Player.MaxAliveCharacters = 3
	}
	// An absent port on a plain-HTTP boot would otherwise bind ":0" — a random
	// ephemeral port. TLS boots serve on 443 and warn about any configured
	// port, so they keep the honest zero.
	if config.Server.Port == 0 && config.Server.TlsHost == "" {
		config.Server.Port = 2000
	}
	// Validate
	if config.Game.DayTimeSeconds > config.Game.TotalDayCycleSeconds {
		return config, fmt.Errorf("invalid configuration: DayTimeSeconds (%d) must not be larger than TotalDayCycleSeconds (%d)",
			config.Game.DayTimeSeconds, config.Game.TotalDayCycleSeconds)
	}
	return config, nil
}
