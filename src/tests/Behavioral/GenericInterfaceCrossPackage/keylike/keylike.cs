namespace go.GenericInterfaceCrossPackage;

using fmt = fmt_package;

partial class keylike_package {

partial interface EncapKey {
    slice<byte> Bytes();
}

partial interface DecapKey<E> 
    /* where E : EncapKey (not a C# clause: a pointer does not implement EncapKey) */{
    slice<byte> Bytes();
    E EncapsulationKey();
}

public static partial void RoundTrip<E, D, EΔEncapKey, DΔDecapKey>(@string name, Func<(D, error)> generate, Func<slice<byte>, (E, error)> newEncap)
    where EΔEncapKey : struct, EncapKeyΔshape<E>
    where DΔDecapKey : struct, DecapKeyΔshape<D, E>
{
    var (dk, err) = generate();
    if (err != nil) {
        fmt.Println(name, "generate:", err);
        return;
    }
    var ek = DΔDecapKey.EncapsulationKey(dk);
    (var ek1, err) = newEncap(EΔEncapKey.Bytes(ek));
    if (err != nil) {
        fmt.Println(name, "newEncap:", err);
        return;
    }
    fmt.Printf("%s: dk=%v ek=%v ek1=%v\n"u8, name, DΔDecapKey.Bytes(dk), EΔEncapKey.Bytes(ek), EΔEncapKey.Bytes(ek1));
}

} // end keylike_package
