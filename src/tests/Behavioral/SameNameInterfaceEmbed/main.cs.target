global using wireConn = go.SameNameInterfaceEmbed.wire_package.Conn;

namespace go;

using context = context_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;
using shapes = SameNameInterfaceEmbed.shapes_package;
using wire = SameNameInterfaceEmbed.wire_package;
using SameNameInterfaceEmbed;
using time = time_package;

partial class main_package {

partial struct Conn {
    /*embed*/ public SameNameInterfaceEmbed.shapes_package.Conn ΔConn;
    internal @string label;
}

public static partial @string RemoteAddr(this Conn c) { return c.label + "@"u8 + c.ΔConn.RemoteAddr(); }

partial struct Writer {
    /*embed*/ public io_package.Writer ΔWriter;
}

partial struct ctxKey /*@string*/;

internal static readonly ctxKey tagKey = "tag"u8;

partial struct Context {
    /*embed*/ public context_package.Context ΔContext;
    internal @string tag;
}

public static partial any Value(this Context c, any key) {
    if (AreEqual(key, tagKey)) {
        return c.tag;
    }

    return c.ΔContext.Value(key);
}

partial struct Builder {
    /*embed*/ public strings_package.Builder ΔBuilder;
}

partial struct Reader {
    /*embed*/ public ж<strings_package.Reader> ΔReader;
}

partial struct bothConn {
    /*embed*/ public SameNameInterfaceEmbed.shapes_package.Conn Conn;
    /*embed*/ internal wireConn wireConn;
}

internal static shapes.Conn wrapBoth(wire.Conn raw, shapes.Conn c) {
    return new bothConnжConn(Ꮡ(new bothConn(Conn: c, wireConn: raw)));
}

internal static partial void useConn(@string name, shapes.Conn c) {
    var (n, err) = c.Write(slice<byte>("ping"u8));
    fmt.Println(name, "write", n, err);

    var buf = new slice<byte>(8);
    (n, err) = c.Read(buf);
    fmt.Println(name, "read", (@string)(buf.slice(0, n)), err);

    fmt.Println(name, c.LocalAddr(), c.RemoteAddr());

    var first = c.Close();
    fmt.Println(name, "close", first, c.Close());
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string missingˢ = "missing"u8;

internal static partial void main() {
    useConn("value", new Conn(ΔConn: new shapes.PipeжConn(shapes.NewPipe("v")), label: "val"));

    var pc = Ꮡ(new Conn(ΔConn: new shapes.PipeжConn(shapes.NewPipe("p")), label: "ptr"));
    useConn("pointer", new ConnжConn(pc));
    fmt.Println(pc.ΔConn.RemoteAddr(), (~pc).ΔConn.LocalAddr(), pc.RemoteAddr());

    ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);
    ref var w = ref heap<Writer>(new Writer(ΔWriter: new strings_BuilderжWriter(Ꮡsb)), out var Ꮡw);
    fmt.Fprintf(w, "value %d;"u8, (nint)1);
    Δio.WriteString(new WriterжWriter(Ꮡw), "pointer;");
    var (n, err) = w.ΔWriter.Write(slice<byte>("direct"u8));
    fmt.Println(sb.String(), n, err);

    var @base = new Context(ΔContext: context.Background(), tag: "t1");
    var derived = context.WithValue(@base, (ctxKey)(@string)"k", "v");
    fmt.Println(derived.Value(tagKey), derived.Value((ctxKey)(@string)"k"), derived.Value((ctxKey)(@string)missingˢ));

    var (_, has) = @base.ΔContext.Deadline();
    fmt.Println("deadline", has, @base.ΔContext.Done() == nil, @base.ΔContext.Err());

    context.Context pctx = new ContextжContext(Ꮡ(new Context(ΔContext: context.Background(), tag: "t2")));
    var (cctx, cancel) = context.WithCancel(pctx);
    fmt.Println(cctx.Value(tagKey), cctx.Err());
    cancel();
    ᐸꟷ(cctx.Done());
    fmt.Println(cctx.Err(), pctx.Err());

    var both = wrapBoth((wire.Fixed)7, new shapes.PipeжConn(shapes.NewPipe("both")));
    useConn("both", both);
    var (raw, isWire) = both._<wire.Conn>(ᐧ);
    fmt.Println("wire", isWire, raw.Handle());

    ref var b = ref heap(new Builder(), out var Ꮡb);
    Ꮡb.of(Builder.ᏑΔBuilder).WriteString("built");
    fmt.Fprintf(new BuilderжWriter(Ꮡb), "+%d"u8, (nint)2);
    fmt.Println(Ꮡb.of(Builder.ᏑΔBuilder).String(), Ꮡb.of(Builder.ᏑΔBuilder).Len());

    var r = new Reader(strings.NewReader("read-all"));
    (var all, err) = Δio.ReadAll(r);
    var evalᴛ1 = r.ΔReader.Len();
    fmt.Println((@string)all, err, evalᴛ1);
}

} // end main_package
