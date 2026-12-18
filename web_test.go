package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoAnalyze(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil { t.Fatal(err) }
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara1480" || health["porta"].(float64) != 14800 {
		t.Fatalf("health=%v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	if demo["headline"] == nil { t.Fatal("demo needs headline") }
	resp, _ = http.Post(srv.URL+"/api/analyze", "application/json",
		strings.NewReader(`{"baseline_km":295,"energy_gev":0.6,"theta_deg":8.5,"delta_m2":0.0025}`))
	var out Analysis
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.OscillationProbability <= 0 { t.Fatal("expected positive probability") }
	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 200000)
	nb, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:nb]), "Neutrino Observatory Notebook") {
		t.Fatal("page title missing")
	}
}

func TestI18nSameKeys(t *testing.T) {
	re := regexp.MustCompile(`(?s)/\*I18N\*/(.*)/\*/I18N\*/`)
	m := re.FindStringSubmatch(paginaHTML)
	if m == nil { t.Fatal("i18n block missing") }
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil { t.Fatal(err) }
	if len(dicts) != 3 { t.Fatalf("langs=%d", len(dicts)) }
	for k := range dicts["en"] {
		if _, ok := dicts["pt"][k]; !ok { t.Fatalf("pt missing %s", k) }
		if _, ok := dicts["es"][k]; !ok { t.Fatalf("es missing %s", k) }
	}
	if len(dicts["en"]) < 20 { t.Fatal("too few keys") }
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1480-lang"} {
		if !strings.Contains(paginaHTML, token) { t.Fatalf("missing %s", token) }
	}
}

func TestReadmesLink(t *testing.T) {
	for _, fn := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(fn)
		if err != nil { t.Fatal(err) }
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing %s", fn, other)
			}
		}
	}
}
