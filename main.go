package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// CLI + local JSON API. Binds only to 127.0.0.1:14480.

func printDemo() {
	a := demoAtlas()
	fmt.Printf("ARA 1448 — Moon Crater Atlas (demo, %s)\n", referenceDate)
	for _, f := range a.Features {
		fmt.Printf("- %-22s %-6s diameter %6.0f km  lat %6.1f  lon %6.1f  %s\n",
			f.Name, f.Type, f.DiameterKm, f.Lat, f.Lon, f.Age)
	}
	fmt.Printf("%d features (%d craters, %d maria) · largest %s %.0f km · phase age 9 d: %s, %.1f%% lit, terminator lon %.1f°, near: %v\n",
		a.Count, a.Craters, a.Maria, a.Largest, a.LargestKm, a.PhaseName, a.IlluminatedPct, a.TerminatorLon, a.NearTerminator)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func serve() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1448", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, demoAtlas())
	})
	mux.HandleFunc("/api/atlas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var q Query
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		a, err := buildAtlas(q)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, a)
	})
	fmt.Printf("ARA 1448 at http://127.0.0.1:%d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "demo" {
		printDemo()
		return
	}
	switch args[0] {
	case "--version", "-V":
		fmt.Println("ara1448 " + version)
	case "serve":
		serve()
	case "grafico":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1448 grafico <out.svg>")
			os.Exit(2)
		}
		if err := os.WriteFile(args[1], []byte(chartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(args[1])
	case "atlas":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1448 atlas <file.json>")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var q Query
		if err := json.Unmarshal(raw, &q); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		a, err := buildAtlas(q)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(a, "", "  ")
		fmt.Println(string(out))
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1448 [demo|atlas <file.json>|grafico <out.svg>|serve|--version]")
		os.Exit(2)
	}
}
