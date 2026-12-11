// Command gendemo writes demo_data.json from real planner runs.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/amerkarim114-hab/Amer-Karim-Study-Session-Optimizer/studyplan"
)

type Case struct {
	Name    string            `json:"name"`
	Arabic  string            `json:"arabic"`
	Note    string            `json:"note"`
	Request studyplan.Request `json:"request"`
	Plan    studyplan.Plan    `json:"plan"`
}

func main() {
	cases := []Case{
		{
			Name:   "A week before the exam",
			Arabic: "أسبوع قبل الامتحان",
			Note:   "Three subjects, 3 hours a day for 7 days. Chemistry and physics have deadlines, so they are placed first each day.",
			Request: studyplan.Request{Days: 7, HoursPerDay: 3, Subjects: []studyplan.Subject{
				{Name: "physics", Weight: 3, Target: 10, Deadline: 5},
				{Name: "maths", Weight: 2, Target: 8},
				{Name: "chemistry", Weight: 1, Target: 3, Deadline: 2},
			}},
		},
		{
			Name:   "Too little time",
			Arabic: "وقت غير كاف",
			Note:   "The same subjects with only 3 days. The planner cannot invent hours: it fills the 9 available and reports the 12 hours short.",
			Request: studyplan.Request{Days: 3, HoursPerDay: 3, Subjects: []studyplan.Subject{
				{Name: "physics", Weight: 3, Target: 10, Deadline: 3},
				{Name: "maths", Weight: 2, Target: 8},
				{Name: "chemistry", Weight: 1, Target: 3, Deadline: 2},
			}},
		},
		{
			Name:   "Spare capacity",
			Arabic: "وقت زائد",
			Note:   "Two weeks for 12 hours of work. Every target is met and the idle time is reported instead of being filled with busywork.",
			Request: studyplan.Request{Days: 14, HoursPerDay: 2, Subjects: []studyplan.Subject{
				{Name: "physics", Weight: 2, Target: 6},
				{Name: "maths", Weight: 1, Target: 6},
			}},
		},
		{
			Name:   "Four subjects, tight deadlines",
			Arabic: "أربع مواد بمواعيد ضيقة",
			Note:   "Chemistry is due on day 2, so it is front-loaded; Arabic has no deadline and absorbs the remaining hours.",
			Request: studyplan.Request{Days: 10, HoursPerDay: 4, Subjects: []studyplan.Subject{
				{Name: "chemistry", Weight: 1, Target: 4, Deadline: 2},
				{Name: "physics", Weight: 3, Target: 14, Deadline: 6},
				{Name: "maths", Weight: 3, Target: 12, Deadline: 8},
				{Name: "arabic", Weight: 1, Target: 6},
			}},
		},
	}

	for i := range cases {
		plan, err := studyplan.Build(cases[i].Request)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		cases[i].Plan = plan
	}

	payload := map[string]interface{}{
		"project":      "Amer Karim Study Session Optimizer",
		"generated_by": "cmd/gendemo",
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"source":       "studyplan.Build (Go)",
		"cases":        cases,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile("demo_data.json", append(b, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote demo_data.json: %d cases\n", len(cases))
}
