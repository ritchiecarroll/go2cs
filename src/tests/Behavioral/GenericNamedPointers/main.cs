namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct pair {
    internal nint a, b;
}

partial struct @ref<T> /*ж<T>*/;

partial struct pairRef /*ж<pair>*/;
partial struct again<T> /*ж<T>*/;

partial interface num<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial struct count<N> /*ж<N>*/
    where N : /* num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new();

partial struct tagged<K, V> /*ж<V>*/;

partial struct list<T> /*ж<slice<T>>*/;
partial struct table<K, V> /*ж<map<K, V>>*/;
/*[3]*/ partial struct block<T> /*ж<array<T>>*/;

partial struct node<T> {
    internal T val;
    internal link<T> next;
}

partial struct link<T> /*ж<node<T>>*/;

internal static T /*total*/ sum<T>(link<T> head)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    T total = builtin.GoZero<T>();

    for (var p = head; p != nil; p = p.next) {
        total += p.val;
    }

    return total;
}

internal static void set<T>(@ref<T> p, T v) { assign(ref p.ValueSlot, v); }

internal static (T v, bool ok) get<T>(@ref<T> p) {
    T v = builtin.GoZero<T>();

    if (p == nil) {
        return (v, false);
    }

    return (p.ValueSlot.ΔCopy(), true);
}

internal static N bump<N>(count<N> c)
    where N : /* num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    c.ValueSlot += builtin.ConvertToType<N>(2);
    return c.ValueSlot;
}

internal partial struct local_ptr<T> /*ж<nint>*/;

internal static any local<T>() {
    return (local_ptr<T>)nil;
}

internal partial struct localLive_ptr<T> /*ж<nint>*/;

internal static any localLive<T>(ж<nint> n) {
    return new localLive_ptr<T>(n);
}

internal partial struct named_pt<T> /*ж<T>*/;

internal static (any, T) named<T>(T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var p = new named_pt<T>(Ꮡv);
    assign(ref p.ValueSlot, v);
    named_pt<T> q = p;
    return (q, q.ValueSlot.ΔCopy());
}

internal partial struct inner_entry<K, V> /*dyn*/ {
    internal K k;
    internal V v;
}

internal partial struct inner_ep<K, V> /*ж<inner_entry<K, V>>*/;

internal static @string inner<K, V>(K k, V v) {
    ref var e = ref heap<inner_entry<K, V>>(new inner_entry<K, V>(k.ΔCopy(), v.ΔCopy()), out var Ꮡe);
    var p = new inner_ep<K, V>(Ꮡe);
    assign(ref p.v, v);
    return fmt.Sprintf("%v %v %T"u8, (p.k.ΔCopy()).OrTypedNilOf(), (p.v.ΔCopy()).OrTypedNilOf(), p);
}

partial struct box<T> {
    internal T v;
}

internal partial struct typed_vp<T> /*ж<T>*/;

internal static any typed<T>(this ж<box<T>> Ꮡb) {
    return new typed_vp<T>(Ꮡb.Ꮡv);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string strˢ = "str"u8;

internal static void main() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    var p = new @ref<nint>(Ꮡx);
    set(p, 5);
    fmt.Println(x, p.Value, p == new @ref<nint>(Ꮡx), p != nil);
    var (ᴛ4, ᴛ5) = get(p);
    fmt.Println(ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7) = get((@ref<@string>)nil);
    fmt.Println(ᴛ6, ᴛ7);
    fmt.Printf("%T %T\n"u8, p, (@ref<@string>)nil);

    var pr = new pairRef(Ꮡ(new pair(1, 2)));
    pr.a = 7;
    fmt.Println(pr.a, pr.b, pr.Value);
    fmt.Printf("%T\n"u8, pr);
    var ag = new again<pair>((ж<pair>)pr);
    ag.Value.b = 9;
    fmt.Println(pr.Value, (ж<pair>)(ag) == (ж<pair>)(pr));
    fmt.Printf("%T\n"u8, ag);

    ref var n = ref heap<int64>((int64)40, out var Ꮡn);
    fmt.Println(bump(new count<int64>(Ꮡn)), n);
    fmt.Printf("%T\n"u8, new count<int64>(Ꮡn));

    ref var s = ref heap<@string>("v", out var Ꮡs);
    var t = new tagged<nint, @string>(Ꮡs);
    t.Value += "w"u8;
    fmt.Println(s);
    fmt.Printf("%T\n"u8, t);

    ref var xs = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡxs);
    var l = new list<nint>(Ꮡxs);
    l.ValueSlot = append(l.ValueSlot, (nint)3);
    (l.ValueSlot)[0] = 10;
    fmt.Println(xs, len(l.ValueSlot));
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{}, out var Ꮡm);
    var tb = new table<@string, nint>(Ꮡm);
    (tb.ValueSlot)["a"] = 1;
    fmt.Println(m, len(tb.ValueSlot));
    ref var arr = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡarr);
    var bl = new block<nint>(Ꮡarr);
    bl.Value[1] = 20;
    foreach (var (i, vΔ1) in range(bl.Value)) {
        fmt.Print(i, "=", vΔ1, " ");
    }
    fmt.Println(arr, /* len(bl) */ (nint)3, bl.Value[1..]);
    fmt.Printf("%T %T %T\n"u8, l, tb, bl);

    link<nint> head = default;
    for (nint iᴛ1 = 1; iᴛ1 <= 4; iᴛ1++) {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = iᴛ1;
        head = Ꮡ(new node<nint>(i, head));
        iᴛ1 = i;
    }
    fmt.Println(sum(head), head.next.val);
    fmt.Printf("%T\n"u8, head);

    fmt.Println(AreEqual(local<nint>(), local<nint>()), AreEqual(local<nint>(), local<@string>()));
    fmt.Println(AreEqual(localLive<nint>(Ꮡx), localLive<nint>(Ꮡx)), AreEqual(localLive<nint>(Ꮡx), localLive<@string>(Ꮡx)));
    fmt.Printf("%T %T\n"u8, local<nint>(), local<@string>());
    var (a, v) = named(strˢ);
    fmt.Printf("%T %v\n"u8, a, v);
    fmt.Println(inner((@string)"k", 2.5D));
    fmt.Printf("%T %T\n"u8, (Ꮡ(new box<nint>(3))).typed(), (Ꮡ(new box<@string>("x"))).typed());

    switch (((any)p).type()) {
    case ж<nint>: {
        fmt.Println("*int");
        break;
    }
    case @ref<@string>: {
        fmt.Println("ref[string]");
        break;
    }
    case @ref<nint>: {
        fmt.Println("ref[int]");
        break;
    }}

    var rt = reflect.TypeOf(p);
    fmt.Println(rt, rt.Name(), rt.Kind(), rt.Elem(), reflect.TypeOf(pr).Name(), reflect.TypeOf(local<nint>()).Name());
    var rv = reflect.ValueOf(p);
    rv.Elem().SetInt(77);
    var evalᴛ1 = reflect.Zero(rt);
    var evalᴛ2 = evalᴛ1.IsNil();
    fmt.Println(x, evalᴛ2);

    var keys = new map<@ref<nint>, @string>{[p] = "p", [default] = "nil"};
    fmt.Println(keys[new @ref<nint>(Ꮡx)], keys[default], len(keys));
    var ps = slice<@ref<nint>>([p, default]);
    foreach (var (_, e) in range(ps)) {
        fmt.Print(e == nil, " ");
    }
    fmt.Println();
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        @ref<nint> z = default;
        z.Value = 1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    foreign();
    unnamed();
}

} // end main_package
