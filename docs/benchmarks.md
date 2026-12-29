# Benchmarks

[Back to the README](../README.md#performance)

## Go benchmarks

Run the Go benchmarks from the repository root:

```sh
go test ./src/scan -run '^$' -bench . -benchmem
```

The two benchmarks below both read one file of 41 lines: a package line, then 40 lines each naming `panic`, `Fatal` and `Print` inside a string.

- `BenchmarkScan` parses it and walks for `call_expression`: a median 163,567 ns/op.
- `BenchmarkParse` parses it with nothing to walk: 138,197 ns/op.
- So the walk takes 16% of a scan, and neither benchmark makes a Go heap allocation.

`scripts/walk-share.sh` measures this share by running the two benchmarks in 25 alternating pairs, pinned to one core with `taskset`.
Without pinning, runs of five varied from 6% to 20%, while three runs of the script agreed within one percentage point.
On a busy machine, whose one-minute load was 35 after the last run, three runs of the script gave 14%, 18% and 20%, so run it with nothing else running.

## Compare libraries

`scripts/bench.sh` reruns the comparison and rewrites `results.json`, `results-time.svg` and `results-memory.svg`, recording in `results.json` the one-minute load before and after the runs.
It needs [hyperfine](https://github.com/sharkdp/hyperfine), which times each library, and GNU time, which reads its peak memory.
On Linux, whether a process is given one 2 MiB huge page more or less moves its peak by 2 MiB from run to run, so read a smaller gap between two libraries as none.
It refuses to start while that load is above 1.5 on Linux, or above half the cores on macOS, since other work slows each library by a different amount; set `BENCH_ANY_LOAD=1` to run it anyway.
In `src/bench`, `go run ./compare --draw ../..` draws both charts again from `results.json` without measuring.
