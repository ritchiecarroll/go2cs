global using breakoutError = go.error;
global using escapeError = go.main_package.breakoutError;
global using aliasError = go.main_package.breakoutError;
global using source = go.io_package.Reader;
global using Solid = go.main_package.Shape;
global using Brick = go.main_package.Solid;
global using Block = go.main_package.Brick;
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
        return new breakoutErrorᴠerror(((breakoutError)fmt.Errorf("invalid link %q"u8, "x")));
    }

    return default;
}

internal static error escape() {
    escapeError e = ((escapeError)errors.New("escaped"));
    return new escapeErrorᴠerror(e);
}

internal static void main() {
    var err = check(true);
    ref var be = ref heap<breakoutError>(out var Ꮡbe);
    fmt.Println(err, errors.As(err, Ꮡbe), be != nil, check(false) == nil);

    be = new errorᴠbreakoutError(err);
    error back = new breakoutErrorᴠerror(be);
    fmt.Println(AreEqual(back, err), be.Error());

    fmt.Println(escape());

    aliasError ae = be;
    fmt.Println(ae.Error());

    source r = new strings_Readerжsource(strings.NewReader("read me"));
    var (data, _) = Δio.ReadAll(new sourceᴠReader(r));
    fmt.Println((@string)data);

    Δio.Reader plain = new sourceᴠReader(r);
    fmt.Println(plain != nil);

    Block bl = new SqжBlock(Ꮡ(new Sq(3)));
    Shape sh = new BlockᴠShape(bl);
    Solid so = new SqжSolid(Ꮡ(new Sq(2)));
    OverAlias oa = new SqжOverAlias(Ꮡ(new Sq(4)));
    fmt.Println(bl.Area(), sh.Area(), so.Area(), oa.Area(), kind(bl), kind((nint)3));

    codedError ce = new codeErr(7);
    error asErr = ce;
    fmt.Println(asErr, ce.Code());
}

} // end main_package
