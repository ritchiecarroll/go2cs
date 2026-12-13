namespace go.pkgdirshadow.ustrings;

using strings = go.strings_package;
using go;
using ꓸꓸꓸstring = variadic<@string>;

partial class strings_package {

public static @string Shout(params ꓸꓸꓸstring wordsʗp) {
    var words = wordsʗp.sslice();

    ref var b = ref heap(new strings.Builder(), out var Ꮡb);

    foreach (var (i, w) in range(words)) {
        if (i > 0) {
            Ꮡb.WriteByte((byte)' ');
        }

        Ꮡb.WriteString(strings.ToUpper(w));
    }

    return b.String();
}

} // end strings_package
