package quests

// Content pins for the first authored quests (plan-quests.md chunk C4).
//
// The plan priced C4 as "the content itself is the test", and the headless
// harness is where a quest is actually walked in a browser. What lives here is
// what the harness cannot see cheaply and what would rot silently: that every
// authored quest is REACHABLE and CONSISTENT with the rows scattered across
// the conversants' interaction blocks, and that the shapes the first pass
// exists to prove are still authored — all three first-pass verbs, D9's
// two-turn-in branch, and the XP budget (L9: the band lock has no runtime
// existence, so an authored amount is only ever as correct as somebody's
// memory of it). The non-terminal dialogue edge left content with Q4 (§7 q3,
// PO 2026-07-30): the Miner's lamp leg was dropped, so the derivation's
// non-terminal direction lives only in the ledger's fixture tests now.
//
// ⚑ It reads the EMBEDDED content (pkg/api/...), which `make cp-defs` syncs from
// api/. A quest edited in api/ and not copied fails here, which is the intended
// early warning: production runs disk mode, but every other path runs embedded.

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	afactions "github.com/RoteRiesenRobbe/aura/pkg/api/factions"
	alang "github.com/RoteRiesenRobbe/aura/pkg/api/lang"
	amobs "github.com/RoteRiesenRobbe/aura/pkg/api/mobs"
	aquests "github.com/RoteRiesenRobbe/aura/pkg/api/quests"
	askills "github.com/RoteRiesenRobbe/aura/pkg/api/skills"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/curve"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/factions"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/lang"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// embeddedEnglish is the embedded api/lang/en: the shipped content files keep
// only structure and ids, and are read with their English (plan-localization.md D27).
var embeddedEnglish = lang.EnglishFrom(alang.Lang)

// contentRegistries reproduces the BOOT SEQUENCE, cross-validation included, and
// the last part is not ceremony.
//
// ⚑ Terminality is derived from the edges the world authors (C1 shape decision
// ①), and CrossValidate is what registers them. A registry loaded without it
// reads every dialogue stage as terminal, so a quest completes at its first
// turn-in stage with nothing having been turned in — which is precisely what the
// first draft of the veteran test below asserted its way into. loaders.go
// guarantees the order in production; a test that skipped it would be measuring a
// world that never runs.
func contentRegistries(t *testing.T) (mobs.Registry, Registry) {
	t.Helper()

	fr, err := factions.RegistryFromFS(afactions.Factions)
	require.NoError(t, err)
	sr, err := skills.RegistryFromFS(lang.EnglishFS(askills.Skills, lang.DomainSkill, embeddedEnglish), fr)
	require.NoError(t, err)
	mr, err := mobs.RegistryFromFS(sr, fr, curve.Default(), lang.EnglishFS(amobs.Mobs, lang.DomainMob, embeddedEnglish))
	require.NoError(t, err)
	qr, err := RegistryFromFS(lang.EnglishFS(aquests.Quests, lang.DomainQuest, embeddedEnglish), mr)
	require.NoError(t, err)
	_, err = CrossValidate(mr, qr)
	require.NoError(t, err)
	return mr, qr
}

// The authored census. A pin, not a rule: a fifth quest means a line here.
var expectedQuests = map[string]string{
	"village-welcome":    "Village Welcome",
	"warm-by-the-fire":   "Warm by the Fire",
	"turnip-chore":       "Turnip Chore",
	"wolves-on-the-road": "Wolves on the Road",
	"the-lost-lamp":      "The Lost Lamp", // retitled 2026-08-02 with the plain-text pass (no stylized quest text yet)

	// The generic kill quests (plan-generic-kill-quests.md C1 + C2).
	"boars-in-the-field":          "The Problematic Boars",
	"dire-wolves-in-the-forest":   "Dire Wolves in the Forest",
	"kobolds-on-the-road":         "Kobolds in the Forest",
	"spiders-in-the-diggings":     "Spiders in the Diggings",
	"dire-wolves-at-the-camp":     "Two Dire Wolf Packs",
	"bandits-at-the-shrine":       "Bandits on the Bluff",
	"alpha-wolves-at-the-village": "Alpha Wolves at the Village",
	"bears-at-the-walls":          "Bears at the Walls",
	"thin-the-orc-line":           "Thin the Orc Line",

	// The Light Feet chain (plan-character-entries D12): Pim → Fennick → the
	// wisps → Pim, whose last turn-in teaches WispPowder (the fly capability).
	"light-feet":     "Light Feet",
	"wisp-dust":      "Wisp Dust",
	"powder-for-pim": "Powder for Pim",

	// The north pasture's talk_to quest (content-zone-design-guide.md §2.4),
	// PARKED since plan-herding.md H2 (see parkedQuests).
	"the-strays": "A Herd Astray",

	// Hans's herding quest (plan-herding.md H2): the flock, then the three
	// named strays as herd animals. It replaced the-strays in play.
	"back-to-the-pen": "Back to the Pen",

	// The Mill on the river (content-zone-design-guide.md §2.4), and the only
	// kill quest in the game whose count is 1: Zone 1's one elite is a NAMED
	// fight, not a cull.
	"the-sounder-at-the-mill": "The Beast of the Farmlands",

	// The Miller's second quest, and the first CHANCE objective: each beach
	// seaweed heap harvested rolls a find, and the 12th always finds.
	"the-millers-ring": "Lost and Found",

	// The quest sheet (2026-10-13) split the old dinner into Farmer Flora's two
	// opening quests (Benjamin teaches Harvest, Henrik Short Spear and Spear Throw), and added Hans's
	// wolf chain (Hans, the Town Crier, the Governor of Dionsburg), Herbalist
	// Lionett's seaweed (FirstAid on the turn-in) and Reinhard's shipment, which
	// ends at Tobias.
	"ready-for-harvest": "Ready for Harvest",
	"meat-for-dinner":   "Meat for Dinner",
	"find-henrik":       "Find Henrik",       // RT5 R46: Flora's errand to Henrik, split off the stag hunt
	"word-from-the-fen": "Word from the Fen", // RT5 R50: the City Guard's breadcrumb into the Sorrowfen
	"he-who-cried-wolf": "He Who Cried Wolf",
	"a-healthy-brew":    "A Healthy Brew",
	"a-lost-shipment":   "A Lost Shipment",

	// Reinhard's THIRD quest (content-zone-design-guide.md §2.4) — he is the
	// first three-offer giver, where the Farmer he used to be was the first
	// two-offer one.
	"giant-rats-in-the-barn": "Rats in the Barn",

	// Grandfather Knot's two errands (docs/plan-grandfather-knot.md): a harvest,
	// then — offered only once that is completed — three talk_to legs, the last
	// two entered from dialogue rows, one root at a time.
	"clear-the-grove":    "Clear the Grove",
	"the-sleeping-roots": "The Sleeping Roots",

	// Fritz's lost scout (content-zone-2-woodland.md §3.5): a talk_to on a
	// dead body (EntityType Remains) at the dark forest's edge.
	"the-lost-friend": "The Lost Friend",

	// The Deep Woods (content-zone-2-woodland.md §3.5): Tobias's follow-up,
	// which the gnome turns in; Fritz's captive, bear and wolf; and the
	// Lamplighter's lamp oil, which the gnome also offers at its second stage.
	"the-stolen-shipment": "The Stolen Shipment",
	"the-captive":         "The Captive",
	"the-alpha-bear":      "The Alpha Bear",
	"the-wolf-den":        "The Wolf Den",
	"oil-for-the-lamps":   "Oil for the Lamps",

	// Sorrowfen (content-zone-7-swamp.md §2.3): Hedda's mushrooms (turned in
	// by the gnome), the gnome's Spider Queen, the pirates' chest.
	"mushrooms-for-the-gnome": "Mushrooms for the Gnome",
	"the-spider-queen":        "The Spider Queen",
	"treasure-in-the-bog":     "Treasure in the Bog",

	// Captain Brack's second quest (plan-vertical-slice.md PF2, F52): the lake
	// crabs on his beach.
	"crabs-in-the-hammocks": "Crabs in the Hammocks",

	// The opening arc's handoff and the first REACH quest
	// (plan-region-identity.md R2): handed over by Flora, done on arriving at
	// Reinhard's farm, turned in on his 'Flora sends me.' row.
	"eliza-sends-me": "Off to the Mill",
}

// parkedQuests are quests still LOADED but offered by nobody, on purpose: a
// saved ledger may still hold one, and the PO has not decided its fate. Each
// names its ruling and its retirement trigger (docs/cleanup.md). Exempt from
// the "startable in play" and "every stage reachable" pins, never from the
// census.
var parkedQuests = map[string]string{
	"the-strays":         "plan-herding.md R7: replaced by back-to-the-pen; kept until the PO deletes or restores it",
	"he-who-cried-wolf":  "PO 2026-11-22 (plan-vertical-slice.md R27): Hans stopped offering it; the turn-in stays for characters on it until none holds it",
	"the-lost-lamp":      "PO 2026-10-25 (content-zone-2-woodland.md §3.8): retired; the Lamplighter's oil-for-the-lamps took its place",
	"bears-at-the-walls": "PO 2026-11-22 (plan-vertical-slice.md F26): the City Guard stopped offering it; the turn-in stays for characters on it until none holds it",
}

// retiredStages are stages of a LIVE quest that nothing enters any more, on
// purpose: a saved ledger may stand on one, so the stage and its diary entry
// stay. Keyed "quest/stage". Exempt from the "every stage reachable" pin only.
var retiredStages = map[string]string{
	"wolves-on-the-road/told-shaman": "PO 2026-11-22 (plan-vertical-slice.md F25): turned in only at the City Guard; the Shaman's leg is gone",
}

func TestContent_QuestCensus(t *testing.T) {
	_, qr := contentRegistries(t)

	titles := map[string]string{}
	for _, q := range qr.All() {
		titles[q.ID] = q.Title
		assert.False(t, q.Repeatable, "%s: nothing may author repeatable yet (D6)", q.ID)
	}
	assert.Equal(t, expectedQuests, titles)
}

// The whole point of the cross-validation pass, run against the real world
// rather than fixtures: every quest reference on every conversation row resolves,
// every advance_quest edge is legal, grant_xp only ever ends a quest (L10), and
// nothing is authored that no conversant offers (D11) — the last one being a
// WARNING at boot, which is exactly the sort of thing nobody reads.
func TestContent_CrossValidatesWithNothingUnreachable(t *testing.T) {
	mr, qr := contentRegistries(t)

	warnings, err := CrossValidate(mr, qr)
	require.NoError(t, err)
	var unparked []string
	for _, w := range warnings {
		parked := false
		for id := range parkedQuests {
			parked = parked || strings.Contains(w, fmt.Sprintf("quest %q is offered by no conversant", id))
		}
		if !parked {
			unparked = append(unparked, w)
		}
	}
	assert.Empty(t, unparked, "every authored quest must be startable in play, not only by the QUEST cheat")
}

// D2's three verbs, all authored. The first pass exists to prove the machine
// handles each of them against real content; losing one to an edit would leave
// its code path with no eyes on it anywhere.
func TestContent_EveryFirstPassVerbIsAuthored(t *testing.T) {
	_, qr := contentRegistries(t)

	seen := map[ObjectiveKind]string{}
	for _, q := range qr.All() {
		for _, s := range q.Stages {
			for _, o := range s.Objectives {
				seen[o.Kind] = q.ID + "/" + s.ID
			}
		}
	}

	assert.NotEmpty(t, seen[ObjectiveKill], "no quest counts kills")
	assert.NotEmpty(t, seen[ObjectiveHarvest], "no quest counts harvests")
	assert.NotEmpty(t, seen[ObjectiveTalkTo], "no quest counts a conversation")
}

// F22 + F25 (plan-vertical-slice.md, PO 2026-11-22): the wolf cull is turned in
// at the City Guard ALONE, into told-militia, for XP and no skill. The D9 branch
// it used to prove by content is gone; TestLedger_BranchEdgesExclusive keeps
// the mechanism covered on fixtures.
func TestContent_TheWolfQuestTurnsInAtTheCityGuardOnly(t *testing.T) {
	mr, qr := contentRegistries(t)

	q, err := qr.Get("wolves-on-the-road")
	require.NoError(t, err)

	type leg struct {
		mob     string
		toStage string
		skill   string
		xp      uint64
	}
	var legs []leg
	for _, def := range mr.Mobs() {
		if def.Interaction == nil {
			continue
		}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				l := leg{mob: def.Name}
				for _, g := range opt.Grants {
					switch g.Kind {
					case mobs.GrantAdvanceQuest:
						if g.Quest != q.ID || g.FromStage != "carry-word" {
							continue
						}
						l.toStage = g.ToStage
					case mobs.GrantTeachSkill:
						l.skill = g.Skill.Name
					case mobs.GrantXP:
						l.xp = g.XP
					}
				}
				if l.toStage != "" {
					legs = append(legs, l)
				}
			}
		}
	}

	require.Len(t, legs, 1, "one turn-in row finishes the wolf cull")
	assert.Equal(t, leg{mob: "CityGuard", toStage: "told-militia", xp: uint64(math.Round(400 * questXPCut))}, legs[0], "the City Guard pays XP and teaches nothing (F22)")
	assert.True(t, q.IsTerminal(q.Stage("told-militia")), "the turn-in ENDS the quest: L10 permits grant_xp nowhere else")
}

// The light skills (content-zone-2-woodland.md §3.8, PO 2026-10-25): the
// Lamplighter's lamp-oil turn-in is the ONE row that teaches Lamp (the Torch
// passive, its display name since that day), and no row teaches the active
// light (Lantern, shown as Torch) any more: the-lost-lamp is retired and that
// skill's role is a parked global call (roadmap.md). Neither drops from a kill.
// A content edit that changes either source changes an authored decision.
func TestContent_LightSkillSources(t *testing.T) {
	mr, _ := contentRegistries(t)

	var lamp, lantern []string
	for _, def := range mr.Mobs() {
		for _, u := range def.Unlocks {
			assert.NotContains(t, []string{"Lantern", "Torch"}, u.Skill.Name, "%s: the light skills never drop", def.Name)
		}
		if def.Interaction == nil {
			continue
		}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				turnInOf := ""
				for _, g := range opt.Grants {
					switch {
					case g.Kind == mobs.GrantAdvanceQuest:
						turnInOf = g.Quest
					case g.Kind == mobs.GrantTeachSkill && g.Skill.Name == "Torch" && turnInOf == "oil-for-the-lamps":
						lamp = append(lamp, def.Name)
					case g.Kind == mobs.GrantTeachSkill && g.Skill.Name == "Lantern":
						lantern = append(lantern, def.Name)
					}
				}
			}
		}
	}
	assert.Equal(t, []string{"Lamplighter"}, lamp, "the lamp-oil turn-in teaches Lamp")
	assert.Empty(t, lantern, "no row teaches the active light while its role is parked")
}

// Every stage a quest defines can actually be walked into. An orphan stage is
// invisible content: it loads, it validates, it is served in the catalog, and no
// player ever sees a word of it. Nothing else checks this — the loader only
// checks that edges point AT real stages, never that stages have anything
// pointing at them.
func TestContent_EveryStageIsReachable(t *testing.T) {
	mr, qr := contentRegistries(t)

	// Which stages a row anywhere in the world advances INTO.
	byDialogue := map[string]map[string]bool{}
	for _, def := range mr.Mobs() {
		if def.Interaction == nil {
			continue
		}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				for _, g := range opt.Grants {
					if g.Kind != mobs.GrantAdvanceQuest {
						continue
					}
					if byDialogue[g.Quest] == nil {
						byDialogue[g.Quest] = map[string]bool{}
					}
					byDialogue[g.Quest][g.ToStage] = true
				}
			}
		}
	}

	for _, q := range qr.All() {
		if _, parked := parkedQuests[q.ID]; parked {
			continue
		}
		for i, s := range q.Stages {
			if i == 0 {
				continue // the entry stage; an offer row lands here
			}
			reachedByCounter := false
			for _, other := range q.Stages {
				if other.Next == s.ID {
					reachedByCounter = true
				}
			}
			if _, retired := retiredStages[q.ID+"/"+s.ID]; retired {
				assert.False(t, reachedByCounter || byDialogue[q.ID][s.ID],
					"quest %q stage %q is listed as retired but something enters it again: drop it from retiredStages", q.ID, s.ID)
				continue
			}
			assert.True(t, reachedByCounter || byDialogue[q.ID][s.ID],
				"quest %q stage %q: nothing enters it, so its diary entry can never be written", q.ID, s.ID)
		}
	}
}

// questXPCut is D6's cut on every quest's half-level price (0.6 × ½ = 0.3 of a
// level at the quest's level) [PLACEHOLDER, re-measured by the next playtest].
const questXPCut = 0.6

// L9's authoring budget, written down where an edit trips over it. The band lock
// is an OFFLINE convention with no runtime clamp of any kind, so these numbers
// are only ever as correct as somebody's memory — which is what this pin is for.
// PO-ruled 2026-07-30 ("punchy — about half a level each"): a level-1 player needs
// 300 XP, a level-5 one 622, so a quest is worth roughly half the level it is
// aimed at, and none of them approaches the ~560 XP the wolf cull's own kills pay.
//
// ⚑ D6 (plan-playtest-round-2.md RT3, PO 2026-12-11): after PT-1206 every quest
// pays questXPCut of its half-level price, so 0.3 of a level [PLACEHOLDER]. The
// map keeps the half-level prices and their reasoning; the cut is one factor.
func TestContent_QuestXPBudget(t *testing.T) {
	mr, _ := contentRegistries(t)

	total := map[string]uint64{}
	for _, def := range mr.Mobs() {
		if def.Interaction == nil {
			continue
		}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				quest := ""
				var xp uint64
				for _, g := range opt.Grants {
					switch g.Kind {
					case mobs.GrantAdvanceQuest:
						quest = g.Quest
					case mobs.GrantXP:
						xp += g.XP
					}
				}
				if quest != "" && xp > 0 {
					total[quest] += xp
				}
			}
		}
	}

	// The half-level prices as authored before the D6 cut; the content pays
	// questXPCut of each (see the constant).
	halfLevel := map[string]uint64{
		"village-welcome":    150,
		"warm-by-the-fire":   150, // Flora's fire (RT4 R23), the L1 price like her other first quests
		"turnip-chore":       150,
		"wolves-on-the-road": 400, // the City Guard's leg alone since F25 (the Shaman's is retired)

		// The generic kill quests (plan-generic-kill-quests.md C1 + C2): the L9
		// half-level rule applied literally — ½ × 300 × 1.2^(targetLevel−1).
		"boars-in-the-field":          285,  // L4/L5 boars (north/south of Reinhard), split the pair: (259 + 311) / 2
		"dire-wolves-in-the-forest":   774,  // L10: its pack by the Shaman is placed 9-10, priced at the top (VS3 F37)
		"kobolds-on-the-road":         645,  // L9 kobolds
		"spiders-in-the-diggings":     930,  // L11 spiders
		"dire-wolves-at-the-camp":     930,  // L11 dire wolves
		"bandits-at-the-shrine":       1337, // L13 bandits, ½ × 300 × 1.2¹² (SH moved the quest to the Bluff)
		"alpha-wolves-at-the-village": 1900, // L15 alpha wolves
		"bears-at-the-walls":          2300, // L16 bears
		"thin-the-orc-line":           4800, // L20 elite orcs

		// The Light Feet chain (plan-character-entries D12), each leg priced at
		// its quest level by the same rule [PLACEHOLDER until VS3].
		"light-feet":     645,  // L9
		"wisp-dust":      1114, // L12, ½ × 300 × 1.2¹¹
		"powder-for-pim": 1114, // L12

		// The north pasture (plan-herding.md D7): the L2 price the boars pay,
		// for a quest that spends no combat at all. [PLACEHOLDER] two stages.
		"back-to-the-pen": 180, // L2, ½ × 300 × 1.2

		// The mill (content-zone-design-guide.md §2.4). ⚑ The rule prices the
		// TARGET'S LEVEL, not its tier, so the zone's one elite pays exactly what
		// the Lamplighter's three dire wolves pay — the elite premium is in the
		// drop table, not here. Revisit if elite kills are ever re-priced.
		"the-sounder-at-the-mill": 311, // L5, ½ × 300 × 1.2⁴

		// The beach search, priced at the zone's level-3 band: its target is a
		// harvest structure, which has no level worth pricing.
		"the-millers-ring": 216, // L3, ½ × 300 × 1.2²

		// ⭐ The opening arc (content-zone-design-guide.md §2.0). ⚑ L1 content,
		// so the L9 rule bottoms out at the same 150 village-welcome and
		// turnip-chore pay — ½ × 300 × 1.2^0, with no level to inflate it. The
		// real reward is the three skills, which this pin cannot see.
		"ready-for-harvest": 150, // L1, ½ × 300
		// RT5 R46/R47: ONE L1 price split across the errand and the hunt, the
		// Grandfather Knot precedent: splitting a quest does not make it worth more.
		"find-henrik":     50,
		"meat-for-dinner": 100,

		// The quest sheet's newcomers (2026-10-13), the same rule.
		"he-who-cried-wolf": 216, // L3 pasture wolves, ½ × 300 × 1.2²
		"a-healthy-brew":    180, // L2, ½ × 300 × 1.2
		"a-lost-shipment":   370, // L6, the woods' entry band, ½ × 300 × 1.2⁵ ≈ 373

		// ⚑ The same 180 the boars pay, and deliberately: the L9 rule prices the
		// TARGET'S LEVEL, and the GiantRat is curveLevel 2 exactly like the Boar.
		// What differs between those two quests is the fight, not the payout.
		"giant-rats-in-the-barn": 180, // L2 giant rats, ½ × 300 × 1.2

		// Grandfather Knot (docs/plan-grandfather-knot.md §3.2): ONE L14 price,
		// ½ × 300 × 1.2^13 ≈ 1605 → 1600, SPLIT across his two quests (PO
		// 2026-10-03, option a): splitting the errand did not make it worth more.
		"clear-the-grove":    600,
		"the-sleeping-roots": 1000,

		// Fritz's lost scout, priced at the L5 small spiders round the body.
		"the-lost-friend": 450, // L7–8 small spiders round the body, ½ × 300 × 1.2⁶ ≈ 448

		// The Deep Woods (content-zone-2-woodland.md §3.5), the same rule.
		"the-stolen-shipment": 774, // L10, the Kobold Chief, ½ × 300 × 1.2⁹ ≈ 774
		"the-captive":         645, // L9, the plateau's band
		"the-wolf-den":        645, // L9, the elite wolf's placement
		"the-alpha-bear":      774, // L10, ½ × 300 × 1.2⁹ ≈ 774
		"oil-for-the-lamps":   645, // L9, ½ × 300 × 1.2⁸ ≈ 645, plus Lamp

		// Sorrowfen (content-zone-7-swamp.md §2.3), the same rule.
		// Levels by the swamp's gradient (11 at the north entrance → 15), PO 2026-11-27.
		"mushrooms-for-the-gnome": 1605, // L14 where the mushrooms grow, ½ × 300 × 1.2¹³ ≈ 1605
		"the-spider-queen":        1925, // L15, ½ × 300 × 1.2¹⁴ ≈ 1926, plus FenTonic
		"treasure-in-the-bog":     1925, // L15 at the chest, ½ × 300 × 1.2¹⁴ ≈ 1926
		"word-from-the-fen":       1114, // L12, the City Guard's breadcrumb to Hedda (RT5 R50), ½ × 300 × 1.2¹¹ ≈ 1114
		"crabs-in-the-hammocks":   1765, // L14/L15 crabs, split the pair like the bandits: (1605 + 1926) / 2 ≈ 1765
	}

	want := make(map[string]uint64, len(halfLevel))
	for q, xp := range halfLevel {
		want[q] = uint64(math.Round(float64(xp) * questXPCut))
	}
	assert.Equal(t, want, total)
}

// The D6 guardrail (plan-playtest-round-2.md RT3, VS R79): quest XP alone must
// not carry a player to the ascension stone. PT-1206 measured the defect: the
// quests up to level 15 paid 25,080 XP against level 16's 21,611, so testers
// arrived at 17-20 with kill XP on top. Derived from the authored quest levels
// and the conf's level curve defaults (levelUpXPBase 300, growth 1.2), never a
// hardcoded total.
func TestContent_QuestXPAloneStaysBelowTheStone(t *testing.T) {
	mr, qr := contentRegistries(t)

	const stoneLevel = 16 // VS R79: the stone stays at 16 [PLACEHOLDER]
	toStone := 0.0
	for l := 1; l < stoneLevel; l++ {
		toStone += 300 * math.Pow(1.2, float64(l-1))
	}

	level := map[string]int{}
	for _, q := range qr.All() {
		level[q.ID] = q.Level
	}
	var below uint64
	for _, def := range mr.Mobs() {
		if def.Interaction == nil {
			continue
		}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				quest := ""
				var xp uint64
				for _, g := range opt.Grants {
					switch g.Kind {
					case mobs.GrantAdvanceQuest:
						quest = g.Quest
					case mobs.GrantXP:
						xp += g.XP
					}
				}
				if quest != "" && level[quest] < stoneLevel {
					below += xp
				}
			}
		}
	}
	assert.Less(t, float64(below), toStone,
		"quests below level %d pay %d XP, the stone needs %.0f: quest XP alone reaches it", stoneLevel, below, toStone)
}

// EntanglingRoots (docs/plan-grandfather-knot.md §3.5) was QUEST-ONLY, the
// Lantern rule, until the vertical slice's SH (plan-vertical-slice.md R38, PO
// 2026-12-06) gave the Druid of the Circle a teach row at 11: two sources now,
// Grandfather Knot's turn-in and her row, and never a kill drop. It is also
// a ROOT at every level — instant_slow at 1.0 — so a level can only ever buy
// duration, never a weaker hold; a re-price that drops the fraction below 1
// turns the reward into an ordinary slow.
func TestContent_EntanglingRootsSourcesAndRootsAtEveryLevel(t *testing.T) {
	mr, _ := contentRegistries(t)

	var sources []string
	for _, def := range mr.Mobs() {
		for _, u := range def.Unlocks {
			assert.NotEqual(t, "EntanglingRoots", u.Skill.Name, "%s: never a kill drop", def.Name)
		}
		if def.Interaction == nil {
			continue
		}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				turnInOf := ""
				var taught *skills.SkillDefinition
				for _, g := range opt.Grants {
					switch {
					case g.Kind == mobs.GrantAdvanceQuest:
						turnInOf = g.Quest
					case g.Kind == mobs.GrantTeachSkill && g.Skill.Name == "EntanglingRoots":
						taught = g.Skill
					}
				}
				if taught == nil {
					continue
				}
				sources = append(sources, def.Name)
				if def.Name == "GrandfatherKnot" {
					assert.Equal(t, "the-sleeping-roots", turnInOf, "his source rides the quest's turn-in row")
				}

				require.Len(t, taught.Effects, 1)
				e := taught.Effects[0]
				assert.Equal(t, skills.EffectTypeInstantSlow, e.Type)
				require.NotNil(t, e.Slow)
				for level := 1; level <= taught.MaxLevel; level++ {
					assert.InDelta(t, 1.0, e.Slow.FractionAt(level), 1e-6, "level %d is a full root", level)
				}
			}
		}
	}
	assert.ElementsMatch(t, []string{"GrandfatherKnot", "CircleDruid"}, sources, "exactly two rows in the world grant EntanglingRoots")
}

// Grandfather Knot's two quests walked off the REAL registry and the REAL rows'
// stage ids: the grove, then the roots, whose last two talk_to legs are ENTERED
// FROM A DIALOGUE ROW — dialogue edges leading back into objective stages. The
// early talk to the stone root is the D4 trap the plan names (§10): entering a
// talk_to stage re-baselines it, so a root talked to before its leg needs a
// fresh talk.
func TestContent_GrandfatherKnotsQuestsWalkEndToEnd(t *testing.T) {
	mr, qr := contentRegistries(t)
	id := func(name string) mobs.MobID {
		def, err := mr.GetByName(name)
		require.NoError(t, err)
		return def.ID
	}

	l := NewLedger(qr)
	require.NoError(t, l.Accept("clear-the-grove"))
	for range 6 {
		l.NoteKill(id("Deadwood"))
	}
	path, _, _ := l.Progress("clear-the-grove")
	assert.Equal(t, []string{"tidy", "tidied"}, path, "six deadwood clear the grove")
	require.NoError(t, l.AdvanceDialogue("clear-the-grove", "tidied", "cleared"))
	assert.True(t, l.MatchesStage("clear-the-grove", mobs.QuestStageCompleted), "the roots quest's offer is gated on this")

	require.NoError(t, l.Accept("the-sleeping-roots"))
	l.NoteTalkedTo(id("StoneRoot")) // too early: it is the second leg's root
	l.NoteTalkedTo(id("StreamRoot"))
	require.NoError(t, l.AdvanceDialogue("the-sleeping-roots", "back-one", "root-two"))

	path, _, _ = l.Progress("the-sleeping-roots")
	assert.Equal(t, "root-two", path[len(path)-1], "the early talk does not carry into the stone leg")
	l.NoteTalkedTo(id("StoneRoot"))
	require.NoError(t, l.AdvanceDialogue("the-sleeping-roots", "back-two", "root-three"))
	l.NoteTalkedTo(id("GladeRoot"))
	require.NoError(t, l.AdvanceDialogue("the-sleeping-roots", "back-three", "rooted"))

	_, running, completed := l.Progress("the-sleeping-roots")
	assert.False(t, running)
	assert.True(t, completed)
}

// eliza-sends-me walked off the REAL rows (plan-region-identity.md R2): the
// dinner turn-in hands it over as its trailing offer, the reach stage moves on
// arrival in its own region (read off the quest, never named here), and
// Reinhard's row is the edge out of the stage the arrival lands on.
func TestContent_ElizaSendsMeWalksEndToEnd(t *testing.T) {
	mr, qr := contentRegistries(t)
	rowFor := func(mob, quest string, kind mobs.GrantKind) *mobs.InteractionOption {
		return contentRow(t, mr, mob, quest, kind)
	}

	rowFor("Flora", "eliza-sends-me", mobs.GrantOfferQuest) // Flora hands it over

	q, err := qr.Get("eliza-sends-me")
	require.NoError(t, err)
	region := q.First().Objectives[0].Region

	l := NewLedger(qr)
	require.NoError(t, l.Accept("eliza-sends-me"))
	assert.Equal(t, []string{region}, l.ReachTargets())
	l.NoteReached(region)

	edge := rowFor("Reinhard", "eliza-sends-me", mobs.GrantAdvanceQuest).Grants[0]
	path, _, _ := l.Progress("eliza-sends-me")
	assert.Equal(t, edge.FromStage, path[len(path)-1], "arrival lands where Reinhard's row picks up")
	require.NoError(t, l.AdvanceDialogue("eliza-sends-me", edge.FromStage, edge.ToStage))
	_, running, completed := l.Progress("eliza-sends-me")
	assert.False(t, running)
	assert.True(t, completed)
}

// contentRow is the authored row on mob whose grants carry kind for quest.
func contentRow(t *testing.T, mr mobs.Registry, mob, quest string, kind mobs.GrantKind) *mobs.InteractionOption {
	t.Helper()
	def, err := mr.GetByName(mob)
	require.NoError(t, err)
	for ni := range def.Interaction.Nodes {
		for oi := range def.Interaction.Nodes[ni].Options {
			opt := &def.Interaction.Nodes[ni].Options[oi]
			for _, g := range opt.Grants {
				if g.Kind == kind && g.Quest == quest {
					return opt
				}
			}
		}
	}
	t.Fatalf("%s has no %s row for %s", mob, kind, quest)
	return nil
}

// RT5 R46 (PT-1206 F16): Flora sends the player to Henrik with find-henrik,
// turned in at Henrik (his yellow ? on the map); Henrik offers the stag hunt,
// turned in at Flora. The hunt counts stags alone: talking to Henrik is the
// errand's job now, never an objective of the hunt.
func TestContent_HenrikChainWalksEndToEnd(t *testing.T) {
	mr, qr := contentRegistries(t)

	contentRow(t, mr, "Flora", "find-henrik", mobs.GrantOfferQuest)
	// Her offer node closes once the errand is taken, or she offers it again
	// while it runs and after Henrik's hand-in.
	flora, err := mr.GetByName("Flora")
	require.NoError(t, err)
	gated := false
	for _, n := range flora.Interaction.Nodes {
		for _, o := range n.Options {
			for _, g := range o.Grants {
				if g.Kind != mobs.GrantOfferQuest || g.Quest != "find-henrik" {
					continue
				}
				for _, c := range n.Gate.Conditions {
					gated = gated || (c.Kind == mobs.ConditionQuestAtStage && c.Quest == "find-henrik" && c.Stage == "not_started")
				}
			}
		}
	}
	assert.True(t, gated, "Flora's find-henrik offer node gates on find-henrik not_started")
	l := NewLedger(qr)
	require.NoError(t, l.Accept("find-henrik"))
	edge := contentRow(t, mr, "Henrik", "find-henrik", mobs.GrantAdvanceQuest).Grants[0]
	path, _, _ := l.Progress("find-henrik")
	assert.Equal(t, edge.FromStage, path[len(path)-1], "Henrik's row picks up where the errand starts")
	require.NoError(t, l.AdvanceDialogue("find-henrik", edge.FromStage, edge.ToStage))
	_, running, completed := l.Progress("find-henrik")
	assert.False(t, running)
	assert.True(t, completed)

	contentRow(t, mr, "Henrik", "meat-for-dinner", mobs.GrantOfferQuest)
	contentRow(t, mr, "Flora", "meat-for-dinner", mobs.GrantAdvanceQuest)
	q, err := qr.Get("meat-for-dinner")
	require.NoError(t, err)
	for _, o := range q.First().Objectives {
		assert.NotEqual(t, ObjectiveTalkTo, o.Kind, "the hunt no longer asks for Henrik")
	}
}

// A whole quest walked off the REAL registry, using the REAL authored edge —
// accept, count eight real wolf kills, take the militia leg. The ledger's own
// tests do this against fixtures; what this adds is that the authored numbers and
// stage ids line up with each other, which is the defect an edit actually causes.
func TestContent_TheWolfQuestWalksEndToEnd(t *testing.T) {
	mr, qr := contentRegistries(t)

	wolf, err := mr.GetByName("Wolf")
	require.NoError(t, err)

	l := NewLedger(qr)
	require.NoError(t, l.Accept("wolves-on-the-road"))

	path, running, completed := l.Progress("wolves-on-the-road")
	assert.Equal(t, []string{"thin"}, path, "a fresh character starts at the objective stage")
	assert.True(t, running)
	assert.False(t, completed)

	for i := 0; i < 7; i++ {
		l.NoteKill(wolf.ID)
	}
	_, _, completed = l.Progress("wolves-on-the-road")
	assert.False(t, completed, "seven is not eight")

	l.NoteKill(wolf.ID)
	path, running, _ = l.Progress("wolves-on-the-road")
	assert.Equal(t, []string{"thin", "carry-word"}, path, "the eighth kill advances off the counters alone")
	assert.True(t, running, "and stops at the dialogue stage, waiting for a turn-in row")

	require.NoError(t, l.AdvanceDialogue("wolves-on-the-road", "carry-word", "told-militia"))
	path, running, completed = l.Progress("wolves-on-the-road")
	assert.Equal(t, []string{"thin", "carry-word", "told-militia"}, path, "the journal renders the path walked, not a position (L6)")
	assert.False(t, running)
	assert.True(t, completed)

	assert.False(t, l.MatchesStage("wolves-on-the-road", "told-militia"),
		"a completed quest must not still match its terminal stage, or the other leg's turn-in row stays clickable forever")
	assert.True(t, l.MatchesStage("wolves-on-the-road", mobs.QuestStageCompleted))
}

// F23 / R27 (plan-vertical-slice.md): Young Wolves count for no quest. The
// species wears the Wolf's art, so only its own def id keeps it apart: kills
// are credited by MobID (Ledger.NoteKill), never by the entity type.
func TestContent_YoungWolvesCountForNoQuest(t *testing.T) {
	mr, qr := contentRegistries(t)

	young, err := mr.GetByName("YoungWolf")
	require.NoError(t, err)
	wolf, err := mr.GetByName("Wolf")
	require.NoError(t, err)
	assert.NotEqual(t, wolf.ID, young.ID)
	assert.Equal(t, wolf.Name, young.EntityType, "the Young Wolf reuses the Wolf's art (no wire change)")

	for _, q := range qr.All() {
		for _, s := range q.Stages {
			for _, o := range s.Objectives {
				assert.NotEqual(t, young.ID, o.Target, "quest %q stage %q counts Young Wolves", q.ID, s.ID)
			}
		}
	}
}
