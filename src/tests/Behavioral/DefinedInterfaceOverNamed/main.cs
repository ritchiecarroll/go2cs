global using breakoutError = go.error;
global using escapeError = go.error;
global using aliasError = go.error;
global using source = go.io_package.Reader;
global using Solid = go.main_package.Shape;
global using Brick = go.main_package.Shape;
global using Block = go.main_package.Shape;
global using ShapeAlias = go.main_package.Shape;
global using OverAlias = go.main_package.Shape;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;

partial class main_package {

partial interface Shape {
    nint Area();
}

partial struct Sq {
    internal nint side;
}

public static nint Area(this ref Sq s) { return s.side * s.side; }

internal static @string kind(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<Block>(out var _): {
        return "block";
    }
    default: {
        return "other";
    }}

}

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

internal static partial void main() {
    var err = check(true);
    ref var be = ref heap<breakoutError>(out var Ꮡbe);
    fmt.Println(err, errors.As(err, global::go.golib.DeclaredType.Of(Ꮡbe, typeof(ж<breakoutErrorᴅ>))), be != nil, check(false) == nil);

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

    Block bl = new SqжShape(Ꮡ(new Sq(3)));
    Shape sh = bl;
    Solid so = new SqжShape(Ꮡ(new Sq(2)));
    OverAlias oa = new SqжShape(Ꮡ(new Sq(4)));
    fmt.Println(bl.Area(), sh.Area(), so.Area(), oa.Area(), kind(bl), kind((nint)3));

    codedError ce = new codeErr(7);
    error asErr = ce;
    fmt.Println(asErr, ce.Code());
}

} // end main_package
