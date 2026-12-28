// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using driver = database.sql.driver_package;
using json = encoding.json_package;
using fmt = fmt_package;
using io = io_package;
using reflect = reflect_package;
using database.sql;
using encoding;
using go.sync;

partial class mysql_package {

partial struct mysqlStmt {
    internal ж<mysqlConn> mc;
    internal uint32 id;
    internal nint paramCount;
    internal slice<mysqlField> columns;
}

internal static error Close⁔(/*this*/ ref mysqlStmt stmt) {
    if (stmt.mc == nil || stmt.mc.Ꮡclosed.Load()) {
        return default;
    }

    var err = stmt.mc.writeCommandPacketUint32(comStmtClose, stmt.id);
    stmt.mc = default;
    return err;
}

internal static nint NumInput⁔(/*this*/ ref mysqlStmt stmt) {
    return stmt.paramCount;
}

internal static driver.ValueConverter ColumnConverter⁔(/*this*/ ref mysqlStmt stmt, nint idx) {
    return new converter();
}

internal static error /*err*/ CheckNamedValue⁔(/*this*/ ref mysqlStmt stmt, ж<driver.NamedValue> Ꮡnv) {
    error err = default;
    ref var nv = ref Ꮡnv.DerefOrNull();

    (nv.Value, err) = new converter().ConvertValue(nv.Value);
    return err;
}

internal static (driver.Result, error) Exec⁔(/*this*/ ref mysqlStmt stmt, slice<driverꓸValue> args) {
    if (stmt.mc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }
    var err = stmt.writeExecutePacket(args);
    if (err != nil) {
        return (default, stmt.mc.markBadConn(err));
    }

    var mc = stmt.mc;
    var handleOk = stmt.mc.clearResult();

    (var resLen, var metadataFollows, err) = handleOk.readResultSetHeaderPacket();
    if (err != nil) {
        return (default, err);
    }

    if (resLen > 0) {
        if (metadataFollows && (extendedCapabilityFlag)(stmt.mc.extCapabilities & clientCacheMetadata) != 0) {
            (stmt.columns, err) = mc.readColumns(resLen, stmt.columns); if (err != nil) {
                return (default, err);
            }
        } else {
            err = mc.skipColumns(resLen); if (err != nil) {
                return (default, err);
            }
        }

        err = mc.skipRows(); if (err != nil) {
            return (default, err);
        }
    }

    var errΔ1 = handleOk.discardResults(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    ref var copied = ref heap<mysqlResult>(mc.result, out var Ꮡcopied);
    return (new mysqlResultжResult(Ꮡcopied), default);
}

internal static partial (driver.Rows, error) Query⁔(/*this*/ ref mysqlStmt stmt, slice<driverꓸValue> args) {
    var (ᴛ1, ᴛ2) = stmt.query(args);
    return (new binaryRowsжRows(ᴛ1), ᴛ2);
}

internal static (ж<binaryRows>, error) query⁔(/*this*/ ref mysqlStmt stmt, slice<driverꓸValue> args) {
    if (stmt.mc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }
    var err = stmt.writeExecutePacket(args);
    if (err != nil) {
        return (default, stmt.mc.markBadConn(err));
    }

    var mc = stmt.mc;

    var handleOk = stmt.mc.clearResult();
    (var resLen, var metadataFollows, err) = handleOk.readResultSetHeaderPacket();
    if (err != nil) {
        return (default, err);
    }

    var rows = @new<binaryRows>();

    if (resLen > 0) {
        rows.mc = mc;
        if (metadataFollows) {
            (rows.rs.columns, err) = mc.readColumns(resLen, stmt.columns); if (err != nil) {
                return (default, err);
            }
            stmt.columns = rows.rs.columns;
        } else {
            err = mc.skipEof(); if (err != nil) {
                return (default, err);
            }
            rows.rs.columns = stmt.columns;
        }
    } else {
        rows.rs.done = true;

        var errΔ1 = rows.NextResultSet();
        switch (errΔ1) {
        case var ᴛ when AreEqual(ᴛ, default) || AreEqual(ᴛ, io.EOF): {
            return (rows, default);
        }
        default: {
            return (default, errΔ1);
        }}

    }

    return (rows, err);
}

internal static reflect.Type jsonType;
internal static void initᴛjsonType() { jsonType = reflect.TypeFor<json.RawMessage>(); }

partial struct converter {
}

internal static (driverꓸValue, error) ConvertValue⁔(/*this*/ converter c, any v) {
    if (driver.IsValue(v)) {
        return (v, default);
    }

    var (vr, ok) = v._<driver.Valuer>(ᐧ); if (ok) {
        var (sv, err) = callValuerValue(vr);
        if (err != nil) {
            return (default, err);
        }
        if (driver.IsValue(sv)) {
            return (sv, default);
        }
        var (u, okΔ1) = sv._<uint64>(ᐧ); if (okΔ1) {
            return (u, default);
        }
        return (default, fmt.Errorf("non-Value type %T returned from Value"u8, sv));
    }
    var rv = reflect.ValueOf(v);
    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Ptr: {
        if (rv.IsNil()) {
            return (default, default);
        } else {
            return c.ConvertValue(rv.Elem().Interface());
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return (rv.Int(), default);
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64: {
        return (rv.Uint(), default);
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return (rv.Float(), default);
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        return (rv.Bool(), default);
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        var t = rv.Type();
        switch (ᐧ) {
        case {} when AreEqual(t, jsonType): {
            return (v, default);
        }
        case {} when t.Elem().Kind() == reflect.Uint8: {
            return (rv.Bytes(), default);
        }
        default: {
            return (default, fmt.Errorf("unsupported type %T, a slice of %s"u8, v, t.Elem().Kind()));
        }}

        break;
    }
    case var ᴛ when ᴛ == reflect.String: {
        return (rv.String(), default);
    }}

    return (default, fmt.Errorf("unsupported type %T, a %s"u8, v, rv.Kind()));
}

internal static reflect.Type valuerReflectType;
internal static void initᴛvaluerReflectType() { valuerReflectType = reflect.TypeFor<driver.Valuer>(); }

internal static partial (driverꓸValue v, error err) callValuerValue(driver.Valuer vr) {
    var rv = reflect.ValueOf(vr); if (rv.Kind() == reflect.Ptr && rv.IsNil() && rv.Type().Elem().Implements(valuerReflectType)) {
        return (default, default);
    }
    return vr.Value();
}

} // end mysql_package
