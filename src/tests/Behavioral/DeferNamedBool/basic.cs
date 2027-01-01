namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static UntypedInt depthLimit => 5;
internal static UntypedFloat scaleBy => 1.5;
internal static UntypedInt letter => /* 'r' */ 114;
internal static readonly @string greeting = "hi"u8;

partial struct stack {
    internal @string name;
}

partial interface pusher {
    void push(nint n);
    void note(@string s);
    void both(nint n, @string s);
}

internal static void push⁔(/*this*/ ref stack s, nint n) { fmt.Printf("%s push %T %d\n"u8, s.name, n, n); }
internal static void note⁔(/*this*/ ref stack s, @string t) { fmt.Printf("%s note %T %s\n"u8, s.name, t, t); }
internal static void both⁔(/*this*/ ref stack s, nint n, @string t) { fmt.Println(s.name, "both", n, t); }

internal static (nint, error) result⁔(/*this*/ ref stack s, nint n) {
    fmt.Println(s.name, "result", n);
    return (n, default);
}

internal static void float⁔(/*this*/ ref stack s, float64 f) { fmt.Printf("%s float %T %v\n"u8, s.name, f, f); }
internal static void letter⁔(/*this*/ ref stack s, rune r) { fmt.Printf("%s letter %T %c\n"u8, s.name, r, r); }
internal static void complex⁔(/*this*/ ref stack s, complex128 c) { fmt.Printf("%s complex %T %v\n"u8, s.name, c, c); }
internal static void wide⁔(/*this*/ ref stack s, int64 n, uint8 u) { fmt.Printf("%s wide %T %d %T %d\n"u8, s.name, n, n, u, u); }

internal static void many⁔(/*this*/ ref stack s, nint first, params ꓸꓸꓸnint restʗp) {
    var rest = restʗp.slice();

    fmt.Println(s.name, "many", first, rest);
}

internal static void boxed⁔(/*this*/ ref stack s, any v) { fmt.Printf("%s boxed %T %v\n"u8, s.name, v, v); }

partial struct token {
    internal @string s;
}

internal static void push(this token t, nint n) { fmt.Println(t.s, "token", n); }

partial struct cell<T> {
    internal T v;
}

internal static void put<T>(this ref cell<T> c, T v) {
    v = v.ΔCopy();

    fmt.Printf("cell %T %v\n"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static void size<T>(this ref cell<T> c, nint n) { fmt.Println("size", n); }

internal static partial void pushAll(ж<stack> s, nint n) { GoFrame ᒐ = default; try {
    pusher p = new stackжpusher(s);
    var f = [GoWrapper("(*stack).push-fm")] (nint p1) => s.push(p1);
    var g = [GoWrapper("(*stack).note-fm")] (@string p1) => s.note(p1);
    defer(s.push, (nint)(5 << 1), ref ᒐ);
    defer(s.push, (nint)(1 + 2), ref ᒐ);
    defer(s.push, (nint)(-(4)), ref ᒐ);
    defer(s.push, (nint)(7 / 2), ref ᒐ);
    defer(s.push, unchecked((nint)(1099511627777L)), ref ᒐ);
    defer(s.push, (nint)((rune)'a' + 1), ref ᒐ);
    defer(s.push, (nint)(/* 6.0 / 2 */ 3L), ref ᒐ);
    defer(s.push, (nint)(depthLimit), ref ᒐ);
    defer(s.push, (nint)(depthLimit + 1), ref ᒐ);
    defer(s.push, n + 1, ref ᒐ);
    defer(s.note, (@string)("a" + "b"), ref ᒐ);
    defer(s.note, greeting + "!", ref ᒐ);
    defer(s.note, ("a") + @"b" + greeting, ref ᒐ);
    defer(s.note, (@string)"one", ref ᒐ);
    defer(s.both, (nint)(1 + 2), (@string)("a" + "b"), ref ᒐ);
    defer(s.both, n, (@string)("a" + "b"), ref ᒐ);
    defer(s.result, (nint)(depthLimit * 2), ref ᒐ);
    defer(s.@float, (float64)(scaleBy * 2D), ref ᒐ);
    defer(s.@float, (float64)(1D + 2D), ref ᒐ);
    defer(s.@float, (float64)(-scaleBy), ref ᒐ);
    defer(s.letter, (rune)(letter + 1), ref ᒐ);
    defer(s.complex, (complex128)(/* scaleBy + 1 */ 2.5D + 0D.i()), ref ᒐ);
    defer(s.complex, 1D + 2D.i(), ref ᒐ);
    defer(s.wide, (int64)8589934593L, (uint8)(200 + 55), ref ᒐ);
    defer(() => s.many(1 + 2, 3 + 4, depthLimit + 1), ref ᒐ);
    defer(() => s.boxed((nint)(depthLimit + 1)), ref ᒐ);
    defer(() => s.boxed((@string)("a" + "b")), ref ᒐ);
    var pʗ1 = p;
    defer(pʗ1.push, (nint)(5 << 1), ref ᒐ);
    var pʗ2 = p;
    defer(pʗ2.note, (@string)("a" + "b"), ref ᒐ);
    var pʗ3 = p;
    defer(pʗ3.both, (nint)(1 + 2), (@string)("a" + "b"), ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.push(ᴛ1), new token("t"), 1 + 2, ref ᒐ);
    defer((Ꮡ(new cell<nint>())).put, (nint)(1 + 2), ref ᒐ);
    defer((Ꮡ(new cell<@string>())).put, (@string)("a" + "b"), ref ᒐ);
    defer((Ꮡ(new cell<@string>())).size, (nint)(1 + 2), ref ᒐ);
    var fʗ1 = f;
    defer(fʗ1, (nint)(1 + 2), ref ᒐ);
    var gʗ1 = g;
    defer(gʗ1, (@string)("a" + "b"), ref ᒐ);
    defer(((Action<ж<stack>, nint>)(mainᴛstack.push)), s, (nint)(1 + 2), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct sender {
    internal channel<@string> c;
}

internal static void number(this sender s, nint n) { s.c.ᐸꟷ(fmt.Sprintf("%T %d"u8, n, n)); }
internal static void text(this sender s, @string t) { s.c.ᐸꟷ(t); }

internal static void scaled(this ref sender s, float64 f) {
    var evalᴛ1 = fmt.Sprint(f);
    s.c.ᐸꟷ(evalᴛ1);
}

internal static void pair(this sender s, nint n, @string t) { s.c.ᐸꟷ(fmt.Sprint(n, t)); }

internal static partial void basics() {
    pushAll(Ꮡ(new stack("s")), 7);
    ref var s = ref heap<sender>(new sender(new channel<@string>(0)), out var Ꮡs);
    var sʗ1 = s;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.number(ᴛ1), sʗ1, 5 << 1);
    fmt.Println(ᐸꟷ(s.c));
    var sʗ2 = s;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.text(ᴛ1), sʗ2, "a" + "b");
    fmt.Println(ᐸꟷ(s.c));
    goǃ(Ꮡs.scaled, (float64)(scaleBy * 2D));
    fmt.Println(ᐸꟷ(s.c));
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.pair(ᴛ1, ᴛ2), Ꮡs.Value, depthLimit - 1, "a" + "b");
    fmt.Println(ᐸꟷ(s.c));
}

} // end main_package
