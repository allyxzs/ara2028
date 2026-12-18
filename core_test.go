package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	a, b := Demo(), Demo()
	if len(a.Items) != 4 || a.Metrics["avg_delay_after_s"] != b.Metrics["avg_delay_after_s"] {
		t.Fatalf("demo not deterministic: %+v", a.Metrics)
	}
}
func TestOptimizedNotWorse(t *testing.T) {
	d := Demo()
	if d.Metrics["avg_delay_after_s"] > d.Metrics["avg_delay_before_s"]+0.01 {
		t.Fatalf("optimized delay worse: %v", d.Metrics)
	}
	if d.Metrics["delay_saved_pct"] <= 0 {
		t.Fatalf("expected positive saving: %v", d.Metrics)
	}
}
func TestBalancedFlowsKeepHalfGreen(t *testing.T) {
	r, err := Analyze([]byte(`{"intersections":[{"name":"X","distance_m":0,"speed_kmh":40,"cycle_s":88,"green_ns_s":40,"ns_flow":500,"ew_flow":500}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Items[0].Detail, "green NS 40s -> 40s") {
		t.Fatalf("balanced split changed: %s", r.Items[0].Detail)
	}
}
func TestGreenWaveOffset(t *testing.T) {
	// 400 m at 36 km/h = 40 s travel, cycle 90 -> offset 40.0s.
	r, err := Analyze([]byte(`{"intersections":[{"name":"X","distance_m":400,"speed_kmh":36,"cycle_s":90,"green_ns_s":40,"ns_flow":500,"ew_flow":500}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Items[0].Detail, "offset 40.0s") {
		t.Fatalf("offset wrong: %s", r.Items[0].Detail)
	}
}
func TestInvalidInputs(t *testing.T) {
	for _, bad := range []string{`{}`, `{"intersections":[{"name":"X","distance_m":0,"speed_kmh":40,"cycle_s":30,"green_ns_s":10,"ns_flow":1,"ew_flow":1}]}`,
		`{"intersections":[{"name":"X","distance_m":0,"speed_kmh":40,"cycle_s":90,"green_ns_s":95,"ns_flow":1,"ew_flow":1}]}`,
		`{"intersections":[{"name":"X","distance_m":0,"speed_kmh":40,"cycle_s":90,"green_ns_s":40,"ns_flow":0,"ew_flow":0}]}`} {
		if _, err := Analyze([]byte(bad)); err == nil {
			t.Fatalf("expected error for %s", bad)
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG(Demo()) != ChartSVG(Demo()) || !strings.Contains(ChartSVG(Demo()), "ARA 2028") {
		t.Fatal("chart not deterministic")
	}
}
