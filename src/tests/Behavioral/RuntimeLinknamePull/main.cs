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

partial struct iface {
    internal uintptr typ;
    internal @unsafe.Pointer word;
}

/*linkname*/ internal static partial uintptr runtime_typehash(uintptr t, @unsafe.Pointer p, uintptr h) {
    return (uintptr)(uintptr)go.runtime_package.GoLinknameTypehash((uintptr)t, p, (uintptr)h);
}

internal static partial Func<T, uint64, uint64> defaultHasher<T>() {
    ref var zero = ref heap(builtin.GoZero<T>(), out var Ꮡzero);

    if (reflect.TypeOf(Ꮡzero).Elem().Kind() == reflect.Interface) {
        return [GoFunc("defaultHasher[...].func1")] (T value, uint64 seed) => {
            value = value.ΔCopy();
            ref var iValue = ref heap<any>((any)(value).OrTypedNilOf(), out var ᏑiValue);
            var i = ᏑiValue.Reinterpret<any, iface>();
            return (uint64)runtime_typehash(i.typ, i.word, (uintptr)seed);
        };
    } else {
        ref var iZero = ref heap<any>(out var ᏑiZero);

        iZero = (zero.ΔCopy()).OrTypedNilOf();
        var i = ᏑiZero.Reinterpret<any, iface>();
        var iʗ1 = i;
        return [GoFunc("defaultHasher[...].func2")] (T valueʗp, uint64 seed) => {
            ref var value = ref heap(valueʗp.ΔCopy(), out var Ꮡvalue);
            return (uint64)runtime_typehash(iʗ1.typ, @unsafe.Pointer.FromPinnedBox(Ꮡvalue), (uintptr)seed);
        };
    }
}

partial struct pair {
    internal nint n;
    internal @string s;
}

partial struct held {
    internal nint n;
    internal any v;
}

partial struct handle /*ж<pair>*/;

internal static partial void checkHash<K>(@string name, Func<K> key, K other) {
    other = other.ΔCopy();

    var hash = defaultHasher<K>();
    fmt.Println("typehash", name, hash(key(), 7) == hash(key(), 7), hash(key(), 7) == hash(other, 7), hash(key(), 7) == hash(key(), 8));
}

internal partial struct typeHashes_type /*dyn*/ {
    internal any a, b;
}

internal static partial void typeHashes() { GoFrame ᒐ = default; try {
    var (p, q) = (Ꮡ(new pair(1, "x")), Ꮡ(new pair(2, "x")));
    var (c, d) = (new channel<nint>(0), new channel<nint>(0));
    checkHash("int", [GoFunc("typeHashes.func1")] nint () => 7, 8);
    checkHash("string", [GoFunc("typeHashes.func2")] @string () => fmt.Sprint("k", (nint)7), (@string)"k8");
    checkHash("struct", [GoFunc("typeHashes.func3")] pair () => new pair(7, fmt.Sprint("k", (nint)7)), new pair(7, "k8"));
    checkHash("float", [GoFunc("typeHashes.func4")] float64 () => 1.5D, 2.5D);
    var pʗ1 = p;
    checkHash("pointer", [GoFunc("typeHashes.func5")] ж<pair> () => pʗ1, q);
    var pʗ2 = p;
    checkHash("named pointer", [GoFunc("typeHashes.func6")] handle () => pʗ2, new handle(q));
    var cʗ1 = c;
    checkHash("chan", [GoFunc("typeHashes.func7")] channel<nint> () => cʗ1, d);
    checkHash("struct with an interface", [GoFunc("typeHashes.func8")] held () => new held(1, fmt.Sprint((nint)5)), new held(1, (nint)5));

    foreach (var (_, vᴛ1) in range(slice<typeHashes_type>([new((nint)1, (nint)2), new((@string)"a", (@string)"b"), new(new pair(1, "a"), new pair(2, "a")), new(p.OrTypedNil(), q.OrTypedNil()), new(new handle(p), new handle(q)), new(array<nint>([1, 2]), array<nint>([2, 1]))]))) {
        ref var x = ref heap(new typeHashes_type(), out var Ꮡx);
        x = vᴛ1;

        var xʗ1 = x;
        checkHash(fmt.Sprintf("any of %T"u8, x.a), [GoFunc("typeHashes.func9")] any () => xʗ1.a, x.b);
    }

    var zero = 0.0D;
    var floats = defaultHasher<float64>();
    fmt.Println("typehash zeros:", floats(zero, 1) == floats(-zero, 1));

    defer([GoFunc("typeHashes.func10")] () => {
        fmt.Println("typehash recovered:", recover());
    }, ref ᒐ);
    defaultHasher<any>()(slice<nint>([1]), 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object textˢ = (@string)"text"u8;

internal static void header() {
    ref var a = ref heap<any>(out var Ꮡa);
    a = (nint)5;
    ref var b = ref heap<any>(out var Ꮡb);
    b = textˢ;
    ref var c = ref heap<any>(out var Ꮡc);
    c = (nint)6;
    ref var none = ref heap<any>(out var Ꮡnone);

    none = default;
    var h = Ꮡa.Reinterpret<any, iface>();
    fmt.Println("header:", h.typ == (Ꮡc.Reinterpret<any, iface>()).typ, h.typ == (Ꮡb.Reinterpret<any, iface>()).typ, (Ꮡnone.Reinterpret<any, iface>()).typ);

    global::go.golib.HeaderStore.Copy(h, Ꮡb.Reinterpret<any, iface>());
    fmt.Println("whole store:", a);

    var from = Ꮡc.Reinterpret<any, iface>();
    h.typ = from.typ;
    global::go.golib.HeaderStore.Commit(h);
    h.word = from.word;
    global::go.golib.HeaderStore.Commit(h);
    fmt.Println("field stores:", a);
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

partial struct flag /*bool*/;

internal static void bools() {
    var on = slice<bool>([true, true, true, true, true, true, true, true]);
    var off = new slice<bool>(8);
    memmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(off, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(on, 0)), 8);
    fmt.Println("bools moved:", off);
    memclrNoHeapPointers(@unsafe.Pointer.FromPinnedBox(Ꮡ(on, 4)), 4);
    fmt.Println("bools cleared:", on);
    memmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(on, 5)), @unsafe.Pointer.FromPinnedBox(Ꮡ(on, 0)), 3);
    fmt.Println("three moved:", on);

    var flags = slice<flag>([true, false, true, true]);
    memmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(flags, 1)), @unsafe.Pointer.FromPinnedBox(Ꮡ(flags, 0)), 3);
    fmt.Println("flags moved:", flags);
    memclrNoHeapPointers(@unsafe.Pointer.FromPinnedBox(Ꮡ(flags, 0)), 4);
    fmt.Println("flags cleared:", flags);

    var words = slice<int16>([1, 2, 3, 4]);
    memmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(words, 1)), 6);
    fmt.Println("words moved:", words);
    var halves = slice<float32>([1.5F, 2.5F, 3.5F]);
    memmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(halves, 1)), @unsafe.Pointer.FromPinnedBox(Ꮡ(halves, 0)), 8);
    fmt.Println("floats moved:", halves);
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

    bools();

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

    typeHashes();
    header();

    if (len(seen) == 0) {
        @throw("never reached");
    }
}

} // end main_package
