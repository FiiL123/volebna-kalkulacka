package election

import (
	"reflect"
	"testing"
)

func TestOfficial2023Allocation(t *testing.T) {
	e := loadData[Election](t, "../../data/election-2023.json")
	votes := map[string]int64{}
	var total int64
	for _, list := range e.Lists {
		votes[list.ID] = list.Votes
		total += list.Votes
	}
	if len(e.Lists) != 25 || total != 2_967_896 {
		t.Fatalf("official data contains %d lists and %d votes", len(e.Lists), total)
	}
	actual := AllocateSeats(e.Lists, votes, true)
	for _, list := range e.Lists {
		if actual[list.ID] != list.Seats {
			t.Errorf("%s: got %d seats, want %d", list.ID, actual[list.ID], list.Seats)
		}
	}
}

func TestPilotAllocation(t *testing.T) {
	lists := []List{{ID: "a", Ballot: 1}, {ID: "b", Ballot: 2}, {ID: "c", Ballot: 3, Coalition: 3}, {ID: "d", Ballot: 4, Coalition: 4}}
	cases := []struct {
		name  string
		votes map[string]int64
		want  map[string]int
	}{
		{"single list", map[string]int64{"a": 5 * VoteUnits}, map[string]int{"a": 150}},
		{"exact thresholds", map[string]int64{"a": 78, "b": 5, "c": 7, "d": 10}, map[string]int{"a": 118, "b": 7, "c": 10, "d": 15}},
		{"below thresholds", map[string]int64{"a": 79, "b": 4, "c": 6, "d": 11}, map[string]int{"a": 132, "d": 18}},
		{"remain tied at the last seat", map[string]int64{"a": 1, "b": 1, "c": 1, "d": 1}, map[string]int{"a": 38, "b": 38, "c": 37, "d": 37}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actual := AllocateSeats(lists, tc.votes, false)
			if !reflect.DeepEqual(actual, tc.want) {
				t.Fatalf("got %v, want %v", actual, tc.want)
			}
		})
	}
}

func TestThresholdFallback(t *testing.T) {
	lists := make([]List, 26)
	votes := map[string]int64{}
	var distributed int64
	for i := range lists {
		id := string(rune('a' + i))
		lists[i] = List{ID: id, Ballot: i + 1}
		votes[id] = 38
		if i == 0 {
			votes[id] = 48
		}
		distributed += votes[id]
	}
	// The larger threshold for the coalition keeps it out at first. Only one
	// party passes after a one-point reduction, so reduce the thresholds again.
	lists[25].Coalition = 4
	votes[lists[25].ID] += 1000 - distributed
	seats := AllocateSeats(lists, votes, false)
	total := 0
	for _, value := range seats {
		total += value
	}
	if total != 150 || len(seats) < 2 {
		t.Fatalf("got %v", seats)
	}
}
