namespace go;

using fmt = fmt_package;

partial class main_package {

internal static array<nint> sink = new(101);

internal static void f(nint n) {
    if (n == 0) {
        return;
    }
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(n);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var valueᴛ1): {
        sink[rec(n)] = valueᴛ1;
        break;
    }}
}

internal static nint rec(nint n) {
    f(n - 1);
    return n;
}

internal static void main() {
    f(100);

    nint sum = 0;
    foreach (var (_, v) in range(sink.ΔRangeSnapshot())) {
        sum += v;
    }

    fmt.Println("sum:", sum);

    var (stop, idle) = (new channel<EmptyStruct>(0), new channel<EmptyStruct>(0));
    close(stop);
    fmt.Println(nestedMsg(stop, idle));

    var ready = new channel<EmptyStruct>(0);
    close(ready);
    fmt.Println(nestedMsg(idle, ready));
}

internal static @string nestedMsg(channel<EmptyStruct> quit, channel<EmptyStruct> ready) {
    var readyᴛ1 = ready;
    var quitᴛ1 = quit;
    switch (select(ᐸꟷ(readyᴛ1, ꓸꓸꓸ), ᐸꟷ(quitᴛ1, ꓸꓸꓸ))) {
    case 0 when readyᴛ1.ꟷᐳ(out _): {
        return "ready";
    }
    case 1 when quitᴛ1.ꟷᐳ(out _): {
        var readyᴛ2 = ready;
        switch (builtin.trySelect(ᐸꟷ(readyᴛ2, ꓸꓸꓸ))) {
        case 0 when readyᴛ2.ꟷᐳ(out _): {
            return "inner ready";
        }
        default: {
            return "inner default";
        }}
        break;
    }}
    return default;
}

} // end main_package
