namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct names /*[]@string*/;

partial struct named /*ж<slice<@string>>*/;

partial struct options {
    internal ж<slice<@string>> names;
    internal ж<slice<@string>> other;
    internal ж<map<@string, nint>> limit;
    internal ж<error> err;
    internal ж<any> any;
    internal ж<ж<nint>> next;
    internal ж<Func<@string>> call;
    internal ж<channel<nint>> @in;
    internal named named;
}

internal static ж<slice<@string>> global = ((ж<slice<@string>>)nil);

internal static ж<slice<@string>> find(bool ok) {
    if (!ok) {
        return default;
    }
    return Ꮡ(slice<@string>(["found"]));
}

internal static partial void @try(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("try.func1")] () => {
        var r = recover();
        var (e, ok) = r._<error>(ᐧ); if (ok) {
            r = e.Error();
        }
        fmt.Println(what + ":", r);
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void both<T>(@string what, ж<T> p) {
    T zero = builtin.GoZero<T>();
    @try(what + " read"u8, [GoFunc("both[...].func1")] () => {
        var v = p.ValueSlot.ΔCopy();
        fmt.Println("read", ((any)(v).OrTypedNilOf()) == nil);
    });
    var zeroʗ1 = zero;
    @try(what + " stored"u8, [GoFunc("both[...].func2")] () => {
        assign(p, zeroʗ1);
        fmt.Println("stored");
    });
}

internal static void set(ж<slice<@string>> Ꮡp, params ꓸꓸꓸstring vʗp) {
    var v = vʗp.slice();
    ref var p = ref Ꮡp.DerefOrNull();

    p = v;
}

internal static partial void main() {
    ref var o = ref heap<options>(new options(names: nil, other: nil, limit: nil, err: nil, any: nil, next: nil, call: nil, @in: nil, named: default), out var Ꮡo);
    ref var z = ref heap(new options(), out var Ꮡz);

    var oʗ1 = o;
    @try("store", [GoFunc("main.func1")] () => {
        oʗ1.names.ValueSlot = ["x"];
    });
    var oʗ2 = o;
    @try("append", [GoFunc("main.func2")] () => {
        oʗ2.names.ValueSlot = append(oʗ2.names.ValueSlot, (@string)"y");
    });
    var oʗ3 = o;
    @try("the same field", [GoFunc("main.func3")] () => {
        fmt.Println(oʗ3.names.ValueSlot);
    });
    var oʗ4 = o;
    @try("another field", [GoFunc("main.func4")] () => {
        fmt.Println(oʗ4.other.ValueSlot);
    });
    @try("a result", [GoFunc("main.func5")] () => {
        fmt.Println(find(false).ValueSlot);
    });
    @try("a global", [GoFunc("main.func6")] () => {
        fmt.Println(global.ValueSlot);
    });
    fmt.Println(o.names == nil, o.other == nil, find(false) == nil, global == nil);

    var oʗ5 = o;
    @try("map", [GoFunc("main.func7")] () => {
        oʗ5.limit.ValueSlot = new map<@string, nint>{["a"] = 1};
    });
    var oʗ6 = o;
    @try("map read", [GoFunc("main.func8")] () => {
        fmt.Println(oʗ6.limit.ValueSlot);
    });
    var oʗ7 = o;
    @try("map element", [GoFunc("main.func9")] () => {
        fmt.Println((oʗ7.limit.ValueSlot)["a"]);
    });
    var oʗ8 = o;
    @try("map set", [GoFunc("main.func10")] () => {
        (oʗ8.limit.ValueSlot)["a"] = 2;
    });
    var oʗ9 = o;
    @try("error", [GoFunc("main.func11")] () => {
        oʗ9.err.ValueSlot = errors.New("kept");
    });
    var oʗ10 = o;
    @try("error read", [GoFunc("main.func12")] () => {
        fmt.Println(oʗ10.err.ValueSlot);
    });
    var oʗ11 = o;
    @try("any", [GoFunc("main.func13")] () => {
        oʗ11.any.ValueSlot = (nint)1;
    });
    var oʗ12 = o;
    @try("any read", [GoFunc("main.func14")] () => {
        fmt.Println(oʗ12.any.ValueSlot);
    });
    var oʗ13 = o;
    @try("pointer", [GoFunc("main.func15")] () => {
        oʗ13.next.ValueSlot = @new<nint>();
    });
    var oʗ14 = o;
    @try("pointer read", [GoFunc("main.func16")] () => {
        fmt.Println(oʗ14.next.ValueSlot == nil);
    });
    var oʗ15 = o;
    @try("func", [GoFunc("main.func17")] () => {
        oʗ15.call.ValueSlot = [GoFunc("main.func17.1")] @string () => "called";
    });
    var oʗ16 = o;
    @try("func call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => {
        fmt.Println(oʗ16.call.ValueSlot());
    });
    var oʗ17 = o;
    @try("chan", [GoFunc("main.func19")] () => {
        oʗ17.@in.ValueSlot = new channel<nint>(1);
    });
    var oʗ18 = o;
    @try("chan read", [GoFunc("main.func20")] () => {
        fmt.Println(oʗ18.@in.ValueSlot == nil);
    });
    var oʗ19 = o;
    @try("named pointer", [GoFunc("main.func21")] () => {
        oʗ19.named.ValueSlot = default;
    });
    var oʗ20 = o;
    @try("len", [GoFunc("main.func22")] () => {
        fmt.Println(len(oʗ20.names.ValueSlot));
    });
    var oʗ21 = o;
    @try("index", [GoFunc("main.func23")] () => {
        fmt.Println((oʗ21.names.ValueSlot)[0]);
    });
    var oʗ22 = o;
    @try("range", [GoFunc("main.func24")] () => {
        foreach (var _ᴛ1 in range(len(oʗ22.names.ValueSlot))) {
        }
    });
    var oʗ23 = o;
    @try("discard", [GoFunc("main.func25")] () => {
        _ = oʗ23.names.ValueSlot;
    });
    @try("assertion", [GoFunc("main.func26")] () => {
        any i = find(false).OrTypedNil();
        fmt.Println(len(i._<ж<slice<@string>>>().ValueSlot));
    });
    @try("element", [GoFunc("main.func27")] () => {
        var list = slice<ж<slice<@string>>>([default]);
        list[0].ValueSlot = default;
    });
    @try("map value", [GoFunc("main.func28")] () => {
        var mΔ1 = new map<@string, ж<slice<@string>>>{["a"] = default};
        mΔ1["a"].ValueSlot = default;
    });
    @try("argument", [GoFunc("main.func29")] () => {
        set(nil, "a");
    });
    @try("argument of conversion", [GoFunc("main.func30")] () => {
        set((ж<slice<@string>>)nil, "a");
    });
    var zʗ1 = z;
    @try("zero field", [GoFunc("main.func31")] () => {
        zʗ1.names.ValueSlot = ["x"];
    });

    both("slice", (ж<slice<nint>>)nil);
    both("defined slice", (ж<names>)nil);
    both("map", (ж<map<nint, nint>>)nil);
    both("chan", (ж<channel<nint>>)nil);
    both("func", (ж<Action>)nil);
    both("error", (ж<error>)nil);
    both("pointer", (ж<ж<nint>>)nil);
    both("int", (ж<nint>)nil);
    both("string", (ж<@string>)nil);

    ref var none = ref heap<slice<@string>>(out var Ꮡnone);
    var p = Ꮡnone;
    fmt.Println(p.ValueSlot == nil, len(p.ValueSlot));
    p.ValueSlot = append(p.ValueSlot, (@string)"a");
    fmt.Println(none);
    var e = @new<error>();
    fmt.Println(e.ValueSlot == nil);
    e.ValueSlot = errors.New("set");
    fmt.Println(e.ValueSlot);
    var pp = @new<ж<nint>>();
    fmt.Println(pp.ValueSlot == nil);
    pp.ValueSlot = @new<nint>();
    fmt.Println((pp.ValueSlot).Value);
    var m = @new<map<@string, nint>>();
    fmt.Println(m.ValueSlot == nil, (m.ValueSlot)["a"]);
    var f = @new<Func<@string>>();
    fmt.Println(f.ValueSlot == nil);
    f.ValueSlot = [GoFunc("main.func32")] @string () => "called";
    fmt.Println(f.ValueSlot());
}

} // end main_package
