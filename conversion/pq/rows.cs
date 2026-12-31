namespace go.github.com.lib;

using driver = database.sql.driver_package;
using fmt = fmt_package;
using io = io_package;
using math = math_package;
using reflect = reflect_package;
using time = time_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using oid = go.github.com.lib.pq.oid_package;
using database.sql;
using go.github.com.lib.pq;
using go.github.com.lib.pq.@internal;

partial class pq_package {

partial struct noRows {
}

internal static noRows emptyRows;

internal static driver.Result _ᴛ14ʗ = new noRows();

internal static (int64, error) LastInsertId⁔(/*this*/ noRows _) { return (0, errNoLastInsertID); }
internal static (int64, error) RowsAffected⁔(/*this*/ noRows _) { return (0, errNoRowsAffected); }

partial struct rowsHeader {
    internal slice<@string> colNames;
    internal slice<fieldDesc> colTyps;
    internal slice<format> colFmts;
}

partial struct rows {
    internal ж<conn> cn;
    internal Action finish;
    /*embed*/ internal rowsHeader rowsHeader;
    internal bool done;
    internal readBuf rb;
    internal driver.Result result;
    internal @string tag;
    internal ж<rowsHeader> next;
}

internal static error Close⁔(/*this*/ ж<rows> Ꮡrs) { GoFrame ᒐ = default; try {
    ref var rs = ref Ꮡrs.DerefOrNull();

    {
        var finish = rs.finish; if (finish != nil) {
            var finishʗ1 = finish;
            defer(finishʗ1, ref ᒐ);
        }
    }
    for (;;) {
        var err = Ꮡrs.Next(default);
        switch (err) {
        case var ᴛ when AreEqual(ᴛ, default): {
            break;
        }
        case var ᴛ when AreEqual(ᴛ, io.EOF): {
            if (rs.done) {
                return default;
            }
            break;
        }
        default: {
            return err;
        }}

    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static slice<@string> Columns⁔(/*this*/ ref rows rs) {
    return rs.colNames;
}

internal static driver.Result Result⁔(/*this*/ ref rows rs) {
    if (rs.result == nil) {
        return emptyRows;
    }
    return rs.result;
}

internal static @string Tag⁔(/*this*/ ref rows rs) {
    return rs.tag;
}

internal static error /*resErr*/ Next⁔(/*this*/ ж<rows> Ꮡrs, slice<driverꓸValue> dest) {
    error resErr = default;
    ref var rs = ref Ꮡrs.DerefOrNull();

    if (rs.done) {
        return io.EOF;
    }
    {
        var err = rs.cn.Ꮡerr.getForNext(); if (err != nil) {
            return err;
        }
    }

    for (;;) {
        var (t, err) = rs.cn.recv1Buf(Ꮡrs.Ꮡrb);
        if (err != nil) {
            return rs.cn.handleError(err);
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            resErr = new Errorжerror(parseError(Ꮡrs.Ꮡrb, ""));
            break;
        }
        case var ᴛ when ᴛ == proto.CommandComplete || ᴛ == proto.EmptyQueryResponse: {
            if (t == proto.CommandComplete) {
                var evalᴛ1 = rs.rb.@string();
                (rs.result, rs.tag, err) = rs.cn.parseComplete(evalᴛ1);
                if (err != nil) {
                    return rs.cn.handleError(err);
                }
            }
            continue;
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            rs.cn.processReadyForQuery(Ꮡrs.Ꮡrb);
            rs.done = true;
            if (resErr != nil) {
                return rs.cn.handleError(resErr);
            }
            return io.EOF;
        }
        case var ᴛ when ᴛ == proto.DataRow: {
            nint n = rs.rb.int16();
            if (resErr != nil) {
                rs.cn.Ꮡerr.set(driver.ErrBadConn);
                return fmt.Errorf("pq: unexpected DataRow after error %s"u8, resErr);
            }
            if (n < len(dest)) {
                dest = dest.slice(0, n);
            }
            foreach (var i in range(len(dest))) {
                nint l = rs.rb.int32();
                if (l == -1) {
                    dest[i] = default;
                    continue;
                }
                var evalᴛ2 = rs.rb.next(l);
                (dest[i], err) = decode(rs.cn.ᏑparameterStatus, evalᴛ2, rs.colTyps[i].OID, rs.colFmts[i]);
                if (err != nil) {
                    return rs.cn.handleError(err);
                }
            }
            return rs.cn.handleError(resErr);
        }
        case var ᴛ when ᴛ == proto.RowDescription: {
            ref var next = ref heap<rowsHeader>(parsePortalRowDescribe(Ꮡrs.Ꮡrb), out var Ꮡnext);
            rs.next = Ꮡnext;
            return io.EOF;
        }
        default: {
            return fmt.Errorf("pq: unexpected message after execute: %q"u8, t);
        }}

    }
}

internal static bool HasNextResultSet⁔(/*this*/ ref rows rs) {
    var hasNext = rs.next != nil && !rs.done;
    return hasNext;
}

internal static error NextResultSet⁔(/*this*/ ref rows rs) {
    if (rs.next == nil) {
        return io.EOF;
    }
    rs.rowsHeader = rs.next.Value;
    rs.next = default;
    return default;
}

internal static reflect.Type ColumnTypeScanType⁔(/*this*/ ref rows rs, nint index) {
    return rs.colTyps[index].Type();
}

internal static @string ColumnTypeDatabaseTypeName⁔(/*this*/ ref rows rs, nint index) {
    return rs.colTyps[index].Name();
}

internal static (int64 length, bool ok) ColumnTypeLength⁔(/*this*/ ref rows rs, nint index) {
    return rs.colTyps[index].Length();
}

internal static (int64 precision, int64 scale, bool ok) ColumnTypePrecisionScale⁔(/*this*/ ref rows rs, nint index) {
    return rs.colTyps[index].PrecisionScale();
}

internal static UntypedInt headerSize => 4;

partial struct fieldDesc {
    public oid.Oid OID;
    public nint Len;
    public nint Mod;
}

internal static reflect.Type Type⁔(/*this*/ fieldDesc fd) {
    switch (fd.OID) {
    case var ᴛ when ᴛ == oid.T_int8: {
        return reflect.TypeOf((int64)0);
    }
    case var ᴛ when ᴛ == oid.T_int4: {
        return reflect.TypeOf((int32)0);
    }
    case var ᴛ when ᴛ == oid.T_int2: {
        return reflect.TypeOf((int16)0);
    }
    case var ᴛ when ᴛ == oid.T_float8: {
        return reflect.TypeOf((float64)0D);
    }
    case var ᴛ when ᴛ == oid.T_float4: {
        return reflect.TypeOf((float32)0F);
    }
    case var ᴛ when ᴛ == oid.T_varchar || ᴛ == oid.T_text || ᴛ == oid.T_varbit || ᴛ == oid.T_bit: {
        return reflect.TypeOf("");
    }
    case var ᴛ when ᴛ == oid.T_bool: {
        return reflect.TypeOf(false);
    }
    case var ᴛ when ᴛ == oid.T_date || ᴛ == oid.T_time || ᴛ == oid.T_timetz || ᴛ == oid.T_timestamp || ᴛ == oid.T_timestamptz: {
        return reflect.TypeOf(new time.Time());
    }
    case var ᴛ when ᴛ == oid.T_bytea: {
        return reflect.TypeOf(slice<byte>(default));
    }
    default: {
        return reflect.TypeOf(@new<any>()).Elem();
    }}

}

internal static @string Name⁔(/*this*/ fieldDesc fd) {
    return oid.TypeName[fd.OID];
}

internal static (int64 length, bool ok) Length⁔(/*this*/ fieldDesc fd) {
    switch (fd.OID) {
    case var ᴛ when ᴛ == oid.T_text || ᴛ == oid.T_bytea: {
        return (math.MaxInt64, true);
    }
    case var ᴛ when ᴛ == oid.T_varchar || ᴛ == oid.T_bpchar: {
        return ((int64)(fd.Mod - (nint)headerSize), true);
    }
    case var ᴛ when ᴛ == oid.T_varbit || ᴛ == oid.T_bit: {
        return ((int64)fd.Mod, true);
    }
    default: {
        return (0, false);
    }}

}

internal static (int64 precision, int64 scale, bool ok) PrecisionScale⁔(/*this*/ fieldDesc fd) {
    int64 precision = default;
    int64 scale = default;

    switch (fd.OID) {
    case var ᴛ when ᴛ == oid.T_numeric || ᴛ == oid.T__numeric: {
        nint mod = fd.Mod - (nint)headerSize;
        precision = (int64)((mod >> 16) & 0xffff);
        scale = (int64)(mod & 0xffff);
        return (precision, scale, true);
    }
    default: {
        return (0, 0, false);
    }}

}

} // end pq_package
