namespace go;

using fmt = fmt_package;
using Δio = io_package;
using os = os_package;
using strings = strings_package;

partial class main_package {

internal static partial void use(Func<@string, (Δio.ReadCloser, error)> open) {
    var (rc, err) = open("no-such-file-for-go2cs");
    fmt.Println(rc == nil, err != nil);
}

partial struct closer {
    /*embed*/ public io_package.Reader Reader;
}

internal static error Close(this closer _) { return default; }

internal static (Δio.ReadCloser, error) openText(@string text) { return (new closer(new strings_ReaderжReader(strings.NewReader(text))), default); }

partial struct raw /*[]byte*/;

internal static (raw, error) rawText(@string text) { return ((raw)slice<byte>(text), default); }

internal static partial void useAny(Func<@string, (any, error)> open) {
    var (v, err) = open("any");
    var (b, _) = Δio.ReadAll(v._<Δio.Reader>());
    fmt.Println((@string)b, err);
}

internal static partial void useReader(Func<@string, (Δio.Reader, error)> open) {
    var (r, err) = open("reader");
    var (b, _) = Δio.ReadAll(r);
    fmt.Println((@string)b, err);
}

internal static partial void useBytes(Func<@string, (slice<byte>, error)> open) {
    var (b, err) = open("bytes");
    fmt.Println((@string)b, err);
}

internal static void main() {
    var open = [GoFunc("main.func1")] (Δio.ReadCloser, error) (@string name) => {
        var (ᴛ1, ᴛ2) = os.Open(name);
        return (new os_FileжReadCloser(ᴛ1), ᴛ2);
    };

    use(open);

    var openAny = [GoFunc("main.func2")] (any, error) (@string text) => openText(text);

    useAny(openAny);

    var openReader = [GoFunc("main.func3")] (Δio.Reader, error) (@string text) => openText(text);

    useReader(openReader);

    var openBytes = [GoFunc("main.func4")] (slice<byte>, error) (@string text) => rawText(text);

    useBytes(openBytes);

    any f = (openAny).OrTypedNilFunc();
    var (_, isAny) = f._ᶠ<Func<@string, (any, error)>>(ᐧ);
    fmt.Println(isAny);
}

} // end main_package
