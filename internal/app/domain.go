package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "drift-sentinel"
const ProjectName = "Drift Sentinel"
const ProjectTagline = "Catch infrastructure drift before it becomes an incident"
const ProjectDescription = "Compare desired and actual infrastructure state, quantify drift, and reconcile with one action."
const ResourceName = "Resource"

var Actions = []Action{
	{Key: "detect", Label: "Detect"},
	{Key: "reconcile", Label: "Reconcile"},
	{Key: "ignore", Label: "Ignore"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout-sg", Owner: "platform", Fields: map[string]any{"resource": "aws_security_group.checkout", "desired": 12, "actual": 12}},
		{Name: "search-asg", Owner: "discovery", Fields: map[string]any{"resource": "aws_autoscaling_group.search", "desired": 6, "actual": 8}},
		{Name: "ledger-bucket", Owner: "data", Fields: map[string]any{"resource": "aws_s3_bucket.ledger", "desired": 1, "actual": 2}},
	}
}

func Defaults(it *Item) {
	if Num(it, "desired") == 0 {
		SetNum(it, "desired", 1)
	}
	if Str(it, "resource") == "" {
		SetStr(it, "resource", it.Name)
	}
}

func Evaluate(it *Item) error {
	desired := Num(it, "desired")
	if desired <= 0 {
		desired = 1
		SetNum(it, "desired", desired)
	}
	actual := Num(it, "actual")
	drift := (actual - desired) / desired * 100
	if drift < 0 {
		drift = -drift
	}
	SetNum(it, "driftPct", Round(drift, 2))
	it.Score = Round(drift, 2)
	switch {
	case drift > 10:
		it.Status = "CRITICAL"
	case drift > 0.5:
		it.Status = "DRIFTED"
	default:
		it.Status = "IN_SYNC"
	}
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "detect":
		SetNum(it, "actual", Num(it, "actual")+(rand.Float64()-0.5)*2)
		return "drift detected", nil
	case "reconcile":
		SetNum(it, "actual", Num(it, "desired"))
		return "state reconciled", nil
	case "ignore":
		return "drift ignored for this cycle", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	SetNum(it, "actual", Num(it, "desired")*(1+(rand.Float64()-0.5)*0.2))
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	drift := 0.0
	for _, it := range items {
		counts[it.Status]++
		drift += Num(&it, "driftPct")
	}
	for k, v := range counts {
		out[k] = v
	}
	if len(items) > 0 {
		out["avgDriftPct"] = Round(drift/float64(len(items)), 2)
	}
	return out
}
