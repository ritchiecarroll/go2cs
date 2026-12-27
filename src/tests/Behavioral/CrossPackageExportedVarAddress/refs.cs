namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using reflect = reflect_package;
using runtime = runtime_package;
using Δsync = sync_package;
using Δunicode = unicode_package;
using @unsafe = unsafe_package;
using static global::go.go.xpkgvar_package;
using lib = global::go.go.xpkgvar_package;
using xpkgvar = global::go.go.xpkgvar_package;

partial class main_package {

partial struct slot {
    internal @string name;
    internal ж<error> at;
}

internal static ж<error> held = Ꮡvar(static () => ref lib.Err);

internal static void store<T>(ref T p, T v) { assign(ref p, v); }
internal static void exchange<T>(ref T p, ref T q) { swap(ref p, ref q); }

internal static partial void references() {
    var p = Ꮡvar(static () => ref lib.Err);
    p.ValueSlot = errors.New("second");
    var (text, n) = lib.State();
    fmt.Println("an error:", lib.Err, text, n, p == Ꮡvar(static () => ref lib.Err), p == held);

    var q = Ꮡvar(static () => ref lib.Ptr);
    q.ValueSlot = Ꮡ(new lib.Node(N: 2));
    (q.ValueSlot).N++;
    (_, n) = lib.State();
    fmt.Println("a pointer:", lib.Ptr.N, n, q.ValueSlot == lib.Ptr);

    store(ref (Ꮡvar(static () => ref lib.NoErr)).DerefOrNull(), Δio.ErrNoProgress);
    store(ref (Ꮡvar(static () => ref lib.NoPtr)).DerefOrNull(), Ꮡ(new lib.Node(N: 4)));
    store(ref (Ꮡvar(static () => ref lib.Any)).DerefOrNull(), (any)(@string)("any"u8));
    store(ref (Ꮡvar(static () => ref lib.Iface)).DerefOrNull(), (lib.Namer)default);
    fmt.Println("nil and not:", lib.NoErr, lib.NoPtr.N, lib.Any, lib.Iface == nil);

    lib.Err = errors.New("third");
    fmt.Println("read:", p.ValueSlot, held.ValueSlot);

    var r = Ꮡvar(static () => ref lib.Lazy);
    r.ValueSlot = Ꮡ(new lib.Node(N: 41));
    (lib.ᏑOwn).ValueSlot = Ꮡ(new lib.Node(N: 5));
    var evalᴛ1 = lib.SameOwn(lib.ᏑOwn);
    fmt.Println("lazy, own:", lib.Lazy.N, lib.Own.N, evalᴛ1);

    (Ꮡvar(static () => ref Err)).ValueSlot = errors.New("dot");
    (ᏑOwn).ValueSlot = Ꮡ(new Node(N: 6));
    var evalᴛ2 = Ꮡvar(static () => ref Err) == p;
    var evalᴛ3 = ᏑOwn == lib.ᏑOwn;
    var evalᴛ4 = lib.SameOwn(ᏑOwn);
    fmt.Println("dot import:", lib.Err, Own.N, evalᴛ2, evalᴛ3, evalᴛ4);

    var slots = slice<slot>([new("a", Ꮡvar(static () => ref lib.Err)), new("b", Ꮡvar(static () => ref lib.NoErr))]);
    var evalᴛ5 = errors.New("slot");
    slots[0].at.ValueSlot = evalᴛ5;
    var kept = new map<ж<error>, @string>{[Ꮡvar(static () => ref lib.Err)] = "err", [Ꮡvar(static () => ref lib.NoErr)] = "no"};
    fmt.Println("held:", lib.Err, kept[p], kept[Ꮡvar(static () => ref NoErr)], len(kept));

    exchange(ref (Ꮡvar(static () => ref lib.Err)).DerefOrNull(), ref (Ꮡvar(static () => ref lib.NoErr)).DerefOrNull());
    fmt.Println("exchange:", lib.Err, lib.NoErr);

    var v = reflect.ValueOf(Ꮡvar(static () => ref lib.Err)).Elem();
    v.Set(reflect.ValueOf(errors.New("reflect")));
    var evalᴛ6 = v.CanSet();
    fmt.Println("reflect, unsafe:", lib.Err, evalᴛ6, @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(Ꮡvar(static () => ref lib.Err)));

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    var same = new slice<bool>(8);
    foreach (var i in range(len(same))) {
        Ꮡwg.Add(1);
        var sameʗ1 = same;
        goǃ([GoFunc("references.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            sameʗ1[i] = Ꮡvar(static () => ref lib.Any) == Ꮡvar(static () => ref Any);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    fmt.Println("goroutines:", same);

    var eof = Δio.EOF;
    var letter = Δunicode.Letter;
    nint rate = runtime.MemProfileRate;
    (Ꮡvar(static () => ref Δio.EOF)).ValueSlot = Δio.ErrClosedPipe;
    (Ꮡvar(static () => ref Δunicode.Letter)).ValueSlot = Δunicode.Digit;
    (Ꮡvar(static () => ref runtime.MemProfileRate)).Value = 4096;
    fmt.Println("library:", Δio.EOF, Δunicode.Letter == Δunicode.Digit, runtime.MemProfileRate);
    (Δio.EOF, Δunicode.Letter, runtime.MemProfileRate) = (eof, letter, rate);
    fmt.Println((Ꮡvar(static () => ref Δio.EOF)).ValueSlot, (Ꮡvar(static () => ref Δunicode.Letter)).ValueSlot == Δunicode.L);

    func([GoFunc("references.func2")] (ж<error> e) => {
        fmt.Println("argument:", e.ValueSlot);
    })(Ꮡvar(static () => ref lib.NoErr));
}

} // end main_package
