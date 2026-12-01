package election

import (
	"math/big"
	"sort"
)

const SeatCount = 150

func threshold(list List) int64 {
	switch {
	case list.Coalition >= 4:
		return 10
	case list.Coalition >= 2:
		return 7
	default:
		return 5
	}
}

func passes(votes, total *big.Int, percent int64) bool {
	return new(big.Int).Mul(votes, big.NewInt(100)).Cmp(new(big.Int).Mul(total, big.NewInt(percent))) >= 0
}

type seatRow struct {
	list      List
	votes     *big.Int
	remainder *big.Int
	seats     int
}

func findQualifyingLists(rows []seatRow, total *big.Int) []seatRow {
	limit := 1
	for reduction := int64(0); ; reduction++ {
		qualified := make([]seatRow, 0, len(rows))
		for _, row := range rows {
			if passes(row.votes, total, threshold(row.list)-reduction) {
				qualified = append(qualified, row)
			}
		}
		if len(qualified) >= limit || (len(rows) < limit && len(qualified) == len(rows)) {
			return qualified
		}
		limit = 2
	}
}

// AllocateSeats uses a rounded quota for official integer votes and an exact
// quota for fractional pilot votes. Scores must be nonnegative and use one scale.
func AllocateSeats(lists []List, scores map[string]int64, official bool) map[string]int {
	rows := make([]seatRow, 0, len(lists))
	total := new(big.Int)
	for _, list := range lists {
		if votes := scores[list.ID]; votes > 0 {
			row := seatRow{list: list, votes: big.NewInt(votes)}
			total.Add(total, row.votes)
			rows = append(rows, row)
		}
	}
	result := map[string]int{}
	if len(rows) == 0 {
		return result
	}
	for _, row := range allocateByRemainder(findQualifyingLists(rows, total), official) {
		result[row.list.ID] = row.seats
	}
	return result
}

func allocateByRemainder(rows []seatRow, official bool) []seatRow {
	quota := new(big.Int)
	for _, row := range rows {
		quota.Add(quota, row.votes)
	}
	multiplier := big.NewInt(SeatCount + 1)
	if official {
		quota.Add(quota, big.NewInt((SeatCount+1)/2))
		quota.Quo(quota, multiplier)
		multiplier = big.NewInt(1)
	}
	assigned := 0
	for i := range rows {
		row := &rows[i]
		numerator := new(big.Int).Mul(row.votes, multiplier)
		row.remainder = new(big.Int)
		seats, _ := new(big.Int).QuoRem(numerator, quota, row.remainder)
		row.seats = int(seats.Int64())
		assigned += row.seats
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if order := a.remainder.Cmp(b.remainder); order != 0 {
			return order > 0
		}
		if order := a.votes.Cmp(b.votes); order != 0 {
			return order > 0
		}
		return a.list.Ballot < b.list.Ballot
	})
	for i := 0; assigned < SeatCount; i++ {
		rows[i%len(rows)].seats++
		assigned++
	}
	for i := len(rows) - 1; assigned > SeatCount; i-- {
		if i < 0 {
			i = len(rows) - 1
		}
		if rows[i].seats > 0 {
			rows[i].seats--
			assigned--
		}
	}
	return rows
}
