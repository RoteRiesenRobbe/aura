package main

import (
	"testing"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// RT5 R51 (PT-1206 F32): every friendly actor placed in any zone answers an E
// press with at least a line. Derived from the placements and the faction,
// never a name list, so a new friendly spawn without words fails here.
//
// A friendly actor on the Action layer is exempt, derived from its layer: a
// conversant must be unattackable (entity-model D5), so a fighter cannot talk.
// Today that is the front's ArmySoldier, whose talkable twin CitySoldier stands
// in Dionsburg instead (R51, PO 2026-12-14).
func TestContent_EveryPlacedFriendlyActorCanTalk(t *testing.T) {
	mr, pr := repoZoneRegistries(t)
	content, err := diskContent("../../../api")
	require.NoError(t, err)
	zones, err := world.LoadAllZonesFS(content.zones, "world", mr, pr)
	require.NoError(t, err)

	attackable := func(def *mobs.MobDefinition) bool {
		layer := def.Body.CollisionLayer
		if layer <= 0 { // the default model/mob gives an unset layer
			layer = int(model.LayerViewportCollision | model.LayerActionCollision)
		}
		return layer&int(model.LayerActionCollision) != 0
	}
	checked := 0
	for _, z := range zones {
		for _, s := range z.Spawns {
			def, err := mr.GetByName(s.Mob)
			require.NoError(t, err)
			if !def.FriendlyToPlayers || def.Role == mobs.RoleStructure || attackable(def) {
				continue
			}
			checked++
			assert.NotNil(t, def.Interaction, "%s placed in %s is friendly but says nothing", def.Name, z.ID)
		}
	}
	assert.Greater(t, checked, 0, "no friendly placement was checked: the walk is broken")
}
