package mobs

// Loader + catalog coverage for the kill-XP formula's one surviving authored
// input (docs/archive/plan-xp-formula.md C1, landmines L1 + L2).

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/curve"
)

func loadOne(t *testing.T, name, body string) (*MobDefinition, error) {
	t.Helper()
	r, err := RegistryFromFS(testSkillRegistry(t), nil, testCurve(), fstest.MapFS{
		name: {Data: []byte(body)},
	})
	if err != nil {
		return nil, err
	}
	defs := r.Mobs()
	require.Len(t, defs, 1)
	return defs[0], nil
}

// L2, the silent-wiring class in its fourth appearance: a renamed JSON key
// means every old def parses cleanly with the zero value — every mob in the
// game pays nothing and the suite stays green. DisallowUnknownFields alone
// does NOT catch it: `"experience": 0` is what 29 of the 65 defs authored, and
// against a non-pointer field it parses perfectly and means something else now.
func TestXPFactor_LegacyExperienceKeyHardFails(t *testing.T) {
	for _, authored := range []string{`"experience": 0`, `"experience": 40`} {
		_, err := loadOne(t, "wolf.json", `{
		  "id": 12, "name": "Wolf", "type": "MOB",
		  "factors": {"baseMaxHealth": 20, `+authored+`},
		  "body": {"radius": 0.3, "aggroRadius": 3}
		}`)
		require.Error(t, err, "authored %s", authored)
		assert.Contains(t, err.Error(), "factors.xpFactor",
			"the refusal must name the replacement, like the maxHealth precedent")
	}
}

// Absent means "an ordinary mob", and only an EXPLICIT 0 pays nothing. The two
// must not collapse into one — which is why the JSON field is a pointer.
func TestXPFactor_AbsentDefaultsToOneAndZeroIsAuthorable(t *testing.T) {
	def, err := loadOne(t, "wolf.json", `{
	  "id": 12, "name": "Wolf", "type": "MOB",
	  "factors": {"baseMaxHealth": 20},
	  "body": {"radius": 0.3, "aggroRadius": 3}
	}`)
	require.NoError(t, err)
	assert.EqualValues(t, 1, def.Factors.XPFactor, "absent → a full at-level kill")

	def, err = loadOne(t, "campfire.json", `{
	  "id": 13, "name": "Campfire", "type": "MOB",
	  "factors": {"baseMaxHealth": 20, "xpFactor": 0, "speed": 0},
	  "body": {"radius": 0.3, "aggroRadius": 0.1}
	}`)
	require.NoError(t, err)
	assert.Zero(t, def.Factors.XPFactor, "an authored 0 survives as 0")

	def, err = loadOne(t, "turnip.json", `{
	  "id": 14, "name": "Turnip", "type": "MOB",
	  "factors": {"baseMaxHealth": 20, "xpFactor": 0.05, "speed": 0},
	  "body": {"radius": 0.3, "aggroRadius": 0.1}
	}`)
	require.NoError(t, err)
	assert.InDelta(t, 0.05, def.Factors.XPFactor, 1e-6, "the harvest weight (§3.4)")
}

func TestXPFactor_NegativeIsRefused(t *testing.T) {
	_, err := loadOne(t, "wolf.json", `{
	  "id": 12, "name": "Wolf", "type": "MOB",
	  "factors": {"baseMaxHealth": 20, "xpFactor": -1},
	  "body": {"radius": 0.3, "aggroRadius": 3}
	}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "xpFactor")
}

// L1: CombatTarget silently derived from `Experience > 0` — the nameplate
// path. Deleting the field without re-deriving un-nameplates every combat mob
// in the game and no other test screams.
func TestXPFactor_CombatTargetFollowsXPFactor(t *testing.T) {
	r, err := RegistryFromFS(testSkillRegistry(t), nil, testCurve(), fstest.MapFS{
		"wolf.json": {Data: []byte(`{
		  "id": 12, "name": "Wolf", "type": "MOB",
		  "factors": {"baseMaxHealth": 20},
		  "body": {"radius": 0.3, "aggroRadius": 3}
		}`)},
		"turnip.json": {Data: []byte(`{
		  "id": 14, "name": "Turnip", "type": "MOB",
		  "factors": {"baseMaxHealth": 20, "xpFactor": 0.05, "speed": 0},
		  "body": {"radius": 0.3, "aggroRadius": 0.1}
		}`)},
		"campfire.json": {Data: []byte(`{
		  "id": 13, "name": "Campfire", "type": "MOB",
		  "factors": {"baseMaxHealth": 20, "xpFactor": 0, "speed": 0},
		  "body": {"radius": 0.3, "aggroRadius": 0.1}
		}`)},
	})
	require.NoError(t, err)

	byName := map[string]*MobDefinition{}
	for _, d := range r.Mobs() {
		byName[d.Name] = d
	}
	assert.True(t, byName["Wolf"].Factors.XPFactor > 0)
	assert.True(t, byName["Turnip"].Factors.XPFactor > 0,
		"a fractional weight is still prey — the nameplate is not an XP amount")
	assert.Zero(t, byName["Campfire"].Factors.XPFactor)

	entries := map[string]bool{}
	for _, d := range r.Mobs() {
		entries[d.Name] = d.Factors.XPFactor > 0 && !d.FriendlyToPlayers
	}
	assert.Equal(t, map[string]bool{"Wolf": true, "Turnip": true, "Campfire": false}, entries)
}

// Content census: the 31 defs that authored `experience: 0` are exactly the
// ones that must still pay nothing after the migration — every NPC, structure,
// totem, summon and sign. A new combat mob accidentally authoring xpFactor 0
// would be invisible otherwise (no nameplate, no XP, no error).
//
// ⚑ 30 → 31 at C3 step 6: the MemorialStone joins the AscensionStone, and for
// the same reason both stones author it: an object that talks must stay off the
// nameplate path entirely, or the monument would carry a health bar and a level.
// ⚑ 31 → 32 with the FrontAscensionStone (plan-ascension-sites.md C1): a second
// priced site, and the same rule a third time.
// ⚑ 32 → 31 at zone-editor C3: the legacy roster left, and the Brazier was its
// only xpFactor-0 author (the other nine legacy defs defaulted to 1).
// ⚑ 31 → 32 with the PortalHome (plan-portal-spells.md C1), and here the rule
// buys something the stones did not need: a portal is a doorway with a duration,
// so a nameplate and a level on it would advertise a fight that cannot happen
// (nothing can reach its collision layer at all).
// ⚑ 32 → 33 with the PortalSummon (plan-portal-spells.md C2): the same doorway
// placed at the fire instead of beside the caster, and the same reason.
// ⚑ 33 → 34 with the ProjectileBomb (plan-prototype-projectile.md P1): a thrown
// bomb is not prey. Its authored 9999 pool is the D6 "player-thrown things
// survive their own few seconds" split, not a fight, so a nameplate and a level
// on it would advertise the most misleading health bar in the game.
func TestContent_XPFactorZeroSpeciesAreNotPrey(t *testing.T) {
	var free []string
	for _, def := range contentRegistry(t).Mobs() {
		if def.Factors.XPFactor == 0 {
			free = append(free, def.Name)
		}
	}
	// 34 → 36 with the CaveMouth and CaveExit (plan-underworld.md U3): two more
	// objects that talk, both off the nameplate and the XP path like every other
	// fixture here.
	// 36 → 41 with the north pasture (content-zone-design-guide.md §2.4): the
	// Shepherd, three named sheep and the generic flock, all off the nameplate and
	// the XP path — a shepherd's livestock is not prey.
	// 41 → 43 with the Miller and the Farmhand (content-zone-design-guide.md
	// §2.4), both off the nameplate and the XP path like every other NPC.
	// ⚑ The AlphaBoar beside them is deliberately NOT here: it is the thing you
	// are sent to kill.
	// 43 → 46 with the hunting family (content-npcs.md): Mother, Father and
	// Hunter, all three off the nameplate and the XP path like every other NPC.
	// ⚑ The Stag they send you after is deliberately NOT here: it is the thing
	// you are sent to kill.
	// 46 → 47 with the SpiderWeb (plan-aura-drawbacks.md C2): a web the giant
	// spider spins is a hazard, not prey, like the poison pool it copies.
	// 47 → 51 with Grandfather Knot and his three sleeping roots
	// (docs/plan-grandfather-knot.md), off the nameplate and the XP path like
	// every other NPC.
	// 51 → 53 with the two talkable remains (DeadCarter, FallenTraveller).
	// + BurstTotem (plan-effect-types-round-2.md C7, a summoned totem): 53 -> 54.
	// + Lionett, Tobias and the Governor (the quest sheet's newcomers): 54 -> 57.
	// - CaveExit, retired by plan-passages.md P3b (an exit's look words it): 57 -> 56.
	// + Fritz, Woodcutter 2 and 3, Gnome 1 (content-zone-2-woodland.md §3.5): 56 -> 60.
	// + Hedda, Fennick, Captain Brack, the Pirate Deckhand, the SunkChest
	// (content-zone-7-swamp.md 6b): 60 -> 65.
	// + the Miner Guild Associate (plan-vertical-slice.md PF2, F29): 65 -> 66.
	// + the Druid of the Circle (plan-vertical-slice.md SH, R38): 66 -> 67.
	// + the playtest border sign (plan-vertical-slice.md VS2): 67 -> 68.
	// + SheepCompanion (CallTheFlock's summon, like the other companions): 68 -> 69.
	// + CitySoldier (RT5 R51, a talkable soldier in Dionsburg): 69 -> 70.
	// + Caspian (RT5 R52, the cathedral's heal teacher): 70 -> 71.
	assert.Len(t, free, 71, "every xpFactor-0 species: %v", free)

	// ⚑ Exactly TWO structures pay anything, and both are harvest targets: the
	// Turnip at 0.05 (PO 2026-08-05, the one §3.4 curation pulled into C1 —
	// under the bare migration rule a vegetable would have paid a full at-level
	// kill) and the Beet at the same price, its twin one POI earlier on the road
	// (content-zone-design-guide.md §2.0). Braziers, totems, camps and
	// barricades pay nothing, and a new one that accidentally omits xpFactor
	// lands here.
	//
	// ⚠ ElementsMatch, NOT Equal. registry.Mobs() ranges a MAP, so this slice
	// comes out in a random order — which an Equal could not tell while the
	// expectation held exactly one name. The Beet is the second, so an ordered
	// assertion here would have become a coin-flip flake rather than a failure.
	var payingStructures []string
	for _, def := range contentRegistry(t).Mobs() {
		if def.Role == RoleStructure && def.Factors.XPFactor > 0 {
			payingStructures = append(payingStructures, def.Name)
		}
	}
	// BlueMushroom and RedMushroom: two more harvest targets at the Turnip's price.
	// Seaweed: the beach's, for the Miller's ring. Deadwood: Grandfather Knot's grove.
	assert.ElementsMatch(t, []string{"Beet", "BlueMushroom", "Deadwood", "RedMushroom", "Seaweed", "Turnip"}, payingStructures)
}

// A new tier added without a kill-XP weight would silently pay like a normal.
// The expectation table is exhaustive over tierRanks BY CONSTRUCTION: a fourth
// tier constant fails here until someone decides what it is worth.
func TestKillXPTierMultiplier_CoversEveryTier(t *testing.T) {
	k := curve.DefaultKillXP()
	want := map[string]float64{
		TierNormal: 1, // by definition: base(P) IS the at-level normal kill
		TierElite:  k.TierElite,
		TierBoss:   k.TierBoss,
	}
	require.Len(t, want, len(tierRanks), "a tier was added without a kill-XP weight")

	for tier := range tierRanks {
		got := (&MobDefinition{Tier: tier}).KillXPTierMultiplier(k)
		assert.Equal(t, want[tier], got, "tier %q", tier)
		assert.Greater(t, got, 0.0, "tier %q must pay something", tier)
	}

	// An absent tier label is a normal, matching Rank()'s own default.
	assert.EqualValues(t, 1, (&MobDefinition{}).KillXPTierMultiplier(k))
}
