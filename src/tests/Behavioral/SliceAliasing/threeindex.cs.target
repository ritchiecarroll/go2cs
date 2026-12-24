namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct counts /*[]nint*/;

partial struct anys /*[]any*/;

partial struct words /*[]@string*/;

partial struct octets /*[]byte*/;

internal static @string String(this octets o) { return fmt.Sprintf("octets%d"u8, (slice<byte>)o); }

/*[2]*/ partial struct pairs /*[]array<nint>*/;

partial struct holdsCounts {
    internal counts c;
}

partial struct overCounts /*counts*/;

internal static S full<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return builtin.subslice3<S, E>(s, 1, 2, 3); }

internal static void threeIndex() { GoFrame ᒐ = default; try {
    ref var a = ref heap<counts>(new counts(new nint[]{1, 2, 3, 4}.slice()), out var Ꮡa);
    var b = a.slice(1, 2, 3);
    a[1] = 9;
    fmt.Printf("%v %d %d %T\n"u8, b, len(b), cap(b), b);
    b[0] = 7;
    b = append(b, (nint)8);
    fmt.Println(a);
    b = append(b, (nint)5);
    b[0] = 6;
    fmt.Println(a, b, cap(b) > 2);

    var x = new anys(new any[]{(nint)1, (@string)"b", (nint)3}.slice());
    var y = x.slice(0, 2, 2);
    x[1] = (@string)"z";
    fmt.Println(y, len(y), cap(y));

    var w = new words(new @string[]{"a", "b", "c"}.slice());
    var (low, high) = ((uint8)1, (int64)2);
    var v = w.slice(low, (nint)(high), (nint)(high));
    w[1] = "q";
    fmt.Println(v);

    var o = new octets(new byte[]{1, 2, 3, 4}.slice());
    var p = o.slice(0, 2, 2);
    o[0] = 77;
    fmt.Println(p, o.slice(1, 3, 4), len(o.slice(4, 4, 4)));

    var q = new pairs(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2));
    var r = q.slice(0, 1, 1);
    q[0][1] = 5;
    fmt.Println(r);

    var h = new holdsCounts(new counts(new nint[]{1, 2, 3}.slice()));
    var k = h.c.slice(0, 1, 1);
    h.c[0] = 6;
    fmt.Println(k);

    var pa = Ꮡa;
    var d = (pa.ValueSlot).slice(1, 2, 3);
    (pa.ValueSlot)[1] = 13;
    fmt.Println(d, full<counts, nint>(a));

    var u = new overCounts(new nint[]{1, 2, 3}.slice());
    var t = u.slice(1, 2, 2);
    u[1] = 14;
    fmt.Printf("%v %T\n"u8, t, t);

    counts n = default;
    fmt.Println(n.slice(0, 0, 0) == nil, len(n.slice(0, 0, 0)), a.slice(1, 1, 1) == nil);

    defer([GoFunc("threeIndex.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    nint i = 5;
    fmt.Println(a.slice(1, 2, i));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
