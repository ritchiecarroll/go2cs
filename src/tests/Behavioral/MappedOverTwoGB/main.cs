global using whole = go.ж<go.array<byte>>;

namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using crc32 = hash.crc32_package;
using os = os_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using hash;

partial class main_package {

internal static UntypedInt size => /* 5 << 30 */ 5368709120;

partial struct mapping /*[]byte*/;

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panics:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() { GoFrame ᒐ = default; try {
    var (f, err) = os.CreateTemp("", "mapped");
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    defer(os.Remove, f.Name(), ref ᒐ);
    var fʗ1 = f;
    defer(() => fʗ1.Close(), ref ᒐ);
    var errΔ1 = f.Truncate(size); if (errΔ1 != nil) {
        fmt.Println(errΔ1);
        return;
    }
    (var b, err) = syscall.Mmap((nint)f.Fd(), 0, size, (nint)((nint)syscall.PROT_READ | (nint)syscall.PROT_WRITE), syscall.MAP_SHARED);
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    fmt.Println("len and cap", len(b), cap(b));

    foreach (var (i, at) in range(slice<nint>([0, (nint)(2147483648L - 1), unchecked((nint)(2147483648L)), unchecked((nint)(4294967295L)), unchecked((nint)(4294967296L)), unchecked((nint)(4294967301L)), unchecked((nint)(5368709119L))]))) {
        b[at] = (byte)(i + 1);
    }
    var p = Ꮡ(b, unchecked((nint)(4294967301L)));
    p.Value += 100;
    var q = @unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), ((uintptr)1 << 32) + 5));
    fmt.Println("elements", b[0], b[(nint)(2147483648L - 1)], b[unchecked((nint)(2147483648L))], b[unchecked((nint)(4294967295L))], b[unchecked((nint)(4294967296L))], b[5], q.Value, b[unchecked((nint)(5368709119L))], p == q);

    var s = b.slice((nint)(2147483648L - 4), unchecked((nint)(2147483652L)));
    copy(s, "acrossit"u8);
    fmt.Println("slice", (@string)(b.slice((nint)(2147483648L - 4), unchecked((nint)(2147483652L)))), len(b.slice(unchecked((nint)(2147483648L)))), cap(b.slice(unchecked((nint)(4294967296L)), unchecked((nint)(4294967297L)))), cap(b.slice(1, 2, unchecked((nint)(4294967296L)))));
    nint n = copy(b.slice(unchecked((nint)(4294967292L))), s);
    fmt.Println("copy into the rest", n, (@string)(b.slice(unchecked((nint)(4294967292L)), unchecked((nint)(4294967300L)))));
    var small = new slice<byte>(8);
    fmt.Println("copy out of the rest", copy(small, b.slice(unchecked((nint)(4294967292L)))), (@string)small);
    fmt.Println("append", (@string)append(b.slice((nint)(2147483648L - 4), unchecked((nint)(2147483648L)), unchecked((nint)(2147483656L))), ((@string)"XY").ꓸꓸꓸ), (@string)(b.slice(unchecked((nint)(2147483648L)), unchecked((nint)(2147483650L)))));
    var arr = new array<byte>(b[(int)((nint)(2147483648L - 4))..], 4);
    fmt.Println("array", (@string)(arr[..]));

    b[unchecked((nint)(3221225472L))] = 7;
    nint count = 0;
    nint last = 0;
    foreach (var i in range(len(b.slice(unchecked((nint)(4294967294L)), unchecked((nint)(4294967298L)))))) {
        count++;
        last = i;
    }
    fmt.Println("range", count, last);
    nint far = 0;
    foreach (var (i, v) in range(b.slice(unchecked((nint)(3221224472L))))) {
        if (v == 7) {
            far = i;
            break;
        }
    }
    fmt.Println("range over 2 GB and more finds", far);

    var m = (mapping)b;
    m[unchecked((nint)(4294967305L))] = 9;
    copy(m.slice(unchecked((nint)(4294967306L))), "named"u8);
    var r = Ꮡ(m, unchecked((nint)(4294967305L)));
    fmt.Println("defined type", len(m), r.Value, (@string)(slice<byte>)m.slice(unchecked((nint)(4294967306L)), unchecked((nint)(4294967311L))));
    var a = array<byte>.AliasPointer(Ꮡ(b, 0), unchecked((nint)281474976710655));
    var x = a.ElementRef(unchecked((nint)(4294967305L)));
    var t = a.slice(unchecked((nint)(4294967306L)), unchecked((nint)(4294967311L)));
    var y = a.at<byte>(unchecked((nint)(4294967306L)));
    fmt.Println("array pointer", x, (@string)t, y.Value, (/* len(a) */ unchecked((nint)281474976710655)));
    a.ElementRef(unchecked((nint)(4294967305L)))++;
    var u = @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, uint64>(), size / 8);
    u[size / 8 - 1] = 0x0102030405060708UL;
    fmt.Println("uint64", len(u), b[unchecked((nint)(5368709119L))], b[unchecked((nint)(4294967305L))]);
    var z = @unsafe.Slice(Ꮡ(b, unchecked((nint)(2147483648L))), unchecked((nint)(2684354560L)));
    z[unchecked((nint)(2147483648L))] = 77;
    fmt.Println("unsafe.Slice", len(z), b[unchecked((nint)(4294967296L))], @unsafe.SliceData(z) == Ꮡ(b, unchecked((nint)(2147483648L))));

    (b[unchecked((nint)(5368709117L))], b[unchecked((nint)(5368709118L))]) = (200, 201);
    fmt.Println("search", bytes.IndexByte(b, 200), bytes.Index(b, [200, 201]), bytes.IndexByte(b.slice(unchecked((nint)(4294967296L))), 202));
    fmt.Println("count and compare", bytes.Count(b, [200]), bytes.Compare(b.slice(unchecked((nint)(4294967360L))), b.slice(unchecked((nint)(2147483712L)), unchecked((nint)(3221225536L)))));
    fmt.Println("crc32", crc32.ChecksumIEEE(b[(int)((nint)(2147483648L - 64))..]));
    var bʗ1 = b;
    @try("a length past the address space", [GoFunc("main.func1")] () => {
        _ = @unsafe.Slice(Ꮡ(bʗ1, 0).Reinterpret<byte, uint64>(), unchecked((nint)(2305843009213693952L)));
    });
    var bʗ2 = b;
    @try("an index past the end", [GoFunc("main.func2")] () => {
        nint i = size;
        _ = bʗ2[i];
    });
    var bʗ3 = b;
    @try("a bound past the end", [GoFunc("main.func3")] () => {
        nint i = unchecked((nint)(5368709121L));
        _ = bʗ3.slice(0, i);
    });

    var errΔ2 = syscall.Munmap(b); if (errΔ2 != nil) {
        fmt.Println(errΔ2);
    }
    fmt.Println("done");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
