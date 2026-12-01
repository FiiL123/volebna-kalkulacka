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
	authors := map[string]bool{}
	for _, question := range q.Questions {
		for _, option := range question.Options {
			for _, source := range option.Sources {
				authors[source.List] = true
			}
		}
	}
	for _, manifesto := range q.Manifestos {
		if manifesto.Omission == "" && !authors[manifesto.List] {
			t.Errorf("no sourced option for %s", manifesto.List)
		}
	}
	q.Questions[0].Options = q.Questions[0].Options[:2]
	if err := ValidateQuestionnaire(e, q); err == nil {
		t.Fatal("accepted a question with two options")
	}
}
