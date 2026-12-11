namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct str /*@string*/;

internal static @string String(this str s) { return (@string)s; }

internal static (nint, @string) g() { return (1, "g"); }

internal static void selectArms() {
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(7);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var rΔ1, out var ok): {
        fmt.Println("S1", rΔ1, ok);
        break;
    }}

    nint r = default;
    bool okA = default;
    ch.ᐸꟷ(8);
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out r, out okA): {
        fmt.Println("S2", r, okA);
        break;
    }}

    ch.ᐸꟷ(9);
    var chᴛ3 = ch;
    switch (select(ᐸꟷ(chᴛ3, ꓸꓸꓸ))) {
    case 0 when chᴛ3.ꟷᐳ(out var v): {
        fmt.Println("S3", v);
        break;
    }}

    ch.ᐸꟷ(10);
    var chᴛ4 = ch;
    switch (select(ᐸꟷ(chᴛ4, ꓸꓸꓸ))) {
    case 0 when chᴛ4.ꟷᐳ(out _): {
        fmt.Println("S4");
        break;
    }}

    close(ch);
    var chᴛ5 = ch;
    switch (select(ᐸꟷ(chᴛ5, ꓸꓸꓸ))) {
    case 0 when chᴛ5.ꟷᐳ(out var rΔ2, out var ok): {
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
    var (ᴛ1, ᴛ2) = mS["a", ꟷ];
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I1", st, okS);
    var (ᴛ3, ᴛ4) = (mS["zz", ꟷ]);
    (st, okS) = (ᴛ3, ᴛ4);
    fmt.Println("I2", st == nil, okS);
    var (ᴛ5, ᴛ6) = g();
    fmt.Println(ᴛ5, ᴛ6);

    var cS = new channel<str>(1);
    cS.ᐸꟷ((@string)"c");
    var (ᴛ7, ᴛ8) = ᐸꟷ(cS, ꟷ);
    (st, okS) = (ᴛ7, ᴛ8);
    fmt.Println("I3", st, okS);
    close(cS);
    var (ᴛ9, ᴛ10) = (ᐸꟷ(cS, ꟷ));
    (st, okS) = (ᴛ9, ᴛ10);
    fmt.Println("I4", st, okS);

    any x = ((str)(@string)"t");
    var (ᴛ11, ᴛ12) = x._<str>(ᐧ);
    (st, okS) = (ᴛ11, ᴛ12);
    fmt.Println("I5", st, okS);
    var (ᴛ13, ᴛ14) = (x._<str>(ᐧ));
    (st, okS) = (ᴛ13, ᴛ14);
    fmt.Println("I6", st, okS);

    var (ᴛ15, ᴛ16) = mS["a", ꟷ];
    (st, var okN) = (ᴛ15, ᴛ16);
    fmt.Println("I7", st, okN);

    var mI = new map<@string, fmt.Stringer>{["b"] = ((str)(@string)"y")};
    (st, okS) = mI["b", ꟷ];
    fmt.Println("I8", st, okS);
}

internal static void main() {
    selectArms();
    ifaceArms();
    switchArms();
}

} // end main_package
