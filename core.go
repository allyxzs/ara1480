package main

import "math"

// Two-flavor oscillation probability:
// P = sin^2(2*theta) * sin^2(1.27 * delta_m2[eV^2] * L[km] / E[GeV])
func OscillationProbability(baselineKm, energyGeV, thetaDeg, deltaM2 float64) float64 {
	if energyGeV <= 0 {
		return 0
	}
	s := math.Sin(2 * thetaDeg * math.Pi / 180)
	phase := 1.27 * deltaM2 * baselineKm / energyGeV
	p := s * s * math.Pow(math.Sin(phase), 2)
	if p > 1 {
		return 1
	}
	return p
}

// Toy event-rate estimate for a km3-scale detector, anchored so an
// astrophysical flux gives order-100 events/year.
func ToyEventsPerYear(energyGeV float64) float64 {
	if energyGeV <= 0 {
		return 0
	}
	return 120 * math.Pow(energyGeV, 0.35)
}

type Analysis struct {
	BaselineKm             float64 `json:"baseline_km"`
	EnergyGeV              float64 `json:"energy_gev"`
	ThetaDeg               float64 `json:"theta_deg"`
	DeltaM2                float64 `json:"delta_m2"`
	OscillationProbability float64 `json:"oscillation_probability"`
	SurvivalProbability    float64 `json:"survival_probability"`
	ToyEventsPerYear       float64 `json:"toy_events_per_year"`
}

func Analyze(baselineKm, energyGeV, thetaDeg, deltaM2 float64) Analysis {
	p := OscillationProbability(baselineKm, energyGeV, thetaDeg, deltaM2)
	return Analysis{
		BaselineKm: baselineKm, EnergyGeV: energyGeV, ThetaDeg: thetaDeg,
		DeltaM2: deltaM2,
		OscillationProbability: math.Round(p*1e6) / 1e6,
		SurvivalProbability:    math.Round((1-p)*1e6) / 1e6,
		ToyEventsPerYear:       math.Round(ToyEventsPerYear(energyGeV)*10) / 10,
	}
}

type Site struct {
	Name   string  `json:"name"`
	Medium string  `json:"medium"`
	DepthM float64 `json:"depth_m"`
	Focus  string  `json:"focus"`
}

var DemoSites = []Site{
	{"South Pole ice array", "ice", 2450, "astrophysical neutrinos"},
	{"Mediterranean sea array", "seawater", 3500, "cosmic sources"},
	{"Lake Baikal array", "fresh water", 1300, "galactic plane"},
	{"Underground scintillator", "liquid scintillator", 1400, "reactor antineutrinos"},
	{"Long-baseline beam far detector", "water Cherenkov", 1000, "appearance channel"},
}

func Demo() map[string]any {
	return map[string]any{
		"agente":    "ara1480",
		"reference": "fixed fictional demo, 2026-12-18",
		"headline":  Analyze(295, 0.6, 8.5, 0.0025),
		"sites":     DemoSites,
	}
}
