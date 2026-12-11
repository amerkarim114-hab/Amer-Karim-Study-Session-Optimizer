// Command studyplan allocates study hours across subjects.
//
// Amer Karim, MIT License, 2026.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/amerkarim114-hab/Amer-Karim-Study-Session-Optimizer/studyplan"
)

func usage() {
	fmt.Print(`Amer Karim - study session optimiser

usage: studyplan --days 7 --hours 3 --subjects "physics:3:10:5;maths:2:8:0"

  --days      number of study days
  --hours     hours available per day
  --subjects  name:weight:target:deadline, separated by ';'
              deadline 0 means no deadline, otherwise a day number
  --json      machine readable output
`)
}

func parseSubjects(text string) ([]studyplan.Subject, error) {
	var out []studyplan.Subject
	for _, chunk := range strings.Split(text, ";") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		parts := strings.Split(chunk, ":")
		if len(parts) != 4 {
			return nil, fmt.Errorf("subject %q is not name:weight:target:deadline", chunk)
		}
		weight, err1 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		target, err2 := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		deadline, err3 := strconv.Atoi(strings.TrimSpace(parts[3]))
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, fmt.Errorf("subject %q has a non numeric field", chunk)
		}
		out = append(out, studyplan.Subject{
			Name:     strings.TrimSpace(parts[0]),
			Weight:   weight,
			Target:   target,
			Deadline: deadline,
		})
	}
	return out, nil
}

func main() {
	days := flag.Int("days", 0, "number of study days")
	hours := flag.Float64("hours", 0, "hours per day")
	subjects := flag.String("subjects", "", "name:weight:target:deadline, separated by ';'")
	asJSON := flag.Bool("json", false, "machine readable output")
	flag.Usage = usage
	flag.Parse()

	if *days == 0 || *hours == 0 || *subjects == "" {
		usage()
		os.Exit(2)
	}
	parsed, err := parseSubjects(*subjects)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}
	plan, err := studyplan.Build(studyplan.Request{Days: *days, HoursPerDay: *hours, Subjects: parsed})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		if *asJSON {
			b, _ := json.Marshal(map[string]string{"status": "error", "message": err.Error()})
			fmt.Println(string(b))
		}
		os.Exit(2)
	}

	if *asJSON {
		payload := map[string]interface{}{"status": "ok", "plan": plan}
		b, _ := json.Marshal(payload)
		fmt.Println(string(b))
		return
	}

	fmt.Println("Amer Karim - study session optimiser")
	fmt.Printf("%d days at %.1f h/day = %.1f h capacity, %.1f h planned, %.1f h short\n",
		plan.Days, plan.HoursPerDay, plan.Capacity, plan.Planned, plan.Shortfall)
	for day := 1; day <= plan.Days; day++ {
		var parts []string
		for _, slot := range plan.Slots {
			if slot.Day == day {
				parts = append(parts, fmt.Sprintf("%s %.2fh", slot.Subject, slot.Hours))
			}
		}
		fmt.Printf("  day %d: %s\n", day, strings.Join(parts, ", "))
	}
	fmt.Println("totals")
	for _, total := range plan.Totals {
		fmt.Printf("  %-12s target %5.1f  planned %5.1f  short %5.1f\n",
			total.Name, total.Target, total.Planned, total.Shortfall)
	}
}
