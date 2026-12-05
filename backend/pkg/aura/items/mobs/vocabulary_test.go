package mobs

import (
	"sort"
	"testing"

	"github.com/RoteRiesenRobbe/aura/pkg/aura/golden"
)

// api/interaction-vocabulary.json is the content editor's copy of the
// condition kinds (plan-character-entries D15), the skill vocabulary's
// pattern (skills/vocabulary_test.go): Go's conditionKinds table is the
// source, this test is the file's only writer, and a new kind reddens the pin
// until the fixture is regenerated. A test fixture only: aurad never loads it.
const (
	interactionVocabularyPath      = "../../../../../api/interaction-vocabulary.json"
	interactionVocabularyUpdateEnv = "UPDATE_INTERACTION_VOCABULARY"
)

const interactionVocabularyComment = "GENERATED FILE, do not hand-edit: written by " +
	"`UPDATE_INTERACTION_VOCABULARY=1 go test -count=1 ./pkg/aura/items/mobs/` " +
	"(backend/pkg/aura/items/mobs/vocabulary_test.go), which is its single writer. " +
	"Read by tools/content-editor (app.js, validate.mjs) for the condition kinds a gate may author. " +
	"Not loaded by the game."

type interactionVocabulary struct {
	Comment        string   `json:"_comment"`
	ConditionKinds []string `json:"conditionKinds"`
}

func TestInteractionVocabulary_FixtureMatchesTheLiveTables(t *testing.T) {
	kinds := make([]string, 0, len(conditionKinds))
	for name := range conditionKinds {
		kinds = append(kinds, name)
	}
	sort.Strings(kinds)
	golden.Check(t, interactionVocabularyPath, interactionVocabularyUpdateEnv, interactionVocabulary{
		Comment:        interactionVocabularyComment,
		ConditionKinds: kinds,
	})
}
