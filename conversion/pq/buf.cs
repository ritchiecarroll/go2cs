namespace go.github.com.lib;

using bytes = bytes_package;
using binary = encoding.binary_package;
using errors = errors_package;
using fmt = fmt_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using oid = go.github.com.lib.pq.oid_package;
using encoding;
using go.github.com.lib.pq;
using go.github.com.lib.pq.@internal;

partial class pq_package {

partial struct readBuf /*[]byte*/;

internal static nint /*n*/ int32⁔(/*this*/ ref readBuf b) {
    nint n = default;

    n = (nint)(int32)binary.BigEndian.Uint32(b);
    b = (b)[4..];
    return n;
}

internal static oid.Oid /*n*/ oid⁔(/*this*/ ref readBuf b) {
    oid.Oid n = default;

    n = (oid.Oid)binary.BigEndian.Uint32(b);
    b = (b)[4..];
    return n;
}

internal static nint /*n*/ int16⁔(/*this*/ ref readBuf b) {
    nint n = default;

    n = (nint)binary.BigEndian.Uint16(b);
    b = (b)[2..];
    return n;
}

internal static @string string⁔(/*this*/ ref readBuf b) {
    nint i = bytes.IndexByte(b, 0);
    if (i < 0) {
        throw panic(errors.New("pq: invalid message format; expected string terminator"));
    }
    var s = (b).slice(0, i);
    b = (b).slice(i + 1);
    return (@string)(slice<byte>)s;
}

internal static slice<byte> /*v*/ next⁔(/*this*/ ref readBuf b, nint n) {
    slice<byte> v = default;

    v = (b).slice(0, n);
    b = (b).slice(n);
    return v;
}

internal static byte byte⁔(/*this*/ ref readBuf b) {
    return b.next(1)[0];
}

partial struct writeBuf {
    internal slice<byte> buf;
    internal nint pos;
}

internal static void int32⁔(/*this*/ ref writeBuf b, nint n) {
    var x = new slice<byte>(4);
    binary.BigEndian.PutUint32(x, (uint32)n);
    b.buf = appendꓸꓸꓸ(b.buf, x);
}

internal static void int16⁔(/*this*/ ref writeBuf b, nint n) {
    var x = new slice<byte>(2);
    binary.BigEndian.PutUint16(x, (uint16)n);
    b.buf = appendꓸꓸꓸ(b.buf, x);
}

internal static void string⁔(/*this*/ ref writeBuf b, @string s) {
    b.buf = append(append(b.buf, s.ꓸꓸꓸ), (byte)'\u0000');
}

internal static void byte⁔(/*this*/ ref writeBuf b, proto.RequestCode c) {
    b.buf = append(b.buf, (byte)c);
}

internal static void bytes⁔(/*this*/ ref writeBuf b, slice<byte> v) {
    b.buf = appendꓸꓸꓸ(b.buf, v);
}

internal static slice<byte> wrap⁔(/*this*/ ref writeBuf b) {
    var p = b.buf.slice(b.pos);
    if (len(p) > proto.MaxUint32) {
        throw panic(fmt.Errorf("pq: message too large (%d > math.MaxUint32)"u8, len(p)));
    }
    binary.BigEndian.PutUint32(p, (uint32)len(p));
    return b.buf;
}

internal static void next⁔(/*this*/ ref writeBuf b, proto.RequestCode c) {
    var p = b.buf.slice(b.pos);
    if (len(p) > proto.MaxUint32) {
        throw panic(fmt.Errorf("pq: message too large (%d > math.MaxUint32)"u8, len(p)));
    }
    binary.BigEndian.PutUint32(p, (uint32)len(p));
    b.pos = len(b.buf) + 1;
    b.buf = append(b.buf, (byte)c, (byte)0, (byte)0, (byte)0, (byte)0);
}

} // end pq_package
