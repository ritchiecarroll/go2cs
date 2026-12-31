namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint made;

internal static channel<nint> fresh() {
    made++;
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(made * 10);
    return ch;
}

internal static nint afterCalls;

internal static partial channel<nint> after() {
    afterCalls++;
    var ch = new channel<nint>(0);
    var chʗ1 = ch;
    goǃ([GoFunc("after.func1")] () => {
        chʗ1.ᐸꟷ(99);
    });
    return ch;
}

internal static array<nint> sink = new(2);

internal static nint swap(ref channel<nint> ch, channel<nint> repl) {
    ch = repl;
    return 0;
}

internal static void main() {
    var selᴛ1 = fresh();
    switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ))) {
    case 0 when selᴛ1.ꟷᐳ(out var v): {
        fmt.Println("S1 got:", v, "made =", made);
        break;
    }}

    var selᴛ2 = after();
    switch (select(ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when selᴛ2.ꟷᐳ(out var v): {
        fmt.Println("S2 got:", v, "afterCalls =", afterCalls);
        break;
    }}

    ref var ch = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡch);
    ch.ᐸꟷ(7);
    var repl = new channel<nint>(1);
    repl.ᐸꟷ(8);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var valueᴛ1): {
        sink[swap(ref ch, repl)] = valueᴛ1;
        fmt.Println("S3 sink[0] =", sink[0], "len(ch) =", len(ch), "len(repl) =", len(repl));
        break;
    }}

    var selᴛ4 = fresh();
    switch (builtin.trySelect(ᐸꟷ(selᴛ4, ꓸꓸꓸ))) {
    case 0 when selᴛ4.ꟷᐳ(out var v): {
        fmt.Println("S4 got:", v, "made =", made);
        break;
    }
    default: {
        fmt.Println("S4 default (wrong)");
        break;
    }}
}

} // end main_package
