namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct holder {
    internal any value;
}

internal static @string sprint(any x) {
    switch (x.type()) {
    case @string v: {
        return "str:"u8 + v;
    }
    case null: {
        return "none";
    }
    default: {
        var v = x;
        return fmt.Sprintf("other:%v"u8, v);
    }}
}

internal static void main() {
    any arg = default;
    arg = (@string)"<nil>";
    fmt.Println(sprint(arg));

    var args = slice<any>([(nint)1, default, (@string)"keep"]);
    foreach (var (i, vᴛ1) in range(args)) {
        var a = vᴛ1;

        if (a == nil) {
            a = (@string)"<missing>";
        }
        fmt.Println(i, sprint(a));
    }

    holder h = default;
    h.value = (@string)"field";
    fmt.Println(sprint(h.value));
}

} // end main_package
