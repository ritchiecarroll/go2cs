global using word = go.@string;
global using list = go.slice<go.@string>;
global using point = go.ForeignAliasSpelling.words_package.Point;

namespace go.ForeignAliasSpelling;

partial class words_package {

partial struct Point {
    public nint X, Y;
}

public static word Name(nint n) {
    if (n == 0) {
        return "zero";
    }
    return "many";
}

public static list Names() { return ["a", "b"]; }

public static ж<point> At(nint x, nint y) { return Ꮡ(new point(X: x, Y: y)); }

public static point Origin() { return new point(); }

} // end words_package
