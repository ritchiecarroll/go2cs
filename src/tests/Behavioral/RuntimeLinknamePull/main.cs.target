namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using time = time_package;
using @unsafe = unsafe_package;

partial class main_package {

/*linkname*/ public static partial int64 NanoTime() {
    return go.runtime_package.GoLinknameNanotime();
}

/*linkname*/ public static partial int64 CPUTicks() {
    return go.runtime_package.GoLinknameCputicks();
}

partial struct stringStruct {
    internal @unsafe.Pointer str;
    internal nint len;
}

/*linkname*/ internal static partial uintptr memhash(@unsafe.Pointer p, uintptr h, uintptr s) {
    return (uintptr)(uintptr)go.runtime_package.GoLinknameMemhash(p, (uintptr)h, (uintptr)s);
}

public static uint64 MemHash(slice<byte> dataʗp) {
    ref var data = ref heap(dataʗp, out var Ꮡdata);

    var ss = Ꮡdata.Reinterpret<slice<byte>, stringStruct>();
    return (uint64)memhash(ss.str, 0, (uintptr)ss.len);
}

public static uint64 MemHashString(@string strʗp) {
    ref var str = ref heap(strʗp, out var Ꮡstr);

    var ss = Ꮡstr.Reinterpret<@string, stringStruct>();
    return (uint64)memhash(ss.str, 0, (uintptr)ss.len);
}

internal static uint64 hashString(@string sʗp, uint64 seed) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    if (s == ""u8) {
        return seed;
    }
    var strh = Ꮡs.Reinterpret<@string, reflect.StringHeader>();
    return (uint64)memhash(@unsafe.Pointer.FromHeaderData(strh), (uintptr)seed, (uintptr)strh.Len);
}

/*linkname*/ internal static partial uintptr strhash(@unsafe.Pointer p, uintptr h) {
    return (uintptr)(uintptr)go.runtime_package.GoLinknameStrhash(p, (uintptr)h);
}

/*linkname*/ internal static partial void memclrNoHeapPointers(@unsafe.Pointer p, uintptr n) {
    go.runtime_package.GoLinknameMemclrNoHeapPointers(p, (uintptr)n);
}

public static void Memclr(slice<byte> b) {
    if (len(b) == 0) {
        return;
    }
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
    memclrNoHeapPointers(p, (uintptr)len(b));
}

/*linkname*/ internal static partial void memmove(@unsafe.Pointer to, @unsafe.Pointer from, uintptr n) {
    go.runtime_package.GoLinknameMemmove(to, from, (uintptr)n);
}

internal static UntypedInt maxArrayLen => /* 1<<50 - 1 */ 1125899906842623;

/*linkname*/ internal static partial @unsafe.Pointer mallocgc(uintptr size, @unsafe.Pointer typ, bool needzero) {
    return go.runtime_package.GoLinknameMallocgc((uintptr)size, typ, needzero);
}

public static slice<byte> New(nint len, nint cap) {
    @unsafe.Pointer ptr = mallocgc((uintptr)cap, nil, false);
    return @unsafe.Pointer.View<byte>(ptr, 0, len, cap, 1125899906842623);
}

internal static slice<byte> /*b*/ dirtyBytes(nint len, nint cap) {
    @unsafe.Pointer p = mallocgc((uintptr)cap, nil, false);
    return @unsafe.Slice(@unsafe.Pointer.To<byte>(p), cap).slice(0, len);
}

/*linkname*/ internal static partial void @throw(@string s) {
    go.runtime_package.GoLinknameThrow(s);
}

internal static void main() {
    var (a, b) = (slice<byte>("a key of the cache"u8), slice<byte>("a key of the cache"u8));
    fmt.Println("equal bytes:", MemHash(a) == MemHash(b), "string:", MemHash(a) == MemHashString("a key of the cache"));
    fmt.Println("other bytes:", MemHash(a) == MemHash(slice<byte>("another key"u8)), "part:", MemHash(a[2..5]) == MemHashString("key"));
    fmt.Println("empty:", MemHash(default) == MemHash([]), MemHashString("") == MemHash(default));

    ref var s = ref heap<@string>("one string", out var Ꮡs);
    fmt.Println("header:", hashString(s, 7) == hashString("one " + s[4..], 7), hashString(s, 7) == hashString(s, 8), hashString("", 9));

    ref var t = ref heap<@string>("one " + s[4..], out var Ꮡt);
    fmt.Println("strhash:", strhash(@unsafe.Pointer.FromPinnedBox(Ꮡs), 3) == strhash(@unsafe.Pointer.FromPinnedBox(Ꮡt), 3), strhash(@unsafe.Pointer.FromPinnedBox(Ꮡs), 3) == strhash(@unsafe.Pointer.FromPinnedBox(Ꮡs), 4));

    var seen = new map<uint64, bool>{};
    for (nint i = 0; i < 1000; i++) {
        seen[MemHashString(fmt.Sprint("key", i))] = true;
    }
    fmt.Println("distinct:", len(seen));

    var (start, ticks) = (NanoTime(), CPUTicks());
    time.Sleep(20 * time.Millisecond);
    var elapsed = (time.Duration)(NanoTime() - start);
    fmt.Println("nanotime:", elapsed >= 20 * time.Millisecond, elapsed < (time.Duration)(10000000000L), "cputicks:", CPUTicks() > ticks);

    var buf = slice<byte>([1, 2, 3, 4, 5, 6]);
    Memclr(buf[1..4]);
    Memclr(default);
    fmt.Println("cleared:", buf);

    memmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(buf, 2)), 4);
    fmt.Println("moved:", buf);

    var batch = New(0, 16);
    batch = append(batch, ((@string)"a write batch").ꓸꓸꓸ);
    fmt.Println("rawalloc:", (@string)batch, len(batch), cap(batch));
    batch = append(batch, ((@string)" that grows past its buffer").ꓸꓸꓸ);
    fmt.Println("grown:", (@string)batch, len(batch));

    var head = New(12, 32);
    copy(head, "header"u8);
    fmt.Println("header bytes:", (@string)(head[..6]), len(head), cap(head));

    var raw = dirtyBytes(3, 8);
    copy(raw, "xyz"u8);
    fmt.Println("dirtmake:", (@string)raw, len(raw), cap(raw));

    if (len(seen) == 0) {
        @throw("never reached");
    }
}

} // end main_package
