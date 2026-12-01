global using breakoutError = go.error;
global using escapeError = go.error;
global using aliasError = go.error;
global using source = go.io_package.Reader;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;

partial class main_package {

partial interface codedError :
    error
{
    nint Code();
}

partial struct codeErr {
    internal nint code;
}

internal static @string Error(this codeErr e) { return fmt.Sprint("code ", e.code); }
internal static nint Code(this codeErr e) { return e.code; }

internal static error check(bool bad) {
    if (bad) {
        return ((breakoutError)fmt.Errorf("invalid link %q"u8, "x"));
    }

    return default;
}

internal static error escape() {
    escapeError e = ((escapeError)errors.New("escaped"));
    return e;
}

internal static void main() {
    var err = check(true);
    ref var be = ref heap<breakoutError>(out var Ꮡbe);
    fmt.Println(err, errors.As(err, Ꮡbe), be != nil, check(false) == nil);

    be = err;
    error back = be;
    fmt.Println(AreEqual(back, err), be.Error());

    fmt.Println(escape());

    aliasError ae = be;
    fmt.Println(ae.Error());

    source r = new strings_ReaderжReader(strings.NewReader("read me"));
    var (data, _) = Δio.ReadAll(r);
    fmt.Println((@string)data);

    Δio.Reader plain = r;
    fmt.Println(plain != nil);

    codedError ce = new codeErr(7);
    error asErr = ce;
    fmt.Println(asErr, ce.Code());
}

} // end main_package
