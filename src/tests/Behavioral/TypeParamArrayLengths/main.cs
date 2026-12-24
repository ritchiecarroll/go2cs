namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface digest<ΔT> {
    //  Type constraints: [4]byte | [8]byte
    // Derived operators: none
}

partial struct sum4 /*[4]byte*/;

partial struct block<T>
    where T : /* digest */ IArray<byte>, new()
{
    internal T sum;
}

internal static ж<byte> at<T>(this ж<block<T>> Ꮡb, nint i)
    where T : /* digest */ IArray<byte>, new()
{ return Ꮡb.Ꮡsum.at<byte>(i); }

internal static void wipe<T>(ж<T> d)
    where T : /* digest */ IArray<byte>, new()
{
    var p = d.at<byte>(0);
    p.Value = 0;
}

internal static (T, byte) local<T>(T dʗp)
    where T : /* digest */ IArray<byte>, new()
{
    ref var d = ref heap(dʗp.ΔCopy(), out var Ꮡd);

    var p = Ꮡd.at<byte>(1);
    p.Value = 9;
    d[1]++;
    return (d.ΔCopy(), p.Value);
}

internal static (ж<byte>, Func<T>) captured<T>(T dʗp)
    where T : /* ~[4]byte | ~[8]byte */ IArray<byte>, new()
{
    ref var d = ref heap(dʗp.ΔCopy(), out var Ꮡd);

    return (Ꮡd.at<byte>(2), [GoFunc("captured[...].func1")] () => Ꮡd.ValueSlot.ΔCopy());
}

internal static (byte, T) reassigned<T>(T dʗp, T e)
    where T : /* digest */ IArray<byte>, new()
{
    e = e.ΔCopy();
    ref var d = ref heap(dʗp.ΔCopy(), out var Ꮡd);

    var p = Ꮡd.at<byte>(0);
    global::go.golib.GoValueAssign.CopyInto(ref d, e);
    p.Value += 10;
    return (p.Value, e);
}

partial struct inner {
    internal nint n;
}

partial struct outer {
    internal inner @in;
    internal array<nint> v = new(2);
}

internal static void inc(this ref inner i) { i.n++; }

internal static (nint, T) fields<T>(T xʗp)
    where T : /* ~[2]go2cs/TypeParamArrayLengths.outer | ~[3]go2cs/TypeParamArrayLengths.outer */ IArray<outer>, new()
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var p = Ꮡx.at<outer>(1).Ꮡin.Ꮡn;
    p.Value = 5;
    var q = Ꮡx.at<outer>(0).at(outer.Ꮡv, 1);
    q.Value = 6;
    var r = Ꮡx.at<outer>(1);
    r.v[0] = 7;
    x[1].@in.inc();
    return (p.Value + q.Value, x.ΔCopy());
}

internal static void swap<T>(slice<T> xs, nint i, nint j)
    where T : /* ~[2]int | ~[3]int */ IArray<nint>, new()
{
    var (p, q) = (Ꮡ(xs, i).at<nint>(0), Ꮡ(xs, j).at<nint>(1));
    (p.Value, q.Value) = (q.Value, p.Value);
}

internal static partial void main() {
    ref var d = ref heap<array<byte>>(array<byte>([1, 2, 3, 4]), out var Ꮡd);
    wipe(Ꮡd);
    fmt.Println(d);
    var (ᴛ1, ᴛ2) = local(d);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(d);

    ref var b = ref heap<block<array<byte>>>(new block<array<byte>>(sum: array<byte>(8, [5, 6])), out var Ꮡb);
    Ꮡb.at(1).Value = 7;
    fmt.Println(b.sum);

    var (p, get) = captured(new sum4(new byte[]{1, 2, 3, 4}.array()));
    p.Value = 33;
    fmt.Println(get());
    var (ᴛ3, ᴛ4) = reassigned(array<byte>(8, [1]), array<byte>(8, [2]));
    fmt.Println(ᴛ3, ᴛ4);

    var x = new outer[]{}.array(3, () => new());
    var (n, y) = fields(x);
    fmt.Println(n, x, y);

    var xs = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    swap(xs, 0, 1);
    fmt.Println(xs.OrTypedNil(2L));
}

} // end main_package
