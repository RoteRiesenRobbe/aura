package main

import (
	"testing"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/cfg"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/core"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/sys"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// RT4 R22 against the shipped zones: with every fire known, a death anywhere
// in a fire-less interior wakes at a SURFACE fire (through its exits), never
// at another interior's fire, and a zone with a fire keeps its own. Derived
// from the zone files, so a new interior is covered when it lands.
func TestShippedZones_EveryInteriorDeathWakesAtAFire(t *testing.T) {
	zones := shippedZones(t)
	walls := wallsFor(zones)
	anchors := map[string]phy.Vec2f{}
	for name, p := range allAnchors(zones) {
		anchors[name] = phy.Vec2f{X: p.X, Y: p.Y}
	}
	exits := core.RespawnExits(allSpawns(zones), allExitAreas(zones), anchors)
	var fires []sys.CampfireAnchor
	for _, c := range allCampfires(zones) {
		fires = append(fires, sys.CampfireAnchor{ID: c.ID, Pos: phy.Vec2f{X: c.X, Y: c.Y}})
	}
	all := func(string) bool { return true }
	zoneOf := func(p phy.Vec2f) string { return walls[cfg.ZoneIndexAt(walls, p.X, p.Y)].ZoneID }
	fireZone := map[string]string{}
	firesIn := map[string]int{}
	for _, f := range fires {
		fireZone[f.ID] = zoneOf(f.Pos)
		firesIn[zoneOf(f.Pos)]++
	}

	for _, z := range walls {
		at := phy.Vec2f{X: z.OriginX, Y: z.OriginY}
		got := nearestFireOrFail(t, fires, all, walls, exits, at)
		if firesIn[z.ZoneID] > 0 {
			assert.Equal(t, z.ZoneID, fireZone[got], "%s has a fire of its own and keeps it", z.ZoneID)
			continue
		}
		assert.Equal(t, "world", fireZone[got],
			"a death in fire-less %s wakes at a surface fire, got %s in %s", z.ZoneID, got, fireZone[got])
		t.Logf("%s → %s", z.ZoneID, got)
	}
}

func nearestFireOrFail(t *testing.T, fires []sys.CampfireAnchor, known func(string) bool,
	zones []cfg.PlacedBounds, exits []sys.RespawnExit, at phy.Vec2f) string {
	t.Helper()
	got := sys.NearestRespawnFire(fires, known, zones, exits, at)
	require.NotEmpty(t, got, "a death at %v finds a fire", at)
	return got
}
