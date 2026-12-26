namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;

partial class main_package {

partial struct pair {
    internal array<nint> a = new(2);
    internal nint n;
}

/*[2]*/ partial struct grid /*[]array<nint>*/;

internal static void main() {
    copyArms();
    overlapArms();
    appendArms();
    structArms();
    otherArms();
    slotArms();
    clearArms();
    nestedMapArms();
    handedOutArms();
    swapArms();
}

internal static void copyArms() {
    var src = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var dst = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2);
    copy(dst, src);
    src[0].Assign(new nint[]{}.array(2));
    src[1][1] = 9;
    fmt.Println("copy, then writes to src:", dst.OrTypedNil(2L), src.OrTypedNil(2L));

    dst[0][0] = 7;
    fmt.Println("copy, then a write to dst:", dst.OrTypedNil(2L), src.OrTypedNil(2L));

    var @in = GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(2)), 2);
    var q = @in[0][..];
    copy(@in, GoReflect.WithElemDims(new array<nint>[]{array<nint>([5, 6])}.slice(), 2));
    fmt.Println("slice of an element taken before the copy:", q, @in.OrTypedNil(2L));
    @in[0][1] = 8;
    fmt.Println("...and after a write through the element:", q, @in.OrTypedNil(2L));

    var n1 = GoReflect.WithElemDims(new array<array<nint>>[]{new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array()}.slice(), 2, 2);
    var n2 = GoReflect.WithElemDims(new slice<array<array<nint>>>(1, () => new(2, () => new(2))), 2, 2);
    copy(n2, n1);
    n1[0][1][0] = 9;
    fmt.Println("nested arrays:", n2.OrTypedNil(2L, 2L), n1.OrTypedNil(2L, 2L));

    array<array<nint>> arr = new(2, () => new(2));
    arr[0].Assign(array<nint>([1, 1]));
    var from = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2);
    copy(from, GoReflect.WithElemDims(arr[..], 2));
    arr[0][0] = 5;
    fmt.Println("from an array:", from.OrTypedNil(2L), arr);

    var g = new grid(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2));
    var h = new grid(GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(2)), 2));
    copy(h, g);
    g[0][0] = 9;
    fmt.Println("named slice:", h, g);
}

internal static void overlapArms() {
    var up = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    copy(GoReflect.WithElemDims(up[1..], 2), up);
    fmt.Println("overlap, destination above:", up.OrTypedNil(2L));
    up[0][0] = 9;
    up[1][1] = 8;
    fmt.Println("...then writes to two elements:", up.OrTypedNil(2L));

    var down = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    copy(down, GoReflect.WithElemDims(down[1..], 2));
    fmt.Println("overlap, destination below:", down.OrTypedNil(2L));
    down[2][0] = 9;
    down[1][1] = 8;
    fmt.Println("...then writes to two elements:", down.OrTypedNil(2L));
}

internal static void appendArms() {
    var src = GoReflect.WithElemDims(new array<nint>[]{array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    var cl = appendꓸꓸꓸ(slice<array<nint>>(default), src);
    src[0].Assign(new nint[]{}.array(2));
    src[1][0] = 9;
    fmt.Println("append to nil, then writes to src:", cl.OrTypedNil(2L), src.OrTypedNil(2L));

    var old = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var grown = append(old, array<nint>([3, 4]));
    old[0][1] = 9;
    fmt.Println("growth, then a write to the old slice:", grown.OrTypedNil(2L), old.OrTypedNil(2L));
    grown[0][0] = 7;
    fmt.Println("...and a write to the grown one:", grown.OrTypedNil(2L), old.OrTypedNil(2L));

    var more = GoReflect.WithElemDims(new array<nint>[]{array<nint>([5, 6])}.slice(), 2);
    var grown2 = appendꓸꓸꓸ(old, more);
    more[0][1] = 0;
    old[0][0] = 0;
    fmt.Println("growth by a spread, then writes to both sources:", grown2.OrTypedNil(2L), old.OrTypedNil(2L), more.OrTypedNil(2L));

    var @base = GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(2), 4), 2);
    var add = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var @in = appendꓸꓸꓸ(@base, add);
    add[0][0] = 9;
    fmt.Println("in capacity, then a write to the spread:", @in.OrTypedNil(2L), add.OrTypedNil(2L));

    var packed = addAll(default, src.ꓸꓸꓸ);
    src[0][1] = 5;
    fmt.Println("variadic pack appended:", packed.OrTypedNil(2L), src.OrTypedNil(2L));

    var filled = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2);
    fill(filled, src.ꓸꓸꓸ);
    src[1][1] = 4;
    fmt.Println("variadic pack copied:", filled.OrTypedNil(2L), src.OrTypedNil(2L));

    var one = array<nint>([1, 2]);
    var single = append(GoReflect.WithElemDims(new array<nint>[]{}.slice(), 2), one.Clone());
    one[0] = 9;
    fmt.Println("one element:", single.OrTypedNil(2L), one);
}

internal static slice<array<nint>> addAll(slice<array<nint>> dst, params variadic<array<nint>> moreʗp) {
    var more = moreʗp.sslice();

    return appendꓸꓸꓸ(dst, more);
}

internal static void fill(slice<array<nint>> dst, params variadic<array<nint>> vʗp) {
    var v = vʗp.sslice();

    copy(dst, v);
}

internal static void structArms() {
    var src = slice<pair>([new(array<nint>([1, 2]), 1), new(array<nint>([3, 4]), 2)]);
    var dst = new slice<pair>(2, () => new());
    copy(dst, src);
    src[0].a[1] = 9;
    src[1].AssignFrom(new pair());
    fmt.Println("structs copied, then writes to src:", dst, src);

    var cl = appendꓸꓸꓸ(slice<pair>(default), dst);
    dst[0].a[0] = 7;
    fmt.Println("structs appended to nil, then a write to the source:", cl, dst);

    var old = slice<pair>([new(array<nint>([1, 2]), 1)]);
    var grown = append(old, new pair(array<nint>([3, 4]), 2));
    old[0].a[1] = 9;
    fmt.Println("structs grown, then a write to the old slice:", grown, old);
}

internal static void otherArms() {
    var s = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var a = new array<array<nint>>(s, 2);
    s[0][0] = 9;
    fmt.Println("slice to array:", a, s.OrTypedNil(2L));

    var dst = GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(2)), 2);
    var p = Ꮡ(dst, 0);
    copy(dst, GoReflect.WithElemDims(new array<nint>[]{array<nint>([4, 5])}.slice(), 2));
    p.Value[1] = 6;
    fmt.Println("element pointer:", p.Value, dst.OrTypedNil(2L));
}

internal static void slotArms() {
    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var r1 = rows[1][..];
    var e1 = Ꮡ(rows, 1).at<nint>(1);
    var p1 = Ꮡ(rows, 1);
    rows = append(GoReflect.WithElemDims(rows[..1], 2), array<nint>([5, 6]));
    fmt.Println("append in place, read through old views:", r1, e1.Value, p1.Value);
    r1[0] = 9;
    e1.Value = 8;
    fmt.Println("...and written through them:", rows.OrTypedNil(2L), r1, p1.Value);

    var two = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var (v0, v1) = (two[0][..], two[1][..]);
    var x = array<nint>([5, 6]);
    two = append(GoReflect.WithElemDims(two[..0], 2), x.Clone(), array<nint>([7, 8]));
    x[0] = 0;
    (v0[1], v1[1]) = (60, 80);
    fmt.Println("several appended in place:", two.OrTypedNil(2L), v0, v1, x);

    var es = slice<pair>([new(array<nint>([1, 2]), 1), new(array<nint>([3, 4]), 2)]);
    var f = es[1].a[..];
    es = append(es[..1], new pair(array<nint>([5, 6]), 7));
    f[0] = 9;
    fmt.Println("a struct element's array:", es, f);

    var ns = GoReflect.WithElemDims(new array<array<nint>>[]{new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array()}.slice(), 2, 2);
    var @in = ns[0][1][..];
    ns = append(GoReflect.WithElemDims(ns[..0], 2, 2), new array<nint>[]{array<nint>([5, 6]), array<nint>([7, 8])}.array());
    @in[0] = 9;
    fmt.Println("nested arrays:", ns.OrTypedNil(2L, 2L), @in);

    var self = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    var s2 = self[1][..];
    self = append(GoReflect.WithElemDims(self[..1], 2), self[2].Clone());
    s2[0] = 9;
    fmt.Println("an element of the same backing:", self.OrTypedNil(2L), (GoReflect.WithElemDims(self[..3], 2)).OrTypedNil(2L), s2);
    self = append(GoReflect.WithElemDims(self[..1], 2), self[1].Clone());
    s2[1] = 8;
    fmt.Println("the slot's own element:", self.OrTypedNil(2L), s2);

    var room = GoReflect.WithElemDims(new slice<array<nint>>(0, () => new(2), 4), 2);
    var y = array<nint>([1, 2]);
    room = append(room, y.Clone(), y.Clone());
    y[0] = 9;
    room[0][1] = 7;
    fmt.Println("spare capacity:", room.OrTypedNil(2L), y);
}

internal static void clearArms() {
    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var r1 = rows[1][..];
    var p1 = Ꮡ(rows, 1);
    clear(rows);
    fmt.Println("clear, read through old views:", rows.OrTypedNil(2L), r1, p1.Value);
    r1[0] = 7;
    fmt.Println("...and written through one:", rows.OrTypedNil(2L), r1, p1.Value);

    var es = slice<pair>([new(array<nint>([1, 2]), 1), new(array<nint>([3, 4]), 2)]);
    var f = es[1].a[..];
    clear(es[1..]);
    f[1] = 7;
    fmt.Println("clear of struct elements:", es, f);
}

internal static void nestedMapArms() {
    var row = array<nint>([1, 2]);
    var ms = GoReflect.WithElemDims(slice<map<nint, array<nint>>>([GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2), GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2)]), 2);
    ms[1].Set(0, row.Clone());
    var mm = GoReflect.WithMapElemDims(new map<@string, map<nint, array<nint>>>{["a"] = GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2)}, 2);
    mm["a"].Set(0, row.Clone());
    var am = array<map<nint, pair>>([new map<nint, pair>{}]);
    var pr = new pair(row.Clone(), 1);
    am[0].Set(5, pr.ΔClone());
    row[0] = 9;
    pr.a[1] = 9;
    fmt.Println("map elements, then writes to the sources:", ms.OrTypedNil(2L), mm.OrTypedNil(2L), am, row, pr);

    ms[0].Set(1, ms[1][0, () => new array<nint>(2)].Clone());
    var from = ms[1][0, () => new array<nint>(2)].Clone();
    from[0] = 5;
    ms[1].Set(0, from.Clone());
    fmt.Println("one map element stored into another:", ms.OrTypedNil(2L), from);
}

internal static (T, T) twice<T>(T t) {
    t = t.ΔCopy();

    return (t.ΔCopy(), t);
}

internal static (T, any) boxed<T, Tᴀ>(T t)
    where Tᴀ : IGoArrayDims
{
    t = t.ΔCopy();

    return (t.ΔCopy(), ((any)(t).OrTypedNilOf<T, Tᴀ>()));
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void handedOutArms() {
    ref var arr = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡarr);
    func([GoFunc("handedOutArms.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("handedOutArms.func1.1")] () => {
            Ꮡarr.Value[0] = 9;
            fmt.Println("recovered, after a write to the array:", recover(), Ꮡarr.Value.Clone());
        }, ref ᒐ);
        throw panic(Ꮡarr.Value.Clone());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var (a, b) = twice(array<nint>([1, 2]));
    a[0] = 9;
    fmt.Println("one array returned twice:", a, b);

    var (p, q) = twice(new pair(array<nint>([1, 2]), 3));
    q.a[1] = 9;
    fmt.Println("one struct returned twice:", p, q);

    var (c, d) = boxed<array<nint>, ᴀ2>(array<nint>([1, 2]));
    c[1] = 9;
    fmt.Println("returned and boxed:", c.Clone(), d);
}

internal static void swapArms() {
    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([3, 1]), array<nint>([1, 2]), array<nint>([2, 3])}.slice(), 2);
    var (r0, p2) = (rows[0][..], Ꮡ(rows, 2));
    var rowsʗ1 = rows;
    sort.Slice(rows.OrTypedNil(2L), [GoFunc("swapArms.func1")] (nint i, nint j) => rowsʗ1[i][0] < rowsʗ1[j][0]);
    fmt.Println("sort.Slice, read through old views:", rows.OrTypedNil(2L), r0, p2.Value);
    (r0[1], p2.Value[1]) = (20, 30);
    fmt.Println("...and written through them:", rows.OrTypedNil(2L), r0, p2.Value);

    var es = slice<pair>([new(array<nint>([3, 4]), 2), new(array<nint>([1, 2]), 1)]);
    var f = es[0].a[..];
    var esʗ1 = es;
    sort.SliceStable(es, [GoFunc("swapArms.func2")] (nint i, nint j) => esʗ1[i].n < esʗ1[j].n);
    f[1] = 9;
    fmt.Println("struct elements:", es, f);

    var swap = reflect.Swapper(rows.OrTypedNil(2L));
    swap(0, 2);
    swap(1, 1);
    fmt.Println("reflect.Swapper:", rows.OrTypedNil(2L), r0, p2.Value);

    reflect.ValueOf(rows.OrTypedNil(2L)).Clear();
    fmt.Println("reflect clear:", rows.OrTypedNil(2L), r0, p2.Value);
    r0[0] = 7;
    fmt.Println("...and a write through an old view:", rows.OrTypedNil(2L), r0, p2.Value);
    rows[1][1] = 8;
    fmt.Println("...and one element apart from the rest:", rows.OrTypedNil(2L));
}

} // end main_package
