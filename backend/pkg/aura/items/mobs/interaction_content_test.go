package mobs

// Content pin for the merged NPCs (plan-entity-model.md chunk 3a).
//
// This is the "zero behaviour change" proof. The teaching order and the level
// gates below are transcribed from api/zones/world.json's `npcs` section as it
// stood at HEAD 052244d5, immediately before the migration deleted it — so if
// a grant, a level or an ordering moved during the move from zone entry to mob
// definition, this test says so and the git history says what it used to be.
//
// It is a pin, not a rule: authoring a fifteenth NPC means adding a line here.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	amobs "github.com/RoteRiesenRobbe/aura/pkg/api/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// The 14 world NPCs that carry an interaction.
//
// ⚑ This used to be a map of name → the exact teaching payload each NPC had
// before the 3a migration, and a companion test asserted the grants had not
// moved. That pin was RETIRED 2026-07-29 (PO): it had done its job — it proved
// the zone-entry → mob-definition move (3a) and the flat-option → tree move
// (3b-ii) were payload-preserving — and content has since deliberately moved
// past it (`3b1b3ef6` gave the Hermit Calm@10 and CharmBeast@10), so from then
// on it only reported that authoring had happened. The census below is the part
// that still earns its keep: it says WHO can talk, which no other test does.
var expectedConversants = []string{
	"Reinhard", "Hermit", "Lamplighter", "Dog", "Miner", "CityGuard",
	"VillageHealer", "FrontCaptain", "Shaman", "Wanderer",
	"LamplessTraveller", // pure flavour, and that is a first-class case
	"TownCrier",
	"ForestSign", // a sign-post: lore only
	"Emberkeeper",
	// The ascension site (plan-ascension.md §12.4 step 1). An object that
	// talks, on the ForestSign shape, and the ONLY conversant whose greeting is
	// gated on a level: below the cap it is a preview, at the cap it is the
	// stone (§4.2). Its reward rows are generated, not authored, so it stays a
	// two-node lore tree in the content until step 3.
	"AscensionStone",
	// The SECOND ascension site (plan-ascension-sites.md C1). It exists to be
	// priced differently from the one above — level 25 and a finished "Thin the
	// Orc Line", where the village stone asks for level 30 — which is what D1
	// made possible by retiring the global entry rule. ⚑ Its being a second
	// conversant of the same shape is the point: sites are ordinary content now,
	// so this list is expected to grow.
	"FrontAscensionStone",
	// The memorial (plan-ascension.md D11, C3 step 6). The second object that
	// talks and the second consumer of the generated-row hook, and the only
	// conversant in the world whose rows come from the DATABASE rather than from
	// content. Deliberately UNGATED (P26): reading the names of the dead is not
	// a reward, so unlike the stone beside it there is nothing to qualify for.
	"MemorialStone",
	// ⭐ THE FIRST CONVERSANT THAT IS NEVER PLACED IN A ZONE (plan-portal-spells.md
	// C1): every name above it stands somewhere in `api/zones/`, while the portal
	// is spawned at runtime by the OpenPortal cooldown and dies with its TTL. It
	// is here because this census asks who CAN talk, which is a property of the
	// definition and not of where the world puts it - and it is also the only
	// conversant whose rows can be locked by something outside the content: its
	// travel row needs the OWNER's campfire anchor to resolve.
	"PortalHome",
	// The campfire menu (PO 2026-10-20): the first STRUCTURE conversant. It is
	// placed from zone.campfires, not spawns, and its three rows hand the press
	// to the connection state (bind, restock, open the departure board).
	"Campfire",
	// The second one, and the pair's other direction (plan-portal-spells.md C2):
	// PullThrough places this at the caster's bound fire and its row delivers to
	// the caster's LIVE position. Its travel row is locked by something outside
	// the content too, but a different something - not an anchor lookup, but
	// whether the owner is still a player in the world at all.
	"PortalSummon",
	// The two ends of a passage (plan-underworld.md U3), and the first
	// conversants whose travel rows resolve against NOTHING TO DO WITH A PLAYER:
	// both portals above lead wherever their owner is anchored, while these lead
	// to a named point in a zone file. Which is also why they are the first
	// conversants that work with no owner at all.
	//
	// ⚑ Neither is placed in any zone yet. The census asks who CAN talk, which
	// is a property of the definition - the same reason the portals are listed -
	// and world.CrossValidateTravelAnchors warns at boot until a zone places them.
	"CaveMouth",

	// The north pasture (content-zone-design-guide.md §2.4, the "teaches neutral"
	// POI). The Shepherd offers and turns in `back-to-the-pen` (plan-herding.md
	// H2; it replaced `the-strays`, R7). The three named sheep are herd animals
	// its second stage asks for, and they still talk: one node, no options, and
	// talking is optional (R16).
	//
	// ⚑ THREE DEFINITIONS RATHER THAN ONE WITH count 3, and the reason is
	// structural: talk_to is keyed by the DEFINITION id, never the spawn, so
	// three spawns of one definition are one key and a count would be satisfied
	// by the first. See api/mobs/baabara.json.
	//
	// ⭐ THE GENERIC `Sheep` IS DELIBERATELY ABSENT FROM THIS LIST. It authors no
	// interaction at all, so the three named strays are the only sheep that
	// answer — which is how the player finds them. A flock member turning up
	// here later would mean someone gave the scenery a voice and quietly broke
	// that search.
	//
	// All four are unattackable by the standing two knobs, which is what makes
	// that quest zero-combat by construction rather than by convention.
	"Hans",
	"Baabara",
	"Woolliam",
	"Lambert",
	// Reinhard's wife, the Miller's old spawn re-cast as a bark NPC when the
	// quest sheet (2026-10-13) moved his quests to Reinhard.
	"ReinhardsWife",
	// The farmland's flavour NPC, and the only conversant in the game that asks
	// for nothing: one root node, no options — the baabara.json terminal-node
	// shape. The Farmer beside him already carries two quests and a teaching.
	// ⭐ He is also the first conversant that WALKS (speed 0.7 on a waypoint
	// route), which is why the census below is worth re-reading: every other
	// entry here authors speed 0, and nothing in this file requires that.
	"Farmhand",
	// ⭐ THE OPENING CAST (content-zone-design-guide.md §2.0, re-cast by the
	// quest sheet 2026-10-13). Farmer Flora offers and turns in
	// `ready-for-harvest` and `meat-for-dinner`; her husband Henrik and Benjamin
	// carry NO quest rows, because the quests reach them through `talk_to`
	// objectives: opening the panel IS the objective. Each teaches instead
	// (Wild, Harvest).
	//
	// ⚑ Benjamin is the first conversant in the game the player cannot skip: a
	// Beet authors the Turnip's harvest lock, so the beet objective is
	// unfinishable until Harvest is learned — from him, or from Reinhard down
	// the road, which is the only thing keeping a lost Benjamin from
	// soft-locking the opening.
	"Flora",
	"Henrik",
	"Benjamin",
	// The quest sheet's newcomers (2026-10-13): Herbalist Lionett gives
	// `a-healthy-brew`, Tobias at the Wanderer's fire ends `a-lost-shipment`,
	// and the Governor of Dionsburg turns in `he-who-cried-wolf`.
	"Lionett",
	"Tobias",
	"Governor",
	// Grandfather Knot (docs/plan-grandfather-knot.md) offers and turns in
	// `clear-the-grove`, then `the-sleeping-roots`, whose talk_to targets are
	// his three sleeping roots, one definition each for the sheep's reason
	// (talk_to keys the definition).
	"GrandfatherKnot",
	"StreamRoot",
	"StoneRoot",
	"GladeRoot",
	// Talkable remains (EntityType Remains): DeadCarter is lore at the
	// farmland's burnt cart, FallenTraveller (Woodcutter 1) the talk_to target of
	// Fritz's `the-lost-friend`.
	"DeadCarter",
	"FallenTraveller",
	// The Deep Woods (content-zone-2-woodland.md §3.5): Fritz, foreman of the
	// woodcutters, gives most of its quests; Woodcutter 2 (the captive) and 3
	// (the market) teach Hatchet; Gnome 1 takes the shipment and hands out the
	// lamp oil.
	"Fritz",
	"Woodcutter2",
	"Woodcutter3",
	"Gnome1",
	// Sorrowfen (content-zone-7-swamp.md §2.2): Hedda the picker and Fennick the
	// gnome carry quests A and B, Captain Brack quest C with his deckhands for
	// colour, and the SunkChest is quest C's talk_to target (a talking object).
	"Hedda",
	"Fennick",
	"CaptainBrack",
	"PirateDeckhand",
	// The vertical slice (plan-vertical-slice.md PF2, F29): Pickaxe's second
	// teacher, outside the Anvilguard Forge.
	"MinerGuildAssociate",
	"SunkChest",
	// The vertical slice's SH (plan-vertical-slice.md §5.6, R38): the nature
	// trainer in Dionsburg, beside the Emberkeeper.
	"CircleDruid",
	// The vertical slice's VS2 (plan-vertical-slice.md): the playtest border
	// sign, a talking object that calls out on approach (ambient).
	"PlaytestBorder",
	// RT5 R51 (PT-1206 F32): every friendly placed actor talks. The farm's
	// plain Sheep says one line; CitySoldier is the talkable twin of the
	// fighting ArmySoldier, which stays mute because a conversant is unattackable.
	"Sheep",
	"CitySoldier",
	// RT5 R52 (PT-1206 F65): High Priest Caspian teaches heals in St. Dion's
	// Cathedral.
	"Caspian",
}

func conversants(t *testing.T) map[string]*MobDefinition {
	t.Helper()
	found := map[string]*MobDefinition{}
	for _, def := range contentRegistry(t).Mobs() {
		if def.Interaction != nil {
			found[def.Name] = def
		}
	}
	return found
}

func TestContent_ConversantCensus(t *testing.T) {
	found := conversants(t)

	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	assert.ElementsMatch(t, expectedConversants, names, "exactly the merged NPCs carry an interaction")
}

// plan-character-entries D12: flight is earnable in play, not only at a stone.
// Some conversation row teaches an entry carrying the fly capability (today the
// Light Feet chain's last turn-in). Derived from the skill, never by its name.
func TestContent_TheFlyCapabilityIsTaughtInPlay(t *testing.T) {
	var teachers []string
	for name, def := range conversants(t) {
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				for _, g := range opt.Grants {
					if g.Kind == GrantTeachSkill && g.Skill != nil && g.Skill.Capability == skills.CapabilityFly {
						teachers = append(teachers, name+"/"+node.ID)
					}
				}
			}
		}
	}
	assert.NotEmpty(t, teachers, "no NPC or quest row teaches a fly carrier: only an heir could ever fly")
}

// Every grant an NPC hands out is fully resolved FOR ITS KIND. This is the part
// of the retired teaching-order pin that was never about the migration: an
// unresolved skill or a half-authored payload is a load-time defect at any point
// in the content's life, whereas WHICH skills an NPC teaches is authoring the PO
// changes on purpose.
//
// ⚑ It used to assert every grant was a teach_skill. C2 relaxed that: the quest
// vocabulary makes three more kinds legal, and C4 authors them. What survives is
// the invariant that actually catches defects — each kind carries exactly the
// payload its runtime case reads, and nothing is left nil for the player who
// clicks the row nobody tested.
func TestContent_EveryGrantIsResolvedForItsKind(t *testing.T) {
	found := conversants(t)
	require.NotEmpty(t, found)

	for name, def := range found {
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				for _, g := range opt.Grants {
					switch g.Kind {
					case GrantTeachSkill:
						assert.NotNil(t, g.Skill, "%s: the skill must be resolved at load", name)
						assert.Empty(t, g.Quest, "%s: a teach carries no quest", name)
					case GrantOfferQuest:
						assert.NotEmpty(t, g.Quest, "%s", name)
						assert.Nil(t, g.Skill, "%s: a quest grant resolves no skill", name)
					case GrantAdvanceQuest:
						assert.NotEmpty(t, g.Quest, "%s", name)
						assert.NotEmpty(t, g.FromStage, "%s: the edge is the row", name)
						assert.NotEmpty(t, g.ToStage, "%s: the edge is the row", name)
					case GrantXP:
						assert.NotZero(t, g.XP, "%s", name)
					case GrantTravelTo:
						// ⭐ THE ONE KIND THAT HANDS OVER NOTHING
						// (plan-portal-spells.md D3), so the invariant is the
						// mirror image of the four above: a resolved destination
						// and every payload field empty. An unresolved mode is
						// the defect this catches - a portal that swallows the
						// keypress and moves nobody.
						assert.NotEmpty(t, g.Travel, "%s: the destination mode must resolve at load", name)
						assert.Nil(t, g.Skill, "%s: travel teaches nothing", name)
						assert.Empty(t, g.Quest, "%s: travel drives no quest", name)
						assert.Zero(t, g.XP, "%s: travel pays nothing", name)
					case GrantBindRestock, GrantRestock, GrantFly:
						// The campfire rows: the connection state does the work,
						// so like travel they carry no payload at all. The Fly row
						// names the entry that opens it (plan-character-entries
						// D3), which it never hands over.
						if g.Kind == GrantFly {
							require.NotNil(t, g.Carrier, "%s: the Fly row names its entry", name)
							assert.Equal(t, skills.CapabilityFly, g.Carrier.Capability, "%s: the Fly row names a fly carrier", name)
						} else {
							assert.Nil(t, g.Carrier, "%s: a campfire row names no entry", name)
						}
						assert.Nil(t, g.Skill, "%s: a campfire row teaches nothing", name)
						assert.Empty(t, g.Quest, "%s: a campfire row drives no quest", name)
						assert.Zero(t, g.XP, "%s: a campfire row pays nothing", name)
					default:
						t.Errorf("%s: grant kind %q has no content invariant — add one here", name, g.Kind)
					}
				}
			}
		}
	}
}

// Every node still says something — the rule that used to live in the zone
// validator ("must have teachings or lore lines"), now applied to each node
// rather than to the one node an NPC used to have. A branch that lands on an
// empty screen is the panel-era version of a mute NPC.
func TestContent_EveryConversantSpeaks(t *testing.T) {
	for name, def := range conversants(t) {
		for _, node := range def.Interaction.Nodes {
			grants := 0
			for _, opt := range node.Options {
				grants += len(opt.Grants)
			}
			assert.True(t, len(node.Lines) > 0 || grants > 0,
				"%s: node %q says nothing at all", name, node.ID)
		}
	}
}

// D23's three original authored trees, still the ones the in-game pass looks
// at first. ⚑ Since conversation-journal Q4 EVERY conversant is authored to
// R1's tree shape (greeting at root, teachings behind named rows, quests
// behind their own rows) — the nameless multi-grant option D17 auto-expands is
// no longer authored anywhere, so that presenter path is covered only by the
// unit tests beside it.
func TestContent_AuthoredTrees(t *testing.T) {
	found := conversants(t)

	for _, name := range []string{"Emberkeeper", "TownCrier", "Wanderer"} {
		require.Greater(t, len(found[name].Interaction.Nodes), 1,
			"%s is one of D23's authored trees", name)
	}

	// The TownCrier was the NPC D18 exists for (it called out as you passed).
	// The POs removed the hail (plan-vertical-slice.md F13): no conversant
	// carries ambient lines now; the field and its presenter stay, covered by
	// their unit tests. The greeting inside the dialogue stays. The one walk-by
	// line since is the playtest border sign's (plan-vertical-slice.md VS2,
	// PO 2026-12-06): it exists to call out "END OF PLAYTEST AREA".
	assert.NotEmpty(t, found["PlaytestBorder"].Interaction.Ambient,
		"the playtest border calls out as you approach (VS2)")
	for name, def := range found {
		if name == "PlaytestBorder" {
			continue
		}
		assert.Empty(t, def.Interaction.Ambient,
			"%s calls out as you pass; F13 removed the game's only walk-by line", name)
	}
	assert.Greater(t, len(found["TownCrier"].Interaction.Nodes), 1,
		"the TownCrier keeps its conversation behind the key")

	// D22: the Wanderer is the one conversant that moves, so the hold is
	// provable in-game rather than shipped blind.
	assert.Greater(t, found["Wanderer"].Factors.Speed, float32(0),
		"the Wanderer must actually walk, or D22's hold is exercised by nothing")
	assert.Greater(t, found["Wanderer"].Factors.WanderRadius, float32(0))
}

// D18: nothing speaks unprompted, and that is no longer an authored value —
// it is the only behaviour there is. This inverts 3b-i's
// TestContent_EveryConversantWaitsForTheKey, which pinned the opposite.
//
// ⚑ The check is on the RAW JSON, not the loaded definition. That used to be
// load-bearing because the mob loader was the one loader without
// DisallowUnknownFields, so a stale `"trigger"` would have been silently
// ignored; R1 closed that gap (definitions.go:296) and the loader also carries a
// tombstone, so an authored trigger now fails boot twice over. What the raw probe
// still buys is the DIAGNOSIS: a loader failure fails every test that touches
// contentRegistry at once, whereas this one names the file.
func TestContent_NoConversantAuthorsTheRetiredTrigger(t *testing.T) {
	entries, err := amobs.Mobs.ReadDir(".")
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := amobs.Mobs.ReadFile(e.Name())
		require.NoError(t, err)

		var probe struct {
			Interaction *struct {
				Trigger string `json:"trigger"`
			} `json:"interaction"`
		}
		require.NoError(t, json.Unmarshal(raw, &probe), e.Name())
		if probe.Interaction != nil {
			assert.Empty(t, probe.Interaction.Trigger,
				"%s still authors interaction.trigger — retired in 3b-ii (D18)", e.Name())
		}
	}
}

// L26: talk range is what a conversation is torn down by now, not merely what
// lights a badge, so every conversant authors a real one rather than inheriting
// the 1.0 aggro radius it happened to be placed with.
func TestContent_EveryConversantAuthorsTalkRange(t *testing.T) {
	for name, def := range conversants(t) {
		if name == "Campfire" {
			continue // its range IS the bind circle, pinned in cmd/aurad/campfire_test.go
		}
		assert.Greater(t, def.Interaction.Range, float32(1.0),
			"%s: an unauthored range falls back to aggroRadius, which is too tight to stand in", name)
	}
}

// The two knobs that keep a merged NPC unattackable (D5). Both are authored, so
// this is the pin that catches a content edit quietly making one killable —
// the behavioural half is pinned in model/mob and sys.
func TestContent_ConversantsAreUnattackableAndSensed(t *testing.T) {
	const layerAction = 2

	for name, def := range conversants(t) {
		// The campfire authors no faction (aurad sets it aligned at spawn) and
		// its Viewport-only body is unreachable, which the layer check holds.
		if name != "Campfire" {
			assert.True(t, def.FriendlyToPlayers, "%s: player damage must skip it", name)
		}
		assert.Zero(t, def.Body.CollisionLayer&layerAction,
			"%s: a body on the Action layer is aura-targetable by everything", name)
		assert.Zero(t, def.Factors.XPFactor, "%s: an NPC is not prey", name)
		assert.Greater(t, def.SenseRadius(), float32(0),
			"%s: a conversant nobody can reach is a mute NPC", name)
	}
}
