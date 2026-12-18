package main

import (
	"math"
	"testing"
)

func TestFirstMaximum(t *testing.T) {
	// L=295 km, E=0.6 GeV, dm2=0.0025 -> phase near pi/2, P near sin^2(2*8.5deg)
	p := OscillationProbability(295, 0.6, 8.5, 0.0025)
	if math.Abs(p-0.0855) > 0.01 {
		t.Fatalf("p=%v", p)
	}
}
func TestProbabilityBounds(t *testing.T) {
	for _, e := range []float64{0.1, 0.6, 1, 10, 100} {
		p := OscillationProbability(13000, e, 45, 0.0025)
		if p < 0 || p > 1 {
			t.Fatalf("e=%v p=%v", e, p)
		}
	}
	if OscillationProbability(295, 0, 8.5, 0.0025) != 0 {
		t.Fatal("zero energy must give 0")
	}
}
func TestAnalyzeSurvival(t *testing.T) {
	a := Analyze(295, 0.6, 8.5, 0.0025)
	if math.Abs(a.OscillationProbability+a.SurvivalProbability-1) > 1e-6 {
		t.Fatal("probabilities must sum to 1")
	}
	if a.ToyEventsPerYear <= 0 {
		t.Fatal("rate must be positive")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico must be deterministic")
	}
}
