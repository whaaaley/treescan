package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWithLoadRecordsLoad(t *testing.T) {
	loads := []float64{0.75, 2.5}
	read := func() float64 {
		value := loads[0]
		loads = loads[1:]
		return value
	}
	measured := false
	out := withLoad(results{Runs: 1}, read, func() []workload {
		measured = true
		return []workload{{Name: "w"}}
	})
	text, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if !measured || !strings.Contains(string(text), `"load":{"before":0.75,"after":2.5}`) {
		t.Fatalf("results %s", text)
	}
	if allocs := testing.AllocsPerRun(10, func() {
		withLoad(results{}, func() float64 { return 1 }, func() []workload { return nil })
	}); allocs != 0 {
		t.Fatalf("withLoad allocates %v times", allocs)
	}
}

func TestReadLoadReadsALoadAverage(t *testing.T) {
	if value := readLoad(); value < 0 {
		t.Fatalf("load %v", value)
	}
	if allocs := testing.AllocsPerRun(1, func() { readLoad() }); allocs > 6 {
		t.Fatalf("readLoad allocates %v times", allocs)
	}
}

func TestReadLoadFallsBackToSysctlMacLoad(t *testing.T) {
	originalPath, originalSysctl := loadavgPath, sysctlLoad
	t.Cleanup(func() { loadavgPath, sysctlLoad = originalPath, originalSysctl })
	loadavgPath = t.TempDir() + "/absent"
	sysctlLoad = func() ([]byte, error) { return []byte("{ 1.23 4.56 7.89 }\n"), nil }
	if got := readLoad(); got != 1.23 {
		t.Fatalf("readLoad with sysctl output = %v, want 1.23", got)
	}
	sysctlLoad = func() ([]byte, error) { return nil, nil }
	if got := readLoad(); got != 0 {
		t.Fatalf("readLoad with empty sysctl output = %v, want 0", got)
	}
	if allocs := testing.AllocsPerRun(1, func() { readLoad() }); allocs > 6 {
		t.Fatalf("readLoad allocates %v times", allocs)
	}
}
