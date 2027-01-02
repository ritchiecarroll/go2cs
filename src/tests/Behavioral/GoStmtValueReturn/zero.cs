global using number = nint;

namespace go;

using fmt = fmt_package;
using time = time_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct level /*num:nint*/;
partial struct ratio /*num:float64*/;

partial interface failure {
    @string Error();
}

internal static UntypedInt zeroInt => 0;
public const nint ZeroTyped = 0;
internal static level none => 0;

internal static @string kind(any x) {
    switch (x.type()) {
    case nint: {
        return "int";
    }
    case rune: {
        return "rune";
    }
    case float64: {
        return "float64";
    }
    case null: {
        return "nil";
    }}

    return "other";
}

internal static partial void zeroAsAny() {
    var c = new channel<any>(0);
    var cʗ1 = c;
    [GoFunc("zeroAsAny.func1")] void show(@string label) {
        var x = ᐸꟷ(cʗ1);
        fmt.Printf("%s: %v %T %s %v\n"u8, label, x, x, kind(x), x == nil);
    }

    var cʗ2 = c;
    goǃ([GoFunc("zeroAsAny.func2")] (any x) => {
        cʗ2.ᐸꟷ(x);
    }, (any)((nint)0));
    show("literal");
    var cʗ3 = c;
    goǃ([GoFunc("zeroAsAny.func3")] (any x) => {
        cʗ3.ᐸꟷ(x);
    }, (any)((nint)(-0)));
    show("negated");
    var cʗ4 = c;
    goǃ([GoFunc("zeroAsAny.func4")] (any x) => {
        cʗ4.ᐸꟷ(x);
    }, (any)((nint)(1 - 1)));
    show("folded");
    var cʗ5 = c;
    goǃ([GoFunc("zeroAsAny.func5")] (any x) => {
        cʗ5.ᐸꟷ(x);
    }, (any)((nint)(0)));
    show("in parentheses");
    var cʗ6 = c;
    goǃ([GoFunc("zeroAsAny.func6")] (any x) => {
        cʗ6.ᐸꟷ(x);
    }, (any)(0.0D));
    show("float");
    var cʗ7 = c;
    goǃ([GoFunc("zeroAsAny.func7")] (any x) => {
        cʗ7.ᐸꟷ(x);
    }, (any)((rune)'\x00'));
    show("rune");
    var cʗ8 = c;
    goǃ([GoFunc("zeroAsAny.func8")] (any x) => {
        cʗ8.ᐸꟷ(x);
    }, (any)(0D.i()));
    show("complex");
    var cʗ9 = c;
    goǃ([GoFunc("zeroAsAny.func9")] (any x) => {
        cʗ9.ᐸꟷ(x);
    }, (any)((nint)0x0));
    show("hexadecimal");

    var cʗ10 = c;
    goǃ([GoFunc("zeroAsAny.func10")] (any x) => {
        cʗ10.ᐸꟷ(x);
    }, (any)((int8)0));
    show("int8");
    var cʗ11 = c;
    goǃ([GoFunc("zeroAsAny.func11")] (any x) => {
        cʗ11.ᐸꟷ(x);
    }, (any)((int16)0));
    show("int16");
    var cʗ12 = c;
    goǃ([GoFunc("zeroAsAny.func12")] (any x) => {
        cʗ12.ᐸꟷ(x);
    }, (any)((int32)0));
    show("int32");
    var cʗ13 = c;
    goǃ([GoFunc("zeroAsAny.func13")] (any x) => {
        cʗ13.ᐸꟷ(x);
    }, (any)((int64)0));
    show("int64");
    var cʗ14 = c;
    goǃ([GoFunc("zeroAsAny.func14")] (any x) => {
        cʗ14.ᐸꟷ(x);
    }, (any)((nuint)0));
    show("uint");
    var cʗ15 = c;
    goǃ([GoFunc("zeroAsAny.func15")] (any x) => {
        cʗ15.ᐸꟷ(x);
    }, (any)((uint8)0));
    show("uint8");
    var cʗ16 = c;
    goǃ([GoFunc("zeroAsAny.func16")] (any x) => {
        cʗ16.ᐸꟷ(x);
    }, (any)((uint16)0));
    show("uint16");
    var cʗ17 = c;
    goǃ([GoFunc("zeroAsAny.func17")] (any x) => {
        cʗ17.ᐸꟷ(x);
    }, (any)((uint32)0));
    show("uint32");
    var cʗ18 = c;
    goǃ([GoFunc("zeroAsAny.func18")] (any x) => {
        cʗ18.ᐸꟷ(x);
    }, (any)((uint64)0));
    show("uint64");
    var cʗ19 = c;
    goǃ([GoFunc("zeroAsAny.func19")] (any x) => {
        cʗ19.ᐸꟷ(x);
    }, (any)((uintptr)0));
    show("uintptr");
    var cʗ20 = c;
    goǃ([GoFunc("zeroAsAny.func20")] (any x) => {
        cʗ20.ᐸꟷ(x);
    }, (any)((float32)0F));
    show("float32");
    var cʗ21 = c;
    goǃ([GoFunc("zeroAsAny.func21")] (any x) => {
        cʗ21.ᐸꟷ(x);
    }, (any)((complex64)0F));
    show("complex64");
    var cʗ22 = c;
    goǃ([GoFunc("zeroAsAny.func22")] (any x) => {
        cʗ22.ᐸꟷ(x);
    }, (any)((number)0));
    show("alias");
    var cʗ23 = c;
    goǃ([GoFunc("zeroAsAny.func23")] (any x) => {
        cʗ23.ᐸꟷ(x);
    }, (level)0);
    show("defined");
    var cʗ24 = c;
    goǃ([GoFunc("zeroAsAny.func24")] (any x) => {
        cʗ24.ᐸꟷ(x);
    }, (ratio)0D);
    show("defined float");

    const nint first = iota;
    const nint second = 1;
    const int64 local = 0;
    const rune mark = /* 'a' - 'a' */ 0;
    var cʗ25 = c;
    goǃ([GoFunc("zeroAsAny.func25")] (any x) => {
        cʗ25.ᐸꟷ(x);
    }, (any)((nint)(zeroInt)));
    show("package constant");
    var cʗ26 = c;
    goǃ([GoFunc("zeroAsAny.func26")] (any x) => {
        cʗ26.ᐸꟷ(x);
    }, (any)((nint)(ZeroTyped)));
    show("typed constant");
    var cʗ27 = c;
    goǃ([GoFunc("zeroAsAny.func27")] (any x) => {
        cʗ27.ᐸꟷ(x);
    }, none);
    show("defined constant");
    var cʗ28 = c;
    goǃ([GoFunc("zeroAsAny.func28")] (any x) => {
        cʗ28.ᐸꟷ(x);
    }, (any)((nint)(first)));
    show("iota");
    var cʗ29 = c;
    goǃ([GoFunc("zeroAsAny.func29")] (any x) => {
        cʗ29.ᐸꟷ(x);
    }, (any)local);
    show("local constant");
    var cʗ30 = c;
    goǃ([GoFunc("zeroAsAny.func30")] (any x) => {
        cʗ30.ᐸꟷ(x);
    }, (any)((int32)(mark)));
    show("rune constant");
    var cʗ31 = c;
    goǃ([GoFunc("zeroAsAny.func31")] (any x) => {
        cʗ31.ᐸꟷ(x);
    }, (any)(len("")));
    show("length");
    var cʗ32 = c;
    goǃ([GoFunc("zeroAsAny.func32")] (any x) => {
        cʗ32.ᐸꟷ(x);
    }, (any)(len(new @string[]{}.array())));
    show("length of an array");
    var cʗ33 = c;
    goǃ([GoFunc("zeroAsAny.func33")] (any x) => {
        cʗ33.ᐸꟷ(x);
    }, (time.Duration)0);
    show("duration");
    var cʗ34 = c;
    goǃ([GoFunc("zeroAsAny.func34")] (any x) => {
        cʗ34.ᐸꟷ(x);
    }, (any)((nint)0));
    show("interface{}");
    foreach (var _ᴛ1 in range(2)) {
        var cʗ35 = c;
        goǃ([GoFunc("zeroAsAny.func35")] (any x) => {
            cʗ35.ᐸꟷ(x);
        }, (any)((nint)0));
        show("loop");
    }

    goǃ([GoFunc("zeroAsAny.func36")] (any x) => {
    }, (any)((nint)0));

    var cʗ36 = c;
    goǃ([GoFunc("zeroAsAny.func37")] (any x) => {
        cʗ36.ᐸꟷ(fmt.Sprintf("%v %T"u8, x, x));
    }, (any)((nint)0));
    show("printed int");
    var cʗ37 = c;
    goǃ([GoFunc("zeroAsAny.func38")] (any x) => {
        cʗ37.ᐸꟷ(fmt.Sprintf("%v %T"u8, x, x));
    }, (any)(0.0D));
    show("printed float");
    var cʗ38 = c;
    goǃ([GoFunc("zeroAsAny.func39")] (any x) => {
        cʗ38.ᐸꟷ(fmt.Sprintf("%v %T"u8, x, x));
    }, (any)((rune)'\x00'));
    show("printed rune");
    var cʗ39 = c;
    goǃ([GoFunc("zeroAsAny.func40")] (any x) => {
        cʗ39.ᐸꟷ(fmt.Sprintf("%v %T"u8, x, x));
    }, (any)((uint8)0));
    show("printed uint8");
    var cʗ40 = c;
    goǃ([GoFunc("zeroAsAny.func41")] (any x) => {
        cʗ40.ᐸꟷ(fmt.Sprintf("%v %T"u8, x, x));
    }, (any)((nint)(ZeroTyped)));
    show("printed constant");
    var cʗ41 = c;
    goǃ([GoFunc("zeroAsAny.func42")] (any x) => {
        cʗ41.ᐸꟷ(fmt.Sprintf("%v %T"u8, x, x));
    }, none);
    show("printed defined constant");

    nint n = 0;
    var cʗ42 = c;
    goǃ([GoFunc("zeroAsAny.func43")] (any x) => {
        cʗ42.ᐸꟷ(x);
    }, n);
    show("variable");
    var cʗ43 = c;
    goǃ([GoFunc("zeroAsAny.func44")] (any x) => {
        cʗ43.ᐸꟷ(x);
    }, (nint)(second));
    show("one");
    var cʗ44 = c;
    goǃ([GoFunc("zeroAsAny.func45")] (any x) => {
        cʗ44.ᐸꟷ(x);
    }, (bool)false);
    show("bool");
    var cʗ45 = c;
    goǃ([GoFunc("zeroAsAny.func46")] (any x) => {
        cʗ45.ᐸꟷ(x);
    }, (any)((@string)""));
    show("string");
    var cʗ46 = c;
    goǃ([GoFunc("zeroAsAny.func47")] (any x) => {
        cʗ46.ᐸꟷ(x);
    }, (any)(default));
    show("nil");
    var cʗ47 = c;
    goǃ([GoFunc("zeroAsAny.func48")] (any x, nint y) => {
        cʗ47.ᐸꟷ(x);
    }, (nint)0, (nint)0);
    show("two");
    var cʗ48 = c;
    goǃ(ᴛ1 => ((Actionꓸꓸꓸ<any>)([GoFunc("zeroAsAny.func49")] (params ꓸꓸꓸany xʗp) => {
        var x = xʗp.sslice();
        cʗ48.ᐸꟷ(x[0]);
    }))(ᴛ1), (nint)0);
    show("variadic");
    var cʗ49 = c;
    goǃ([GoFunc("zeroAsAny.func50")] (nint x) => {
        cʗ49.ᐸꟷ(x);
    }, (nint)0);
    show("int parameter");
    var cʗ50 = c;
    goǃ([GoFunc("zeroAsAny.func51")] (failure x) => {
        cʗ50.ᐸꟷ(x == nil);
    }, (failure)(default));
    show("interface with a method");
    var cʗ51 = c;
    goǃ([GoFunc("zeroAsAny.func52")] bool (any x) => {
        cʗ51.ᐸꟷ(x);
        return true;
    }, (any)((nint)0));
    show("with a result");
    var cʗ52 = c;
    [GoFunc("zeroAsAny.func53")] void send(any x) {
        cʗ52.ᐸꟷ(x);
    }
    var sendʗ1 = send;
    goǃ(sendʗ1, (nint)0);
    show("func value");
    goǃ(ᴛ1 => deliver(ᴛ1, (nint)0), c);
    show("function");
    var done = new channel<bool>(0);
    var cʗ53 = c;
    var doneʗ1 = done;
    goǃ([GoFunc("zeroAsAny.func54")] () => { GoFrame ᒐ = default; try {
        var cʗ54 = cʗ53;
        defer([GoFunc("zeroAsAny.func54.1")] (any x) => {
            cʗ54.ᐸꟷ(x);
        }, (nint)0, ref ᒐ);
        doneʗ1.ᐸꟷ(true);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
    show("deferred");
}

internal static void deliver(channel<any> c, any x) { c.ᐸꟷ(x); }

} // end main_package
