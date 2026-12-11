// Package studyplan allocates a fixed number of study hours across subjects,
// respecting each subject's weight, its deadline, and the daily capacity.
//
// The allocation is deterministic: the same request always produces the same
// plan, which is what makes it testable and what lets a student check it.
//
// Amer Karim, MIT License, 2026.
package studyplan

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Subject is one thing to study.
type Subject struct {
	Name     string  `json:"name"`
	Weight   float64 `json:"weight"`   // relative importance, > 0
	Target   float64 `json:"target"`   // hours wanted in total, >= 0
	Deadline int     `json:"deadline"` // day index (1 based) it must be finished by, 0 = no deadline
}

// Request is the whole problem.
type Request struct {
	Days        int       `json:"days"` // number of study days
	HoursPerDay float64   `json:"hours_per_day"`
	Subjects    []Subject `json:"subjects"`
}

// Slot is one subject on one day.
type Slot struct {
	Day     int     `json:"day"`
	Subject string  `json:"subject"`
	Hours   float64 `json:"hours"`
}

// SubjectTotal is what a subject actually received.
type SubjectTotal struct {
	Name      string  `json:"name"`
	Target    float64 `json:"target"`
	Planned   float64 `json:"planned"`
	Shortfall float64 `json:"shortfall"`
	Deadline  int     `json:"deadline"`
}

// Plan is the answer.
type Plan struct {
	Slots       []Slot         `json:"slots"`
	Totals      []SubjectTotal `json:"totals"`
	Capacity    float64        `json:"capacity"`
	Planned     float64        `json:"planned"`
	Idle        float64        `json:"idle"`
	Shortfall   float64        `json:"shortfall"`
	Days        int            `json:"days"`
	HoursPerDay float64        `json:"hours_per_day"`
}

// Errors returned by the planner.
var (
	ErrNoSubjects  = errors.New("studyplan: at least one subject is needed")
	ErrBadDays     = errors.New("studyplan: the number of days must be positive")
	ErrBadCapacity = errors.New("studyplan: hours per day must be positive")
	ErrBadSubject  = errors.New("studyplan: every subject needs a name, a positive weight and a non-negative target")
	ErrBadDeadline = errors.New("studyplan: a deadline must be zero or a day inside the plan")
)

func validate(req Request) error {
	if len(req.Subjects) == 0 {
		return ErrNoSubjects
	}
	if req.Days <= 0 {
		return ErrBadDays
	}
	if !(req.HoursPerDay > 0) || math.IsInf(req.HoursPerDay, 0) || math.IsNaN(req.HoursPerDay) {
		return ErrBadCapacity
	}
	for _, s := range req.Subjects {
		if s.Name == "" || !(s.Weight > 0) || s.Target < 0 ||
			math.IsNaN(s.Weight) || math.IsNaN(s.Target) || math.IsInf(s.Target, 0) {
			return fmt.Errorf("%w: %q", ErrBadSubject, s.Name)
		}
		if s.Deadline < 0 || s.Deadline > req.Days {
			return fmt.Errorf("%w: %q", ErrBadDeadline, s.Name)
		}
	}
	return nil
}

// allocate splits `budget` hours across the subjects in proportion to weight,
// never giving a subject more than its target. Leftover hours from a subject
// that is already satisfied are redistributed, which is why this loops.
func allocate(req Request, budget float64) map[string]float64 {
	got := make(map[string]float64, len(req.Subjects))
	remaining := budget
	for round := 0; round < len(req.Subjects)+1 && remaining > 1e-9; round++ {
		var totalWeight float64
		for _, s := range req.Subjects {
			if s.Target-got[s.Name] > 1e-9 {
				totalWeight += s.Weight
			}
		}
		if totalWeight <= 0 {
			break
		}
		progress := false
		for _, s := range req.Subjects {
			room := s.Target - got[s.Name]
			if room <= 1e-9 {
				continue
			}
			share := remaining * s.Weight / totalWeight
			if share > room {
				share = room
			}
			if share > 0 {
				got[s.Name] += share
				progress = true
			}
		}
		remaining = budget
		for _, s := range req.Subjects {
			remaining -= got[s.Name]
		}
		if !progress {
			break
		}
	}
	return got
}

// Plan builds the schedule. Subjects with the earliest deadline are placed
// first; subjects without a deadline come last. Within a day the hours are
// split in the order the subjects were given.
func Build(req Request) (Plan, error) {
	if err := validate(req); err != nil {
		return Plan{}, err
	}
	capacity := float64(req.Days) * req.HoursPerDay
	var demand float64
	for _, s := range req.Subjects {
		demand += s.Target
	}
	budget := math.Min(capacity, demand)
	allocated := allocate(req, budget)

	// Order: earliest deadline first, then the original order.
	order := make([]int, len(req.Subjects))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		da, db := req.Subjects[order[a]].Deadline, req.Subjects[order[b]].Deadline
		if da == 0 && db == 0 {
			return false
		}
		if da == 0 {
			return false
		}
		if db == 0 {
			return true
		}
		return da < db
	})

	left := make(map[string]float64, len(req.Subjects))
	for _, s := range req.Subjects {
		left[s.Name] = allocated[s.Name]
	}

	plan := Plan{Days: req.Days, HoursPerDay: req.HoursPerDay, Capacity: capacity}
	// Each day is filled in deadline order: the subject due soonest takes the
	// hours it still needs, then the next one gets the rest of the day. That
	// is the rule the README documents, and it never starves a deadline.
	for day := 1; day <= req.Days; day++ {
		room := req.HoursPerDay
		for _, idx := range order {
			if room <= 1e-9 {
				break
			}
			s := req.Subjects[idx]
			if s.Deadline > 0 && day > s.Deadline {
				continue
			}
			take := math.Min(room, left[s.Name])
			if take <= 1e-9 {
				continue
			}
			plan.Slots = append(plan.Slots, Slot{Day: day, Subject: s.Name, Hours: round4(take)})
			left[s.Name] -= take
			room -= take
		}
	}

	for _, s := range req.Subjects {
		planned := allocated[s.Name] - left[s.Name]
		plan.Totals = append(plan.Totals, SubjectTotal{
			Name:      s.Name,
			Target:    s.Target,
			Planned:   round4(planned),
			Shortfall: round4(s.Target - planned),
			Deadline:  s.Deadline,
		})
		plan.Planned += planned
		plan.Shortfall += s.Target - planned
	}
	plan.Planned = round4(plan.Planned)
	plan.Shortfall = round4(plan.Shortfall)
	plan.Idle = round4(math.Max(0, capacity-plan.Planned))
	return plan, nil
}

func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
