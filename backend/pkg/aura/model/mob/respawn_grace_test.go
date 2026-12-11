package mob

// D7 (plan-playtest-round-2.md RT3, F28): a freshly respawned mob ignores
// players for a while unless hit, so a respawn beside a resting player does not
// kill them.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/items/mobs"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/model"
	"github.com/RoteRiesenRobbe/aura/pkg/aura/phy"
)

func graceMobWithPlayerInSensor(t *testing.T, grace int) (*Mob, *fakeAuraPlayer) {
	t.Helper()
	m := newTestMob()
	m.SetPosition(phy.Vec2f{X: 2.5, Y: 0})
	p := newFakeAuraPlayer()
	p.pos = phy.Vec2f{X: 1.5, Y: 0}
	sensedBy(m, p, model.LayerPlayerCollision)
	require.NotNil(t, m.findAggroTarget(), "fixture: the player stands in the sensor")
	m.SetRespawnGrace(grace)
	return m, p
}

// The boundary: a grace of N ignores the player for exactly N ticks and
// acquires on the next one.
func TestRespawnGrace_IgnoresAPlayerInTheSensorForItsTicks(t *testing.T) {
	m, p := graceMobWithPlayerInSensor(t, 3)

	for i := 1; i <= 3; i++ {
		m.updateAggro()
		assert.Nil(t, m.aggroTarget, "tick %d of 3: still in grace", i)
	}
	m.updateAggro()
	assert.Same(t, model.Combatant(p), m.aggroTarget, "the grace lapsed: acquired")
	assert.Zero(t, m.RespawnGrace())
}

// "Unless hit": the hit retaliates on the same tick and ends the grace for
// everyone, not only for the attacker.
func TestRespawnGrace_AHitEndsIt(t *testing.T) {
	m, p := graceMobWithPlayerInSensor(t, 100)

	m.PlayerTouches(p, model.Damage{HP: 5})
	m.updateAggro()

	assert.Same(t, model.Combatant(p), m.aggroTarget, "the attacker is answered at once")
	assert.Zero(t, m.RespawnGrace(), "and the grace is over")
}

// The grace counts down on every branch of updateAggro, not only the ordinary
// targeting one: a pacifist healer never reaches that path, and Pristine
// refuses any mob with grace left, so a stuck counter would keep it awake for
// the rest of the server's life.
func TestRespawnGrace_APacifistStillCountsItDown(t *testing.T) {
	def := testMobDefinition()
	def.Skills = []mobs.MobSkill{{Def: testHealAuraSkill(), Level: 1}}
	m := NewMob(def, 0, nil)
	require.True(t, m.isPacifist(), "fixture: support only")
	require.True(t, m.Pristine(), "fixture: a fresh world mob")
	m.SetRespawnGrace(3)

	for i := 0; i < 3; i++ {
		m.updateAggro()
	}

	assert.Zero(t, m.RespawnGrace())
	assert.True(t, m.Pristine(), "the grace is over, so it may sleep again")
}
