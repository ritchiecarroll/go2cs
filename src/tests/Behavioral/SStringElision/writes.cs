namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct reader {
    internal slice<byte> buf;
}

internal static void next⁔(/*this*/ ref reader r) { r.buf[0] = (byte)'X'; }

internal static bool viaField(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    r.next();
    return s == "fig"u8;
}

internal static partial bool viaClosure(slice<byte> key) {
    var keyʗ1 = key;
    [GoFunc("viaClosure.func1")] void mutate() {
        keyʗ1[0] = (byte)'X';
    }
    var keyʗ2 = key;
    var mutateʗ1 = mutate;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("viaClosure.func2")] bool f() {
        @string s = (@string)keyʗ2;
        mutateʗ1();
        return s == "fig"u8;
    }
    return f();
}

internal static bool viaParam(slice<byte> a, slice<byte> b) {
    @string s = (@string)a;
    b[0] = (byte)'X';
    return s == "fig"u8;
}

internal static slice<byte> shared = slice<byte>("fig"u8);

internal static void touch() { shared[0] = (byte)'X'; }

internal static bool viaGlobal() {
    @string s = (@string)shared;
    touch();
    return s == "fig"u8;
}

internal static bool viaLocalAlias() {
    var a = slice<byte>("fig"u8);
    var b = a[..];
    @string s = (@string)a;
    b[0] = (byte)'X';
    return s == "fig"u8;
}

internal static (bool, bool) inPlaceAfterWrite(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    sstring bᴛ1 = ((sstring)b);
    var x = bᴛ1 == "fig"u8;
    r.next();
    var y = bᴛ1 == "fig"u8;
    return (x, y);
}

internal static bool callOperand(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var evalᴛ1 = r.changed();
    return ((@string)r.buf) == evalᴛ1;
}

internal static @string changed⁔(/*this*/ ref reader r) {
    r.next();
    return "fig";
}

internal static nint /*n*/ inLoop(ж<reader> Ꮡr) {
    nint n = default;
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    for (nint i = 0; i < 2; i++) {
        if (s == "fig"u8) {
            n++;
        }
        r.next();
    }
    return n;
}

internal static (bool, bool) viaAppend(slice<byte> a) {
    var c = a[..0];
    @string s = (@string)a;
    c = append(c, (byte)'X');
    var x = s == "fig"u8;
    @string t = (@string)a;
    var d = a[1..];
    copy(d, "zz"u8);
    return (x, t == "Xig"u8 && len(c) == 1);
}

internal static partial (bool, byte) viaChannel(slice<byte> a) {
    var (go_, done) = (new channel<nint>(0), new channel<nint>(0));
    var w = a[..1];
    var doneʗ1 = done;
    var go_ʗ1 = go_;
    var wʗ1 = w;
    goǃ([GoFunc("viaChannel.func1")] () => {
        ᐸꟷ(go_ʗ1);
        wʗ1[0] = (byte)'X';
        doneʗ1.ᐸꟷ(1);
    });
    @string s = (@string)a;
    go_.ᐸꟷ(1);
    ᐸꟷ(done);
    return (s == "fig"u8, s[0]);
}

internal static (bool, byte, @string) viaOperand(ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    var x = s == r.changed();
    r.buf[0] = (byte)'f';
    @string t = (@string)b;
    var y = t[r.zero()];
    r.buf[0] = (byte)'f';
    @string u = (@string)b;
    return (x, y, fmt.Sprint(u == "fig"u8, r.zero()));
}

internal static nint zero⁔(/*this*/ ref reader r) {
    r.next();
    return 0;
}

internal partial struct viaPointer_h /*dyn*/ {
    internal array<byte> @in = new(3);
}

internal static (bool, bool, bool) viaPointer() {
    ref var a = ref heap(new array<byte>(3), out var Ꮡa);
    var b = a[..];
    var p = Ꮡa;
    @string s = (@string)b;
    p.Assign(array<byte>([1, 2, 3]));
    var x = s == "\x00\x00\x00"u8;
    var h = new viaPointer_h();
    var d = h.@in[..];
    @string t = (@string)d;
    h.@in.Assign(array<byte>(3, [1]));
    var y = t == "\x00\x00\x00"u8;
    var q = Ꮡa.at<byte>(0);
    @string u = (@string)b;
    q.Value = 9;
    return (x, y, u == "\x01\x02\x03"u8);
}

internal static bool viaSwitch(ж<reader> Ꮡr, nint k) {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    @string s = (@string)b;
    switch (k) {
    case 1: {
        r.next();
        break;
    }
    case 2: {
        break;
    }}

    return s == "fig"u8;
}

internal static partial bool viaEarlierGoroutine(slice<byte> b) {
    var w = b[..1];
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    var done = new channel<bool>(0);
    Ꮡmu.Lock();
    var doneʗ1 = done;
    var wʗ1 = w;
    goǃ([GoFunc("viaEarlierGoroutine.func1")] () => {
        Ꮡmu.Lock();
        wʗ1[0] = (byte)'X';
        Ꮡmu.Unlock();
        close(doneʗ1);
    });
    @string s = (@string)b;
    Ꮡmu.Unlock();
    ᐸꟷ(done);
    return s == "fig"u8;
}

internal static nint /*n*/ viaDefer(ж<reader> Ꮡr) { nint n = default; GoFrame ᒐ = default; try {
    ref var r = ref Ꮡr.DerefOrNull();

    var b = r.buf;
    sstring s = (sstring)b;
    defer([GoFunc("viaDefer.func1")] (bool x, nint y) => {
        n += y;
        fmt.Println("defer", x);
    }, s == "fig"u8, len(s), ref ᒐ);
    r.next();
    n = 4;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static bool viaWider(slice<byte> b) {
    var c = b[..];
    var w = @unsafe.Slice(Ꮡ(c, 0).Reinterpret<byte, uint32>(), 1);
    @string s = (@string)b;
    w[0] = 0;
    return s == "figs"u8;
}

internal static nint kept(slice<byte> b, map<@string, nint> n, channel<nint> c) {
    sstring s = (sstring)b;
    if (s == "a"u8) {
        fmt.Println("a");
        return 1;
    } else if (s == "b"u8) {
        fmt.Println("b");
        return 2;
    }
    n["x"]++;
    nint total = 0;
    for (nint i = 0; i < len(s); i++) {
        if (s[i] == 'i') {
            total += (nint)s[i];
        }
    }
    switch (ᐧ) {
    case {} when s == "fig"u8: {
        c.ᐸꟷ(total);
        break;
    }}

    return total + len(s);
}

internal static partial void writes() {
    [GoFunc("writes.func1")] ж<reader> nr() => Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("field", viaField(nr()));
    fmt.Println("closure", viaClosure(slice<byte>("fig"u8)));
    var k = slice<byte>("fig"u8);
    fmt.Println("param", viaParam(k, k));
    fmt.Println("global", viaGlobal());
    fmt.Println("local", viaLocalAlias());
    var (ᴛ1, ᴛ2) = inPlaceAfterWrite(nr());
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println("operand", callOperand(nr()));
    fmt.Println("loop", inLoop(nr()));
    var (ᴛ3, ᴛ4) = viaAppend(slice<byte>("fig"u8));
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = viaChannel(slice<byte>("fig"u8));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8, ᴛ9) = viaOperand(nr());
    fmt.Println(ᴛ7, ᴛ8, ᴛ9);
    var (ᴛ10, ᴛ11, ᴛ12) = viaPointer();
    fmt.Println(ᴛ10, ᴛ11, ᴛ12);
    fmt.Println("switch", viaSwitch(nr(), 1), viaSwitch(nr(), 2));
    fmt.Println("goroutine", viaEarlierGoroutine(slice<byte>("fig"u8)));
    fmt.Println(viaDefer(nr()));
    fmt.Println("wider", viaWider(slice<byte>("figs"u8)));
    var c = new channel<nint>(1);
    fmt.Println("kept", kept(slice<byte>("fig"u8), new map<@string, nint>{}, c), kept(slice<byte>("a"u8), default, c), kept(slice<byte>("b"u8), default, c), ᐸꟷ(c));
    order();
}

} // end main_package
