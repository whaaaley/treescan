package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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

func TestRefusesWhenBusy(t *testing.T) {
	if os.Getenv("COMPARE_BUSY_CHILD") == "1" {
		readLoad = func() float64 { return 99 }
		os.Args = []string{"compare", "x", "a", "b"}
		main()
		return
	}
	run := func(extra string) (int, string, bool) {
		t.Helper()
		dir := t.TempDir()
		cmd := exec.Command(os.Args[0], "-test.run=^TestRefusesWhenBusy$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "COMPARE_BUSY_CHILD=1", extra)
		out, _ := cmd.CombinedOutput()
		_, err := os.Stat(filepath.Join(dir, "results.json"))
		return cmd.ProcessState.ExitCode(), string(out), err == nil
	}
	code, out, wrote := run("BENCH_ANY_LOAD=")
	if code != 1 || !strings.Contains(out, "load is 99.00") || wrote {
		t.Fatalf("busy: exit %d, wrote results %v, output %q", code, wrote, out)
	}
}

func TestAnyLoadOverridesBusy(t *testing.T) {
	if err := busy(99, true); err != nil {
		t.Fatalf("BENCH_ANY_LOAD=1 still refused: %v", err)
	}
	if err := busy(99, false); err == nil {
		t.Fatal("a load of 99 was not refused")
	}
	if err := busy(0, false); err != nil {
		t.Fatalf("an idle machine was refused: %v", err)
	}
	if allocs := testing.AllocsPerRun(10, func() { _ = busy(0, false) }); allocs != 0 {
		t.Fatalf("busy on an idle machine allocates %v times", allocs)
	}
}

func TestMaxLoadAllowsAnIdleMac(t *testing.T) {
	if got := maxLoad("linux", 12); got != 1.5 {
		t.Fatalf("linux limit %v, want 1.5", got)
	}
	if got := maxLoad("darwin", 8); got != 4 {
		t.Fatalf("darwin limit %v, want 4", got)
	}
	if allocs := testing.AllocsPerRun(10, func() { maxLoad("darwin", 8) }); allocs != 0 {
		t.Fatalf("maxLoad allocates %v times", allocs)
	}
}
