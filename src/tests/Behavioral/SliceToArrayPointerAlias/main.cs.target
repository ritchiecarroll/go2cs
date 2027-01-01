namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static void writeThrough(slice<byte> dst) {
    var d = Ꮡ(array<byte>.Alias(dst, 4));
    d.Value[0] = 0x11;
    d.Value[1] = 0x22;
    d.Value[2] = 0x33;
    d.Value[3] = 0x44;
}

internal static /*[4]*/ array<byte> valueCopy(slice<byte> src) {
    var a = new array<byte>(src, 4);
    a[0] = 0xff;
    return a.Clone();
}

internal static void premultiplyLike(slice<byte> dst, slice<byte> src) {
    for (; len(src) >= 4; (dst, src) = (dst[4..], src[4..])) {
        var d = Ꮡ(array<byte>.Alias(dst, 4));
        var s = Ꮡ(array<byte>.Alias(src, 4));
        if (s.Value[3] == 0x00) {
            (d.Value[0], d.Value[1], d.Value[2], d.Value[3]) = (0, 0, 0, 0);
        } else if (s.Value[3] == 0xff) {
            copy(d.slice(), s.slice());
        } else {
            d.Value[0] = (byte)(s.Value[0] / 2);
            d.Value[1] = (byte)(s.Value[1] / 2);
            d.Value[2] = (byte)(s.Value[2] / 2);
            d.Value[3] = s.Value[3];
        }
    }
}

partial struct tag /*[2]byte*/;

internal static byte first(this tag t) {
    t = t.Clone();

    return t[0];
}

internal static byte scribble(this tag t) {
    t = t.Clone();

    t[0] ^= (byte)(0xff);
    return t[0];
}

internal static void set(this ref tag t, byte b) { t.Value[0] = b; }

partial struct cell {
    internal nint id;
    internal tag tag;
}

internal static void bump(this ref cell c) { c.id++; }

partial interface bumper {
    void bump();
}

partial struct cellPointers /*[1]ж<cell>*/;

partial struct holder {
    internal array<byte> key = new(4);
}

internal static partial void recovered(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        fmt.Println(name, "panic:", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static /*[4]*/ array<byte> four(slice<byte> b) { return new array<byte>(b, 4); }

internal static partial void reads(@string name, slice<byte> b) {
    var a = new array<byte>(b, 8);
    var was = b[1];
    b[1] = 0xee;
    fmt.Println(name, "copy", a[1] == was, b[1]);
    b[1] = was;
    a[0]++;
    fmt.Println(name, "apart", a[0] == (byte)(b[0] + 1));

    array<byte> v = new array<byte>(b[2..], 2);
    var h = new holder(key: new array<byte>(b, 4));
    var hs = slice<holder>([new(new array<byte>(b[1..], 4)), new(new array<byte>(b[2..], 4))]);
    var m = GoReflect.WithMapKeyDims(new map<array<byte>, @string>{[new array<byte>(b, 4)] = "found"}, 4);
    var c = new channel<array<byte>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    c.ᐸꟷ(new array<byte>(b[6..], 2));
    var evalᴛ1 = new array<byte>(b, 4);
    var evalᴛ2 = ᐸꟷ(c);
    var evalᴛ3 = four(b);
    fmt.Println(name, "values", v.Clone(), h.ΔClone(), hs, m[evalᴛ1], evalᴛ2, evalᴛ3, ((tag)new array<byte>(b, 2)), (any)(new array<byte>(b, 2)));
    fmt.Println(name, "compared", new array<byte>(b, 4) == new array<byte>(b, 4), new array<byte>(b, 4) != new array<byte>(b[1..], 4));
    nint sum = 0;
    foreach (var (iΔ1, x) in range(new array<byte>(b, 4))) {
        b[3] = 0;
        sum += (iΔ1 + 1) * (nint)x;
    }
    b[3] = 5;
    fmt.Println(name, "ranged", sum, /* len(*(*[4]byte)(b)) */ (nint)4);
    switch (new array<byte>(b, 2)) {
    case var ᴛ when ᴛ == new array<byte>(b, 2): {
        fmt.Println(name, "switch");
        break;
    }}

    nint i = 3;
    fmt.Println(name, "index", array<byte>.Read(b, 8)[0], array<byte>.Read(b, 8)[i], array<byte>.Read(b, 8)[i + 1], ((tag)array<byte>.Read(b, 2))[1]);
    var recvʗ1 = ((tag)array<byte>.Read(b[2..], 2)).Clone();
    var first = [GoWrapper("tag.first-fm")] () => recvʗ1.first();
    fmt.Println(name, "method", ((tag)array<byte>.Read(b, 2)).first(), ((tag)array<byte>.Read(b[1..], 2)).first(), first());
    fmt.Println(name, "own copy", ((tag)array<byte>.Read(b, 2)).scribble(), ((tag)array<byte>.Read(b, 2)).scribble(), array<tag>.Read(GoReflect.WithElemDims(new tag[]{(tag)new array<byte>(b, 2)}.slice(), 2), 1)[0].scribble(), b[0]);
    nint big = 0;
    foreach (var iΔ2 in range(len(b))) {
        big += (nint)array<byte>.Read(b, 8)[iΔ2];
    }
    fmt.Println(name, "loop", big);
    var bʗ1 = b;
    recovered(name + " short"u8, [GoFunc("reads.func1")] () => {
        fmt.Println(new array<byte>(bʗ1, 9));
    });
    var bʗ2 = b;
    recovered(name + " short index"u8, [GoFunc("reads.func2")] () => {
        fmt.Println(array<byte>.Read(bʗ2, 9)[0]);
    });
    i = 8;
    var bʗ3 = b;
    recovered(name + " index"u8, [GoFunc("reads.func3")] () => {
        fmt.Println(array<byte>.Read(bʗ3, 8)[i]);
    });
    var bʗ4 = b;
    recovered(name + " nil"u8, [GoFunc("reads.func4")] () => {
        fmt.Println(new array<byte>(bʗ4.slice(0, 0, 0), 1));
    });
}

internal static partial void written() {
    var b = slice<byte>([1, 2, 3, 4, 5, 6, 7, 8]);
    (Ꮡ(array<byte>.Alias(b, 2))).Assign(array<byte>([10, 20]));
    (Ꮡ(array<byte>.Alias(b, 4))).Value[2] = 30;
    (Ꮡ(array<byte>.Alias(b, 4))).Value[3] += 36;
    (Ꮡ(array<byte>.Alias(b, 8))).Value[4]++;
    var p = Ꮡ(array<byte>.Alias(b[5..], 2)).nilcheck();
    p.Value[0] = 60;
    var q = (Ꮡ(array<byte>.Alias(b, 8))).at<byte>(6);
    q.Value = 70;
    copy((~Ꮡ(array<byte>.Alias(b, 8)))[7..], slice<byte>([80]));
    fmt.Println("written", b, p.Value[0], q.Value);
    (Ꮡ((tag)array<byte>.Alias(b, 2))).set(11);
    (Ꮡ((tag)array<byte>.Alias(b[1..], 2))).set(21);
    var valᴛ1 = (Ꮡ(array<byte>.Alias(b[2..], 2)));
    ref var bᴛ1 = ref b[4];
    (var valᴛ2, byte bᴛ2) = (array<byte>([31, 41]), 51);
    valᴛ1.Assign(valᴛ2);
    bᴛ1 = bᴛ2;
    foreach (var iᴛ1 in range<byte>(3)) {
        (Ꮡ(array<byte>.Alias(b, 8))).Value[7] = iᴛ1;
    }
    foreach (var (i, x) in range((Ꮡ(array<byte>.Alias(b, 3))).Value)) {
        b[2] = 99;
        fmt.Print(i, x, " ");
    }
    fmt.Println(b);

    var cells = slice<cell>([new(1, new tag(new byte[]{1, 2}.array())), new(2, new tag(new byte[]{3, 4}.array()))]);
    Ꮡ(array<cell>.Alias(cells, 2)).at<cell>(0).bump();
    (Ꮡ(array<cell>.Alias(cells, 2))).Value[1].tag.set(9);
    (Ꮡ(array<cell>.Alias(cells, 2))).Value[1].id = 7;
    (Ꮡ(array<cell>.Alias(cells, 2))).Value[0].tag[1]--;
    var one = array<cell>.Read(cells, 2)[0].ΔClone();
    one.tag[0] = 100;
    var tags = array<cell>.Read(cells, 2)[1].tag.Clone();
    tags[0] = 100;
    var all = new array<cell>(cells, 2);
    all[0].tag[0] = 100;
    fmt.Println("cells", cells, array<cell>.Read(cells, 2)[1].tag.first(), (Ꮡ(array<cell>.Alias(cells, 2))).Value[0].tag[..]);

    var rows = slice<slice<nint>>([[1], [2]]);
    array<slice<nint>>.Read(rows, 2)[1][0] = 5;
    var ps = slice<ж<cell>>([Ꮡ(new cell(id: 1))]);
    array<ж<cell>>.Read(ps, 1)[0].id = 6;
    var rowsʗ1 = rows;
    [GoFunc("written.func1")] nint next() {
        rowsʗ1[0] = [8];
        return 0;
    }
    var evalᴛ1 = next();
    fmt.Println("through", rows[1], ps[0].id, (Ꮡ(array<slice<nint>>.Alias(rows, 2))).Value[evalᴛ1]);
    recovered("nil array", [GoFunc("written.func2")] () => {
        fmt.Println(~array<nint>.AliasPointer(slice<nint>(default), 0));
    });
}

internal static partial void elements() {
    var ps = slice<ж<cell>>([Ꮡ(new cell(id: 1)), Ꮡ(new cell(id: 2))]);
    array<ж<cell>>.Read(ps, 2)[0].bump();
    array<ж<cell>>.Read(ps, 2)[0].bump();
    ((cellPointers)array<ж<cell>>.Read(ps, 1))[0].bump();
    array<ж<cell>>.Read(ps, 2)[1].Ꮡtag.set(9);
    array<ж<cell>>.Read(ps, 2)[1].id = 20;
    var bs = slice<bumper>([new cellжbumper(ps[0]), new cellжbumper(ps[1])]);
    array<bumper>.Read(bs, 2)[0].bump();
    var recvʗ1 = array<ж<cell>>.Read(ps, 2)[1];
    var up = [GoWrapper("(*cell).bump-fm")] () => recvʗ1.bump();
    
    var bsʗ1 = bs;
    var upAny = array<bumper>.Read(bsʗ1, 2)[1].bump;
    up();
    upAny();
    var bsʗ2 = bs;
    var psʗ1 = ps;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("elements.func1")] () => { GoFrame ᒐ = default; try {
        var psʗ2 = psʗ1;
        defer(array<ж<cell>>.Read(psʗ2, 2)[0].bump, ref ᒐ);
        defer(array<bumper>.Read(bsʗ2, 2)[0].bump, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var kept = Ꮡ(array<ж<cell>>.Alias(ps, 2));
    kept.Value[0].bump();
    var recvʗ2 = kept.Value[1];
    var upKept = [GoWrapper("(*cell).bump-fm")] () => recvʗ2.bump();
    upKept();
    var evalᴛ1 = array<ж<cell>>.Read(ps, 2)[1].tag.first();
    fmt.Println("pointer elements", ps[0].Value.ΔClone(), ps[1].Value.ΔClone(), array<ж<cell>>.Read(ps, 2)[1].Value.ΔClone(), evalᴛ1);

    var vs = slice<cell>([new(id: 1), new(id: 2)]);
    Ꮡ(array<cell>.Alias(vs, 2)).at<cell>(0).bump();
    var upValue = Ꮡ(array<cell>.Alias(vs, 2)).at<cell>(1).bump;
    upValue();
    upValue();
    var vsʗ1 = vs;
    func([GoFunc("elements.func2")] () => { GoFrame ᒐ = default; try {
        var vsʗ2 = vsʗ1;
        defer((Ꮡ(array<cell>.Alias(vsʗ2, 2))).at<cell>(1).bump, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var at = (Ꮡ(array<cell>.Alias(vs, 2))).at<cell>(0);
    at.id += 10;
    var id = (Ꮡ(array<cell>.Alias(vs, 2))).at<cell>(1).Ꮡid;
    id.Value += 20;
    fmt.Println("value elements", vs, at == Ꮡ(vs, 0), id == Ꮡ(vs, 1).Ꮡid);

    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2, 3]), array<nint>([4, 5, 6])}.slice(), 3);
    nint n = array<array<nint>>.Read(rows, 2)[1][2];
    (Ꮡ(array<array<nint>>.Alias(rows, 2))).Value[1][2] = 60;
    (Ꮡ(array<array<nint>>.Alias(rows, 2))).Value[0][1]++;
    var row = array<array<nint>>.Read(rows, 2)[0].Clone();
    row[0] = 100;
    var cut = (Ꮡ(array<array<nint>>.Alias(rows, 2))).Value[1][..2];
    cut[0] = 40;
    fmt.Println("nested", n, rows.OrTypedNil(3L), row, array<array<nint>>.Read(rows, 2)[1][0], array<array<nint>>.Read(rows, 2)[1][1]);
}

internal static partial void main() {
    reads("slice", [1, 2, 3, 5, 8, 13, 21, 34]);
    ref var k = ref heap<uint64>((uint64)0x22150d0805030201UL, out var Ꮡk);
    reads("view", @unsafe.Slice(Ꮡk.Reinterpret<uint64, byte>(), 8));
    written();
    elements();

    var buf = new slice<byte>(9);
    buf[0] = 0x99;
    writeThrough(buf[1..]);
    fmt.Println("aliased write:", buf);

    var p = Ꮡ(array<byte>.Alias(buf[1..], 4));
    buf[2] = 0xab;
    fmt.Println("read back through pointer:", p.Value[0], p.Value[1], p.Value[2], p.Value[3]);

    var got = valueCopy(buf[1..]);
    fmt.Println("value conversion:", got, "slice unchanged:", buf[1..5]);

    var deref = p.Value.Clone();
    deref[1] = 0x00;
    fmt.Println("deref copy:", deref, "still through pointer:", p.Value[1]);

    var view = p.slice();
    view[3] = 0x7f;
    fmt.Println("slice of array pointer:", buf[4], "len/cap:", len(view), cap(view));

    fmt.Println("element identity:", p.Ꮡelem<byte>(0) == Ꮡelem(buf, 1), "windowed identity:", p.Ꮡelem<byte>(2) == Ꮡelem(buf, 3));

    var src = slice<byte>([
        0x10, 0x20, 0x30, 0x00,
        0x40, 0x50, 0x60, 0xff,
        0x80, 0x90, 0xa0, 0x40
    ]);
    var dst = new slice<byte>(len(src));
    premultiplyLike(dst, src);
    fmt.Println("windowed loop:", dst);

    fmt.Println("array length:", /* len(p) */ (nint)4, len(p.Value));
    fmt.Println("package:", packageFirst(), packageArray.Clone());

    reflected();
}

internal static tag recvᴛ1ʗ = ((tag)array<byte>.Read(slice<byte>([42, 43]), 2)).Clone();
internal static Func<byte> packageFirst = [GoWrapper("tag.first-fm")] () => recvᴛ1ʗ.first();

internal static array<byte> packageArray = new array<byte>(slice<byte>([44, 45]), 2);

} // end main_package
