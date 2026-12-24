namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using reflect = reflect_package;
using ꓸꓸꓸreflectꓸType = variadic<reflect_package.Type>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial interface zeroer {
    bool IsZero();
}

public partial interface alsoZeroer {
    bool IsZero();
}

public partial interface zeroStringer :
    fmt.Stringer
{
    bool IsZero();
}

partial interface embedsBoth :
    zeroer,
    fmt.Stringer
{
}

partial interface countsZeros {
    nint IsZero();
}

partial interface doer {
    (zeroer, error) Do(nint x, params ꓸꓸꓸstring yʗp);
}

partial interface doCloser :
    Δio.Closer
{
    (zeroer, error) Do(nint x, params ꓸꓸꓸstring yʗp);
}

partial interface sliceDoer {
    (zeroer, error) Do(nint x, slice<@string> y);
}

partial interface takesThree {
    void M([GoArrayDims(3)] array<nint> a);
}

partial interface takesFour {
    void M([GoArrayDims(4)] array<nint> a);
}

partial interface alsoThree {
    void M([GoArrayDims(3)] array<nint> b);
}

partial interface givesThree {
    [return: GoSigDims("func()([3])")] array<nint> M();
}

partial interface givesFour {
    [return: GoSigDims("func()([4])")] array<nint> /*r*/ M();
}

partial interface anyWay {
    void M(channel<nint> c);
}

partial interface sendOnly {
    void M(channel/*<-*/<nint> c);
}

partial interface alsoSendOnly {
    void M(channel/*<-*/<nint> _);
}

partial interface givesReceiver {
    /*<-*/channel<nint> M();
}

partial interface givesChannel {
    channel<nint> M();
}

partial interface takesFunc {
    void M([GoSigDims("func([2])([3])")] Func<array<nint>, array<nint>> f);
}

partial interface takesOtherFunc {
    void M([GoSigDims("func([2])([4])")] Func<array<nint>, array<nint>> f);
}

partial struct number {
    internal nint n;
}

internal static bool IsZero(this number n) { return n.n == 0; }

internal static @string String(this number n) { return fmt.Sprint("number ", n.n); }

partial struct cells {
    public alsoZeroer A;
    public zeroStringer S;
    public error E;
    public any Any;
}

internal static void relations(@string name, reflect.Type t, params ꓸꓸꓸreflectꓸType othersʗp) {
    var others = othersʗp.sslice();

    fmt.Print(name);
    foreach (var (_, u) in range(others)) {
        fmt.Print(" ", t.Implements(u), t.AssignableTo(u), t.ConvertibleTo(u));
    }
    fmt.Println();
}

internal static void attempt(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial interface interfaces_type /*dyn*/ {
    bool IsZero();
}

internal partial interface interfaces_typeᴛ1 /*dyn*/ {
    @string Error();
}

internal partial interface interfaces_typeᴛ2 /*dyn*/ {
    [return: GoSigDims("func()([3])")] array<nint> M();
}

internal partial interface interfaces_typeᴛ3 /*dyn*/ {
    channel<nint> M();
}

internal partial interface interfaces_typeᴛ4 /*dyn*/ {
    void M([GoSigDims("func([2])([3])")] Func<array<nint>, array<nint>> _);
}

internal static void interfaces() {
    var unnamed = reflect.TypeFor<interfaces_type>();
    var others = slice<reflect.Type>([reflect.TypeFor<zeroer>(), reflect.TypeFor<alsoZeroer>(), unnamed, reflect.TypeFor<zeroStringer>(), reflect.TypeFor<embedsBoth>(), reflect.TypeFor<countsZeros>(), reflect.TypeFor<any>(), reflect.TypeFor<error>()]);
    relations("zeroer"u8, reflect.TypeFor<zeroer>(), others.ꓸꓸꓸ);
    relations("alsoZeroer"u8, reflect.TypeFor<alsoZeroer>(), others.ꓸꓸꓸ);
    relations("unnamed"u8, unnamed, others.ꓸꓸꓸ);
    relations("zeroStringer"u8, reflect.TypeFor<zeroStringer>(), others.ꓸꓸꓸ);
    relations("embedsBoth"u8, reflect.TypeFor<embedsBoth>(), others.ꓸꓸꓸ);
    relations("countsZeros"u8, reflect.TypeFor<countsZeros>(), others.ꓸꓸꓸ);
    relations("any"u8, reflect.TypeFor<any>(), others.ꓸꓸꓸ);
    relations("number"u8, reflect.TypeFor<number>(), others.ꓸꓸꓸ);
    relations("doCloser", reflect.TypeFor<doCloser>(), reflect.TypeFor<doer>(), reflect.TypeFor<sliceDoer>(), reflect.TypeFor<Δio.Closer>());
    relations("error", reflect.TypeFor<error>(), reflect.TypeFor<interfaces_typeᴛ1>(), reflect.TypeFor<fmt.Stringer>());
    relations("takesThree", reflect.TypeFor<takesThree>(), reflect.TypeFor<takesFour>(), reflect.TypeFor<alsoThree>());
    relations("givesThree", reflect.TypeFor<givesThree>(), reflect.TypeFor<givesFour>(), reflect.TypeFor<interfaces_typeᴛ2>());
    relations("anyWay", reflect.TypeFor<anyWay>(), reflect.TypeFor<sendOnly>());
    relations("sendOnly", reflect.TypeFor<sendOnly>(), reflect.TypeFor<anyWay>(), reflect.TypeFor<alsoSendOnly>());
    relations("givesReceiver", reflect.TypeFor<givesReceiver>(), reflect.TypeFor<givesChannel>());
    relations("givesChannel", reflect.TypeFor<givesChannel>(), reflect.TypeFor<givesReceiver>(), reflect.TypeFor<interfaces_typeᴛ3>());
    relations("takesFunc", reflect.TypeFor<takesFunc>(), reflect.TypeFor<takesOtherFunc>(), reflect.TypeFor<interfaces_typeᴛ4>());
    relations("ReadWriteCloser", reflect.TypeFor<Δio.ReadWriteCloser>(), reflect.TypeFor<Δio.ReadWriter>(), reflect.TypeFor<Δio.Seeker>());

    ref var from = ref heap<zeroer>(out var Ꮡfrom);

    from = new number(3);
    ref var to = ref heap<alsoZeroer>(out var Ꮡto);
    ref var both = ref heap<zeroStringer>(out var Ꮡboth);

    both = new number(4);
    attempt("set", [GoFunc("interfaces.func1")] () => {
        reflect.ValueOf(Ꮡto).Elem().Set(reflect.ValueOf(Ꮡfrom).Elem());
        return Ꮡto.ValueSlot;
    });
    attempt("set from a wider one", [GoFunc("interfaces.func2")] () => {
        reflect.ValueOf(Ꮡto).Elem().Set(reflect.ValueOf(Ꮡboth).Elem());
        return Ꮡto.ValueSlot;
    });
    from = default;
    attempt("set from nil", [GoFunc("interfaces.func3")] () => {
        reflect.ValueOf(Ꮡto).Elem().Set(reflect.ValueOf(Ꮡfrom).Elem());
        return Ꮡto.ValueSlot == nil;
    });
    attempt("convert", [GoFunc("interfaces.func4")] () => {
        var v = reflect.ValueOf(Ꮡboth).Elem().Convert(reflect.TypeFor<zeroer>());
        return fmt.Sprint(v.Type(), " ", v.Kind(), " ", v.Interface());
    });
    ref var c = ref heap<cells>(new cells(A: new number(1), S: new number(2), E: errors.New("e")), out var Ꮡc);
    ref var fields = ref heap<reflect.Value>(reflect.ValueOf(Ꮡc).Elem(), out var Ꮡfields);
    var fieldsʗ1 = fields;
    attempt("a field from a field", [GoFunc("interfaces.func5")] () => {
        fieldsʗ1.Field(0).Set(fieldsʗ1.Field(1));
        return Ꮡc.Value.A;
    });
    var fieldsʗ2 = fields;
    attempt("any from an error", [GoFunc("interfaces.func6")] () => {
        fieldsʗ2.Field(3).Set(fieldsʗ2.Field(2));
        return Ꮡc.Value.Any;
    });
    var fieldsʗ3 = fields;
    attempt("an argument", [GoFunc("interfaces.func7")] () => {
        var f = [GoFunc("interfaces.func7.1")] @string (alsoZeroer x) => fmt.Sprint("called with ", x);
        return reflect.ValueOf((f).OrTypedNilFunc()).Call(slice<reflect.Value>([fieldsʗ3.Field(1)]))[0];
    });
    attempt("append", [GoFunc("interfaces.func8")] () => reflect.Append(reflect.ValueOf(slice<alsoZeroer>([new number(7)])), reflect.ValueOf(Ꮡboth).Elem()).Interface());
    attempt("a map's value", [GoFunc("interfaces.func9")] () => {
        var m = new map<@string, alsoZeroer>{};
        reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(Ꮡboth).Elem());
        return m;
    });
}

} // end main_package
