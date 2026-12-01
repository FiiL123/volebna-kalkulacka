package election

import (
	"encoding/json"
	"os"
	"testing"
)

func loadData[T any](t *testing.T, path string) T {
	t.Helper()
	var data T
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestQuestionnaire(t *testing.T) {
	e := loadData[Election](t, "../../data/election-2023.json")
	q := loadData[Questionnaire](t, "../../data/questionnaire-2023.json")
	if err := ValidateQuestionnaire(e, q); err != nil {
		t.Fatal(err)
	}
	appearances := map[string]int{}
	for _, question := range q.Questions {
		for _, option := range question.Options {
			for _, source := range option.Sources {
				appearances[source.List]++
			}
		}
	}
	for _, manifesto := range q.Manifestos {
		count := appearances[manifesto.List]
		if manifesto.Omission == "" && (count < 8 || count > 10) {
			t.Errorf("%s appears in %d questions, want 8 to 10", manifesto.List, count)
		}
	}
	q.Questions[0].Options = q.Questions[0].Options[:2]
	if err := ValidateQuestionnaire(e, q); err == nil {
		t.Fatal("accepted a question with two options")
	}
}
