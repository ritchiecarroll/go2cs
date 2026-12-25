global using Hash = go.array<byte>;
global using IDAlias = go.ArrayAliasBox.lib_package.ID;

namespace go.ArrayAliasBox;

partial class lib_package {

partial struct ID /*[3]byte*/;

public static void Fill(/*[3]*/ ж<Hash> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    (h[0], h[2]) = (7, 9);
}

} // end lib_package
