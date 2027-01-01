namespace go;

using fmt = fmt_package;
using lib = GenericEmptyInterface.lib_package;
using GenericEmptyInterface;

partial class main_package {
// type E[T any] interface{}
// type A[K comparable, V any] any

partial struct node<T> {
    internal any value;
    internal ж<node<T>> next;
    internal slice<any> all;
    internal map<@string, any> by;
    internal Func<any, any> get;
}

partial interface getter<T> {
    T Get();
}

partial struct three {
}

internal static nint Get(this three _) { return 3; }

internal static any wrap<T>(T v) {
    v = v.ΔCopy();

    return (v).OrTypedNilOf();
}

internal static (T, bool) unwrap<T>(any e) {
    var (v, ok) = e._<T>(ᐧ, []);
    return (v.ΔCopy(), ok);
}

internal static @string kind<T>(any e) {
    switch (e.type()) {
    case null: {
        return "nil";
    }
    case {} Δv when Δv._<T>(out var v, []): {
        v = v.ΔCopy();
        return fmt.Sprint("T ", (v).OrTypedNilOf());
    }
    case nint v: {
        return "int";
    }
    case {} Δv when Δv._<any>(out var v): {
        return "other";
    }}

    return "never";
}

internal static nint count<T, C>(params variadic<C> cʗp) {
    var c = cʗp.sslice();

    return len(c);
}

internal static partial nint read(getter<nint> g) { return g.Get(); }

internal static any pick(bool b) {
    if (b) {
        return default;
    }

    return b;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object nextˢ = (@string)"next"u8;
private static readonly object heldˢ = (@string)"held"u8;
private static readonly object setˢ = (@string)"set"u8;

internal static partial void main() {
    any zero = default;
    fmt.Println(zero == nil, AreEqual(wrap<nint>(1), ((any)(nint)1)), AreEqual(wrap<@string>((@string)"a"), wrap<@string>((@string)"b")), AreEqual(wrap<nint>(1), ((any)(nint)1)));

    ref var n = ref heap<node<nint>>(new node<nint>(value: (nint)1, all: [(nint)1, (@string)"a", default, 2.5D], by: new map<@string, any>{["k"] = (nint)7}), out var Ꮡn);
    n.next = Ꮡ(new node<nint>(value: nextˢ));
    n.get = [GoFunc("main.func1")] (any e) => slice<any>([e]);
    n.all = append(n.all, (any)true, n.next.value);
    var evalᴛ1 = len(n.by);
    var evalᴛ2 = n.by["none"] == nil;
    var evalᴛ3 = n.get((nint)4);
    fmt.Println(n.value, n.next.value, n.all, evalᴛ1, n.by["k"], evalᴛ2, evalᴛ3);

    var (v, ok) = unwrap<nint>(n.value);
    var (s, no) = unwrap<@string>(n.value);
    fmt.Println(v, ok, s == ""u8, no);

    fmt.Println(kind<nint>(default), kind<nint>((nint)5), kind<@string>((nint)5), kind<@string>((@string)"x"), kind<@string>(2.5D));
    fmt.Println(count<nint, nint>(1, 2, 3), read(new three()), pick(true), pick(false));

    fmt.Println(alias(new box<nint>(4)), alias(Ꮡ(new box<@string>())), alias(new map<@string, nint>{["a"] = 1}), alias(new box<@string>()));

    any x = lib.Wrap<nint>(8);
    var h = new lib.Holder<@string>(V: heldˢ);
    fmt.Println(x, h.V, AreEqual(x, ((any)(nint)8)));

    var p = @new<any>();
    p.ValueSlot = (nint)6;
    var q = Ꮡn.Ꮡvalue;
    q.ValueSlot = setˢ;
    fmt.Printf("%v %v %T\n"u8, p.ValueSlot, n.value, p.ValueSlot);
}

partial struct box<T> {
    internal T v;
}
// type same[T any] = box[T]
// type pair[K comparable, V any] = map[K]V

internal static @string alias(any x) {
    switch (x.type()) {
    case box<nint> v: {
        return fmt.Sprint("box ", v.v);
    }
    case ж<box<@string>> v: {
        return "pointer";
    }
    case map<@string, nint> v: {
        return fmt.Sprint("map ", len(v));
    }}

    return "no";
}

} // end main_package
