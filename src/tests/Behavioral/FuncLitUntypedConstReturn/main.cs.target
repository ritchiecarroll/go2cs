namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

internal static UntypedInt maxRune => /* '\U0010FFFF' */ 1114111;
internal static UntypedInt runeSelf => 0x80;
internal static UntypedInt bigConst => /* 1 << 40 */ 1099511627776;

internal static partial rune apply(Func<rune, rune> f, rune r) { return f(r); }

internal static partial nint compareWith(uint16 a, uint16 b, Func<uint16, uint16, nint> cmp) { return cmp(a, b); }

internal static partial int64 applyInt64(Func<bool, int64> f, bool v) { return f(v); }

internal static partial int32 applyInt32(Func<bool, int32> f, bool v) { return f(v); }

internal static partial float32 applyFloat32(Func<float32> f) { return f(); }

internal static partial float64 applyFloat64(Func<float64> f) { return f(); }

partial struct level /*num:nint*/;
partial struct small /*num:uint8*/;
partial struct handle /*num:uintptr*/;
partial struct mark /*num:rune*/;
partial struct ratio /*num:float64*/;

internal static UntypedFloat halfConst => 0.5;

internal static partial time.Duration wait(Func<nint, time.Duration> backoff) { return backoff(1); }

internal static partial void show<T>(Func<nint, T> f) { fmt.Printf("%T %v\n"u8, (f).OrTypedNilFunc(), (f(1)).OrTypedNilOf()); }

internal static @string kind(any v) {
    switch (v.type()) {
    case nint: {
        return "int";
    }
    case time.Duration: {
        return "duration";
    }
    case int32: {
        return "int32";
    }
    case int64: {
        return "int64";
    }}

    return "other";
}

internal static partial void main() {
    var maxFn = [GoFunc("main.func1")] rune (rune _) => maxRune;
    fmt.Println(apply(maxFn, 'a'));

    var encode = [GoFunc("main.func2")] rune (rune r) => {
        if (r == runeSelf) {
            return maxRune;
        }
        if (r == maxRune) {
            return runeSelf;
        }
        return r;
    };
    fmt.Println(apply(encode, runeSelf));
    fmt.Println(apply(encode, maxRune));
    fmt.Println(apply(encode, 'x'));

    [GoFunc("main.func3")] int64 pick(bool neg) {
        if (neg) {
            return -1;
        }
        return bigConst;
    }
    fmt.Println(pick(false), pick(true));

    var invalid = [GoFunc("main.func4")] rune (rune r) => maxRune + 1;
    fmt.Println(apply(invalid, 'c'));

    var shrink = [GoFunc("main.func5")] (rune r) => (rune)'a';
    fmt.Println(apply(shrink, maxRune));

    var isBetter = [GoFunc("main.func6")] nint (uint16 a, uint16 b) => {
        if (a < b) {
            return -1;
        } else if (a > b) {
            return +1;
        }
        return 0;
    };
    fmt.Println(compareWith(3, 9, isBetter), compareWith(9, 3, isBetter), compareWith(4, 4, isBetter));

    var scale = [GoFunc("main.func7")] int64 (bool on) => {
        if (on) {
            return 9;
        }
        return 0;
    };
    fmt.Println(applyInt64(scale, true), applyInt64(scale, false));

    var half = [GoFunc("main.func8")] () => 0.5F;
    fmt.Println(applyFloat32(half));

    var whole = [GoFunc("main.func9")] () => 3D;
    fmt.Println(applyFloat64(whole));

    var rank = [GoFunc("main.func10")] (bool hi) => {
        if (hi) {
            return 100;
        }
        return -100;
    };
    fmt.Println(applyInt32(rank, true), applyInt32(rank, false));

    fmt.Println(apply([GoFunc("main.func11")] (rune _) => maxRune, 'b'));

    var fired = new channel<EmptyStruct>(1);
    var firedʗ1 = fired;
    var backoff = [GoFunc("main.func12")] time.Duration (nint _) => {
        var firedᴛ1 = firedʗ1.ᐸꟷ(new EmptyStruct(), ꓸꓸꓸ);
        switch (builtin.trySelect(firedᴛ1)) {
        case 0: {
            break;
        }
        default: {
            break;
        }}
        return 0;
    };
    fmt.Println(wait(backoff), len(fired));
    var pause = [GoFunc("main.func13")] time.Duration (nint _) => bigConst;
    fmt.Println(wait(pause));
    var grade = [GoFunc("main.func14")] level (nint n) => {
        if (n > 1) {
            return -2;
        }
        return +2;
    };
    show(grade);
    var shrunk = [GoFunc("main.func15")] small (nint _) => 200;
    show(shrunk);
    var opened = [GoFunc("main.func16")] handle (nint _) => 5;
    show(opened);
    var marked = [GoFunc("main.func17")] mark (nint _) => (rune)'m';
    show(marked);
    var third = [GoFunc("main.func18")] ratio (nint _) => 3D;
    show(third);
    var halved = [GoFunc("main.func19")] ratio (nint _) => halfConst;
    show(halved);

    var sum = [GoFunc("main.func20")] nint (nint _) => 1 + 2;
    show(sum);
    var bits = [GoFunc("main.func21")] int64 (nint _) => (int64)1 << 3;
    show(bits);
    var paren = [GoFunc("main.func22")] nuint (nint _) => (4);
    show(paren);
    var letter = [GoFunc("main.func23")] nint (nint _) => (rune)'a' + 1;
    show(letter);
    var hours = [GoFunc("main.func24")] time.Duration (nint _) => 2 * 3;
    show(hours);
    var share = [GoFunc("main.func25")] ratio (nint _) => 1D / 2.0D;
    show(share);
    var wave = [GoFunc("main.func26")] complex64 (nint _) => 2F;
    show(wave);
    var shifted = [GoFunc("main.func27")] float32 (nint _) => 1 << 3;
    show(shifted);
    fmt.Println(kind(sum(1)), kind(hours(1)), kind(bits(1)));
    var quotient = [GoFunc("main.func28")] float64 (nint _) => 3 / 2;
    show(quotient);
    var rest = [GoFunc("main.func29")] float32 (nint _) => 7 % 4 - 3 / 2;
    show(rest);
    var flipped = [GoFunc("main.func30")] float64 (nint _) => ~7;
    show(flipped);
    var either = [GoFunc("main.func31")] float32 (nint n) => {
        if (n > 1) {
            return 7 / 2;
        }
        return -(5 / 3);
    };
    show(either);
    fmt.Println(kind(quotient(1)), kind(rest(1)), kind(flipped(1)), kind(either(1)));
    var narrow = [GoFunc("main.func32")] (nint _) => (uint8)(1 + 2);
    show(narrow);
    var quarter = [GoFunc("main.func33")] (nint _) => 1D / 4.0D;
    show(quarter);
    var plus = [GoFunc("main.func34")] (nint _) => 3 / 2 + 4D;
    show(plus);
    var twice = [GoFunc("main.func35")] (nint _) => 2 * time.Second;
    show(twice);
    var port = [GoFunc("main.func36")] uint16 (nint n) => {
        if (n > 1) {
            return (uint16)n;
        }
        return 80;
    };
    show(port);
    var mask = [GoFunc("main.func37")] uint32 (nint n) => {
        if (n > 1) {
            return (uint32)n;
        }
        return (1 << 4) - 1;
    };
    show(mask);
    var tag = [GoFunc("main.func38")] mark (nint n) => {
        if (n > 1) {
            return (mark)(rune)n;
        }
        return (rune)'m';
    };
    show(tag);
    var part = [GoFunc("main.func39")] ratio (nint n) => {
        if (n > 1) {
            return (ratio)(float64)n;
        }
        return 0.25D;
    };
    show(part);
    var mixed = [GoFunc("main.func40")] (nint n) => {
        if (n > 1) {
            return (level)n;
        }
        return 1;
    };
    show(mixed);
    definedResults();
}

} // end main_package
