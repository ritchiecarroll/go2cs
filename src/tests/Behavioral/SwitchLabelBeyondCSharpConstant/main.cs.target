namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

partial struct word /*num:nuint*/;

internal static nuint allOnes => /* ^uint(0) */ unchecked((nuint)18446744073709551615);

internal static UntypedInt top => /* math.MaxInt64 */ 9223372036854775807;

internal static @string widestLabels(uint64 v) {
    switch (v) {
    case var ᴛ when ᴛ == (uint64)Δmath.MaxUint64 - 1: {
        return "max - 1";
    }
    case var ᴛ when ᴛ == (uint64)Δmath.MaxUint64: {
        return "max";
    }
    case 0: {
        return "zero";
    }}

    return "no case";
}

internal static @string complementLabels(nint v) {
    switch (v) {
    case var ᴛ when ᴛ == ~(nint)0: {
        return "^int(0)";
    }
    case var ᴛ when ᴛ == ~(nint)1: {
        return "^int(1)";
    }
    case var ᴛ when ᴛ == ~0 - 5: {
        return "^0 - 5";
    }
    case 0: {
        return "zero";
    }}

    return "no case";
}

internal static @string unsignedComplementLabels(nuint v) {
    switch (v) {
    case var ᴛ when ᴛ == ~(nuint)0: {
        return "^uint(0)";
    }
    case var ᴛ when ᴛ == ~(nuint)0 - 1: {
        return "^uint(0) - 1";
    }
    case var ᴛ when ᴛ == (allOnes >> 1): {
        return "allOnes >> 1";
    }}

    return "no case";
}

internal static @string definedLabels(word v) {
    switch (v) {
    case var ᴛ when ᴛ == (word)(~((word)((word)0))): {
        return "^word(0)";
    }
    case var ᴛ when ᴛ == (word)(((word)allOnes) - 1): {
        return "word(allOnes) - 1";
    }
    case var ᴛ when ᴛ == (word)(3): {
        return "three";
    }}

    return "no case";
}

internal static @string signedLabels(int64 v) {
    switch (v) {
    case var ᴛ when ᴛ == 9223372036854775806L: {
        return "top - 1";
    }
    case var ᴛ when ᴛ == -(int64)top: {
        return "-top";
    }
    case var ᴛ when ᴛ == -(1099511627776L): {
        return "-(1 << 40)";
    }}

    return "no case";
}

internal const uint16 flag = /* 1 << 15 */ 32768;

internal static @string flaggedLabels(uint16 v) {
    switch (v) {
    case var ᴛ when ᴛ == (uint16)((uint16)Δmath.MaxInt8 | flag): {
        return "MaxInt8 | flag";
    }}

    return "no case";
}

internal static @string plainLabels(nint v) {
    switch (v) {
    case var ᴛ when ᴛ == ~0: {
        return "^0";
    }
    case var ᴛ when ᴛ == ~5: {
        return "^5";
    }
    case var ᴛ when ᴛ == (1 << 4): {
        return "1 << 4";
    }
    case var ᴛ when ᴛ == -(7): {
        return "-(7)";
    }}

    return "no case";
}

internal static void main() {
    foreach (var (_, v) in range(slice<uint64>([0, 1, Δmath.MaxUint64 - 1, Δmath.MaxUint64]))) {
        fmt.Println("widest", v, widestLabels(v));
    }

    foreach (var (_, v) in range(slice<nint>([0, -1, -2, -6, 7]))) {
        fmt.Println("complement", v, complementLabels(v));
    }

    foreach (var (_, v) in range(slice<nuint>([0, ~(nuint)0, ~(nuint)0 - 1, ~(nuint)0 >> 1]))) {
        fmt.Println("unsigned complement", v, unsignedComplementLabels(v));
    }

    foreach (var (_, v) in range(slice<word>([0, 3, ~((word)((word)0)), ~((word)((word)0)) - 1]))) {
        fmt.Println("defined", v, definedLabels(v));
    }

    foreach (var (_, v) in range(slice<int64>([0, 9223372036854775806L, -Δmath.MaxInt64, -(1099511627776L)]))) {
        fmt.Println("signed", v, signedLabels(v));
    }

    foreach (var (_, v) in range(slice<uint16>([Δmath.MaxInt8, (uint16)((uint16)Δmath.MaxInt8 | flag)]))) {
        fmt.Println("flagged", v, flaggedLabels(v));
    }

    foreach (var (_, v) in range(slice<nint>([0, -1, -6, 16, -7]))) {
        fmt.Println("plain", v, plainLabels(v));
    }
}

} // end main_package
