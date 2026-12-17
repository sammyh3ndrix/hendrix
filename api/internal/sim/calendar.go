package sim

import "time"

// calendar cuts the time from opening day to the horizon at every week and every month, so both
// add up exactly: a month is the sum of its pieces, and so is a week.
//
// Time is measured in months since opening. Within a month, days pass evenly, which makes the
// pieces of any month add up to exactly 1 whether it has 28 days or 31.
type calendar struct {
	months int
	x      []float64 // time at each cut; x[0] is opening day
	// The piece ending at cut i, for i ≥ 1. Index 0 is unused.
	month  []int     // which month it's in, from 0
	season []int     // calendar month, January is 0
	days   []float64 // length in days
	// Cuts that are the end of a month or week. Index 0 is opening day.
	monthEnd, weekEnd []int
	// Where "one month earlier" falls: between cuts lagFrom−1 and lagFrom.
	lagFrom   []int
	lagWeight []float64
}

func newCalendar(start time.Time, months int) *calendar {
	c := &calendar{
		months: months, x: []float64{0}, month: []int{0}, season: []int{0}, days: []float64{0},
		monthEnd: []int{0}, weekEnd: []int{0},
	}
	day := 0 // since opening
	for m := range months {
		from := daysBetween(start, addMonths(start, m))
		to := daysBetween(start, addMonths(start, m+1))
		for day < to {
			next := min(to, day-day%7+7)
			middle := start.AddDate(0, 0, (day+next)/2)
			c.x = append(c.x, float64(m)+float64(next-from)/float64(to-from))
			c.month = append(c.month, m)
			c.season = append(c.season, int(middle.Month())-1)
			c.days = append(c.days, float64(next-day))
			day = next
			if day%7 == 0 {
				c.weekEnd = append(c.weekEnd, len(c.x)-1)
			}
		}
		c.monthEnd = append(c.monthEnd, len(c.x)-1)
	}

	c.lagFrom = make([]int, len(c.x))
	c.lagWeight = make([]float64, len(c.x))
	j := 0
	for i, x := range c.x {
		if x < 1 {
			continue
		}
		for c.x[j] < x-1 {
			j++
		}
		c.lagFrom[i] = j
		if j > 0 {
			c.lagWeight[i] = (c.x[j] - (x - 1)) / (c.x[j] - c.x[j-1])
		}
	}
	return c
}

// monthEarlier reads a running total one month before cut i, which must not be before month 1.
func (c *calendar) monthEarlier(total []float64, i int) float64 {
	j, w := c.lagFrom[i], c.lagWeight[i]
	if w == 0 {
		return total[j]
	}
	return total[j]*(1-w) + total[j-1]*w
}

// moved reads a running total `by` months later (or earlier, when negative) at every cut, into
// out. Before opening day the total is 0; past the horizon it carries on at the last month's pace.
func (c *calendar) moved(out, total []float64, by float64) {
	last := len(c.x) - 1
	if by == 0 {
		copy(out, total)
		return
	}
	pace := total[last] - total[c.monthEnd[c.months-1]]
	j := 0
	for i, x := range c.x {
		at := x + by
		switch {
		case at <= 0:
			out[i] = 0
		case at >= c.x[last]:
			out[i] = total[last] + pace*(at-c.x[last])
		default:
			for c.x[j] < at {
				j++
			}
			w := (c.x[j] - at) / (c.x[j] - c.x[j-1])
			out[i] = total[j]*(1-w) + total[j-1]*w
		}
	}
}

// addMonths moves a date by whole months, to the last day of the month if it's a shorter one.
func addMonths(d time.Time, n int) time.Time {
	first := time.Date(d.Year(), d.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d.Day(), lastDay)-1)
}

func daysBetween(a, b time.Time) int { return int(b.Sub(a).Hours()) / 24 }
