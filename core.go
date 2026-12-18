package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

const demoJSON = "{\"intersections\": [{\"name\": \"Av. Central x Rua 1\", \"distance_m\": 0, \"speed_kmh\": 40, \"cycle_s\": 90, \"green_ns_s\": 30, \"ns_flow\": 1150, \"ew_flow\": 620}, {\"name\": \"Av. Central x Rua 4\", \"distance_m\": 420, \"speed_kmh\": 40, \"cycle_s\": 90, \"green_ns_s\": 45, \"ns_flow\": 980, \"ew_flow\": 540}, {\"name\": \"Av. Central x Rua 7\", \"distance_m\": 860, \"speed_kmh\": 36, \"cycle_s\": 80, \"green_ns_s\": 25, \"ns_flow\": 1050, \"ew_flow\": 600}, {\"name\": \"Av. Central x Rua 10\", \"distance_m\": 1300, \"speed_kmh\": 40, \"cycle_s\": 100, \"green_ns_s\": 60, \"ns_flow\": 1320, \"ew_flow\": 410}]}"

type Item struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Status string  `json:"status"`
	Detail string  `json:"detail"`
}
type Result struct {
	Agent         string             `json:"agent"`
	ReferenceDate string             `json:"reference_date"`
	Metrics       map[string]float64 `json:"metrics"`
	Items         []Item             `json:"items"`
	Notes         []string           `json:"notes"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func statusOf(score float64) string {
	if score >= 70 {
		return "good"
	}
	if score >= 45 {
		return "watch"
	}
	return "critical"
}

type intersection struct {
	Name      string  `json:"name"`
	DistanceM float64 `json:"distance_m"`
	SpeedKmh  float64 `json:"speed_kmh"`
	CycleS    float64 `json:"cycle_s"`
	GreenNSS  float64 `json:"green_ns_s"`
	NSFlow    float64 `json:"ns_flow"`
	EWFlow    float64 `json:"ew_flow"`
}
type input struct {
	Intersections []intersection `json:"intersections"`
}

// uniformDelay estimates Webster-style uniform delay (s/veh) for one approach.
func uniformDelay(cycle, green, flow float64) float64 {
	if cycle <= 0 || green <= 0 {
		return 120
	}
	lambda := green / cycle
	x := flow / (1800 * lambda) // degree of saturation, 1800 veh/h saturation flow
	den := 1 - math.Min(x, 0.95)*lambda
	d := 0.5 * cycle * (1 - lambda) * (1 - lambda) / den
	return clamp(d, 0, 120)
}

func Analyze(data []byte) (Result, error) {
	var in input
	if err := json.Unmarshal(data, &in); err != nil {
		return Result{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(in.Intersections) == 0 {
		return Result{}, fmt.Errorf("intersections must not be empty")
	}
	res := Result{Agent: "ara2028", ReferenceDate: "2026-12-18", Metrics: map[string]float64{}}
	var before, after, cycles float64
	for _, it := range in.Intersections {
		if it.Name == "" || it.CycleS < 40 || it.CycleS > 180 || it.GreenNSS <= 0 || it.GreenNSS >= it.CycleS ||
			it.NSFlow < 0 || it.EWFlow < 0 || it.NSFlow+it.EWFlow == 0 || it.SpeedKmh <= 0 || it.DistanceM < 0 {
			return Result{}, fmt.Errorf("invalid intersection %q: need cycle 40-180s, 0<green<cycle, non-negative flows with positive total, speed>0", it.Name)
		}
		effective := it.CycleS - 8 // lost time per cycle
		share := it.NSFlow / (it.NSFlow + it.EWFlow)
		optGreen := clamp(math.Round(effective*share), 12, effective-12)
		weighted := func(greenNS float64) float64 {
			dNS := uniformDelay(it.CycleS, greenNS, it.NSFlow)
			dEW := uniformDelay(it.CycleS, effective-greenNS, it.EWFlow)
			return (dNS*it.NSFlow + dEW*it.EWFlow) / (it.NSFlow + it.EWFlow)
		}
		b, a := weighted(it.GreenNSS), weighted(optGreen)
		offset := math.Mod(it.DistanceM/(it.SpeedKmh/3.6), it.CycleS)
		score := clamp(100-a*1.4, 0, 100)
		before += b
		after += a
		cycles += it.CycleS
		res.Items = append(res.Items, Item{Name: it.Name, Score: round2(score), Status: statusOf(score),
			Detail: fmt.Sprintf("green NS %.0fs -> %.0fs of %.0fs cycle; delay %.1fs -> %.1fs/veh; green-wave offset %.1fs at %.0f km/h",
				it.GreenNSS, optGreen, it.CycleS, b, a, offset, it.SpeedKmh)})
	}
	sort.Slice(res.Items, func(i, j int) bool { return res.Items[i].Score < res.Items[j].Score })
	n := float64(len(in.Intersections))
	saved := 0.0
	if before > 0 {
		saved = (before - after) / before * 100
	}
	res.Metrics["intersections"] = n
	res.Metrics["avg_delay_before_s"] = round2(before / n)
	res.Metrics["avg_delay_after_s"] = round2(after / n)
	res.Metrics["delay_saved_pct"] = round2(saved)
	res.Metrics["avg_cycle_s"] = round2(cycles / n)
	res.Notes = []string{"Green split is flow-proportional after 8s lost time; delay is a uniform-delay estimate, not a field measurement."}
	return res, nil
}

func Demo() Result {
	r, err := Analyze([]byte(demoJSON))
	if err != nil {
		panic(err)
	}
	return r
}
