package election

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const None = "none"
const QuestionCount = 15

type List struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Ballot    int    `json:"ballot"`
	Coalition int    `json:"coalition"`
	Votes     int64  `json:"votes"`
	Seats     int    `json:"seats"`
}

type Election struct {
	Lists      []List `json:"lists"`
	VoteSource string `json:"voteSource"`
	SeatSource string `json:"seatSource"`
	LawSource  string `json:"lawSource"`
}

type Manifesto struct {
	List     string `json:"list"`
	URL      string `json:"url,omitempty"`
	Omission string `json:"omission,omitempty"`
}

type Source struct {
	List     string `json:"list"`
	URL      string `json:"url"`
	Location string `json:"location"`
	Excerpt  string `json:"excerpt"`
}

type PublicOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

var noneOption = PublicOption{ID: None, Text: "Žiadny z návrhov"}

type Option struct {
	PublicOption
	Sources []Source `json:"sources"`
}

type Question struct {
	ID      string   `json:"id"`
	Topic   string   `json:"topic"`
	Title   string   `json:"title"`
	Options []Option `json:"options"`
}

type PublicQuestion struct {
	ID      string         `json:"id"`
	Topic   string         `json:"topic"`
	Title   string         `json:"title"`
	Options []PublicOption `json:"options"`
}

type Questionnaire struct {
	Version    string      `json:"version"`
	Manifestos []Manifesto `json:"manifestos"`
	Questions  []Question  `json:"questions"`
}

func PublicQuestions(q Questionnaire) []PublicQuestion {
	out := make([]PublicQuestion, 0, len(q.Questions))
	for _, question := range q.Questions {
		public := PublicQuestion{ID: question.ID, Topic: question.Topic, Title: question.Title}
		for _, option := range question.Options {
			public.Options = append(public.Options, option.PublicOption)
		}
		public.Options = append(public.Options, noneOption)
		out = append(out, public)
	}
	return out
}

func ValidateAnswers(q Questionnaire, answers []string) error {
	if len(answers) != len(q.Questions) {
		return fmt.Errorf("expected %d answers", len(q.Questions))
	}
	for i, answer := range answers {
		if answer != None && !slices.ContainsFunc(q.Questions[i].Options, func(o Option) bool { return o.ID == answer }) {
			return fmt.Errorf("invalid answer for question %s", q.Questions[i].ID)
		}
	}
	return nil
}

func validURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}

func ValidateQuestionnaire(e Election, q Questionnaire) error {
	if len(e.Lists) < 10 || len(q.Manifestos) != 10 || len(q.Questions) != QuestionCount || q.Version == "" {
		return fmt.Errorf("expected ten ranked manifestos, %d questions and a version", QuestionCount)
	}
	ranked := slices.Clone(e.Lists)
	slices.SortFunc(ranked, func(a, b List) int {
		if a.Votes != b.Votes {
			if a.Votes > b.Votes {
				return -1
			}
			return 1
		}
		return a.Ballot - b.Ballot
	})
	eligible := map[string]bool{}
	for i, manifesto := range q.Manifestos {
		if manifesto.List != ranked[i].ID || (manifesto.URL == "") == (manifesto.Omission == "") ||
			(manifesto.URL != "" && !validURL(manifesto.URL)) {
			return fmt.Errorf("invalid manifesto at rank %d", i+1)
		}
		eligible[manifesto.List] = manifesto.Omission == ""
	}
	questionIDs := map[string]bool{}
	for _, question := range q.Questions {
		if question.ID == "" || questionIDs[question.ID] || question.Title == "" || question.Topic == "" || len(question.Options) < 3 {
			return fmt.Errorf("invalid question %s", question.ID)
		}
		questionIDs[question.ID] = true
		authors := map[string]bool{}
		optionIDs := map[string]bool{None: true}
		optionTexts := map[string]bool{}
		for _, option := range question.Options {
			normalized := strings.ToLower(strings.Join(strings.Fields(option.Text), " "))
			if option.ID == "" || optionIDs[option.ID] || normalized == "" || optionTexts[normalized] || len(option.Sources) == 0 {
				return fmt.Errorf("invalid option %s/%s", question.ID, option.ID)
			}
			optionIDs[option.ID] = true
			optionTexts[normalized] = true
			for _, source := range option.Sources {
				if !eligible[source.List] || authors[source.List] || !validURL(source.URL) ||
					source.Location == "" || source.Excerpt == "" {
					return fmt.Errorf("invalid source %s/%s/%s", question.ID, option.ID, source.List)
				}
				authors[source.List] = true
			}
		}
		if len(authors) < 3 {
			return fmt.Errorf("not enough authors for %s", question.ID)
		}
	}
	return nil
}
