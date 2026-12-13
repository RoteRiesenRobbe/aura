package sys

import (
	"fmt"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/lang"
	"slices"
	"strings"

	"github.com/EngoEngine/ecs"
	flatbuffers "github.com/google/flatbuffers/go"
	"github.com/google/uuid"

	"github.com/RoteRiesenRobbe/aura/pkg/api/AuraApi"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/cfg"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/codec"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/persist"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/quests"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/skills"
)

// Conversant is the capability an actor has when its definition carries an
// interaction block (plan-entity-model.md chunk 3a). It is asserted
// structurally, never type-tested: a creature and a structure can each talk,
// and a teaching guard that also fights bandits needs no new type.
//
// Sensor is the actor's aggro aura. That is the whole merge in one line — an
// NPC's proximity sensor and a mob's aggro sensor were always the same
// mechanism, because "approach" is aggro for something friendly.
type Conversant interface {
	model.MobEntity
	Interaction() *mobs.Interaction
	Sensor() phy.DynamicCollider
	// InCombat ends any conversation this actor is in (D21). ⚑ It lives on
	// model.Combatant, which MobEntity does NOT embed, so it has to be named
	// here — both concrete types satisfy it for free.
	//
	// ⚑ NOTHING IN THIS FILE READS IT ANY MORE (Q1 §4.2 overruled D21; see the
	// sense() and refreshConversations comments). It stays on the capability
	// because a mob that talks is still a mob that can fight, and the answer is
	// free - but do not read it as a live gate.
	InCombat() bool
	// TravelAnchor is this PLACEMENT's anchor-mode destination, empty when the
	// definition's own default should stand (plan-underworld.md U3b). It is what
	// makes ONE CaveMouth definition serve every passage in the world: a door's
	// destination is where it stands, not what kind of door it is.
	TravelAnchor() string
	// Owner is the player who summoned a runtime-spawned actor, nil for every
	// zone-placed one (plan-portal-spells.md D3/D5). It is what a travel_to row
	// resolves its destination against: the portal delivers to the CASTER's
	// campfire, not the clicker's.
	//
	// ⛑ AN EXPLICIT ACCESSOR, never a runtime model.Owned assertion at the
	// handler. A `x.(Iface)` check degrades SILENTLY the day the interface is
	// widened - the effect-types C1 lesson - and the symptom here would be a
	// portal that quietly delivers nobody.
	Owner() model.PlayerEntity
	// SetConversing holds the actor's idle movement while somebody is talking to
	// it (D22), so a patrolling NPC can be stopped on a road.
	SetConversing(v bool)
}

// interactor is the minimal player surface the system needs to honour an
// Interact message (chunk 3b-i). It is deliberately narrower than
// model.PlayerEntity — the equipEntity precedent — so the unit tests' doubles
// stay small; model.PlayerEntity satisfies it at the call site in game.go.
//
// It embeds learner because applying a conversation IS the evaluator's job:
// the player the message names is the player whose spellbook it mutates.
// activationRejecter is the rejection stamp, asserted rather than declared on
// interactor: the stun refusal is its only reader here, and every interactor
// double would otherwise have to grow it.
type activationRejecter interface {
	NoteActivationRejected(skill skills.SkillID, reason model.ActivationRejection)
}

type interactor interface {
	learner
	Basic() ecs.BasicEntity
	Client() model.Client
	// Interactable is the conversant this player was told is in range this
	// tick — stamped by sense(), and the only thing an incoming Interact is
	// validated against.
	Interactable() uint64

	// The open conversation (chunk 3b-ii). The session is two fields and no
	// node bookkeeping: where the player is in the tree is theirs to track.
	ConversingWith() uint64
	SetConversingWith(id uint64)
	SetConversation(c *model.Conversation)
	// ⚑ QuestLedger is NOT declared here any more: C2 moved it onto `learner`,
	// which this embeds, because the evaluator itself reads the ledger now (a
	// quest_at_stage condition) and writes it (the quest grant kinds). The
	// talked-to stamp at session open, C1's original reason for it, is the same
	// accessor reached through the same embed.
	//
	// InCombat ends the conversation (D21) — the rule that makes a non-blocking
	// panel safe, because a player cannot be trapped reading dialogue while
	// something eats them.
	InCombat() bool

	// Ground and SetPosition are the travel_to grant's move, and they are the
	// Recall/WARP recipe verbatim (sys/skills.go applyRecall, sys/cmd WARP):
	// Ground() is the one flight re-entry - shapes back, viewport restored - and
	// without it the next tick's lerp would snap the jump away. A flyer cannot
	// press the interact key at all (flight removes the body from the space), so
	// this is belt to that brace rather than a live case.
	Ground()
	SetPosition(pos phy.Vec2f)
}

// AnchorSource is the ConnectionStateSystem capability the travel_to and
// campfire grants need: the campfire a client is bound to (sys/state.go
// AnchorOf), and the campfire rows themselves (CampfireRow). Wired
// post-construction from core/game.go - the SkillSystem's SetConnState
// precedent, for the same construction-order reason.
//
// ⚑ Deliberately narrower than ConnState: this system has no business reviving
// anybody or spending an ascension. *ConnectionStateSystem satisfies both.
type AnchorSource interface {
	AnchorOf(id uuid.UUID) (phy.Vec2f, bool)
	// CampfireRow performs one campfire row (bind_restock, restock or fly) for
	// the client at the fire whose bind circle contains `at`, reporting whether
	// it happened.
	CampfireRow(client uuid.UUID, at phy.Vec2f, kind mobs.GrantKind) bool
}

// InteractionSystem drives conversations (chunk 3a; it replaced NpcSystem and
// with it the whole model/npc type).
//
// Two jobs, both driven by the actors' sensors:
//
//   - the sensor pass stamps who each nearby player could talk to (the interact
//     badge, chunk 3b-i) and speaks any ambient lines on the rising edge (D18);
//   - the drain honours what arrives on the key: opening a conversation, taking
//     one of its rows, or closing it.
//
// Nothing ever opens by itself. Grants mutate the player's spellbook directly —
// the client renders the unlock glow from the spellbook diff, so there is no
// wire event for it beyond the attribution banner.
//
// It runs at the same priority as MobSystem (20), which likewise reads its
// aggro sensor's Collisions(): both act on the previous tick's physics
// broadphase result, which is exactly what approach detection wants.
type InteractionSystem struct {
	actors []Conversant

	// players is the drain side of the interact verb (chunk 3b-i). The system
	// owns the actor list and the evaluator, so it is also where an incoming
	// Interact is honoured — but until 3b-i it had no player list at all,
	// because the approach trigger only ever reached players through an
	// actor's sensor.
	players []interactor

	// seen tracks, per actor id, the set of player ids currently in the sensor,
	// so the conversation opens only on the rising edge (a player entering)
	// instead of every one of the ~30 ticks/second a player stands in range. A
	// player who leaves and returns re-triggers (already-known grants are
	// simply skipped).
	seen map[uint64]map[uint64]bool

	// rows answers the nodes whose rows are generated rather than authored
	// (P10). Nil is a supported state: a world with no provider wired shows
	// such a node's lines and no rows, which is the same thing an empty list
	// looks like.
	rows *rowSourceMux

	// anchors resolves a travel_to row's destination. Nil is a supported state
	// with the same posture as `rows`: a world with no seam wired renders every
	// travel row LOCKED rather than crashing, because a portal that cannot say
	// where it goes is exactly what an unbound owner produces anyway.
	anchors AnchorSource

	// zoneAnchors resolves an anchor-mode travel_to row (plan-underworld.md U3):
	// the cave mouth's destination, in world coordinates, built once at boot.
	//
	// ⚑ A PLAIN MAP AND NOT AN INTERFACE, unlike the campfire seam above, and
	// the difference is the data rather than the style: a campfire anchor is live
	// connection state that changes as players bind, while a zone anchor is
	// authored geometry that cannot change without a restart. Nil is supported
	// with the same posture as everything else here - every anchor row renders
	// LOCKED, which is what a door with no destination should look like.
	zoneAnchors map[string]phy.Vec2f

	// zonePlacements is every loaded zone's rectangle, and it is here for ONE
	// question: which zone a world position falls in (plan-underworld.md U4b).
	// That is what turns a resolved destination into a DIRECTION — the door's
	// zone and the anchor's zone, compared.
	//
	// ⚑ NOT a second copy of the geometry: it is `GameConfig.Walls`, the same
	// slice the border walls were built from, handed over at boot. Nil means
	// every travel row reports lateral, which is exactly what a single-zone
	// world should say.
	zonePlacements []cfg.PlacedBounds
}

// rowSourceMux dispatches a node's declared row source to whichever provider
// registered for that kind (plan-ascension.md C3 step 6, P22).
//
// ⭐ IT IS ITSELF A RowSource, which is what keeps this cheap: present() and
// applyGrant() already thread one provider through as an argument, so a
// composite that dispatches needs NO signature change anywhere. The interface
// was already shaped for it: both methods take the node whose `rows` names the
// kind, and the single shipped provider already refused a kind that was not its
// own.
//
// ⚑ The delegate is still handed the whole node, deliberately redundant on the
// kind: a provider that checks `node.Rows` against its own cannot be mis-wired
// into answering for someone else's node, and the check costs one comparison on
// a path that already does several.
type rowSourceMux struct {
	byKind map[mobs.RowSourceKind]RowSource
}

func newRowSourceMux() *rowSourceMux {
	return &rowSourceMux{byKind: map[mobs.RowSourceKind]RowSource{}}
}

var _ RowSource = (*rowSourceMux)(nil)

// add registers a provider for one kind.
//
// ⛑ IT PANICS ON A DUPLICATE rather than keeping the last writer, because a
// second provider claiming one kind is a build-order bug whose only symptom
// would otherwise be the monument showing reward rows (or the stone showing
// names) with nothing anywhere to say why. Boot wiring is curated code, so this
// follows the loaders' refuse-at-boot discipline rather than a runtime shrug.
func (m *rowSourceMux) add(kind mobs.RowSourceKind, src RowSource) {
	if _, taken := m.byKind[kind]; taken {
		panic(fmt.Sprintf("two row sources registered for %q: one kind, one provider", kind))
	}
	m.byKind[kind] = src
}

// PresentRows serves the node's rows, or nothing when nobody registered for the
// kind it names.
//
// ⚑ An unregistered kind is EMPTY, not a panic: the loader accepts any kind in
// its parse table, so a `rows` key the wiring forgot is a content/wiring
// mismatch whose honest symptom is a node with no rows, not a dead server. A nil
// node fails the same way, closed: both call sites hold a real one, and a
// dispatcher is the wrong place to discover otherwise by crashing the world.
func (m *rowSourceMux) PresentRows(node *mobs.InteractionNode, p learner) []model.ConversationOption {
	src := m.sourceFor(node)
	if src == nil {
		return nil
	}
	return src.PresentRows(node, p)
}

func (m *rowSourceMux) ApplyRow(node *mobs.InteractionNode, p learner, option, grant int) (string, bool) {
	src := m.sourceFor(node)
	if src == nil {
		return "", false
	}
	return src.ApplyRow(node, p, option, grant)
}

func (m *rowSourceMux) sourceFor(node *mobs.InteractionNode) RowSource {
	if node == nil {
		return nil
	}
	return m.byKind[node.Rows]
}

// AddRowSource registers a generated-row provider for one kind. Called
// post-construction from core/game.go, the SetConnState precedent, because a
// provider needs content (or a seam) the game assembles after the systems are
// built.
//
// ⭐ IT REPLACED SetRowSource AT C3 STEP 6, when the memorial became the hook's
// second consumer. The system held exactly one provider until then, which was
// enough while only the ascension stone generated rows and would have quietly
// made the two overwrite each other.
func (s *InteractionSystem) AddRowSource(kind mobs.RowSourceKind, src RowSource) {
	s.rows.add(kind, src)
}

// SetAnchors wires the campfire-anchor lookup a travel_to row resolves against.
// Called post-construction from core/game.go, the AddRowSource precedent: the
// InteractionSystem is built before the ConnectionStateSystem exists.
func (s *InteractionSystem) SetAnchors(a AnchorSource) {
	s.anchors = a
}

// SetZoneAnchors wires the named zone anchors an anchor-mode travel_to row
// delivers to (plan-underworld.md U3). Boot data, so it is set once from
// core/game.go and never again.
//
// ⛑ The BOOT-TIME guarantee that an authored name actually exists lives in
// world.CrossValidateTravelAnchors, not here: this map has no idea which mobs
// name which anchors, and a lookup that merely fails closed at runtime is a
// door that swallows the keypress.
func (s *InteractionSystem) SetZoneAnchors(a map[string]phy.Vec2f) {
	s.zoneAnchors = a
}

// SetZonePlacements wires the loaded zones' rectangles, which is how a travel
// row works out whether it goes DOWN, UP or sideways (U4b). Boot data, set once
// from core/game.go beside SetZoneAnchors.
func (s *InteractionSystem) SetZonePlacements(z []cfg.PlacedBounds) {
	s.zonePlacements = z
}

// travelSeam is everything a travel_to row may touch: whether it has a
// destination at all, and the move itself (plan-portal-spells.md D3/D5).
//
// ⚑ THREADED AS AN ARGUMENT, the RowSource precedent, and bound at the one call
// site that holds both halves - the conversant, whose OWNER names the
// destination, and the player who clicked, who is the one that moves. That is
// also what makes present/apply agreement structural rather than a convention:
// both ends consult the same seam in the same state, so a row cannot be offered
// unlocked and then refused.
//
// ⚑ present() only ever asks CanReach, which is a read, so it stays PURE.
type travelSeam interface {
	// CanReach reports whether a row in this mode could deliver right now. The
	// present side renders the row LOCKED when it cannot.
	// ⚑ TWO ARGUMENTS BECAUSE A DESTINATION IS TWO THINGS since U3: the mode
	// says how to resolve, and anchor is the name the "anchor" mode resolves BY.
	// It is empty for every owner-relative mode, and the loader refuses it there
	// rather than letting it ride along unread.
	CanReach(mode mobs.TravelMode, anchor string) bool
	// Travel delivers the clicking player, reporting whether it happened. A
	// refusal is the same silent, ordinary refusal every stale click gets - and
	// it covers the real race: the owner may drop between the panel and the press.
	Travel(mode mobs.TravelMode, anchor string) bool
	// Direction reports which way a row moves the player, so the client can
	// start covering the cut on the press rather than on the arrival (D7).
	//
	// ⚑ A READ, like CanReach, and asked from the same present() pass — the row
	// is BUILT carrying its direction, so the client never has to ask.
	Direction(mode mobs.TravelMode, anchor string) model.TravelDirection
	// Campfire performs a campfire row for the clicking player at the fire this
	// conversation is with, reporting whether it happened.
	Campfire(kind mobs.GrantKind) bool
}

// traveller is the part of a player a travel moves: the flight re-entry, the
// jump, and the panel that closes with it. Narrow so a touch exit's rider
// (PassageSystem) travels by the very same recipe as a talking door's.
type traveller interface {
	Ground()
	SetPosition(pos phy.Vec2f)
	SetConversingWith(id uint64)
}

// portalTravel is the shipped seam: one conversation's destination and its
// player-side move.
//
// ⚑ "owner-side" was true until U3. Two of the three modes still resolve
// through the owner; anchor mode resolves through authored geometry and works
// on a conversant that has no owner at all, which is what a cave mouth is.
//
// ⚑ THE DESTINATION IS RESOLVED NOW, not when the portal was cast (D5), which is
// the whole reason this holds the owner rather than a position: a caster who
// re-binds during the portal's 30 s changes where it leads.
type portalTravel struct {
	anchors AnchorSource
	// zoneAnchors is the authored-geometry destination table (U3). Unlike every
	// other field here it has nothing to do with the conversant's owner.
	zoneAnchors map[string]phy.Vec2f
	// anchorOverride is the conversant PLACEMENT's own destination, which wins
	// over the grant's default when it is set (U3b).
	anchorOverride string
	// owner is the conversant's summoner, nil for a zone-placed actor.
	//
	// ⚑ Reading Client().UUID() off a DISCONNECTED owner is safe and is the
	// design: the player struct outlives the connection, while the anchor entry
	// does not (removeFromPlayers deletes it), so a dropped owner arrives here as
	// an ordinary AnchorOf miss.
	owner model.PlayerEntity
	// ownerLive reports whether the owner is still a player IN THE WORLD, which
	// is what caster mode needs and home_campfire mode does not (C2).
	//
	// ⚑ IT IS SYSTEM MEMBERSHIP, not a flag on the player: leaving the world -
	// by logging out or by dying - runs one fan-out (game.RemoveEntity, which
	// handleDeath calls too) that drops the player from every system including
	// this one. So the two refusals the PO checklist splits are one answer here,
	// the same way one AnchorOf miss covers two in the mode above. A stale
	// pointer to a removed player still reads a position; it just is not a place
	// anybody is standing any more.
	ownerLive bool
	rider     traveller
	// riderID is the rider's account, the key a campfire row binds and
	// restocks under. Zero for a touch exit, which offers no campfire rows.
	riderID uuid.UUID
	// from is where the DOOR stands, and zones is every zone's rectangle: the
	// two halves of the direction answer (U4b). The door rather than the rider
	// deliberately — the player is within interaction range of it by
	// construction, so they are in the same zone, and the door is the half that
	// cannot move.
	from  phy.Vec2f
	zones []cfg.PlacedBounds
}

// Direction compares the zone the door stands in with the zone its destination
// lands in (D7). Down is +Y, the convention Zone.Origin documents.
func (t portalTravel) Direction(mode mobs.TravelMode, anchor string) model.TravelDirection {
	// ⛔ ONLY ANCHOR MODE DERIVES A DIRECTION (L15). home_campfire and caster
	// resolve at step-through time by design (plan-portal-spells.md D5), so an
	// answer computed HERE — when the tree is built — can be stale by the time
	// the row is taken. Lateral is the honest report for a destination that may
	// still move, and it is what the shipped portal pair gets.
	if mode != mobs.TravelAnchor {
		return model.TravelLateral
	}
	dest, ok := t.destination(mode, anchor)
	if !ok {
		// A locked row. It says nothing about direction because it goes nowhere.
		return model.TravelNone
	}
	here := cfg.ZoneIndexAt(t.zones, t.from.X, t.from.Y)
	there := cfg.ZoneIndexAt(t.zones, dest.X, dest.Y)
	// ⚑ -1 means a position in the empty space BETWEEN zones, which is a bug
	// rather than a case (cfg.ZoneIndexAt says so). Reporting lateral degrades
	// the transition to a crossfade instead of turning a mis-placed door into a
	// panic — the fail-soft posture the whole seam already takes.
	if here < 0 || there < 0 || here == there {
		return model.TravelLateral
	}
	switch {
	case t.zones[there].OriginY > t.zones[here].OriginY:
		return model.TravelDescend
	case t.zones[there].OriginY < t.zones[here].OriginY:
		return model.TravelAscend
	}
	// Two zones side by side at the same depth: a genuine lateral crossing, and
	// the reason the byte is not a bool.
	return model.TravelLateral
}

func (t portalTravel) destination(mode mobs.TravelMode, anchor string) (phy.Vec2f, bool) {
	// ⭐ ANCHOR MODE IS ANSWERED BEFORE THE OWNER IS EVEN CONSULTED, and that
	// order is the whole of U3 rather than a tidy-up. Both older modes resolve
	// THROUGH the portal's owner, so the guard below - correct for them - would
	// refuse every cave mouth in the world: a zone-placed fixture has no owner by
	// construction. An anchor is authored geometry and belongs to nobody.
	if mode == mobs.TravelAnchor {
		// ⚑ The PLACEMENT wins, the grant is the fallback - the tri-state idiom
		// world.Spawn already uses for wanderRadius, idleSpeedFactor and level.
		if t.anchorOverride != "" {
			anchor = t.anchorOverride
		}
		pos, ok := t.zoneAnchors[anchor]
		return pos, ok
	}
	if t.owner == nil {
		// A zone-placed conversant has no owner, so neither OWNER-relative mode
		// leads anywhere.
		return phy.Vec2f{}, false
	}
	switch mode {
	case mobs.TravelHomeCampfire:
		if t.anchors == nil {
			return phy.Vec2f{}, false
		}
		// ⚑ ONE LOOKUP COVERS BOTH REFUSALS the PO checklist names. The anchor is
		// CONNECTION state, so "the caster never bound a fire" and "the caster
		// logged out" are the same false here - and that is not a shortcut, it is
		// what the player sees either way: a door with nothing behind it.
		return t.anchors.AnchorOf(t.owner.Client().UUID())

	case mobs.TravelCaster:
		// ⭐ RESOLVED NOW (D5): the caster may have walked on since the cast, and
		// pulling the group to where they ARE is the spell. The anchor is not
		// consulted at all - Pull Through's portal is PLACED at the fire, but
		// where it LEADS is the caster.
		//
		// ⚑ Flying is its own refusal (D3) and not a liveness question: a flyer
		// is still in the world, but flight removes their body from the space, so
		// their coordinates are a map animation rather than ground anybody can be
		// put down on.
		if !t.ownerLive || t.owner.Flying() {
			return phy.Vec2f{}, false
		}
		return t.owner.Position(), true
	}
	// An unimplemented mode delivers nobody. The loader refuses one at boot; this
	// is the fail-closed twin.
	return phy.Vec2f{}, false
}

func (t portalTravel) CanReach(mode mobs.TravelMode, anchor string) bool {
	_, ok := t.destination(mode, anchor)
	return ok
}

func (t portalTravel) Travel(mode mobs.TravelMode, anchor string) bool {
	dest, ok := t.destination(mode, anchor)
	if !ok || t.rider == nil {
		return false
	}
	t.rider.Ground()
	t.rider.SetPosition(JitterAround(dest, respawnJitterRadius))
	// ⭐ THE SESSION CLOSES WITH THE MOVE, and it belongs here rather than in
	// handleInteracts because this is the only place that knows a travel actually
	// landed (applyGrant reports a taught skill, and travel teaches nothing).
	// Left to range alone the panel would survive one more tick - sense() has
	// already stamped the portal earlier in THIS Update, so refreshConversations
	// would rebuild the tree once over a player who is no longer there (§5's last
	// bullet, the pin the plan asked to tighten).
	t.rider.SetConversingWith(0)
	return true
}

// Campfire hands the row to the connection state, which owns the anchor and the
// discovered set, then closes the session: every campfire row is a last word.
// `from` is the fire itself, so the lookup cannot land on a neighbouring one.
func (t portalTravel) Campfire(kind mobs.GrantKind) bool {
	if t.anchors == nil || t.rider == nil {
		return false
	}
	if !t.anchors.CampfireRow(t.riderID, t.from, kind) {
		return false
	}
	t.rider.SetConversingWith(0)
	return true
}

// travelFor binds the seam for one conversation. Built per call rather than
// cached: it is two pointers, and it is only ever built while a panel is open.
func (s *InteractionSystem) travelFor(a Conversant, p interactor) travelSeam {
	owner := a.Owner()
	// The conversant's own placement destination (U3b). Empty for every mob that
	// is not a door, and for a door whose definition authors the default instead.
	override := a.TravelAnchor()
	return portalTravel{anchors: s.anchors, zoneAnchors: s.zoneAnchors, anchorOverride: override,
		owner: owner, ownerLive: s.isLivePlayer(owner), rider: p, riderID: p.Client().UUID(),
		from: a.Position(), zones: s.zonePlacements}
}

// isLivePlayer reports whether the entity is still one of this system's
// registered players, which is the caster-mode liveness answer (C2). A linear scan is
// the right shape here: the list is the players in the world, and this runs only
// while somebody has a portal's panel open.
func (s *InteractionSystem) isLivePlayer(e model.PlayerEntity) bool {
	if e == nil {
		return false
	}
	id := e.Basic().ID()
	for _, p := range s.players {
		if p.Basic().ID() == id {
			return true
		}
	}
	return false
}

func NewInteractionSystem() *InteractionSystem {
	return &InteractionSystem{
		seen: map[uint64]map[uint64]bool{},
		rows: newRowSourceMux(),
	}
}

func (s *InteractionSystem) Priority() int {
	return 20
}

func (s *InteractionSystem) New(w *ecs.World) {}

// AddEntity takes every mob and keeps only the ones that have something to
// say. Registration is capability-driven rather than type-driven, which is why
// the merge removed a registration helper instead of adding one.
func (s *InteractionSystem) AddEntity(e model.MobEntity) {
	c, ok := e.(Conversant)
	if !ok || c.Interaction() == nil {
		return
	}
	s.actors = append(s.actors, c)
}

// AddPlayer registers a player as a possible interactor (chunk 3b-i). Unlike
// AddEntity this is unconditional: every player can press the key, and whether
// anything happens is decided per tick by what the server told them is in
// range.
func (s *InteractionSystem) AddPlayer(p interactor) {
	s.players = append(s.players, p)
}

// Update runs the sensor pass, then honours whatever interact keypresses
// arrived.
//
// ⚑ The order is load-bearing (L20). The sensor pass re-stamps every player's
// interactable id, which ResetTickNumbers (StatusEffectsSystem, priority 101)
// zeroed at the top of this tick; the drain then validates against exactly that
// value. Draining first — which is the shape EquipSystem.Update uses, and the
// natural thing to write — would compare every incoming Interact against 0 and
// silently refuse all of them.
func (s *InteractionSystem) Update(dt float32) {
	s.sense()
	s.handleInteracts()
	s.refreshConversations()
}

// sense re-stamps who each nearby player could talk to, and speaks ambient
// lines on the rising edge.
func (s *InteractionSystem) sense() {
	for _, a := range s.actors {
		id := a.Basic().ID()
		prev := s.seen[id]
		current := map[uint64]bool{}
		for c := range a.Sensor().Collisions() {
			p, ok := c.Shape().UserData.(model.PlayerEntity)
			if !ok {
				continue
			}
			pid := p.Basic().ID()
			current[pid] = true

			// The prompt: tell this player the actor is talkable. Unlike the
			// grant path below this is NOT edge-gated — it is live state, so a
			// player standing still keeps the badge, and a player who logs in
			// already in range gets one.
			//
			// ⚑ Deliberately NOT gated on combat — either side's (Q1 §4.2,
			// plan-conversation-journal.md). D21's gate caused the bug it was
			// meant to prevent: the window was re-stamped by the player's OWN
			// aura ticking, so a damage-aura player was un-talkable for the
			// whole fight plus 3.3 s, and it read as a broken NPC. Nothing is
			// blocked while a panel is open, so talking mid-fight is safe; what
			// still ends things is range, death, disconnect and despawn.
			p.NoteInteractable(id, p.Position().DistanceToSquared(a.Position()))

			if prev[pid] {
				continue // still in range since last tick — not a rising edge
			}
			// D18: the rising edge speaks AMBIENT lines and nothing else. No
			// conversation ever opens by itself — a player who walks past is
			// called out to, never ambushed with a teaching. The two are
			// deliberately independent fields, because the town crier the PO
			// described does both and the retired single-valued `trigger`
			// could express only one of them.
			if ambient := a.Interaction().Ambient; len(ambient) > 0 {
				speakToSensor(a, ambient, a.Interaction().AmbientIDs)
			}
		}
		s.seen[id] = current
	}
}

// handleInteracts drains one interact message per player per tick: opening a
// conversation, taking one of its rows, or closing it.
//
// Range enforcement is one comparison against the value the client was actually
// told (sense, above), not a second geometry implementation: a server that
// re-derived the reach could disagree with the badge it drew, and the player
// would see a prompt that does nothing. The stamp is one tick stale by
// construction (L17) — the sensor reads the previous tick's broadphase — which
// errs in the player's favour and is imperceptible at 30 Hz.
func (s *InteractionSystem) handleInteracts() {
	for _, p := range s.players {
		msg := p.Client().NextInteract()
		if msg == nil {
			continue
		}
		if msg.Close {
			// Leave / Escape / a second E. Unconditional: dismissing a panel is
			// never refused, whatever else the message says.
			p.SetConversingWith(0)
			continue
		}
		a := s.actorByID(msg.EntityID)
		if a == nil {
			continue // gone, or never a conversant
		}
		if msg.EntityID != p.Interactable() {
			// Out of range, or naming someone the player was never offered.
			// Silent: a stale keypress from a player who just walked away is
			// ordinary, not an error.
			continue
		}
		// A stunned player can neither open a conversation nor take a row
		// (plan-aura-drawbacks.md C2, P3). Checked after the range match, so a
		// stale keypress stays silent and only a press that would have worked
		// floats the reason; a Close (above) is never refused.
		if reason, held := model.HeldReason(p); held {
			if r, ok := p.(activationRejecter); ok {
				r.NoteActivationRejected(0, reason)
			}
			continue
		}

		if msg.NodeID == "" {
			// Open. refreshConversations builds the tree this same tick, so the
			// very next snapshot carries the panel. The quest ledger stamps the
			// conversant here — the single session-open point (plan-quests.md
			// C1) — keyed by the definition's MobID, never the process-local
			// entity id (L12); a set makes re-opens harmless.
			p.SetConversingWith(msg.EntityID)
			p.QuestLedger().NoteTalkedTo(a.MobID())
			continue
		}

		// Taking a row. ⚑ The reply is deliberately NOT sent back: the panel
		// already spoke it, straight out of the streamed row (D19/L24). All that
		// travels is the grant itself, through the spellbook, plus its
		// attribution banner.
		//
		// ⚑ Note what is NOT checked: whether this player has a session open, or
		// whether the node is where they were. Every apply stands on its own
		// merits — in range, node exists, its conditions pass, index valid, level
		// cleared, not already known — which is exactly what buys D16's
		// bookkeeping-free session.
		_, taught, ok := applyGrant(a.Interaction(), p, s.rows, s.travelFor(a, p),
			msg.NodeID, int(msg.OptionIndex), int(msg.GrantIndex))
		if !ok || taught == nil {
			continue
		}
		p.Client().SendUnlock(uint64(*taught), teachLabel(a))
	}
}

// refreshConversations ends the sessions that should end and rebuilds the tree
// for the ones that survive.
//
// Rebuilding every tick is what keeps the panel honest: a row taught this tick
// is gone from the next snapshot, with no invalidation logic to get wrong. It
// costs one present() per conversing player, and only while a panel is open.
func (s *InteractionSystem) refreshConversations() {
	// D22's hold, clear-then-set: derived fresh each tick from who is actually
	// talking, so it needs no reference counting and cannot leak a stuck actor.
	// ⚑ Two loops over slices rather than a per-tick map — the idle-alloc
	// discipline fe0044d0 exists to keep garbage out of the empty-server loop,
	// and this runs every tick whether anyone is talking or not.
	for _, a := range s.actors {
		a.SetConversing(false)
	}

	for _, p := range s.players {
		id := p.ConversingWith()
		if id == 0 {
			continue
		}

		// ⭐ THE CEREMONY GETS THE STAGE TO ITSELF (plan-ascension.md follow-up
		// ②). A running ascension channel ends the panel that started it, and
		// keeps ending it: E during the ten seconds stamps a session in
		// handleInteracts that this same Update clears, so no snapshot ever
		// carries a panel over a channelling character.
		//
		// ⚑ Derived here rather than fired once at the pick, which is what makes
		// the reopen case free — and it keeps the row source ignorant of
		// sessions, which it must be: it only ever sees a `learner`.
		//
		// ⚑ It reads the cast and does not touch it. Walking away is the
		// ceremony's last escape (P7) and works by cancelling that cast; a close
		// that cancelled would spend the pick the moment the panel shut.
		//
		// ⚑ The ceremony, not "a cast": Recall and Camp are ordinary presses and
		// must not tear down a panel somebody is reading.
		if sc := p.SkillComponent(); sc != nil && sc.CastingUtility == skills.UtilityAscend {
			p.SetConversingWith(0)
			continue
		}

		a := s.actorByID(id)
		switch {
		// The actor died or despawned. (A dead or disconnected PLAYER never
		// reaches here — RemoveEntity fans out to Remove, which drops them from
		// s.players.)
		case a == nil,
			// Walked out of talking range. Free to check: the badge already
			// recomputes this every tick, and comparing against the same stamp
			// keeps range enforcement to one number.
			//
			// ⚑ Combat is deliberately NOT in this list any more (Q1 §4.2):
			// D21's gate is overruled — see the sense() comment above. Range,
			// death, disconnect and despawn are the only end conditions.
			p.Interactable() != id:
			p.SetConversingWith(0)
			continue
		}

		c := present(a.Interaction(), p, s.rows, s.travelFor(a, p))
		if c == nil {
			// Nothing left to say to this player right now — the same condition
			// that would refuse to open one.
			p.SetConversingWith(0)
			continue
		}
		c.EntityID = id
		c.ActorName = actorName(a)
		c.ExitID = a.Interaction().ExitID
		p.SetConversation(c)
		a.SetConversing(true)
	}
}

// actorByID finds a registered conversant. The list is the handful of actors
// that carry a conversation, not every mob in the world.
func (s *InteractionSystem) actorByID(id uint64) Conversant {
	for _, a := range s.actors {
		if a.Basic().ID() == id {
			return a
		}
	}
	return nil
}

// speakToSensor fans one EntityMessage, anchored on the actor, to every player
// standing around it — reusing the existing chat wire
// (codec.EntityMessageFlatbufMarshal → Chat.showMessage → a floating bubble
// above the entity). Anyone in the sensor already tracks the actor in their
// viewport, so the bubble renders (this also sidesteps the Chat.showMessage
// throw-on-untracked bug). Latest-wins is automatic — every line shares the one
// entity_id, and the client shows the newest say. The bytes are marshalled once
// and fanned rather than per recipient.
//
// ⚑ It has exactly ONE caller now: ambient speech (D18). D13's private variant
// was retired with D19 — a conversation reply no longer travels at all, because
// the text already rode the streamed tree and the panel spoke it locally. So the
// fan-out survived the thing it was contrasted against, and public is now the
// only audience there is.
func speakToSensor(a Conversant, lines, ids []string) {
	bytes := marshalSay(a, lines, ids)
	for c := range a.Sensor().Collisions() {
		p, ok := c.Shape().UserData.(model.PlayerEntity)
		if !ok {
			continue
		}
		p.Client().SendMessage(bytes)
	}
}

// sayToPlayer speaks one line ABOVE THAT PLAYER, to that player alone: the
// per-player half of the ambient fan-out above, and the ascension loop's
// failure surface (plan-ascension.md P14).
//
// ⚑ Anchored on the player's OWN entity because the two callers have no actor
// to speak as. The completed ceremony's refusal happens inside the SkillSystem,
// and the transaction's failure is observed by a drain that holds a client
// UUID and nothing else.
func sayToPlayer(p model.PlayerEntity, line lang.Message) {
	builder := flatbuffers.NewBuilder(64)
	msg := codec.KeyedEntityMessageFlatbufMarshal(builder, p.Basic().ID(), line, AuraApi.EntityMessageKindChat)
	builder.Finish(msg)
	p.Client().SendMessage(builder.FinishedBytes())
}

// marshalSay sends the lines keyed by their stable ids (plan-localization.md
// C3): the client shows each conv.<id> from its /lang bundle, the English as
// the fallback. Lines without ids (test fixtures) go out unkeyed.
func marshalSay(a Conversant, lines, ids []string) []byte {
	builder := flatbuffers.NewBuilder(64)
	m := lang.Literal(strings.Join(lines, "\n"))
	if len(ids) == len(lines) && len(ids) > 0 && ids[0] != "" {
		m.Key, m.Args = lang.KeyContentLines, []lang.Arg{lang.List("ids", ids)}
	}
	entityMessage := codec.KeyedEntityMessageFlatbufMarshal(builder, a.Basic().ID(), m, AuraApi.EntityMessageKindChat)
	builder.Finish(entityMessage)
	return builder.FinishedBytes()
}

// learner is the player surface the evaluator mutates/reads — a subset of
// model.PlayerEntity kept narrow so the unit test's fake stays small (the same
// pattern as skillEntity). model.PlayerEntity satisfies it.
type learner interface {
	SkillComponent() *skills.SkillComponent
	Progression() model.PlayerProgression
	ApplyRecipeCascade()
	// QuestLedger is what a quest_at_stage condition reads and what the quest
	// grant kinds drive (plan-quests.md C2). ⚑ It is read on the PRESENT path, per
	// tick per conversing player, so every call it takes must be an O(1) map read
	// (L15). It is also the evaluator's only new input surface — the one real
	// coupling point between the conversation container and the quest system.
	QuestLedger() *quests.Ledger
	// AddExperience is grant_xp's front door, deliberately the same one the XP
	// cheat and every kill use: level derivation, the clamp at 1, heal-to-new-full
	// and the milestone-unlock cascade all live behind it, and a second XP path
	// would be a second set of level-up bugs (L9).
	AddExperience(experience uint64)
	// BloodlineUnlocks are the reward keys this character's SLOT has already
	// spent across its past ascensions, carried on the player since join
	// (plan-ascension.md D16, §12.4 C2a step 3). The ascension row source filters
	// on these and NOT on the spellbook: a skill learned from a world drop is not
	// a spent unlock, and confusing the two hides a reward the bloodline is still
	// owed. Read on the per-tick present path, so it stays a plain slice.
	BloodlineUnlocks() []string
	// BloodlineAscensions is how many lives this slot has already spent
	// (plan-ascension.md D18 tier B): what a `bloodline_ascensions` gate reads,
	// and the first reader the ticket field has ever had.
	BloodlineAscensions() int
	// HasCapability is what a character entry lets this player do
	// (plan-character-entries D2): the Fly row asks it on the present path and
	// on apply, so it must stay a cheap spellbook walk.
	HasCapability(c skills.Capability) bool
	// AccountID is which account is reading, and the memorial is its only
	// consumer (D25: one global list with the reader's own names marked). Like
	// the two above it is a session-constant fact resolved at /select, so it is a
	// plain field read on the per-tick present path.
	AccountID() int64
	// CeremonyDraft is the ascension walk in progress with the actor this player
	// is talking to (plan-ascension-ceremony.md D4): a step pick writes it, the
	// summary reads it, Confirm copies it into the stash.
	CeremonyDraft() *skills.CeremonyDraft
	// AppearanceOwned is every locked look this character owns, as flat
	// indices (plan-appearance.md C5): a look step offers only the rest
	// (plan-ascension-ceremony.md D7). A plain slice, read per tick.
	AppearanceOwned() []uint16
}

// RowSource supplies the rows a node's authored tree cannot carry
// (plan-ascension.md §4.2, P10). Some lists are per-player and composed at
// render time: what a bloodline may still learn, and the names cut into C3's
// memorial. The node declares WHERE its rows come from (`node.Rows`, a
// mobs.RowSourceKind) and this answers with them.
//
// ⭐ IT TAKES THE NODE, NOT THE KIND (plan-ascension-sites.md P2), and that is a
// simplification rather than an addition: the kind is already `node.Rows`, both
// call sites already hold the node, and the mux dispatches exactly as it did.
// The reason it had to change is that a site OWNS things the kind cannot carry —
// its price, which C1 snapshots onto the pick from `node.Gate`, and its
// reward list (C3) — so a provider serving a global catalog for a global kind
// could never tell two stones apart.
//
// ⚑ It is threaded as an ARGUMENT through present/applyGrant rather than held
// on the system, so present() stays PURE: the property its own doc calls the
// entire point of the presentation/mutation split. It also means a new call
// site cannot silently forget the source: it does not compile without one.
//
// ⚑ PresentRows runs per tick per conversing player, so it is under the same
// O(1)-in-memory-reads-only rule as everything else on this path (L15). No
// provider may query a database or walk the world to answer it.
//
// ⚑ The two halves must agree, exactly as presentOptions and applyGrant must:
// ApplyRow is handed back the indices PresentRows put on the wire, and a
// provider that refuses a row it just presented makes the optimistic panel lie
// (L24). TestPresentAndApplyGrant_CannotDisagree_OnGeneratedRows is that pin.
// ⭐ A TAKEABLE generated row must carry a GrantIndex other than
// model.ConversationNoGrant (255). That value means "navigation row" to the
// client, and `Conversation.ts` only sends a row whose grantIndex is NOT 255,
// so a pickable row emitted with the sentinel is walked locally and never
// reaches the server at all. The feature dead-ends inside the panel while every
// Go test on this path stays green, because nothing in Go can see that send.
// Generated rows use 0.
//
// ⚑ The machinery does NOT run destinationVisible over generated rows: a
// provider that emits a `Next` owns that check itself. Neither known consumer
// emits one (the catalog's rows take an action, the memorial's are inert), which
// is why this is a documented contract rather than a branch.
type RowSource interface {
	// PresentRows builds this node's rows for p, right now. The rows carry
	// their own OptionIndex, which is how a filtered list stays addressable.
	PresentRows(node *mobs.InteractionNode, p learner) []model.ConversationOption
	// ApplyRow hands over the row at these indices, reporting whether it was
	// taken. A refusal is silent and ordinary, like every other stale click.
	ApplyRow(node *mobs.InteractionNode, p learner, option, grant int) (reply string, ok bool)
}

// AscensionSource is the ascension catalog as its TWO consumers need it: the
// InteractionSystem renders its rows, and the SkillSystem re-judges the stashed
// pick when the ceremony's channel completes (§12.4 C2a step 5).
//
// ⚑ One object, wired twice, deliberately. The alternative is the SkillSystem
// holding its own copy of the catalog, and then "what the panel offered" and
// "what the channel will accept" become two answers that can drift.
type AscensionSource interface {
	RowSource
	// CompleteAscension re-judges every confirmed pick against p right now and
	// builds the grants (plan-ascension-ceremony.md D9). A stash is not a valid
	// pick: gates can regress during the ten seconds a channel runs, and one
	// pick that fails refuses the whole ascension.
	CompleteAscension(p learner, pick *skills.AscensionPick) (persist.AscensionRequest, bool)
}

// present builds the personalised conversation tree for p (chunk 3b-ii, D16).
//
// ⚑ It is PURE: it reads the spellbook and the level and mutates nothing. That
// is the entire point of the split — a panel that shows options before they are
// taken cannot be the same pass that applies them, which is why 3a's evaluate()
// (presentation and mutation in one breath) had to go.
//
// It serialises EVERY node whose conditions pass rather than walking the graph,
// so an authored cycle needs no check: there is no traversal to run away. nil
// means the actor has nothing to say to this player right now.
//
// The caller stamps EntityID and ActorName — this function only knows content.
func present(in *mobs.Interaction, p learner, src RowSource, travel travelSeam) *model.Conversation {
	// Which nodes survive their conditions, so an option pointing at a hidden
	// one can be hidden too. Built once per call rather than re-checked per
	// option, and only while a panel is actually open.
	//
	// ⚑ The entry node is read off this map rather than from a second pass (L15):
	// conditionsPass used to run TWICE per node — once in selectNode, once here —
	// and quest conditions multiply whatever this costs, since present() runs per
	// tick for every conversing player. Same answer, half the evaluations: the
	// entry node IS the first visible one, which is selectNode's definition.
	visible := make(map[string]bool, len(in.Nodes))
	entry := ""
	for i := range in.Nodes {
		if !conditionsPass(in.Nodes[i].Gate, p) {
			continue
		}
		visible[in.Nodes[i].ID] = true
		if entry == "" {
			entry = in.Nodes[i].ID
		}
	}
	if entry == "" {
		return nil // nothing to say to this player right now
	}

	byNode := make(map[string][]model.ConversationOption, len(in.Nodes))
	for i := range in.Nodes {
		node := &in.Nodes[i]
		if !visible[node.ID] {
			continue
		}
		byNode[node.ID] = presentOptions(in, node, p, visible, src, travel)
	}
	pruneEmptyDestinations(in, byNode)

	c := &model.Conversation{EntryNode: entry}
	for i := range in.Nodes {
		node := &in.Nodes[i]
		if !visible[node.ID] {
			continue
		}
		lines, lineIDs := spokenLines(node, p)
		c.Nodes = append(c.Nodes, model.ConversationNode{
			ID:      node.ID,
			Lines:   lines,
			LineIDs: lineIDs,
			Options: byNode[node.ID],
			// The display the client picks (plan-ascension-ceremony.md D8).
			Rows: string(node.Rows),
		})
	}
	stampQuestMarkers(in, c, p)
	return c
}

// spokenLines is the node's lines this player hears: all of them when none is
// gated (the authored slices, shared, nothing allocated), else a filtered copy
// with the ids kept parallel.
func spokenLines(node *mobs.InteractionNode, p learner) (lines, ids []string) {
	if node.LineGates == nil {
		return node.Lines, node.LineIDs
	}
	for i, line := range node.Lines {
		if !conditionsPass(node.LineGates[i], p) {
			continue
		}
		lines = append(lines, line)
		if i < len(node.LineIDs) {
			ids = append(ids, node.LineIDs[i])
		}
	}
	return lines, ids
}

// pruneEmptyDestinations drops every pure-navigation row whose target node has
// nothing left to show (PO 2026-08-02): a node that AUTHORED options but
// currently presents none of them is nothing but Back, and a row promising it
// is a button that leads nowhere. Lore leaves — nodes that never authored
// options — stay reachable, their lines are the content. Grant-bearing rows are
// never touched here; their visibility is CanApply's and the spellbook's call.
//
// Runs to a fixed point so the prune cascades through pure selection nodes
// (the nesting shape ruled for multi-quest NPCs). Each pass only ever removes
// rows, so it terminates regardless of authored cycles — the same reason
// present() itself needs no cycle check.
func pruneEmptyDestinations(in *mobs.Interaction, rows map[string][]model.ConversationOption) {
	hasAuthored := make(map[string]bool, len(in.Nodes))
	for i := range in.Nodes {
		hasAuthored[in.Nodes[i].ID] = len(in.Nodes[i].Options) > 0
	}
	for changed := true; changed; {
		changed = false
		for id, rs := range rows {
			kept := rs[:0]
			for _, r := range rs {
				if r.GrantIndex == model.ConversationNoGrant &&
					hasAuthored[r.Next] && len(rows[r.Next]) == 0 {
					changed = true
					continue
				}
				kept = append(kept, r)
			}
			rows[id] = kept
		}
	}
}

// presentOptions turns one node's authored options into the rows a player sees.
//
// An option with grants becomes one row PER grant — which is what makes the 11
// NPCs nobody re-authored into trees render correctly with zero content work
// (D17): their single nameless multi-grant option shows up as one labelled row
// per skill. An option with no grants is a navigation row.
func presentOptions(in *mobs.Interaction, node *mobs.InteractionNode, p learner,
	visible map[string]bool, src RowSource, travel travelSeam) []model.ConversationOption {
	// A source node's rows are GENERATED, and the loader guarantees it authored
	// none: the two would share one index space (P10). ⚑ A missing provider
	// fails CLOSED, like everything else on this path: the node keeps its lines,
	// which are exactly what it says when the list is empty anyway (D14).
	if node.Rows != "" {
		if src == nil {
			return nil
		}
		return src.PresentRows(node, p)
	}

	sc := p.SkillComponent()
	level := p.Progression().Level

	var rows []model.ConversationOption
	for oi := range node.Options {
		opt := &node.Options[oi]
		// A row leading to a node this player cannot see would be a button that
		// goes nowhere. The loader guarantees Next names a real node; conditions
		// are what make it conditionally absent. ⚑ applyGrant enforces the same
		// rule via destinationVisible — the two ends disagreeing was N1.
		if opt.Next != "" && !visible[opt.Next] {
			if row, shown := lockedGateRow(in, oi, opt, p); shown {
				rows = append(rows, row)
			}
			continue
		}

		// D13: a row whose kind needs a capability this player lacks is shown
		// locked, about the entry that would open it. ⚑ Ahead of EVERY
		// kind-specific branch below (L17), or a gated travel, campfire or
		// quest row would render open.
		if g := missingCapability(opt, p); g != nil {
			rows = append(rows, lockedCapabilityRow(oi, opt, g))
			continue
		}

		if len(opt.Grants) == 0 {
			rows = append(rows, model.ConversationOption{
				OptionIndex: uint8(oi),
				GrantIndex:  model.ConversationNoGrant,
				Text:        opt.Text,
				TextID:      opt.ID,
				Next:        opt.Next,
			})
			continue
		}

		// ⭐ A quest-bearing option is ONE row, not one row per grant (§5, PO-ruled):
		// its grants are a BUNDLE — the quest op plus its rewards — applied together
		// or not at all. That is the opposite of a flat teaching list, where several
		// grants under one option are a MENU of independent teachings. The loader
		// guarantees the quest grant leads, so the row addresses index 0.
		//
		// ⭐ Shown iff its ledger op would succeed (Q1 §4.1 ②) — D17's already-known
		// rule applied to a second grant kind. CanApply is the SAME judgement the
		// mutating ops run (L3), so an Accept row vanishes the moment the quest is
		// running while its sibling questions stay, and a turn-in appears exactly
		// when it can be taken — with nothing new to author.
		if opt.Grants[0].Kind.IsQuestKind() {
			if !p.QuestLedger().CanApply(&opt.Grants[0]) {
				continue
			}
			row := model.ConversationOption{
				OptionIndex: uint8(oi),
				GrantIndex:  0,
				Text:        opt.Text,
				TextID:      opt.ID,
				Next:        opt.Next,
				Reply:       opt.Grants[0].Line,
				ReplyID:     opt.Grants[0].LineID,
			}
			// Its QuestMarker and QuestLevel are stamped once the tree is built
			// (stampQuestMarkers, plan-dialogue-quest-icons.md D2).
			rows = append(rows, row)
			continue
		}

		for gi := range opt.Grants {
			g := &opt.Grants[gi]
			if g.Kind == mobs.GrantTravelTo {
				rows = append(rows, travelRow(oi, gi, opt, g, travel))
				continue
			}
			if g.Kind.IsCampfireKind() {
				rows = append(rows, model.ConversationOption{
					OptionIndex: uint8(oi),
					GrantIndex:  uint8(gi),
					Text:        opt.Text,
					TextID:      opt.ID,
					Reply:       g.Line,
					ReplyID:     g.LineID,
				})
				continue
			}
			if g.Kind != mobs.GrantTeachSkill {
				// A reward inside a quest bundle is reached through its row, above;
				// it is never separately takeable. Nothing else can appear here — the
				// loader refuses a grant_xp with no quest op on the same option, and
				// refuses a travel_to or campfire row sharing an option with anything.
				continue
			}
			// "Things already learned are not shown in that list" — the PO brief
			// verbatim. Under 3a this was a silent skip mid-walk; it is
			// visibility now, and it is why a presented index is not an
			// authored one (L21).
			if sc.HasDiscovered(g.Skill.ID) {
				continue
			}

			locked := level < g.RequiredLevel
			// D20: a locked row is shown with its wall named, so each NPC is a
			// signpost for progression. But it says NOTHING when clicked (Q1/R1):
			// the greying and the named wall already carry the message, so a
			// locked row rides with an empty Reply and applyTeach refuses it
			// silently — the deliberate twin that keeps the two ends agreeing.
			// A shared teach line names the skill as {skill} (stock.teach-skill):
			// the English reply fills it, the client fills its own from SkillID.
			reply, replyID := lang.FillSkill(g.Line, g.Skill.Display()), g.LineID
			if locked {
				reply, replyID = "", ""
			}
			// An authored label wins; otherwise the skill names its own row.
			// Several grants under one authored Text would all read alike, so
			// the skill's own name is the honest fallback there.
			//
			// ⛑ THROUGH Display(), NEVER DeriveDisplayName ON THE RAW NAME.
			// Deriving re-implements the registry's rule and silently drops the
			// authored `displayName` override, which is the whole reason the
			// override exists (`Rime-Burst`, `Call for Aid`). This is the C3
			// defect (plan-ascension.md §13.8) in its second home; it was latent
			// only because no NPC yet teaches one of the five skills that
			// author one.
			text, textID := opt.Text, opt.ID
			if text == "" || len(opt.Grants) > 1 {
				// The client names it from SkillID in its own language.
				text, textID = g.Skill.Display(), ""
			}
			rows = append(rows, model.ConversationOption{
				OptionIndex:   uint8(oi),
				GrantIndex:    uint8(gi),
				Text:          text,
				Next:          opt.Next,
				Locked:        locked,
				RequiredLevel: uint8(min(g.RequiredLevel, 255)),
				Reply:         reply,
				TextID:        textID,
				ReplyID:       replyID,
				// ⚑ Set on the LOCKED row too, the same rule the ascension
				// catalog follows: a wall is only worth naming if the player can
				// read what is behind it (plan-ascension.md §13.9).
				SkillID: uint16(g.Skill.ID),
			})
		}
	}
	return dropCampfireRowsAQuestRowCarries(node, rows)
}

// dropCampfireRowsAQuestRowCarries hides a plain campfire row while a shown
// quest row carries the same campfire kind (plan-playtest-round-2.md RT4 R23):
// the fire's Bind & Restock steps aside for the bind quest's row, which binds
// too, so the panel never offers one act twice.
func dropCampfireRowsAQuestRowCarries(node *mobs.InteractionNode, rows []model.ConversationOption) []model.ConversationOption {
	var carried []mobs.GrantKind
	for _, r := range rows {
		opt := &node.Options[r.OptionIndex]
		if r.Locked || len(opt.Grants) == 0 || !opt.Grants[0].Kind.IsQuestKind() {
			continue
		}
		for _, g := range opt.Grants[1:] {
			if g.Kind.IsCampfireKind() {
				carried = append(carried, g.Kind)
			}
		}
	}
	if len(carried) == 0 {
		return rows
	}
	kept := rows[:0]
	for _, r := range rows {
		opt := &node.Options[r.OptionIndex]
		plain := r.GrantIndex != 255 && int(r.GrantIndex) < len(opt.Grants) &&
			!opt.Grants[0].Kind.IsQuestKind() && slices.Contains(carried, opt.Grants[r.GrantIndex].Kind)
		if !plain {
			kept = append(kept, r)
		}
	}
	return kept
}

// travelClosedReason is the wall a travel_to row names when it has no
// destination (plan-portal-spells.md C1). ONE line for every way the far end can
// be missing - the owner never bound a fire, or their connection took the anchor
// with it - because all of them mean the same thing to the player standing in
// front of the portal, and it is the true statement: this leads nowhere.
// [PLACEHOLDER] wording.
const travelClosedReason = "its far end is gone"

// travelRow renders one travel_to grant, locked when the destination cannot
// resolve.
//
// ⚑ The locked shape is the teaching row's, not lockedGateRow's: it keeps its
// real GrantIndex (so a crafted click lands on applyTravel, which refuses it in
// the same breath) and rides with an empty Reply, which is Q1/R1's inert locked
// row. `Next` is dropped - the loader refuses one on a travel row anyway, and a
// locked row leads nowhere by construction.
func travelRow(oi, gi int, opt *mobs.InteractionOption, g *mobs.InteractionGrant,
	travel travelSeam) model.ConversationOption {
	if travel == nil || !travel.CanReach(g.Travel, g.Anchor) {
		return model.ConversationOption{
			OptionIndex: uint8(oi),
			GrantIndex:  uint8(gi),
			Text:        fmt.Sprintf("%s - locked: %s", opt.Text, travelClosedReason),
			TextID:      opt.ID,
			Locks:       []model.LockReason{{Kind: model.LockTravelClosed}},
			Locked:      true,
		}
	}
	return model.ConversationOption{
		OptionIndex: uint8(oi),
		GrantIndex:  uint8(gi),
		Text:        opt.Text,
		TextID:      opt.ID,
		Reply:       g.Line,
		ReplyID:     g.LineID,
		// ⭐ THE ONE PLACE THE DIRECTION IS SET, and it is derived rather than
		// authored (D7): every travel_to row in the game passes through here, so
		// both ends of a passage get the right way round with nothing to author
		// and nothing to keep in sync. A seam-less world reports none, which is
		// the same fail-soft the locked branch above takes.
		Travel: travel.Direction(g.Travel, g.Anchor),
	}
}

// missingCapability is the first grant on opt whose kind needs a capability
// this player lacks (plan-character-entries D13), or nil. present and
// applyGrant both ask it, once, before any kind-specific branch.
func missingCapability(opt *mobs.InteractionOption, p learner) *mobs.InteractionGrant {
	for gi := range opt.Grants {
		g := &opt.Grants[gi]
		if need := g.Kind.RequiredCapability(); need != skills.CapabilityNone && !p.HasCapability(need) {
			return g
		}
	}
	return nil
}

// lockedCapabilityRow is a row whose kind needs a capability the player lacks
// (the Fly row, D3/D13): greyed, inert, about the entry that would open it (the
// loader resolves g.Carrier to the lowest-id carrier), walled by that entry's
// skill_level reason, which the client already words (R22). The reason comes
// from the same mapping a `capability` condition uses (LockReasonOf), so the
// two cannot drift. No new wire field.
func lockedCapabilityRow(index int, opt *mobs.InteractionOption, g *mobs.InteractionGrant) model.ConversationOption {
	row := model.ConversationOption{
		OptionIndex: uint8(index),
		GrantIndex:  0,
		Text:        opt.Text,
		TextID:      opt.ID,
		Locked:      true,
	}
	if g.Carrier != nil {
		row.SkillID = uint16(g.Carrier.ID)
		row.Locks = []model.LockReason{model.LockReasonOf(mobs.InteractionCondition{
			Kind: mobs.ConditionCapability, Capability: g.Kind.RequiredCapability(), SkillID: g.Carrier.ID,
		})}
	}
	return row
}

// lockedGateRow renders a row whose destination this player cannot reach yet,
// with the destination's gate NAMED (plan-ascension-sites.md C2 / D2). shown is
// false for every row that did not opt in, which is nearly all of them.
//
// ⭐ WHY THIS EXISTS: a site's price lives on the node it gates, and until this
// row an unqualified player saw only the fallback greeting, so the price
// survived to them solely as prose an author had typed alongside the gate. That
// is the same duplication C1 took out of Go, one layer down, and it goes stale
// the same way.
//
// ⛑ THE ROW LEADS NOWHERE, AND EVERY EMPTY FIELD IS LOAD-BEARING:
//   - Next is dropped, because the destination is NOT in the streamed tree at
//     all (present serialises visible nodes only). The client gives a locked row
//     no handler, but this is the belt to that brace.
//   - the empty Next is also what carries it past pruneEmptyDestinations, which
//     drops navigation rows whose target shows nothing, precisely what a gated
//     target looks like from here. This row IS its own content.
//   - Reply is empty and GrantIndex is the navigation sentinel: Q1/R1's inert
//     locked row, the same twin the teaching and catalog rows keep.
//
// ⚑ The gate is composed by describeConditions, shared with the ascension
// catalog's own locked rows, so a site's price and a reward's price cannot drift
// into two dialects.
func lockedGateRow(in *mobs.Interaction, index int, opt *mobs.InteractionOption,
	p learner) (model.ConversationOption, bool) {
	if !opt.LockedWhenGated {
		return model.ConversationOption{}, false
	}
	// The loader guarantees both (a real destination, carrying conditions); a
	// nil here would render a row locked for no stated reason, which reads as
	// broken rather than as a wall.
	dest := nodeByID(in, opt.Next)
	if dest == nil || len(dest.Gate.Conditions) == 0 {
		return model.ConversationOption{}, false
	}
	return model.ConversationOption{
		OptionIndex: uint8(index),
		GrantIndex:  model.ConversationNoGrant,
		Text:        fmt.Sprintf("%s - locked: %s", opt.Text, describeConditions(dest.Gate, p)),
		TextID:      opt.ID,
		Locks:       lockReasons(dest.Gate, p),
		LocksAny:    dest.Gate.Mode == mobs.ConditionModeAny,
		Locked:      true,
	}, true
}

// applyGrant hands over exactly ONE grant — the row the player clicked, and
// nothing else (D17: a list is not a walk, so clicking Ignite teaches Ignite).
// The one exception is a QUEST row, which is one row made of several grants and is
// applied as a unit; see applyQuestRow.
//
// ⚑ Every check is on the row's OWN merits, never on the path taken to reach
// it: that is precisely what lets the server keep two session fields and no node
// bookkeeping while the client navigates locally (D16). The indices are the
// AUTHORED ones the client was streamed, so they index the definition directly
// (L21).
//
// ok=false is a silent refusal — a stale click from a player who just walked
// away is ordinary, not an error. A LOCKED row is refused the same way (Q1/R1):
// it renders greyed with its wall named, and that is the whole answer.
//
// The returned reply is deliberately NOT sent anywhere: the panel already said
// it, straight out of the streamed row (D19/L24). It exists so a test can prove
// the two cannot disagree.
func applyGrant(in *mobs.Interaction, p learner, src RowSource, travel travelSeam,
	nodeID string, option, grant int) (reply string, taught *skills.SkillID, ok bool) {
	node := nodeByID(in, nodeID)
	if node == nil || !conditionsPass(node.Gate, p) {
		return "", nil, false
	}
	// ⭐ A source node routes WHOLE to its provider, and the node gate above is
	// what makes that safe: the provider judges its ROWS on their own merits, so
	// a skipped gate here would let a crafted message walk straight past a
	// condition the panel enforces.
	//
	// ⚑ THE PROVIDER SEEING THE NODE DOES NOT MOVE THAT CHECK (P2). It is handed
	// the node so it can serve what the node OWNS — a site's price, a site's
	// reward list — and it may read `node.Gate` for its own purposes; but
	// the gate that decides whether this player may speak to this node at all is
	// evaluated here, once, for every kind of node alike.
	//
	// ⚑ A generated row hands over no skill of its own: nothing here goes into
	// the spellbook, so there is no unlock banner and `taught` stays nil.
	if node.Rows != "" {
		if src == nil {
			return "", nil, false
		}
		reply, ok := src.ApplyRow(node, p, option, grant)
		return reply, nil, ok
	}
	if option < 0 || option >= len(node.Options) {
		return "", nil, false
	}
	opt := &node.Options[option]
	// N1 (plan-quests.md C0): presentOptions hides a row whose `next` names a
	// node this player cannot see, so accepting one here would grant something
	// that was never on screen. ⚑ The two directions are NOT symmetric by
	// accident — TestPresentAndApplyGrant_CannotDisagree iterates only presented
	// rows and proves presented ⇒ accepted; this is the converse L24 asked for,
	// and it is the shape of every quest turn-in row (reward plus follow-up
	// node), which is why it is fixed before the vocabulary that authors it.
	if !destinationVisible(in, opt, p) {
		return "", nil, false
	}
	if grant < 0 || grant >= len(opt.Grants) {
		return "", nil, false
	}
	// ⛔ A quest row is reached through its lead grant ONLY, and this is checked
	// before any per-kind dispatch below: a quest row's rewards (a teach, XP, a
	// trailing offer) are paid by applyQuestRow once the quest op succeeded.
	// The teach case used to come first, so a crafted message naming a reward's
	// index took the skill with the quest unmoved.
	if opt.Grants[0].Kind.IsQuestKind() && grant != 0 {
		return "", nil, false
	}
	// The locked capability row's twin (D13): refused before any kind is
	// dispatched, for every grant on the option (a bundle pays them all).
	if missingCapability(opt, p) != nil {
		return "", nil, false
	}
	g := &opt.Grants[grant]
	switch {
	case g.Kind == mobs.GrantTeachSkill:
		return applyTeach(g, p)
	case g.Kind == mobs.GrantTravelTo:
		return applyTravel(g, travel)
	case g.Kind.IsCampfireKind():
		if travel == nil || !travel.Campfire(g.Kind) {
			return "", nil, false
		}
		return g.Line, nil, true
	case grant == 0 && g.Kind.IsQuestKind():
		return applyQuestRow(opt, p, travel)
	default:
		// A quest row's rewards are reached through the row itself (grant 0), never
		// addressed directly — and a bare navigation row is not a grant at all.
		return "", nil, false
	}
}

// applyTeach adds one skill to the spellbook: the original kind, unchanged.
func applyTeach(g *mobs.InteractionGrant, p learner) (string, *skills.SkillID, bool) {
	sc := p.SkillComponent()
	if sc.HasDiscovered(g.Skill.ID) {
		// Not presented, so this can only be a stale click or a crafted one.
		return "", nil, false
	}
	if p.Progression().Level < g.RequiredLevel {
		// A locked row is inert (Q1/R1): presented greyed with an empty Reply,
		// and refused here like any stale click — the greying already said it.
		return "", nil, false
	}

	sc.Discover(g.Skill.ID)
	p.ApplyRecipeCascade()
	id := g.Skill.ID
	return g.Line, &id, true
}

// applyTravel moves the player through a portal (plan-portal-spells.md D3). It
// is the one grant that puts nothing in the spellbook, so `taught` stays nil and
// no unlock banner follows it.
//
// ⚑ The refusal is the LOCKED row's twin, exactly as applyTeach's level check is:
// present() rendered this row greyed with the wall named and an empty Reply, and
// this refuses it silently. It also covers what the panel could not: the owner
// dropping between the render and the click.
func applyTravel(g *mobs.InteractionGrant, travel travelSeam) (string, *skills.SkillID, bool) {
	if travel == nil || !travel.Travel(g.Travel, g.Anchor) {
		return "", nil, false
	}
	return g.Line, nil, true
}

// applyQuestRow applies a whole quest row: the quest op that leads it, then every
// reward behind it (§5, PO-ruled).
//
// ⚑ The order is the transaction. The ledger op runs FIRST and a refusal abandons
// the entire row, which is what stops a re-clicked turn-in from paying out twice —
// the ledger is the only thing that knows the quest has already moved, so nothing
// may be handed over before it has spoken. This is why the loader forces the quest
// grant to sit at index 0 rather than merely somewhere in the option.
//
// A refusal is silent and ordinary: a stale click from a player whose quest state
// changed a tick ago looks exactly like this.
func applyQuestRow(opt *mobs.InteractionOption, p learner, travel travelSeam) (string, *skills.SkillID, bool) {
	lead := &opt.Grants[0]
	ledger := p.QuestLedger()
	if ledger == nil {
		return "", nil, false
	}

	switch lead.Kind {
	case mobs.GrantOfferQuest:
		if err := ledger.AcceptAt(lead.Quest, lead.ToStage); err != nil {
			return "", nil, false
		}
	case mobs.GrantAdvanceQuest:
		if err := ledger.AdvanceDialogue(lead.Quest, lead.FromStage, lead.ToStage); err != nil {
			return "", nil, false
		}
	default:
		return "", nil, false
	}

	// The quest moved, so the rewards are owed. Each is idempotent or additive on
	// its own, and the ledger op above cannot succeed twice for the same edge.
	var taught *skills.SkillID
	for i := 1; i < len(opt.Grants); i++ {
		g := &opt.Grants[i]
		switch g.Kind {
		case mobs.GrantXP:
			p.AddExperience(g.XP)
		case mobs.GrantTeachSkill:
			sc := p.SkillComponent()
			if sc.HasDiscovered(g.Skill.ID) {
				continue // already knows it; the quest still advanced
			}
			sc.Discover(g.Skill.ID)
			p.ApplyRecipeCascade()
			id := g.Skill.ID
			taught = &id
		case mobs.GrantOfferQuest:
			// The next quest, handed over (plan-region-identity.md R2): a
			// refusal (already running, or done) skips this reward alone, the
			// way a skill already known is skipped above.
			_ = ledger.AcceptAt(g.Quest, g.ToStage)
		case mobs.GrantBindRestock:
			// The bind quest's row binds too (RT4 R23). The quest has moved by
			// now, the atomic rule's order; the row stands on the fire, so the
			// seam refuses only when there is none (a test without travel).
			if travel != nil {
				travel.Campfire(g.Kind)
			}
		}
	}
	// The reply is the QUEST grant's line — the actor's answer to the row, which is
	// what the panel already spoke from the streamed row (D19/L24).
	return lead.Line, taught, true
}

// destinationVisible reports whether an option's `next` names a node this
// player can see — the rule presentOptions applies when it hides a row, stated
// once so applyGrant cannot drift from it (N1). presentOptions itself reads the
// visibility map it already built rather than calling this, which is the same
// predicate one lookup cheaper (L15); the one case only this form covers is a
// `next` naming no node at all, which the loader rejects at boot and which
// therefore fails closed here rather than panicking.
func destinationVisible(in *mobs.Interaction, opt *mobs.InteractionOption, p learner) bool {
	if opt.Next == "" {
		return true
	}
	dest := nodeByID(in, opt.Next)
	return dest != nil && conditionsPass(dest.Gate, p)
}

func nodeByID(in *mobs.Interaction, id string) *mobs.InteractionNode {
	for i := range in.Nodes {
		if in.Nodes[i].ID == id {
			return &in.Nodes[i]
		}
	}
	return nil
}

// ⚑ selectNode is GONE (L15). It picked the first node whose conditions pass —
// which is exactly the first entry present() puts in its visibility map, so it was
// a second implementation of one rule that also doubled the condition evaluations
// on the per-tick present() path. The rule now lives there, once.

// conditionsPass judges a gate: under all every condition must hold, under any
// one is enough, and an empty list passes in both (plan-quest-dialogue.md D7).
func conditionsPass(gate mobs.Gate, p learner) bool {
	if len(gate.Conditions) == 0 {
		return true
	}
	wantAny := gate.Mode == mobs.ConditionModeAny
	for _, c := range gate.Conditions {
		if conditionHolds(c, p) == wantAny {
			return wantAny
		}
	}
	return !wantAny
}

// conditionHolds judges one condition. Every kind fails closed when it cannot
// answer, so under any an unanswerable entry never opens the gate either.
func conditionHolds(c mobs.InteractionCondition, p learner) bool {
	switch c.Kind {
	case mobs.ConditionMinLevel:
		if p.Progression().Level < uint32(c.Value) {
			return false
		}
	case mobs.ConditionBloodlineAscensions:
		// One int compare. It is session-constant by construction, since
		// ascending ends the session, so nothing can invalidate it while a
		// player is reading the row it gates.
		if p.BloodlineAscensions() < c.Value {
			return false
		}
	case mobs.ConditionQuestAtStage:
		// One O(1) map read (L15). A nil ledger fails closed with everything
		// else here — a conversation is not the place to panic, and the
		// unconditional fallback node still speaks.
		if !p.QuestLedger().MatchesStage(c.Quest, c.Stage) {
			return false
		}
	case mobs.ConditionKillsThisLife:
		// ⭐ AN UNRESOLVED SPECIES FAILS CLOSED. Zero is what SpeciesID holds
		// when no load-time pass filled it in, and counting "kills of mob 0"
		// would answer about the wrong species rather than refuse. The loaders
		// make this unreachable; it is here because the cost of being wrong is
		// a gate that opens for the wrong reason, which is worse than one that
		// never opens.
		if c.SpeciesID == 0 {
			return false
		}
		// One O(1) map read, same as above, and a nil ledger fails closed the
		// same way (the guard lives in KillCount).
		if p.QuestLedger().KillCount(c.SpeciesID) < uint64(c.Value) {
			return false
		}
	case mobs.ConditionSkillLevel:
		// An unresolved skill fails closed, the kills_this_life rule above.
		if c.SkillID == 0 || p.SkillComponent().SkillLevel(c.SkillID) < c.Value {
			return false
		}
	case mobs.ConditionCapability:
		// Has-only (D14). An unresolved carrier fails closed, the same rule:
		// the loader makes it unreachable. One spellbook walk (L15).
		if c.SkillID == 0 || !p.HasCapability(c.Capability) {
			return false
		}
	default:
		// Unreachable: the loader rejects an unknown kind at boot, which is
		// the point of the parse table. Failing closed here keeps a future
		// kind from silently passing every check before it is implemented.
		return false
	}
	return true
}

// teachLabel is the keyed "Taught by: X" unlock label (plan-localization.md
// C2): the teacher as a mob reference the client names in its own language.
func teachLabel(a Conversant) lang.Message {
	m := lang.Message{Key: lang.KeyUnlockTaughtBy, English: "Taught by: " + actorName(a)}
	if def := a.MobDefinition(); def != nil {
		m.Args = []lang.Arg{lang.MobRef("mob", uint64(def.ID))}
	} else {
		m.Key = ""
	}
	return m
}

// actorName is the friendly source name for a "Taught by: X" unlock label: the
// definition's display name, the same one the mob catalog serves to the client
// for nameplates (TownCrier → "Town Crier"). The merge deleted the old
// authored-name-vs-sprite-name fallback — a definition has exactly one name.
func actorName(a Conversant) string {
	if def := a.MobDefinition(); def != nil {
		return def.Display()
	}
	return "an NPC"
}

// Remove drops a conversant and its rising-edge state. Unlike the NPC system it
// replaced, this cannot be a no-op: conversants are ordinary actors now, and an
// actor can die or despawn.
//
// It sweeps both lists because ecs.World calls Remove on every system for every
// removed entity, actor or player alike — and a player left behind here would
// keep having a disconnected client's queue drained (chunk 3b-i).
func (s *InteractionSystem) Remove(b ecs.BasicEntity) {
	for i, a := range s.actors {
		if a.Basic().ID() == b.ID() {
			s.actors = append(s.actors[:i], s.actors[i+1:]...)
			break
		}
	}
	for i, p := range s.players {
		if p.Basic().ID() == b.ID() {
			s.players = append(s.players[:i], s.players[i+1:]...)
			break
		}
	}
	delete(s.seen, b.ID())
}
