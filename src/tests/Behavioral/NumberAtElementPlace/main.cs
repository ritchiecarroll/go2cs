namespace go;

using binary = encoding.binary_package;
using fmt = fmt_package;
using Δmath = math_package;
using @unsafe = unsafe_package;
using encoding;

partial class main_package {

internal const nint wordSize = /* int(unsafe.Sizeof(uintptr(0))) */ 8;

internal static nint maskBytes(/*[4]*/ array<byte> key, nint pos, slice<byte> b) {
    key = key.Clone();

    if (len(b) < 2 * wordSize) {
        foreach (var i in range(len(b))) {
            b[i] ^= (byte)(key[(pos & 3)]);
            pos++;
        }
        return pos & 3;
    }
    nint nΔ1 = (nint)(uintptr)Ꮡ(b, 0) % wordSize; if (nΔ1 != 0) {
        nΔ1 = wordSize - nΔ1;
        foreach (var i in range(len(b.slice(0, nΔ1)))) {
            b[i] ^= (byte)(key[(pos & 3)]);
            pos++;
        }
        b = b.slice(nΔ1);
    }
    ref var k = ref heap(new array<byte>(8), out var Ꮡk);
    foreach (var i in range(len(k))) {
        k[i] = key[((pos + i) & 3)];
    }
    var kw = ~Ꮡk.Reinterpret<array<byte>, uintptr>();
    nint n = (len(b) / wordSize) * wordSize;
    for (nint i = 0; i < n; i += wordSize) {
        @unsafe.At<byte, uintptr>(b, 0, (uintptr)i) ^= kw;
    }
    b = b.slice(n);
    foreach (var i in range(len(b))) {
        b[i] ^= (byte)(key[(pos & 3)]);
        pos++;
    }
    return pos & 3;
}

partial struct frame {
    internal array<byte> head = new(16);
    internal slice<byte> body;
    internal array<uint64> nums = new(4);
}

partial struct word /*num:uint64*/;
partial struct bytesOf /*[]byte*/;

internal static slice<@string> trace;

internal static T log<T>(@string name, T x) {
    x = x.ΔCopy();

    trace = append(trace, name);
    return x;
}

internal static void reads(slice<byte> b) {
    var evalᴛ1 = binary.LittleEndian.Uint64(b);
    fmt.Println("read", @unsafe.At<byte, uint32>(b, 0, 4), @unsafe.At<byte, uint16>(b, 2, 1),
        @unsafe.At<byte, uint64>(b, 8, 0), @unsafe.At<byte, int8>(b, 1, -1),
        @unsafe.At<byte, uint64>(b, 8, (uintptr)0 - 8) == evalᴛ1);
    fmt.Println(Δmath.Float64frombits(@unsafe.At<byte, uint64>(b, 0, 8)) == @unsafe.At<byte, float64>(b, 0, 8));
}

internal static partial void main() {
    var b = new slice<byte>(100);
    foreach (var i in range(len(b))) {
        b[i] = (byte)(i * 7);
    }
    var c = appendꓸꓸꓸ(slice<byte>(default), b);
    foreach (var pos in range(4)) {
        nint pΔ1 = maskBytes(array<byte>([1, 2, 3, 4]), pos, b.slice(pos));
        nint qΔ1 = pos;
        foreach (var i in range(len(c.slice(pos)))) {
            c[pos + i] ^= (byte)(array<byte>([1, 2, 3, 4])[(qΔ1 & 3)]);
            qΔ1++;
        }
        fmt.Println("mask", pΔ1 == (qΔ1 & 3), ((sstring)b) == ((sstring)c));
    }
    reads(b);

    @unsafe.At<byte, uint32>(b, 0, 4) = 0x01020304;
    @unsafe.At<byte, uint32>(b, 8, 4) = 5;
    @unsafe.At<byte, uint32>(b, 8, 4)++;
    @unsafe.At<byte, int32>(b, 8, 4) -= 16;
    fmt.Println("store", b[..16]);

    nint x = 0;
    nint y = 8;
    (@unsafe.At<byte, uint64>(b, 0, x), @unsafe.At<byte, uint64>(b, 0, y)) = (@unsafe.At<byte, uint64>(b, 0, y), @unsafe.At<byte, uint64>(b, 0, x));
    fmt.Println("swap", b[..16]);

    var f = Ꮡ(new frame(body: b[16..32]));
    @unsafe.At<byte, uint64>(f.head, 0, 8) = Δmath.MaxUint32;
    @unsafe.At<uint64, byte>(f.nums, 1, 3) = 1;
    @unsafe.At<byte, uint16>(f.body, 2, 2) = 0xffff;
    fmt.Println("fields", f.head, f.nums, f.body, b[16..22]);

    ref var local = ref heap(new array<int32>(4), out var Ꮡlocal);
    @unsafe.At<int32, int64>(local, 1, 4) = -1;
    ref var other = ref heap<array<int32>>(local.Clone(), out var Ꮡother);
    @unsafe.At<int32, int64>(other, 0, 0) = 3;
    fmt.Println("arrays", local, other);

    var @short = b.slice(40, 44, 60);
    var evalᴛ1 = b[44..];
    var evalᴛ2 = binary.LittleEndian.Uint64(evalᴛ1);
    fmt.Println("past the length", @unsafe.At<byte, uint64>(@short, 0, 4) == evalᴛ2);

    var fs = slice<float64>([1.5D, 2.5D]);
    fmt.Println("floats", @unsafe.At<float64, uint64>(fs, 0, 8), @unsafe.At<float64, uint32>(fs, 1, 4));

    (@unsafe.Pointer.To<word>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 8))).Value = 9;
    var d = (bytesOf)b;
    (@unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(d, 0)), 8))).Value = 10;
    fmt.Println("defined", b[8..16]);

    @unsafe.At<byte, uint32>(log("s", b), log<nint>("i", 4), (uintptr)log<nint>("n", 4)) = log("v", (uint32)77);
    fmt.Println("order", trace, b[8]);

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("panic", recover());
        }, ref ᒐ);
        slice<byte> none = default;
        nint i = 3;
        fmt.Println(@unsafe.At<byte, uint32>(none, i, 4));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var bʗ1 = b;
    [GoFunc("main.func2")] uint32 g(nint i) => @unsafe.At<byte, uint32>(bʗ1, 0, i);
    var h = new channel<uint32>(1);
    var gʗ1 = g;
    var hʗ1 = h;
    goǃ([GoFunc("main.func3")] () => {
        hʗ1.ᐸꟷ(gʗ1(4));
    });
    fmt.Println("closure", ᐸꟷ(h) == g(4));
    var p = @unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 4));
    p.Value = 6;
    var q = @unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 4)).nilcheck();
    q.Value++;
    var evalᴛ3 = g(4);
    fmt.Println("pointer kept", b[4], evalᴛ3);
    var sum = (uint32)0;
    for (nint i = 0; i + 4 <= len(b); i += 4) {
        sum += @unsafe.At<byte, uint32>(b, 0, (uintptr)i);
    }
    fmt.Println("sum", sum);
}

} // end main_package
