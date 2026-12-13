package core

import (
	"testing"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/sys"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/world"
	"github.com/stretchr/testify/assert"
)

func TestRespawnExits_TalkExitsAndTouchAreasWithResolvedAnchors(t *testing.T) {
	anchors := map[string]phy.Vec2f{"mouth": {X: 70, Y: 0}, "pit": {X: -5, Y: 5}}
	spawns := []world.Spawn{
		{Mob: "CaveMouth", X: 5020, Y: 5000, Anchor: "mouth"},
		{Mob: "Wolf", X: 1, Y: 1},                         // no anchor: not an exit
		{Mob: "CaveMouth", X: 9, Y: 9, Anchor: "nowhere"}, // unresolved: skipped
	}
	areas := []world.ExitArea{
		{Points: []world.Point{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 4, Y: 2}, {X: 0, Y: 2}}, Anchor: "pit"},
	}

	got := RespawnExits(spawns, areas, anchors)

	assert.Equal(t, []sys.RespawnExit{
		{Pos: phy.Vec2f{X: 5020, Y: 5000}, Dest: phy.Vec2f{X: 70, Y: 0}},
		{Pos: phy.Vec2f{X: 2, Y: 1}, Dest: phy.Vec2f{X: -5, Y: 5}},
	}, got)
}
