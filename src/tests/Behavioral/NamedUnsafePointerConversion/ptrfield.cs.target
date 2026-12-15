global using pointer = go.go.namedunsafeptr.spl_package.Ptr;

namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using spl = global::go.go.namedunsafeptr.spl_package;
using sync;

partial class main_package {

partial struct lazyNode {
    internal nint n;
    internal ж<lazyNode> nested;
}

internal static ж<lazyNode> getNested(this ж<lazyNode> Ꮡx) {
    ref var rv = ref heap<ж<lazyNode>>(out var Ꮡrv);
    spl.LoadPtr(new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡnested)), new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡrv)));
    return rv;
}

internal static ж<lazyNode> getNestedAcrossGC(this ж<lazyNode> Ꮡx) {
    ref var rv = ref heap<ж<lazyNode>>(out var Ꮡrv);
    pointer field = new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡnested));
    churn();
    spl.LoadPtr(field, new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡrv)));
    return rv;
}

internal static ж<lazyNode> initNested(this ж<lazyNode> Ꮡx, ж<lazyNode> vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    spl.InitPtr(new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡnested)), new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡv)));
    return v;
}

internal static readonly ж<atomic.Int32> Ꮡfinalized = new StaticBox<atomic.Int32>(default(atomic.Int32));
internal static ref atomic.Int32 finalized => ref ((StaticBox<atomic.Int32>)Ꮡfinalized).ValueSlot;

internal static pointer mintNestedField(ж<lazyNode> v) {
    var x = Ꮡ(new lazyNode(n: 6));
    x.initNested(v);
    runtime.SetFinalizer(x.OrTypedNil(), [GoFunc("mintNestedField.func1")] (ж<lazyNode> _) => {
        Ꮡfinalized.Add(1);
    });
    return new pointer(@unsafe.Pointer.FromPinnedBox(x.Ꮡnested));
}

internal static stringptr mintWatched(nint n) {
    var c = Ꮡ(new cell(n: n));
    runtime.SetFinalizer(c.OrTypedNil(), [GoFunc("mintWatched.func1")] (ж<cell> _) => {
        Ꮡfinalized.Add(1);
    });
    return new stringptr(@unsafe.Pointer.FromPinnedBox(c));
}

internal static void ptrFieldArm() {
    var x = Ꮡ(new lazyNode(n: 1, nested: Ꮡ(new lazyNode(n: 2))));
    var got = x.getNested();
    fmt.Println("ptrfield load", got.n, got == x.nested);

    var y = Ꮡ(new lazyNode(n: 3));
    var (c, d) = (Ꮡ(new lazyNode(n: 4)), Ꮡ(new lazyNode(n: 5)));
    var w = y.initNested(c);
    fmt.Println("ptrfield init empty", y.nested == c, w == c);
    w = y.initNested(d);
    fmt.Println("ptrfield init set", y.nested == c, w == c, w.n);
    runtime.GC();
    var r = y.getNestedAcrossGC();
    fmt.Println("ptrfield after GC", r == c, r.n);

    pointer field = mintNestedField(c);
    var cells = new slice<stringptr>(64);
    foreach (var i in range(len(cells))) {
        cells[i] = mintWatched(i);
    }
    for (nint i = 0; i < 3; i++) {
        churn();
    }
    nint lost = 0;
    foreach (var (i, p) in range(cells)) {
        if ((@unsafe.Pointer.To<cell>(p)).Value.n != i) {
            lost++;
        }
    }
    fmt.Println("ptrfield cells", lost, "finalized", Ꮡfinalized.Load());
    ref var rv = ref heap<ж<lazyNode>>(out var Ꮡrv);
    spl.LoadPtr(field, new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡrv)));
    fmt.Println("ptrfield only reference", rv == c, "finalized", Ꮡfinalized.Load());
    runtime.KeepAlive(field);
    runtime.KeepAlive(cells);

    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡup))), @unsafe.Pointer.FromPinnedBox(d));
    ref var u = ref heap<uintptr>((uintptr)42, out var Ꮡu);
    (@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡu)))).Value = 43;
    ref var q = ref heap<spl.Ptr>(out var Ꮡq);
    (@unsafe.Pointer.To<spl.Ptr>((@unsafe.Pointer)new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡq)))).Value = new spl.Ptr(@unsafe.Pointer.FromPinnedBox(c));
    fmt.Println("ptrfield pointees", (@unsafe.Pointer.To<lazyNode>(up)).Value.n, u, (@unsafe.Pointer.To<lazyNode>(q)).Value.n);
}

} // end main_package
