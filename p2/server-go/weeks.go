// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"math"
	"time"
)

type pWeek struct {
	Week string `json:"week"` // its Monday
	N    int    `json:"n"`
	Pct  int    `json:"pct"`
}

// pointWeeks: first answers of one point week by week, oldest first. under = the point and those below it; w2 = weight of a secondary point,
// so that the weeks agree with the percentage of the point (pointStats). rows are in the order of time.
func pointWeeks(rows []sRow, tag string, under map[string]bool, w2 float64) []pWeek {
	o := []pWeek{}
	var sum, bad float64
	for i := range rows {
		r := &rows[i]
		miss, w, own := 0.0, 0.0, false
		for j, t := range append(append([]string{}, r.Tags...), r.More...) {
			m, ok := r.miss(t)
			x := 1.0
			if j >= len(r.Tags) {
				x = w2
			}
			switch {
			case !ok || !under[t] || x == 0:
			case t == tag:
				miss, w, own = m, x, true
			case !own: // through a point below it: the biggest miss, full weight
				miss, w = max(miss, m), 1
			}
		}
		d, err := time.Parse("2006-01-02", dayOf(r.At))
		if w == 0 || err != nil {
			continue
		}
		k := d.AddDate(0, 0, -(int(d.Weekday())+6)%7).Format("2006-01-02")
		if len(o) == 0 || o[len(o)-1].Week != k {
			o, sum, bad = append(o, pWeek{Week: k}), 0, 0
		}
		sum, bad = sum+w, bad+w*miss
		x := &o[len(o)-1]
		x.N++
		x.Pct = int(math.Round(100 * (1 - bad/sum)))
	}
	return o
}
