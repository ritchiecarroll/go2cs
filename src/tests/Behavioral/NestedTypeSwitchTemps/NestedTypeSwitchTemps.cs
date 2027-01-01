namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface A {
    void a();
}

partial interface B {
    void b();
}

partial struct ta {
}

internal static void a(this ta _) { }

partial struct tb {
}

internal static void b(this tb _) { }

partial struct tab {
}

internal static void a(this tab _) { }

internal static void b(this tab _) { }

internal static @string nested(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<A>(out var _): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<A>(out var _): {
            return "AA";
        }
        case {} ᴛ1 when ᴛ1._<B>(out var _): {
            return "AB";
        }}

        return "A?";
    }
    case {} ᴛ0 when ᴛ0._<B>(out var _): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<A>(out var _): {
            return "BA";
        }
        case {} ᴛ1 when ᴛ1._<B>(out var _): {
            return "BB";
        }}

        return "B?";
    }}

    return "??";
}

internal static @string deep(any x, any y, any z) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<A>(out var _): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<B>(out var _): {
            switch (z.type()) {
            case {} ᴛ2 when ᴛ2._<A>(out var _): {
                return "ABA";
            }
            case {} ᴛ2 when ᴛ2._<B>(out var _): {
                return "ABB";
            }}

            return "AB?";
        }}

        return "A?";
    }}

    return "?";
}

internal static @string multi(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<A>(out var _):
    case {} ᴛ1 when ᴛ1._<B>(out var _): {
        switch (y.type()) {
        case {} ᴛ2 when ᴛ2._<A>(out var _):
        case {} ᴛ3 when ᴛ3._<B>(out var _): {
            return "m/m";
        }
        case nint: {
            return "m/int";
        }}

        return "m/?";
    }}

    return "?";
}

internal static @string arrays(any x, any y) {
    switch (x.type()) {
    case array<nint> ᴛ0 when ᴛ0.Length == 2: {
        switch (y.type()) {
        case array<nint> ᴛ1 when ᴛ1.Length == 2: {
            return "2/2";
        }
        case array<nint> ᴛ1 when ᴛ1.Length == 3: {
            return "2/3";
        }}

        return "2/?";
    }
    case array<nint> ᴛ0 when ᴛ0.Length == 3: {
        switch (y.type()) {
        case array<nint> ᴛ1 when ᴛ1.Length == 2: {
            return "3/2";
        }}

        return "3/?";
    }}

    return "?";
}

internal static @string funcs(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Func<nint>>(out var _): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._ᶠ<Func<nint>>(out var _): {
            return "f/f";
        }
        case {} ᴛ1 when ᴛ1._<A>(out var _): {
            return "f/A";
        }}

        return "f/?";
    }}

    return "?";
}

internal static @string generic<T>(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<T>(out var _, []): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<T>(out var _, []): {
            return "T/T";
        }
        case {} ᴛ1 when ᴛ1._<A>(out var _): {
            return "T/A";
        }}

        return "T/?";
    }}

    return "?";
}

internal static partial @string closure(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<A>(out var _): {
        [GoFunc("closure.func1")] @string f() {
            switch (y.type()) {
            case {} ᴛ1 when ᴛ1._<A>(out var _): {
                return "cA";
            }
            case {} ᴛ1 when ᴛ1._<B>(out var _): {
                return "cB";
            }}

            return "c?";
        }
        return f();
    }}

    return "?";
}

internal static @string siblings(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<A>(out var _): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<A>(out var _): {
            return "sAA";
        }}

        break;
    }
    case {} ᴛ0 when ᴛ0._<B>(out var _): {
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<B>(out var _): {
            return "sBB";
        }}

        break;
    }
    default: {
        switch (y.type()) {
        case {} ᴛ0 when ᴛ0._<A>(out var _): {
            return "sdA";
        }}

        break;
    }}

    return "s?";
}

internal static partial @string boundOuter(any x, any y) {
    switch (x.type()) {
    case {} Δv when Δv._<A>(out var v): {
        v.a();
        switch (y.type()) {
        case {} ᴛ1 when ᴛ1._<A>(out var _): {
            return "boA";
        }}

        return "bo?";
    }}
    return "?";
}

internal static partial @string boundInner(any x, any y) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<A>(out var _): {
        switch (y.type()) {
        case {} Δw when Δw._<B>(out var w): {
            w.b();
            return "biB";
        }}
        return "bi?";
    }}

    return "?";
}

internal static @string tagged(any x, nint k) {
    switch (k) {
    case var ᴛ when ᴛ == len(fmt.Sprint(k)): {
        switch (x.type()) {
        case {} ᴛ0 when ᴛ0._<A>(out var _): {
            return "kA";
        }}

        break;
    }}

    return "k?";
}

internal static void main() {
    fmt.Println(nested(new ta(), new tb()), nested(new tb(), new ta()), nested(new ta(), new ta()), nested(new tb(), new tb()), nested(new ta(), (nint)1), nested((nint)1, (nint)2));
    fmt.Println(nested(new tab(), new tb()), nested(new tab(), new tab()));
    fmt.Println(deep(new ta(), new tb(), new ta()), deep(new ta(), new tb(), new tb()), deep(new ta(), new tab(), (nint)0), deep(new ta(), new ta(), (nint)0), deep((nint)0, (nint)0, (nint)0));
    fmt.Println(multi(new ta(), new tb()), multi(new tb(), (nint)1), multi(new tab(), "s"), multi((nint)1, new ta()));
    fmt.Println(arrays(new nint[]{}.array(2), new nint[]{}.array(2)), arrays(new nint[]{}.array(2), new nint[]{}.array(3)), arrays(new nint[]{}.array(3), new nint[]{}.array(2)), arrays(new nint[]{}.array(3), (nint)1), arrays(new nint[]{}.array(4), (nint)1));
    var fn = [GoFunc("main.func1")] nint () => 1;
    fmt.Println(funcs((fn).OrTypedNilFunc(), (fn).OrTypedNilFunc()), funcs((fn).OrTypedNilFunc(), new ta()), funcs((fn).OrTypedNilFunc(), (nint)1), funcs((nint)1, (fn).OrTypedNilFunc()));
    fmt.Println(generic<nint>((nint)1, (nint)2), generic<nint>((nint)1, new ta()), generic<nint>((nint)1, (@string)"s"), generic<@string>((nint)1, (nint)2));
    fmt.Println(closure(new ta(), new ta()), closure(new ta(), new tb()), closure(new ta(), (nint)1), closure((nint)1, new ta()));
    fmt.Println(siblings(new ta(), new ta()), siblings(new tb(), new tb()), siblings((nint)1, new ta()), siblings((nint)1, (nint)1), siblings(new ta(), new tb()));
    fmt.Println(boundOuter(new ta(), new ta()), boundOuter(new ta(), (nint)1), boundInner(new ta(), new tb()), boundInner(new ta(), (nint)1));
    fmt.Println(tagged(new ta(), 1), tagged(new tb(), 1));
}

} // end main_package
