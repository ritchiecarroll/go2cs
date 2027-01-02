namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct lexer {
    internal @string text;
    internal slice<nint> data;
    internal nint pos;
    internal uint8 step;
}

internal static nint scan⁔(/*this*/ ref lexer l) {
    l.pos += 2;
    l.step++;
    return l.pos;
}

internal static nint swap⁔(/*this*/ ref lexer l) {
    l.text = "ABCDEFGH";
    l.data = [10, 11, 12, 13, 14, 15, 16, 17];
    l.pos += 3;
    return l.pos;
}

internal static ж<lexer> newLexer() {
    return Ꮡ(new lexer(text: "abcdefgh", data: [0, 1, 2, 3, 4, 5, 6, 7], pos: 1, step: 1));
}

internal static nint at = 1;

internal static nint move() {
    at += 2;
    return at;
}

internal static void show(params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    fmt.Println(args.ꓸꓸꓸ);
}

internal static @string token(ж<lexer> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    var evalᴛ1 = l.pos - 1;
    var evalᴛ2 = l.scan();
    return l.text.slice(evalᴛ1, evalᴛ2);
}

internal static (@string, nint) pair(ж<lexer> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    return (l.text.slice(l.pos), l.scan());
}

internal static void fields() {
    var l = newLexer();
    var evalᴛ1 = l.pos - 1;
    var evalᴛ2 = l.scan();
    @string t = l.text.slice(evalᴛ1, evalᴛ2);
    show("field-1", t, l.pos);

    l = newLexer();
    var evalᴛ3 = l.pos;
    var evalᴛ4 = l.scan();
    t = l.text.slice(evalᴛ3, evalᴛ4);
    show("field", t);

    l = newLexer();
    var evalᴛ5 = l.pos;
    var evalᴛ6 = l.swap();
    show("swapped text", l.text.slice(evalᴛ5, evalᴛ6));

    l = newLexer();
    var evalᴛ7 = l.pos - 1;
    var evalᴛ8 = l.swap();
    show("swapped data", l.data.slice(evalᴛ7, evalᴛ8));

    l = newLexer();
    var evalᴛ9 = l.pos;
    var evalᴛ10 = l.scan();
    var evalᴛ11 = l.scan();
    var d = l.data.slice(evalᴛ9, evalᴛ10, evalᴛ11);
    show("three", d, len(d), cap(d));

    l = newLexer();
    var evalᴛ12 = l.pos - 1;
    var evalᴛ13 = l.pos + 1;
    var evalᴛ14 = l.scan();
    d = l.data.slice(evalᴛ12, evalᴛ13, evalᴛ14);
    show("high too", d, len(d), cap(d));

    l = newLexer();
    var evalᴛ15 = l.step;
    var evalᴛ16 = l.scan();
    var evalᴛ17 = l.text.slice(evalᴛ15, evalᴛ16);
    var evalᴛ18 = (uint8)(l.step + 1);
    var evalᴛ19 = l.scan();
    show("byte", evalᴛ17, l.text.slice(evalᴛ18, evalᴛ19));

    l = newLexer();
    var evalᴛ20 = (nint)l.step;
    var evalᴛ21 = l.scan();
    show("converted", l.text.slice(evalᴛ20, evalᴛ21));

    l = newLexer();
    var evalᴛ22 = l.pos - 1;
    var evalᴛ23 = l.scan();
    show("paren", l.text.slice((evalᴛ22), (evalᴛ23)));

    l = newLexer();
    show("return", token(l));
    var (ᴛ1, ᴛ2) = pair(newLexer());
    fmt.Println(ᴛ1, ᴛ2);
}

internal static partial void variables() {
    main_package.at = 1;
    var evalᴛ1 = move();
    show("bare global", (@string)"abcdefgh"u8.slice(main_package.at, evalᴛ1));
    main_package.at = 1;
    show("global-1", (@string)"abcdefgh"u8.slice(main_package.at - 1, move()));

    ref var i = ref heap<nint>(1, out var Ꮡi);
    [GoFunc("variables.func1")] nint next() {
        Ꮡi.Value += 2;
        return Ꮡi.Value;
    }
    var s = slice<nint>([0, 1, 2, 3, 4, 5, 6, 7]);
    var evalᴛ2 = next();
    show("bare local", s.slice(i, evalᴛ2));
    i = 1;
    show("local+0", s.slice(i + 0, next()));
    i = 1;
    var p = Ꮡi;
    show("deref", s.slice(p.Value, next()));

    var atΔ1 = slice<nint>([1, 9]);
    var atʗ1 = atΔ1;
    [GoFunc("variables.func2")] nint bump() {
        atʗ1[0]++;
        return 5;
    }
    show("element", s.slice(atΔ1[0], bump()));

    var m = new map<@string, nint>{["a"] = 1};
    var mʗ1 = m;
    [GoFunc("variables.func3")] nint grow() {
        mʗ1["a"]++;
        return 5;
    }
    show("map element", s.slice(m["a"], grow()));

    ref var arr = ref heap<array<nint>>(array<nint>([0, 1, 2, 3, 4, 5, 6, 7]), out var Ꮡarr);
    i = 1;
    var evalᴛ3 = i + 1;
    var evalᴛ4 = next();
    show("array", arr.slice(evalᴛ3, evalᴛ4 + 2));
    i = 1;
    show("array pointer", ((Ꮡarr)).slice(i + 1, next() + 2));
}

internal static partial void lengths() {
    ref var s = ref heap<slice<nint>>(slice<nint>([0, 1, 2, 3]), out var Ꮡs);
    [GoFunc("lengths.func1")] nint grow() {
        Ꮡs.ValueSlot = append(Ꮡs.ValueSlot, (nint)9, (nint)9);
        return 5;
    }
    var evalᴛ1 = len(s);
    var evalᴛ2 = grow();
    show("len-2", s.slice(evalᴛ1 - 2, evalᴛ2));

    var l = newLexer();
    var lʗ1 = l;
    [GoFunc("lengths.func2")] nint cut() {
        lʗ1.text = lʗ1.text[..6];
        return 5;
    }
    var evalᴛ3 = len(l.text);
    var evalᴛ4 = cut();
    show("len of a field", l.text.slice(evalᴛ3 - 5, evalᴛ4));
}

internal static void statements() {
    var l = newLexer();
    var evalᴛ1 = l.pos - 1;
    var evalᴛ2 = l.scan();
    @string t = l.text.slice(evalᴛ1, evalᴛ2); if (t == "abc"u8) {
        show("if", t);
    }

    l = newLexer();
    var evalᴛ3 = l.pos - 1;
    var evalᴛ4 = l.scan();
    var exprᴛ1 = l.text.slice(evalᴛ3, evalᴛ4);
    switch (ᐧ) {
    case {} when exprᴛ1 == "abc"u8: {
        show("switch abc");
        break;
    }
    default: {
        show("switch other");
        break;
    }}

    l = newLexer();
    var evalᴛ5 = l.pos - 1;
    var evalᴛ6 = l.scan();
    var evalᴛ7 = l.text.slice(evalᴛ5, evalᴛ6);
    var evalᴛ8 = l.pos - 1;
    var evalᴛ9 = l.scan();
    @string joined = evalᴛ7 + "|" + l.text.slice(evalᴛ8, evalᴛ9);
    show("twice", joined);

    l = newLexer();
    show("arguments", l.text.slice(l.pos), l.scan(), l.text.slice(l.pos));

    l = newLexer();
    var evalᴛ10 = l.pos - 1;
    var evalᴛ11 = l.scan();
    @string a = l.text.slice(evalᴛ10, evalᴛ11);
    nint b = l.pos;
    show("pair", a, b);

    l = newLexer();
    var evalᴛ12 = l.pos - 1;
    var evalᴛ13 = l.scan();
    l.text = l.text.slice(evalᴛ12, evalᴛ13);
    show("into itself", l.text);

    l = newLexer();
    var evalᴛ14 = l.pos - 1;
    var evalᴛ15 = l.scan();
    var copied = appendꓸꓸꓸ(slice<nint>(default), l.data.slice(evalᴛ14, evalᴛ15));
    show("spread", copied);
}

internal static nint back⁔(/*this*/ ref lexer l) {
    l.pos--;
    return 1;
}

internal static (nint, nint) three⁔(/*this*/ ref lexer l) {
    l.pos += 3;
    return (l.pos, 1);
}

internal static nint sum(nint a, nint b) { return a + b; }

partial interface offset<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~uint8
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static partial @string cutAt<I>(@string s, ref I from, Func<nint> next)
    where I : /* offset */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return s.slice((nint)(builtin.ConvertToUInt64<I>(from + builtin.ConvertToType<I>(1))), next()); }

internal static ж<lexer> shared = newLexer();

internal static nint evalᴛ1ʗ = shared.pos - 1;
internal static nint evalᴛ2ʗ = shared.scan();
internal static @string packageText = shared.text.slice(evalᴛ1ʗ, evalᴛ2ʗ);

internal static partial void nested() {
    ref var l = ref heap<ж<lexer>>(newLexer(), out var Ꮡl);
    l.pos = 3;
    var evalᴛ1 = l.back();
    show("call in the low bound", l.text.slice(l.pos + evalᴛ1), l.pos);

    l = newLexer();
    l.pos = 3;
    var evalᴛ2 = l.back();
    var evalᴛ3 = l.pos - evalᴛ2;
    var evalᴛ4 = l.scan();
    show("call in both bounds", l.text.slice(evalᴛ3, evalᴛ4), l.pos);

    nint i = 1;
    nint n = 8;
    var s = slice<nint>([0, 1, 2, 3, 4, 5, 6, 7]);
    [GoFunc("nested.func1")] nint f() {
        i++;
        n--;
        return i + 3;
    }
    var evalᴛ5 = f();
    show("low is a variable", s.slice(i, evalᴛ5));
    (i, n) = (1, 8);
    show("call in the low bound first", s.slice(f() - 4, i + 1));
    (i, n) = (1, 8);
    show("three bounds", s.slice(i + 1, f(), n - 1), cap(s.slice(i + 1, f(), n - 1)));
    (i, n) = (1, 8);
    var evalᴛ6 = i + 1;
    var evalᴛ7 = f();
    var evalᴛ8 = s.slice(evalᴛ6, evalᴛ7);
    var evalᴛ9 = f();
    show("argument list", i, evalᴛ8, n, s.slice(i, evalᴛ9), i);

    l = newLexer();
    var evalᴛ10 = l.pos - 1;
    var (ᴛ3, ᴛ4) = l.three();
    var evalᴛ11 = sum(ᴛ3, ᴛ4);
    show("spread in the high bound", l.text.slice(evalᴛ10, evalᴛ11), l.pos);

    l = newLexer();
    var evalᴛ12 = l.pos;
    var evalᴛ13 = l.scan();
    show("a slice of a slice", l.data.slice(evalᴛ12, evalᴛ13 + 3).slice(l.pos - 3, l.scan() - 2), l.pos);

    l = newLexer();
    show("both sides", l.pos > 0 && ((l.pos - 1) is var evalᴛ14 && (l.scan()) is var evalᴛ15 && l.text.slice(evalᴛ14, evalᴛ15) == "abc"), l.pos);

    l = newLexer();
    for (nint nΔ1 = 0; nΔ1 < 2 && ((l.pos - 1) is var evalᴛ16 && (l.scan()) is var evalᴛ17 && l.text.slice(evalᴛ16, evalᴛ17) != "cde"); nΔ1++) {
        show("loop", nΔ1, l.pos);
    }

    l = newLexer();
    func([GoFunc("nested.func2")] () => { GoFrame ᒐ = default; try {
        var evalᴛ18 = Ꮡl.ValueSlot.pos - 1;
        var evalᴛ19 = Ꮡl.ValueSlot.scan();
        defer(ᴛ1 => show("deferred", ᴛ1), Ꮡl.ValueSlot.text.slice(evalᴛ18, evalᴛ19), ref ᒐ);
        Ꮡl.ValueSlot.pos = 0;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var from = (uint8)1;
    show("type parameter", cutAt("abcdefgh", ref from, [GoFunc("nested.func3")] () => {
        from += 3;
        return 5;
    }));

    var ch = new channel<nint>(1);
    ch.ᐸꟷ(4);
    l = newLexer();
    var evalᴛ20 = l.pos;
    var evalᴛ21 = ᐸꟷ(ch);
    show("receive", l.text.slice(evalᴛ20, evalᴛ21));

    var words = new map<@string, @string>{};
    l = newLexer();
    var evalᴛ22 = l.pos - 1;
    var evalᴛ23 = l.scan();
    var evalᴛ24 = l.text.slice(evalᴛ22, evalᴛ23);
    var evalᴛ25 = l.pos - 1;
    var evalᴛ26 = l.scan();
    words[evalᴛ24] = l.text.slice(evalᴛ25, evalᴛ26);
    show("map key and value", words);
    show("package variable", packageText, shared.pos);
}

internal static void main() {
    nested();
    fields();
    variables();
    lengths();
    statements();
}

} // end main_package
