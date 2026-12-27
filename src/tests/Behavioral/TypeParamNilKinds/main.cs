namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct IntPtr /*ж<nint>*/;
partial struct Ints /*[]nint*/;
partial struct Dict /*map[@string, nint]*/;
partial struct Pipe /*chan nint*/;

partial interface Nilable<ΔT> {
    //  Type constraints: ~*int | ~[]int | ~map[string]int | ~chan int
    // Derived operators: none
}
partial interface Named<ΔT> {
    //  Type constraints: Nilable
    // Derived operators: none
}

internal static bool isNil<T>(T p) { return GoReflect.IsNilGoValue(p); }
internal static bool notNil<T>(T p) { return !GoReflect.IsNilGoValue(p); }
internal static bool anyNil<T>(T p) { return GoReflect.IsNilGoValue(p); }
internal static (bool, bool) named<T>(T p) { return (GoReflect.IsNilGoValue(p), !GoReflect.IsNilGoValue(p)); }
internal static bool raw<T>(T p) { return GoReflect.IsNilGoValue(p); }
internal static bool chans<T>(T p)
    where T : /* ~chan int | ~<-chan int */ IChannel<nint>, ISupportMake<T>, new()
{ return GoReflect.IsNilGoValue(p); }
internal static bool narrowed<T>(T p) {
    return GoReflect.IsNilGoValue(p);
}

internal static (T, bool) zero<T>() {
    T z = builtin.GoZero<T>();
    T y = default;
    return (y, GoReflect.IsNilGoValue(z) && GoReflect.IsNilGoValue(y));
}

internal static T orElse<T>(T p, T other) {
    if (GoReflect.IsNilGoValue(p)) {
        return other;
    }
    return p;
}

internal static @string pick<T>(T p) {
    switch (p) {
    case var ᴛ when GoReflect.IsNilGoValue(ᴛ): {
        return "nil";
    }}

    return "value";
}

internal static bool set<T>(ref T p) {
    p = default;
    return GoReflect.IsNilGoValue(p);
}

partial struct holder<T> {
    internal T v;
}

internal static bool empty<T>(this holder<T> h) { return GoReflect.IsNilGoValue(h.v); }

internal static bool both<T, U>(T a, U b) { return GoReflect.IsNilGoValue(a) && !GoReflect.IsNilGoValue(b) || !GoReflect.IsNilGoValue(a) && GoReflect.IsNilGoValue(b); }

internal static void main() {
    switches();
    labels();

    ref var x = ref heap<nint>(1, out var Ꮡx);
    IntPtr ip = default;
    fmt.Println(isNil(Ꮡx), isNil<ж<nint>>(nil), isNil(slice<nint>([1])), isNil<slice<nint>>(default), isNil(slice<nint>([])), isNil(ip), isNil(new IntPtr(Ꮡx)), isNil((Ints)default), isNil(new Ints(new nint[]{}.slice())));
    fmt.Println(notNil(Ꮡx), notNil<ж<nint>>(nil), notNil(slice<nint>([1])), notNil<slice<nint>>(default), notNil(new Ints(new nint[]{}.slice())));
    fmt.Println(anyNil(Ꮡx), anyNil(new map<@string, nint>{}), anyNil<map<@string, nint>>(default), anyNil((Dict)default), anyNil(new Dict(new map<@string, nint>{})), anyNil(new channel<nint>(0)), anyNil<channel<nint>>(default), anyNil((Pipe)default), anyNil(new Pipe(0)));
    var (ᴛ1, ᴛ2) = named(Ꮡx);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = named((Dict)default);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(raw(@unsafe.Pointer.FromPinnedBox(Ꮡx)), raw<@unsafe.Pointer>(nil), raw(Ꮡx), raw<ж<nint>>(nil));
    fmt.Println(chans(new /*<-*/channel<nint>(0, GoChanDir.Recv)), chans</*<-*/channel<nint>>(default), chans((Pipe)default));
    fmt.Println(narrowed(Ꮡx), narrowed<slice<nint>>(default));
    var (p, ok) = zero<ж<nint>>();
    var (s, ok2) = zero<Ints>();
    var (m, ok3) = zero<Dict>();
    fmt.Println(p == nil, ok, s == nil, ok2, m == nil, ok3);
    var evalᴛ1 = orElse((ж<nint>)(nil), Ꮡx);
    var evalᴛ2 = orElse((slice<nint>)(default), slice<nint>([7]));
    var evalᴛ3 = orElse(new Ints(new nint[]{}.slice()), new Ints(new nint[]{8}.slice()));
    var evalᴛ4 = orElse((Dict)default, new Dict(new map<@string, nint>{["a"] = 1}));
    fmt.Println(evalᴛ1.Value, evalᴛ2, evalᴛ3, evalᴛ4);
    fmt.Println(pick(Ꮡx), pick<ж<nint>>(nil), pick(slice<nint>([])));
    ref var q = ref heap<ж<nint>>(out var Ꮡq);
    q = Ꮡx;
    ref var l = ref heap<slice<nint>>(out var Ꮡl);
    l = slice<nint>([1]);
    ref var d = ref heap<Dict>(out var Ꮡd);
    d = new Dict(new map<@string, nint>{["b"] = 2});
    fmt.Println(set(ref q), set(ref l), set(ref d), q == nil, l == nil, d == nil);
    fmt.Println(new holder<ж<nint>>().empty(), new holder<Ints>(new Ints(new nint[]{}.slice())).empty(), new holder<Dict>().empty(), both(Ꮡx, (Ints)default), both(new Dict(new map<@string, nint>{}), (Pipe)default), both<ж<nint>, Ints>(nil, default));
}

internal static @string sl<S>(S p)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    switch (p) {
    case var ᴛ when ᴛ.IsNil: {
        return "nil";
    }}

    return "value";
}
internal static @string mp<M>(M p)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    switch (p) {
    case var ᴛ when ᴛ.IsNil: {
        return "nil";
    }
    default: {
        return "value";
    }}

}
internal static @string ch<C>(C p)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{
    switch (p) {
    case var ᴛ when GoReflect.IsNilGoValue(ᴛ): {
        return "nil";
    }}

    return "value";
}
internal static @string mixedSwitch<T>(T p) {
    switch (p) {
    case var ᴛ when GoReflect.IsNilGoValue(ᴛ): {
        return "nil";
    }}

    return "value";
}
internal static @string plain(slice<nint> p, Ints q, map<@string, nint> m, Action f) {
    @string r = "";
    switch (p) {
    case var ᴛ when ᴛ == default: {
        r += "nil "u8;
        break;
    }
    default: {
        r += "value "u8;
        break;
    }}

    switch (q) {
    case var ᴛ when ᴛ == default: {
        r += "nil "u8;
        break;
    }
    default: {
        r += "value "u8;
        break;
    }}

    switch (m) {
    case var ᴛ when ᴛ == default: {
        r += "nil "u8;
        break;
    }
    default: {
        r += "value "u8;
        break;
    }}

    switch (f) {
    case var ᴛ when ᴛ == default: {
        r += "nil"u8;
        break;
    }
    default: {
        r += "value"u8;
        break;
    }}

    return r;
}
internal static @string tagged<S>(S p, nint n)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    var q = p;
    switch (q) {
    case var ᴛ when ᴛ.IsNil: {
        return "nil";
    }
    default: {
        return fmt.Sprint("value ", n);
    }}

}

internal static void switches() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    fmt.Println(sl(slice<nint>([])), sl(slice<nint>(default)), sl(new Ints(new nint[]{}.slice())), sl((Ints)default), sl(slice<nint>([0])));
    fmt.Println(mp(new map<@string, nint>{}), mp<map<@string, nint>>(default));
    fmt.Println(ch(new channel<nint>(0)), ch<channel<nint>>(default));
    fmt.Println(mixedSwitch(slice<nint>([])), mixedSwitch<slice<nint>>(default), mixedSwitch(new Ints(new nint[]{}.slice())), mixedSwitch(Ꮡx), mixedSwitch<ж<nint>>(nil), mixedSwitch(new map<@string, nint>{}), mixedSwitch<map<@string, nint>>(default));
    fmt.Println(plain(default, default, default, default), plain([], new Ints(new nint[]{}.slice()), new map<@string, nint>{}, [GoFunc("switches.func1")] () => {
    }));
    fmt.Println(tagged(slice<nint>([]), 1), tagged<slice<nint>>(default, 2));
}

internal static @string several<S>(S p, nint a, nint b)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    switch (ᐧ) {
    case {} when (p.IsNil) || (a == 1): {
        return "one";
    }}

    return "none";
}

internal static @string ptr<P>(P p, P q)
    where P : /* ~*int */ ICorePointer<P, nint>
{
    switch (p) {
    case var ᴛ when AreEqual(ᴛ, q) || GoReflect.IsNilGoValue(ᴛ): {
        return "q or nil";
    }}

    return "other";
}

internal static void labels() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 2;
    fmt.Println(several(slice<nint>([]), 0, 0), several(slice<nint>([]), 1, 0), ptr(Ꮡx, Ꮡx), ptr((ж<nint>)(nil), Ꮡx), ptr(Ꮡx, Ꮡy));
}

} // end main_package
