package main

import (
	"encoding/json"
	"fmt"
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

func TestLibrariesWithoutCgo(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package p\n\nvar a = f(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	program := func(name, module, body string) string {
		path := filepath.Join(t.TempDir(), name+".go")
		text := "package main\n\nimport library \"" + module + "\"\n\nfunc main() { " + body + " }\n"
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{program("treescan", libraries[0].module, "println(library.Available)")}, "false"},
		{[]string{program("binding", libraries[1].module, "library.NewParser().Close()")}, "undefined: library.NewParser"},
		{[]string{"../run/gotreesitter", dir}, "1"},
	} {
		run := exec.Command("go", append([]string{"run"}, c.args...)...)
		run.Env = append(os.Environ(), "CGO_ENABLED=0")
		if text, _ := run.CombinedOutput(); !strings.HasSuffix(strings.TrimSpace(string(text)), c.want) {
			t.Errorf("%s without cgo gave %s, want %s", c.args[0], text, c.want)
		}
	}
}

func TestDrawWritesBothCharts(t *testing.T) {
	dir := t.TempDir()
	rows := []row{{Library: "treescan", Version: "v1", Time: spread{Median: 2}, Memory: spread{Median: 3}}}
	text, err := json.Marshal(results{Workloads: []workload{{Name: "w", Rows: rows}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "results.json"), text, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"compare", "--draw", dir}
	main()
	for file, want := range map[string]string{"assets/results-time.svg": "2.0 ms", "assets/results-memory.svg": "3.0 MiB"} {
		if chart, err := os.ReadFile(filepath.Join(dir, file)); err != nil || !strings.Contains(string(chart), want) {
			t.Errorf("%s lacks %s: %v", file, want, err)
		}
	}
}

func TestSpreadOfTakesTheMiddle(t *testing.T) {
	for _, c := range []struct {
		values []float64
		want   spread
	}{
		{[]float64{3, 1, 2}, spread{1, 2, 3}},
		{[]float64{4, 1, 3, 2}, spread{1, 2.5, 4}},
	} {
		if got := spreadOf(c.values); got != c.want {
			t.Errorf("spreadOf(%v) is %v, want %v", c.values, got, c.want)
		}
	}
}

func TestMillisecondsReadsEachRunOfEachCommand(t *testing.T) {
	got, err := milliseconds([]byte(`{"results":[{"command":"a","times":[0.0015,0.0020004],"exit_codes":[1,1]},{"command":"b","times":[1],"exit_codes":[0]}]}`))
	if want := "[[1.5 2] [1000]]"; err != nil || fmt.Sprint(got) != want {
		t.Fatalf("milliseconds gives %v and %v, want %s", got, err, want)
	}
}

func TestMillisecondsRefusesACommandThatEndsDifferently(t *testing.T) {
	if got, err := milliseconds([]byte(`{"results":[{"command":"a","times":[1,1],"exit_codes":[0,2]}]}`)); err == nil {
		t.Fatalf("milliseconds gives %v for a command that failed once", got)
	}
}

func TestQuotedKeepsEachWordWhole(t *testing.T) {
	if got, want := quoted([]string{"a b", "it's"}), `'a b' 'it'\''s'`; got != want {
		t.Fatalf("quoted gives %s, want %s", got, want)
	}
}

func TestGrouped(t *testing.T) {
	for text, want := range map[string]string{"999.9 ms": "999.9 ms", "2252.3 ms": "2,252.3 ms", "10007 files": "10,007 files", "1234567": "1,234,567", "10,000 files": "10,000 files"} {
		if got := grouped(text); got != want {
			t.Errorf("grouped(%q) is %q, want %q", text, got, want)
		}
	}
}
func TestSameCallsNamesTheLibraryThatFoundAnotherCount(t *testing.T) {
	if err := sameCalls("one file", []int{3, 3, 3}); err != nil {
		t.Fatal(err)
	}
	err := sameCalls("one file", []int{3, 3, 2})
	if err == nil || err.Error() != "compare: gotreesitter found 2 calls in one file, treescan found 3" {
		t.Fatalf("got %v", err)
	}
}

func TestCleanCommitRefusesARunnerFromAnUnknownOrChangedTree(t *testing.T) {
	commit, err := cleanCommit(map[string]string{"vcs.revision": "abc", "vcs.modified": "false"})
	if err != nil || commit != "abc" {
		t.Fatalf("got %q, %v", commit, err)
	}
	for _, settings := range []map[string]string{{}, {"vcs.revision": "abc", "vcs.modified": "true"}, {"vcs.modified": "false"}} {
		if _, err := cleanCommit(settings); err == nil || !strings.Contains(err.Error(), "not built from a clean commit") {
			t.Errorf("%v: got %v", settings, err)
		}
	}
}

func TestLoadOfReadsLinuxAndMac(t *testing.T) {
	for text, want := range map[string]float64{"1.25 0.9 0.8 1/200 77\n": 1.25, "{ 2.50 1.00 0.90 }\n": 2.5, "": 0, "none": 0} {
		if got := loadOf([]byte(text)); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}
