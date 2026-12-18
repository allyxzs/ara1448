package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestCatalogue(t *testing.T) {
	a := demoAtlas()
	if a.Count != 18 || a.Craters != 12 || a.Maria != 6 {
		t.Fatalf("count=%d craters=%d maria=%d", a.Count, a.Craters, a.Maria)
	}
	if a.Largest != "Oceanus Procellarum" || a.LargestKm != 2568 {
		t.Fatalf("largest=%s %.0f", a.Largest, a.LargestKm)
	}
	// sorted by diameter descending
	for i := 1; i < len(a.Features); i++ {
		if a.Features[i].DiameterKm > a.Features[i-1].DiameterKm {
			t.Fatal("not sorted")
		}
	}
}

func TestFilters(t *testing.T) {
	south, err := buildAtlas(Query{Hemisphere: "south", Type: "crater", MinDiameterKm: 100, PhaseAgeDays: 9})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range south.Features {
		if f.Lat >= 0 || f.Type != "crater" || f.DiameterKm < 100 {
			t.Fatalf("bad row %+v", f)
		}
	}
	// Clavius, Petavius, Grimaldi, Schickard, Langrenus, Theophilus
	if south.Count != 6 {
		t.Fatalf("south count=%d", south.Count)
	}
}

func TestInvalidQueries(t *testing.T) {
	for _, q := range []Query{
		{Hemisphere: "east"}, {Type: "sea"}, {MinDiameterKm: -1}, {PhaseAgeDays: 40},
	} {
		if _, err := buildAtlas(q); err == nil {
			t.Fatalf("expected error for %+v", q)
		}
	}
}

func TestTerminatorAndPhase(t *testing.T) {
	if got := terminatorLon(0); got != 90 {
		t.Fatalf("new moon terminator=%v", got)
	}
	a := demoAtlas() // age 9
	if a.PhaseName != "first quarter" {
		t.Fatalf("phase=%s", a.PhaseName)
	}
	if a.IlluminatedPct < 60 || a.IlluminatedPct > 72 {
		t.Fatalf("illuminated=%v", a.IlluminatedPct)
	}
	found := false
	for _, n := range a.NearTerminator {
		if n == "Copernicus" || n == "Tycho" {
			found = true
		}
	}
	if !found {
		t.Fatalf("near terminator=%v", a.NearTerminator)
	}
	full, _ := buildAtlas(Query{PhaseAgeDays: 14.77})
	if full.IlluminatedPct < 99 {
		t.Fatalf("full illuminated=%v", full.IlluminatedPct)
	}
}

func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(chartSVG(), "Schickard") {
		t.Fatal("chart missing Schickard")
	}
}

func i18nKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`"` + lang + `":\{([^}]*)\}`)
	m := re.FindStringSubmatch(pagina)
	if m == nil {
		t.Fatalf("no dict %s", lang)
	}
	keys := map[string]bool{}
	for _, km := range regexp.MustCompile(`"(\w+)":`).FindAllStringSubmatch(m[1], -1) {
		keys[km[1]] = true
	}
	return keys
}

func TestTrilingual(t *testing.T) {
	en, pt, es := i18nKeys(t, "en"), i18nKeys(t, "pt"), i18nKeys(t, "es")
	if len(en) < 12 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("keys en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing", k)
		}
	}
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1448-lang")`, `||"en"`} {
		if !strings.Contains(pagina, marker) {
			t.Fatalf("missing %s", marker)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(raw), other) {
				t.Fatalf("%s missing link %s", name, other)
			}
		}
	}
}
