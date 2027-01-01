namespace go;

using fmt = fmt_package;

partial class main_package {

public delegate nint Mapper(nint _);

public static partial nint Apply(this Mapper m, nint x) { return m(x); }

public delegate nint BinderOp(ж<binder> _Δp0, nint _Δp1);

public delegate void Cleanup(@string _);

public partial struct binder {
    internal nint seen;
}

internal static nint visit(this ref binder b, nint x) {
    b.seen++;
    return x * 10;
}

internal static nint @double(nint x) { return x * 2; }

internal static Mapper wrap(Func<nint, nint> f) { return f is {} fnᴛ1 ? new Mapper(fnᴛ1) : null; }

internal static partial nint apply(Mapper m, nint x) {
    if (m == nil) {
        return -1;
    }

    return m(x);
}

internal static Func<nint, nint> unwrap(Mapper m) { return (m is {} fnᴛ1 ? new Func<nint, nint>(fnᴛ1) : null); }

internal static (Func<nint, nint>, bool) pair(Func<nint, nint> f) { return (f, f != nil); }

internal static partial @string /*msg*/ callNil(Mapper m) { @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("callNil.func1")] () => {
        var r = recover(); if (r != nil) {
            msg = fmt.Sprint(r);
        }
    }, ref ᒐ);

    m(1);

    msg = "no panic";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

internal static partial void deferred(Cleanup c) { GoFrame ᒐ = default; try {
    defer((c is {} fnᴛ1 ? new Action<@string>(fnᴛ1) : null), (@string)"deferred", ref ᒐ);
    fmt.Println("defer: body runs first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    Func<nint, nint> nilFn = default;
    Func<nint, nint> fv = @double;

    var m1 = nilFn is {} fnᴛ1 ? new Mapper(fnᴛ1) : null;
    fmt.Println("conversion of nil is nil:", m1 == nil);
    fmt.Println("conversion of a nil parameter is nil:", wrap(default) == nil);

    var m2 = new Mapper(@double);
    fmt.Println("conversion of a package func:", m2(21), m2.Apply(4));

    var m3 = wrap(fv);
    fmt.Println("conversion of a parameter:", m3(5), m3.Apply(6));

    var b = Ꮡ(new binder());
    var m4 = new Mapper(b.visit);
    fmt.Println("conversion of a method value:", m4(3), m4.Apply(4), b.seen);

    var op = new BinderOp(((Func<ж<binder>, nint, nint>)(main_package.visit)));
    fmt.Println("conversion of a method expression:", op(b, 5), b.seen);

    nint n = 0;
    var inc = [GoFunc("main.func1")] (nint x) => {
        n += x;
        return n;
    };
    var m5 = inc is {} fnᴛ2 ? new Mapper(fnᴛ2) : null;
    m5(2);
    inc(3);
    m5(4);
    fmt.Println("conversion of a closure shares its state:", n);

    fmt.Println("conversion as an operand:", (fv is {} fnᴛ3 ? new Mapper(fnᴛ3) : null)(13), (fv is {} fnᴛ4 ? new Mapper(fnᴛ4) : null).Apply(14), (nilFn is {} fnᴛ5 ? new Mapper(fnᴛ5) : null) == nil, (fv is {} fnᴛ6 ? new Mapper(fnᴛ6) : null) != nil);

    fmt.Println("argument:", apply((fv is {} fnᴛ7 ? new Mapper(fnᴛ7) : null), 7), apply((nilFn is {} fnᴛ8 ? new Mapper(fnᴛ8) : null), 7));

    Func<nint, nint> back = (m3 is {} fnᴛ9 ? new Func<nint, nint>(fnᴛ9) : null);
    fmt.Println("assignment to the unnamed signature:", back(8), back != nil);

    Mapper mz = (nilFn is {} fnᴛ10 ? new Mapper(fnᴛ10) : null);
    fmt.Println("var declaration of nil:", mz == nil);

    mz = (fv is {} fnᴛ11 ? new Mapper(fnᴛ11) : null);
    fmt.Println("assignment of a value:", mz(9));

    var u = unwrap(m2);
    fmt.Println("return:", u(10), unwrap(default) == nil);

    Mapper t = default;
    bool ok = default;
    (var tᴛ1, ok) = pair(@double);
    t = (tᴛ1 is {} fnᴛ12 ? new Mapper(fnᴛ12) : null);
    fmt.Println("tuple assignment:", t(11), ok);
    (var tᴛ2, ok) = pair(default);
    t = (tᴛ2 is {} fnᴛ13 ? new Mapper(fnᴛ13) : null);
    fmt.Println("tuple assignment of nil:", t == nil, ok);

    var ms = slice<Mapper>([(fv is {} fnᴛ14 ? new Mapper(fnᴛ14) : null), (nilFn is {} fnᴛ15 ? new Mapper(fnᴛ15) : null)]);
    fmt.Println("composite literal:", ms[0](12), ms[1] == nil);

    deferred([GoFunc("main.func2")] (@string s) => {
        fmt.Println("defer: callee runs", s);
    });

    var done = new channel<bool>(0);

    var doneʗ1 = done;
    Cleanup g = [GoFunc("main.func3")] (@string s) => {
        fmt.Println("go: callee runs", s);
        doneʗ1.ᐸꟷ(true);
    };
    var gʗ1 = g;
    goǃ((gʗ1 is {} fnᴛ16 ? new Action<@string>(fnᴛ16) : null), (@string)"in a goroutine");
    ᐸꟷ(done);

    fmt.Println("call of a converted nil:", callNil(m1));
    fmt.Println("call of a converted nil parameter:", callNil(wrap(default)));
}

} // end main_package
