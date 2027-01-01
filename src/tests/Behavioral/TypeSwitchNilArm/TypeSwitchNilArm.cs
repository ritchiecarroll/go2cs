namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial interface Shape {
    float64 Area();
}

partial struct Sq {
    internal float64 s;
}

public static float64 Area(this Sq q) { return q.s * q.s; }

internal static @string describe(any x) {
    switch (x.type()) {
    case null: {
        var v = x;
        return fmt.Sprintf("nil %v %T %t"u8, v, v, v == nil);
    }
    case nint v: {
        return fmt.Sprintf("int %d"u8, v + 1);
    }
    default: {
        var v = x;
        return fmt.Sprintf("other %v"u8, v);
    }}
}

internal static @string shape(Shape s) {
    switch (s.type()) {
    case null: {
        var v = s;
        Shape w = v;
        return fmt.Sprintf("nil shape %v %t"u8, w, w == nil);
    }
    case Sq v: {
        return fmt.Sprintf("sq %.1f"u8, v.Area());
    }}
    return "?";
}

internal static @string mixed(any x) {
    switch (x.type()) {
    case @string v: {
        return "string "u8 + v;
    }
    case null:
    case bool _: {
        var v = x;
        return fmt.Sprintf("nil-or-bool %v"u8, v);
    }}
    return "none";
}

internal static partial @string reassign(error err) {
    switch (err.type()) {
    case null: {
        var v = err;
        v = errors.New("was nil");
        return v.Error();
    }
    default: {
        var v = err;
        return "err "u8 + v.Error();
    }}
}

internal static @string quiet(any x) {
    switch (x.type()) {
    case null: {
        return "quiet nil";
    }
    case nint v: {
        return fmt.Sprint("quiet int ", v);
    }}
    return "quiet other";
}

internal static void main() {
    foreach (var (_, x) in range(slice<any>([default, (nint)4, (@string)"s"]))) {
        fmt.Println(describe(x));
    }
    fmt.Println(shape(default), shape(new Sq(2D)));
    foreach (var (_, x) in range(slice<any>([(@string)"a", default, true, (nint)3]))) {
        fmt.Println(mixed(x));
    }
    fmt.Println(reassign(default), reassign(errors.New("boom")));
    fmt.Println(quiet(default), quiet((nint)1), quiet(2.5D));
    fmt.Println(impure(default));
    fmt.Println(impure((nint)1));
}

internal static nint calls;

internal static any next(any x) {
    calls++;
    return x;
}

internal static @string impure(any x) {
    var switchᴛ1 = next(x);
    switch (switchᴛ1.type()) {
    case null: {
        var v = switchᴛ1;
        return fmt.Sprint("impure nil ", v, " calls ", calls);
    }}
    return fmt.Sprint("impure other calls ", calls);
}

} // end main_package
