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

func TestFillPutsTheResultsBesideTheCharts(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	rows := []row{{Library: "treescan", Version: "v2", Time: spread{1, 2, 3}, Memory: spread{2, 3, 4}}}
	text, err := json.Marshal(results{Platform: "linux", Arch: "amd64", Workloads: []workload{{Name: "w", Rows: rows}}})
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"results.json": string(text), "charts.json": chartsWith(1, []string{"treescan"})} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"compare", "--fill", dir}
	main()
	for file, want := range map[string]string{"times.json": `"command":"1 treescan","median":0.002,"min":0.001,"max":0.003`, "peaks.txt": "\"1 treescan\"\nMaximum resident set size (kbytes): 3072\n", "charts.json": `"version":"v2"`} {
		if text, err := os.ReadFile(file); err != nil || !strings.Contains(string(text), want) {
			t.Errorf("%s lacks %s: %v\n%s", file, want, err, text)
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

func chartsWith(groups int, names []string) string {
	var all []string
	for i := range groups {
		var rows []string
		for _, name := range names {
			rows = append(rows, fmt.Sprintf(`{"name":%q,"value":1,"measured":"%d %s"}`, name, i+1, name))
		}
		all = append(all, `{"title":"w","rows":[`+strings.Join(rows, ",")+`]}`)
	}
	var charts []string
	for _, file := range chartFiles {
		charts = append(charts, fmt.Sprintf(`{"file":%q,"title":"T","groups":[%s]}`, file, strings.Join(all, ",")))
	}
	return `{"version":1,"charts":[` + strings.Join(charts, ",") + `]}`
}

func TestFillRefusesWhatItCannotPlace(t *testing.T) {
	out := results{Workloads: []workload{{Name: "w", Rows: []row{{Library: "treescan", Version: "v2"}}}}}
	for _, test := range []struct{ name, text, want string }{
		{"a chart that is not there", `{"version":1,"charts":[]}`, "charts.json has 0 of the charts"},
		{"a workload too few", chartsWith(2, []string{"treescan"}), "2 groups for 1 workloads"},
		{"a tool without a row", chartsWith(1, []string{"other"}), `no row has "1 treescan" as measured`},
		{"a file that is no JSON", "{", "unexpected end"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := fill([]byte(test.text), out, "2026-12-31", "a computer"); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got the error %v, want %s", err, test.want)
			}
		})
	}
}

func TestProcessorIsNamedShort(t *testing.T) {
	for _, test := range []struct{ text, want string }{
		{"processor\t: 0\nmodel name\t: Intel(R) Core(TM) i7-8700K CPU @ 3.70GHz\n", "Core i7-8700K"},
		{"model name\t: AMD Ryzen 9 7950X\n", "AMD Ryzen 9 7950X"},
		{"", "unknown processor"},
	} {
		if got := processor(test.text); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
