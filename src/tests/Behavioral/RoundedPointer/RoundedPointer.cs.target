namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;
using sync;

partial class main_package {

internal static void churn(nint n) {
    slice<slice<byte>> keep = default;
    for (nint i = 0; i < n; i++) {
        var b = new slice<byte>(700);
        if (i % 5 == 0) {
            keep = append(keep, b);
        }
    }
    runtime.GC();
    runtime.GC();
    runtime.KeepAlive(keep);
}

internal static UntypedInt align => 64;
internal static UntypedInt mask => /* align - 1 */ 63;

partial struct block {
    internal array<byte> pad = new(3);
    internal array<byte> data = new(200);
}

partial struct words {
    internal @string name;
    internal array<uint32> pair = new(2);
}

internal static uintptr variableMask = (uintptr)63, allOnes = ~(uintptr)0;

internal static uintptr at(@unsafe.Pointer p) { return (uintptr)p; }

internal static @unsafe.Pointer roundUp(@unsafe.Pointer p, uintptr n) {
    return @unsafe.MoveTo(@unsafe.Number(p, out var atᴛ1), (uintptr)((atᴛ1 + n - 1) & ~(n - 1)));
}

internal static slice<@unsafe.Pointer> spellings(slice<byte> buf) {
    var evalᴛ1 = @unsafe.SliceData(buf);
    var evalᴛ2 = roundUp(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), 64);
    return slice<@unsafe.Pointer>([
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ1), (uintptr)((atᴛ1 + 63) & ~(uintptr)63)),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ2), (uintptr)((atᴛ2 + (uintptr)mask) & ~(uintptr)(uintptr)mask)),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ3), (uintptr)((atᴛ3 + variableMask) & ~variableMask)),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ4), (uintptr)((atᴛ4 + 63) & (uintptr)~(uintptr)63)),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ5), (uintptr)((atᴛ5 + 63) & (allOnes << 6))),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ6), (uintptr)(((atᴛ6) + (uintptr)(align - 1)) & ~(uintptr)(align - 1))),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 63)), out var atᴛ7), (uintptr)((atᴛ7) & ~(uintptr)63)),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 63)), out var atᴛ8), (uintptr)(atᴛ8 & ~variableMask)),
        @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), ((uintptr)(((uintptr)0 - (uintptr)Ꮡ(buf, 0)) & 63))),
        @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), (64 - (uintptr)Ꮡ(buf, 0) % 64) % 64),
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(evalᴛ1), out var atᴛ9), (uintptr)((atᴛ9 + 63) & ~(uintptr)63)),
        evalᴛ2,
        @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), out var atᴛ10), (uintptr)((uintptr)(((uintptr)((atᴛ10 + 63) & ~(uintptr)63) + 64) & ~(uintptr)127) & ~(uintptr)63))
    ]);
}

internal static readonly ж<slice<byte>> ᏑglobalBuf = new StaticBox<slice<byte>>(new slice<byte>(100));
internal static ref slice<byte> globalBuf => ref ((StaticBox<slice<byte>>)ᏑglobalBuf).ValueSlot;

internal static @unsafe.Pointer globalAt = @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(globalBuf, 0)), out var atᴛ11), (uintptr)((atᴛ11 + 15) & ~(uintptr)15));

partial struct holder {
    internal @unsafe.Pointer at;
    internal nint n;
}

internal static bool rounded(ж<byte> p) { return (uintptr)((uintptr)p & 15) == 0; }

internal static void show(@string name, @unsafe.Pointer p) { fmt.Println(name, (uintptr)((uintptr)p & 15) == 0, ~@unsafe.Pointer.To<byte>(p)); }

internal static void places() { GoFrame ᒐ = default; try {
    var buf = new slice<byte>(200);
    foreach (var i in range(len(buf))) {
        buf[i] = 3;
    }
    (globalBuf[0], globalBuf[15]) = (1, 1);
    churn(50);
    (@unsafe.Pointer.To<byte>(globalAt)).Value = 9;
    nint n = 0;
    foreach (var (_, x) in range(globalBuf)) {
        n += (nint)x;
    }
    fmt.Println("a package variable", n >= 9 && n <= 11);

    var bufʗ1 = buf;
    [GoFunc("places.func1")] ж<byte> f(nint i) => @unsafe.Pointer.To<byte>(@unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(bufʗ1, i)), out var atᴛ1), (uintptr)((atᴛ1 + 15) & ~(uintptr)15)));
    {
        var p = f(1); if (rounded(p) && @unsafe.Pointer.FromPinnedBox(p) == @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 1)), out var atᴛ2), (uintptr)((atᴛ2 + 15) & ~(uintptr)15))) {
            fmt.Println("a closure and a condition", p.Value);
        }
    }
    nint steps = 0;
    for (@unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)); @unsafe.MoveTo(@unsafe.Number(p, out var atᴛ3), (uintptr)(atᴛ3 & ~(uintptr)15)) != @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 64)), out var atᴛ4), (uintptr)((atᴛ4 + 15) & ~(uintptr)15)); p = @unsafe.Add(p, 1)) {
        steps++;
    }
    fmt.Println("a loop", steps >= 64 && steps < 80);
    defer(ᴛ1 => show("a deferred call", ᴛ1), @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 2)), out var atᴛ5), (uintptr)((atᴛ5 + 15) & ~(uintptr)15)), ref ᒐ);
    var h = slice<holder>([new(at: @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 3)), out var atᴛ6), (uintptr)((atᴛ6 + 15) & ~(uintptr)15)), n: 1)]);
    churn(50);
    show("a literal", h[0].at);
    show("a generic function", roundTo<uint32>(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 5)), 16));
    switch (@unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 3)), out var atᴛ7), (uintptr)((atᴛ7 + 15) & ~(uintptr)15))) {
    case var ᴛ when ᴛ == h[0].at: {
        fmt.Println("a switch", true);
        break;
    }}

} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @unsafe.Pointer roundTo<T>(@unsafe.Pointer p, T n)
    where T : /* uint32 | uint64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return @unsafe.MoveTo(@unsafe.Number(p, out var atᴛ1), (uintptr)((atᴛ1 + (uintptr)builtin.ConvertToUInt64<T>(n) - 1) & ~(uintptr)builtin.ConvertToUInt64<T>(n - builtin.ConvertToType<T>(1))));
}

[global::go.golib.GoInlineLayout(Size = 48, Align = 8), StructLayout(LayoutKind.Explicit, Size = 48)] partial struct Δrecord {
    [FieldOffset(0)] internal byte tag;
    [FieldOffset(8)] internal array4<nint> arr;
    [FieldOffset(40)] internal nint n;
}

partial struct three {
    internal nint a, b, c;
}

partial struct header {
    internal uint32 first, second;
}

internal static void moves() {
    var s = slice<int32>([1, 2, 3, 4]);
    @unsafe.Pointer end = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), 16);
    nint n = 0;
    for (@unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)); p != end; p = @unsafe.Add(p, 4)) {
        n += (nint)(~@unsafe.Pointer.To<int32>(p));
    }
    @unsafe.Pointer far = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 3)), 400);
    var back = @unsafe.Pointer.To<int32>(@unsafe.Add(far, -400));
    var evalᴛ1 = back == Ꮡ(s, 3);
    var evalᴛ2 = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), 8);
    fmt.Println("a walk", n, back.Value, evalᴛ1, (uintptr)far - (uintptr)end, ~@unsafe.Pointer.To<int64>(evalᴛ2));
    var c = s[..2];
    fmt.Println("within the capacity", ~@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(c, 0)), 12)));
    ref var q = ref heap<three>(new three(1, 2, 3), out var Ꮡq);
    (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡq.Ꮡa), 16))).Value = 30;
    var evalᴛ3 = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡq.Ꮡc), -8);
    fmt.Println("a struct of numbers", q, ~@unsafe.Pointer.To<nint>(evalᴛ3));
    var t = Ꮡ(new Δrecord(n: 9));
    (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t), /* unsafe.Offsetof(t.n) */ (uintptr)40))).Value = 10;
    var m = @unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t.Ꮡn), 0));
    churn(50);
    m.Value++;
    fmt.Println("from the struct", t.n, m == t.Ꮡn, new map<ж<nint>, nint>{[t.Ꮡn] = 1}[m]);
    var b = slice<byte>([0, 0, 0, 0, 1, 0, 0, 0]);
    var h = @unsafe.Pointer.To<header>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 4));
    fmt.Println("a short buffer", h.first);
    @string str = "abcdef";
    fmt.Println("a string", ~@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(str[1..3])), 3)));
}

internal static void main() {
    ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3, 4]), out var Ꮡa);
    var p = @unsafe.Pointer.To<nint>(@unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0)), out var atᴛ1), (uintptr)((atᴛ1 + 9) & ~(uintptr)7)));
    var q = @unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0)), 8));
    fmt.Println("equality", p == q, p == Ꮡa.at<nint>(1), q == Ꮡa.at<nint>(1), new map<ж<nint>, nint>{[q] = 1}[p], new map<ж<nint>, nint>{[Ꮡa.at<nint>(1)] = 1}[p], new map<ж<nint>, nint>{[p] = 1}[Ꮡa.at<nint>(1)], new map<any, nint>{[p.OrTypedNil()] = 1}[Ꮡa.at<nint>(1)], p.Value);

    var buf = new slice<byte>(400);
    var ps = spellings(buf);
    nint same = 0;
    nint held = 0;
    foreach (var (_, s) in range(ps[..12])) {
        if (s == ps[0] && (uintptr)((uintptr)s & 63) == 0) {
            same++;
        }
    }
    churn(200);
    foreach (var (i, s) in range(ps)) {
        (@unsafe.Pointer.To<byte>(s)).Value = (byte)(i + 1);
        var off = (uintptr)s - (uintptr)Ꮡ(buf, 0);
        if (off < 400 && buf[off] == (byte)(i + 1)) {
            held++;
        }
    }
    fmt.Println("spellings", len(ps), same, held);

    nint wrong = 0;
    for (nint i = 0; i < 200; i++) {
        var b = new slice<byte>(256 + 63);
        @unsafe.Pointer atΔ1 = @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), out var atᴛ2), (uintptr)((atᴛ2 + 63) & ~(uintptr)63));
        nint off = (nint)((uintptr)atΔ1 - (uintptr)Ꮡ(b, 0));
        churn(20);
        var w = @unsafe.Pointer.ToArray<byte>(atΔ1, 256);
        foreach (var k in range(w, 256)) {
            w.ElementRef(k) = (byte)(k + i);
        }
        churn(20);
        var u = @unsafe.Slice(@unsafe.Pointer.To<byte>(atΔ1), 256);
        foreach (var k in range(len(u))) {
            if (u[k] != (byte)(k + i) || b[off + k] != (byte)(k + i)) {
                wrong++;
                break;
            }
        }
        b[off] = 200;
        if (~@unsafe.Pointer.To<byte>(atΔ1) != 200) {
            wrong++;
        }
    }
    fmt.Println("buffers wrong", wrong);

    @unsafe.Pointer only = func([GoFunc("main.func1")] @unsafe.Pointer () => {
        var b = new slice<byte>(200);
        foreach (var i in range(len(b))) {
            b[i] = 7;
        }
        return @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), out var atᴛ3), (uintptr)((atᴛ3 + 63) & ~(uintptr)63));
    })();
    churn(300);
    nint sum = 0;
    foreach (var (_, x) in range(@unsafe.Slice(@unsafe.Pointer.To<byte>(only), 100))) {
        sum += (nint)x;
    }
    fmt.Println("the only pointer to its buffer", sum);

    var bl = Ꮡ(new block());
    @unsafe.Pointer f = @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(bl.at(block.Ꮡdata, 0)), out var atᴛ4), (uintptr)((atᴛ4 + 15) & ~(uintptr)15));
    churn(100);
    (@unsafe.Pointer.To<byte>(f)).Value = 5;
    nint n = 0;
    foreach (var (_, x) in range(bl.data.ΔRangeSnapshot())) {
        n += (nint)x;
    }
    fmt.Println("a field", n);

    ref var arr = ref heap<array<byte>>(new byte[]{}.array(128), out var Ꮡarr);
    @unsafe.Pointer g = @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(Ꮡarr), out var atᴛ5), (uintptr)((atᴛ5 + 63) & ~(uintptr)63));
    churn(100);
    (@unsafe.Pointer.To<byte>(g)).Value = 6;
    n = 0;
    foreach (var (_, x) in range(arr.ΔRangeSnapshot())) {
        n += (nint)x;
    }
    fmt.Println("an array variable", n);

    var flags = slice<uint32>([0, 0x01020304, 0]);
    var bp = @unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(flags, 1)), 2));
    var addr32 = @unsafe.Pointer.To<uint32>(@unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(bp), out var atᴛ6), (uintptr)(atᴛ6 & ~(uintptr)3)));
    var shift = ((uintptr)((uintptr)bp & 3)) * 8;
    churn(100);
    atomic.AddUint32(addr32, ((uint32)1).Lsh((uint64)(shift)));
    fmt.Printf("atomic %x %v\n"u8, flags, addr32 == Ꮡ(flags, 1));

    @string str = "a string that is long enough to round into, twice over";
    @unsafe.Pointer sp = @unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(str)), out var atᴛ7), (uintptr)((atᴛ7 + 7) & ~(uintptr)7));
    churn(50);
    var so = (uintptr)sp - (uintptr)@unsafe.StringData(str);
    fmt.Println("a string", ~@unsafe.Pointer.To<byte>(sp) == str[so], so < 8);

    fmt.Println("nil", @unsafe.MoveTo(@unsafe.Number((@unsafe.Pointer)default, out var atᴛ8), (uintptr)(atᴛ8 & ~(uintptr)63)) == nil, at(@unsafe.MoveTo(@unsafe.Number((@unsafe.Pointer)default, out var atᴛ9), (uintptr)((atᴛ9 + 100) & ~(uintptr)63))));

    var ws = Ꮡ(new words(name: "w", pair: array<uint32>([1, 2])));
    var wp = @unsafe.Pointer.To<uint32>(@unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(ws.at(words.Ꮡpair, 1)), out var atᴛ10), (uintptr)(atᴛ10 & ~(uintptr)3)));
    churn(50);
    wp.Value = 9;
    fmt.Println("beside a string", ws.pair, ws.name);
    places();
    moves();
}

} // end main_package
