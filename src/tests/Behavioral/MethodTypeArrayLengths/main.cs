namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = MethodTypeArrayLengths.lib_package;
using MethodTypeArrayLengths;

partial class main_package {

partial struct Arith {
    internal nint calls;
}

public static error Sum(this ref Arith t, /*[3]*/ array<nint> args, ж<nint> Ꮡreply) {
    args = args.Clone();
    ref var reply = ref Ꮡreply.DerefOrNull();

    t.calls++;
    foreach (var (_, a) in range(args.ΔRangeSnapshot())) {
        reply += a;
    }
    return default;
}

partial struct Args {
    public array<nint> V = new(3);
}

public static error Boxed(this ref Arith t, Args args, ж<nint> Ꮡreply) {
    args = args.ΔClone();
    ref var reply = ref Ꮡreply.DerefOrNull();

    t.calls++;
    reply = args.V[1];
    return default;
}

public static error Swap(this ref Arith t, /*[2]*/ ж<array<nint>> Ꮡargs, /*[2]*/ ж<array<nint>> Ꮡreply) {
    ref var args = ref Ꮡargs.DerefOrNull();
    ref var reply = ref Ꮡreply.DerefOrNull();

    (reply[0], reply[1]) = (args[1], args[0]);
    return default;
}

partial struct Val {
}

public static error Last(this Val _, /*[4]*/ array<nint> args, ж<nint> Ꮡreply) {
    args = args.Clone();
    ref var reply = ref Ꮡreply.DerefOrNull();

    reply = args[len(args) - 1];
    return default;
}

partial struct Svc {
    /*embed*/ public Arith Arith;
    /*embed*/ public ж<Val> Val;
    /*embed*/ public MethodTypeArrayLengths.lib_package.Far Far;
}

partial struct Deep {
    /*embed*/ public ж<Svc> Svc;
}

public static error Sum(this ref Deep d, /*[5]*/ array<nint> args, ж<nint> Ꮡreply) {
    args = args.Clone();
    ref var reply = ref Ꮡreply.DerefOrNull();

    reply = 100 + len(args);
    return default;
}

partial struct Box<T> {
    internal T last;
}

public static error Keep<T>(this ref Box<T> b, /*[2]*/ array<T> args, ж<T> Ꮡreply) {
    args = args.Clone();
    ref var reply = ref Ꮡreply.DerefOrNull();

    assign(ref b.last, args[1]);
    assign(ref reply, b.last);
    return default;
}

partial interface Summer {
    error Sum([GoArrayDims(3)] array<nint> args, ж<nint> reply);
}

partial struct Wrap {
    /*embed*/ public Summer Summer;
}

partial struct Fn {
    internal nint n;
}

public static partial /*[3]*/ array<nint> Apply(this ref Fn f, /*func([2])([3])*/ Func<array<nint>, array<nint>> g) {
    f.n++;
    return g(array<nint>([f.n, 2]));
}

internal static void serve(any rcvr) {
    var t = reflect.TypeOf(rcvr);
    foreach (var i in range(t.NumMethod())) {
        var m = t.Method(i);
        var arg = m.Type.In(1);
        var argp = arg.Kind() == reflect.Pointer;
        if (argp) {
            arg = arg.Elem();
        }
        var (argv, reply) = (reflect.New(arg), reflect.New(m.Type.In(2).Elem()));
        if (arg.Kind() == reflect.Struct) {
            fill(argv.Elem().Field(0), ref (@new<nint>()).DerefOrNull());
        } else {
            fill(argv.Elem(), ref (@new<nint>()).DerefOrNull());
        }
        var @in = argv;
        if (!argp) {
            @in = argv.Elem();
        }
        m.Func.Call(slice<reflect.Value>([reflect.ValueOf(rcvr), @in, reply]));
        fmt.Println(t, m.Name, m.Type, reply.Elem().Interface());
    }
}

internal static void fill(reflect.Value v, ref nint n) {
    foreach (var i in range(v.Len())) {
        var e = v.Index(i); if (e.Kind() == reflect.Array) {
            fill(e, ref n);
        } else {
            n++;
            e.SetInt((int64)(n));
        }
    }
}

internal static void main() {
    serve(Ꮡ(new Arith()));
    serve(new Val());
    serve(Ꮡ(new Val()));
    serve(Ꮡ(new Svc(Val: Ꮡ(new Val()))));
    serve(new Svc(Val: Ꮡ(new Val())));
    serve(Ꮡ(new Deep(Ꮡ(new Svc(Val: Ꮡ(new Val()))))));
    serve(Ꮡ(new Box<nint>()));
    serve(new Wrap(new ArithжSummer(Ꮡ(new Arith()))));
    serve(Ꮡ(new Wrap(new ArithжSummer(Ꮡ(new Arith())))));

    var (at, st) = (reflect.TypeOf(Ꮡ(new Arith())), reflect.TypeOf(Ꮡ(new Svc())));
    fmt.Println(AreEqual(at.Method(1).Type, reflect.TypeOf(((Func<ж<Arith>, array<nint>, ж<nint>, error>)(main_package.Sum)))), AreEqual(st.Method(3).Type, reflect.TypeOf(((Func<ж<Svc>, array<nint>, ж<nint>, error>)(mainᴛSvcᴛpkg.Sum)))));
    fmt.Println(AreEqual(at.Method(1).Type, reflect.TypeOf([GoFunc("main.func1")] error (ж<Arith> _Δp0, [GoArrayDims(3)] array<nint> _Δp1, ж<nint> _Δp2) => default)));
    fmt.Println(AreEqual(at.Method(1).Type, reflect.TypeOf([GoFunc("main.func2")] error (ж<Arith> _Δp0, [GoArrayDims(4)] array<nint> _Δp1, ж<nint> _Δp2) => default)));
    fmt.Println(AreEqual(at.Method(1).Type.In(1), reflect.TypeOf(new nint[]{}.array(3))), st.Method(1).Type.In(1).Elem().Elem().Len());
    fmt.Printf("%T %T %T %T\n"u8, ((Func<ж<Arith>, array<nint>, ж<nint>, error>)(main_package.Sum)), ((Func<ж<Svc>, ж<array<array<nint>>>, ж<array<nint>>, error>)([GoWrapper("(*Svc).Grid")] (p0, p1, p2) => builtin.wrapperRecv(p0).of(Svc.ᏑFar).Grid(p1, p2))), ((Func<Svc, array<nint>, ж<nint>, error>)(mainᴛSvcᴛpkg.Last)), ((Func<Summer, array<nint>, ж<nint>, error>)([GoWrapper("Summer.Sum")] (p0, p1, p2) => builtin.wrapperRecv(p0).Sum(p1, p2))));

    any x = ((Func<ж<Arith>, ж<array<nint>>, ж<array<nint>>, error>)(main_package.Swap));
    var (_, ok) = x.AsGoType(typeof(Func<ж<Arith>, ж<array<nint>>, ж<array<nint>>, error>))._ᶠ<Func<ж<Arith>, ж<array<nint>>, ж<array<nint>>, error>>(ᐧ, "func(,[2],[2])");
    var (_, other) = x.AsGoType(typeof(Func<ж<Arith>, ж<array<nint>>, ж<array<nint>>, error>))._ᶠ<Func<ж<Arith>, ж<array<nint>>, ж<array<nint>>, error>>(ᐧ, "func(,[3],[2])");
    fmt.Println(ok, other);

    var apply = reflect.TypeOf(Ꮡ(new Fn())).Method(0);
    fmt.Println(apply.Type, apply.Type.In(1).In(0).Len(), apply.Type.Out(0).Len());
}

} // end main_package
