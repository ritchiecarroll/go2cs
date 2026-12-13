namespace go;

using fmt = fmt_package;

partial class main_package {

internal static @string bound(any x) {
    switch (x.type()) {
    case nint n: {
        return fmt.Sprint("int ", n);
    }
    default: {
        var n = x;
        break;
    }}
    return "none";
}

internal static @string unbound(any x) {
    switch (x.type()) {
    case nint: {
        return "int";
    }
    default: {
        break;
    }}

    return "none";
}

internal static @string commented(any x) {
    switch (x.type()) {
    case nint n: {
        return fmt.Sprint("int ", n);
    }
    case @string _:
    case slice<byte> _: {
        var n = x;
        return fmt.Sprint("text ", n);
    }
    default: {
        var n = x;
        break;
    }}
    return "none";
}

internal static @string middle(any x) {
    switch (x.type()) {
    case nint n: {
        return fmt.Sprint("int ", n);
    }
    default: {
        var n = x;
        break;
    }
    case @string n: {
        return fmt.Sprint("text ", n);
    }}
    return "none";
}

internal static void main() {
    fmt.Println(bound((nint)1), bound(2.5D));
    fmt.Println(unbound((nint)1), unbound("a"));
    fmt.Println(commented((nint)1), commented("a"), commented(slice<byte>("b"u8)), commented(2.5D));
    fmt.Println(middle((nint)1), middle("a"), middle(2.5D));
}

} // end main_package
