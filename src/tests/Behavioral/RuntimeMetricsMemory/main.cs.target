namespace go;

using fmt = fmt_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using metrics = go.runtime.metrics_package;
using go.runtime;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static slice<slice<byte>> keep;
internal static slice<byte> small;

internal static map<@string, metrics.Value> read(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    var samples = new slice<metrics.Sample>(len(names));
    foreach (var (i, name) in range(names)) {
        samples[i].Name = name;
    }
    metrics.Read(samples);
    var values = new map<@string, metrics.Value>();
    foreach (var (_, s) in range(samples)) {
        values[s.Name] = s.Value;
    }
    return values;
}

internal static bool near(uint64 a, uint64 b) {
    const uint64 slack = /* 2 << 20 */ 2097152;
    return a > 0 && b > 0 && a <= b + slack && b <= a + slack;
}

internal static uint64 /*n*/ count(ref metrics.Float64Histogram h) {
    uint64 n = default;

    foreach (var (_, c) in range(h.Counts)) {
        n += c;
    }
    return n;
}

internal static nint /*wrong*/ often() {
    nint wrong = default;

    var samples = slice<metrics.Sample>([new(Name: "/memory/classes/heap/objects:bytes")]);
    ref var m = ref heap(new Δruntime.MemStats(), out var Ꮡm);
    uint64 last = default;

    for (nint i = 0; i < 200; i++) {
        for (nint j = 0; j < 5000; j++) {
            small = new slice<byte>(1024);
            metrics.Read(samples);
        }

        Δruntime.ReadMemStats(Ꮡm);

        if (m.TotalAlloc <= last || m.TotalAlloc > (uint64)1 << 40) {
            wrong++;
        }

        last = m.TotalAlloc;
    }

    return wrong;
}

internal static partial void main() {
    fmt.Println("rounds of many reads with a wrong count:", often());

    for (nint i = 0; i < 64; i++) {
        keep = append(keep, new slice<byte>((1 << 20)));
    }
    for (nint i = 0; i < 64; i++) {
        _ = appendꓸꓸꓸ(slice<byte>(default), makeꓸꓸꓸ<byte>((1 << 20)));
    }
    Δruntime.GC();

    @string objects = "/memory/classes/heap/objects:bytes";
    @string unused = "/memory/classes/heap/unused:bytes";
    @string free = "/memory/classes/heap/free:bytes";
    @string released = "/memory/classes/heap/released:bytes";
    @string total = "/memory/classes/total:bytes";
    @string allocs = "/gc/heap/allocs:bytes";
    @string frees = "/gc/heap/frees:bytes";
    @string live = "/gc/heap/live:bytes";
    @string goal = "/gc/heap/goal:bytes";
    @string cycles = "/gc/cycles/total:gc-cycles";
    @string forced = "/gc/cycles/forced:gc-cycles";
    @string auto = "/gc/cycles/automatic:gc-cycles";
    @string pauses = "/gc/pauses:seconds";
    @string threads = "/sched/threads/total:threads";

    ref var m = ref heap(new Δruntime.MemStats(), out var Ꮡm);
    Δruntime.ReadMemStats(Ꮡm);
    ref var v = ref heap<map<@string, metrics.Value>>(read(objects, unused, free, released, total, allocs, frees, live, goal, cycles, forced, auto, pauses, threads), out var Ꮡv);
    [GoFunc("main.func1")] uint64 u(@string name) => Ꮡv.ValueSlot[name].Uint64();

    fmt.Println("objects is HeapAlloc:", near(u(objects), m.HeapAlloc));
    fmt.Println("objects + unused is HeapInuse:", near(u(objects) + u(unused), m.HeapInuse));
    fmt.Println("allocs is TotalAlloc:", near(u(allocs), m.TotalAlloc));
    fmt.Println("allocs - frees is objects:", u(allocs) - u(frees) == u(objects));
    fmt.Println("total is Sys:", near(u(total), m.Sys));
    fmt.Println("the heap's four parts are HeapSys:", near(u(objects) + u(unused) + u(free) + u(released), m.HeapSys));
    fmt.Println("HeapIdle holds HeapReleased:", m.HeapIdle >= m.HeapReleased);
    fmt.Println("goal is NextGC:", u(goal) == m.NextGC, u(goal) > 0);
    fmt.Println("the 64 MiB kept are live:", u(live) >= (uint64)64 << 20, u(live) <= m.HeapSys);

    fmt.Println("cycles is NumGC:", u(cycles) == (uint64)m.NumGC, u(cycles) > 0);
    fmt.Println("forced is NumForcedGC:", u(forced) == (uint64)m.NumForcedGC, u(forced) == 1);
    fmt.Println("automatic is the rest:", u(auto) == u(cycles) - u(forced));
    fmt.Println("two pauses a cycle:", count(ref (v[pauses].Float64Histogram()).DerefOrNull()) >= 2 * u(cycles));

    var (n, ok) = Δruntime.ThreadCreateProfile(default);
    fmt.Println("threads:", u(threads) > 0, n > 0, ok);
    var records = new slice<Δruntime.StackRecord>(n + 16, () => new());
    (n, ok) = Δruntime.ThreadCreateProfile(records);
    fmt.Println("threads with room:", n > 0, ok);

    keep = default;
    debug.FreeOSMemory();
    Δruntime.ReadMemStats(Ꮡm);
    v = read(released, free, objects, unused);
    fmt.Println("released is HeapReleased:", near(u(released), m.HeapReleased));
    fmt.Println("released + free is HeapIdle:", near(u(released) + u(free), m.HeapIdle));
}

} // end main_package
