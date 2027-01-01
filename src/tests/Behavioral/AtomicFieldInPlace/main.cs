namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using @unsafe = unsafe_package;
using go.sync;

partial class main_package {

partial struct counters {
    internal atomic.Int64 hits;
    internal atomic.Bool on;
    internal atomic.Int32 small;
    internal atomic.Uint32 word;
    internal atomic.Uint64 big;
    internal atomic.Uintptr ptr;
}

partial struct mixed {
    internal atomic.Value any;
    internal atomic.Int64 uses;
}

partial struct server {
    internal @string name;
    internal counters stats;
    internal ж<server> next;
    internal Δsync.Mutex mu;
    internal atomic.Value any;
    internal mixed mixed;
}

partial struct embeds {
    /*embed*/ internal counters counters;
    internal @string label;
}

partial struct padded {
    internal byte flag;
    internal atomic.Int64 n;
    internal @string text;
}

partial struct box<T> {
    internal T value;
    internal atomic.Int32 uses;
}

internal static T get<T>(this ж<box<T>> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    Ꮡb.uses.Add(1);
    return b.value.ΔCopy();
}

internal static int64 hit(this ж<counters> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    return c.hits.Add(1);
}

internal static int64 hit(this ж<server> Ꮡs) { return Ꮡs.stats.hits.Add(1); }
internal static int64 hitNext(this ref server s) { return s.next.stats.hits.Add(1); }
internal static int64 through(ж<server> s) { return s.stats.hits.Add(1); }
internal static ж<server> newServer(@string name) { return Ꮡ(new server(name: name)); }
internal static ж<server> self(this ж<server> Ꮡs) { return Ꮡs; }

internal static partial void recovered(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        fmt.Println(what, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static int64 slow(int64 v) {
    runtime.Gosched();
    return v;
}

internal static int64 received(channel<int64> c) { return ᐸꟷ(c); }

internal static readonly ж<server> Ꮡglobal = new StaticBox<server>(default(server));
internal static ref server global => ref ((StaticBox<server>)Ꮡglobal).ValueSlot;
internal static ж<server> globalPointer = newServer("global pointer");

internal static void roots() {
    var s = newServer("a");
    s.next = newServer("b");
    fmt.Println("receiver", s.hit(), s.Ꮡstats.hit(), "parameter", through(s));
    fmt.Println("pointer local", s.stats.hits.Add(10), s.stats.hits.Load());
    fmt.Println("pointer field", s.next.stats.hits.Add(5), s.hitNext(), s.next.stats.hits.Load());
    fmt.Println("package variable", global.stats.hits.Add(3), global.stats.hits.Load(), globalPointer.stats.hits.Add(4), globalPointer.stats.hits.Load());
    fmt.Println("call result", s.self().stats.hits.Add(100), s.stats.hits.Load());

    ref var value = ref heap(new server(), out var Ꮡvalue);
    fmt.Println("value local", Ꮡvalue.Ꮡstats.Ꮡhits.Add(7), Ꮡvalue.hit(), Ꮡvalue.Ꮡstats.Ꮡhits.Load());

    var all = slice<server>([new(), new()]);
    var byName = new map<@string, ж<server>>{["x"] = s};
    ref var Δarray = ref heap<array<counters>>(new counters[]{}.array(2), out var Ꮡarray);
    fmt.Println("element", Ꮡ(all, 1).Ꮡstats.Ꮡhits.Add(2), Ꮡ(all, 1).Ꮡstats.Ꮡhits.Load(), byName["x"].stats.hits.Add(1000), Ꮡarray.at<counters>(1).Ꮡhits.Add(6), Ꮡarray.at<counters>(1).Ꮡhits.Load());

    var e = Ꮡ(new embeds(label: "e"));
    fmt.Println("promoted", e.of(embeds.Ꮡhits).Add(8), e.counters.hits.Load(), e.of(embeds.Ꮡcounters).hit());

    var p = Ꮡ(new padded(text: "t"));
    fmt.Println("beside others", p.n.Add(9), p.flag, p.text);

    var b = Ꮡ(new box<@string>(value: "generic"));
    fmt.Println(b.get(), b.get(), b.uses.Load());
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object firstˢ = (@string)"first"u8;
private static readonly object secondˢ = (@string)"second"u8;

internal static void kinds() {
    var (c, v) = (Ꮡ(new counters()), Ꮡ(new mixed()));
    c.on.Store(true);
    fmt.Println(c.on.Load(), c.on.Swap(false), c.on.CompareAndSwap(false, true), c.on.Load());
    fmt.Println(c.small.Add(-3), c.small.And(12), c.small.Or(2), c.small.Load());
    fmt.Println(c.word.Add(~(uint32)0), c.word.And(0xF0), c.word.Or(1), c.word.Load());
    fmt.Println(c.big.Add((uint64)1 << 40), c.big.Swap(5), c.big.CompareAndSwap(5, 6), c.big.CompareAndSwap(5, 7), c.big.Load());
    c.ptr.Store(77);
    fmt.Println(c.ptr.Load(), c.ptr.Add(1));
    fmt.Println(v.any.Load(), v.any.CompareAndSwap(default, firstˢ), v.any.Swap(secondˢ), v.any.Load());
    var vʗ1 = v;
    recovered("another type:", [GoFunc("kinds.func1")] () => {
        vʗ1.any.Store((nint)1);
    });
}

internal static partial void later() {
    var (first, second) = (newServer("first"), newServer("second"));
    ref var s = ref heap<ж<server>>(first, out var Ꮡs);

    var add = s.Ꮡstats.Ꮡhits.Add;
    var load = s.Ꮡstats.Ꮡhits.Load;
    s = second;
    add(1);
    fmt.Println("method value", load(), first.stats.hits.Load(), second.stats.hits.Load());

    var firstʗ1 = first;
    var secondʗ1 = second;
    func([GoFunc("later.func1")] () => { GoFrame ᒐ = default; try {
        ref var sΔ1 = ref heap<ж<server>>(firstʗ1, out var ᏑsΔ1);
        defer(ᏑsΔ1.ValueSlot.Ꮡstats.Ꮡhits.Add, (int64)10, ref ᒐ);
        defer([GoFunc("later.func1.1")] () => {
            ᏑsΔ1.ValueSlot.stats.hits.Add(100);
        }, ref ᒐ);
        ᏑsΔ1.ValueSlot = secondʗ1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("defer", first.stats.hits.Load(), second.stats.hits.Load());

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    s = first;
    s.next = Ꮡ(new server());
    goǃ([GoFunc("later.func2")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        Ꮡs.ValueSlot.stats.hits.Add(1000);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
    var done = new channel<bool>(0);
    s.any.Store((nint)1);
    var grow = s.Ꮡstats.Ꮡhits.Add;
    var growʗ1 = grow;
    goǃ(ᴛ1 => growʗ1(ᴛ1), (int64)10000);
    s = second;
    var doneʗ1 = done;
    var firstʗ2 = first;
    goǃ([GoFunc("later.func3")] () => {
        while (firstʗ2.stats.hits.Load() != 11011) {
            runtime.Gosched();
        }
        doneʗ1.ᐸꟷ(true);
    });
    ᐸꟷ(done);
    fmt.Println("go", first.stats.hits.Load(), second.stats.hits.Load());
}

internal static partial void arguments() {
    ref var s = ref heap<ж<server>>(newServer("args"), out var Ꮡs);
    var c = new channel<int64>(0);
    var cʗ1 = c;
    goǃ([GoFunc("arguments.func1")] () => {
        cʗ1.ᐸꟷ(4);
    });
    var evalᴛ1 = received(c);
    var evalᴛ2 = s.stats.hits.Add(evalᴛ1);
    var evalᴛ3 = slow(3);
    fmt.Println(evalᴛ2, s.stats.hits.Add(evalᴛ3), s.stats.hits.Load());

    var cʗ2 = c;
    goǃ([GoFunc("arguments.func2")] () => {
        cʗ2.ᐸꟷ(40);
    });
    var evalᴛ4 = ᐸꟷ(c);
    s.stats.hits.Store(evalᴛ4);
    var evalᴛ5 = s.stats.hits.Load();
    var evalᴛ6 = slow(40);
    var evalᴛ7 = slow(41);
    fmt.Println(evalᴛ5, s.stats.hits.CompareAndSwap(evalᴛ6, evalᴛ7), s.stats.hits.Load());

    var cʗ3 = c;
    goǃ([GoFunc("arguments.func3")] () => {
        cʗ3.ᐸꟷ(1);
        cʗ3.ᐸꟷ(2);
        cʗ3.ᐸꟷ(3);
    });
    var evalᴛ8 = received(c);
    s.stats.hits.Add(evalᴛ8);
    var cʗ4 = c;
    [GoFunc("arguments.func4")] int64 wait() => ᐸꟷ(cʗ4);
    var evalᴛ9 = wait();
    s.stats.hits.Add(evalᴛ9);
    var evalᴛ10 = received(c);
    if (s.stats.hits.Add(evalᴛ10) == 47) {
        fmt.Println("parked arguments", s.stats.hits.Load());
    }

    var kept = s;
    [GoFunc("arguments.func5")] int64 set() {
        Ꮡs.ValueSlot = newServer("other");
        return 1;
    }
    var evalᴛ11 = set();
    kept.stats.hits.Add(evalᴛ11);
    var evalᴛ12 = kept.stats.hits.Load();
    var evalᴛ13 = s.stats.hits.Load();
    fmt.Println(evalᴛ12, s.name, evalᴛ13);
}

internal static void closures(ж<server> s) {
    ref var value = ref heap(new server(), out var Ꮡvalue);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    var local = s;

    foreach (var _ᴛ1 in range(8)) {
        var localʗ1 = local;
        Ꮡwg.Go([GoFunc("closures.func1")] () => {
            foreach (var _ᴛ2 in range(1000)) {
                s.stats.hits.Add(1);
                localʗ1.stats.small.Add(1);
                Ꮡvalue.Ꮡstats.Ꮡhits.Add(1);
                global.stats.big.Add(1);
            }
        });
    }

    Ꮡwg.Wait();
    fmt.Println(s.stats.hits.Load(), local.stats.small.Load(), Ꮡvalue.Ꮡstats.Ꮡhits.Load(), global.stats.big.Load());
}

internal static void nils() {
    ж<server> s = default;
    var sʗ1 = s;
    recovered("nil pointer:", [GoFunc("nils.func1")] () => {
        sʗ1.stats.hits.Add(1);
    });
    var sʗ2 = s;
    recovered("nil receiver:", [GoFunc("nils.func2")] () => {
        sʗ2.hit();
    });
    recovered("nil next:", [GoFunc("nils.func3")] () => {
        newServer("x").next.stats.hits.Load();
    });
    recovered("nil parameter:", [GoFunc("nils.func4")] () => {
        through(nil);
    });
    var sʗ3 = s;
    recovered("nil method value:", [GoFunc("nils.func5")] () => {
        _ = (Func<int64, int64>)(sʗ3.Ꮡstats.Ꮡhits.Add);
    });
}

internal static void allocations() {
    var s = newServer("allocs");
    s.next = newServer("next");
    int64 total = default;

    foreach (var i in range(100)) {
        total += s.stats.hits.Add((int64)i) + s.next.stats.hits.Add(1);
    }

    fmt.Println("total", total);
}

partial struct inner {
    internal atomic.Int32 small;
    internal @unsafe.Pointer p;
    internal atomic.Int64 n;
    internal atomic.Uint32 last;
}

partial struct plain {
    internal bool flag;
    internal atomic.Int64 n;
    internal atomic.Int32 m;
}

partial struct outer {
    internal int32 k;
    internal inner @in;
    internal atomic.Int32 z;
    internal plain q;
}

partial struct flat {
    internal int32 k;
    internal atomic.Int32 z;
    internal plain q;
}

internal static void one⁔(/*this*/ ж<outer> Ꮡo) { Ꮡo.z.Add(1); }

internal static void two⁔(/*this*/ ж<outer> Ꮡo) {
    Ꮡo.Ꮡin.Ꮡn.Add(2);
    Ꮡo.Ꮡin.Ꮡlast.Store(3);
}

internal static void twoPlain⁔(/*this*/ ж<outer> Ꮡo) {
    Ꮡo.q.n.Add(4);
    Ꮡo.q.m.Store(5);
}

internal static ж<outer> it⁔(/*this*/ ж<outer> Ꮡo) { return Ꮡo; }

internal static void all(this ж<flat> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    f.z.Add(6);
    f.q.n.Add(7);
    f.k++;
}

internal static void one(ж<outer> o) { o.z.Add(10); }

internal static void two(ж<outer> o) {
    o.Ꮡin.Ꮡn.Add(20);
    o.Ꮡin.Ꮡsmall.Store(30);
}

internal static void twoPlain(ж<outer> o) { o.q.n.Add(40); }

internal static void flatOnly(ж<flat> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    f.q.m.Add(8);
}

internal static void overBytes() {
    var words = new slice<uint64>(20);
    var o = Ꮡ(words, 0).Reinterpret<uint64, outer>();
    o.one();
    o.two();
    o.twoPlain();
    one(o);
    two(o);
    twoPlain(o);
    var l = o.it();
    l.z.Add(100);
    l.Ꮡin.Ꮡn.Add(200);
    l.q.n.Add(400);
    fmt.Println("over bytes", l.z.Load(), l.Ꮡin.Ꮡn.Load(), l.q.n.Load());

    var f = Ꮡ(words, 14).Reinterpret<uint64, flat>();
    f.all();
    flatOnly(f);

    foreach (var (i, word) in range(words)) {
        if (word != 0) {
            fmt.Print(i, "=", word, " ");
        }
    }

    fmt.Println();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object valueˢ = (@string)"value"u8;

internal static void mixedFields(ж<server> s) {
    s.any.Store(valueˢ);
    s.Ꮡmixed.Ꮡany.Store((nint)1);
    fmt.Println("mixed", s.any.Load(), s.Ꮡmixed.Ꮡany.Load(), s.Ꮡmixed.Ꮡuses.Add(3), s.Ꮡmixed.Ꮡuses.Load());
}

internal static void main() {
    roots();
    kinds();
    later();
    arguments();
    closures(newServer("shared"));
    nils();
    allocations();
    overBytes();
    mixedFields(newServer("mixed"));
}

} // end main_package
