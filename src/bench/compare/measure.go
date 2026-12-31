package main

import (
	"fmt"
	"io"
)

func measure(name, dir, scratch, gnuTime string, runs int, progress io.Writer) (workload, error) {
	w := workload{Name: name}
	var err error
	if w.Files, w.Bytes, err = filesIn(dir); err != nil {
		return workload{}, err
	}
	calls, err := callsIn(name, dir)
	if err != nil {
		return workload{}, err
	}
	if err := sameCalls(name, calls); err != nil {
		return workload{}, err
	}
	commands := make([][]string, len(libraries))
	for i, l := range libraries {
		commands[i] = []string{l.binary, dir}
	}
	times, err := hyperfine(dir, scratch, runs, commands)
	if err != nil {
		return workload{}, err
	}
	for i, l := range libraries {
		mib := make([]float64, runs)
		for n := range mib {
			if mib[n], err = peak(gnuTime, scratch, l.binary, dir); err != nil {
				return workload{}, err
			}
		}
		version, commit, err := versionOf(l)
		if err != nil {
			return workload{}, err
		}
		r := row{l.name, version, commit, calls[i], spreadOf(times[i]), spreadOf(mib)}
		w.Rows = append(w.Rows, r)
		fmt.Fprintf(progress, "%s: %s %.1f ms %.1f MiB\n", name, l.name, r.Time.Median, r.Memory.Median)
	}
	return w, nil
}

func versionOf(l library) (version, commit string, err error) {
	if l.module == libraries[0].module {
		return runnerVersion(l.binary)
	}
	version, err = moduleVersion(l.module)
	return version, "", err
}
