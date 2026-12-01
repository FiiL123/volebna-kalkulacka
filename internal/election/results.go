package election

const questionResultsMinimum = 5

type ChoiceResult struct {
	PublicOption
	Count int     `json:"count"`
	Share float64 `json:"share"`
}
type QuestionResult struct {
	ID      string         `json:"id"`
	Topic   string         `json:"topic"`
	Title   string         `json:"title"`
	Choices []ChoiceResult `json:"choices"`
}
type SeatResult struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Official  int    `json:"official"`
	Simulated *int   `json:"simulated,omitempty"`
}
type Results struct {
	Submissions  int              `json:"submissions"`
	Contributing int              `json:"contributing"`
	Minimum      int              `json:"minimum"`
	Questions    []QuestionResult `json:"questions,omitempty"`
	Seats        []SeatResult     `json:"seats"`
}

func BuildResults(e Election, q Questionnaire, submissions [][]string) (Results, error) {
	r := Results{Submissions: len(submissions), Minimum: questionResultsMinimum}
	counts := make([]map[string]int, len(q.Questions))
	for i := range counts {
		counts[i] = map[string]int{}
	}
	scores := map[string]int64{}
	for _, answers := range submissions {
		score, err := ScoreAnswers(q, answers)
		if err != nil {
			return Results{}, err
		}
		for i, choice := range answers {
			counts[i][choice]++
		}
		if len(score) > 0 {
			r.Contributing++
		}
		for id, units := range score {
			scores[id] += units
		}
	}
	if r.Submissions >= questionResultsMinimum {
		for i, q := range PublicQuestions(q) {
			row := QuestionResult{ID: q.ID, Topic: q.Topic, Title: q.Title}
			for _, o := range q.Options {
				count := counts[i][o.ID]
				row.Choices = append(row.Choices, ChoiceResult{
					PublicOption: o, Count: count, Share: float64(count) / float64(r.Submissions),
				})
			}
			r.Questions = append(r.Questions, row)
		}
	}
	var simulated map[string]int
	if r.Contributing > 0 {
		simulated = AllocateSeats(e.Lists, scores, false)
	}
	for _, list := range e.Lists {
		row := SeatResult{ID: list.ID, Name: list.Name, Official: list.Seats}
		if simulated != nil {
			seats := simulated[list.ID]
			row.Simulated = &seats
		}
		r.Seats = append(r.Seats, row)
	}
	return r, nil
}
