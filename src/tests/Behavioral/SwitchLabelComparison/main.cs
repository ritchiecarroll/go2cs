namespace go;

using fmt = fmt_package;

partial class main_package {

public static UntypedInt KB => /* 1 << 10 */ 1024;

internal static readonly @string name = "go"u8;

internal static @string comparisonLabels(bool v, nint x, nint y) {
    switch (v) {
    case var ᴛ when ᴛ == (x == y): {
        return "x == y";
    }
    case var ᴛ when ᴛ == (x != y): {
        return "x != y";
    }}

    return "no case";
}

internal static @string stringComparisonLabel(bool v, @string name) {
    switch (v) {
    case var ᴛ when ᴛ == (name == "go"u8): {
        return "name == go";
    }
    case var ᴛ when ᴛ == (name != "go"u8): {
        return "name != go";
    }}

    return "no case";
}

internal static @string callLabels(bool v, slice<nint> s) {
    switch (v) {
    case var ᴛ when ᴛ == (len(s) > 1 && s[0] == s[1]): {
        return "first two equal";
    }
    case var ᴛ when ᴛ == (len(s) == 0 || s[0] < 0): {
        return "empty or negative";
    }}

    return "no case";
}

internal static @string constantComparisonLabels(bool v) {
    switch (v) {
    case var ᴛ when ᴛ == (1 == 1.0D): {
        return "1 == 1.0";
    }
    case var ᴛ when ᴛ == (KB == 1): {
        return "KB == 1";
    }}

    return "no case";
}

internal static @string constantStringComparisonLabel(bool v) {
    switch (v) {
    case var ᴛ when ᴛ == (name != "go"): {
        return "name != go";
    }
    case var ᴛ when ᴛ == (name == "go"): {
        return "name == go";
    }}

    return "no case";
}

internal static @string orderedConstantLabel(bool v) {
    switch (v) {
    case var ᴛ when ᴛ == KB < 1: {
        return "KB < 1";
    }
    case var ᴛ when ᴛ == KB >= 1: {
        return "KB >= 1";
    }}

    return "no case";
}

internal static void main() {
    foreach (var (_, v) in range(slice<bool>([false, true]))) {
        fmt.Println("constant comparison", v, constantComparisonLabels(v), constantStringComparisonLabel(v), orderedConstantLabel(v));

        foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1]), array<nint>([1, 2]), array<nint>([2, 1])}.slice(), 2))) {
            var pair = vᴛ1.Clone();

            fmt.Println("comparison", v, pair.Clone(), comparisonLabels(v, pair[0], pair[1]));
        }

        foreach (var (_, name) in range(slice<@string>(["go", "c#"]))) {
            fmt.Println("string comparison", v, name, stringComparisonLabel(v, name));
        }

        foreach (var (_, s) in range(slice<slice<nint>>([default, [-1], [3], [4, 4], [4, 5]]))) {
            fmt.Println("call", v, s, callLabels(v, s));
        }
    }
}

} // end main_package
