namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void standalone(channel<nint> c) {
    c.ᐸꟷ(1);
L:
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v): {
        fmt.Println("standalone: got", v);
        if (v == 1) {
            goto break_L;
        }
        fmt.Println("standalone: not reached");
        break;
    }}
    break_L:;
    fmt.Println("standalone: after select");
}

internal static void inLoop(channel<nint> c) {
    for (nint i = 0; i < 3; i++) {
        c.ᐸꟷ(i);
L:
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var v): {
            if (v == 1) {
                goto break_L;
            }
            fmt.Println("inLoop: got", v);
            break;
        }}
        break_L:;
        fmt.Println("inLoop: after select", i);
    }
}

internal static void nestedSwitch(channel<nint> c) {
    for (nint i = 0; i < 3; i++) {
        c.ᐸꟷ(i);
L:
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var v): {
            switch (v) {
            case 1: {
                goto break_L;
                break;
            }
            default: {
                fmt.Println("nestedSwitch: got", v);
                break;
            }}

            fmt.Println("nestedSwitch: after switch", v);
            break;
        }}
        break_L:;
        fmt.Println("nestedSwitch: after select", i);
    }
}

internal static void withDefault() {
    var c = new channel<nint>(0);
L:
    var cᴛ1 = c;
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v): {
        fmt.Println("withDefault: got", v);
        break;
    }
    default: {
        fmt.Println("withDefault: default");
        goto break_L;
        break;
    }}
    break_L:;
    fmt.Println("withDefault: after select");
}

internal static nint pick(channel<nint> c) {
L:
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v): {
        if (v < 0) {
            goto break_L;
        }
        return v;
    }}
    break_L:;
    return -1;
}

internal static void main() {
    var c = new channel<nint>(1);
    standalone(c);
    inLoop(c);
    nestedSwitch(c);
    withDefault();
    c.ᐸꟷ(5);
    fmt.Println("pick(5) =", pick(c));
    c.ᐸꟷ(-5);
    fmt.Println("pick(-5) =", pick(c));
}

} // end main_package
