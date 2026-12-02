namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct Plain {
    internal nint v;
}

public static nint Get(this Plain p) { return p.v; }
public static @string Describe(this Plain p, @string prefix) { return fmt.Sprint(prefix, p.v); }
public static void Set(this ref Plain p, nint v) { p.v = v; }

partial struct Box<T> {
    internal T v;
}

public static T Get<T>(this Box<T> b) { return b.v.ΔCopy(); }

public static @string Describe<T>(this Box<T> b, @string prefix) {
    b = b.ΔClone();

    return fmt.Sprint(prefix, (b.v.ΔCopy()).OrTypedNilOf());
}

public static void Set<T>(this ref Box<T> b, T v) { b.v = v.ΔCopy(); }

partial struct Pair<K, V> {
    internal K k;
    internal V v;
}

public static K Key<K, V>(this Pair<K, V> p) { return p.k.ΔCopy(); }

public static @string String<K, V>(this Pair<K, V> p) {
    p = p.ΔClone();

    return fmt.Sprintf("%v=%v"u8, (p.k.ΔCopy()).OrTypedNilOf(), (p.v.ΔCopy()).OrTypedNilOf());
}

public static V /*old*/ Swap<K, V>(this ref Pair<K, V> p, V v) {
    V old = builtin.GoZero<V>();

    (old, p.v) = (p.v.ΔCopy(), v.ΔCopy());
    return old;
}

partial struct age /*num:nint*/;

partial struct Ord2<T>
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T a, b;
}

public static bool Less<T>(this Ord2<T> o)
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return o.a < o.b; }

partial struct Cell<T> {
    public T V;
    public bool Valid;
}

public static (any, error) Value<T>(this Cell<T> c) {
    c = c.ΔClone();

    if (!c.Valid) {
        return (default, default);
    }
    return ((c.V.ΔCopy()).OrTypedNilOf(), default);
}

partial interface valuer {
    (any, error) Value();
}

partial interface swapper {
    nint Swap(nint v);
}

internal static void @try(@string label, Func<@string> f) {
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("try.func1")] () => {
            var r = recover(); if (r != nil) {
                fmt.Printf("%-36s PANIC %v\n"u8, label, r);
            }
        }, ref ᒐ);
        var evalᴛ1 = f();
        fmt.Printf("%-36s %s\n"u8, label, evalᴛ1);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static @string show(slice<reflect.Value> results) {
    @string s = "[";
    foreach (var (i, r) in range(results)) {
        if (i > 0) {
            s += " "u8;
        }
        s += fmt.Sprint(r.Interface());
    }
    return s + "]"u8;
}

internal static @string names(reflect.Type t) {
    @string s = fmt.Sprint(t.NumMethod(), ":");
    for (nint i = 0; i < t.NumMethod(); i++) {
        s += " "u8 + t.Method(i).Name;
    }
    return s;
}

internal static slice<reflect.Value> args(params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.sslice();

    slice<reflect.Value> @in = default;
    foreach (var (_, a) in range(values)) {
        @in = append(@in, reflect.ValueOf(a));
    }
    return @in;
}

internal static void probe(@string name, any value, any pointer, map<@string, slice<any>> @in) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(value), out var Ꮡv);
    ref var pv = ref heap<reflect.Value>(reflect.ValueOf(pointer), out var Ꮡpv);

    var vʗ1 = v;
    @try(name + " value methods"u8, [GoFunc("probe.func1")] () => names(vʗ1.Type()));
    var pvʗ1 = pv;
    @try(name + " pointer methods"u8, [GoFunc("probe.func2")] () => names(pvʗ1.Type()));

    foreach (var (i, n) in range(goSets[name, () => new array<slice<@string>>(2)][0])) {
        var inʗ1 = @in;
        var vʗ2 = v;
        @try(fmt.Sprintf("%s v.Method(%d)"u8, name, i), [GoFunc("probe.func3")] () => {
            var evalᴛ1 = vʗ2.Method(i);
            var evalᴛ2 = args(inʗ1[n].ꓸꓸꓸ);
            var evalᴛ3 = evalᴛ1.Call(evalᴛ2);
            var evalᴛ4 = show(evalᴛ3);
            return n + " "u8 + evalᴛ4;
        });
        var inʗ2 = @in;
        var vʗ3 = v;
        @try(fmt.Sprintf("%s T.Method(%d).Func"u8, name, i), [GoFunc("probe.func4")] () => {
            var m = vʗ3.Type().Method(i);
            var evalᴛ5 = args(inʗ2[n].ꓸꓸꓸ);
            return m.Name + " "u8 + show(m.Func.Call(appendꓸꓸꓸ(slice<reflect.Value>([vʗ3]), evalᴛ5)));
        });
        var inʗ3 = @in;
        var vʗ4 = v;
        @try(fmt.Sprintf("%s v.MethodByName(%s)"u8, name, n), [GoFunc("probe.func5")] () => show(vʗ4.MethodByName(n).Call(args(inʗ3[n].ꓸꓸꓸ))));
    }

    foreach (var (i, n) in range(goSets[name, () => new array<slice<@string>>(2)][1])) {
        var inʗ4 = @in;
        var pvʗ2 = pv;
        @try(fmt.Sprintf("%s pv.Method(%d)"u8, name, i), [GoFunc("probe.func6")] () => {
            var evalᴛ6 = pvʗ2.Method(i);
            var evalᴛ7 = args(inʗ4[n].ꓸꓸꓸ);
            var evalᴛ8 = evalᴛ6.Call(evalᴛ7);
            var evalᴛ9 = show(evalᴛ8);
            return n + " "u8 + evalᴛ9;
        });
        var inʗ5 = @in;
        var pvʗ3 = pv;
        @try(fmt.Sprintf("%s *T.Method(%d).Func"u8, name, i), [GoFunc("probe.func7")] () => {
            var m = pvʗ3.Type().Method(i);
            var evalᴛ10 = args(inʗ5[n].ꓸꓸꓸ);
            return m.Name + " "u8 + show(m.Func.Call(appendꓸꓸꓸ(slice<reflect.Value>([pvʗ3]), evalᴛ10)));
        });
    }

    var pvʗ4 = pv;
    @try(name + " after pointer calls"u8, [GoFunc("probe.func8")] () => fmt.Sprint(pvʗ4.Elem().Interface()));
}

[GoLazy] partial class lazyᴛgoSets { internal static map<@string, array<slice<@string>>> goSets = new map<@string, array<slice<@string>>>{
    ["Plain"] = array<slice<@string>>([["Describe", "Get"], ["Describe", "Get", "Set"]]),
    ["Box[int]"] = array<slice<@string>>([["Describe", "Get"], ["Describe", "Get", "Set"]]),
    ["Box[string]"] = array<slice<@string>>([["Describe", "Get"], ["Describe", "Get", "Set"]]),
    ["Box[[]int]"] = array<slice<@string>>([["Describe", "Get"], ["Describe", "Get", "Set"]]),
    ["Pair[string,int]"] = array<slice<@string>>([["Key", "String"], ["Key", "String", "Swap"]]),
    ["Ord2[age]"] = array<slice<@string>>([["Less"], ["Less"]])
}; }

internal static void main() {
    probe("Plain", new Plain(v: 7), Ꮡ(new Plain(v: 1)), new map<@string, slice<any>>{["Describe"] = [(@string)"p="], ["Set"] = [(nint)9]});
    probe("Box[int]", new Box<nint>(v: 7), Ꮡ(new Box<nint>(v: 1)), new map<@string, slice<any>>{["Describe"] = [(@string)"b="], ["Set"] = [(nint)9]});
    probe("Box[string]", new Box<@string>(v: "s"), Ꮡ(new Box<@string>(v: "t")), new map<@string, slice<any>>{["Describe"] = [(@string)"b="], ["Set"] = [(@string)"u"]});
    probe("Box[[]int]", new Box<slice<nint>>(v: [1]), Ꮡ(new Box<slice<nint>>(v: [2])), new map<@string, slice<any>>{["Describe"] = [(@string)"b="], ["Set"] = [slice<nint>([3, 4])]});
    probe("Pair[string,int]", new Pair<@string, nint>(k: "a", v: 1), Ꮡ(new Pair<@string, nint>(k: "b", v: 2)), new map<@string, slice<any>>{["Swap"] = [(nint)5]});
    probe("Ord2[age]", new Ord2<age>(a: 1, b: 2), Ꮡ(new Ord2<age>(a: 3, b: 2)), default);

    @try("fmt generic Stringer", [GoFunc("main.func1")] () => fmt.Sprint(new Pair<@string, nint>(k: "z", v: 26)));
    @try("fmt *generic Stringer", [GoFunc("main.func2")] () => fmt.Sprint(Ꮡ(new Pair<@string, nint>(k: "y", v: 25))));
    @try("fmt non-generic Stringer", [GoFunc("main.func3")] () => fmt.Sprint(new Pair<@string, nint>(k: "x", v: 24).String()));

    @try("assert generic to Stringer", [GoFunc("main.func4")] () => {
        var (s, ok) = ((any)new Pair<@string, nint>(k: "z", v: 26))._<fmt.Stringer>(ᐧ);
        if (!ok) {
            return "false";
        }
        return "true "u8 + s.String();
    });
    @try("assert *generic to Stringer", [GoFunc("main.func5")] () => {
        var (s, ok) = ((any)(Ꮡ(new Pair<@string, nint>(k: "z", v: 26))))._<fmt.Stringer>(ᐧ);
        if (!ok) {
            return "false";
        }
        return "true "u8 + s.String();
    });
    @try("assert generic to swapper", [GoFunc("main.func6")] () => {
        var (_, ok) = ((any)new Pair<@string, nint>(k: "z", v: 26))._<swapper>(ᐧ);
        return fmt.Sprint(ok);
    });
    @try("assert *generic to swapper", [GoFunc("main.func7")] () => {
        var p = Ꮡ(new Pair<@string, nint>(k: "w", v: 1));
        var (s, ok) = ((any)p.OrTypedNil())._<swapper>(ᐧ);
        if (!ok) {
            return "false";
        }
        nint old = s.Swap(2);
        return fmt.Sprint(ok, " ", old, " ", p.v);
    });
    @try("assert generic Cell to valuer", [GoFunc("main.func8")] () => {
        var (c, ok) = ((any)new Cell<nuint>(V: 1, Valid: true))._<valuer>(ᐧ);
        if (!ok) {
            return "false";
        }
        var (v, err) = c.Value();
        return fmt.Sprint(ok, " ", v, " ", err);
    });
}

} // end main_package
