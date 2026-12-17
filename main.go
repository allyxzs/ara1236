package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printReport(r Report, asJSON bool) {
	if asJSON {
		b, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Printf("Assets: %v · total downtime %vh · critical %v · Pareto top-2 %v%% of downtime\n",
		r.Summary["assets"], r.Summary["totalDowntimeHours"], r.Summary["critical"], r.Summary["paretoTop2SharePct"])
	fmt.Printf("Top bottleneck: %v — %v\n", r.Summary["topAsset"], r.Summary["topDiagnosis"])
	for _, it := range r.Items {
		fmt.Printf("  %s  score %g  [%s]  %s — %s\n", it.ID, it.Score, it.Band, it.Name, it.Detail)
	}
}
func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	asJSON := false
	for _, a := range args {
		if a == "--json" {
			asJSON = true
		}
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1236 1.0.0")
	case "--help", "help":
		fmt.Println("Usage: ara1236 [demo|diagnose <file.json> [--json]|grafico [path]|serve|--version]")
	case "demo":
		fmt.Println("ARA 1236 Maintenance Consultant — demo (fictional assets) (2026-12-17)")
		printReport(demo(), asJSON)
	case "diagnose":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "diagnose needs a JSON file")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var body struct {
			Assets []Asset `json:"assets"`
		}
		var assets []Asset
		if err := json.Unmarshal(data, &body); err == nil && len(body.Assets) > 0 {
			assets = body.Assets
		} else if err := json.Unmarshal(data, &assets); err != nil {
			fmt.Fprintln(os.Stderr, "error: invalid JSON")
			os.Exit(1)
		}
		rep, err := diagnose(assets)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printReport(rep, asJSON)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
