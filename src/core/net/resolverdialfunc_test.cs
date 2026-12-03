// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
// Test that Resolver.Dial can be a func returning an in-memory net.Conn
// speaking DNS.
namespace go;

using bytes = bytes_package;
using context = context_package;
using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using slices = slices_package;
using testing = testing_package;
using time = time_package;
using dnsmessage = vendor.golang.org.x.net.dns.dnsmessage_package;
using static go.net_package;
using vendor.golang.org.x.net.dns;

partial class net_internal_test_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string fooBarˢ => ref fooBarˢᵇ;
private static readonly @string fooBarˢᵇ = "foo.bar."u8;
internal static ref readonly @string barBazˢ => ref barBazˢᵇ;
private static readonly @string barBazˢᵇ = "bar.baz."u8;
internal static ref readonly @string lookupIPˢ => ref lookupIPˢᵇ;
private static readonly @string lookupIPˢᵇ = "LookupIP"u8;
internal static ref readonly @string lookupSRVˢ => ref lookupSRVˢᵇ;
private static readonly @string lookupSRVˢᵇ = "LookupSRV"u8;
internal static ref readonly @string someServiceˢ => ref someServiceˢᵇ;
private static readonly @string someServiceˢᵇ = "some-service"u8;

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string fakeDomainᶜ => ref fakeDomainᶜᵇ;
private static readonly @string fakeDomainᶜᵇ = "something-that-is-a-not-a-real-domain.fake-tld."u8;

public static void TestResolverDialFunc(ж<testing.T> t) {
    var r = Ꮡ(new Resolver(
        PreferGo: true,
        Dial: newResolverDialFunc(Ꮡ(new resolverDialHandler(
            StartDial: [GoFunc("TestResolverDialFunc.func1")] (@string network, @string address) => {
                t.Logf("StartDial(%q, %q) ...", network, address);
                return default;
            },
            Question: [GoFunc("TestResolverDialFunc.func2")] (dnsmessage.Header h, dnsmessage.Question q) => {
                q = q.ΔClone();
                var evalᴛ1 = q.Name.String();
                t.Logf("Header: %+v for %q (type=%v, class=%v)", h,
                    evalᴛ1, q.Type, q.Class);
            },
            // TODO: add test without HandleA* hooks specified at all, that Go
            // doesn't issue retries; map to something terminal.
            HandleA: [GoFunc("TestResolverDialFunc.func3")] (AWriter w, @string name) => {
                w.AddIP(array<byte>([1, 2, 3, 4]));
                w.AddIP(array<byte>([5, 6, 7, 8]));
                return default;
            },
            HandleAAAA: [GoFunc("TestResolverDialFunc.func4")] (AAAAWriter w, @string name) => {
                w.AddIP(new array<byte>(16){[1] = 1, [15] = 15});
                w.AddIP(new array<byte>(16){[2] = 2, [14] = 14});
                return default;
            },
            HandleSRV: [GoFunc("TestResolverDialFunc.func5")] (SRVWriter w, @string name) => {
                w.AddSRV(1, 2, 80, fooBarˢ);
                w.AddSRV(2, 3, 81, barBazˢ);
                return default;
            }
        )))
    ));
    var ctx = context.Background();
    @string fakeDomain = fakeDomainᶜ;

    var ctxʗ1 = ctx;
    var rʗ1 = r;
    t.Run(lookupIPˢ, [GoFunc("TestResolverDialFunc.func6")] (ж<testing.T> tΔ1) => {
        var (ips, err) = rʗ1.LookupIP(ctxʗ1, "ip", fakeDomain);
        if (err != nil) {
            tΔ1.Fatal(err);
        }
        var (got, want) = (sortedIPStrings(ips), slice<@string>(["0:200::e00", "1.2.3.4", "1::f", "5.6.7.8"])); if (!slices.Equal<slice<@string>, @string>(got, want)) {
            tΔ1.Errorf("LookupIP wrong.\n got: %q\nwant: %q\n", got, want);
        }
    });

    var ctxʗ2 = ctx;
    var rʗ2 = r;
    t.Run(lookupSRVˢ, [GoFunc("TestResolverDialFunc.func7")] (ж<testing.T> tΔ2) => {
        var (_, got, err) = rʗ2.LookupSRV(ctxʗ2, someServiceˢ, tcpˢ, fakeDomain);
        if (err != nil) {
            tΔ2.Fatal(err);
        }
        var want = slice<ж<global::go.net_package.SRV>>([
            Ꮡ(new global::go.net_package.SRV(
                Target: "foo.bar.",
                Port: 80,
                Priority: 1,
                Weight: 2)),
            Ꮡ(new global::go.net_package.SRV(
                Target: "bar.baz.",
                Port: 81,
                Priority: 2,
                Weight: 3))
        ]);
        if (!reflect.DeepEqual(got, want)) {
            tΔ2.Errorf("wrong result. got:");
            foreach (var (_, rΔ1) in range(got)) {
                tΔ2.Logf("  - %+v", rΔ1.OrTypedNil());
            }
        }
    });
}

internal static slice<@string> sortedIPStrings(slice<global::go.net_package.IP> ips) {
    var ret = new slice<@string>(len(ips));
    foreach (var (i, ip) in range(ips)) {
        ret[i] = ip.String();
    }
    slices.Sort<slice<@string>, @string>(ret);
    return ret;
}

internal static Func<context.Context, @string, @string, (global::go.net_package.Conn, error)> newResolverDialFunc(ж<resolverDialHandler> h) {
    return [GoFunc("newResolverDialFunc.func1")] (context.Context ctx, @string network, @string address) => {
        var a = Ꮡ(new resolverFuncConn(
            h: h,
            network: network,
            address: address,
            ttl: 10 // 10 second default if unset
        ));
        if (h.Value.StartDial != nil) {
            var err = h.Value.StartDial(network, address); if (err != nil) {
                return (default, err);
            }
        }
        return (new net_internal_test_package.resolverFuncConnжConn(a), default);
    };
}

internal partial struct resolverDialHandler {
    // StartDial, if non-nil, is called when Go first calls Resolver.Dial.
    // Any error returned aborts the dial and is returned unwrapped.
    public Func<@string, @string, error> StartDial;
    public Action<dnsmessage.Header, dnsmessage.Question> Question;
    // err may be ErrNotExist or ErrRefused; others map to SERVFAIL (RCode2).
    // A nil error means success.
    public Func<AWriter, @string, error> HandleA;
    public Func<AAAAWriter, @string, error> HandleAAAA;
    public Func<SRVWriter, @string, error> HandleSRV;
}

public partial struct ResponseWriter {
    internal ж<resolverFuncConn> a;
}

internal static dnsmessage.ResourceHeader header⁔(/*this*/ ResponseWriter w) {
    var q = w.a.q.ΔClone();
    return new dnsmessage.ResourceHeader(
        Name: q.Name.ΔClone(),
        Type: q.Type,
        Class: q.Class,
        TTL: w.a.ttl
    );
}

// SetTTL sets the TTL for subsequent written resources.
// Once a resource has been written, SetTTL calls are no-ops.
// That is, it can only be called at most once, before anything
// else is written.
internal static void SetTTL⁔(/*this*/ ResponseWriter w, uint32 seconds) {
    // ... intention is last one wins and mutates all previously
    // written records too, but that's a little annoying.
    // But it's also annoying if the requirement is it needs to be set
    // last.
    // And it's also annoying if it's possible for users to set
    // different TTLs per Answer.
    if (w.a.wrote) {
        return;
    }
    w.a.ttl = seconds;
}

public partial struct AWriter {
    /*embed*/ public ResponseWriter ResponseWriter;
}

internal static void AddIP⁔(/*this*/ AWriter w, /*[4]*/ array<byte> v4) {
    v4 = v4.Clone();

    w.a.wrote = true;
    var evalᴛ1 = w.header();
    var err = w.a.builder.AResource(evalᴛ1, new dnsmessage.AResource(A: v4.Clone()));
    if (err != nil) {
        throw panic(err);
    }
}

public partial struct AAAAWriter {
    /*embed*/ public ResponseWriter ResponseWriter;
}

internal static void AddIP⁔(/*this*/ AAAAWriter w, /*[16]*/ array<byte> v6) {
    v6 = v6.Clone();

    w.a.wrote = true;
    var evalᴛ1 = w.header();
    var err = w.a.builder.AAAAResource(evalᴛ1, new dnsmessage.AAAAResource(AAAA: v6.Clone()));
    if (err != nil) {
        throw panic(err);
    }
}

public partial struct SRVWriter {
    /*embed*/ public ResponseWriter ResponseWriter;
}

// AddSRV adds a SRV record. The target name must end in a period and
// be 63 bytes or fewer.
internal static error AddSRV⁔(/*this*/ SRVWriter w, uint16 priority, uint16 weight, uint16 port, @string target) {
    var (targetName, err) = dnsmessage.NewName(target);
    if (err != nil) {
        return err;
    }
    w.a.wrote = true;
    var evalᴛ1 = w.header();
    err = w.a.builder.SRVResource(evalᴛ1, new dnsmessage.SRVResource(
        Priority: priority,
        Weight: weight,
        Port: port,
        Target: targetName.ΔClone()
    ));
    if (err != nil) {
        throw panic(err); // internal fault, not user
    }
    return default;
}

public static error ErrNotExist = errors.New("name does not exist"); // maps to RCode3, NXDOMAIN
public static error ErrRefused = errors.New("refused");              // maps to RCode5, REFUSED

internal partial struct resolverFuncConn {
    internal ж<resolverDialHandler> h;
    internal @string network;
    internal @string address;
    internal ж<dnsmessage.Builder> builder;
    internal dnsmessage.Question q;
    internal uint32 ttl;
    internal bool wrote;
    internal bytes.Buffer rbuf;
}

internal static error Close⁔(/*this*/ ref resolverFuncConn _) { return default; }
internal static global::go.net_package.Addr LocalAddr⁔(/*this*/ ref resolverFuncConn _) { return new someaddr(); }
internal static global::go.net_package.Addr RemoteAddr⁔(/*this*/ ref resolverFuncConn _) { return new someaddr(); }
internal static error SetDeadline⁔(/*this*/ ref resolverFuncConn _, time.Time t) { return default; }
internal static error SetReadDeadline⁔(/*this*/ ref resolverFuncConn _, time.Time t) { return default; }
internal static error SetWriteDeadline⁔(/*this*/ ref resolverFuncConn _, time.Time t) { return default; }

internal static (nint n, error err) Read⁔(/*this*/ ref resolverFuncConn a, slice<byte> p) {
    return a.rbuf.Read(p);
}

internal static (nint n, error err) Write⁔(/*this*/ ж<resolverFuncConn> Ꮡa, slice<byte> packet) {
    nint n = default;
    error err = default;
    ref var a = ref Ꮡa.DerefOrNull();

    if (len(packet) < 2) {
        return (0, fmt.Errorf("short write of %d bytes; want 2+"u8, len(packet)));
    }
    nint reqLen = (nint)packet[0] << 8 | (nint)packet[1];
    var req = packet[2..];
    if (len(req) != reqLen) {
        return (0, fmt.Errorf("packet declared length %d doesn't match body length %d"u8, reqLen, len(req)));
    }

    dnsmessage.Parser parser = default;
    (var h, err) = parser.Start(req);
    if (err != nil) {
        // TODO: hook
        return (0, err);
    }
    (var q, err) = parser.Question();
    var hadQ = (err == nil);
    if (err == nil && a.h.Question != nil) {
        a.h.Question(h, q);
    }
    if (err != nil && !AreEqual(err, dnsmessage.ErrSectionDone)) {
        return (0, err);
    }

    var resh = h;
    resh.Response = true;
    resh.Authoritative = true;
    if (hadQ) {
        resh.RCode = dnsmessage.RCodeSuccess;
    } else {
        resh.RCode = dnsmessage.RCodeNotImplemented;
    }
    a.rbuf.Grow(514);
    a.rbuf.WriteByte((byte)'X'); // reserved header for beu16 length
    a.rbuf.WriteByte((byte)'Y'); // reserved header for beu16 length
    ref var builder = ref heap<dnsmessage.Builder>(dnsmessage.NewBuilder(a.rbuf.Bytes(), resh), out var Ꮡbuilder);
    a.builder = Ꮡbuilder;
    if (hadQ) {
        a.q.AssignFrom(q);
        a.builder.StartQuestions();
        var errΔ1 = a.builder.Question(q);
        if (errΔ1 != nil) {
            return (0, fmt.Errorf("Question: %w"u8, errΔ1));
        }
        a.builder.StartAnswers();
        switch (q.Type) {
        case var ᴛ when ᴛ == dnsmessage.TypeA: {
            if (a.h.HandleA != nil) {
                var evalᴛ1 = q.Name.String();
                resh.RCode = mapRCode(a.h.HandleA(new AWriter(new ResponseWriter(Ꮡa)), evalᴛ1));
            }
            break;
        }
        case var ᴛ when ᴛ == dnsmessage.TypeAAAA: {
            if (a.h.HandleAAAA != nil) {
                var evalᴛ2 = q.Name.String();
                resh.RCode = mapRCode(a.h.HandleAAAA(new AAAAWriter(new ResponseWriter(Ꮡa)), evalᴛ2));
            }
            break;
        }
        case var ᴛ when ᴛ == dnsmessage.TypeSRV: {
            if (a.h.HandleSRV != nil) {
                var evalᴛ3 = q.Name.String();
                resh.RCode = mapRCode(a.h.HandleSRV(new SRVWriter(new ResponseWriter(Ꮡa)), evalᴛ3));
            }
            break;
        }}
    }
    (var tcpRes, err) = builder.Finish();
    if (err != nil) {
        return (0, fmt.Errorf("Finish: %w"u8, err));
    }

    n = len(tcpRes) - 2;
    tcpRes[0] = (byte)(n >> 8);
    tcpRes[1] = (byte)n;
    a.rbuf.Write(tcpRes[2..]);

    return (len(packet), default);
}

internal partial struct someaddr {
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string unusedˢ => ref unusedˢᵇ;
private static readonly @string unusedˢᵇ = "unused"u8;

internal static @string Network⁔(/*this*/ someaddr _) { return unusedˢ; }
// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string unusedSomeaddrˢ => ref unusedSomeaddrˢᵇ;
private static readonly @string unusedSomeaddrˢᵇ = "unused-someaddr"u8;

internal static @string String⁔(/*this*/ someaddr _) { return unusedSomeaddrˢ; }

internal static dnsmessage.RCode mapRCode(error err) {
    switch (err) {
    case var ᴛ when AreEqual(ᴛ, default): {
        return dnsmessage.RCodeSuccess;
    }
    case var ᴛ when AreEqual(ᴛ, ErrNotExist): {
        return dnsmessage.RCodeNameError;
    }
    case var ᴛ when AreEqual(ᴛ, ErrRefused): {
        return dnsmessage.RCodeRefused;
    }
    default: {
        return dnsmessage.RCodeServerFailure;
    }}
}

} // end net_internal_test_package
