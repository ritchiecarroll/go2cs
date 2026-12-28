namespace go.WitnessEveryParameter;

using errors = errors_package;
using fmt = fmt_package;

partial class keys_package {

partial interface encKey {
    slice<byte> Bytes();
    (slice<byte> shared, slice<byte> ct) Encapsulate();
}

partial interface decKey<E> 
    /* where E : encKey (not a C# clause: a pointer does not implement encKey) */{
    slice<byte> Bytes();
    (slice<byte>, error) Decapsulate(slice<byte> _);
    E EncapsulationKey();
}

partial struct E1 {
    internal slice<byte> b;
}
partial struct D1 {
    internal ж<E1> e;
}

internal static slice<byte> Bytes⁔(/*this*/ ref E1 e) { return e.b; }
internal static (slice<byte> shared, slice<byte> ct) Encapsulate⁔(/*this*/ ref E1 e) { return (slice<byte>("s"u8), slice<byte>("c"u8)); }
internal static slice<byte> Bytes⁔(/*this*/ ref D1 d) { return d.e.b; }
internal static (slice<byte>, error) Decapsulate⁔(/*this*/ ref D1 d, slice<byte> b) { return (b, default); }
internal static ж<E1> EncapsulationKey⁔(/*this*/ ref D1 d) { return d.e; }

partial struct E2 {
    internal nint n;
}
partial struct D2 {
    internal nint n;
}

internal static slice<byte> Bytes⁔(/*this*/ E2 e) { return [(byte)e.n]; }
internal static (slice<byte> shared, slice<byte> ct) Encapsulate⁔(/*this*/ E2 e) { return (slice<byte>("2"u8), default); }
internal static slice<byte> Bytes⁔(/*this*/ D2 d) { return [(byte)d.n]; }
internal static (slice<byte>, error) Decapsulate⁔(/*this*/ D2 d, slice<byte> b) { return (default, errors.New("no")); }
internal static E2 EncapsulationKey⁔(/*this*/ D2 d) { return new E2(d.n + 1); }

internal static partial @string round<E, D, EΔencKey, DΔdecKey>(Func<(D, error)> gen, Func<slice<byte>, (E, error)> newE, Func<slice<byte>, (D, error)> newD)
    where EΔencKey : struct, encKeyΔshape<E>
    where DΔdecKey : struct, decKeyΔshape<D, E>
{
    var (d, err) = gen();
    if (err != nil) {
        return err.Error();
    }
    var ek = DΔdecKey.EncapsulationKey(d);
    var (s, ct) = EΔencKey.Encapsulate(ek);
    (var k, err) = DΔdecKey.Decapsulate(d, ct);
    var (ek1, err1) = newE(EΔencKey.Bytes(ek));
    var (d1, err2) = newD(DΔdecKey.Bytes(d));
    var evalᴛ1 = EΔencKey.Bytes(ek1);
    var evalᴛ2 = DΔdecKey.Bytes(d1);
    return fmt.Sprint((@string)s, (@string)k, err, (@string)evalᴛ1, err1, (@string)evalᴛ2, err2);
}

internal static partial (E, slice<D>) bad<E, D, EΔencKey, DΔdecKey>(D d, Func<E, nint> enc, slice<D> ds, map<@string, E> m)
    where EΔencKey : struct, encKeyΔshape<E>
    where DΔdecKey : struct, decKeyΔshape<D, E>
{
    d = d.ΔCopy();

    m["x"] = DΔdecKey.EncapsulationKey(d);
    fmt.Println(enc(DΔdecKey.EncapsulationKey(d)), len(ds));
    return (m["x"].ΔCopy(), append(ds, d.ΔCopy()));
}

internal static (ж<D1>, error) gen1() { return (Ꮡ(new D1(Ꮡ(new E1(slice<byte>("k1"u8))))), default); }
internal static (ж<E1>, error) newE1(slice<byte> b) { return (Ꮡ(new E1(b)), default); }
internal static (ж<D1>, error) newD1(slice<byte> b) { return (Ꮡ(new D1(Ꮡ(new E1(b)))), default); }

public static void Run() {
    fmt.Println(round<ж<E1>, ж<D1>, E1жencKeyΔshape, D1жdecKeyΔshape>(gen1, newE1, newD1));
    fmt.Println(round<E2, D2, encKeyΔshapeOf<E2>, decKeyΔshapeOf<D2, E2>>([GoFunc("Run.func1")] (D2, error) () => (new D2(3), default), [GoFunc("Run.func2")] (E2, error) (slice<byte> b) => (new E2((nint)b[0]), default), [GoFunc("Run.func3")] (D2, error) (slice<byte> b) => (new D2((nint)b[0]), default)) != ""u8);
    var (d, _) = gen1();
    var m = new map<@string, ж<E1>>{};
    var (e, ds) = bad<ж<E1>, ж<D1>, E1жencKeyΔshape, D1жdecKeyΔshape>(d, [GoFunc("Run.func4")] (ж<E1> eΔ1) => len(eΔ1.b), slice<ж<D1>>([d]), m);
    fmt.Println(e == d.e, len(ds), ds[1] == d, m["x"] == e);
    var (e2, _) = bad<E2, D2, encKeyΔshapeOf<E2>, decKeyΔshapeOf<D2, E2>>(new D2(4), [GoFunc("Run.func5")] (E2 eΔ2) => eΔ2.n, default, new map<@string, E2>{});
    fmt.Println(e2);
}

} // end keys_package
