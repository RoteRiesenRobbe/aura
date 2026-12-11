package mob

// Level-relative aggro range (plan-playtest-round-2.md R21, F42, amending D7):
// a mob senses a player who outlevels it from less far away, like WoW. Shrink
// only: a player below the mob meets the authored radius.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
)

func TestAggroReachFactor_ShrinksPerLevelAboveTheMobToAFloor(t *testing.T) {
	assert.InDelta(t, 1.0, aggroReachFactor(5, 5), 1e-6, "equal level: the authored radius")
	assert.InDelta(t, 1.0, aggroReachFactor(2, 5), 1e-6, "below the mob: never grows")
	assert.InDelta(t, 0.9, aggroReachFactor(6, 5), 1e-6, "one level above")
	assert.InDelta(t, 0.7, aggroReachFactor(8, 5), 1e-6, "three levels above")
	assert.InDelta(t, 0.5, aggroReachFactor(10, 5), 1e-6, "five above: the floor")
	assert.InDelta(t, 0.5, aggroReachFactor(30, 1), 1e-6, "far above: still the floor")
}

// The test mob is level 1 with aggroRadius 2.0; the player's body is 0.25, so
// the reach is 2.0 × factor + 0.25. A player 1.8 away is inside it up to two
// levels above the mob (1.85) and outside from three (1.65).
func TestFindAggroTarget_AnOutlevellingPlayerMustComeCloser(t *testing.T) {
	m := newTestMob()
	require.Equal(t, 1, m.Level())
	m.SetPosition(phy.Vec2f{X: 0, Y: 0})
	p := newFakeAuraPlayer()
	p.pos = phy.Vec2f{X: 1.8, Y: 0}
	sensedBy(m, p, model.LayerPlayerCollision)

	for _, tc := range []struct {
		level    uint32
		acquired bool
	}{{1, true}, {3, true}, {4, false}, {20, false}} {
		p.prog.Level = tc.level
		if tc.acquired {
			assert.Same(t, model.Combatant(p), m.findAggroTarget(), "player level %d", tc.level)
		} else {
			assert.Nil(t, m.findAggroTarget(), "player level %d", tc.level)
		}
	}

	p.pos = phy.Vec2f{X: 1.2, Y: 0}
	sensedBy(m, p, model.LayerPlayerCollision)
	assert.Same(t, model.Combatant(p), m.findAggroTarget(), "inside the floor reach (1.25): still acquired at 20")
}
