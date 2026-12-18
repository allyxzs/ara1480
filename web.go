package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 14800

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1480", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var in struct {
			BaselineKm float64 `json:"baseline_km"`
			EnergyGeV  float64 `json:"energy_gev"`
			ThetaDeg   float64 `json:"theta_deg"`
			DeltaM2    float64 `json:"delta_m2"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.EnergyGeV <= 0 {
			writeJSON(w, 400, map[string]string{"error": "energy_gev must be positive"})
			return
		}
		writeJSON(w, 200, Analyze(in.BaselineKm, in.EnergyGeV, in.ThetaDeg, in.DeltaM2))
	})
	return mux
}

func serve() {
	fmt.Printf("ARA 1480 at http://127.0.0.1:%d\n", Porta)
	_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), handler())
}
