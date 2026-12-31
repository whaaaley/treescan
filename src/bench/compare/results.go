package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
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

type load struct {
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

func decode(text []byte) (results, error) {
	var out results
	err := json.Unmarshal(text, &out)
	return out, err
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

func spreadOf(values []float64) spread {
	sorted, n := slices.Sorted(slices.Values(values)), len(values)
	return spread{sorted[0], (sorted[(n-1)/2] + sorted[n/2]) / 2, sorted[n-1]}
}

func loadOf(text []byte) float64 {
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

func sameCalls(workload string, calls []int) error {
	for i, l := range libraries {
		if calls[i] != calls[0] {
			return fmt.Errorf("compare: %s found %d calls in %s, %s found %d", l.name, calls[i], workload, libraries[0].name, calls[0])
		}
	}
	return nil
}

func cleanCommit(settings map[string]string) (string, error) {
	commit := settings["vcs.revision"]
	if commit == "" || settings["vcs.modified"] != "false" {
		return "", errors.New("compare: the treescan runner was not built from a clean commit, so its numbers could not be tied to one")
	}
	return commit, nil
}
