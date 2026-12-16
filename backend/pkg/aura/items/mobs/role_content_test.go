package mobs

// Content pin for the authored roles (plan-entity-model.md chunk 2).
//
// The roles are not derivable from anything any more — that is the point — so
// the only guard against a def drifting (or a new one forgetting the key and
// silently becoming a creature) is to state the census here. It is a pin, not a
// rule: adding a structure is fine, adding it *and* this line is the whole
// ceremony. D3 (PO 2026-07-27) deliberately declined a loader guard, because a
// stationary creature is a legal thing to want — so this is where a mistake
// gets caught instead.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	afactions "github.com/RoteRiesenRobbe/aura/pkg/api/factions"
	alang "github.com/RoteRiesenRobbe/aura/pkg/api/lang"
	amobs "github.com/RoteRiesenRobbe/aura/pkg/api/mobs"
	askills "github.com/RoteRiesenRobbe/aura/pkg/api/skills"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/curve"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/factions"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/lang"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// embeddedEnglish is the embedded api/lang/en: the shipped content files keep
// only structure and ids, and are read with their English (plan-localization.md D27).
var embeddedEnglish = lang.EnglishFrom(alang.Lang)

func contentRegistry(t *testing.T) Registry {
	t.Helper()
	sr, err := skills.RegistryFromFS(lang.EnglishFS(askills.Skills, lang.DomainSkill, embeddedEnglish), mustFactions(t))
	require.NoError(t, err)
	fr, err := factions.RegistryFromFS(afactions.Factions)
	require.NoError(t, err)
	mr, err := RegistryFromFS(sr, fr, curve.Default(), lang.EnglishFS(amobs.Mobs, lang.DomainMob, embeddedEnglish))
	require.NoError(t, err)
	return mr
}

func TestContent_AuthoredRoleCensus(t *testing.T) {
	byRole := map[Role][]string{}
	for _, def := range contentRegistry(t).Mobs() {
		byRole[def.Role] = append(byRole[def.Role], def.Name)
	}

	// ⚑ ProjectileBomb (docs/plan-prototype-projectile.md D1, P1) is the first
	// structure that is THROWN rather than placed or summoned beside its caster,
	// and it is a structure for the same reason the totems are: no AI, no chase,
	// no aggro sensor, and its loadout is its entire behaviour. Unlike the two
	// portals it is not a creature - it does not talk, it detonates.
	//
	// ⚑ Beet joins with the opening arc (content-zone-design-guide.md §2.0): it
	// is the Turnip copied field for field, harvest lock included, one POI
	// earlier on the road — a structure for the same reason the Turnip is.
	//
	// SpiderWeb joins with plan-aura-drawbacks.md C2: the web a giant spider
	// spins mid-fight, a structure for the poison pool's reason (a planted aura
	// carrier with no AI), summoned by a mob cooldown rather than placed.
	//
	// BlueMushroom and RedMushroom are the Turnip twice more on the forest
	// floor, harvest lock included - structures for the Turnip's reason.
	// Seaweed is the Turnip on Saltgrass Strand, for the Miller's ring.
	// Deadwood is the Turnip in Grandfather Knot's grove, for clear-the-grove.
	// BurstTotem is the death-trigger example (plan-effect-types-round-2.md
	// C7): a summoned totem with no aura that bursts when it ends.
	assert.ElementsMatch(t, []string{
		"Beet", "BlueMushroom", "Bramble", "BurstTotem", "Camp", "Campfire", "Deadwood", "FireTotem", "PoisonPool", "ProjectileBomb",
		"RedMushroom", "Rockfall", "Seaweed", "SpiderWeb", "SpikeBarricade", "Totem", "Turnip", "WarbannerTotem",
	}, byRole[RoleStructure], "the authored structures")

	// 36 before chunk 3a, plus the 14 merged NPCs: D4 authors them as creatures
	// that simply state speed 0, so that content can later give one a loadout
	// and a walk without changing what it IS. +1 for the AscensionStone and +1
	// for the MemorialStone, which are the same case twice more
	// (plan-ascension.md §4.1, C3 step 6): a stone is not a structure, it is a
	// creature that authors no movement. ⚑ The distinction is load-bearing rather
	// than pedantic: InteractionSystem registers MobEntitys, and a structure
	// runs its aura always-on, which is not what an object that merely talks is.
	// +1 again for the FrontAscensionStone (plan-ascension-sites.md C1), which
	// is the third time the same case is authored — and now an expected-to-grow
	// one, since D1 makes a differently-priced site ordinary content.
	// 44 → 45 with the PortalHome (plan-portal-spells.md C1): a fourth object that
	// talks and authors no movement, and the first that is spawned at runtime
	// rather than placed in a zone. ⚑ It is a creature for the reason spelled out
	// above and NOT because of the sprite it borrows: it reuses the FireTotem
	// entityType, which is a structure, so role and art disagree here on purpose.
	// 45 → 46 with the PortalSummon (plan-portal-spells.md C2): the same recipe
	// a fifth time, for the pair's other portal.
	// 46 → 48 with the CaveMouth and CaveExit (plan-underworld.md U3): the
	// memorial recipe a sixth and seventh time, for the two ends of a passage.
	// 48 → 52 with plan-summon-follows.md C2, which retired the third role:
	// Companion, MedicCompanion, ShieldbearerCompanion and SoldierCompanion
	// authored `role: "follower"` purely as a label once `follows` on the spell
	// took over the behaviour, so they drop the key and are creatures like any
	// other mob that walks and fights.
	// 52 → 57 with the north pasture (content-zone-design-guide.md §2.4): the
	// Shepherd, the three named strays he sends you after (Baabara, Woolliam,
	// Lambert) and the generic Sheep flock they wandered off from — all on the
	// standing talkable-NPC shape, role creature + speed 0. ⚑ The flock is here but
	// NOT in the conversant census: it authors no interaction, by design.
	// 57 → 60 with the Mill on the river (content-zone-design-guide.md §2.4)
	// and the farmland's Farmhand: the Miller on the standing talkable-NPC shape
	// (role creature + speed 0), the Farmhand on the same one, and the AlphaBoar,
	// which is an ordinary walking creature — Zone 1's one elite.
	// 60 → 63 with the hunting family (content-npcs.md): Mother, Father and
	// Hunter, all three on the standing talkable-NPC shape — role creature +
	// speed 0, like every conversant except the Farmhand, who walks.
	// 63 → 64 with the GiantRat (content-zone-design-guide.md §2.4): an
	// ordinary walking, fighting creature — Zone 1's first AGGRESSIVE mob
	// (wildlife_predator, where the Boar it sits beside is prey faction).
	// 64 → 82 with the content-world.md placeholder roster: eighteen walking,
	// fighting creatures for the mercenaries, undead, cult, dragonkin, fey and
	// desert beasts, all drawn as NpcPlaceholder until their art exists.
	// 82 → 86 with Grandfather Knot and his three sleeping roots
	// (docs/plan-grandfather-knot.md): the standing talkable-NPC shape, role
	// creature + speed 0.
	// 86 → 88 with the two talkable remains (DeadCarter, FallenTraveller),
	// the same talking-object shape.
	// + BroodMother (C7's debug-only splitting spider): 88 -> 89.
	// + Firelord and FireStirer (the Ashen Fields fire pair, walking,
	// fighting creatures): 89 -> 91.
	// + Lionett, Tobias and the Governor (the quest sheet's newcomers, the
	// standing talkable-NPC shape): 91 -> 94.
	// + SandClamper (the Saltgrass Strand crab, a walking, fighting
	// creature): 94 -> 95.
	// - CaveExit, retired by plan-passages.md P3b: 95 -> 94.
	// + the Deep Woods (content-zone-2-woodland.md §3.5): Fritz, Woodcutter 2
	// and 3 and Gnome 1 (the standing talkable-NPC shape), the Kobold Chief and
	// the Alpha Bear (fighting creatures): 94 -> 100.
	// + Sorrowfen (content-zone-7-swamp.md 6b): Hedda, Fennick, Captain Brack,
	// the Pirate Deckhand and the SunkChest (talkable), the Spider Queen, Bog
	// Frog, Bog Snake and Lake Crab (fighting creatures): 100 -> 109.
	// + the vertical slice's PF2 (plan-vertical-slice.md): the Miner Guild
	// Associate (talkable) and the Young Wolf (fighting creature): 109 -> 111.
	// + SH (plan-vertical-slice.md R38): the Druid of the Circle, the standing
	// talkable-NPC shape: 111 -> 112.
	// + VS2 (plan-vertical-slice.md): the playtest border sign, a talking
	// object: 112 -> 113.
	// + SheepCompanion (CallTheFlock's summon, a walking, fighting creature):
	// 113 -> 114.
	// + CitySoldier (RT5 R51, the ArmySoldier's art on the talkable-NPC shape,
	// standing in Dionsburg): 114 -> 115.
	// + Caspian (RT5 R52, the heal teacher in St. Dion's Cathedral): 115 -> 116.
	assert.Len(t, byRole[RoleCreature], 116, "everything else is a creature")
	assert.Len(t, byRole, 2, "no def carries a role outside the two")
}

// The sensor rule the roles buy: a structure authors none (the ten 0.1 dummies
// are gone), and everything that moves toward something authors a real one.
func TestContent_OnlyStructuresOmitTheirSensor(t *testing.T) {
	for _, def := range contentRegistry(t).Mobs() {
		if def.Role == RoleStructure {
			assert.Zero(t, def.Body.AggroRadius,
				"%s is a structure — it acquires nothing, so the dummy sensor should be gone", def.Name)
			continue
		}
		assert.Greater(t, def.Body.AggroRadius, float32(0),
			"%s moves toward things and must author a sensor", def.Name)
	}
}

// mustFactions loads the embedded faction registry — the counterpart to the
// embedded skills the tests here parse, needed since a skill may author a
// targetFactions allowlist resolved at load (plan-faction-flips D8).
func mustFactions(t *testing.T) factions.Registry {
	t.Helper()
	fr, err := factions.RegistryFromFS(afactions.Factions)
	require.NoError(t, err)
	return fr
}

// F58 (plan-playtest-round-2.md RT3): the Orc Warlord carries no damage over
// time. PT-1206's testers liked the group fight and asked for the bleed to go.
// Derived from whatever kit he authors, so a new skill with a dot trips it too.
func TestContent_TheOrcWarlordHasNoDot(t *testing.T) {
	warlord, err := contentRegistry(t).GetByName("OrcWarlord")
	require.NoError(t, err)
	require.NotEmpty(t, warlord.Skills)
	for _, s := range warlord.Skills {
		for _, e := range s.Def.Effects {
			assert.NotEqual(t, skills.EffectTypeDotAura, e.Type, "%s carries a dot_aura", s.Def.Name)
		}
	}
}
