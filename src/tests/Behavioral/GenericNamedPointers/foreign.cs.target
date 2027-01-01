global using Alias = go.GenericNamedPointers.lib_package.Ref<go.@string>;

namespace go;

using fmt = fmt_package;
using lib = GenericNamedPointers.lib_package;
using GenericNamedPointers;

partial class main_package {

partial struct point {
    internal nint x, y;
}

partial struct pointRef /*ж<point>*/;
partial struct own<T> /*ж<T>*/;

partial struct tree<T> {
    internal lib.Ref<tree<T>> left, right;
    internal T val;
}

internal static partial void walk<T>(this ref tree<T> t, Action<T> f) {
    if (t.left != nil) {
        ((ж<tree<T>>)(t.left)).walk(f);
    }
    f(t.val);
    if (t.right != nil) {
        ((ж<tree<T>>)(t.right)).walk(f);
    }
}

partial struct self<T> /*ж<self<T>>*/;

partial struct fun<T> /*ж<Func<T, T>>*/;

internal static ж<nint> pass(lib.Ref<nint> p) { return p; }

internal static nint variadic<T>(params variadic<lib.Ref<T>> psʗp) {
    var ps = psʗp.sslice();

    return len(ps);
}

internal static void fill<T>(ref lib.Holder<T> h, T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    h.Ref = Ꮡv;
    h.All = append(h.All, h.Ref, (lib.Ref<T>)(nil), (lib.Ref<T>)(Ꮡv));
}

internal static partial void foreign() {
    ref var r = ref heap<lib.Ref<nint>>(lib.New<nint>(3), out var Ꮡr);
    r.Value++;
    var evalᴛ1 = pass(r);
    fmt.Println(r.Value, evalᴛ1.Value);
    fmt.Printf("%T %T\n"u8, r, (any)((lib.Ref<slice<nint>>)nil));

    var s = lib.Swap<nint, @string>(new lib.PairRef<nint, @string>(Ꮡ(new lib.Pair<nint, @string>(First: 1, Second: "b"))));
    s.First += "!"u8;
    fmt.Println(s.First, s.Second, s.Value);
    fmt.Printf("%T\n"u8, s);

    var p = new pointRef(Ꮡ(new point(1, 2)));
    p.x = 10;
    var q = new lib.Ref<point>((ж<point>)p);
    q.Value.y = 20;
    fmt.Println(p.Value, q.Value);
    var o = new own<point>((ж<point>)p);
    o.Value.x++;
    fmt.Println(p.Value, (ж<point>)(o) == (ж<point>)(p));
    fmt.Printf("%T %T %T\n"u8, p, q, o);

    ref var str = ref heap<@string>("a", out var Ꮡstr);
    Alias a = Ꮡstr;
    a.Value += "b"u8;
    fmt.Println(str);

    var t = Ꮡ(new tree<nint>(val: 2));
    t.left = Ꮡ(new tree<nint>(val: 1));
    t.right = new lib.Ref<tree<nint>>(Ꮡ(new tree<nint>(val: 3)));
    t.walk([GoFunc("foreign.func1")] (nint v) => {
        fmt.Print(v, " ");
    });
    fmt.Println();

    lib.Holder<@string> h = default;
    fmt.Println(h.Ref == nil, len(h.All));
    fill(ref h, (@string)"z");
    fmt.Println(h.Ref.Value, len(h.All), h.All[0] == h.All[2], h.All[1] == nil);

    fmt.Println(lib.Core<lib.Ref<nint>, nint>(r), lib.Core<lib.Ref<point>, point>(q).y);
    lib.Store<lib.Ref<nint>, nint>(r, 8);
    fmt.Println(r.Value);

    ref var f = ref heap<float64>(1.5D, out var Ꮡf);
    var sum = new lib.Sum<float64>(Ꮡf);
    sum.Value *= 2D;
    fmt.Println(f);

    ref var one = ref heap<self<nint>>(out var Ꮡone);
    ref var two = ref heap<self<nint>>(out var Ꮡtwo);
    one = Ꮡtwo;
    two = Ꮡone;
    fmt.Println(one.ValueSlot == two, (one.ValueSlot).ValueSlot == one, one == two);

    ref var @double = ref heap<Func<nint, nint>>([GoFunc("foreign.func2")] (nint i) => 2 * i, out var Ꮡdouble);
    var fn = new fun<nint>(Ꮡdouble);
    fmt.Println(fn.ValueSlot(21));

    var evalᴛ2 = lib.New<nint>(1);
    fmt.Println(variadic(r, (lib.Ref<nint>)(nil), evalᴛ2));

    var seen = new map<any, nint>{};
    seen[r]++;
    seen[((lib.Ref<nint>)r)]++;
    seen[((ж<nint>)(r)).OrTypedNil()]++;
    fmt.Println(len(seen));

    var ch = new channel<lib.Ref<nint>>(1);
    ch.ᐸꟷ(r);
    fmt.Println(ᐸꟷ(ch).Value);
    var arr = new array<lib.Ref<nint>>(2){[1] = r};
    fmt.Println(arr[0] == nil, arr[1].Value, arr == new array<lib.Ref<nint>>(2){[1] = r});
    var pp = Ꮡr;
    (pp.ValueSlot).Value = 100;
    fmt.Println(r.Value, pp.ValueSlot == r);
    var new1 = @new<lib.Ref<nint>>();
    fmt.Println(new1.ValueSlot == nil);
    {
        var (v, okΔ1) = ((any)r)._<lib.Ref<nint>>(ᐧ); if (okΔ1) {
            fmt.Println("ref", v.Value);
        }
    }
    var (_, ok) = ((any)r)._<ж<nint>>(ᐧ);
    fmt.Println(ok);
}

} // end main_package
