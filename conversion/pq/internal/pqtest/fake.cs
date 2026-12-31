namespace go.github.com.lib.pq.@internal;

using binary = encoding.binary_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using math = math_package;
using net = net_package;
using strconv = strconv_package;
using strings = strings_package;
using testing = testing_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using oid = go.github.com.lib.pq.oid_package;
using System.Runtime.CompilerServices;
using encoding;
using go.github.com.lib.pq;
using go.github.com.lib.pq.@internal;
using ꓸꓸꓸany = variadic<any>;

partial class pqtest_package {

partial struct Fake {
    internal net.Listener l;
    internal testing.TB t;
}

public static partial Fake NewFake(testing.TB t, Action<Fake, net.Conn> fun) {
    var (l, err) = net.Listen("tcp", "127.0.0.1:");
    if (err != nil) {
        t.Fatal(err);
    }

    var f = new Fake(l: l, t: t);
    f.accept(fun);
    return f;
}

internal static partial @string DSN⁔(/*this*/ Fake f) {
    var (h, p, err) = net.SplitHostPort(f.l.Addr().String());
    if (err != nil) {
        f.t.Fatal(err);
    }
    return "host="u8 + h + " port="u8 + p;
}

internal static partial @string Host⁔(/*this*/ Fake f) {
    var (h, _, err) = net.SplitHostPort(f.l.Addr().String());
    if (err != nil) {
        f.t.Fatal(err);
    }
    return h;
}

internal static partial @string Port⁔(/*this*/ Fake f) {
    var (_, p, err) = net.SplitHostPort(f.l.Addr().String());
    if (err != nil) {
        f.t.Fatal(err);
    }
    return p;
}

internal static partial void Close⁔(/*this*/ Fake f) {
    f.l.Close();
}

internal static partial void accept⁔(/*this*/ Fake f, Action<Fake, net.Conn> fun) {
    var fʗ1 = f;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Fake.accept.func1")] () => {
        for (;;) {
            var (cn, err) = fʗ1.l.Accept();
            if (err != nil) {
                if (!errors.Is(err, net.ErrClosed)) {
                    fʗ1.t.Errorf("accepting connection: %s", err);
                }
                return;
            }
            goǃ(fun, fʗ1, cn);
        }
    });
}

internal static void Startup⁔(/*this*/ Fake f, net.Conn cn, map<@string, @string> @params) {
    var (_, _, ok) = f.ReadStartup(cn); if (!ok) {
        return;
    }
    f.WriteMsg(cn, proto.AuthenticationRequest, "\x00\x00\x00\x00");
    if (len(@params) > 0) {
        f.WriteStartup(cn, @params);
    }
    f.WriteMsg(cn, proto.ReadyForQuery, "I");
}

internal static (float32, map<@string, @string>, bool) ReadStartup⁔(/*this*/ Fake f, net.Conn cn) {
    var (_, msg, ok) = f.read(cn, true);

    if (len(msg) == 4 && binary.BigEndian.Uint32(msg) == proto.NegotiateSSLCode) {
        f.WriteMsg(cn, proto.ErrorResponse, ((@string)(new byte[]{0x53, 0x46, 0x41, 0x54, 0x41, 0x4c, 0x00, 0x56, 0x46, 0x41, 0x54, 0x41, 0x4c, 0x00, 0x43, 0x32, 0x38, 0x30, 0x30, 0x30, 0x00})) + ((@string)(new byte[]{0x65, 0x6e, 0x63, 0x72, 0x79, 0x70, 0x74, 0x69, 0x6f, 0x6e, 0x20, 0x6e, 0x6f, 0x74, 0x20, 0x73, 0x75, 0x70, 0x70, 0x6f, 0x72, 0x74, 0x65, 0x64, 0x00, 0x46, 0x61, 0x75, 0x74, 0x68, 0x2e, 0x63, 0x00, 0x4c, 0x34, 0x36, 0x32, 0x00, 0x52, 0x43, 0x6c, 0x69, 0x65, 0x6e, 0x74, 0x41, 0x75, 0x74, 0x68, 0x65, 0x6e, 0x74, 0x69, 0x63, 0x61, 0x74, 0x69, 0x6f, 0x6e, 0x00, 0x00})));
        return (3.0F, default, false);
    }

    map<@string, @string> @params = new map<@string, @string>();
    slice<@string> m = strings.Split((@string)(msg.slice(4, len(msg) - 2)), "\x00");
    for (nint i = 0; i < len(m); i += 2) {
        @params[m[i]] = m[i + 1];
    }
    return ((float32)msg[1] + (float32)msg[3] / 10F, @params, ok);
}

internal static void WriteStartup⁔(/*this*/ Fake f, net.Conn cn, map<@string, @string> @params) {
    foreach (var (k, v) in @params) {
        f.WriteMsg(cn, proto.ParameterStatus, fmt.Sprintf("%s\x00%s\x00"u8, k, v));
    }
}

internal static partial (proto.RequestCode, slice<byte>, bool) ReadMsg⁔(/*this*/ Fake f, net.Conn cn) {
    return f.read(cn, false);
}

internal static partial (proto.RequestCode, slice<byte>, bool) read⁔(/*this*/ Fake f, net.Conn cn, bool startup) {
    nint sz = 5;
    if (startup) {
        sz = 4;
    }
    var typ = new slice<byte>(sz);
    var (_, err) = cn.Read(typ);
    if (err != nil) {
        if (errors.Is(err, io.EOF) || strings.Contains(err.Error(), "connection reset by peer")) {
            return (0, default, false);
        }
        f.t.Errorf("reading: %s", err);
        return (0, default, false);
    }

    proto.RequestCode code = ((proto.RequestCode)typ[0]);
    slice<byte> length = typ[1..];
    if (startup) {
        code = 0;
        length = typ;
    }

    var data = new slice<byte>((nint)binary.BigEndian.Uint32(length) - 4);
    (_, err) = cn.Read(data);
    if (err != nil) {
        f.t.Errorf("reading: %s", err);
        return (0, default, false);
    }
    return (code, data, true);
}

internal static partial void WriteMsg⁔(/*this*/ Fake f, net.Conn cn, proto.ResponseCode code, @string msg) {
    var l = slice<byte>([(byte)code, 0, 0, 0, 0]);
    binary.BigEndian.PutUint32(l[1..], (uint32)(len(msg) + 4));
    cn.Write(append(l, msg.ꓸꓸꓸ));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object valuesNot2ˢ = (@string)"values not % 2"u8;

internal static void SimpleQuery⁔(/*this*/ Fake f, net.Conn cn, @string tag, params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.sslice();
    var colsᴷ = new stackAppend<@string>();
    var valsᴷ = new stackAppend<any>();
    var bᴷ = new stackAppend<byte>();

    if (len(values) % 2 != 0) {
        f.t.Fatal(valuesNot2ˢ);
    }
    slice<@string> cols = new slice<@string>(0, len(values) / 2);
    slice<any> vals = new slice<any>(0, len(values) / 2);
    for (nint i = 0; i < len(values); i += 2) {
        var (s, ok) = values[i]._<@string>(ᐧ);
        if (!ok) {
            f.t.Fatalf("column name is not a string: %T %[1]v", values[i]);
        }
        (cols, vals) = (append(colsᴷ, cols, s), append(valsᴷ, vals, values[i + 1]));
    }

    var b = new slice<byte>(0, 64);
    b = binary.BigEndian.AppendUint16(b, (uint16)len(cols));
    foreach (var (i, c) in range(cols)) {
        nint l = math.MaxUint16;
        oid.Oid o = default;
        switch (vals[i].type()) {
        case bool v: {
            (l, o) = (1, oid.T_bool);
            break;
        }
        case nint v: {
            o = oid.T_int4;
            break;
        }
        case @string v: {
            (l, o) = (len(v), oid.T_text);
            break;
        }
        default: {
            var v = vals[i];
            f.t.Fatalf("value type not supported: %T %[1]v", c);
            return;
        }}

        b = append(b, c.ꓸꓸꓸ);
        b = append(bᴷ, b, (byte)0);
        b = append(b, (byte)0, (byte)0, (byte)0, (byte)0, (byte)0, (byte)0);
        b = binary.BigEndian.AppendUint32(b, (uint32)o);
        b = binary.BigEndian.AppendUint16(b, (uint16)l);
        b = append(b, (byte)0xff, (byte)0xff, (byte)0xff, (byte)0xff);
        b = append(b, (byte)0, (byte)0);
    }
    f.WriteMsg(cn, proto.RowDescription, (@string)b);

    b = b[..0];
    b = binary.BigEndian.AppendUint16(b, (uint16)len(cols));
    foreach (var (_, v) in range(vals)) {
        @string s = default;
        switch (v.type()) {
        case bool vv: {
            s = "f";
            if (vv) {
                s = "t";
            }
            break;
        }
        case nint vv: {
            s = strconv.Itoa(vv);
            break;
        }
        case @string vv: {
            s = vv;
            break;
        }}
        b = binary.BigEndian.AppendUint32(b, (uint32)len(s));
        b = append(b, s.ꓸꓸꓸ);
    }
    f.WriteMsg(cn, proto.DataRow, (@string)b);

    f.WriteMsg(cn, proto.CommandComplete, tag + "\x00"u8);
}

internal static void WriteBackendKeyData⁔(/*this*/ Fake f, net.Conn cn, nint pid, slice<byte> secretKey) {
    var b = new slice<byte>(4 + len(secretKey));
    binary.BigEndian.PutUint32(b[0..4], (uint32)pid);
    copy(b[4..], secretKey);
    f.WriteMsg(cn, proto.BackendKeyData, (@string)b);
}

internal static void WriteNegotiateProtocolVersion⁔(/*this*/ Fake f, net.Conn cn, nint newestMinor, slice<@string> options) {
    var bᴷ = new stackAppend<byte>();

    var b = new slice<byte>(8);
    binary.BigEndian.PutUint32(b[0..4], (uint32)newestMinor);
    binary.BigEndian.PutUint32(b[4..8], (uint32)len(options));
    foreach (var (_, o) in range(options)) {
        b = append(b, o.ꓸꓸꓸ);
        b = append(bᴷ, b, (byte)0);
    }
    f.WriteMsg(cn, proto.NegotiateProtocolVersion, (@string)b);
}

} // end pqtest_package
