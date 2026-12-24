namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct handle /*num:uintptr*/;

partial struct pair {
    internal ж<nint> p;
    internal @string s;
}

partial struct node {
    internal @string name;
    internal ж<nint> p;
    internal ж<node> n;
    internal uintptr u;
    internal handle h;
    internal map<@string, nint> m;
    internal channel<nint> c;
    internal Func<nint> f;
    internal pair t;
    internal @string s;
    internal slice<nint> b;
    internal any i;
}

partial struct holder {
    internal ж<@unsafe.Pointer> slot;
}

internal static readonly ж<ж<nint>> Ꮡgp = new StaticBox<ж<nint>>(default(ж<nint>));
internal static ref ж<nint> gp => ref ((StaticBox<ж<nint>>)Ꮡgp).ValueSlot;
internal static readonly ж<uintptr> Ꮡgu = new StaticBox<uintptr>(default(uintptr));
internal static ref uintptr gu => ref ((StaticBox<uintptr>)Ꮡgu).ValueSlot;
internal static ж<@unsafe.Pointer> kept = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡgp));

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    var x = (uintptr)p;
    return (@unsafe.Pointer)((uintptr)(x ^ 0));
}

internal static partial void ops(@string name, ж<@unsafe.Pointer> w, @unsafe.Pointer v, @unsafe.Pointer v2, Func<@unsafe.Pointer, bool> @is) {
    runtime.GC();
    @unsafe.Pointer.StoreWord(w, v);
    fmt.Print(name, ": store ", @is(v), " load ", @unsafe.Pointer.LoadWord(w) == v);
    atomic.StorePointer(w, v2);
    fmt.Print(", atomic ", @is(v2), " ", atomic.LoadPointer(w) == v2);
    fmt.Print(", cas ", atomic.CompareAndSwapPointer(w, v2, v), " ", @is(v));
    fmt.Print(", swap ", atomic.SwapPointer(w, nil) == v, " ", @is(nil));
    fmt.Println(", nil", @unsafe.Pointer.LoadWord(w) == nil);
}

internal static ж<@unsafe.Pointer> slotOf(ж<node> x) { return @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡp)); }

internal static void through(ж<ж<nint>> p, ж<nint> v) {
    var w = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(p));
    @unsafe.Pointer.StoreWord(w, @unsafe.Pointer.FromPinnedBox(v));
}

internal static void main() {
    var (a, b) = (@new<nint>(), @new<nint>());
    @unsafe.Pointer va = @unsafe.Pointer.FromPinnedBox(a);
    @unsafe.Pointer vb = @unsafe.Pointer.FromPinnedBox(b);
    var x = Ꮡ(new node(name: "x"));
    ref var lp = ref heap<ж<nint>>(out var Ꮡlp);
    ref var lu = ref heap(new uintptr(), out var Ꮡlu);
    var e = new slice<ж<nint>>(3);

    ops("local", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡlp)), va, vb, [GoFunc("main.func1")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(Ꮡlp.ValueSlot) == v);
    ops("global", kept, va, vb, [GoFunc("main.func2")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(gp) == v);
    var eʗ1 = e;
    ops("element", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡ(e, 1))), va, vb, [GoFunc("main.func3")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(eʗ1[1]) == v);
    var xʗ1 = x;
    ops("field", slotOf(x), va, vb, [GoFunc("main.func4")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(xʗ1.p) == v);
    var xʗ2 = x;
    ops("field through a number", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡp)), va, vb, [GoFunc("main.func5")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(xʗ2.p) == v);
    var xʗ3 = x;
    ops("field of its own type", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡn)), @unsafe.Pointer.FromPinnedBox(x), @unsafe.Pointer.FromPinnedBox(@new<node>()), [GoFunc("main.func6")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(xʗ3.n) == v);
    var xʗ4 = x;
    ops("first word of a struct", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡt)), va, vb, [GoFunc("main.func7")] (@unsafe.Pointer v) => @unsafe.Pointer.FromPinnedBox(xʗ4.t.p) == v);
    ops("uintptr", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡlu)), va, vb, [GoFunc("main.func8")] (@unsafe.Pointer v) => Ꮡlu.Value == (uintptr)v);
    ops("uintptr global", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡgu)), va, vb, [GoFunc("main.func9")] (@unsafe.Pointer v) => gu == (uintptr)v);
    var xʗ5 = x;
    ops("uintptr field", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡu)), va, vb, [GoFunc("main.func10")] (@unsafe.Pointer v) => xʗ5.u == (uintptr)v);
    var xʗ6 = x;
    ops("uintptr field through a number", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡu)), va, vb, [GoFunc("main.func11")] (@unsafe.Pointer v) => xʗ6.u == (uintptr)v);
    var xʗ7 = x;
    ops("handle", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡh)), va, vb, [GoFunc("main.func12")] (@unsafe.Pointer v) => (uintptr)xʗ7.h == (uintptr)v);

    through(x.Ꮡp, a);
    fmt.Println("parameter:", x.p == a);
    var h = new holder(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡp)));
    @unsafe.Pointer.StoreWord(h.slot, vb);
    fmt.Println("held in a field:", x.p == b);
    
    var store = atomic.StorePointer;
    store(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡp)), va);
    fmt.Println("a func value:", x.p == a);
    var w = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡp));
    x.p = b;
    fmt.Println("read after a write to the variable:", @unsafe.Pointer.LoadWord(w) == vb, ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(w)) == b.Value);

    ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
    m = new map<@string, nint>{["k"] = 3};
    ref var c = ref heap<channel<nint>>(out var Ꮡc);
    c = new channel<nint>(4);
    ref var f = ref heap<Func<nint>>(out var Ꮡf);
    f = [GoFunc("main.func13")] nint () => 5;
    var (mw, cw, fw) = (@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡm)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡc)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡf)));
    fmt.Println("nil words:", @unsafe.Pointer.LoadWord(mw) == nil, @unsafe.Pointer.LoadWord(cw) == nil, @unsafe.Pointer.LoadWord(fw) == nil);
    @unsafe.Pointer.StoreWord(mw, ~Ꮡ(@unsafe.Pointer.OfWordValue(m)));
    @unsafe.Pointer.StoreWord(cw, ~Ꮡ(@unsafe.Pointer.OfWordValue(c)));
    @unsafe.Pointer.StoreWord(fw, ~Ꮡ(@unsafe.Pointer.OfFunc(f)));
    var evalᴛ1 = cap(x.c);
    var evalᴛ2 = x.f();
    fmt.Println("stored words:", x.m["k"], evalᴛ1, evalᴛ2, @unsafe.Pointer.LoadWord(mw) == nil, @unsafe.Pointer.LoadWord(cw) == nil, @unsafe.Pointer.LoadWord(fw) == nil);
    @unsafe.Pointer.StoreWord(mw, default);
    @unsafe.Pointer.StoreWord(cw, default);
    @unsafe.Pointer.StoreWord(fw, default);
    fmt.Println("stored nil:", x.m == nil, x.c == nil, x.f == nil);

    var (sw, bw, iw) = (@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡs)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡb)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡi)));
    fmt.Println("empty:", @unsafe.Pointer.LoadWord(sw) == nil, @unsafe.Pointer.LoadWord(bw) == nil, @unsafe.Pointer.LoadWord(iw) == nil);
    (x.s, x.b, x.i) = ("abc", slice<nint>([7, 8]), (nint)9);
    fmt.Println("set:", ~@unsafe.Pointer.To<byte>(@unsafe.Pointer.LoadWord(sw)), ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(bw)), @unsafe.Pointer.LoadWord(iw) == nil);
    fmt.Println(x.name);
}

} // end main_package
