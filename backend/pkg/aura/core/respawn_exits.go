package core

import (
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/sys"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/world"
)

// RespawnExits lists every way out of a zone for the respawn rule (RT4 R22):
// each placement leading to a zone anchor (the talk exits, D3 places them as
// spawns) and each touch exit, standing at its points' centre. An anchor that
// does not resolve leads nowhere and is skipped.
func RespawnExits(spawns []world.Spawn, areas []world.ExitArea, anchors map[string]phy.Vec2f) []sys.RespawnExit {
	out := make([]sys.RespawnExit, 0, len(areas))
	for _, sp := range spawns {
		if dest, ok := anchors[sp.Anchor]; ok && sp.Anchor != "" {
			out = append(out, sys.RespawnExit{Pos: phy.Vec2f{X: sp.X, Y: sp.Y}, Dest: dest})
		}
	}
	for _, a := range areas {
		dest, ok := anchors[a.Anchor]
		if !ok || len(a.Points) == 0 {
			continue
		}
		var c phy.Vec2f
		for _, p := range a.Points {
			c.X += p.X
			c.Y += p.Y
		}
		n := float32(len(a.Points))
		out = append(out, sys.RespawnExit{Pos: phy.Vec2f{X: c.X / n, Y: c.Y / n}, Dest: dest})
	}
	return out
}
