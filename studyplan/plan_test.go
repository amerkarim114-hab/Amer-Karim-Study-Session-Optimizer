package studyplan

import (
	"math"
	"testing"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v want %v", what, got, want)
	}
}

func base() Request {
	return Request{
		Days:        7,
		HoursPerDay: 3,
		Subjects: []Subject{
			{Name: "physics", Weight: 3, Target: 10, Deadline: 5},
			{Name: "maths", Weight: 2, Target: 8},
			{Name: "chemistry", Weight: 1, Target: 3, Deadline: 2},
		},
	}
}

func TestCapacityAndDemand(t *testing.T) {
	plan, err := Build(base())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	near(t, plan.Capacity, 21, 1e-9, "capacity")
	near(t, plan.Planned+plan.Idle, plan.Capacity, 1e-9, "planned plus idle")
	// demand is 21 and capacity is 21, so everything is placed
	near(t, plan.Shortfall, 0, 1e-6, "shortfall")
	near(t, plan.Idle, 0, 1e-6, "idle")
}

func TestNeverExceedsDailyCapacity(t *testing.T) {
	plan, _ := Build(base())
	perDay := map[int]float64{}
	for _, slot := range plan.Slots {
		perDay[slot.Day] += slot.Hours
	}
	for day, hours := range perDay {
		if hours > 3+1e-6 {
			t.Fatalf("day %d has %.3f hours, capacity is 3", day, hours)
		}
	}
}

func TestNeverExceedsTargets(t *testing.T) {
	req := base()
	req.Days = 30 // far more capacity than demand
	plan, err := Build(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, total := range plan.Totals {
		if total.Planned > total.Target+1e-6 {
			t.Fatalf("%s planned %.3f above target %.3f", total.Name, total.Planned, total.Target)
		}
		near(t, total.Planned, total.Target, 1e-6, "planned for "+total.Name)
	}
	if plan.Idle <= 0 {
		t.Fatal("a plan with spare capacity must report idle time")
	}
}

func TestDeadlineIsRespected(t *testing.T) {
	plan, _ := Build(base())
	deadlines := map[string]int{"physics": 5, "chemistry": 2}
	for _, slot := range plan.Slots {
		if d, ok := deadlines[slot.Subject]; ok && slot.Day > d {
			t.Fatalf("%s scheduled on day %d, deadline %d", slot.Subject, slot.Day, d)
		}
	}
}

func TestTighterCapacityLeavesShortfall(t *testing.T) {
	req := base()
	req.Days = 3 // 9 hours against 21 wanted
	for i := range req.Subjects {
		if req.Subjects[i].Deadline > req.Days {
			req.Subjects[i].Deadline = req.Days
		}
	}
	plan, err := Build(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	near(t, plan.Planned, 9, 1e-6, "planned")
	near(t, plan.Shortfall, 12, 1e-6, "shortfall")
	near(t, plan.Idle, 0, 1e-6, "idle")
	var totalShort float64
	for _, s := range plan.Totals {
		totalShort += s.Shortfall
	}
	near(t, totalShort, plan.Shortfall, 1e-6, "sum of subject shortfalls")
}

func TestWeightedAllocation(t *testing.T) {
	req := Request{Days: 1, HoursPerDay: 6, Subjects: []Subject{
		{Name: "a", Weight: 3, Target: 10},
		{Name: "b", Weight: 1, Target: 10},
	}}
	plan, _ := Build(req)
	near(t, plan.Totals[0].Planned, 4.5, 1e-6, "a gets three quarters")
	near(t, plan.Totals[1].Planned, 1.5, 1e-6, "b gets one quarter")
}

func TestDeterministic(t *testing.T) {
	first, _ := Build(base())
	second, _ := Build(base())
	if len(first.Slots) != len(second.Slots) {
		t.Fatal("slot counts differ")
	}
	for i := range first.Slots {
		if first.Slots[i] != second.Slots[i] {
			t.Fatalf("slot %d differs: %+v vs %+v", i, first.Slots[i], second.Slots[i])
		}
	}
}

func TestSingleSubject(t *testing.T) {
	req := Request{Days: 4, HoursPerDay: 2, Subjects: []Subject{{Name: "physics", Weight: 1, Target: 5}}}
	plan, err := Build(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	near(t, plan.Planned, 5, 1e-6, "planned")
	near(t, plan.Totals[0].Shortfall, 0, 1e-6, "shortfall")
	if len(plan.Slots) == 0 {
		t.Fatal("no slots")
	}
}

func TestValidation(t *testing.T) {
	bad := []Request{
		{Days: 7, HoursPerDay: 3},
		{Days: 0, HoursPerDay: 3, Subjects: []Subject{{Name: "a", Weight: 1, Target: 1}}},
		{Days: 7, HoursPerDay: 0, Subjects: []Subject{{Name: "a", Weight: 1, Target: 1}}},
		{Days: 7, HoursPerDay: -1, Subjects: []Subject{{Name: "a", Weight: 1, Target: 1}}},
		{Days: 7, HoursPerDay: 3, Subjects: []Subject{{Name: "", Weight: 1, Target: 1}}},
		{Days: 7, HoursPerDay: 3, Subjects: []Subject{{Name: "a", Weight: 0, Target: 1}}},
		{Days: 7, HoursPerDay: 3, Subjects: []Subject{{Name: "a", Weight: 1, Target: -1}}},
		{Days: 7, HoursPerDay: 3, Subjects: []Subject{{Name: "a", Weight: 1, Target: 1, Deadline: 9}}},
	}
	for i, req := range bad {
		if _, err := Build(req); err == nil {
			t.Fatalf("request %d was accepted", i)
		}
	}
}

func TestZeroTargetIsAllowed(t *testing.T) {
	req := Request{Days: 2, HoursPerDay: 2, Subjects: []Subject{
		{Name: "a", Weight: 1, Target: 0},
		{Name: "b", Weight: 1, Target: 4},
	}}
	plan, err := Build(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	near(t, plan.Totals[0].Planned, 0, 1e-9, "zero target")
	near(t, plan.Planned, 4, 1e-6, "planned")
}
