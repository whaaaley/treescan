package main

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var loadavgPath = "/proc/loadavg"

var sysctlLoad = func() ([]byte, error) {
	return exec.Command("sysctl", "-n", "vm.loadavg").Output()
}

var readLoad = func() float64 {
	text, err := os.ReadFile(loadavgPath)
	if err != nil {
		text, err = sysctlLoad()
	}
	if err != nil {
		return 0
	}
	return loadOf(text)
}

func buildRunners(checkout, scratch string) error {
	for i := range libraries {
		libraries[i].binary = filepath.Join(scratch, libraries[i].name)
		build := exec.Command("go", "build", "-o", libraries[i].binary, "./run/"+libraries[i].name)
		build.Dir = filepath.Join(checkout, "src", "bench")
		if text, err := build.CombinedOutput(); err != nil {
			return fmt.Errorf("compare: building %s: %s", libraries[i].name, text)
		}
	}
	return nil
}

func writeWide(dir string, files int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i := range files {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%05d.go", i)), []byte(wideFile(i)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeLarge(dir string, funcs int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "large.go"), []byte(largeFile(funcs)), 0o644)
}

func fillCharts(dir string) error {
	text, err := os.ReadFile("results.json")
	if err != nil {
		return err
	}
	out, err := decode(text)
	if err != nil {
		return err
	}
	cpuinfo, err := os.ReadFile("/proc/cpuinfo")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	charts, err := os.ReadFile("charts.json")
	if err != nil {
		return err
	}
	charts, err = fill(charts, out, time.Now().Format(time.DateOnly), processor(string(cpuinfo))+", "+out.Platform+" "+out.Arch)
	if err != nil {
		return err
	}
	if err := os.WriteFile("charts.json", charts, 0o644); err != nil {
		return err
	}
	return writeForStave(dir, out)
}

func writeForStave(dir string, out results) error {
	times, err := timesOf(out)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "times.json"), times, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "peaks.txt"), []byte(peaksOf(out)), 0o644)
}

func filesIn(dir string) (count, size int, err error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return 0, 0, err
	}
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return 0, 0, err
		}
		size += int(info.Size())
	}
	return len(paths), size, nil
}

func callsIn(name, dir string) ([]int, error) {
	calls := make([]int, len(libraries))
	for i, l := range libraries {
		text, err := exec.Command(l.binary, dir).Output()
		if err != nil {
			return nil, fmt.Errorf("compare: %s failed on %s", l.name, name)
		}
		if calls[i], err = strconv.Atoi(strings.TrimSpace(string(text))); err != nil {
			return nil, err
		}
	}
	return calls, nil
}

func hyperfine(dir, scratch string, runs int, commands [][]string) ([][]float64, error) {
	file := filepath.Join(scratch, "times.json")
	args := []string{"--shell=none", "--output=pipe", "--ignore-failure", "--style=basic", "--warmup=1", "--runs", strconv.Itoa(runs), "--export-json", file}
	for _, command := range commands {
		args = append(args, quoted(command))
	}
	cmd := exec.Command("hyperfine", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return milliseconds(text)
}

func peak(gnuTime, scratch, binary, dir string) (float64, error) {
	file := filepath.Join(scratch, "rss.txt")
	if err := exec.Command(gnuTime, "-q", "-o", file, "-f", "%M", "--", binary, dir).Run(); err != nil {
		return 0, err
	}
	text, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	kib, err := strconv.ParseFloat(strings.TrimSpace(string(text)), 64)
	return kib / 1024, err
}

func findGNUTime() (string, error) {
	for _, name := range []string{"/usr/bin/time", "gtime"} {
		path, err := exec.LookPath(name)
		if err == nil && exec.Command(path, "-f", "%M", "true").Run() == nil {
			return path, nil
		}
	}
	return "", errors.New("compare: needs GNU time, as /usr/bin/time on Linux or gtime on macOS")
}

func moduleVersion(module string) (string, error) {
	text, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}", module).Output()
	return strings.TrimSpace(string(text)), err
}

func runnerVersion(binary string) (version, commit string, err error) {
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		return "", "", err
	}
	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	if commit, err = cleanCommit(settings); err != nil {
		return "", "", err
	}
	text, err := exec.Command("git", "describe", "--tags", "--always", commit).Output()
	return strings.TrimSpace(string(text)), commit, err
}
