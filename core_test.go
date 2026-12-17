package main

import (
	"os"
	"sort"
	"strings"
	"testing"
)

func TestDemoTopBottleneck(t *testing.T) {
	r := demo()
	if r.Summary["topAsset"] != "M1" {
		t.Fatalf("top = %v", r.Summary["topAsset"])
	}
	if r.Items[0].Band != "critical" {
		t.Fatalf("band = %s", r.Items[0].Band)
	}
}
func TestSortedAndBands(t *testing.T) {
	r := demo()
	for i := 1; i < len(r.Items); i++ {
		if r.Items[i-1].Score < r.Items[i].Score {
			t.Fatal("not sorted")
		}
	}
	for _, it := range r.Items {
		if it.Band != "critical" && it.Band != "watch" && it.Band != "healthy" {
			t.Fatalf("band %s", it.Band)
		}
		if it.Diagnosis == "" {
			t.Fatal("empty diagnosis")
		}
	}
}
func TestValidation(t *testing.T) {
	if _, err := diagnose(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := diagnose([]Asset{{ID: "X", Name: "x", RepeatFailurePct: 101}}); err == nil {
		t.Fatal("repeat >100 should fail")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "M1") {
		t.Fatal("grafico")
	}
}
func TestTrilingual(t *testing.T) {
	keys := func(m map[string]string) []string {
		var ks []string
		for k, v := range m {
			ks = append(ks, k)
			if strings.TrimSpace(v) == "" {
				t.Fatalf("empty %s", k)
			}
		}
		sort.Strings(ks)
		return ks
	}
	en := strings.Join(keys(dicionarios["en"]), ",")
	if strings.Join(keys(dicionarios["pt"]), ",") != en || strings.Join(keys(dicionarios["es"]), ",") != en {
		t.Fatal("dictionary keys differ")
	}
	html := paginaHTML()
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(html, `data-lang="`+l+`"`) {
			t.Fatalf("selector %s", l)
		}
	}
	if !strings.Contains(html, `localStorage.getItem("ara1236-lang") || "en"`) ||
		!strings.Contains(html, `localStorage.setItem("ara1236-lang"`) ||
		!strings.Contains(html, `<html lang="en">`) {
		t.Fatal("localStorage/EN default")
	}
	if strings.Contains(strings.ReplaceAll(html, "http://127.0.0.1", ""), "https://") {
		t.Fatal("external resource")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		head := string(b)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, o := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if o != f && !strings.Contains(head, o) {
				t.Fatalf("%s must link %s", f, o)
			}
		}
		if !strings.Contains(string(b), "assets/demo.gif") || !strings.Contains(string(b), "127.0.0.1:12360") {
			t.Fatalf("%s assets/port", f)
		}
	}
}
