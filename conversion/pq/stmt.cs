namespace go.github.com.lib;

using context = context_package;
using driver = database.sql.driver_package;
using fmt = fmt_package;
using os = os_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using oid = go.github.com.lib.pq.oid_package;
using database.sql;
using go.github.com.lib.pq;
using go.github.com.lib.pq.@internal;
using io = io_package;

partial class pq_package {

partial struct stmt {
    internal ж<conn> cn;
    internal @string name;
    /*embed*/ internal rowsHeader rowsHeader;
    internal slice<byte> colFmtData;
    internal slice<oid.Oid> paramTyps;
    internal bool closed;
}

internal static error Close⁔(/*this*/ ref stmt st) {
    if (st.closed) {
        return default;
    }
    var errΔ1 = st.cn.Ꮡerr.get(); if (errΔ1 != nil) {
        return errΔ1;
    }

    var w = st.cn.writeBuf(proto.Close);
    w.@byte(proto.Sync);
    w.@string(st.name);
    var err = st.cn.send(w);
    if (err != nil) {
        return st.cn.handleError(err);
    }
    var evalᴛ1 = st.cn.writeBuf(proto.Sync);
    err = st.cn.send(evalᴛ1);
    if (err != nil) {
        return st.cn.handleError(err);
    }

    (var t, _, err) = st.cn.recv1();
    if (err != nil) {
        return st.cn.handleError(err);
    }
    if (t != proto.CloseComplete) {
        st.cn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("pq: unexpected close response: %q"u8, t);
    }
    st.closed = true;

    (t, var r, err) = st.cn.recv1();
    if (err != nil) {
        return st.cn.handleError(err);
    }
    if (t != proto.ReadyForQuery) {
        st.cn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("pq: expected ready for query, but got: %q"u8, t);
    }
    st.cn.processReadyForQuery(r);

    return default;
}

internal static (driver.Rows r, error err) Query⁔(/*this*/ ж<stmt> Ꮡst, slice<driverꓸValue> v) {
    var (ᴛ1, ᴛ2) = Ꮡst.query(toNamedValue(v));
    return (new rowsжRows(ᴛ1), ᴛ2);
}

internal static (ж<rows>, error) query⁔(/*this*/ ж<stmt> Ꮡst, slice<driver.NamedValue> v) {
    ref var st = ref Ꮡst.DerefOrNull();

    var errΔ1 = st.cn.Ꮡerr.get(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    var err = Ꮡst.exec(v);
    if (err != nil) {
        return (default, st.cn.handleError(err));
    }
    return (Ꮡ(new rows(
        cn: st.cn,
        rowsHeader: st.rowsHeader
    )), default);
}

internal static (driver.Result, error) Exec⁔(/*this*/ ж<stmt> Ꮡst, slice<driverꓸValue> v) {
    return Ꮡst.ExecContext(context.Background(), toNamedValue(v));
}

internal static error exec⁔(/*this*/ ж<stmt> Ꮡst, slice<driver.NamedValue> v) { GoFrame ᒐ = default; try {
    ref var st = ref Ꮡst.DerefOrNull();

    if (debugProto) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "         START stmt.exec\n"u8);
        defer(ᴛ1 => fmt.Fprintf(ᴛ1, "         END stmt.exec\n"u8), new os.FileжWriter(os.Stderr), ref ᒐ);
    }
    if (len(v) >= 65536) {
        return fmt.Errorf("pq: got %d parameters but PostgreSQL only supports 65535 parameters"u8, len(v));
    }
    if (len(v) != len(st.paramTyps)) {
        return fmt.Errorf("pq: got %d parameters but the statement requires %d"u8, len(v), len(st.paramTyps));
    }

    var cn = st.cn;
    var w = cn.writeBuf(proto.Bind);
    w.@byte(0);
    w.@string(st.name);

    if (cn.cfg.BinaryParameters) {
        var errΔ1 = cn.sendBinaryParameters(w, v);
        if (errΔ1 != nil) {
            return errΔ1;
        }
    } else {
        w.int16(0);
        w.int16(len(v));
        foreach (var (i, x) in range(v)) {
            if (x.Value == nil) {
                w.int32(-1);
            } else {
                var (b, errΔ2) = encode(x.Value, st.paramTyps[i]);
                if (errΔ2 != nil) {
                    return errΔ2;
                }
                if (b == nil) {
                    w.int32(-1);
                } else {
                    w.int32(len(b));
                    w.bytes(b);
                }
            }
        }
    }
    w.bytes(st.colFmtData);

    w.next(proto.Execute);
    w.@byte(0);
    w.int32(0);

    w.next(proto.Sync);
    var err = cn.send(w);
    if (err != nil) {
        return err;
    }
    err = cn.readBindResponse();
    if (err != nil) {
        return err;
    }
    return cn.postExecuteWorkaround();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static nint NumInput⁔(/*this*/ ref stmt st) {
    return len(st.paramTyps);
}

} // end pq_package
