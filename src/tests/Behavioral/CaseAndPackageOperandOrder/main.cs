namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct box {
    internal nint n;
}

partial struct pair {
    internal nint a, b;
}

internal static nint g = 1;
internal static nint step;
internal static ж<box> h = Ꮡ(new box(n: 1));
internal static slice<nint> nums = [1, 2, 3];
internal static channel<nint> ch = new channel<nint>(4);

internal static nint bump() {
    g++;
    return 10;
}

internal static nint next() {
    step++;
    return step;
}

internal static nint swap() {
    h = Ꮡ(new box(n: 9));
    return 3;
}

internal static (nint, nint) two() {
    g++;
    return (g, 1);
}

internal static nint pick(nint a, nint b) { return a * 100 + b; }
internal static nint sum(nint a, nint b) { return a + b; }
internal static (nint, nint) both(nint a, nint b) { return (a, b); }

internal static nint send() {
    ch.ᐸꟷ(4);
    g++;
    return ᐸꟷ(ch);
}

internal static nint label(@string name, nint n) {
    fmt.Println("  runs", name, n);
    return n;
}

internal static nint evalᴛ1ʗ = bump();
internal static nint inCall = pick(g, evalᴛ1ʗ);
internal static nint evalᴛ2ʗ = bump();
internal static nint inSum = g + evalᴛ2ʗ;
internal static nint evalᴛ3ʗ = swap();
internal static nint throughPointer = pick(h.n, evalᴛ3ʗ);
internal static nint evalᴛ4ʗ = next();
internal static nint element = nums[step] + evalᴛ4ʗ;
internal static nint evalᴛ5ʗ = bump();
internal static map<nint, nint> keyed = new map<nint, nint>{[g] = evalᴛ5ʗ};
internal static nint evalᴛ6ʗ = bump();
internal static int64 converted = (int64)pick(g, evalᴛ6ʗ);
internal static nint evalᴛ7ʗ = bump();
internal static any boxed = pick(g, evalᴛ7ʗ);
internal static nint evalᴛ8ʗ = bump();
internal static @string printed = fmt.Sprint(g, evalᴛ8ʗ, g);
internal static nint evalᴛ9ʗ = send();
internal static nint received = pick(g, evalᴛ9ʗ);
internal static bool guarded = g > 0 && ((bump()) is var evalᴛ10 && pick(g, evalᴛ10) > 5);
internal static (nint, nint) tupleᴛ1ʗ = two();
internal static nint spread = pick(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2) + g;
internal static nint literal = func([GoFunc("init.func1")] nint () => {
    var evalᴛ1 = bump();
    return pick(g, evalᴛ1);
})();
internal static nint evalᴛ11ʗ = bump();
internal static nint first = pick(g, evalᴛ11ʗ);
internal static nint second = g;
internal static nint evalᴛ12ʗ = bump();
internal static (nint, nint) tupleᴛ2ʗ = both(g, evalᴛ12ʗ);
internal static nint left = tupleᴛ2ʗ.Item1;
internal static nint right = tupleᴛ2ʗ.Item2;
internal static nint evalᴛ13ʗ = bump();
internal static nint _ᴛ1ʗ = pick(g, evalᴛ13ʗ);

internal static slice<nint> list = slice<nint>([g, bump(), g]);
internal static pair single = new pair(g, bump());
internal static ж<pair> pointed = Ꮡ(new pair(a: g, b: bump()));
internal static nint evalᴛ14ʗ = g;
internal static nint evalᴛ15ʗ = bump();
internal static nint evalᴛ16ʗ = g;
internal static nint evalᴛ17ʗ = bump();
internal static slice<pair> nested = slice<pair>([new(evalᴛ14ʗ, evalᴛ15ʗ), new(a: evalᴛ16ʗ, b: pick(g, evalᴛ17ʗ)), new(next(), g)]);
internal static nint evalᴛ18ʗ = g;
internal static nint evalᴛ19ʗ = bump();
internal static nint evalᴛ20ʗ = bump();
internal static slice<ж<pair>> pointers = slice<ж<pair>>([Ꮡ(new pair(evalᴛ18ʗ, evalᴛ19ʗ)), Ꮡ(new pair(pick(g, evalᴛ20ʗ), g))]);
internal static nint evalᴛ21ʗ = g;
internal static nint evalᴛ22ʗ = bump();
internal static nint evalᴛ23ʗ = bump();
internal static slice<any> anys = slice<any>([evalᴛ21ʗ, evalᴛ22ʗ, pick(g, evalᴛ23ʗ), (any)new pair(g, bump()), nums[0]]);
internal static nint evalᴛ24ʗ = bump();
internal static nint evalᴛ25ʗ = pick(g, evalᴛ24ʗ);
internal static nint evalᴛ26ʗ = g;
internal static (nint, nint) tupleᴛ3ʗ = two();
internal static array<nint> withSpread = array<nint>([evalᴛ25ʗ, evalᴛ26ʗ, sum(tupleᴛ3ʗ.Item1, tupleᴛ3ʗ.Item2)]);
internal static nint evalᴛ27ʗ = g;
internal static nint evalᴛ28ʗ = bump();
internal static any behindAny = ((any)slice<nint>([evalᴛ27ʗ, pick(g, evalᴛ28ʗ), g]));
internal static nint evalᴛ29ʗ = bump();
internal static map<nint, nint> evalᴛ30ʗ = new map<nint, nint>{[g] = evalᴛ29ʗ, [g + 1] = g};
internal static nint evalᴛ31ʗ = bump();
internal static slice<map<nint, nint>> maps = slice<map<nint, nint>>([evalᴛ30ʗ, new map<nint, nint>{[pick(g, evalᴛ31ʗ)] = g}]);

internal static nint later;
internal static void initᴛlater() {
    var evalᴛ2 = bump();
    later = pick(dep, evalᴛ2);
}
internal static nint dep = bump();

internal static void cases() {
    switch (100 * g + 110) {
    case var ᴛ when ((bump()) is var evalᴛ1 && ᴛ == pick(g, evalᴛ1)): {
        fmt.Println("read after the call", g);
        break;
    }
    case var ᴛ when ᴛ == 7 || ((bump()) is var evalᴛ2 && ᴛ == pick(g - 1, evalᴛ2)): {
        fmt.Println("no", g);
        break;
    }
    case var ᴛ when ᴛ == pick(g - 1, 10): {
        fmt.Println("read before the call", g);
        break;
    }
    default: {
        fmt.Println("none", g);
        break;
    }}

    switch (ᐧ) {
    case {} when ((bump()) is var evalᴛ3 && g == evalᴛ3 + g - 10): {
        fmt.Println("equal", g);
        break;
    }}

    switch (ᐧ) {
    case {} when ((bump()) is var evalᴛ4 && g + evalᴛ4 > 5) && g == 0: {
        fmt.Println("no", g);
        break;
    }
    case {} when ((next()) is var evalᴛ5 && nums[step % 3] == evalᴛ5 * 0 + nums[step % 3]): {
        fmt.Println("the element", step);
        break;
    }}

    switch (((any)g).type()) {
    case nint value: {
        switch (value) {
        case var ᴛ when ((bump()) is var evalᴛ6 && ᴛ == g - evalᴛ6 + 9): {
            fmt.Println("one more", g);
            break;
        }
        default: {
            fmt.Println("no", g);
            break;
        }}

        break;
    }}

    var gᴛ1 = g;
    var matchᴛ2 = (((bump()) is var evalᴛ7 && gᴛ1 == pick(g, evalᴛ7) / 100)) ? 1 : (((bump()) is var evalᴛ8 && gᴛ1 == g + evalᴛ8 - 10)) ? 2 : (gᴛ1 == bump()) ? 4 : 0;
    if (matchᴛ2 == 1) {
        fmt.Println("no", g);
    }
    else if (matchᴛ2 == 2) {
        fmt.Println("no", g);
    }
    else if (matchᴛ2 == 0) { /* default: */
        fmt.Println("neither", g);
        fallthrough = true;
    }
    if (fallthrough || matchᴛ2 == 4) {
        fmt.Println("after it", g);
    }

}

internal static void conditions() {
    var ok = g > 0 && ((bump()) is var evalᴛ1 && pick(g, evalᴛ1) > g * 100);
    fmt.Println(ok, g);

    if (ok && ((bump()) is var evalᴛ2 && pick(g, evalᴛ2) == g * 100 + 10)) {
        fmt.Println("and", g);
    }

    if (!ok || ((bump()) is var evalᴛ3 && pick(g, evalᴛ3) == g * 100 + 10)) {
        fmt.Println("or", g);
    }

    for (nint i = 0; i < 5 && ((bump()) is var evalᴛ4 && g + evalᴛ4 < 1000); i++) {
        g += 100;
    }

    var evalᴛ7 = ok && (((bump()) is var evalᴛ5 && g + evalᴛ5 > 0) || ((bump()) is var evalᴛ6 && g + evalᴛ6 > 0));
    fmt.Println(g, evalᴛ7, g);
}

internal static void comparisons() {
    step = 0;

    switch (ᐧ) {
    case {} when (next() > 3) || (next() < 0) || (next() == 3): {
        fmt.Println("the third call", step);
        break;
    }}

    switch (ᐧ) {
    case {} when (next() == 9) || (next() == 5) || (next() == 6): {
        fmt.Println("the fifth call", step);
        break;
    }}

    switch (ᐧ) {
    case {} when (label("a", 1) == 2) || (label("a", 1) == 3): {
        break;
    }
    case {} when (label("b", 1) > 0) || (label("b", 1) > 1): {
        fmt.Println("b");
        break;
    }}

    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);

    switch (ᐧ) {
    case {} when (ᐸꟷ(ch) == 5) || (ᐸꟷ(ch) == 2): {
        fmt.Println("received", len(ch));
        break;
    }}

    nint n = len(nums);
    switch (ᐧ) {
    case {} when n is > 5 or < 0 or 3: {
        fmt.Println("no call", n);
        break;
    }}

}

internal static void main() {
    fmt.Println(inCall, inSum, throughPointer, element, keyed);
    fmt.Println(converted, boxed, printed, received, guarded, spread, literal);
    fmt.Println(first, second, left, right);
    fmt.Println(list, single, pointed.Value);
    fmt.Println(nested);
    fmt.Println(pointers[0].Value, pointers[1].Value);
    fmt.Println(anys, withSpread.Clone(), behindAny);
    fmt.Println(maps);
    fmt.Println(later, dep, g, step);
    cases();
    conditions();
    comparisons();
    operations();
    firstOperands();
}

internal static nint count = 1;
internal static slice<nint> counts = [1, 2, 3];

internal static bool firstVar;
internal static void initᴛfirstVar() { firstVar = ((raise()) is var evalᴛ32 && count == evalᴛ32) && count > 0; }
internal static bool firstOr;
internal static void initᴛfirstOr() { firstOr = ((raise()) is var evalᴛ33 && count + evalᴛ33 > 5) || count == 3; }
internal static nint firstInCall;
internal static void initᴛfirstInCall() { firstInCall = b2i(((raise()) is var evalᴛ34 && count == evalᴛ34) && say("c")) + count; }

} // end main_package
