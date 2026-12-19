namespace go.AliasPromotedCollidingField;

using bytes = bytes_package;
using strings = strings_package;

partial class lib_package {

partial struct Buffer {
    /*embed*/ public bytes_package.Buffer ΔBuffer;
}

internal static slice<@string> Lines⁔(/*this*/ ж<Buffer> Ꮡb) {
    return strings.Split(strings.TrimRight(Ꮡb.of(Buffer.ᏑΔBuffer).String(), "\n"), "\n");
}

} // end lib_package
