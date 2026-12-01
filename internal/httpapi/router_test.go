package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"volebna-kalkulacka/internal/election"
	"volebna-kalkulacka/internal/store"
)

func testRouter(t *testing.T) (http.Handler, election.Questionnaire) {
	t.Helper()
	var e election.Election
	var q election.Questionnaire
	for file, target := range map[string]any{"election-2023": &e, "questionnaire-2023": &q} {
		body, err := os.ReadFile("../../data/" + file + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body, target); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	gin.SetMode(gin.TestMode)
	return NewRouter(e, q, db, t.TempDir()), q
}

func makeRequest(t *testing.T, handler http.Handler, method, path string, body any, status int) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(data))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != status {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, response.Code, status, response.Body.String())
	}
	return response
}

func TestBlindQuestions(t *testing.T) {
	handler, q := testRouter(t)
	response := makeRequest(t, handler, "GET", "/api/questions", nil, 200)
	var data struct {
		Version   string
		Questions []election.PublicQuestion
	}
	if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data.Version != q.Version || !reflect.DeepEqual(data.Questions, election.PublicQuestions(q)) {
		t.Fatal("wrong public questions")
	}
	if strings.Contains(response.Body.String(), `"authors"`) || strings.Contains(response.Body.String(), `"sources"`) ||
		strings.Contains(response.Body.String(), `"excerpt"`) {
		t.Fatal("public questions revealed the authors")
	}
	response = makeRequest(t, handler, "GET", "/api/reveal", nil, 200)
	var reveal struct{ Questions []election.Question }
	if err := json.Unmarshal(response.Body.Bytes(), &reveal); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(q.Questions, reveal.Questions) {
		t.Fatal("incomplete reveal")
	}
}

func TestConsentThresholdsRetryAndWithdrawal(t *testing.T) {
	handler, q := testRouter(t)
	none := make([]string, len(q.Questions))
	vote := make([]string, len(q.Questions))
	for i, question := range q.Questions {
		none[i] = election.None
		vote[i] = question.Options[0].ID
	}
	receipt := func(i byte) string { return base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{i}, 32)) }
	submit := func(payload submissionRequest, status int) {
		t.Helper()
		makeRequest(t, handler, "POST", "/api/submissions", payload, status)
	}
	results := func(submitted, votes int) election.Results {
		t.Helper()
		response := makeRequest(t, handler, "GET", "/api/results", nil, 200)
		if response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache header missing")
		}
		var payload struct{ Results election.Results }
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		r := payload.Results
		if r.Submissions != submitted || r.Contributing != votes {
			t.Fatalf("got %d submissions and %d votes, want %d and %d", r.Submissions, r.Contributing, submitted, votes)
		}
		if (len(r.Questions) > 0) != (submitted >= 5) {
			t.Fatal("incorrect question visibility")
		}
		total := 0
		for _, row := range r.Seats {
			if (row.Simulated != nil) != (votes > 0) {
				t.Fatal("incorrect seat visibility")
			}
			if row.Simulated != nil {
				total += *row.Simulated
			}
		}
		if len(r.Seats) != 25 || (votes > 0 && total != 150) {
			t.Fatal("incomplete seats")
		}
		if strings.Contains(response.Body.String(), `"sources"`) || strings.Contains(response.Body.String(), `"excerpt"`) ||
			strings.Contains(response.Body.String(), `"receipt"`) {
			t.Fatal("disclosed participant or source data")
		}
		return r
	}

	submit(submissionRequest{Receipt: receipt(0), Version: q.Version, Answers: vote}, 400)
	submit(submissionRequest{Receipt: receipt(0), Version: q.Version, Answers: vote[:len(vote)-1], Consent: true}, 400)
	submit(submissionRequest{Receipt: receipt(0), Version: q.Version, Answers: append([]string{"invalid"}, vote[1:]...), Consent: true}, 400)
	submit(submissionRequest{Receipt: receipt(0), Version: "past", Answers: vote, Consent: true}, 400)
	results(0, 0)

	for i := byte(1); i <= 5; i++ {
		submit(submissionRequest{Receipt: receipt(i), Version: q.Version, Answers: none, Consent: true}, 204)
	}
	results(5, 0)
	submit(submissionRequest{Receipt: receipt(6), Version: q.Version, Answers: vote, Consent: true}, 204)
	results(6, 1)
	for i := byte(7); i <= 9; i++ {
		submit(submissionRequest{Receipt: receipt(i), Version: q.Version, Answers: vote, Consent: true}, 204)
	}
	results(9, 4)
	final := submissionRequest{Receipt: receipt(10), Version: q.Version, Answers: vote, Consent: true}
	submit(final, 204)
	submit(final, 204)
	submit(submissionRequest{Receipt: receipt(10), Version: q.Version, Answers: none, Consent: true}, 409)
	r := results(10, 5)
	for i, question := range r.Questions {
		for j, option := range q.Questions[i].Options {
			authors := make([]string, 0, len(option.Sources))
			for _, source := range option.Sources {
				authors = append(authors, source.List)
			}
			if choice := question.Choices[j]; choice.ID != option.ID || !slices.Equal(choice.Authors, authors) {
				t.Fatalf("incorrect authors for %s/%s", question.ID, option.ID)
			}
		}
		index := slices.IndexFunc(question.Choices, func(o election.ChoiceResult) bool { return o.ID == election.None })
		if index < 0 || question.Choices[index].Count != 5 || question.Choices[index].Share != .5 || len(question.Choices[index].Authors) != 0 {
			t.Fatal("incorrect none result")
		}
	}
	makeRequest(t, handler, "POST", "/api/withdrawals", map[string]string{"receipt": receipt(10)}, 204)
	makeRequest(t, handler, "POST", "/api/withdrawals", map[string]string{"receipt": receipt(10)}, 204)
	submit(final, 409)
	results(9, 4)
	for i := byte(1); i <= 5; i++ {
		makeRequest(t, handler, "POST", "/api/withdrawals", map[string]string{"receipt": receipt(i)}, 204)
	}
	results(4, 4)
}
