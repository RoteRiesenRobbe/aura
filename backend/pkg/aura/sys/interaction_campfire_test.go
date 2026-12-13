package sys

// The campfire's panel: Bind & Restock, Restock, Fly. Each is a row of its own
// that hands over nothing; what it touches is connection state, through the
// travel seam's Campfire method.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/quests"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// wispPowder is the entry the loader resolves onto the Fly row: the lowest-id
// skill carrying the fly capability (plan-character-entries D3).
var wispPowder = &skills.SkillDefinition{ID: 185, Name: "WispPowder", Category: skills.SkillCategoryCharacter,
	MaxLevel: 1, Capability: skills.CapabilityFly}

// newFlier is a learner holding the fly capability.
func newFlier(level uint32) *fakeLearner {
	l := newLearner(level)
	l.caps = []skills.Capability{skills.CapabilityFly}
	return l
}

// campfireInteraction is the shape campfire.json authors.
func campfireInteraction() *mobs.Interaction {
	row := func(text string, kind mobs.GrantKind) mobs.InteractionOption {
		g := mobs.InteractionGrant{Kind: kind, Line: text + "."}
		if kind == mobs.GrantFly {
			g.Carrier = wispPowder // resolved at load (mapGrant)
		}
		return mobs.InteractionOption{Text: text, Grants: []mobs.InteractionGrant{g}}
	}
	return &mobs.Interaction{
		Range: 0.5,
		Nodes: []mobs.InteractionNode{{
			ID:    "root",
			Lines: []string{"The fire crackles."},
			Options: []mobs.InteractionOption{
				row("Bind & Restock", mobs.GrantBindRestock),
				row("Restock", mobs.GrantRestock),
				row("Fly", mobs.GrantFly),
			},
		}},
	}
}

func TestPresent_CampfireRowsAreAvailableToAFlier(t *testing.T) {
	rows := rowsOf(t, present(campfireInteraction(), newFlier(1), noRows, noTravel), "root")

	require.Len(t, rows, 3)
	for i, text := range []string{"Bind & Restock", "Restock", "Fly"} {
		assert.Equal(t, text, rows[i].Text)
		assert.Equal(t, text+".", rows[i].Reply)
		assert.False(t, rows[i].Locked)
		assert.Equal(t, uint8(0), rows[i].GrantIndex, "a takeable row is never the navigation sentinel")
	}
}

func TestApplyGrant_CampfireRowsAskTheSeam(t *testing.T) {
	tr := &fakeTravel{}
	for option, kind := range []mobs.GrantKind{mobs.GrantBindRestock, mobs.GrantRestock, mobs.GrantFly} {
		_, taught, ok := applyGrant(campfireInteraction(), newFlier(1), noRows, tr, "root", option, 0)
		require.True(t, ok, kind)
		assert.Nil(t, taught, "a campfire row hands over nothing, so there is no unlock banner")
	}
	assert.Equal(t, []mobs.GrantKind{mobs.GrantBindRestock, mobs.GrantRestock, mobs.GrantFly}, tr.campfire)

	_, _, ok := applyGrant(campfireInteraction(), newFlier(1), noRows, noTravel, "root", 0, 0)
	assert.False(t, ok, "no seam, no campfire row")
}

// D3 gate 1: without the capability the Fly row is shown locked, about the
// entry that would open it, with a skill_level wall the client already words;
// it says nothing (Q1/R1). Bind and Restock are untouched.
func TestPresent_TheFlyRowIsLockedWithoutTheCapability(t *testing.T) {
	rows := rowsOf(t, present(campfireInteraction(), newLearner(9), noRows, noTravel), "root")
	require.Len(t, rows, 3)
	assert.False(t, rows[0].Locked)
	assert.False(t, rows[1].Locked)

	fly := rows[2]
	assert.Equal(t, "Fly", fly.Text)
	assert.True(t, fly.Locked)
	assert.Empty(t, fly.Reply, "a locked row is inert and says nothing")
	assert.Empty(t, fly.ReplyID)
	assert.Equal(t, uint16(wispPowder.ID), fly.SkillID, "the hover shows the entry's tooltip")
	assert.Equal(t, []model.LockReason{{Kind: model.LockSkillLevel, Skill: uint16(wispPowder.ID), Value: 1}}, fly.Locks)
}

// D3 gate 1's twin: a crafted click on the locked row is refused silently and
// never reaches the seam.
func TestApplyGrant_TheFlyRowIsRefusedWithoutTheCapability(t *testing.T) {
	tr := &fakeTravel{}
	_, _, ok := applyGrant(campfireInteraction(), newLearner(9), noRows, tr, "root", 2, 0)
	assert.False(t, ok)
	assert.Empty(t, tr.campfire, "the seam is never asked")

	_, _, ok = applyGrant(campfireInteraction(), newLearner(9), noRows, tr, "root", 1, 0)
	assert.True(t, ok, "Restock needs no capability")
}

// The real seam asks the connection state about the fire it stands at, and the
// panel closes with the row.
func TestPortalTravel_CampfireRowClosesTheSession(t *testing.T) {
	fire := CampfireAnchor{ID: "spawnpoint-1", Pos: phy.Vec2f{X: 10, Y: 10}, DwellRadius: 0.75}
	cs := &fakeConnState{fires: []CampfireAnchor{fire}}
	rider := newFakePlayer()
	rider.SetConversingWith(7)

	tr := portalTravel{anchors: cs, rider: rider, from: fire.Pos}
	require.True(t, tr.Campfire(mobs.GrantRestock))
	assert.Equal(t, []mobs.GrantKind{mobs.GrantRestock}, cs.campfireRows)
	assert.Zero(t, rider.ConversingWith(), "every campfire row is a last word")

	// Refused away from a fire: the session stays open and nothing happens.
	rider.SetConversingWith(7)
	away := portalTravel{anchors: cs, rider: rider, from: phy.Vec2f{X: 500}}
	assert.False(t, away.Campfire(mobs.GrantRestock))
	assert.Equal(t, uint64(7), rider.ConversingWith())
	assert.False(t, portalTravel{rider: rider, from: fire.Pos}.Campfire(mobs.GrantRestock), "no anchor seam")
}

// --- the bind quest (plan-playtest-round-2.md RT4 R23) -------------------------------

const warmQuest = "warm"

func warmQuestDef() *quests.QuestDefinition {
	q := &quests.QuestDefinition{ID: warmQuest, Title: "Warm", Level: 1, Stages: []*quests.Stage{
		{ID: "warm", Journal: "Bind at the fire."},
		{ID: "home", Journal: "Back to Flora."},
		{ID: "done", Journal: "Done."},
	}}
	q.NoteDialogueEdgeFrom("warm")
	q.NoteDialogueEdgeFrom("home") // Flora's turn-in
	return q
}

// campfireWithBindQuest is campfire.json plus the quest row that binds: the
// quest op leads, the bind trails it.
func campfireWithBindQuest() *mobs.Interaction {
	in := campfireInteraction()
	in.Nodes[0].Options = append(in.Nodes[0].Options, mobs.InteractionOption{
		Text: "Warm up and make this fire my home",
		Grants: []mobs.InteractionGrant{
			{Kind: mobs.GrantAdvanceQuest, Quest: warmQuest, FromStage: "warm", ToStage: "home", Line: "You warm your hands."},
			{Kind: mobs.GrantBindRestock},
		},
	})
	return in
}

func campfireRowTexts(rows []model.ConversationOption) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Text
	}
	return out
}

func TestPresent_TheBindQuestRowReplacesThePlainBindRowWhileItsStageRuns(t *testing.T) {
	p := newQuestLearner(t, 1, warmQuestDef())

	before := rowsOf(t, present(campfireWithBindQuest(), p, noRows, noTravel), "root")
	assert.Equal(t, []string{"Bind & Restock", "Restock", "Fly"}, campfireRowTexts(before),
		"quest not taken: the plain rows, no quest row")

	require.NoError(t, p.ledger.Accept(warmQuest))
	during := rowsOf(t, present(campfireWithBindQuest(), p, noRows, noTravel), "root")
	assert.Equal(t, []string{"Restock", "Fly", "Warm up and make this fire my home"}, campfireRowTexts(during),
		"while the stage runs the quest row stands in for Bind & Restock")
}

func TestApplyGrant_TheBindQuestRowAdvancesAndBinds(t *testing.T) {
	p := newQuestLearner(t, 1, warmQuestDef())
	require.NoError(t, p.ledger.Accept(warmQuest))
	tr := &fakeTravel{}

	reply, _, ok := applyGrant(campfireWithBindQuest(), p, noRows, tr, "root", 3, 0)

	require.True(t, ok)
	assert.Equal(t, "You warm your hands.", reply, "the reply is the quest grant's line")
	assert.Equal(t, []mobs.GrantKind{mobs.GrantBindRestock}, tr.campfire, "taking it binds")
	path, running, _ := p.ledger.Progress(warmQuest)
	assert.True(t, running)
	assert.Equal(t, []string{"warm", "home"}, path, "and moves the quest on")

	_, _, ok = applyGrant(campfireWithBindQuest(), p, noRows, tr, "root", 3, 0)
	assert.False(t, ok, "a second click finds the stage gone and binds nothing")
	assert.Len(t, tr.campfire, 1)
}
