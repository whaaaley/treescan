# Run the benchmarks

[Start here](start.md)

## Time treescan alone

```sh
go test ./src/scan -run '^$' -bench . -benchmem
```

Both benchmarks read the same 41 lines of Go:

| Benchmark | Does | Median |
| --- | --- | --- |
| `BenchmarkScan` | parses, and looks for calls | 163,567 ns |
| `BenchmarkParse` | only parses | 138,197 ns |

Looking takes 16% of a scan. Neither allocates memory in Go.

## Measure the share of looking

```sh
scripts/walk-share.sh
```

It runs the two benchmarks in 25 pairs on one core, since the share jumps between 6% and 20% without that. Close other programs first: on a busy computer three runs gave 14%, 18% and 20%.

## Compare with other libraries

```sh
scripts/bench.sh
```

This writes the numbers to `results.json` and `charts.json`, and has [stave](https://github.com/whaaaley/stave) draw `assets/results-time.svg` and `assets/results-memory.svg` from them.

- It needs [hyperfine](https://github.com/sharkdp/hyperfine) for the time, and GNU time for the peak memory.
- It won't start while the computer is busy, with a load above 1.5 on Linux or above half the cores on macOS. Set `BENCH_ANY_LOAD=1` to run it anyway.
- On Linux, read a gap of 2 MiB or less in memory as none. One huge page more or less moves a peak that much.

To draw the charts again without measuring:

```sh
stave draw
```
