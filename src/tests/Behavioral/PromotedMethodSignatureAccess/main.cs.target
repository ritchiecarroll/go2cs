namespace go;

using fmt = fmt_package;

partial class main_package {

public partial interface reader {
    nint Len();
}

partial struct rd {
    internal nint n;
}

internal static nint Len(this rd r) { return r.n; }

partial interface handler {
    (reader, error) Handle(reader r);
}

partial struct hImpl {
}

internal static (reader, error) Handle(this hImpl _, reader r) { return (r, default); }

partial struct Conn {
    /*embed*/ internal handler handler;
    public nint N;
}

public partial struct token {
    internal @string s;
}

partial struct lexBase {
}

internal static token Next(this lexBase _) { return new token("next"); }
internal static token Prev(this ref lexBase _) { return new token("prev"); }

partial struct Lexer {
    /*embed*/ internal lexBase lexBase;
}

public partial struct cursor {
    internal nint i;
}

partial struct walker {
}

internal static cursor At(this ref walker _) { return new cursor(3); }

partial struct Walk {
    /*embed*/ internal ж<walker> walker;
}

public partial struct cell<T> {
    internal T v;
}

partial interface getter<T> {
    cell<T> Get();
}

partial struct intGetter {
}

internal static cell<nint> Get(this intGetter _) { return new cell<nint>(5); }

partial struct Box {
    /*embed*/ internal getter<nint> getter;
}

public partial struct mark {
    internal nint m;
}

partial interface marker {
    mark Mark();
}

partial struct mk {
}

internal static mark Mark(this mk _) { return new mark(9); }

partial struct inner {
    /*embed*/ internal marker marker;
}

partial struct Outer {
    /*embed*/ internal inner inner;
}

public partial struct secret {
    internal nint k;
}

partial interface sealer {
    secret seal();
}

partial struct sl {
}

internal static secret seal(this sl _) { return new secret(4); }

partial struct Sealed {
    /*embed*/ internal sealer sealer;
}

public partial struct stamp {
    internal nint t;
}

partial struct Clock {
}

internal static stamp Stamp⁔(/*this*/ Clock _) { return new stamp(1); }

partial struct Pair<T> {
    public T V;
}

public partial struct mile {
    internal nint d;
}

internal static Pair<mile> Pair⁔(/*this*/ Clock _) { return new Pair<mile>(new mile(6)); }

public partial struct tick {
    internal nint n;
}

internal static partial void On⁔(/*this*/ Clock _, Action<tick> f) { f(new tick(7)); }

internal static partial void main() {
    var c = new Conn(handler: new hImpl(), N: 1);
    var (r, err) = c.handler.Handle(new rd(2));
    fmt.Println("conn:", r.Len(), err);

    Lexer l = new(nil);
    fmt.Println("lexer:", l.Next().s, l.lexBase.Prev().s);

    var w = new Walk(Ꮡ(new walker()));
    fmt.Println("walk:", w.At().i);

    var b = new Box(new intGetter());
    fmt.Println("box:", b.getter.Get().v);

    var o = new Outer(new inner(new mk()));
    fmt.Println("outer:", o.Mark().m);

    var s = new Sealed(new sl());
    fmt.Println("sealed:", s.sealer.seal().k);

    fmt.Println("clock:", new Clock().Stamp().t, new Clock().Pair().V.d);
    new Clock().On([GoFunc("main.func1")] (tick t) => {
        fmt.Println("tick:", t.n);
    });
}

} // end main_package
