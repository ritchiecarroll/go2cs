namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct str /*@string*/;

internal static @string String(this str s) { return (@string)s; }

internal static (nint, @string) g() { return (1, "g"); }

internal static void selectArms() {
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(7);
    switch (select()) {
    case 0: {
        fmt.Println("S1", rΔ1, ok);
        break;
    }}

    nint r = default;
    bool okA = default;
    ch.ᐸꟷ(8);
    switch (select()) {
    case 0: {
        fmt.Println("S2", r, okA);
        break;
    }}

    ch.ᐸꟷ(9);
    switch (select()) {
    case 0: {
        fmt.Println("S3", v);
        break;
    }}

    ch.ᐸꟷ(10);
    switch (select()) {
    case 0: {
        fmt.Println("S4");
        break;
    }}

    close(ch);
    switch (select()) {
    case 0: {
        fmt.Println("S5", rΔ2, ok);
        break;
    }}

    var ch2 = new channel<nint>(1);
    ch2.ᐸꟷ(11);
    var ch2ᴛ1 = ch2;
    switch (select(ᐸꟷ(ch2ᴛ1, ꓸꓸꓸ))) {
    case 0 when ch2ᴛ1.ꟷᐳ(out var rΔ3, out var ok): {
        fmt.Println("S6", rΔ3, ok);
        break;
    }}
}

internal static void ifaceArms() {
    var mS = new map<@string, str>{["a"] = (@string)"x"};
    fmt.Stringer st = default;
    bool okS = default;
    var (ᴛ1, ᴛ2) = mS["a"];
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I1", st, okS);
    var (ᴛ1, ᴛ2) = (mS["zz"]);
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I2", st == nil, okS);
    var (ᴛ1, ᴛ2) = g();
    fmt.Println(ᴛ1, ᴛ2);

    var cS = new channel<str>(1);
    cS.ᐸꟷ((@string)"c");
    var (ᴛ1, ᴛ2) = ᐸꟷ(cS);
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I3", st, okS);
    close(cS);
    var (ᴛ1, ᴛ2) = (ᐸꟷ(cS));
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I4", st, okS);

    any x = ((str)(@string)"t");
    var (ᴛ1, ᴛ2) = x._<str>(ᐧ);
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I5", st, okS);
    var (ᴛ1, ᴛ2) = (x._<str>(ᐧ));
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I6", st, okS);

    var (ᴛ1, ᴛ2) = mS["a"];
    (st, var okN) = (ᴛ1, ᴛ2);
    fmt.Println("I7", st, okN);

    var mI = new map<@string, fmt.Stringer>{["b"] = ((str)(@string)"y")};
    (st, okS) = mI["b", ꟷ];
    fmt.Println("I8", st, okS);
}

internal static void main() {
    selectArms();
    ifaceArms();
}

} // end main_package
