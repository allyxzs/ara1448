package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 1448 — Moon Crater Atlas core. Rounded published values for famous
// near-side features; terminator is a simple geometric estimate.

const version = "1.0.0"
const port = 14480
const referenceDate = "2026-12-18"
const synodicDays = 29.53059

type Feature struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"` // crater | mare
	DiameterKm float64 `json:"diameter_km"`
	DepthKm    float64 `json:"depth_km"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	Age        string  `json:"age"`
}

var features = []Feature{
	{"Tycho", "crater", 86, 4.8, -43.3, -11.2, "~108 Ma"},
	{"Copernicus", "crater", 93, 3.8, 9.6, -20.0, "~800 Ma"},
	{"Kepler", "crater", 32, 2.6, 8.1, -38.0, "~1 Ga"},
	{"Aristarchus", "crater", 40, 2.7, 23.7, -47.4, "~450 Ma"},
	{"Clavius", "crater", 225, 3.5, -58.4, -14.4, "~4 Ga"},
	{"Plato", "crater", 101, 1.0, 51.6, -9.4, "~3.8 Ga"},
	{"Theophilus", "crater", 100, 3.2, -11.4, 26.4, "~1.4 Ga"},
	{"Aristoteles", "crater", 87, 3.3, 50.2, 17.4, "~3.8 Ga"},
	{"Langrenus", "crater", 132, 2.7, -8.9, 61.1, "~3.2 Ga"},
	{"Petavius", "crater", 177, 3.4, -25.3, 60.4, "~3.9 Ga"},
	{"Grimaldi", "crater", 173, 2.7, -5.2, -68.6, "~3.9 Ga"},
	{"Schickard", "crater", 227, 2.5, -44.4, -55.3, "~3.9 Ga"},
	{"Mare Imbrium", "mare", 1145, 0, 32.8, -15.6, "~3.9 Ga"},
	{"Mare Serenitatis", "mare", 674, 0, 27.0, 17.5, "~3.9 Ga"},
	{"Mare Tranquillitatis", "mare", 873, 0, 8.5, 31.4, "~3.8 Ga"},
	{"Mare Nubium", "mare", 715, 0, -21.3, -16.6, "~3.9 Ga"},
	{"Oceanus Procellarum", "mare", 2568, 0, 18.4, -57.4, "~3.9 Ga"},
	{"Mare Crisium", "mare", 556, 0, 17.0, 59.1, "~3.9 Ga"},
}

type Query struct {
	MinDiameterKm float64 `json:"min_diameter_km"`
	Hemisphere    string  `json:"hemisphere"` // all | north | south
	Type          string  `json:"type"`       // all | crater | mare
	PhaseAgeDays  float64 `json:"phase_age_days"`
}

type Atlas struct {
	ReferenceDate  string    `json:"reference_date"`
	Features       []Feature `json:"features"`
	Count          int       `json:"count"`
	Craters        int       `json:"craters"`
	Maria          int       `json:"maria"`
	Largest        string    `json:"largest"`
	LargestKm      float64   `json:"largest_km"`
	PhaseName      string    `json:"phase_name"`
	IlluminatedPct float64   `json:"illuminated_pct"`
	TerminatorLon  float64   `json:"terminator_lon"`
	NearTerminator []string  `json:"near_terminator"`
}

func phaseName(age float64) string {
	switch {
	case age < 1.8 || age > 27.7:
		return "new"
	case age < 5.5:
		return "waxing crescent"
	case age < 9.2:
		return "first quarter"
	case age < 12.9:
		return "waxing gibbous"
	case age < 16.6:
		return "full"
	case age < 20.3:
		return "waning gibbous"
	case age < 24.0:
		return "last quarter"
	default:
		return "waning crescent"
	}
}

func normalizeLon(lon float64) float64 {
	for lon > 180 {
		lon -= 360
	}
	for lon <= -180 {
		lon += 360
	}
	return lon
}

// Sunrise terminator longitude (simple geometric estimate).
func terminatorLon(ageDays float64) float64 {
	return normalizeLon(90 - 360*ageDays/synodicDays)
}

func lonDistance(a, b float64) float64 {
	return math.Abs(normalizeLon(a - b))
}

func buildAtlas(q Query) (Atlas, error) {
	if q.Hemisphere == "" {
		q.Hemisphere = "all"
	}
	if q.Type == "" {
		q.Type = "all"
	}
	if q.MinDiameterKm < 0 {
		return Atlas{}, fmt.Errorf("min_diameter_km must be >= 0")
	}
	if q.Hemisphere != "all" && q.Hemisphere != "north" && q.Hemisphere != "south" {
		return Atlas{}, fmt.Errorf("hemisphere must be all, north or south")
	}
	if q.Type != "all" && q.Type != "crater" && q.Type != "mare" {
		return Atlas{}, fmt.Errorf("type must be all, crater or mare")
	}
	if q.PhaseAgeDays < 0 || q.PhaseAgeDays > synodicDays {
		return Atlas{}, fmt.Errorf("phase_age_days must be between 0 and %.2f", synodicDays)
	}
	out := Atlas{ReferenceDate: referenceDate, Features: []Feature{}, NearTerminator: []string{}}
	term := terminatorLon(q.PhaseAgeDays)
	out.TerminatorLon = math.Round(term*10) / 10
	out.PhaseName = phaseName(q.PhaseAgeDays)
	out.IlluminatedPct = math.Round((1-math.Cos(2*math.Pi*q.PhaseAgeDays/synodicDays))/2*1000) / 10
	for _, f := range features {
		if f.DiameterKm < q.MinDiameterKm {
			continue
		}
		if q.Hemisphere == "north" && f.Lat < 0 {
			continue
		}
		if q.Hemisphere == "south" && f.Lat >= 0 {
			continue
		}
		if q.Type != "all" && f.Type != q.Type {
			continue
		}
		out.Features = append(out.Features, f)
		if f.Type == "crater" {
			out.Craters++
		} else {
			out.Maria++
		}
		if f.DiameterKm > out.LargestKm {
			out.LargestKm, out.Largest = f.DiameterKm, f.Name
		}
		if lonDistance(f.Lon, term) <= 15 {
			out.NearTerminator = append(out.NearTerminator, f.Name)
		}
	}
	sort.Slice(out.Features, func(i, j int) bool {
		return out.Features[i].DiameterKm > out.Features[j].DiameterKm
	})
	out.Count = len(out.Features)
	return out, nil
}

func demoAtlas() Atlas {
	a, _ := buildAtlas(Query{PhaseAgeDays: 9})
	return a
}

func chartSVG() string {
	craters := []Feature{}
	for _, f := range features {
		if f.Type == "crater" {
			craters = append(craters, f)
		}
	}
	sort.Slice(craters, func(i, j int) bool { return craters[i].DiameterKm > craters[j].DiameterKm })
	width, height, left, top := 960, 620, 170, 70
	plotW := 660.0
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" font-family=\"sans-serif\">\n", width, height)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#101013\"/>\n", width, height)
	b.WriteString("<text x=\"60\" y=\"38\" font-size=\"22\" fill=\"#f4f4f5\">Great lunar craters by diameter (km) — ARA 1448</text>\n")
	for i, f := range craters {
		y := top + i*42
		w := plotW * f.DiameterKm / 227
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-size=\"16\" text-anchor=\"end\" fill=\"#d4d4d8\">%s</text>\n", left-12, y+20, f.Name)
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"8\" fill=\"#a1a1aa\"/>\n", left, y, w)
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%d\" r=\"7\" fill=\"#18181b\" stroke=\"#e4e4e7\" stroke-width=\"2\"/>\n", float64(left)+w-14, y+13)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-size=\"15\" fill=\"#f4f4f5\">%.0f km</text>\n", float64(left)+w+10, y+20, f.DiameterKm)
	}
	fmt.Fprintf(&b, "<text x=\"60\" y=\"%d\" font-size=\"13\" fill=\"#71717a\">Rounded published diameters · reference %s · generated by ARA 1448</text></svg>\n", height-18, referenceDate)
	return b.String()
}
