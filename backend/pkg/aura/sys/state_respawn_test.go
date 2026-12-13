package sys

import (
	"testing"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/cfg"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// RT4 R22 (plan-playtest-round-2.md): a death respawns at the discovered
// permanent fire nearest the death spot, in the death's own zone; a zone with
// no discovered fire measures from the far end of its exit nearest the death;
// nothing discovered anywhere is the start.

// discoverAt stands the player on a fire for one tick, which discovers it.
func discoverAt(t *testing.T, s *ConnectionStateSystem, p model.PlayerEntity, at phy.Vec2f) {
	t.Helper()
	p.SetPosition(at)
	s.Update(0)
	id, ok := s.CampfireAt(at)
	require.True(t, ok, "a fire stands at %v", at)
	require.True(t, s.CampfireDiscovered(p.Client().UUID(), id), "standing on %s discovers it", id)
}

// dieAtAndRespawn kills the player at `at` and takes the Respawn, returning
// the new player entity.
func dieAtAndRespawn(t *testing.T, s *ConnectionStateSystem, g *stateFakeGame, c *fakeClient,
	p model.PlayerEntity, at phy.Vec2f) model.PlayerEntity {
	t.Helper()
	p.SetPosition(at)
	kill(t, s, p)
	c.respawns = append(c.respawns, &model.Respawn{})
	s.Update(0)
	np := g.players[len(g.players)-1]
	require.NotSame(t, p, np, "the respawn builds a new player")
	return np
}

func assertNear(t *testing.T, want, got phy.Vec2f, msg string) {
	t.Helper()
	assert.LessOrEqual(t, got.Sub(want).Abs(), float32(respawnJitterRadius)+1e-4,
		"%s: want near %v, got %v", msg, want, got)
}

func fire(id string, x, y float32) CampfireAnchor {
	return CampfireAnchor{ID: id, Pos: phy.Vec2f{X: x, Y: y}, DwellRadius: 0.75}
}

func TestRespawn_AtTheNearestDiscoveredFireNotTheBind(t *testing.T) {
	s, g := newStateFixture(t)
	home, east, west := fire("home", 10, 10), fire("east", 50, 50), fire("west", -30, 0)
	// Nearer to the death than `east`, never visited.
	unseen := fire("unseen", 44, 44)
	s.SetCampfireAnchors([]CampfireAnchor{home, east, west, unseen})
	s.SetDefaultSpawn(phy.Vec2f{X: -90, Y: -90})
	c := newFakeClient()
	p := joinPlayer(t, s, g, c, "Alice")
	discoverAt(t, s, p, west.Pos)
	discoverAt(t, s, p, east.Pos)
	bindAt(t, s, p, home.Pos)

	np := dieAtAndRespawn(t, s, g, c, p, phy.Vec2f{X: 40, Y: 40})

	assertNear(t, east.Pos, np.Position(), "the nearest DISCOVERED fire wins over the bind and the unseen fire")
	assert.Equal(t, "home", s.anchors[c.UUID()], "the respawn leaves the bind alone (Recall, login, HOME)")
}

func TestRespawn_NothingDiscoveredWakesAtTheStart(t *testing.T) {
	s, g := newStateFixture(t)
	s.SetCampfireAnchors([]CampfireAnchor{fire("far", 50, 50)})
	start := phy.Vec2f{X: -90, Y: -90}
	s.SetDefaultSpawn(start)
	c := newFakeClient()
	p := joinPlayer(t, s, g, c, "Alice")

	np := dieAtAndRespawn(t, s, g, c, p, phy.Vec2f{X: 49, Y: 49})

	assertNear(t, start, np.Position(), "with no fire discovered the respawn is the start")
}

func TestRespawn_AtTheNearestFireRefillsCampCharges(t *testing.T) {
	s, g := newStateFixture(t)
	f := fire("f", 50, 50)
	s.SetCampfireAnchors([]CampfireAnchor{f})
	s.SetDefaultSpawn(phy.Vec2f{X: -90, Y: -90})
	c := newFakeClient()
	p := joinPlayer(t, s, g, c, "Alice")
	p.SetProgression(model.PlayerProgression{Level: 14})
	discoverAt(t, s, p, f.Pos)

	np := dieAtAndRespawn(t, s, g, c, p, phy.Vec2f{X: 40, Y: 40})

	assert.Positive(t, np.CampCharges(), "waking at a fire leaves you restocked, bound there or not")
}

// The interiors sit thousands of units off the surface; the tunnel's fire is
// far nearer in a straight line than any surface fire, and must still lose to
// the fire by the cave's mouth.
func TestRespawn_AFirelessInteriorMeasuresFromItsNearestExit(t *testing.T) {
	s, g := newStateFixture(t)
	surface := cfg.PlacedBounds{Bounds: cfg.Bounds{Width: 200, Height: 200}, ZoneID: "world"}
	cave := cfg.PlacedBounds{Bounds: cfg.Bounds{Width: 60, Height: 60}, OriginX: 5000, OriginY: 5000, ZoneID: "cave"}
	tunnel := cfg.PlacedBounds{Bounds: cfg.Bounds{Width: 40, Height: 40}, OriginX: 6000, OriginY: 4000, ZoneID: "tunnel"}
	s.SetZones([]cfg.PlacedBounds{surface, cave, tunnel})
	westFire, eastFire, tunnelFire := fire("w", -80, 0), fire("e", 80, 0), fire("t", 6000, 4000)
	s.SetCampfireAnchors([]CampfireAnchor{westFire, eastFire, tunnelFire})
	s.SetRespawnExits([]RespawnExit{
		{Pos: phy.Vec2f{X: 5020, Y: 5000}, Dest: phy.Vec2f{X: 70, Y: 0}},  // east mouth
		{Pos: phy.Vec2f{X: 4980, Y: 5000}, Dest: phy.Vec2f{X: -70, Y: 0}}, // west mouth
	})
	s.SetDefaultSpawn(phy.Vec2f{X: 0, Y: 90})
	c := newFakeClient()
	p := joinPlayer(t, s, g, c, "Alice")
	discoverAt(t, s, p, westFire.Pos)
	discoverAt(t, s, p, eastFire.Pos)
	discoverAt(t, s, p, tunnelFire.Pos)

	np := dieAtAndRespawn(t, s, g, c, p, phy.Vec2f{X: 5015, Y: 5003})

	assertNear(t, eastFire.Pos, np.Position(), "a cave death wakes at the fire by the exit nearest the death")
}

// A zone WITH a discovered fire keeps its own: a tunnel death wakes at the
// tunnel fire, however near a surface fire is to the tunnel's exit.
func TestRespawn_AZoneWithADiscoveredFireKeepsIt(t *testing.T) {
	s, g := newStateFixture(t)
	surface := cfg.PlacedBounds{Bounds: cfg.Bounds{Width: 200, Height: 200}, ZoneID: "world"}
	tunnel := cfg.PlacedBounds{Bounds: cfg.Bounds{Width: 40, Height: 40}, OriginX: 6000, OriginY: 4000, ZoneID: "tunnel"}
	s.SetZones([]cfg.PlacedBounds{surface, tunnel})
	surfaceFire, tunnelFire := fire("s", 70, 0), fire("t", 5990, 4000)
	s.SetCampfireAnchors([]CampfireAnchor{surfaceFire, tunnelFire})
	s.SetRespawnExits([]RespawnExit{{Pos: phy.Vec2f{X: 6015, Y: 4000}, Dest: phy.Vec2f{X: 72, Y: 0}}})
	s.SetDefaultSpawn(phy.Vec2f{X: 0, Y: 90})
	c := newFakeClient()
	p := joinPlayer(t, s, g, c, "Alice")
	discoverAt(t, s, p, surfaceFire.Pos)
	discoverAt(t, s, p, tunnelFire.Pos)

	np := dieAtAndRespawn(t, s, g, c, p, phy.Vec2f{X: 6014, Y: 4000})

	assertNear(t, tunnelFire.Pos, np.Position(), "the zone's own discovered fire wins")
}
