package sys

import (
	"fmt"
	"strings"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/ascension"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/persist"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// ascensionRows serves the ascension stone's reward list: the first real
// RowSource (plan-ascension.md §12.4 C2a step 3, P10).
//
// It answers two questions and nothing else. What can this bloodline still
// learn, rendered per player with its gates evaluated; and what does taking one
// of those rows do, which is to RECORD the validated pick in the ceremony's
// draft (plan-ascension-ceremony.md D4). Only the summary's Confirm stashes it
// and starts the channel: a click must never be the irreversible act.
// ⚑ It holds the catalog BY KEY and not in order, and that is C3: since a site
// authors the list it offers (D3/D5), the only order that means anything is the
// node's, and every question this type asks the catalog is "what is this key".
type ascensionRows struct {
	byKey map[string]ascension.Entry
}

func newAscensionRows(catalog ascension.Catalog) *ascensionRows {
	byKey := make(map[string]ascension.Entry, len(catalog.All()))
	for _, entry := range catalog.All() {
		byKey[entry.UnlockKey] = entry
	}
	return &ascensionRows{byKey: byKey}
}

// entriesFor resolves the list THIS site offers, in the order it authored
// (plan-ascension-sites.md C3, D3).
//
// ⭐ IT IS THE ONE PLACE THE ORDER IS DECIDED, and that is the whole safety
// argument: present streams a row's position here as its OptionIndex and apply
// resolves the click's index against the same call, so the two cannot name
// different rewards. Deriving the order twice is precisely how a stale click
// spends a reward the player never saw.
//
// ⚑ An unknown key is SKIPPED rather than rendered. ascension.CrossValidate
// hard-fails the boot on one (P4), so shipped content cannot reach this; what it
// answers for is a test catalog that does not hold every key a fixture names.
//
// ⚑ Runs per tick per conversing player, so the lookup is the map above rather
// than a walk of the catalog per key (L15).
func (a *ascensionRows) entriesFor(node *mobs.InteractionNode) []ascension.Entry {
	if len(node.Rewards) == 0 {
		return nil
	}
	entries := make([]ascension.Entry, 0, len(node.Rewards))
	for _, key := range node.Rewards {
		if entry, ok := a.byKey[key]; ok {
			entries = append(entries, entry)
		}
	}
	return entries
}

var _ ceremonyStep = (*ascensionRows)(nil)

// ascensionConfirmSeconds is how long the client's countdown modal holds the
// ceremony's Confirm before it may be sent (D21; on the summary since
// plan-ascension-ceremony.md D6). ⚑ Hardcoded, exactly as DeleteDialog's own
// CONFIRM_COOLDOWN_MS is and for the recorded reason (§10b ruling 4: the knob
// was drafted, never built, and does not need to exist). It rides the row
// rather than an authored key because a generated row has no authored option to
// carry one.
const ascensionConfirmSeconds = 5

// ascensionEmptyPickIndex is where D14's "ascend with no gift" row always sits.
//
// ⭐ FIXED, never derived from the catalog's length, because it is the one row
// whose position must not depend on how much content exists: it appears exactly
// when the catalog offers this bloodline nothing pickable, which is the state
// where a length-derived index would be least stable. 255 is the wire's
// no-grant sentinel, so 254 is the top of the usable range and
// ascension.MaxEntries caps the catalog at 254 entries (indices 0..253) to keep
// out of its way.
const ascensionEmptyPickIndex = ascension.MaxEntries

// PresentRows builds this player's reward list.
//
// ⚑ Runs per tick per conversing player, so every read here is O(1) in memory:
// the catalog is a slice held since boot, the spent keys ride the player, and a
// gate is the same conditionsPass the dialogue nodes use.
func (a *ascensionRows) PresentRows(node *mobs.InteractionNode, p learner) []model.ConversationOption {
	if node == nil || node.Rows != mobs.RowSourceAscensionCatalog {
		return nil
	}

	var rows []model.ConversationOption
	pickable := 0
	// ⭐ Indexed over THIS SITE'S authored list, NOT over the filtered remainder.
	// A filtered list renumbers itself every time the bloodline spends something,
	// so a row's index would name a different reward after every ascension.
	for i, entry := range a.entriesFor(node) {
		if a.spent(p, entry.UnlockKey) {
			continue // P4: a taken entry leaves this bloodline's catalog forever
		}
		locked := !conditionsPass(entry.Gate, p)
		if !locked {
			pickable++
		}
		rows = append(rows, a.row(i, entry, locked, p))
	}

	// D14: an exhausted catalog still ascends. The row is offered only when
	// nothing is pickable, so it is never a costlier alternative to a reward
	// sitting beside it on screen. ⚑ Locked rows do NOT suppress it: a bloodline
	// whose every remaining entry is gated must still be able to go, because the
	// price of going is what the SITE charges (C1) and not what it offers.
	//
	// ⚑ "Nothing pickable" means AT THIS SITE, counted from the loop above rather
	// than from the catalog — see anyPickable, which is the same question asked on
	// the apply side and had to move with it.
	if pickable == 0 {
		rows = append(rows, model.ConversationOption{
			OptionIndex: ascensionEmptyPickIndex,
			GrantIndex:  0,
			Text:        "Spend this character, take no reward.",
			TextKey:     "conversation.ascend.no-reward",
			Reply:       "No gift, then.",
			ReplyKey:    "conversation.ascend.no-reward-reply",
		})
	}
	return rows
}

// row renders one catalog entry.
//
// ⚑ A gated entry is SHOWN LOCKED, never hidden (D18): discoverability over
// secrecy, and it is also what keeps D14's "nothing left to teach" honest, since
// a hidden entry is indistinguishable from an exhausted catalog.
//
// ⚑ The requirement is composed into the row's TEXT rather than into a field of
// its own. The wire carries `required_level` for the teach_skill level wall and
// nothing else, and D18 chose deliberately not to buy a second field for this.
func (a *ascensionRows) row(index int, entry ascension.Entry, locked bool, p learner) model.ConversationOption {
	// ⛑ THE AUTHORED DISPLAY NAME, NEVER A FRESH DERIVATION. The registry
	// already resolved the override into DisplayName at load (override, else
	// CamelCase→spaces), and `DeriveDisplayName`'s own doc says the odd cases
	// author one instead: "Long-Range Strike", "Call for Aid", "Damage-Burst",
	// "Hold the Line". Deriving here re-implemented the rule and silently
	// dropped the override, which is the same mistake C2b corrected in P21 on
	// the client side. Found by c2a-ascension-site at C3 step 4, when RimeBurst
	// became the first authored entry whose two spellings differ.
	text := entry.Skill.Display()
	// ⚑ A locked row rides with an EMPTY reply and is refused by ApplyRow, the
	// same deliberate twin the teaching rows have: the greying and the named wall
	// are the whole message, and the optimistic panel must have nothing to speak.
	reply := fmt.Sprintf("%s it is.", text)
	replyKey := "conversation.ascend.reply"
	var locks []model.LockReason
	if locked {
		text = fmt.Sprintf("%s - locked: %s", text, describeConditions(entry.Gate, p))
		reply, replyKey = "", ""
		locks = lockReasons(entry.Gate, p)
	}
	return model.ConversationOption{
		OptionIndex: uint8(index),
		// ⭐ NEVER model.ConversationNoGrant. 255 means "navigation row" to the
		// client, and Conversation.ts only sends a row whose grant index is not
		// 255, so a pickable row carrying the sentinel is walked locally and
		// never reaches the server (§12.7 finding 1).
		GrantIndex: 0,
		Text:       text,
		Locked:     locked,
		Reply:      reply,
		ReplyKey:   replyKey,
		Locks:      locks,
		LocksAny:   entry.Gate.Mode == mobs.ConditionModeAny,
		// ⚑ Set on the locked row as well, which is the whole point: the branch
		// above rewrites the text and empties the reply, but a gate the player
		// cannot read the reward behind is indistinguishable from one that is
		// merely hard (§13.7 item 3).
		SkillID: uint16(entry.Skill.ID),
		// ⚑ No countdown: a gift pick is only remembered now, and the summary's
		// Confirm carries it (plan-ascension-ceremony.md D6).
	}
}

// ApplyRow validates the pick and records it in the player's draft
// (plan-ascension-ceremony.md D4). It starts nothing: the summary's Confirm is
// the only start path (L3).
//
// ⚑ Every check is on the row's OWN merits and re-run here rather than trusted
// from presentation, which is what lets a crafted message be refused the same
// way a stale click is: silently.
func (a *ascensionRows) ApplyRow(node *mobs.InteractionNode, p learner, option, _ int) (string, bool) {
	if node == nil || node.Rows != mobs.RowSourceAscensionCatalog {
		return "", false
	}

	if option == ascensionEmptyPickIndex {
		// Offered only when nothing is pickable, so accepting it while a real
		// choice is on screen would accept a row that was never presented.
		if a.anyPickable(node, p) {
			return "", false
		}
		return a.record(node, p, "")
	}

	entries := a.entriesFor(node)
	if option < 0 || option >= len(entries) {
		return "", false
	}
	entry := entries[option]
	if a.spent(p, entry.UnlockKey) || !conditionsPass(entry.Gate, p) {
		return "", false
	}
	return a.record(node, p, entry.UnlockKey)
}

// ValidatePick re-judges a stashed pick, and it is the completion half of the
// contract ApplyRow opens (§12.4 C2a step 5).
//
// ⭐ A NON-NIL STASH IS NOT A VALID PICK. The pick is judged when the row is
// clicked and spent ten seconds later; a `quest_at_stage` gate can regress in
// between, so the channel must ask again rather than trust what it is holding.
//
// ⚑ The empty pick is always legitimate HERE, and that is a statement about the
// CATALOG only: D14 ascends a bloodline that has learned everything it can, so
// there is no reward left to re-judge. The SITE's price is judged separately, on
// the pick itself, and the empty pick pays it like every other row
// (plan-ascension-sites.md C1).
// ⚑ IT JUDGES THE CATALOG, NOT THE SITE, and that is deliberate rather than an
// oversight of C3. What can regress during the ten seconds a channel runs is the
// entry's own gate (re-judged here) and the price the site charged (re-judged
// from the pick's `Gate`, C1). Membership in a site's list is STATIC CONTENT,
// already checked when the row was clicked and unable to change under a running
// channel — and the pick carries a gate snapshot, not a node, so asking the
// question here would need a second thing to carry for no property gained.
// ⚑ Since the ceremony the click is not the last look: stillPickable asks the
// SITE again at the summary and at Confirm, and this runs after Confirm.
func (a *ascensionRows) ValidatePick(p learner, key string) bool {
	if key == "" {
		return true
	}
	entry, known := a.byKey[key]
	if !known {
		return false // not in the catalog at all
	}
	return !a.spent(p, key) && conditionsPass(entry.Gate, p)
}

// record writes the pick into the draft and returns the reply the panel
// already spoke, so the two cannot disagree. Re-picking the step overwrites it.
func (a *ascensionRows) record(node *mobs.InteractionNode, p learner, key string) (string, bool) {
	p.CeremonyDraft().Set(skills.StepPick{Step: node.ID, Kind: string(node.Rows), Key: key})
	if key == "" {
		return "No gift, then.", true
	}
	return fmt.Sprintf("%s it is.", a.displayNameOf(key)), true
}

// stillPickable re-judges a drafted gift against THIS stone's list, at the
// summary and at Confirm (plan-ascension-ceremony.md D9).
//
// ⭐ IT JUDGES THE SITE, where ValidatePick judges only the catalog: between a
// pick and its Confirm the player can do anything, so membership in this
// stone's list is asked again rather than trusted from the click.
func (a *ascensionRows) stillPickable(node *mobs.InteractionNode, p learner, key string) bool {
	if key == "" {
		return !a.anyPickable(node, p)
	}
	for _, entry := range a.entriesFor(node) {
		if entry.UnlockKey == key {
			return !a.spent(p, key) && conditionsPass(entry.Gate, p)
		}
	}
	return false
}

// validate is ValidatePick under the step seam's name.
func (a *ascensionRows) validate(p learner, key string) bool { return a.ValidatePick(p, key) }

// grant writes the gift into the transaction: the one unlock key.
func (a *ascensionRows) grant(key string, req *persist.AscensionRequest) { req.UnlockKey = key }

// summaryLine names the gift on the summary: "Gift: <name>" or "Gift: none".
// The client words it from the key and the skill id in its own language.
func (a *ascensionRows) summaryLine(_ *mobs.InteractionNode, index int, key string) model.ConversationOption {
	row := model.ConversationOption{
		OptionIndex: uint8(index),
		GrantIndex:  model.ConversationNoGrant,
		Locked:      true, // inert on both ends, the memorial's shape
		Text:        "Gift: none",
		TextKey:     "conversation.ascend.summary.no-gift",
	}
	if key != "" {
		row.Text = "Gift: " + a.displayNameOf(key)
		row.TextKey = "conversation.ascend.summary.gift"
		if entry, ok := a.byKey[key]; ok && entry.Skill != nil {
			row.SkillID = uint16(entry.Skill.ID)
		}
	}
	return row
}

// displayNameOf answers what a player should see this reward called.
//
// ⚑ It reads the catalog rather than deriving from the key, so BOTH ends of one
// click agree: row() speaks this sentence optimistically in the panel and record
// returns it from the server, and a reward whose authored displayName differs
// from its key ("RimeBurst" → "Rime-Burst") would otherwise be named one way on
// screen and another way in the reply.
//
// ⚑ The fallback is the derivation rather than the raw key, because the only way
// to reach it is a key the catalog no longer holds, and a retired reward should
// still read as words.
func (a *ascensionRows) displayNameOf(key string) string {
	if entry, known := a.byKey[key]; known && entry.Skill != nil {
		return entry.Skill.Display()
	}
	return skills.DeriveDisplayName(key)
}

// anyPickable answers whether THIS SITE has anything left to offer p, and the
// scope is the whole point.
//
// ⛑ IT IS THE SECOND READER OF THE NODE'S INDEX SPACE, and the one easiest to
// leave behind: it guards D14's ascend-anyway row, which PresentRows offers when
// this site's list yields nothing pickable. Asked of the whole catalog instead,
// it makes present and apply disagree the moment two stones differ — a stone
// whose own entries are all spent or gated SHOWS the row (its list is empty of
// picks) and then REFUSES the click (some other stone's entry is still
// pickable), which the player sees as a row that does nothing.
func (a *ascensionRows) anyPickable(node *mobs.InteractionNode, p learner) bool {
	for _, entry := range a.entriesFor(node) {
		if !a.spent(p, entry.UnlockKey) && conditionsPass(entry.Gate, p) {
			return true
		}
	}
	return false
}

// spent reports whether this bloodline has already bought that reward.
//
// ⭐ IT READS THE UNLOCK KEYS, NOT THE SPELLBOOK, and the difference is a real
// bug avoided: FrostShield is a Troll drop, so a player can know the skill from
// the world without their bloodline ever having spent an ascension on it.
// HasDiscovered would hide a reward they are still owed.
func (a *ascensionRows) spent(p learner, key string) bool {
	for _, k := range p.BloodlineUnlocks() {
		if k == key {
			return true
		}
	}
	return false
}

// describeConditions renders a gate for a player: what it wants, and how far
// along they are.
//
// ⚑ Composed PER PLAYER at render, never authored (D18). Serving a threshold
// for unreached content out of the catalog would repeat the mistake the quest
// journal's Objectives exists to avoid.
// lockReasons is describeConditions as data (plan-localization.md C3): the
// client words each reason in its own language and joins them by the gate's
// mode. The same cases, so the two cannot drift into two dialects.
func lockReasons(gate mobs.Gate, p learner) []model.LockReason {
	out := make([]model.LockReason, 0, len(gate.Conditions))
	for _, c := range gate.Conditions {
		r := model.LockReasonOf(c)
		switch r.Kind {
		case model.LockMinLevel:
			r.Have = uint32(p.Progression().Level)
		case model.LockAscensions:
			r.Have = uint32(p.BloodlineAscensions())
		case model.LockKills:
			if c.SpeciesID != 0 {
				r.Have = uint32(p.QuestLedger().KillCount(c.SpeciesID))
			}
		case model.LockSkillLevel:
			r.Have = uint32(p.SkillComponent().SkillLevel(c.SkillID))
			// A capability's wall names its carrier, but any carrier answers
			// it: progress is the capability itself, 0 or 1.
			if c.Kind == mobs.ConditionCapability {
				r.Have = 0
				if c.SkillID != 0 && p.HasCapability(c.Capability) {
					r.Have = 1
				}
			}
		}
		out = append(out, r)
	}
	return out
}

func describeConditions(gate mobs.Gate, p learner) string {
	parts := make([]string, 0, len(gate.Conditions))
	for _, c := range gate.Conditions {
		parts = append(parts, describeCondition(c, p))
	}
	sep := ", "
	if gate.Mode == mobs.ConditionModeAny {
		sep = " or " // D8: the locked row is where the player reads the mode
	}
	return strings.Join(parts, sep)
}

func describeCondition(c mobs.InteractionCondition, p learner) string {
	switch c.Kind {
	case mobs.ConditionMinLevel:
		return fmt.Sprintf("level %d (%d/%d)", c.Value, p.Progression().Level, c.Value)
	case mobs.ConditionBloodlineAscensions:
		return fmt.Sprintf("%d ascensions in this line (%d/%d)",
			c.Value, p.BloodlineAscensions(), c.Value)
	case mobs.ConditionQuestAtStage:
		// ⭐ THE TITLE, NEVER THE AUTHORING ID (C2 / D2). `thin-the-orc-line` is a
		// key; the player has only ever read "Thin the Orc Line", in the journal,
		// the offer and the completion banner. This is the same rule the species
		// name below follows, and the ledger degrades to the id when it cannot
		// answer: a gate naming nothing would be worse than one naming a key.
		//
		// ⚑ The STAGE keeps its authored id, because that is all a stage has: it
		// carries a journal line, not a name. A stage-gated row is an authoring
		// tool anyway (no shipped site uses one), where `completed` is the form
		// content reaches for.
		title := p.QuestLedger().Title(c.Quest)
		if c.Stage == mobs.QuestStageCompleted {
			return fmt.Sprintf("complete %q", title)
		}
		return fmt.Sprintf("%q at %q", title, c.Stage)
	case mobs.ConditionKillsThisLife:
		// ⭐ "N × Species", because it DOES NOT PLURALISE (P21). English
		// pluralisation of arbitrary authored names has no ceiling (Wolf →
		// Wolves, Boar → Boars, Dodo → Dodos, and every species a content pass
		// adds next), and this form is correct for all of them at once.
		//
		// ⚑ The species reads as its display name, through the same rule the
		// nameplates and the actor line use. A player has never seen the
		// CamelCase key and must not meet it here first.
		//
		// ⚑ The counter is read through the SAME unresolved-species guard
		// conditionsPass applies, and not because the state is expected: an
		// unresolved gate never opens, so without this the row could read
		// "(50/20)" beside a wall that will never fall: kills of "mob 0" counted
		// against a species nobody resolved. Refusing and misreporting have to
		// agree about what they are talking about.
		killed := uint64(0)
		if c.SpeciesID != 0 {
			killed = p.QuestLedger().KillCount(c.SpeciesID)
		}
		// The derived name is only the old-client fallback: the client words the
		// lock from the wire's species id in its own language (plan-localization.md
		// C3), so this line never needed the authored English name.
		return fmt.Sprintf("slay %d × %s this life (%d/%d)",
			c.Value, skills.DeriveDisplayName(c.Species), killed, c.Value)
	case mobs.ConditionSkillLevel:
		// The old-client fallback, like the kill line: the client words the
		// lock from the wire's skill id in its own language.
		return fmt.Sprintf("%s %d (%d/%d)", skills.DeriveDisplayName(c.Skill), c.Value,
			p.SkillComponent().SkillLevel(c.SkillID), c.Value)
	case mobs.ConditionCapability:
		// The old-client fallback again: the client words the carrier's
		// skill_level lock ("learn Wisp Powder") from the wire. Same guard
		// as conditionHolds, so the count and the wall agree.
		have := 0
		if c.SkillID != 0 && p.HasCapability(c.Capability) {
			have = 1
		}
		return fmt.Sprintf("learn %s (%d/1)", skills.DeriveDisplayName(c.Skill), have)
	default:
		// Unreachable while the loader refuses an unknown kind at boot. It is
		// spelled out rather than left to a bare default so a NEW kind lands here
		// visibly instead of rendering an empty requirement, which would read as
		// a row locked for no reason at all.
		return fmt.Sprintf("an unnamed requirement (%s)", c.Kind)
	}
}

// siteGateHolds re-judges the price the site charged when the row was clicked.
//
// ⚑ It lives here rather than on the pick because `skills` cannot name
// `mobs.Gate` — `mobs` imports `skills`, so the field is
// carried as `any` and this is the one place that reads it, where both the
// conditions and the live player are in scope.
func siteGateHolds(pick *skills.AscensionPick, p learner) bool {
	gate, priced := pick.Gate.(mobs.Gate)
	return priced && conditionsPass(gate, p)
}
