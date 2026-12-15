global using pointer = go.go.namedunsafeptr.spl_package.Ptr;

namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using spl = global::go.go.namedunsafeptr.spl_package;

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
    runtime.GC();
    spl.LoadPtr(field, new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡrv)));
    return rv;
}

internal static ж<lazyNode> initNested(this ж<lazyNode> Ꮡx, ж<lazyNode> vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    spl.InitPtr(new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡnested)), new pointer(@unsafe.Pointer.FromPinnedBox(Ꮡv)));
    return v;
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

    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡup))), @unsafe.Pointer.FromPinnedBox(d));
    ref var u = ref heap<uintptr>((uintptr)42, out var Ꮡu);
    (@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡu)))).Value = 43;
    ref var q = ref heap<spl.Ptr>(out var Ꮡq);
    (@unsafe.Pointer.To<spl.Ptr>((@unsafe.Pointer)new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡq)))).Value = new spl.Ptr(@unsafe.Pointer.FromPinnedBox(c));
    fmt.Println("ptrfield pointees", (@unsafe.Pointer.To<lazyNode>(up)).Value.n, u, (@unsafe.Pointer.To<lazyNode>(q)).Value.n);
}

} // end main_package
