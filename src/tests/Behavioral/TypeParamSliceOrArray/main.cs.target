namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Quad /*[4]nint*/;
partial struct Ints /*[]nint*/;
partial struct pair {
    internal nint a, b;
}

internal static nint write<T>(T x)
    where T : /* interface{[]int | [4]int} */ IArray<nint>, new()
{
    x = x.ΔCopy();

    x[2] = 50;
    x[1]++;
    x[0] += x[2];
    return x[0];
}

internal static nint read<T>(T x, nint i)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{ return x[i]; }

internal static (nint n, nint sum) total<T>(T x)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    nint n = default;
    nint sum = default;

    for (nint i = 0; i < len(x); i++) {
        n += i;
        sum += i * x[i];
    }
    return (n + len(x) * 100 + cap(x) * 1000, sum);
}

internal static (ж<nint>, T) address<T>(T xʗp)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var p = Ꮡx.at<nint>(1);
    p.Value = 77;
    return (p, x.ΔCopy());
}

internal static (T, T) copied<T>(T x)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    x = x.ΔCopy();

    var y = x.ΔCopy();
    y[0] = -1;
    return (x, y);
}

internal static E named<T, E>(T x, E e)
    where T : /* interface{[]E | [2]E} */ IArray<E>, new()
{
    x = x.ΔCopy();

    x[1] = e.ΔCopy();
    return x[0].ΔCopy();
}

internal static nint field<T>(T x)
    where T : /* interface{[]go2cs/TypeParamSliceOrArray.pair | [2]go2cs/TypeParamSliceOrArray.pair} */ IArray<pair>, new()
{
    x = x.ΔCopy();

    x[1].b = 9;
    return x[0].a + x[1].b;
}

internal static byte bytesOrText<T>(T x)
    where T : /* ~[3]byte | ~[]byte */ IArray<byte>, new()
{ return x[len(x) - 1]; }

partial struct box<T>
    where T : /* []int | [4]int */ IArray<nint>, new()
{
    internal T v = GoArrayZero.Of<T>(4);
}

internal static nint at<T>(this box<T> b, nint i)
    where T : /* []int | [4]int */ IArray<nint>, new()
{ return b.v[i]; }
internal static void set<T>(this ref box<T> b, nint i, nint v)
    where T : /* []int | [4]int */ IArray<nint>, new()
{ b.v[i] = v; }
internal static ж<nint> ptr<T>(this ж<box<T>> Ꮡb, nint i)
    where T : /* []int | [4]int */ IArray<nint>, new()
{ return Ꮡb.Ꮡv.at<nint>(i); }

internal static nint lost<T>(this box<T> b, nint i, nint v)
    where T : /* []int | [4]int */ IArray<nint>, new()
{
    b = b.ΔClone();

    b.v[i] = v;
    return b.v[i];
}

partial struct cell<T>
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    internal T val = GoArrayZero.Of<T>(4);
    internal slice<T> list;
}

internal static bool address⁔<T>(/*this*/ cell<T> cʗp)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    ref var c = ref heap(cʗp.ΔClone(), out var Ꮡc);

    return Ꮡc.Ꮡval.at<nint>(2) != nil;
}

internal static (T, T) assigned<T>(T xʗp, T y)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    y = y.ΔCopy();
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var p = Ꮡx.at<nint>(0);
    global::go.golib.GoValueAssign.CopyInto(ref x, y);
    y[0] = 8;
    p.Value += 1;
    return (x.ΔCopy(), y);
}

internal static (slice<T>, map<@string, T>, T) elements<T>(T x)
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
{
    x = x.ΔCopy();

    var xs = slice<T>([x.ΔCopy(), x.ΔCopy()]);
    xs[0][1] = 90;
    var p = Ꮡ(xs, 1).at<nint>(2);
    p.Value = 91;
    var m = new map<@string, T>{["k"] = x.ΔCopy()};
    x[3] = 92;
    var y = m["k", () => GoArrayZero.Of<T>(4)].ΔCopy();
    var yʗ1 = y;
    func([GoFunc("elements[...].func1")] () => {
        yʗ1[0] = 93;
    })();
    return (xs, m, y.ΔCopy());
}

internal static (nint, T) zero<T, Tᴀ>()
    where T : /* ~[]int | ~[4]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    T x = GoArrayZero.Of<T, Tᴀ>();
    return (len(x), x);
}

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

internal static void panics(Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("panics.func1")] () => {
        fmt.Println("panic:", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    var (s, a) = (slice<nint>([1, 2, 3, 4]), array<nint>([1, 2, 3, 4]));
    fmt.Println(write(s), s, write(a), a.Clone());
    fmt.Println(read(new Ints(new nint[]{5, 6}.slice()), 1), read(new Quad(new nint[]{5, 6, 7}.array(4)), 2));
    var (ᴛ1, ᴛ2) = total(slice<nint>([1, 2, 3]));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = total(new Quad(new nint[]{1, 2, 3, 4}.array()));
    fmt.Println(ᴛ3, ᴛ4);

    var (p, r) = address(s);
    p.Value = 78;
    fmt.Println(p.Value, r, s);
    var (q, t) = address(a);
    q.Value = 79;
    fmt.Println(q.Value, t, a);

    var (ᴛ5, ᴛ6) = copied(slice<nint>([1, 2, 3, 4]));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = copied(new Quad(new nint[]{1, 2, 3, 4}.array()));
    fmt.Println(ᴛ7, ᴛ8);
    var words = array<@string>(["a", "b"]);
    fmt.Println(named(words, (@string)"c"), words.Clone(), named(slice<@string>(["x", "y"]), (@string)"z"));
    var ps = slice<pair>([new(1, 2), new(3, 4)]);
    fmt.Println(field(ps), ps, field(array<pair>([new(5, 6), new(7, 8)])));
    fmt.Println(bytesOrText(slice<byte>("abc"u8)), bytesOrText(array<byte>([1, 2, 3])));

    ref var bs = ref heap<box<slice<nint>>>(out var Ꮡbs);
    bs = new box<slice<nint>>(s);
    ref var ba = ref heap<box<array<nint>>>(out var Ꮡba);
    ba = new box<array<nint>>(a.Clone());
    bs.set(0, 100);
    ba.set(0, 200);
    Ꮡbs.ptr(1).Value = 101;
    Ꮡba.ptr(1).Value = 201;
    fmt.Println(bs.at(0), bs.at(1), ba.at(0), ba.at(1), s, a.Clone());
    fmt.Println(bs.lost(2, 102), bs.at(2), ba.lost(2, 202), ba.at(2));
    var bb = ba.ΔClone();
    bb.set(3, 5);
    fmt.Println(ba.at(3), bb.at(3));

    ref var c = ref heap(new cell<Quad>(), out var Ꮡc);
    fmt.Println(Ꮡc.of(cell<Quad>.Ꮡval).at<nint>(3) != nil, c.address(), len(c.val), c.val.Clone());
    var cs = new cell<slice<nint>>(val: new slice<nint>(4));
    fmt.Println(cs.address(), cs.list == nil);
    var (ᴛ9, ᴛ10) = assigned(slice<nint>([1, 2, 3, 4]), slice<nint>([5, 6, 7, 8]));
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = assigned(array<nint>([1, 2, 3, 4]), array<nint>([5, 6, 7, 8]));
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14, ᴛ15) = elements(slice<nint>([1, 2, 3, 4]));
    fmt.Println(ᴛ13, ᴛ14, ᴛ15);
    var (ᴛ16, ᴛ17, ᴛ18) = elements(new Quad(new nint[]{1, 2, 3, 4}.array()));
    fmt.Println(ᴛ16, ᴛ17, ᴛ18);
    var (ᴛ19, ᴛ20) = zero<slice<nint>, ᴀnone>();
    fmt.Println(ᴛ19, ᴛ20);
    var (ᴛ21, ᴛ22) = zero<array<nint>, ᴀ4>();
    fmt.Println(ᴛ21, ᴛ22);
    var (ᴛ23, ᴛ24) = zero<Quad, ᴀnone>();
    fmt.Println(ᴛ23, ᴛ24);

    panics([GoFunc("main.func1")] () => {
        read(slice<nint>([1]), 3);
    });
    var sʗ1 = s;
    panics([GoFunc("main.func2")] () => {
        read(new nint[]{}.array(4), len(sʗ1) + 1);
    });
    panics([GoFunc("main.func3")] () => {
        write<slice<nint>>(default);
    });
}

} // end main_package
