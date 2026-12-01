package election

const VoteUnits int64 = 2_116_800

func ScoreAnswers(q Questionnaire, answers []string) (map[string]int64, error) {
	if err := ValidateAnswers(q, answers); err != nil {
		return nil, err
	}
	selected := make([]Option, 0, len(answers))
	for i, answer := range answers {
		for _, option := range q.Questions[i].Options {
			if option.ID == answer {
				selected = append(selected, option)
				break
			}
		}
	}
	scores := map[string]int64{}
	for _, option := range selected {
		units := VoteUnits / int64(len(selected)*len(option.Sources))
		for _, source := range option.Sources {
			scores[source.List] += units
		}
	}
	return scores, nil
}
