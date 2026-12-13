package sys

// The two-row quest shape against the REAL content (plan-quest-dialogue.md C2,
// D11): Reinhard's rats, walked through present() and applyGrant at every quest
// state. The engine rules this leans on (the show-rule, the dead-end prune) are
// pinned elsewhere; this pins that the authored file composes them into the
// shape the manual names as the norm.
//
// ⚑ It reads the EMBEDDED content: run `make -C backend cp-defs` after editing
// api/mobs/reinhard.json, or this judges the previous copy.

import (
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
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/quests"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// embeddedEnglish is the embedded api/lang/en: the shipped content files keep
// only structure and ids, and are read with their English (plan-localization.md D27).
var embeddedEnglish = lang.EnglishFrom(alang.Lang)

// contentRegistries loads the embedded mobs and quests the way the server does.
func contentRegistries(t *testing.T) (mobs.Registry, quests.Registry) {
	t.Helper()
	fr, err := factions.RegistryFromFS(afactions.Factions)
	require.NoError(t, err)
	sr, err := skills.RegistryFromFS(lang.EnglishFS(askills.Skills, lang.DomainSkill, embeddedEnglish), fr)
	require.NoError(t, err)
	mr, err := mobs.RegistryFromFS(sr, fr, curve.Default(), lang.EnglishFS(amobs.Mobs, lang.DomainMob, embeddedEnglish))
	require.NoError(t, err)
	qr, err := quests.RegistryFromFS(lang.EnglishFS(aquests.Quests, lang.DomainQuest, embeddedEnglish), mr)
	require.NoError(t, err)
	_, err = quests.CrossValidate(mr, qr)
	require.NoError(t, err)
	return mr, qr
}

func optionTexts(rows []model.ConversationOption) []string {
	texts := make([]string, 0, len(rows))
	for _, r := range rows {
		texts = append(texts, r.Text)
	}
	return texts
}

const (
	ratsQuest    = "giant-rats-in-the-barn"
	ratsOffer    = "Rats in the barn"
	ratsProgress = "About the rats in the barn..."
	ratsAccept   = "I'll do it."
	ratsTurnIn   = "I've killed the rats."
	ratsOnIt     = "Any assistance for the task?"
	ratsMore     = "Tell me more about rats."
)

func TestContent_ReinhardsRatsQuestSwapsItsRootRow(t *testing.T) {
	mr, qr := contentRegistries(t)
	reinhard, err := mr.GetByName("Reinhard")
	require.NoError(t, err)
	rat, err := mr.GetByName("GiantRat")
	require.NoError(t, err)
	in := reinhard.Interaction

	p := newLearner(2)
	p.ledger = quests.NewLedger(qr)

	root := func() []string { return optionTexts(rowsOf(t, present(in, p, noRows, noTravel), "root")) }
	progress := func() []string {
		return optionTexts(rowsOf(t, present(in, p, noRows, noTravel), "rats_running"))
	}
	click := func(nodeID, text string) {
		t.Helper()
		for _, r := range rowsOf(t, present(in, p, noRows, noTravel), nodeID) {
			if r.Text == text {
				_, _, ok := applyGrant(in, p, noRows, noTravel, nodeID, int(r.OptionIndex), int(r.GrantIndex))
				require.True(t, ok, "click %q on %q", text, nodeID)
				return
			}
		}
		t.Fatalf("no row %q on %q", text, nodeID)
	}

	// Not started: the offer row only, and the offer node holds nothing but Accept.
	assert.Contains(t, root(), ratsOffer)
	assert.NotContains(t, root(), ratsProgress, "the progress node has nothing to show yet")
	assert.Equal(t, []string{ratsAccept},
		optionTexts(rowsOf(t, present(in, p, noRows, noTravel), "rats")), "the offer node is brief + Accept")

	// Killing: the root row swaps.
	click("rats", ratsAccept)
	assert.NotContains(t, root(), ratsOffer, "the offer row leaves with the accept")
	assert.Contains(t, root(), ratsProgress)
	assert.Equal(t, []string{ratsOnIt, ratsMore}, progress(), "while killing: the stage answer and the question")

	// Rats dead: the report stage brings the turn-in and retires "I am on it."
	for i := 0; i < 8; i++ {
		p.ledger.NoteKill(rat.ID)
	}
	assert.Equal(t, []string{ratsTurnIn, ratsMore}, progress(), "at the report stage: the turn-in and the question")

	// Completed: the question is gated `running`, so the progress node empties
	// and its root row leaves with the turn-in (D15, PO 2026-10-07: the norm for
	// most quests). Neither row comes back.
	click("rats_running", ratsTurnIn)
	_, running, completed := p.ledger.Progress(ratsQuest)
	require.True(t, completed && !running)
	assert.NotContains(t, root(), ratsOffer)
	assert.NotContains(t, root(), ratsProgress, "the progress row leaves at the turn-in")
	assert.Empty(t, progress())
}

// An abandon puts the quest back to not started: the offer row returns, and the
// progress row leaves with the running band.
func TestContent_ReinhardsRatsQuestAbandonBringsTheOfferBack(t *testing.T) {
	mr, qr := contentRegistries(t)
	reinhard, err := mr.GetByName("Reinhard")
	require.NoError(t, err)
	in := reinhard.Interaction

	p := newLearner(2)
	p.ledger = quests.NewLedger(qr)
	require.NoError(t, p.ledger.Accept(ratsQuest))
	require.NoError(t, p.ledger.Abandon(ratsQuest))

	root := optionTexts(rowsOf(t, present(in, p, noRows, noTravel), "root"))
	assert.Contains(t, root, ratsOffer)
	assert.NotContains(t, root, ratsProgress)
}

// The two-row shape on EVERY quest (plan-quest-dialogue.md C3, L5): for each
// node holding a quest's turn-in, the rows leading there are absent before the
// accept, present at the working stage and at the report stage, and gone after
// the turn-in; the rows leading to the quest's offer node show only before the
// accept. A turn-in on an entry node (a node no row leads to) is the old
// one-node shape's leftover, or a giver that skipped the progress row.
//
// Exempt by name, each a PO ruling: the Grandfather Knot's two quests keep their
// flow (D13); `eliza-sends-me` has no brief and turns in on Reinhard's root
// (D17); `wolves-on-the-road` turns in on root at two NPCs that did not give it
// (D18; its giver, the Town Crier, is walked by the offer half);
// `he-who-cried-wolf` is carried from its giver Hans to the Town Crier and
// turned in by the Governor, who did not give it (the same foreign shape; Hans
// is walked by the offer half); `village-welcome` is the Hermit's handoff to
// Flora, turned in on her root like `eliza-sends-me` (PO 2026-10-25; the Hermit
// is walked by the offer half); `oil-for-the-lamps` has a mid-quest step at the
// gnome (fetch → bring) besides the Lamplighter's turn-in, and two givers who
// both walk the offer half (content-zone-2-woodland.md §3.8).
var twoRowExempt = map[string]bool{
	"clear-the-grove":    true,
	"the-sleeping-roots": true,
	"eliza-sends-me":     true,
	"wolves-on-the-road": true,
	"he-who-cried-wolf":  true,
	"village-welcome":    true,
	"oil-for-the-lamps":  true,
}

// twoRowExemptSite exempts one turn-in SITE rather than a whole quest: the
// fire's bind row of `warm-by-the-fire` is the step itself and must stand on
// the fire's only node, glowing in its panel (plan-playtest-round-2.md RT4
// R23, PO 2026-12-13). Flora's turn-in of the same quest keeps the shape.
var twoRowExemptSite = map[string]bool{
	"Campfire/warm-by-the-fire": true,
}

// walkedByOfferHalf names the exempt quests whose giver still walks the offer
// half of the two-row shape.
var walkedByOfferHalf = map[string]bool{
	"wolves-on-the-road": true,
	"he-who-cried-wolf":  true,
	"village-welcome":    true,
	"oil-for-the-lamps":  true,
}

type questSite struct {
	mob    *mobs.MobDefinition
	nodeID string
	grant  mobs.InteractionGrant
}

// questSites finds every node carrying a quest grant of the given kind, and
// which nodes are entry nodes (no authored row leads to them).
func questSites(mr mobs.Registry, kind mobs.GrantKind) ([]questSite, map[*mobs.MobDefinition]map[string]bool) {
	var sites []questSite
	entries := map[*mobs.MobDefinition]map[string]bool{}
	for _, m := range mr.Mobs() {
		if m.Interaction == nil {
			continue
		}
		led := map[string]bool{}
		for _, n := range m.Interaction.Nodes {
			for _, o := range n.Options {
				if o.Next != "" {
					led[o.Next] = true
				}
			}
		}
		entries[m] = map[string]bool{}
		for _, n := range m.Interaction.Nodes {
			if !led[n.ID] {
				entries[m][n.ID] = true
			}
			for _, o := range n.Options {
				for _, g := range o.Grants {
					if g.Kind == kind {
						sites = append(sites, questSite{mob: m, nodeID: n.ID, grant: g})
					}
				}
			}
		}
	}
	return sites, entries
}

// rowsInto reports whether any presented row, on any presented node, leads to
// nodeID: that is the root row the dead-end prune keeps or takes away, whichever
// entry node (Eliza's root_fed, the traveller's root_lit) is speaking.
func rowsInto(c *model.Conversation, nodeID string) bool {
	for _, n := range c.Nodes {
		for _, o := range n.Options {
			if o.Next == nodeID {
				return true
			}
		}
	}
	return false
}

func TestContent_EveryQuestTurnsInBehindAProgressRow(t *testing.T) {
	mr, qr := contentRegistries(t)
	turnIns, entries := questSites(mr, mobs.GrantAdvanceQuest)
	require.NotEmpty(t, turnIns)

	for _, s := range turnIns {
		q, err := qr.Get(s.grant.Quest)
		require.NoError(t, err)
		if twoRowExempt[q.ID] {
			continue
		}
		name := s.mob.Name + "/" + q.ID
		if twoRowExemptSite[name] {
			continue
		}
		t.Run(name, func(t *testing.T) {
			in := s.mob.Interaction
			require.False(t, entries[s.mob][s.nodeID],
				"the turn-in sits on entry node %q: move it to a progress node behind an \"About the ...\" row", s.nodeID)

			p := newLearner(30)
			p.ledger = quests.NewLedger(qr)
			shows := func() bool { return rowsInto(present(in, p, noRows, noTravel), s.nodeID) }

			assert.False(t, shows(), "before the accept the progress row is hidden")

			require.NoError(t, p.ledger.Accept(q.ID))
			assert.True(t, shows(), "at the working stage the progress row shows (author \"I am on it.\" gated on the stage)")

			p.ledger.Restore(quests.LedgerState{Quests: map[string]quests.Progress{
				q.ID: {Path: []string{q.Stages[0].ID, s.grant.FromStage}, Running: true},
			}})
			require.True(t, p.ledger.MatchesStage(q.ID, s.grant.FromStage))
			require.True(t, shows(), "at the report stage the progress row shows")

			click := func() {
				for _, r := range rowsOf(t, present(in, p, noRows, noTravel), s.nodeID) {
					if r.GrantIndex == 0 && in.Nodes[nodeIndex(t, in, s.nodeID)].Options[r.OptionIndex].Grants[0].Quest == q.ID {
						_, _, ok := applyGrant(in, p, noRows, noTravel, s.nodeID, int(r.OptionIndex), int(r.GrantIndex))
						require.True(t, ok)
						return
					}
				}
				t.Fatalf("no turn-in row presented on %q", s.nodeID)
			}
			click()
			_, running, completed := p.ledger.Progress(q.ID)
			require.True(t, completed && !running)
			assert.False(t, shows(), "after the turn-in the progress row is gone (D15/D16)")
		})
	}
}

func TestContent_EveryQuestOfferRowLeavesWithTheAccept(t *testing.T) {
	mr, qr := contentRegistries(t)
	offers, entries := questSites(mr, mobs.GrantOfferQuest)
	require.NotEmpty(t, offers)

	for _, s := range offers {
		q, err := qr.Get(s.grant.Quest)
		require.NoError(t, err)
		if twoRowExempt[q.ID] && !walkedByOfferHalf[q.ID] {
			continue
		}
		t.Run(s.mob.Name+"/"+q.ID, func(t *testing.T) {
			in := s.mob.Interaction
			require.False(t, entries[s.mob][s.nodeID], "the offer sits on entry node %q", s.nodeID)

			p := newLearner(30)
			p.ledger = quests.NewLedger(qr)
			shows := func() bool { return rowsInto(present(in, p, noRows, noTravel), s.nodeID) }

			// A quest chained behind another gates its offer node on the
			// earlier quest's completion (manual §6, "Gating one quest on
			// another"): complete those prerequisites first.
			done := map[string]quests.Progress{}
			for _, c := range in.Nodes[nodeIndex(t, in, s.nodeID)].Gate.Conditions {
				if c.Kind == mobs.ConditionQuestAtStage && c.Stage == mobs.QuestStageCompleted {
					done[c.Quest] = quests.Progress{Path: []string{"done"}, Completed: true}
				}
			}
			if len(done) > 0 {
				p.ledger.Restore(quests.LedgerState{Quests: done})
			}

			assert.True(t, shows(), "before the accept the offer row shows")
			require.NoError(t, p.ledger.Accept(q.ID))
			assert.False(t, shows(), "the offer row leaves with the accept: the offer node holds only Accept")
		})
	}
}

func nodeIndex(t *testing.T, in *mobs.Interaction, id string) int {
	t.Helper()
	for i, n := range in.Nodes {
		if n.ID == id {
			return i
		}
	}
	t.Fatalf("no node %q", id)
	return -1
}

// The Town Crier gives `wolves-on-the-road` but turns it in nowhere (D18: the
// City Guard and the Shaman take it on root), so the turn-in walk never sees
// his progress row: it shows while the wolves are hunted, and leaves when the
// word is to be carried elsewhere.
func TestContent_TheCriersWolvesRowLastsTheHunt(t *testing.T) {
	mr, qr := contentRegistries(t)
	crier, err := mr.GetByName("TownCrier")
	require.NoError(t, err)
	in := crier.Interaction

	p := newLearner(30)
	p.ledger = quests.NewLedger(qr)
	shows := func() bool { return rowsInto(present(in, p, noRows, noTravel), "wolves_running") }

	assert.False(t, shows(), "before the accept")
	require.NoError(t, p.ledger.Accept("wolves-on-the-road"))
	assert.True(t, shows(), "while the wolves are hunted")
	p.ledger.Restore(quests.LedgerState{Quests: map[string]quests.Progress{
		"wolves-on-the-road": {Path: []string{"thin", "carry-word"}, Running: true},
	}})
	assert.False(t, shows(), "once the word goes to the Guard or the Shaman")
}

// plan-quest-giver-markers.md C2 against the REAL content: a fresh level-1
// character has nothing running, so every marker is a `!`, and its level is
// the level of a quest that giver really offers.
func TestContent_AFreshCharacterSeesOnlyOffers(t *testing.T) {
	mr, qr := contentRegistries(t)
	p := newLearner(1)
	p.ledger = quests.NewLedger(qr)

	ms := QuestMarkers(mr.Mobs(), p, curve.DefaultKillXP())
	require.NotEmpty(t, ms, "the opening arc offers something at level 1")
	for _, m := range ms {
		def, err := mr.Get(m.Mob)
		require.NoError(t, err)
		assert.Equal(t, model.QuestMarkerOffer, m.Kind, "%s: nothing is running yet", def.Name)

		offered := map[int]bool{}
		for _, node := range def.Interaction.Nodes {
			for _, opt := range node.Options {
				if len(opt.Grants) > 0 && opt.Grants[0].Kind == mobs.GrantOfferQuest {
					q, err := qr.Get(opt.Grants[0].Quest)
					require.NoError(t, err)
					offered[q.Level] = true
				}
			}
		}
		assert.True(t, offered[m.Level], "%s: level %d is one of its offers' levels %v", def.Name, m.Level, offered)
	}
}

// The lamp oil's two ways in and its gate (content-zone-2-woodland.md §3.8):
// the gnome offers oil-for-the-lamps only once the stolen shipment is done, and
// that offer lands the quest on `bring` (an offer_quest with a toStage). A
// player who took it from the Lamplighter instead gets the oil at the gnome if
// they delivered the shipment OR are level 7, never otherwise.
func TestContent_GnomeOilEntriesAndGate(t *testing.T) {
	mr, qr := contentRegistries(t)
	gnome, err := mr.GetByName("Gnome1")
	require.NoError(t, err)
	in := gnome.Interaction
	shipmentDone := quests.LedgerState{Quests: map[string]quests.Progress{
		"the-stolen-shipment": {Path: []string{"done"}, Completed: true},
	}}

	// The gnome's own offer: hidden before the shipment, landing on bring after.
	p := newLearner(1)
	p.ledger = quests.NewLedger(qr)
	assert.False(t, rowsInto(present(in, p, noRows, noTravel), "oil_offer"), "no offer before the shipment")
	p.ledger.Restore(shipmentDone)
	require.True(t, rowsInto(present(in, p, noRows, noTravel), "oil_offer"))
	_, _, ok := applyGrant(in, p, noRows, noTravel, "oil_offer", 0, 0)
	require.True(t, ok)
	path, running, _ := p.ledger.Progress("oil-for-the-lamps")
	assert.Equal(t, []string{"bring"}, path, "the gnome hands it over with the oil already fetched")
	assert.True(t, running)

	// From the Lamplighter: the oil row shows at fetch only past the gate.
	for _, c := range []struct {
		name     string
		level    uint32
		shipment bool
		shows    bool
	}{
		{"level 1, no shipment", 1, false, false},
		{"level 7, no shipment", 7, false, true},
		{"level 1, shipment delivered", 1, true, true},
	} {
		p := newLearner(c.level)
		p.ledger = quests.NewLedger(qr)
		if c.shipment {
			p.ledger.Restore(shipmentDone)
		}
		require.NoError(t, p.ledger.Accept("oil-for-the-lamps"))
		assert.Equal(t, c.shows, rowsInto(present(in, p, noRows, noTravel), "oil_give"), c.name)
	}
}
