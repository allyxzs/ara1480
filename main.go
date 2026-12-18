package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	var args []string
	for _, x := range os.Args[1:] {
		if len(x) < 6 || x[:6] != "--lang" {
			args = append(args, x)
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1480 1.0.0")
	case "demo":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(Demo())
	case "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: analyze <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in struct {
			Entries []struct {
				Name       string  `json:"name"`
				BaselineKm float64 `json:"baseline_km"`
				EnergyGeV  float64 `json:"energy_gev"`
				ThetaDeg   float64 `json:"theta_deg"`
				DeltaM2    float64 `json:"delta_m2"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		out := []map[string]any{}
		for _, e := range in.Entries {
			out = append(out, map[string]any{"name": e.Name,
				"result": Analyze(e.BaselineKm, e.EnergyGeV, e.ThetaDeg, e.DeltaM2)})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"entries": out})
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println(path)
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: demo | analyze <file.json> | grafico [path] | serve | --version")
		os.Exit(2)
	}
}
