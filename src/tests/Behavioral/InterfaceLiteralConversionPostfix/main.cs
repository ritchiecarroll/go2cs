namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct X {
    internal nint n;
}

public static error Validate(this X x) {
    if (x.n < 0) {
        return fmt.Errorf("negative %d"u8, x.n);
    }
    return default;
}

public static @string String(this X x) { return fmt.Sprintf("X(%d)"u8, x.n); }

partial struct Y {
}

partial interface validator {
    error Validate();
}

internal partial interface checkChain_type /*dyn*/ {
    error Validate();
}

internal static partial error checkChain(any m, any alt) {
    var (v, ok) = ((any)(m))._<checkChain_type>(ᐧ); if (ok) {
        var err = v.Validate(); if (err != nil) {
            return err;
        }
    } else if (((any)(alt))._<checkChain_type>(out var vΔ1)) {
        return vΔ1.Validate();
    }
    return default;
}

internal static partial error checkNamed(any m) {
    var (v, ok) = ((any)(m))._<validator>(ᐧ); if (ok) {
        return v.Validate();
    }
    return errors.New("not a validator");
}

internal static partial error checkConcrete(X x) {
    var (v, ok) = ((any)(x))._<checkChain_type>(ᐧ); if (ok) {
        return v.Validate();
    }
    return default;
}

internal static (@string, bool) assigned(any m) {
    X v = default;
    bool ok = default;
    (v, ok) = ((any)(m))._<X>(ᐧ);
    return (v.String(), ok);
}

internal static X single(any m) {
    return ((any)(m))._<X>();
}

internal static partial error selected(X x) {
    return ((checkChain_type)(x)).Validate();
}

internal static Func<error> methodValue(X x) {
    return ((checkChain_type)(x)).Validate;
}

internal static float64 constant() {
    return ((any)3.5D)._<float64>();
}

internal static (any, bool) toEmpty(any m) {
    var (v, ok) = ((any)(m))._<any>(ᐧ);
    return (v, ok);
}

internal static partial nint toFunc(any m) {
    var (f, ok) = ((any)(m))._ᶠ<Func<nint>>(ᐧ); if (ok) {
        return f();
    }
    return -1;
}

internal static nint send() {
    var c = new channel<nint>(1);
    ((channel/*<-*/<nint>)(c)).ᐸꟷ(9);
    return ᐸꟷ(c);
}

internal static void main() {
    fmt.Println(checkChain(new X(1), default), checkChain(new X(-1), default), checkChain(new Y(), new X(-2)), checkChain(new Y(), new Y()));
    fmt.Println(checkNamed(new X(-3)), checkNamed(new Y()));
    fmt.Println(checkConcrete(new X(-4)), checkConcrete(new X(4)));
    var (ᴛ1, ᴛ2) = assigned(new X(5));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = assigned(new Y());
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(single(new X(6)));
    fmt.Println(selected(new X(-7)), selected(new X(7)));
    fmt.Println(methodValue(new X(-8))());
    fmt.Println(constant());
    var (ᴛ5, ᴛ6) = toEmpty(new X(9));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = toEmpty(default);
    fmt.Println(ᴛ7, ᴛ8);
    fmt.Println(toFunc([GoFunc("main.func1")] nint () => 10), toFunc(new X()));
    fmt.Println(send());
}

} // end main_package
