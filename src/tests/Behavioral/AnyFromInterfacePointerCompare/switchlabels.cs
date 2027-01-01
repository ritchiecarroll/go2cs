namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct squarePointer /*ж<sq>*/;

internal static @string labelParameter(shape s, ж<sq> a) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, a): {
        return "a";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil interface";
    }}

    return "none";
}

internal static @string labelInAny(any s, ж<sq> a) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, a.OrTypedNil()): {
        return "a";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil interface";
    }}

    return "none";
}

internal static @string labelNamed(any s, squarePointer a) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, a): {
        return "a";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil interface";
    }}

    return "none";
}

internal static @string labelList(shape s, ж<sq> a, ж<sq> b) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, a) || AreEqual(ᴛ, b): {
        return "a or b";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil interface";
    }
    default: {
        return "none";
    }}

}

internal static @string /*r*/ labelFallsThrough(any s, ж<sq> a, ж<sq> b, ж<sq> c) {
    @string r = default;

    var matchᴛ1 = false;
    if (AreEqual(s, a.OrTypedNil()) || AreEqual(s, b.OrTypedNil())) { matchᴛ1 = true;
        r += "ab"u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && AreEqual(s, c.OrTypedNil())) { matchᴛ1 = true;
        r += "c"u8;
    }
    else if (AreEqual(s, default)) {
        r += "nil"u8;
    }
    else if (!matchᴛ1) { /* default: */
        r += "none"u8;
    }

    return r;
}

internal static partial @string labelInClosure(shape s, ж<sq> a) {
    [GoFunc("labelInClosure.func1")] @string f() {
        switch (s) {
        case var ᴛ when AreEqual(ᴛ, a): {
            return "a";
        }}

        return "none";
    }
    return f();
}

internal static @string labelGeneric<T>(any s, ж<T> a) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, a.OrTypedNil()): {
        return "a";
    }}

    return "none";
}

internal static @string labelPointee(any s, ж<ж<sq>> Ꮡa) {
    ref var a = ref Ꮡa.DerefOrNull();

    switch (s) {
    case var ᴛ when AreEqual(ᴛ, Ꮡa.OrTypedNil()): {
        return "a";
    }
    case var ᴛ when AreEqual(ᴛ, a.OrTypedNil()): {
        return "*a";
    }}

    return "none";
}

internal static @string labelValue(shape s, ж<tri> Ꮡa) {
    ref var a = ref Ꮡa.DerefOrNull();

    switch (s) {
    case var ᴛ when AreEqual(ᴛ, Ꮡa): {
        return "a";
    }
    case var ᴛ when AreEqual(ᴛ, a): {
        return "*a";
    }}

    return "none";
}

internal static partial @string labelInit(ж<sq> a, Func<shape> get) {
    var s = get();
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, a): {
        return "a";
    }}

    return "none";
}

internal static @string pointerTag(ж<sq> p, ж<sq> a, ж<sq> b) {
    switch (p) {
    case var ᴛ when ᴛ == a: {
        return "a";
    }
    case var ᴛ when ᴛ == b: {
        return "b";
    }
    case var ᴛ when ᴛ == default: {
        return "nil";
    }}

    return "none";
}

internal static @string pointerTagAndInterface(ж<sq> p, shape s, any x) {
    switch (p) {
    case var ᴛ when AreEqual(ᴛ, s): {
        return "s";
    }
    case var ᴛ when AreEqual(ᴛ.OrTypedNil(), x): {
        return "x";
    }
    case var ᴛ when ᴛ == default: {
        return "nil";
    }}

    return "none";
}

internal static @string labelReceiver(this ж<sq> Ꮡs, shape o) {
    switch (o) {
    case var ᴛ when AreEqual(ᴛ, Ꮡs): {
        return "receiver";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil interface";
    }}

    return "other";
}

internal static @string labelReceiverOfPointer(this ж<sq> Ꮡs, ж<sq> o) {
    switch (o) {
    case var ᴛ when ᴛ == Ꮡs: {
        return "receiver";
    }}

    return "other";
}

internal static @string labelReceiverRead(this ж<sq> Ꮡs, any o) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.n++;
    switch (o) {
    case var ᴛ when AreEqual(ᴛ, Ꮡs.OrTypedNil()): {
        return "receiver";
    }}

    return "other";
}

internal static partial @string labelTry(Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("labelTry.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Print("panic: ", r, " ");
        }
    }, ref ᒐ);
    return f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void switchLabels() {
    var (live, other) = (Ꮡ(new sq(1)), Ꮡ(new sq(1)));
    ж<sq> none = default;
    var three = Ꮡ(new tri(3));
    var labels = slice<ж<sq>>([live, other, none]);

    foreach (var (i, s) in range(slice<shape>([new sqжshape(live), new sqжshape(other), new sqжshape(none), default, three.Value, new triжshape(three)]))) {
        foreach (var (j, vᴛ1) in range(labels)) {
            ref var p = ref heap<ж<sq>>(out var Ꮡp);
            p = vᴛ1;

                var sʗ1 = s;

                var sʗ2 = s;

                var sʗ3 = s;

                var otherʗ1 = other;
                var sʗ4 = s;

                var liveʗ1 = live;
                var otherʗ2 = other;
                var sʗ5 = s;

                var sʗ6 = s;

                var sʗ7 = s;

                var sʗ8 = s;

                var sʗ9 = s;

                var liveʗ2 = live;
                var sʗ11 = s;

                var sʗ12 = s;

                var sʗ13 = s;
            fmt.Println("switch", i, j,
                labelTry([GoFunc("switchLabels.func1")] () => labelParameter(sʗ1, Ꮡp.ValueSlot)),
                labelTry([GoFunc("switchLabels.func2")] () => labelInAny(sʗ2, Ꮡp.ValueSlot)),
                labelTry([GoFunc("switchLabels.func3")] () => labelNamed(sʗ3, Ꮡp.ValueSlot)),
                labelTry([GoFunc("switchLabels.func4")] () => labelList(sʗ4, otherʗ1, Ꮡp.ValueSlot)),
                labelTry([GoFunc("switchLabels.func5")] () => labelFallsThrough(sʗ5, Ꮡp.ValueSlot, liveʗ1, otherʗ2)),
                labelTry([MethodImpl(MethodImplOptions.NoInlining), GoFunc("switchLabels.func6")] () => labelInClosure(sʗ6, Ꮡp.ValueSlot)),
                labelTry([GoFunc("switchLabels.func7")] () => labelGeneric(sʗ7, Ꮡp.ValueSlot)),
                labelTry([GoFunc("switchLabels.func8")] () => labelPointee(sʗ8, Ꮡp)),
                labelTry([MethodImpl(MethodImplOptions.NoInlining), GoFunc("switchLabels.func9")] () => {
                    var sʗ10 = sʗ9;
                    return labelInit(Ꮡp.ValueSlot, [GoFunc("switchLabels.func9.1")] () => sʗ10);
                }),
                labelTry([GoFunc("switchLabels.func10")] () => pointerTagAndInterface(Ꮡp.ValueSlot, sʗ11, liveʗ2.OrTypedNil())),
                labelTry([GoFunc("switchLabels.func11")] () => Ꮡp.ValueSlot.labelReceiver(sʗ12)),
                labelTry([GoFunc("switchLabels.func12")] () => Ꮡp.ValueSlot.labelReceiverRead(sʗ13)));
        }
        var sʗ14 = s;
        var threeʗ1 = three;
        fmt.Println("switch value", i, labelTry([GoFunc("switchLabels.func13")] () => labelValue(sʗ14, threeʗ1)));
        var sʗ15 = s;
        fmt.Println("switch value nil", i, labelTry([GoFunc("switchLabels.func14")] () => labelValue(sʗ15, nil)));
    }

    foreach (var (i, p) in range(labels)) {
        foreach (var (j, q) in range(labels)) {
            fmt.Println("switch pointer", i, j, pointerTag(p, q, other), p.labelReceiverOfPointer(q));
        }
    }
}

} // end main_package
