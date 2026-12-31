package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--draw" {
		text, err := os.ReadFile(filepath.Join(os.Args[2], "results.json"))
		must(err)
		var out results
		must(json.Unmarshal(text, &out))
		must(writeCharts(out, os.Args[2]))
		return
	}
	if len(os.Args) != 4 {
		fail("usage: compare <runs> <output folder> <treescan checkout to build the runners from>")
	}
	must(busy(readLoad(), os.Getenv("BENCH_ANY_LOAD") != ""))
	runs, err := strconv.Atoi(os.Args[1])
	if err != nil || runs < 1 {
		fail("compare: runs must be a positive integer")
	}
	gnuTime, err := findGNUTime()
	must(err)
	scratch, err := os.MkdirTemp("", "treescan-bench")
	must(err)
	defer os.RemoveAll(scratch)
	must(buildRunners(os.Args[3], scratch))
	wide, large := filepath.Join(scratch, "wide"), filepath.Join(scratch, "large")
	must(writeWide(wide, 10_000))
	must(writeLarge(large, 20_000))
	out := results{Go: runtime.Version(), Platform: runtime.GOOS, Arch: runtime.GOARCH, Runs: runs}
	out = withLoad(out, readLoad, func() []workload {
		var all []workload
		for _, w := range []struct{ name, dir string }{{"10,000 generated Go files", wide}, {"One generated Go file", large}} {
			measured, err := measure(w.name, w.dir, scratch, gnuTime, runs, os.Stderr)
			must(err)
			all = append(all, measured)
		}
		return all
	})
	text, err := json.MarshalIndent(out, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(os.Args[2], "results.json"), append(text, '\n'), 0o644))
	must(writeCharts(out, os.Args[2]))
	fmt.Println("wrote results.json and its two charts")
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
