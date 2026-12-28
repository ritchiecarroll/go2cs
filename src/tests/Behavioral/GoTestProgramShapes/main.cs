namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct quiet {
    internal nint n;
}

internal static void _ᴛ1(this quiet _) { }
internal static void _ᴛ2(this ref quiet _) { }
internal static void _ᴛ3(this quiet q, nint n) { throw panic("never called"); }
internal static nint Len(this quiet q) { return q.n; }

internal static void blank() {
    var q = new quiet(3);
    _ = q;
    _ = q.Len();
    nint n = 4;
    _ = n;
    fmt.Println(q.Len(), n);
}

partial struct words /*[]@string*/;

partial struct generic<T> /*[]T*/;

internal static generic<T> same<T>(generic<T> g) { return g; }

internal static void appends() {
    var w = new words(new @string[]{"a", "b"}.slice());
    var x = w;
    x[0] = "shared";
    words none = default;
    fmt.Printf("%v %T %v %v\n"u8, w, w, none == nil, len(new words(new @string[]{}.slice())));
    fmt.Println(same<nint>(new generic<nint>(new nint[]{1, 2}.slice())), append(w, (@string)"c"));
}

partial struct truth /*bool*/;

internal static @string labels(any i, fmt.Stringer j) {
    nint n = 1;

    switch (ᐧ) {
    case {} when AreEqual(i, true): {
        return "i";
    }
    case {} when (n > 1) || (AreEqual(((any)(n == 2)), true)): {
        return "n";
    }
    case {} when j == nil && n == 1: {
        return "nil";
    }}

    return "none";
}

internal static @string initialized() {
    var i = (any)true;
    switch (ᐧ) {
    case {} when AreEqual(i, true): {
        return "true";
    }
    default: {
        return "default";
    }}

}

internal partial struct fields_type<T> /*dyn*/ {
    internal T a, b;
}

internal partial struct fields_typeᴛ1<T> /*dyn*/ {
    internal array<T> f = new(2);
}

internal static @string fields<T>(any x) {
    switch (x.type()) {
    case {} Δv when Δv._<T>(out var v, []): {
        v = v.ΔCopy();
        return fmt.Sprint("T ", (v).OrTypedNilOf());
    }
    case {} Δv when Δv._<fields_type<T>>(out var v): {
        v = v.ΔClone();
        return fmt.Sprint("two ", (v.a.ΔCopy()).OrTypedNilOf(), (v.b.ΔCopy()).OrTypedNilOf());
    }}

    var (_, ok) = x._<fields_typeᴛ1<T>>(ᐧ);
    return fmt.Sprint("other ", ok);
}

internal partial struct localPointer_ptr<T> /*ж<nint>*/;

internal static nint localPointer<T>(T v) {
    ref var n = ref heap<nint>(3, out var Ꮡn);
    localPointer_ptr<T> p = Ꮡn;
    p.Value++;
    return n;
}

internal partial struct main_x /*dyn*/ {
    internal nint a, b;
}

internal partial struct main_xᴛ1 /*dyn*/ {
    internal @string a, b;
}

internal partial struct main_xᴛ2 /*dyn*/ {
    internal array<bool> f = new(2);
}

internal static void main() {
    fmt.Println(localPointer((@string)"a"));
    blank();
    appends();
    fmt.Println(labels(true, default), labels(false, default), labels((nint)1, default), labels((truth)true, default), initialized());
    fmt.Println(fields<nint>((nint)1), fields<nint>(new main_x(1, 2)), fields<nint>(new main_xᴛ1("x", "y")),
        fields<@string>(new main_xᴛ1("x", "y")), fields<bool>(new main_xᴛ2()));
    calls();
}

} // end main_package
