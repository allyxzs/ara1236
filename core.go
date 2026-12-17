package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 1236 core: diagnose maintenance bottlenecks per asset.
type Asset struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Failures30d      float64 `json:"failures30d"`
	MTTRHours        float64 `json:"mttrHours"`
	DowntimeHours    float64 `json:"downtimeHours"`
	SpareWaitHours   float64 `json:"spareWaitHours"`
	RepeatFailurePct float64 `json:"repeatFailurePct"`
	AgeYears         float64 `json:"ageYears"`
}
type Item struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Score     float64 `json:"score"`
	Band      string  `json:"band"`
	Detail    string  `json:"detail"`
	Diagnosis string  `json:"diagnosis"`
	SharePct  float64 `json:"downtimeSharePct"`
}
type Report struct {
	Agente  string         `json:"agente"`
	Summary map[string]any `json:"summary"`
	Items   []Item         `json:"items"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

func diagnoseAsset(a Asset, totalDowntime float64) Item {
	spareShare := 0.0
	if a.DowntimeHours > 0 {
		spareShare = a.SpareWaitHours / a.DowntimeHours * 100
	}
	score := math.Min(100, math.Min(a.Failures30d*3.5, 35)+math.Min(a.DowntimeHours*0.7, 30)+
		math.Min(spareShare*0.2, 15)+a.RepeatFailurePct*0.25+math.Min(a.MTTRHours, 10)*0.5)
	score = r2(score)
	band := "healthy"
	if score >= 60 {
		band = "critical"
	} else if score >= 35 {
		band = "watch"
	}
	var codes []string
	if a.RepeatFailurePct >= 40 {
		codes = append(codes, "chronic-repeat-failures: root-cause analysis")
	}
	if spareShare >= 35 {
		codes = append(codes, "spare-part-wait: stock critical spares")
	}
	if a.MTTRHours >= 6 {
		codes = append(codes, "slow-repair: procedures/training")
	}
	if a.AgeYears >= 12 {
		codes = append(codes, "aging-asset: plan overhaul/replacement")
	}
	if len(codes) == 0 {
		codes = append(codes, "no dominant bottleneck")
	}
	share := 0.0
	if totalDowntime > 0 {
		share = r2(a.DowntimeHours / totalDowntime * 100)
	}
	return Item{ID: a.ID, Name: a.Name, Score: score, Band: band, Diagnosis: strings.Join(codes, "; "),
		SharePct: share,
		Detail: fmt.Sprintf("failures %g/30d · MTTR %gh · downtime %gh (%g%% of total) · spare wait %gh · repeat %g%% · age %gy — %s",
			a.Failures30d, a.MTTRHours, a.DowntimeHours, share, a.SpareWaitHours, a.RepeatFailurePct, a.AgeYears, strings.Join(codes, "; "))}
}

func diagnose(assets []Asset) (Report, error) {
	if len(assets) == 0 {
		return Report{}, fmt.Errorf("no assets")
	}
	total := 0.0
	for _, a := range assets {
		if a.ID == "" || a.Name == "" {
			return Report{}, fmt.Errorf("asset needs id and name")
		}
		if a.Failures30d < 0 || a.MTTRHours < 0 || a.DowntimeHours < 0 || a.SpareWaitHours < 0 || a.AgeYears < 0 {
			return Report{}, fmt.Errorf("%s values must be >= 0", a.ID)
		}
		if a.RepeatFailurePct < 0 || a.RepeatFailurePct > 100 {
			return Report{}, fmt.Errorf("%s repeatFailurePct must be 0..100", a.ID)
		}
		total += a.DowntimeHours
	}
	items := make([]Item, 0, len(assets))
	for _, a := range assets {
		items = append(items, diagnoseAsset(a, total))
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		return items[i].ID < items[j].ID
	})
	critical := 0
	for _, it := range items {
		if it.Band == "critical" {
			critical++
		}
	}
	top2 := 0.0
	for i := 0; i < len(items) && i < 2; i++ {
		top2 += items[i].SharePct
	}
	return Report{Agente: "ara1236", Items: items, Summary: map[string]any{
		"assets": len(assets), "totalDowntimeHours": r2(total), "critical": critical,
		"topAsset": items[0].ID, "paretoTop2SharePct": r2(top2),
		"topDiagnosis": items[0].Diagnosis,
	}}, nil
}

func demoAssets() []Asset {
	return []Asset{
		{"M1", "CNC mill", 9, 5.5, 49.5, 18, 44, 11},
		{"M2", "Air compressor", 4, 3, 12, 2, 25, 7},
		{"M3", "Packaging line", 12, 2.2, 26.4, 9, 58, 9},
		{"M4", "Forklift fleet", 2, 1.5, 3, 0.5, 0, 4},
		{"M5", "Boiler", 3, 8, 24, 11, 33, 15},
	}
}
func demo() Report { r, _ := diagnose(demoAssets()); return r }
