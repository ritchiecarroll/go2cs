// testing.Benchmark in an ordinary program: the counts and the timer of B, sub-benchmarks, parallel benchmarks, B.Loop, what a
// benchmark that fails returns, and the methods of BenchmarkResult.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func panics(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics:", r)
		}
	}()

	f()
	fmt.Println(name, "does not panic")
}

func results() {
	r := testing.BenchmarkResult{N: 100, T: 240 * time.Nanosecond}
	fmt.Printf("%q %d\n", r.String(), r.NsPerOp())

	r = testing.BenchmarkResult{
		N: 7, T: 123456789, Bytes: 4096, MemAllocs: 21, MemBytes: 7000,
		Extra: map[string]float64{"z/op": 1e-5, "a/op": 12.3456},
	}
	fmt.Printf("%q %q\n", r.String(), r.MemString())
	fmt.Println(r, r.AllocsPerOp(), r.AllocedBytesPerOp())

	r.Extra["ns/op"], r.Extra["MB/s"], r.Extra["allocs/op"], r.Extra["B/op"] = 5, 2.5, 9, 11
	fmt.Println(r, r.NsPerOp(), r.AllocsPerOp(), r.AllocedBytesPerOp())

	panics("a comparison of two results", func() { fmt.Println(any(r) == any(r)) })
}

func timer() {
	var counts []int

	r := testing.Benchmark(func(b *testing.B) {
		counts = append(counts, b.N)
		b.StopTimer()
		time.Sleep(400 * time.Millisecond)
		b.StartTimer()

		for i := 0; i < b.N; i++ {
			time.Sleep(20 * time.Millisecond)
		}

		b.SetBytes(3)
		b.ReportMetric(float64(b.N), "rounds")
	})
	fmt.Println(counts, r.N, r.Bytes, r.Extra, r.NsPerOp() >= 20e6, r.NsPerOp() < 120e6)

	r = testing.Benchmark(func(b *testing.B) {
		time.Sleep(400 * time.Millisecond)
		b.ReportMetric(1, "gone")
		b.ResetTimer()
	})
	fmt.Println(r.T < 100*time.Millisecond, r.Extra)
}

func loop() {
	runs, rounds := 0, 0

	r := testing.Benchmark(func(b *testing.B) {
		runs++

		for b.Loop() {
			rounds++
		}
	})
	fmt.Println(runs, rounds, r.N)

	r = testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
		}

		fmt.Println("not reached")
	})
	fmt.Println(r.N)
}

func sub() {
	outer := 0

	r := testing.Benchmark(func(b *testing.B) {
		outer++

		a := b.Run("a", func(b *testing.B) {
			b.SetBytes(8)
			b.ReportMetric(100, "ns/op")
			b.ReportMetric(3, "allocs/op")
			b.ReportMetric(5, "B/op")
		})
		c := b.Run("c", func(b *testing.B) {
			b.SetBytes(4)
			b.ReportMetric(50, "ns/op")
			b.ReportMetric(1, "allocs/op")
			b.ReportMetric(6, "B/op")
		})
		fmt.Println(a, c, b.N, b.Failed())
	})
	fmt.Println(outer, r)

	testing.Benchmark(func(b *testing.B) {
		fmt.Println(b.Run("skips", func(b *testing.B) { b.Skip("skipped") }), b.Failed(), b.Skipped())
		fmt.Println(b.Run("fails", func(b *testing.B) { b.Error("failed") }), b.Failed())
	})
}

func parallel() {
	var rounds, workers atomic.Int64

	r := testing.Benchmark(func(b *testing.B) {
		rounds.Store(0)
		workers.Store(0)
		b.SetParallelism(3)
		b.RunParallel(func(pb *testing.PB) {
			workers.Add(1)

			for pb.Next() {
				rounds.Add(1)
			}
		})
	})
	fmt.Println(r.N, rounds.Load(), workers.Load()%3, workers.Load() > 0)

	r = testing.Benchmark(func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {})
		fmt.Println("not reached")
	})
	fmt.Println(r.N)
}

func ends() {
	runs := 0
	fails := testing.Benchmark(func(b *testing.B) { runs++; b.Fatal("failed") })
	skips := testing.Benchmark(func(b *testing.B) { runs++; b.SkipNow() })
	fmt.Println(runs, fails.N, skips.N)
}

func common() {
	var order []string
	var dir string
	os.Setenv("GO2CS_BENCHMARK", "before")
	wd, _ := os.Getwd()

	testing.Benchmark(func(b *testing.B) {
		if dir != "" {
			return
		}

		ctx := b.Context()
		dir = b.TempDir()
		info, err := os.Stat(b.TempDir())
		fmt.Println(info.IsDir(), err, ctx.Err())
		b.Setenv("GO2CS_BENCHMARK", "in")
		b.Chdir(dir)
		b.Cleanup(func() { order = append(order, "first", fmt.Sprint(errors.Is(ctx.Err(), context.Canceled))) })
		b.Cleanup(func() { order = append(order, "second") })
		order = append(order, os.Getenv("GO2CS_BENCHMARK"))
	})

	_, err := os.Stat(dir)
	now, _ := os.Getwd()
	fmt.Println(order, os.IsNotExist(err), os.Getenv("GO2CS_BENCHMARK"), now == wd)

	panics("a metric without a unit", func() { new(testing.B).ReportMetric(1, "") })
	panics("a unit with a space", func() { new(testing.B).ReportMetric(1, "a b") })
}

func main() {
	panics("a log before testing.Init", func() { new(testing.B).Log("x") })
	testing.Init()

	if err := flag.Set("test.benchtime", "3x"); err != nil {
		fmt.Println(err)
	}

	results()
	timer()
	loop()
	sub()
	parallel()
	ends()
	common()
}
