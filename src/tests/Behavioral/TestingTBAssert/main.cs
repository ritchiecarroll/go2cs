namespace go;

using fmt = fmt_package;
using testing = testing_package;

partial class main_package {

partial struct holdsTB {
    /*embed*/ public testing_package.TB TB;
}
partial struct holdsPointer {
    /*embed*/ public ж<testing_package.T> T;
}
partial struct holdsValue {
    /*embed*/ public testing_package.T T;
    internal nint n;
}
partial struct holdsB {
    /*embed*/ public testing_package.B B;
}
partial struct field {
    internal nint n;
    internal testing.T t;
}

partial interface named :
    testing.TB
{
    new @string Name();
}
partial interface runner :
    testing.TB
{
    bool Run(@string _Δp0, Action<ж<testing.T>> _Δp1);
}

partial struct own {
    /*embed*/ internal holdsNothing holdsNothing;
}
partial struct holdsNothing {
}

internal static void @private(this own _) { }

internal static partial void @try(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(what + ":", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool @is<T>(any v) {
    var (_, ok) = v._<T>(ᐧ, []);
    return ok;
}

internal static @string kind(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<runner>(out var _): {
        return "runner";
    }
    case {} ᴛ0 when ᴛ0._<testing.TB>(out var _): {
        return "TB";
    }}

    return "neither";
}

internal static partial @string helped(testing.TB t) {
    t.Helper();
    return fmt.Sprintf("%T"u8, t);
}

internal partial struct main_type /*dyn*/ {
    internal @string name;
    internal any v;
}

internal static partial void main() {
    foreach (var (_, vᴛ1) in range(slice<main_type>([
        new("*T", Ꮡ(new testing.T())), new("*B", Ꮡ(new testing.B())), new("*F", Ꮡ(new testing.F())), new("T", new testing.T()),
        new("holdsTB", new holdsTB()), new("*holdsTB", Ꮡ(new holdsTB())),
        new("holdsPointer", new holdsPointer()), new("*holdsPointer", Ꮡ(new holdsPointer())),
        new("holdsValue", new holdsValue()), new("*holdsValue", Ꮡ(new holdsValue())), new("*holdsB", Ꮡ(new holdsB())),
        new("*field", Ꮡ(new field())), new("own", new own()), new("nil", default)
    ]))) {
        ref var e = ref heap(new main_type(), out var Ꮡe);
        e = vᴛ1;

        fmt.Println(e.name, kind(e.v), @is<testing.TB>(e.v), @is<named>(e.v), @is<runner>(e.v));
        var eʗ1 = e;
        @try("  TB", [GoFunc("main.func1")] () => {
            _ = eʗ1.v._<testing.TB>();
        });
        var eʗ2 = e;
        @try("  named", [GoFunc("main.func2")] () => {
            _ = eʗ2.v._<named>();
        });
        var eʗ3 = e;
        @try("  runner", [GoFunc("main.func3")] () => {
            _ = eʗ3.v._<runner>();
        });
    }

    var t = Ꮡ(new testing.T());
    ((any)t.OrTypedNil())._<testing.TB>().Fail();
    fmt.Println(t.Failed(), AreEqual(((any)t.OrTypedNil())._<testing.TB>(), ((testing.TB)new testing_TжTB(t))));

    var m = Ꮡ(new holdsValue(n: 3));
    m.Fail();
    var evalᴛ1 = m.Failed();
    var evalᴛ2 = helped(new holdsValueжTB(m));
    var evalᴛ3 = Ꮡ(new holdsB());
    var evalᴛ4 = helped(new holdsBжTB(evalᴛ3));
    fmt.Println(evalᴛ1, m.n, evalᴛ2, evalᴛ4);
    var f = Ꮡ(new field(n: 2));
    f.Ꮡt.Fail();
    fmt.Println(f.Ꮡt.Failed(), f.n);
    ref var x = ref heap<any>(out var Ꮡx);

    x = new holdsValue();
    ref var y = ref heap<any>(out var Ꮡy);

    y = new holdsValue();
    @try("two holdsValue", [GoFunc("main.func4")] () => {
        fmt.Println(AreEqual(Ꮡx.ValueSlot, Ꮡy.ValueSlot));
    });
    (x, y) = (new testing.T(), new testing.T());
    @try("two T", [GoFunc("main.func5")] () => {
        fmt.Println(AreEqual(Ꮡx.ValueSlot, Ꮡy.ValueSlot));
    });
    (x, y) = (new testing.M(), new testing.M());
    @try("two M", [GoFunc("main.func6")] () => {
        fmt.Println(AreEqual(Ꮡx.ValueSlot, Ꮡy.ValueSlot));
    });
    (x, y) = (new testing.InternalTest(), new testing.InternalTest());
    @try("two InternalTest", [GoFunc("main.func7")] () => {
        fmt.Println(AreEqual(Ꮡx.ValueSlot, Ꮡy.ValueSlot));
    });
    (x, y) = (new testing.CoverBlock(Line0: 1), new testing.CoverBlock(Line0: 1));
    @try("two CoverBlock", [GoFunc("main.func8")] () => {
        fmt.Println(AreEqual(Ꮡx.ValueSlot, Ꮡy.ValueSlot));
    });
}

} // end main_package
