namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct flag /*bool*/;

partial struct mask /*num:uint8*/;

internal static flag yes => true;
internal static flag no => false;

internal static mask low => 1;
internal static mask high => 4;

internal const bool on = true;
internal const bool off = false;

internal static @string constantLabel(bool v) {
    switch (v) {
    case var ᴛ when ᴛ == (true && false): {
        return "true && false";
    }}

    return "no case";
}

internal static @string namedConstantLabel(bool v) {
    switch (v) {
    case var ᴛ when ᴛ == (on && off): {
        return "on && off";
    }}

    return "no case";
}

internal static @string typedConstantLabel(flag v) {
    switch (v) {
    case var ᴛ when ᴛ == (flag)(((flag)((bool)yes  &&  (bool)no))): {
        return "yes && no";
    }}

    return "no case";
}

internal static @string constantAmongVariables(mask v, mask m) {
    switch (v) {
    case var ᴛ when ᴛ == (mask)((mask)(low | high)): {
        return "low | high";
    }
    case var ᴛ when ᴛ == m: {
        return "m";
    }
    case var ᴛ when ᴛ == (mask)((mask)(high & ~low)): {
        return "high &^ low";
    }}

    return "no case";
}

internal static @string constantAmongBools(flag v, flag a) {
    switch (v) {
    case var ᴛ when ᴛ == (flag)(((flag)((bool)yes  &&  (bool)no))): {
        return "yes && no";
    }
    case var ᴛ when ᴛ == a: {
        return "a";
    }}

    return "no case";
}

internal static @string logicalLabels(bool v, bool a, bool b) {
    switch (v) {
    case var ᴛ when ᴛ == (a && b): {
        return "a && b";
    }
    case var ᴛ when ᴛ == (a || b): {
        return "a || b";
    }}

    return "no case";
}

internal static @string orderLabels(bool v, nint x, nint y) {
    switch (v) {
    case var ᴛ when ᴛ == x < y: {
        return "x < y";
    }
    case var ᴛ when ᴛ == x >= y: {
        return "x >= y";
    }}

    return "no case";
}

internal static @string listOfLabels(bool v, bool a, bool b, bool c, bool d) {
    switch (v) {
    case var ᴛ when ᴛ == (a && b) || ᴛ == (c || d): {
        return "a && b, c || d";
    }
    case var ᴛ when ᴛ == !a: {
        return "!a";
    }}

    return "no case";
}

internal static @string parenthesizedLabel(bool v, bool a, bool b) {
    switch (v) {
    case var ᴛ when ᴛ == (a && b): {
        return "(a && b)";
    }
    case var ᴛ when ᴛ == ((a) || (b)): {
        return "(a) || (b)";
    }}

    return "no case";
}

internal static @string definedBoolTag(flag v, flag a, flag b) {
    switch (v) {
    case var ᴛ when ᴛ == ((flag)((bool)a  &&  (bool)b)): {
        return "a && b";
    }
    case var ᴛ when ᴛ == ((flag)((bool)a  ||  (bool)b)): {
        return "a || b";
    }}

    return "no case";
}

internal static @string bitLabels(nint v, nint m, nint n) {
    switch (v) {
    case var ᴛ when ᴛ == (m | n): {
        return "m | n";
    }
    case var ᴛ when ᴛ == (m & n): {
        return "m & n";
    }
    case var ᴛ when ᴛ == (m ^ n): {
        return "m ^ n";
    }
    case var ᴛ when ᴛ == (m & ~n): {
        return "m &^ n";
    }}

    return "no case";
}

internal static @string definedBitLabels(mask v, mask m, mask n) {
    switch (v) {
    case var ᴛ when ᴛ == (mask)(m | n): {
        return "m | n";
    }
    case var ᴛ when ᴛ == (mask)(m & n): {
        return "m & n";
    }}

    return "no case";
}

internal static @string fallsThrough(bool v, bool a, bool b) {
    @string result = "";

    var matchᴛ1 = false;
    if (v == (a && b)) { matchᴛ1 = true;
        result += "[a && b]"u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && v == (a == b)) {
        result += "[a == b]"u8;
    }
    else if (v == (a || b)) { matchᴛ1 = true;
        result += "[a || b]"u8;
    }

    if (result == ""u8) {
        return "no case";
    }

    return result;
}

internal static @string interfaceTag(any v, bool a, bool b) {
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, a && b): {
        return "a && b";
    }
    case var ᴛ when AreEqual(ᴛ, a || b): {
        return "a || b";
    }}

    return "no case";
}

internal static void main() {
    var bools = slice<bool>([false, true]);

    foreach (var (_, v) in range(bools)) {
        fmt.Println("constant", v, constantLabel(v), namedConstantLabel(v), typedConstantLabel((flag)v));
        fmt.Println("constant among bools", v, constantAmongBools((flag)v, true), constantAmongBools((flag)v, false));
    }

    foreach (var (_, v) in range(bools)) {
        foreach (var (_, a) in range(bools)) {
            foreach (var (_, b) in range(bools)) {
                fmt.Println("logical", v, a, b, logicalLabels(v, a, b));
                fmt.Println("parenthesized", v, a, b, parenthesizedLabel(v, a, b));
                fmt.Println("defined bool", v, a, b, definedBoolTag((flag)v, (flag)a, (flag)b));
                fmt.Println("fallthrough", v, a, b, fallsThrough(v, a, b));
                fmt.Println("interface", v, a, b, interfaceTag(v, a, b));
                fmt.Println("list", v, a, b, listOfLabels(v, a, b, !a, !b));
            }
        }
    }

    foreach (var (_, v) in range(bools)) {
        foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1]), array<nint>([1, 2]), array<nint>([2, 1])}.slice(), 2))) {
            var pair = vᴛ1.Clone();

            fmt.Println("order", v, pair.Clone(), orderLabels(v, pair[0], pair[1]));
        }
    }

    foreach (var (_, v) in range(slice<nint>([0, 1, 2, 3, 4, 5, 6, 7]))) {
        fmt.Println("bit", v, bitLabels(v, 3, 5), bitLabels(v, 6, 1));
        fmt.Println("constant among variables", v, constantAmongVariables((mask)(uint8)v, 2), constantAmongVariables((mask)(uint8)v, 5));
        fmt.Println("defined bit", v, definedBitLabels((mask)(uint8)v, 3, 5), definedBitLabels((mask)(uint8)v, 6, 1));
    }
}

} // end main_package
