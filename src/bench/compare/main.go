package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

type spread struct {
	Min    float64 `json:"min"`
	Median float64 `json:"median"`
	Max    float64 `json:"max"`
}

type row struct {
	Library string `json:"library"`
	Version string `json:"version"`
	Commit  string `json:"commit,omitempty"`
	Calls   int    `json:"calls"`
	Time    spread `json:"time"`
	Memory  spread `json:"memory"`
}

type workload struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
	Bytes int    `json:"bytes"`
	Rows  []row  `json:"rows"`
}

type results struct {
	Go        string     `json:"go"`
	Platform  string     `json:"platform"`
	Arch      string     `json:"arch"`
	Runs      int        `json:"runs"`
	Workloads []workload `json:"workloads"`
	Load      load       `json:"load"`
}

type library struct {
	name, module, binary string
}

var libraries = []library{
	{"treescan", "github.com/whaaaley/treescan", ""},
	{"go-tree-sitter", "github.com/tree-sitter/go-tree-sitter", ""},
	{"gotreesitter", "github.com/odvcencio/gotreesitter", ""},
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--draw" {
		text, err := os.ReadFile(filepath.Join(os.Args[2], "results.json"))
		must(err)
		var out results
		must(json.Unmarshal(text, &out))
		writeCharts(out, os.Args[2])
		return
	}
	if len(os.Args) != 4 {
		fail("usage: compare <runs> <output folder> <treescan checkout to build the runners from>")
	}
	if err := busy(readLoad(), os.Getenv("BENCH_ANY_LOAD") != ""); err != nil {
		fail(err.Error())
	}
	runs, err := strconv.Atoi(os.Args[1])
	if err != nil || runs < 1 {
		fail("compare: runs must be a positive integer")
	}
	gnuTime := findGNUTime()
	scratch, err := os.MkdirTemp("", "treescan-bench")
	must(err)
	defer os.RemoveAll(scratch)
	for i := range libraries {
		libraries[i].binary = filepath.Join(scratch, libraries[i].name)
		build := exec.Command("go", "build", "-o", libraries[i].binary, "./run/"+libraries[i].name)
		build.Dir = filepath.Join(os.Args[3], "src", "bench")
		if text, err := build.CombinedOutput(); err != nil {
			fail("compare: building " + libraries[i].name + ": " + string(text))
		}
	}
	wide := filepath.Join(scratch, "wide")
	large := filepath.Join(scratch, "large")
	writeWide(wide, 10_000)
	writeLarge(large, 20_000)
	out := results{Go: runtime.Version(), Platform: runtime.GOOS, Arch: runtime.GOARCH, Runs: runs}
	out = withLoad(out, readLoad, func() []workload {
		var all []workload
		for _, w := range []struct{ name, dir string }{{"10,000 generated Go files", wide}, {"One generated Go file", large}} {
			all = append(all, measure(w.name, w.dir, scratch, gnuTime, runs))
		}
		return all
	})
	text, err := json.MarshalIndent(out, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(os.Args[2], "results.json"), append(text, '\n'), 0o644))
	writeCharts(out, os.Args[2])
	fmt.Println("wrote results.json and its two charts")
}

func writeWide(dir string, files int) {
	must(os.MkdirAll(dir, 0o755))
	for i := range files {
		text := fmt.Sprintf("package p%d\n\nimport \"fmt\"\n\nfunc F%d(n int) int {\n\tif n > %d {\n\t\tfmt.Println(n)\n\t}\n\treturn helper(n) + len(fmt.Sprint(n))\n}\n\nfunc helper(n int) int { return n * 2 }\n", i%20, i, i)
		must(os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%05d.go", i)), []byte(text), 0o644))
	}
}

func writeLarge(dir string, funcs int) {
	must(os.MkdirAll(dir, 0o755))
	var b strings.Builder
	b.WriteString("package large\n\nimport \"fmt\"\n")
	for i := range funcs {
		fmt.Fprintf(&b, "\nfunc F%d(n int) int {\n\tif n > %d {\n\t\tfmt.Println(n, F%d(n-1))\n\t}\n\treturn n * %d\n}\n", i, i, max(i-1, 0), i)
	}
	must(os.WriteFile(filepath.Join(dir, "large.go"), []byte(b.String()), 0o644))
}

func measure(name, dir, scratch, gnuTime string, runs int) workload {
	w := workload{Name: name}
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	must(err)
	w.Files = len(paths)
	for _, p := range paths {
		info, err := os.Stat(p)
		must(err)
		w.Bytes += int(info.Size())
	}
	calls := make([]int, len(libraries))
	for i, l := range libraries {
		text, err := exec.Command(l.binary, dir).Output()
		if err != nil {
			fail("compare: " + l.name + " failed on " + name)
		}
		calls[i], err = strconv.Atoi(strings.TrimSpace(string(text)))
		must(err)
		if calls[i] != calls[0] {
			fail(fmt.Sprintf("compare: %s found %d calls in %s, %s found %d", l.name, calls[i], name, libraries[0].name, calls[0]))
		}
	}
	commands := make([][]string, len(libraries))
	for i, l := range libraries {
		commands[i] = []string{l.binary, dir}
	}
	times := hyperfine(dir, scratch, runs, commands)
	for i, l := range libraries {
		mib := make([]float64, runs)
		for n := range mib {
			mib[n] = peak(gnuTime, scratch, l.binary, dir)
		}
		version, commit := versionOf(l)
		r := row{l.name, version, commit, calls[i], spreadOf(times[i]), spreadOf(mib)}
		w.Rows = append(w.Rows, r)
		fmt.Fprintf(os.Stderr, "%s: %s %.1f ms %.1f MiB\n", name, l.name, r.Time.Median, r.Memory.Median)
	}
	return w
}

func hyperfine(dir, scratch string, runs int, commands [][]string) [][]float64 {
	file := filepath.Join(scratch, "times.json")
	args := []string{"--shell=none", "--output=pipe", "--ignore-failure", "--style=basic", "--warmup=1", "--runs", strconv.Itoa(runs), "--export-json", file}
	for _, command := range commands {
		args = append(args, quoted(command))
	}
	cmd := exec.Command("hyperfine", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stderr, os.Stderr
	must(cmd.Run())
	text, err := os.ReadFile(file)
	must(err)
	times, err := milliseconds(text)
	must(err)
	return times
}

func milliseconds(text []byte) ([][]float64, error) {
	var timed struct {
		Results []struct {
			Command string    `json:"command"`
			Times   []float64 `json:"times"`
			Codes   []int     `json:"exit_codes"`
		} `json:"results"`
	}
	if err := json.Unmarshal(text, &timed); err != nil {
		return nil, err
	}
	var all [][]float64
	for _, r := range timed.Results {
		if slices.ContainsFunc(r.Codes, func(code int) bool { return code != r.Codes[0] }) {
			return nil, fmt.Errorf("%s did not end the same way each time: %v", r.Command, r.Codes)
		}
		ms := make([]float64, len(r.Times))
		for i, seconds := range r.Times {
			ms[i] = math.Round(seconds*1e6) / 1e3
		}
		all = append(all, ms)
	}
	return all, nil
}

func quoted(command []string) string {
	words := make([]string, len(command))
	for i, word := range command {
		words[i] = "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
	}
	return strings.Join(words, " ")
}

func peak(gnuTime, scratch, binary, dir string) float64 {
	file := filepath.Join(scratch, "rss.txt")
	must(exec.Command(gnuTime, "-q", "-o", file, "-f", "%M", "--", binary, dir).Run())
	text, err := os.ReadFile(file)
	must(err)
	kib, err := strconv.ParseFloat(strings.TrimSpace(string(text)), 64)
	must(err)
	return kib / 1024
}

func findGNUTime() string {
	for _, name := range []string{"/usr/bin/time", "gtime"} {
		if path, err := exec.LookPath(name); err == nil {
			if exec.Command(path, "-f", "%M", "true").Run() == nil {
				return path
			}
		}
	}
	fail("compare: needs GNU time, as /usr/bin/time on Linux or gtime on macOS")
	return ""
}

func versionOf(l library) (string, string) {
	if l.module != "github.com/whaaaley/treescan" {
		text, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}", l.module).Output()
		must(err)
		return strings.TrimSpace(string(text)), ""
	}
	info, err := buildinfo.ReadFile(l.binary)
	must(err)
	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	commit := settings["vcs.revision"]
	if commit == "" || settings["vcs.modified"] != "false" {
		fail("compare: the treescan runner was not built from a clean commit, so its numbers could not be tied to one")
	}
	text, err := exec.Command("git", "describe", "--tags", "--always", commit).Output()
	must(err)
	return strings.TrimSpace(string(text)), commit
}

func spreadOf(values []float64) spread {
	sorted, n := slices.Sorted(slices.Values(values)), len(values)
	return spread{sorted[0], (sorted[(n-1)/2] + sorted[n/2]) / 2, sorted[n-1]}
}

type metric struct {
	file, title, heading, unit string
	value                      func(row) float64
}

var metrics = []metric{
	{"assets/results-time.svg", "Time of treescan, go-tree-sitter and gotreesitter", "Time, in ms (shorter is faster)", "ms", func(r row) float64 { return r.Time.Median }},
	{"assets/results-memory.svg", "Peak memory of treescan, go-tree-sitter and gotreesitter", "Peak memory, in MiB (shorter is less)", "MiB", func(r row) float64 { return r.Memory.Median }},
}

func writeCharts(out results, dir string) {
	for _, m := range metrics {
		must(os.WriteFile(filepath.Join(dir, m.file), []byte(draw(out, m)), 0o644))
	}
}

func draw(out results, m metric) string {
	const width, barX, barMax, barH, rowStep = 720, 130, 480.0, 14, 22
	subtitle := fmt.Sprintf("Median of %d runs, %s on %s %s", out.Runs, out.Go, out.Platform, out.Arch)
	lines := []string{
		`<style>.label, .value, .title, .heading { font: 13px ui-sans-serif, system-ui, sans-serif; fill: #6e7781 } .title { font-size: 14px; font-weight: 600 } .value { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px } .heading { font-weight: 600; fill: #8c959f } .section { font: 600 13px ui-sans-serif, system-ui, sans-serif; fill: #6e7781 } .theirs { fill: #8c959f; fill-opacity: 0.6 } .ours { fill: #2f81f7 }</style>`,
		fmt.Sprintf(`<text x="0" y="16" class="title">%s</text>`, m.title),
		fmt.Sprintf(`<text x="%d" y="16" text-anchor="end" class="label">%s</text>`, width, subtitle),
		`<text x="0" y="40" class="label">Each parses every file and collects every call_expression; all three find the same number of calls.</text>`,
	}
	y := 48
	for _, w := range out.Workloads {
		y += 26
		lines = append(lines, fmt.Sprintf(`<text x="0" y="%d" class="section">%s</text>`, y, grouped(fmt.Sprintf("%s, %.1f MB, %d calls", w.Name, float64(w.Bytes)/1e6, w.Rows[0].Calls))))
		y += 24
		lines = append(lines, fmt.Sprintf(`<text x="0" y="%d" class="heading">%s</text>`, y, m.heading))
		y += 8
		longest := 0.0
		for _, r := range w.Rows {
			longest = max(longest, m.value(r))
		}
		for _, r := range w.Rows {
			cls := "theirs"
			if r.Library == "treescan" {
				cls = "ours"
			}
			lines = append(lines,
				fmt.Sprintf(`<text x="0" y="%d" class="label">%s %s</text>`, y+11, r.Library, r.Version),
				fmt.Sprintf(`<rect x="%d" y="%d" width="%.1f" height="%d" rx="3" class="%s"/>`, barX+60, y, max(m.value(r)/longest*(barMax-60), 2.0), barH, cls),
				fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" class="value">%s</text>`, width, y+11, grouped(fmt.Sprintf("%.1f %s", m.value(r), m.unit))))
			y += rowStep
		}
	}
	head := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="%s. %s">`, width, y+10, m.title, subtitle)
	return strings.Join(append(append([]string{head}, lines...), "</svg>", ""), "\n")
}

func must(err error) {
	if err != nil {
		fail(err.Error())
	}
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

type load struct {
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

var loadavgPath = "/proc/loadavg"

var sysctlLoad = func() ([]byte, error) {
	return exec.Command("sysctl", "-n", "vm.loadavg").Output()
}

var readLoad = func() float64 {
	text, err := os.ReadFile(loadavgPath)
	if err != nil {
		text, err = sysctlLoad()
		if err != nil {
			return 0
		}
	}
	first, _, _ := bytes.Cut(bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(text), []byte("{"))), []byte(" "))
	value, err := strconv.ParseFloat(string(first), 64)
	if err != nil {
		return 0
	}
	return value
}

func withLoad(out results, read func() float64, measureAll func() []workload) results {
	before := read()
	out.Workloads = measureAll()
	out.Load = load{before, read()}
	return out
}

func maxLoad(goos string, cpus int) float64 {
	if goos == "darwin" {
		return float64(cpus) / 2
	}
	return 1.5
}

func busy(load float64, anyLoad bool) error {
	limit := maxLoad(runtime.GOOS, runtime.NumCPU())
	if anyLoad || load <= limit {
		return nil
	}
	return fmt.Errorf("compare: the one-minute load is %.2f, above %.1f, so other work would skew the timings; wait for a quiet machine, or set BENCH_ANY_LOAD=1 to run anyway", load, limit)
}

var long = regexp.MustCompile(`\d{4,}`)

func grouped(text string) string {
	return long.ReplaceAllStringFunc(text, func(n string) string {
		for at := len(n) - 3; at > 0; at -= 3 {
			n = n[:at] + "," + n[at:]
		}
		return n
	})
}
