namespace go;

using keylike = GenericInterfaceCrossPackage.keylike_package;
using GenericInterfaceCrossPackage;

partial class main_package {

partial struct encKey {
    internal slice<byte> b;
}

internal static slice<byte> Bytes(this ref encKey e) { return e.b; }

partial struct decKey {
    internal slice<byte> b;
    internal ж<encKey> ek;
}

internal static slice<byte> Bytes(this ref decKey d) { return d.b; }

internal static ж<encKey> EncapsulationKey(this ref decKey d) { return d.ek; }

internal static (ж<decKey>, error) generateKey() {
    return (Ꮡ(new decKey(b: [1, 2], ek: Ꮡ(new encKey(b: [3, 4])))), default);
}

internal static (ж<encKey>, error) newEncapKey(slice<byte> b) {
    return (Ꮡ(new encKey(b: appendꓸꓸꓸ(slice<byte>(default), b))), default);
}

internal static partial void main() {
    keylike.RoundTrip<ж<encKey>, ж<decKey>, keylike.EncapKeyΔshapeDyn<ж<encKey>>, keylike.DecapKeyΔshapeDyn<ж<decKey>, ж<encKey>>>("round trip", generateKey, newEncapKey);
}

} // end main_package
