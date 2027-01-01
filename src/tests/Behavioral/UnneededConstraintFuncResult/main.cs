namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = UnneededConstraintFuncResult.lib_package;
using UnneededConstraintFuncResult;

partial class main_package {

partial interface failure {
    @string Error();
}

partial interface keyed<K> {
    K Key();
}

partial struct APIError {
    public @string Msg;
}

public static @string Error(this ref APIError a) { return "api "u8 + a.Msg; }

partial struct code /*num:nint*/;

internal static @string Error(this code c) { return "code"; }

partial interface sum {
    nint Size();
}

partial interface sized {
    nint Size();
}

partial struct digest {
    internal nint n;
}

internal static nint Size(this ref digest d) { return d.n; }

internal static ж<digest> newDigest() { return Ꮡ(new digest(3)); }

internal static partial @string typeOf<E, Eᴺ>(Func<E> f) {
    ref var z = ref heap(builtin.GoZero<E>(), out var Ꮡz);
    var evalᴛ1 = f();
    var evalᴛ2 = reflect.TypeFor<Eᴺ>();
    return fmt.Sprintf("%T %T %T %s"u8, (z.ΔCopy()).OrTypedNilOf(), Ꮡz, slice<E>([evalᴛ1]), evalᴛ2);
}

internal static nint /*n*/ has<E>(Func<E> f, any x) {
    nint n = default;

    var (_, ok) = x._<E>(ᐧ); if (ok) {
        n |= (nint)(1);
    }
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<E>(out var _): {
        n |= (nint)(2);
        break;
    }}

    ref var z = ref heap(builtin.GoZero<E>(), out var Ꮡz);
    if (errors.As(fmt.Errorf("w: %w"u8, x._<error>()), Ꮡz)) {
        n |= (nint)(4);
    }
    return n;
}

internal static partial bool same<E>(Func<E> f, any x) { return AreEqual(((any)(f()).OrTypedNilOf()), x); }

internal static partial @string calls<E>(Func<E> f)
    where E : failure
{ return f().Error(); }

internal partial struct hold_type<E> /*dyn*/ {
    public E V;
}

internal static partial slice<any> /*out*/ hold<E>(Func<E> f) {
    slice<any> @out = default;

    var xs = slice<E>([f(), f()]);
    foreach (var (_, x) in range(xs)) {
        @out = append(@out, (any)((x.ΔCopy()).OrTypedNilOf()));
    }
    return append(@out, (any)(xs), (any)(new hold_type<E>(f())));
}

internal static @string sizeOf<H, Hᴺ>(Func<H> f) {
    H z = builtin.GoZero<H>();
    return fmt.Sprintf("%T %s"u8, (z).OrTypedNilOf(), reflect.TypeFor<Hᴺ>());
}

internal static partial @string pair<E, D, Eᴺ>(Func<E> f, Func<D> g)
    where D : keyed<E>
{
    var d = g();
    return fmt.Sprintf("%T %v"u8, (d.Key()).OrTypedNilOf(), reflect.TypeFor<Eᴺ>());
}

partial struct door {
    internal ж<APIError> e;
}

internal static ж<APIError> Key(this ref door d) { return d.e; }

partial struct cdoor {
    internal code e;
}

internal static code Key(this ref cdoor d) { return d.e; }

partial struct other {
}

internal static @string Error(this ref other _) { return "other"; }

internal static @string nested<E>(Func<E> f) { return typeOf<E, E>(f) + "|"u8 + lib.Zero(f); }

internal static partial void main() {
    var a = Ꮡ(new APIError("x"));
    var aʗ1 = a;
    var mk = [GoFunc("main.func1")] () => aʗ1;
    var aʗ2 = a;
    var two = [GoFunc("main.func2")] () => (aʗ2, errors.New("two"));

    var aʗ3 = a;
    fmt.Println(typeOf<ж<APIError>, ж<APIError>>(mk), typeOf<code, code>([GoFunc("main.func3")] code () => 3), typeOf<error, error>([GoFunc("main.func4")] error () => new APIErrorжerror(aʗ3)));
    fmt.Println(has(mk, a.OrTypedNil()), has(mk, Ꮡ(new other())), has(mk, (code)1));
    fmt.Println(same(mk, a.OrTypedNil()), calls(builtin.widen<ж<APIError>, failure>(mk, elemᴛ0 => new APIErrorжfailure(elemᴛ0))));
    foreach (var (_, x) in range(hold(mk))) {
        fmt.Printf("%T "u8, x);
    }
    fmt.Println();
    fmt.Println(sizeOf<ж<digest>, ж<digest>>(newDigest), sizeOf<sized, sized>([GoFunc("main.func5")] sized () => new digestжsized(newDigest())));
    var aʗ4 = a;


    fmt.Println(pair<ж<APIError>, keyed<ж<APIError>>, ж<APIError>>(mk, builtin.widen<ж<door>, keyed<ж<APIError>>>([GoFunc("main.func6")] ж<door> () => Ꮡ(new door(aʗ4)), elemᴛ1 => new doorжkeyed(elemᴛ1))), pair<code, keyed<code>, code>([GoFunc("main.func7")] code () => 1, builtin.widen<ж<cdoor>, keyed<code>>([GoFunc("main.func8")] ж<cdoor> () => Ꮡ(new cdoor(4)), elemᴛ1 => new cdoorжkeyed(elemᴛ1))));
    fmt.Println(lib.Zero(mk), lib.Two(two));
    var aʗ5 = a;
    foreach (var (_, x) in range(lib.Arg(4, [GoFunc("main.func9")] (ж<APIError>, error) (nint _) => (aʗ5, default)))) {
        fmt.Printf("%T "u8, x);
    }
    fmt.Println();
    fmt.Println(nested(mk));
    var fv = typeOf<ж<APIError>, ж<APIError>>;
    fmt.Println(fv(mk));
}

} // end main_package
