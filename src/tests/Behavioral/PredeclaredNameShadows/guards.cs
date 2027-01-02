namespace go;

using fmt = fmt_package;

partial class main_package {

internal static @string nilGuard(any x) {
    switch (x.type()) {
    case nint Δnil: {
        return fmt.Sprint("int ", Δnil + 1);
    }
    case @string Δnil: {
        return "string "u8 + Δnil;
    }
    default: {
        var Δnil = x;
        return fmt.Sprint("other ", Δnil);
    }}
}

internal static @string trueGuard(any x) {
    switch (x.type()) {
    case nint @true: {
        return fmt.Sprint("int ", @true + 1);
    }
    default: {
        var @true = x;
        return fmt.Sprint("other ", @true);
    }}
}

internal static @string lenGuard(any x) {
    switch (x.type()) {
    case nint _:
    case @string _: {
        var len = x;
        return fmt.Sprint("either ", len);
    }
    case slice<nint> len: {
        return fmt.Sprint("slice ", len[0]);
    }}
    return "none";
}

internal static void guards() {
    fmt.Println(nilGuard((nint)1), nilGuard("s"), nilGuard(2.5D));
    fmt.Println(trueGuard((nint)1), trueGuard("s"));
    fmt.Println(lenGuard((nint)1), lenGuard("s"), lenGuard(slice<nint>([4])), lenGuard(default));
    moreGuards();
}

partial interface stringer {
    @string String();
}

partial struct name {
    internal @string s;
}

internal static @string String(this name n) { return n.s; }

internal static partial @string trueForms(any x) {
    switch (x.type()) {
    case {} Δtrue when Δtrue._<stringer>(out var @true): {
        return "stringer "u8 + @true.String();
    }
    case {} Δtrue when Δtrue._ᶠ<Func<nint>>(out var @true): {
        return fmt.Sprint("func ", @true());
    }
    case array<nint> @true when @true.Length == 2: {
        @true = @true.Clone();
        @true[0] = 9;
        return fmt.Sprint("array ", @true);
    }
    case null: {
        var @true = x;
        return fmt.Sprint("nil ", @true == nil);
    }}
    return "none";
}

internal static partial @string nilForms(any x) {
    switch (x.type()) {
    case {} ΔΔnil when ΔΔnil._<stringer>(out var Δnil): {
        return "stringer "u8 + Δnil.String();
    }
    case {} ᴛ0 when ᴛ0._<error>(out var _):
    case slice<nint> _: {
        var Δnil = x;
        return fmt.Sprint("either ", Δnil);
    }}
    return "none";
}

internal static nint nilBoxed(any x) {
    switch (x.type()) {
    case nint Δnilᴛ1: {
        ref var Δnil = ref heap(Δnilᴛ1, out var ᏑΔnil);
        var p = ᏑΔnil;
        p.Value += 2;
        return Δnil;
    }}
    return 0;
}

internal static void moreGuards() {
    fmt.Println(trueForms(new name("n")), trueForms([GoFunc("moreGuards.func1")] nint () => 3), trueForms(array<nint>([1, 2])), trueForms(default), trueForms((nint)1));
    fmt.Println(nilForms(new name("n")), nilForms(slice<nint>([1])), nilForms(fmt.Errorf("x"u8)), nilForms(default), nilBoxed((nint)4), nilBoxed("s"));
}

} // end main_package
