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

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara2028" || health["porta"] != float64(20280) {
		t.Fatalf("health wrong: %v", health)
	}
	resp2, err := http.Get(srv.URL + "/api/demo")
	if err != nil || resp2.StatusCode != 200 {
		t.Fatalf("demo endpoint: %v %v", resp2, err)
	}
	resp2.Body.Close()
}

func TestPostPrincipalAndBadJSON(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/tune", "application/json", strings.NewReader(demoJSON))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST /api/tune: %v %v", resp, err)
	}
	resp.Body.Close()
	resp, err = http.Post(srv.URL+"/api/tune", "application/json", strings.NewReader("{nope"))
	if err != nil || resp.StatusCode != 400 {
		t.Fatalf("bad JSON should be 400: %v %v", resp, err)
	}
	resp.Body.Close()
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara2028-lang"} {
		if !strings.Contains(Page, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	// Same i18n keys in en/pt/es dictionaries.
	i18n := Page[strings.Index(Page, "const I18N="):strings.Index(Page, "const DEMO_INPUT=")]
	re := regexp.MustCompile(`"(m_[a-z_]+|title|subtitle|metrics|items|score|good|watch|critical|try|tryhint|run|demo|limits|ok|err|local)":`)
	counts := map[string]int{}
	for _, m := range re.FindAllStringSubmatch(i18n, -1) {
		counts[m[1]]++
	}
	for k, c := range counts {
		if c != 3 {
			t.Fatalf("i18n key %s appears %d times, want 3 (en/pt/es)", k, c)
		}
	}
	if len(counts) < 15 {
		t.Fatalf("too few i18n keys: %d", len(counts))
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing link %s", f, link)
			}
		}
	}
}
