package election

import (
	"reflect"
	"testing"
)

func TestScoreAnswers(t *testing.T) {
	fixture := loadData[struct {
		Questions []Question
		Cases     []struct {
			Name    string
			Answers []string
			Want    map[string]int64
		}
	}](t, "../../testdata/scoring-cases.json")
	q := Questionnaire{Questions: fixture.Questions}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			score, err := ScoreAnswers(q, tc.Answers)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(score, tc.Want) {
				t.Fatalf("got %v, want %v", score, tc.Want)
			}
		})
	}
}
