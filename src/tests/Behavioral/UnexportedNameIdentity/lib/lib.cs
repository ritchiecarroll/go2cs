namespace go.UnexportedNameIdentity;

using reflect = reflect_package;

partial class lib_package {

partial interface Sealed {
    @string Dec();
    @string seal();
}

partial interface Only {
    @string seal();
}

partial interface Marker {
    void mark();
}

partial interface Numbered {
    (nint, error) number(nint _);
}

partial struct V {
    public @string Name;
}

public static readonly ж<nint> ᏑMarks = new StaticBox<nint>(default(nint));
public static ref nint Marks => ref ((StaticBox<nint>)ᏑMarks).ValueSlot;

internal static @string Dec⁔(/*this*/ V v) { return "dec "u8 + v.Name; }
internal static @string seal⁔(/*this*/ V v) { return "lib "u8 + v.Name; }
internal static void mark⁔(/*this*/ V v) { Marks++; }
internal static (nint, error) number⁔(/*this*/ V v, nint n) { return (n, default); }

partial struct Counter {
    public nint N;
}

internal static @string Dec⁔(/*this*/ ref Counter c) { return "counter"; }

internal static @string seal⁔(/*this*/ ref Counter c) {
    c.N++;
    return "lib counter";
}

partial struct Holder {
    /*embed*/ public Sealed Sealed;
}

public static partial @string Seal(Sealed s) {
    var bound = s.seal;
    return s.seal() + ", "u8 + bound() + ", "u8 + ((Func<Sealed, @string>)([GoWrapper("Sealed.seal")] (p0) => builtin.wrapperRecv(p0).seal()))(s);
}

public static partial @string SealOnly(Only o) { return o.seal(); }

public static partial nint Number(Numbered n) {
    var (value, _) = n.number(3);
    return value;
}

public static partial nint Mark(Marker m) {
    Marks = 0;
    m.mark();
    return Marks;
}

public static partial @string Ask(any value) {
    @string result = "no";
    if (value._<Sealed>(out var s)) {
        result = s.seal();
    }
    if (value._<Only>(out var o)) {
        result += ", "u8 + o.seal();
    }
    switch (value.type()) {
    case {} Δeach when Δeach._<Sealed>(out var each): {
        result += ", sealed "u8 + each.seal();
        break;
    }
    case {} Δeach when Δeach._<Only>(out var each): {
        result += ", only "u8 + each.seal();
        break;
    }}
    if (reflect.TypeOf(value).Implements(reflect.TypeFor<Sealed>())) {
        result += ", implements"u8;
    }
    return result;
}

partial struct wrappedV {
    /*embed*/ public V V;
}
partial struct Wrapped {
    /*embed*/ internal wrappedV wrappedV;
}

public static Wrapped NewWrapped(@string name) { return new Wrapped(new wrappedV(new V(Name: name))); }

partial struct wrappedCounter {
    /*embed*/ public Counter Counter;
}
partial struct WrappedCounter<T> {
    /*embed*/ internal wrappedCounter wrappedCounter;
    public T Held;
}

} // end lib_package
