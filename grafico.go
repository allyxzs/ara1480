package main

import (
	"fmt"
	"strings"
)

// Oscillation probability vs energy for L=295 km, theta=8.5 deg, dm2=0.0025.
func GraficoSVG() string {
	var pts []string
	for i := 0; i <= 120; i++ {
		e := 0.1 + float64(i)*0.025 // 0.1 .. 3.1 GeV
		p := OscillationProbability(295, e, 8.5, 0.0025)
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", 60+float64(i)*5.6, 330-p*240))
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="400" viewBox="0 0 760 400">` +
		`<rect width="760" height="400" fill="#0b1322"/>` +
		`<text x="60" y="42" fill="#67e8f9" font-family="sans-serif" font-size="22">ARA 1480 — oscillation probability vs energy (L = 295 km)</text>` +
		`<polyline points="` + strings.Join(pts, " ") + `" fill="none" stroke="#67e8f9" stroke-width="3"/>` +
		`<line x1="60" y1="330" x2="736" y2="330" stroke="#33507a"/>` +
		`<text x="60" y="360" fill="#9db4cf" font-family="sans-serif" font-size="14">energy 0.1 → 3.1 GeV · first maximum near 0.6 GeV</text>` +
		`<text x="60" y="384" fill="#9db4cf" font-family="sans-serif" font-size="14">two-flavor toy model, theta = 8.5 deg, dm2 = 0.0025 eV2</text></svg>` + "\n"
}
