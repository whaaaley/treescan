package main

import (
	"fmt"
	"regexp"
	"strings"
)

type metric struct {
	file, title, heading, unit string
	value                      func(row) float64
}

var metrics = []metric{
	{"assets/results-time.svg", "Time of treescan, go-tree-sitter and gotreesitter", "Time, in ms (shorter is faster)", "ms", func(r row) float64 { return r.Time.Median }},
	{"assets/results-memory.svg", "Peak memory of treescan, go-tree-sitter and gotreesitter", "Peak memory, in MiB (shorter is less)", "MiB", func(r row) float64 { return r.Memory.Median }},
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

var long = regexp.MustCompile(`\d{4,}`)

func grouped(text string) string {
	return long.ReplaceAllStringFunc(text, func(n string) string {
		for at := len(n) - 3; at > 0; at -= 3 {
			n = n[:at] + "," + n[at:]
		}
		return n
	})
}
