// Command timerbench measures the actual delivery latency of Go timers
// across a range of requested durations. It prints a histogram for the first
// duration that shows a significant regression, then a summary matrix.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/loov/hrtime"
)

var testDurations = []time.Duration{
	1 * time.Microsecond,
	5 * time.Microsecond,
	10 * time.Microsecond,
	25 * time.Microsecond,
	50 * time.Microsecond,
	100 * time.Microsecond,
	250 * time.Microsecond,
	500 * time.Microsecond,
	1 * time.Millisecond,
	5 * time.Millisecond,
	10 * time.Millisecond,
}

func main() {
	n := flag.Int("n", 100, "samples per duration")
	buckets := flag.Int("buckets", 10, "histogram bucket count")
	flag.Parse()

	fmt.Fprintf(os.Stderr, "timerbench  os=%s arch=%s samples=%d\n\n",
		runtime.GOOS, runtime.GOARCH, *n)

	type result struct {
		requested time.Duration
		bench     *hrtime.Benchmark
		laps      []time.Duration
	}
	results := make([]result, len(testDurations))

	for i, d := range testDurations {
		b := hrtime.NewBenchmark(*n)
		for b.Next() {
			<-time.After(d)
		}
		laps := b.Laps()
		sort.Slice(laps, func(a, bb int) bool { return laps[a] < laps[bb] })
		results[i] = result{d, b, laps}
	}

	// Print histogram for the first duration (top to bottom) where the
	// overshoot is proportionally significant: over(p99) is between 50%
	// and 200% of the requested duration.
	for _, r := range results {
		p99 := r.laps[pctIdx(len(r.laps), 99)]
		over := p99 - r.requested
		if over >= r.requested/2 && over <= r.requested*2 {
			fmt.Printf("floor at %v (+%v over)\n", r.requested, over)
			fmt.Println(r.bench.Histogram(*buckets))
			break
		}
	}

	fmt.Println("summary")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "requested\tmin\tp50\tp90\tp99\tmax\tover(p99)")
	for _, r := range results {
		p99 := r.laps[pctIdx(len(r.laps), 99)]
		fmt.Fprintf(w, "%v\t%v\t%v\t%v\t%v\t%v\t+%v\n",
			r.requested,
			r.laps[0],
			r.laps[pctIdx(len(r.laps), 50)],
			r.laps[pctIdx(len(r.laps), 90)],
			p99,
			r.laps[len(r.laps)-1],
			p99-r.requested,
		)
	}
	w.Flush()
}

func pctIdx(n int, p float64) int {
	idx := int(math.Ceil(p/100.0*float64(n))) - 1
	if idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}
