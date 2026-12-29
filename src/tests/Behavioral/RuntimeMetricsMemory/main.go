// RuntimeMetricsMemory: runtime/metrics.Read and runtime.ReadMemStats describe one heap, so what one of
// them measures the other has to measure too. A program that serves its memory with a metrics client reads
// runtime/metrics, and a number that is 0 there is a silent wrong answer.
package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
)

var keep [][]byte

func read(names ...string) map[string]metrics.Value {
	samples := make([]metrics.Sample, len(names))
	for i, name := range names {
		samples[i].Name = name
	}
	metrics.Read(samples)
	values := make(map[string]metrics.Value)
	for _, s := range samples {
		values[s.Name] = s.Value
	}
	return values
}

// near reports whether two readings taken one after the other are of one quantity.
func near(a, b uint64) bool {
	const slack = 2 << 20
	return a > 0 && b > 0 && a <= b+slack && b <= a+slack
}

func count(h *metrics.Float64Histogram) (n uint64) {
	for _, c := range h.Counts {
		n += c
	}
	return n
}

func main() {
	for i := 0; i < 64; i++ {
		keep = append(keep, make([]byte, 1<<20))
	}
	for i := 0; i < 64; i++ {
		_ = append([]byte(nil), make([]byte, 1<<20)...)
	}
	runtime.GC()

	const (
		objects  = "/memory/classes/heap/objects:bytes"
		unused   = "/memory/classes/heap/unused:bytes"
		free     = "/memory/classes/heap/free:bytes"
		released = "/memory/classes/heap/released:bytes"
		total    = "/memory/classes/total:bytes"
		allocs   = "/gc/heap/allocs:bytes"
		frees    = "/gc/heap/frees:bytes"
		live     = "/gc/heap/live:bytes"
		goal     = "/gc/heap/goal:bytes"
		cycles   = "/gc/cycles/total:gc-cycles"
		forced   = "/gc/cycles/forced:gc-cycles"
		auto     = "/gc/cycles/automatic:gc-cycles"
		pauses   = "/gc/pauses:seconds"
		threads  = "/sched/threads/total:threads"
	)

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	v := read(objects, unused, free, released, total, allocs, frees, live, goal, cycles, forced, auto, pauses, threads)
	u := func(name string) uint64 { return v[name].Uint64() }

	fmt.Println("objects is HeapAlloc:", near(u(objects), m.HeapAlloc))
	fmt.Println("objects + unused is HeapInuse:", near(u(objects)+u(unused), m.HeapInuse))
	fmt.Println("allocs is TotalAlloc:", near(u(allocs), m.TotalAlloc))
	fmt.Println("allocs - frees is objects:", u(allocs)-u(frees) == u(objects))
	fmt.Println("total is Sys:", near(u(total), m.Sys))
	fmt.Println("the heap's four parts are HeapSys:", near(u(objects)+u(unused)+u(free)+u(released), m.HeapSys))
	fmt.Println("HeapIdle holds HeapReleased:", m.HeapIdle >= m.HeapReleased)
	fmt.Println("goal is NextGC:", u(goal) == m.NextGC, u(goal) > 0)
	fmt.Println("the 64 MiB kept are live:", u(live) >= 64<<20, u(live) <= m.HeapSys)

	fmt.Println("cycles is NumGC:", u(cycles) == uint64(m.NumGC), u(cycles) > 0)
	fmt.Println("forced is NumForcedGC:", u(forced) == uint64(m.NumForcedGC), u(forced) == 1)
	fmt.Println("automatic is the rest:", u(auto) == u(cycles)-u(forced))
	fmt.Println("two pauses a cycle:", count(v[pauses].Float64Histogram()) >= 2*u(cycles))

	n, ok := runtime.ThreadCreateProfile(nil)
	fmt.Println("threads:", u(threads) > 0, n > 0, ok)
	records := make([]runtime.StackRecord, n+16)
	n, ok = runtime.ThreadCreateProfile(records)
	fmt.Println("threads with room:", n > 0, ok)

	// What the heap gives back to the system shows on both surfaces.
	keep = nil
	debug.FreeOSMemory()
	runtime.ReadMemStats(&m)
	v = read(released, free, objects, unused)
	fmt.Println("released is HeapReleased:", near(u(released), m.HeapReleased))
	fmt.Println("released + free is HeapIdle:", near(u(released)+u(free), m.HeapIdle))
}
