namespace go;

using fmt = fmt_package;
using fnlib = EmbeddedFuncTypePromotion.fnlib_package;
using EmbeddedFuncTypePromotion;

partial class main_package {

public delegate @string DecoderFunc(nint n);

public static partial @string Decode(this DecoderFunc fn, nint n) { return "decode:"u8 + fn(n); }

public static @string Name(this DecoderFunc fn) { return "decoderfunc"; }

public static void Reset(this ж<DecoderFunc> Ꮡfn) {
    ref var fn = ref Ꮡfn.DerefOrNull();

    fn = default;
}

partial interface Decoder {
    @string Decode(nint n);
}

partial struct typeDecoder {
    /*embed*/ public DecoderFunc DecoderFunc;
    internal @string name;
}

internal delegate @string cmdable(@string cmd);

internal static partial @string Ping(this cmdable c) { return c("ping"); }

internal static partial @string Get(this cmdable c, @string key) { return c("get "u8 + key); }

partial struct Client {
    /*embed*/ internal cmdable cmdable;
    internal @string addr;
}

public static ж<Client> NewClient(@string addr) {
    var c = Ꮡ(new Client(addr: addr));
    var cʗ1 = c;
        c.cmdable = [GoWrapper("(*Client).process-fm")] (@string p1) => cʗ1.process(p1);
    return c;
}

internal static @string process(this ref Client c, @string cmd) { return c.addr + " <- "u8 + cmd; }

partial interface Pinger {
    @string Ping();
}

partial struct baseClient {
    internal @string addr;
}

internal static @string Process(this ref baseClient c, @string cmd) { return c.addr + " <= "u8 + cmd; }

partial struct hooks {
    internal nint n;
}

internal static nint Hooks(this hooks h) { return h.n; }

partial struct redisClient {
    /*embed*/ internal ж<baseClient> baseClient;
    /*embed*/ internal cmdable cmdable;
    /*embed*/ internal hooks hooks;
}

partial interface pingProcessor {
    @string Ping();
    @string Process(@string cmd);
}

partial struct server {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Handler Handler;
    internal nint id;
}

internal partial interface main_type /*dyn*/ {
    nint Twice(nint x);
}

internal partial interface main_typeᴛ1 /*dyn*/ {
    @string Name();
}

internal partial interface main_typeᴛ2 /*dyn*/ {
    @string Get(@string key);
}

internal static partial void main() {
    ref var d = ref heap<typeDecoder>(new typeDecoder(DecoderFunc: [GoFunc("main.func1")] (nint n) => fmt.Sprint(n * 2), name: "t"), out var Ꮡd);
    fmt.Println(d.Decode(3), d.Name(), d.name);

    Decoder dec = d;
    fmt.Println(dec.Decode(4));

    var pd = Ꮡd;
    fmt.Println(pd.Decode(5), pd.DecoderFunc(6));

    pd.of(typeDecoder.ᏑDecoderFunc).Reset();
    fmt.Println(pd.DecoderFunc == nil, d.DecoderFunc == nil);

    typeDecoder z = new(nil);
    var o = new typeDecoder(name: "o");
    fmt.Println(z.DecoderFunc == nil, z.name == ""u8, o.DecoderFunc == nil, o.name);

    var c = NewClient("h:1");
    fmt.Println(c.Ping(), "|", c.Get("k"));

    Pinger p = new ClientжPinger(c);
    fmt.Println(p.Ping());

    var cv = c.Value;
    fmt.Println(cv.Get("v"));

    ref var s = ref heap<server>(new server(Handler: [GoFunc("main.func2")] (nint x) => x + 1, id: 1), out var Ꮡs);
    fmt.Println(s.Handler.Serve(2), s.Handler.Twice(3), s.id);

    var ps = Ꮡs;
    fmt.Println(ps.Value.Handler.Serve(4));

    fnlib.Server srv = s;
    fmt.Println(srv.Serve(5));

    fnlib.Server srvp = new serverжServer(ps);
    fmt.Println(srvp.Serve(6));

    any a = s;
    var (_, ok1) = a._<fnlib.Server>(ᐧ);
    var (t2, ok2) = a._<main_type>(ᐧ);
    fmt.Println(ok1, ok2, t2.Twice(1));

    any ad = d;
    var (_, ok3) = ad._<Decoder>(ᐧ);
    var (_, ok4) = ad._<main_typeᴛ1>(ᐧ);
    any ac = c.OrTypedNil();
    var (pg, ok5) = ac._<Pinger>(ᐧ);
    any acv = cv;
    var (g, ok6) = acv._<main_typeᴛ2>(ᐧ);
    fmt.Println(ok3, ok4, ok5, pg.Ping(), ok6, g.Get("w"));

    ref var rc = ref heap<redisClient>(new redisClient(baseClient: Ꮡ(new baseClient(addr: "r:1")), hooks: new hooks(n: 2)), out var Ꮡrc);
    var recvʗ1 = rc.baseClient;
    rc.cmdable = [GoWrapper("(*baseClient).Process-fm")] (@string p1) => recvʗ1.Process(p1);
    pingProcessor pp = rc;
    fmt.Println(pp.Ping(), "|", pp.Process("x"), rc.Hooks());
    pingProcessor ppp = new redisClientжpingProcessor(Ꮡrc);
    fmt.Println(ppp.Ping(), "|", ppp.Process("y"));

    generics();
    ties();
}

} // end main_package
