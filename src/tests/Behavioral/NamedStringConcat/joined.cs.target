namespace go;

using fmt = fmt_package;
using ꓸꓸꓸjoinedName = variadic<main_package.joinedName>;

partial class main_package {

partial struct joinedName /*@string*/;

partial struct joinedPair {
    internal joinedName name;
    internal nint n;
}

internal static readonly @string joinedPrefix = "pre-"u8;

internal static (nint, joinedName) joinedTwo() { return (1, (@string)("a" + "b")); }

internal static (joinedName name, error err) joinedErr() { return ((@string)("a" + "b"), default); }

internal static joinedName joinedOne() { return "a"u8 + "b"u8; }

internal static void joinedTail(@string label, params ꓸꓸꓸjoinedName namesʗp) {
    var names = namesʗp.slice();

    fmt.Println(label, len(names), names);
}

internal static void add(this joinedPair p, params ꓸꓸꓸjoinedName namesʗp) {
    var names = namesʗp.slice();

    fmt.Println("add", p.name, len(names), names);
}

internal static void joinedPlain(joinedName a, joinedName b) { fmt.Println("plain", a, b); }

internal static void joinedArm() {
    var (ᴛ1, ᴛ2) = joinedTwo();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = joinedErr();
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(joinedOne());

    joinedName a = "a"u8 + "b"u8, b = (@string)"c";
    fmt.Println(a, b);
    (a, b) = ((@string)("x" + "y"), (@string)"z");
    nint n = 1;
    joinedName c = (joinedName)("a"u8 + "b"u8);
    (n, c) = (2, (@string)("q" + "r"));
    var p = new joinedPair("m"u8 + "n"u8, 3);
    (p.name, p.n) = ((@string)("s" + "t"), 5);
    var m = new map<joinedName, joinedName>{["k"u8 + "1"u8] = "v"u8 + "1"u8};
    (m["k"u8 + "2"u8], n) = ((@string)("v" + "2"), 4);
    fmt.Println(a, b, n, c, p, m["k"u8 + "1"u8], m[(@string)"k2"], len(m), a == ((joinedName)("x"u8 + "y"u8)));

    joinedTail("p", "a"u8 + "b"u8, (joinedName)((@string)("c" + "d")));
    joinedTail("p"u8 + "q"u8, ""u8, (@string)"c", (joinedName)((@string)("")), joinedPrefix + "x", ("(" + joinedPrefix + ")"));
    p.add("a"u8 + "b"u8, (@string)"c", (joinedName)((@string)("d" + "e")), (joinedName)((@string)("")));
    joinedPlain("a"u8 + "b"u8, "c"u8 + @"raw"u8);
    joinedPlain((@string)"c", ("d"u8 + "e"u8));
    ((Actionꓸꓸꓸ<joinedName, joinedName>)([GoFunc("joinedArm.func1")] (joinedName first, params ꓸꓸꓸjoinedName restʗp) => {
        var rest = restʗp.slice();
        fmt.Println("lit", first, rest);
    }))("a"u8 + "b"u8, "c"u8 + "d"u8, (joinedName)((@string)("e" + "f")));

    var names = slice<joinedName>(["a"u8 + "b"u8, (@string)"c"]);
    names = append(names, "d"u8 + "e"u8, (@string)"f", (joinedName)((@string)("")));
    fmt.Println(len(names), names);
    fmt.Printf("%T %T\n"u8, a, names[2]);
}

} // end main_package
