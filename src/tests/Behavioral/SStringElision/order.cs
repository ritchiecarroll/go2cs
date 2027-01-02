namespace go;

using fmt = fmt_package;

partial class main_package {

internal static slice<byte> change⁔(/*this*/ ref reader r) {
    r.buf[0] = (byte)'X';
    return slice<byte>("zzz"u8);
}

internal static ж<reader> fig() { return Ꮡ(new reader(slice<byte>("fig"u8))); }

internal static void order() {
    var yes = new channel<nint>(1);
    yes.ᐸꟷ(1);
    fmt.Println("break", breakLoop(fig(), true, true), breakSwitch(fig(), 1, true), breakType(fig(), (nint)1, true),
        breakSelect(fig(), yes, true), breakLabel(fig(), 1, true));
    fmt.Println("continue", continueLoop(fig(), true, true), continueLabel(fig(), true));
    var (ᴛ1, ᴛ2, ᴛ3) = declareArray();
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = declareStruct();
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    fmt.Println("close", closes(fig()));
    fmt.Println("labels", labelWrites(fig(), "no"), labelWritesInPlace(fig()), defaultFirst(fig(), 1));
    fmt.Println("select", selectValues(fig()));
}

internal static bool breakLoop(ж<reader> Ꮡr, bool c, bool d) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    for (nint i = 0; i < 3; i++) {
        if (c) {
            r.next();
            if (d) {
                break;
            }
            return false;
        }
    }
    return s == "fig"u8;
}

internal static bool breakSwitch(ж<reader> Ꮡr, nint k, bool c) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    switch (k) {
    case 1: {
        if (c) {
            r.next();
            break;
        }
        return false;
    }
    default: {
        return false;
    }}

    return s == "fig"u8;
}

internal static bool breakType(ж<reader> Ꮡr, any v, bool d) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    switch (v.type()) {
    case nint: {
        r.next();
        if (d) {
            break;
        }
        return false;
    }
    case @string: {
        return false;
    }}

    return s == "fig"u8;
}

internal static bool breakSelect(ж<reader> Ꮡr, channel<nint> c, bool d) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out _): {
        r.next();
        if (d) {
            break;
        }
        return false;
    }}
    return s == "fig"u8;
}

internal static bool breakLabel(ж<reader> Ꮡr, nint k, bool d) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
outer:
    for (;;) {
        switch (k) {
        case 1: {
            r.next();
            if (d) {
                goto break_outer;
            }
            return false;
        }
        default: {
            return false;
        }}

continue_outer:;
    }
break_outer:;
    return s == "fig"u8;
}

internal static nint /*n*/ continueLoop(ж<reader> Ꮡr, bool c, bool d) {
    nint n = default;
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    for (nint i = 0; i < 3; i++) {
        if (s == "fig"u8) {
            n++;
        }
        if (c) {
            r.next();
            if (d) {
                continue;
            }
            return -1;
        }
    }
    return n;
}

internal static nint /*n*/ continueLabel(ж<reader> Ꮡr, bool d) {
    nint n = default;
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
outer:
    for (nint i = 0; i < 3; i++) {
        if (s == "fig"u8) {
            n++;
        }
        for (nint j = 0; j < 2; j++) {
            if (i < 9) {
                r.next();
                if (d) {
                    goto continue_outer;
                }
                return -1;
            }
        }
continue_outer:;
    }
break_outer:;
    return n;
}

internal static (@string, bool, @string) declareArray() {
    var a = array<byte>([(byte)'f', (byte)'i', (byte)'g']);
    var b = a[..];
    @string s = (@string)b;
    a.Assign(array<byte>([(byte)'x', (byte)'y', (byte)'z']));
    nint n = 1;
    return (fmt.Sprint("array ", n), s == "fig"u8, (@string)b);
}

internal partial struct declareStruct_h /*dyn*/ {
    internal array<byte> @in = new(3);
}

internal static (@string, bool, @string) declareStruct() {
    var h = new declareStruct_h(array<byte>([(byte)'f', (byte)'i', (byte)'g']));
    var b = h.@in[..];
    @string s = (@string)b;
    h.AssignFrom(new declareStruct_h(array<byte>([(byte)'x', (byte)'y', (byte)'z'])));
    nint n = 2;
    return (fmt.Sprint("struct ", n), s == "fig"u8, (@string)b);
}

internal static partial bool closes(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    var (ready, done) = (new channel<nint>(0), new channel<nint>(1));
    var doneʗ1 = done;
    var readyʗ1 = ready;
    goǃ([GoFunc("closes.func1")] () => {
        ᐸꟷ(readyʗ1);
        Ꮡr.Value.buf[0] = (byte)'X';
        doneʗ1.ᐸꟷ(1);
    });
    @string s = (@string)b;
    close(ready);
    while (len(done) == 0) {
    }
    return s == "fig"u8;
}

internal static @string labelWrites(ж<reader> Ꮡr, @string t) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    var sᴛ1 = s;
    switch (ᐧ) {
    case {} when sᴛ1 == t: {
        return "t";
    }
    case {} when sᴛ1 == ((@string)r.change()): {
        return "changed";
    }
    case {} when sᴛ1 == "fig"u8: {
        return "fig";
    }}

    return "none";
}

internal static @string labelWritesInPlace(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var exprᴛ1 = ((@string)r.buf);
    switch (ᐧ) {
    case {} when exprᴛ1 == ((@string)r.change()): {
        return "changed";
    }
    case {} when exprᴛ1 == "fig"u8: {
        return "fig";
    }}

    return "none";
}

internal static bool defaultFirst(ж<reader> Ꮡr, nint k) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    switch (k) {
    default: {
        return s == "fig"u8;
    }
    case var ᴛ when ᴛ == r.zero() + 7: {
        return false;
    }}

}

internal static bool selectValues(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    var (never, c) = (new channel<nint>(0), new channel<bool>(1));
    @string s = (@string)b;
    var neverᴛ1 = never.ᐸꟷ(r.zero(), ꓸꓸꓸ);
    var cᴛ1 = c.ᐸꟷ(s == "fig"u8, ꓸꓸꓸ);
    switch (select(neverᴛ1, cᴛ1)) {
    case 0: {
        break;
    }
    case 1: {
        break;
    }}
    return ᐸꟷ(c);
}

} // end main_package
