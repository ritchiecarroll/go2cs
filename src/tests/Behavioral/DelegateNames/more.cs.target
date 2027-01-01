namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = DelegateNames.lib_package;
using DelegateNames;

partial class main_package {

public delegate T Pipe<T>(T _);

public static partial T ΔInvoke<T>(this Pipe<T> p, T v) { return p(p(v)); }

public static partial T ΔCombine<T>(this Pipe<T> p, Pipe<T> q) {
    T zero = builtin.GoZero<T>();
    return q.ΔInvoke(p(zero));
}

partial interface transformer<T> {
    T Invoke(T _);
}

internal static partial T through<T>(transformer<T> t, T v) { return t.Invoke(v); }

internal static transformer<T> wrapped<T>(Func<T, T> f) { return new Pipeᴠtransformer<T>((f is {} fnᴛ1 ? new Pipe<T>(fnᴛ1) : null)); }

partial struct holder<T> {
    /*embed*/ public Pipe<T> Pipe;
}

partial struct deep {
    /*embed*/ internal @base @base;
}

partial struct @base {
}

internal static @string Invoke(this @base _, @string s) { return "base "u8 + s; }
internal static @string Clone(this @base _) { return "base clone"; }

partial struct nearer {
    /*embed*/ public Handler Handler;
    /*embed*/ internal deep deep;
}

partial struct boxed {
    /*embed*/ public ж<Handler> Handler;
}

partial struct mixed {
    /*embed*/ public ж<Handler> Handler;
    /*embed*/ internal deep deep;
}

partial struct foreign {
    /*embed*/ public DelegateNames.lib_package.Middle Middle;
}

partial struct renamed /*Middle*/;

// Go method set entry for 'renamed.Invoke()', which Middle promotes from an embedded field; renamed is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string ΔInvoke(this renamed recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<renamed, Middle>(ref recvᴛ).Handler.ΔInvoke(s);

internal delegate @string again(@string _);

internal static partial @string ΔClone(this again a) { return "again "u8 + a("x"); }

partial struct same {
    internal nint n;
}

internal static @string ΔReferenceEquals(this same s, any a, any b) { return fmt.Sprint(s.n, AreEqual(a, b)); }

partial struct value {
    internal Handler run;
    internal slice<Handler> runs;
    internal map<@string, Handler> by;
}

internal partial interface more_type /*dyn*/ {
    @string Clone();
}

internal static partial void more(Handler hʗp) {
    ref var h = ref heap(hʗp, out var Ꮡh);

    var inc = new Pipe<nint>([GoFunc("more.func1")] (nint nΔ1) => nΔ1 + 1);
    fmt.Println(inc.ΔInvoke(1), inc(1), inc.ΔCombine(inc));
    
    var incʗ1 = inc;
    var pf = [GoWrapper("Pipe[...].Invoke-fm", TypeArguments = "int")] (nint p1) => incʗ1.ΔInvoke(p1);
    fmt.Println(pf(7), ((Func<Pipe<nint>, nint, nint>)(main_package.ΔInvoke))(inc, 8));

    fmt.Println(through<nint>(new Pipeᴠtransformer<nint>(inc), 6), new holder<nint>(inc).ΔInvoke(7), wrapped<@string>([GoFunc("more.func2")] @string (@string s) => s + "."u8).Invoke((@string)"q"));
    transformer<nint> ti = new Pipeᴠtransformer<nint>(inc);
    var (_, isPipe) = ti._ᶠ<Pipe<nint>>(ᐧ);
    fmt.Println(ti.Invoke(8), isPipe);

    var n = new nearer(Handler: h);
    fmt.Println(n.ΔInvoke("r"), n.deep.Invoke("s"), n.Clone());
    Invoker i = n;
    fmt.Println(i.Invoke("t"));
    any x = n;
    fmt.Println(x._<Invoker>().Invoke("u"));
    i = n.deep;
    fmt.Println(i.Invoke("v"));

    ref var b = ref heap<boxed>(new boxed(Ꮡh), out var Ꮡb);
    fmt.Println(b.ΔInvoke("w"), b.Handler.ΔInvoke("x"));
    i = b;
    fmt.Println(i.Invoke("y"));

    i = new boxedжInvoker(Ꮡb);
    fmt.Println(i.Invoke("I"));
    i = new HandlerжInvoker(Ꮡh);
    fmt.Println(i.Invoke("J"));
    ref var mx = ref heap<mixed>(new mixed(Handler: Ꮡh), out var Ꮡmx);
    i = mx;
    fmt.Println(i.Invoke("K"), mx.Clone());
    i = new mixedжInvoker(Ꮡmx);
    fmt.Println(i.Invoke("L"));

    ref var lh = ref heap<lib.Handler>(new lib.Handler([GoFunc("more.func3")] (@string s) => s + "?"u8), out var Ꮡlh);
    i = new lib_MiddleᴠInvoker(new lib.Middle(Handler: lh));
    fmt.Println(i.Invoke("M"));
    i = new lib_MiddleжInvoker(Ꮡ(new lib.Middle(Handler: lh)));
    fmt.Println(i.Invoke("N"));
    i = new lib_BoxedᴠInvoker(new lib.Boxed(Handler: Ꮡlh));
    fmt.Println(i.Invoke("O"));
    i = new lib_BoxedжInvoker(Ꮡ(new lib.Boxed(Handler: Ꮡlh)));
    fmt.Println(i.Invoke("P"));
    i = new lib_HandlerжInvoker(Ꮡlh);
    fmt.Println(i.Invoke("Q"));
    i = new foreign(new lib.Middle(Handler: lh));
    fmt.Println(i.Invoke("R"));

    var r = new renamed(new Middle(Handler: h));
    fmt.Println(r.ΔInvoke("z"));
    i = r;
    fmt.Println(i.Invoke("A"));

    fmt.Println((h is {} fnᴛ1 ? new again(fnᴛ1) : null).ΔClone());
    fmt.Println(new same(1).ΔReferenceEquals((nint)2, (nint)2));

    var v = new value(run: h, runs: [h], by: new map<@string, Handler>{["k"] = h});
    fmt.Println(v.run.ΔInvoke("B"), v.runs[0].ΔInvoke("C"), v.by["k"].ΔInvoke("D"));
    fmt.Println(new Handler([GoFunc("more.func4")] (@string s) => "lit "u8 + s).ΔInvoke("E"));

    x = (h).OrTypedNilFunc();
    var (inv, ok) = x._<Invoker>(ᐧ); if (ok) {
        fmt.Println(inv.Invoke("F"));
    }
    switch (x.type()) {
    case {} ΔtΔ1 when ΔtΔ1._ᶠ<Handler>(out var tΔ1): {
        fmt.Println(tΔ1.ΔInvoke("G"));
        break;
    }}
    var (_, isClone) = x._<more_type>(ᐧ);
    fmt.Println(isClone);

    var t = reflect.TypeOf((h).OrTypedNilFunc());
    fmt.Println(t.NumMethod(), t.Method(0).Name);
    var @out = reflect.ValueOf((h).OrTypedNilFunc()).MethodByName("Invoke").Call(slice<reflect.Value>([reflect.ValueOf("H")]));
    fmt.Println(@out[0]);
    var bt = reflect.TypeOf((default(bits)!).OrTypedNilFunc());
    foreach (var k in range(bt.NumMethod())) {
        fmt.Print(bt.Method(k).Name, " ");
    }
    fmt.Println();

    var a = new lib.Action(Name: "named");
    fmt.Println(a.Name);
}

} // end main_package
