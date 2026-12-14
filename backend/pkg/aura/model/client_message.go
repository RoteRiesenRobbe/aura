package model

import "github.com/RoteRiesenRobbe/aura/pkg/aura/skills"

// Models for messages that will be unmarshalled from a 'ClientMessage'
// These are merely structs or type alias holding data.

type Join struct {
	// PlayerName is legacy and IGNORED since step 8a chunk 3: a character's
	// name comes off the play ticket, which got it from the row at /select.
	PlayerName string
	// ReconnectToken is empty on a first join; when it matches a stashed
	// disconnected character, that character is restored instead.
	ReconnectToken string
	// PlayTicket proves who is joining. Minted by POST /api/characters/{id}/select
	// over authenticated HTTP; the socket carries no other credential.
	PlayTicket string
}

type Cheat struct {
	Token, Command string
}

type ChatMessage string

// EquipSkill is a one-shot request to move a discovered skill into a loadout slot.
// With Unequip set it empties Slot instead, when that slot holds SkillID
// (passives only, plan-playtest-round-2 R36).
type EquipSkill struct {
	SkillID skills.SkillID
	Slot    int
	Unequip bool
}

// Respawn is a dead client's request to come back, sent from the death
// overlay instead of a fresh Join: the server reuses the reserved name and
// carried progression and spawns at the campfire anchor. Only honored while
// the client is a dead spectator.
type Respawn struct{}

// Interact is the panel's one upstream message (chunks 3b-i and 3b-ii). The
// entity id is echoed back rather than implied so a stale keypress names what
// the player actually saw; the server refuses anything that does not match the
// value it stamped this tick.
//
// Three shapes, distinguished by their zero values:
//   - NodeID empty, Close false → open the conversation
//   - NodeID set               → take that node's row
//   - Close true               → dismiss the panel (Leave / Escape / second E)
type Interact struct {
	EntityID uint64
	// NodeID is the node the row was taken from. The server re-checks that
	// node's own conditions rather than trusting the client's position in the
	// tree — every apply is validated on its own merits (D16).
	NodeID string
	// ⚑ AUTHORED indices, streamed to the client in ConversationOption and
	// echoed back verbatim (L21). ConversationNoGrant = none.
	OptionIndex uint8
	GrantIndex  uint8
	Close       bool
}

// SpendSkillPoint is a one-shot request to spend (or, with Unspend, refund)
// one skill point on a discovered skill, raising/lowering its spellbook level
// by one. The server validates point availability and level bounds.
type SpendSkillPoint struct {
	SkillID skills.SkillID
	Unspend bool
}

// Respec is the spellbook's reset-all request (round-7 item 8): every skill
// back to level 1, all spent points refunded in one step. Free (PO 2026-08-02),
// rejected while in combat (the equip-lock precedent), and level 1 is the
// floor — the milestone-seeded free baseline survives it by construction.
//
// Camp is the campfire section's own reset instead (plan-campfire-traits R21):
// every trait drops to its free floor and no ability is touched.
type Respec struct {
	Camp bool
}

// UseUtility is a baseline-utility press (plan-downtime.md C1): Recall now,
// the mini-campfire with C2. Free and cooldown-less by design (D7) — the
// server's interruptible cast window is the entire brake — so it carries the
// kind and nothing else. Unknown kinds are dropped at the component
// (RequestUtilityCast validates against the Go utility table).
type UseUtility struct {
	Kind skills.UtilityKind
}

// StartFlight is a campfire-to-campfire flight request (plan-flight-paths.md
// C2). Not a UtilityKind because it carries a destination — the discovered
// spawn-point id the player clicked on the map. The server validates on its
// own state and refuses silently.
type StartFlight struct {
	DestinationCampfireID string
}

// SelectAppearance is the in-game picker's pick (plan-appearance.md C4): a
// portrait and a ring as wire values (appearance.Catalog.Wire). The server
// validates both and refuses the whole message silently otherwise.
type SelectAppearance struct {
	Portrait, Ring uint16
}

// AbandonQuest is the journal panel's one upstream message (plan-quests.md C3,
// D13): give up a running quest. It returns to not-started — path and diary
// cleared — and becomes offerable again; lifetime counters and the completed set
// are untouched by construction.
//
// Validated on its own merits (is this quest running for this player) and
// refused silently: a stale click from a player whose quest moved a tick ago is
// ordinary, not an error.
type AbandonQuest struct {
	QuestID string
}
