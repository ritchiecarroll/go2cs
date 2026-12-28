// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using context = context_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using json = encoding.json_package;
using fmt = fmt_package;
using io = io_package;
using net = net_package;
using runtime = runtime_package;
using strconv = strconv_package;
using strings = strings_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using database;
using database.sql;
using encoding;
using go.sync;
using ꓸꓸꓸany = variadic<any>;

partial class mysql_package {

partial struct mysqlConn {
    internal buffer buf;
    internal net.Conn netConn;
    internal net.Conn rawConn;
    internal mysqlResult result;
    internal ж<compIO> compIO;
    internal ж<Config> cfg;
    internal ж<connector> connector;
    internal nint maxAllowedPacket;
    internal nint maxWriteSize;
    internal capabilityFlag capabilities;
    internal extendedCapabilityFlag extCapabilities;
    internal statusFlag status;
    internal uint8 sequence;
    internal uint8 compressSequence;
    internal bool parseTime;
    internal bool compress;
    internal bool watching;
    internal channel/*<-*/<context.Context> watcher = channel/*<-*/<context.Context>.SendOnly;
    internal channel<EmptyStruct> closech;
    internal channel/*<-*/<EmptyStruct> finished = channel/*<-*/<EmptyStruct>.SendOnly;
    internal atomicError canceled;
    internal atomic.Bool closed;
}

internal static partial void log⁔(/*this*/ ref mysqlConn mc, params ꓸꓸꓸany vʗp) {
    var v = vʗp.slice();

    var (_, filename, lineno, ok) = runtime.Caller(1);
    if (ok) {
        nint pos = strings.LastIndexByte(filename, (byte)'/');
        if (pos != -1) {
            filename = filename.slice(pos + 1);
        }
        @string prefix = fmt.Sprintf("%s:%d "u8, filename, lineno);
        v = appendꓸꓸꓸ(slice<any>([prefix]), v);
    }

    mc.cfg.Logger.Print(v.ꓸꓸꓸ);
}

internal static partial (nint, error) readWithTimeout⁔(/*this*/ ref mysqlConn mc, slice<byte> b) {
    var to = mc.cfg.ReadTimeout;
    if (to > 0) {
        var evalᴛ1 = time.Now();
        var evalᴛ2 = evalᴛ1.Add(to);
        var err = mc.netConn.SetReadDeadline(evalᴛ2); if (err != nil) {
            return (0, err);
        }
    }
    return mc.netConn.Read(b);
}

internal static partial (nint, error) writeWithTimeout⁔(/*this*/ ref mysqlConn mc, slice<byte> b) {
    var to = mc.cfg.WriteTimeout;
    if (to > 0) {
        var evalᴛ1 = time.Now();
        var evalᴛ2 = evalᴛ1.Add(to);
        var err = mc.netConn.SetWriteDeadline(evalᴛ2); if (err != nil) {
            return (0, err);
        }
    }
    return mc.netConn.Write(b);
}

internal static void resetSequence⁔(/*this*/ ref mysqlConn mc) {
    mc.sequence = 0;
    mc.compressSequence = 0;
}

internal static void syncSequence⁔(/*this*/ ref mysqlConn mc) {
    if (mc.compress) {
        mc.sequence = mc.compressSequence;
        mc.compIO.reset();
    }
}

internal static error /*err*/ handleParams⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    error err = default;
    ref var mc = ref Ꮡmc.DerefOrNull();

    ref var cmdSet = ref heap(new strings.Builder(), out var ᏑcmdSet);

    foreach (var (param, val) in mc.cfg.Params) {
        if (cmdSet.Len() == 0) {
            ᏑcmdSet.Grow(4 + len(param) + 3 + len(val) + 30 * (len(mc.cfg.Params) - 1));
            ᏑcmdSet.WriteString("SET ");
        } else {
            ᏑcmdSet.WriteString(", ");
        }
        ᏑcmdSet.WriteString(param);
        ᏑcmdSet.WriteString(" = ");
        ᏑcmdSet.WriteString(val);
    }

    if (cmdSet.Len() > 0) {
        err = Ꮡmc.exec(cmdSet.String());
    }

    return err;
}

internal static error markBadConn⁔(/*this*/ ref mysqlConn mc, error err) {
    if (AreEqual(err, errBadConnNoWrite)) {
        return driver.ErrBadConn;
    }
    return err;
}

internal static partial (driver.Tx, error) Begin⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    return Ꮡmc.begin(false);
}

internal static (driver.Tx, error) begin⁔(/*this*/ ж<mysqlConn> Ꮡmc, bool readOnly) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (Ꮡmc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }
    @string q = default;
    if (readOnly) {
        q = "START TRANSACTION READ ONLY";
    } else {
        q = "START TRANSACTION";
    }
    var err = Ꮡmc.exec(q);
    if (err == nil) {
        return (new mysqlTxжTx(Ꮡ(new mysqlTx(Ꮡmc))), err);
    }
    return (default, mc.markBadConn(err));
}

internal static error /*err*/ Close⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    error err = default;

    if (!Ꮡmc.Ꮡclosed.Load()) {
        err = Ꮡmc.writeCommandPacket(comQuit);
    }
    Ꮡmc.close();
    return err;
}

internal static partial void close⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    Ꮡmc.cleanup();
    Ꮡmc.clearResult();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object closingConnectionˢ = (@string)"closing connection:"u8;

internal static partial void cleanup⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (Ꮡmc.Ꮡclosed.Swap(true)) {
        return;
    }

    close(mc.closech);
    var conn = mc.rawConn;
    if (conn == nil) {
        return;
    }
    var err = conn.Close(); if (err != nil) {
        mc.log(closingConnectionˢ, err);
    }
}

internal static error error⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    if (Ꮡmc.Ꮡclosed.Load()) {
        var err = Ꮡmc.Ꮡcanceled.Value(); if (err != nil) {
            return err;
        }
        return ErrInvalidConn;
    }
    return default;
}

internal static (driver.Stmt, error) Prepare⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string query) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (Ꮡmc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }
    var err = Ꮡmc.writeCommandPacketStr(comStmtPrepare, query);
    if (err != nil) {
        mc.log(err);
        return (default, driver.ErrBadConn);
    }

    var stmt = Ꮡ(new mysqlStmt(
        mc: Ꮡmc
    ));

    (var columnCount, err) = stmt.readPrepareResultPacket();
    if (err == nil) {
        if (stmt.paramCount > 0) {
            err = Ꮡmc.skipColumns(stmt.paramCount); if (err != nil) {
                return (default, err);
            }
        }

        if (columnCount > 0) {
            if ((extendedCapabilityFlag)(mc.extCapabilities & clientCacheMetadata) != 0) {
                (stmt.columns, err) = Ꮡmc.readColumns((nint)columnCount, default); if (err != nil) {
                    return (default, err);
                }
            } else {
                err = Ꮡmc.skipColumns((nint)columnCount); if (err != nil) {
                    return (default, err);
                }
            }
        }
    }

    return (new mysqlStmtжStmt(stmt), err);
}

internal static (@string, error) interpolateParams⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) {
    ref var mc = ref Ꮡmc.DerefOrNull();
    var bufᴷ = new stackAppend<byte>();

    var noBackslashEscapes = ((statusFlag)(mc.status & statusNoBackslashEscapes)) != 0;
    const nint stateNormal = iota;
    const nint stateString = 1;
    const nint stateEscape = 2;
    const nint stateEOLComment = 3;
    const nint stateSlashStarComment = 4;
    const nint stateBacktick = 5;

    const byte QUOTE_BYTE = /* byte('\'') */ 39;
    const byte DBL_QUOTE_BYTE = /* byte('"') */ 34;
    const byte BACKSLASH_BYTE = /* byte('\\') */ 92;
    const byte QUESTION_MARK_BYTE = /* byte('?') */ 63;
    const byte SLASH_BYTE = /* byte('/') */ 47;
    const byte STAR_BYTE = /* byte('*') */ 42;
    const byte HASH_BYTE = /* byte('#') */ 35;
    const byte MINUS_BYTE = /* byte('-') */ 45;
    const byte LINE_FEED_BYTE = /* byte('\n') */ 10;
    const byte BACKTICK_BYTE = /* byte('`') */ 96;

    var (buf, err) = mc.buf.takeCompleteBuffer();
    if (err != nil) {
        Ꮡmc.cleanup();
        return ("", driver.ErrBadConn);
    }
    buf = buf[..0];
    nint state = stateNormal;
    var singleQuotes = false;
    var lastChar = (byte)0;
    nint argPos = 0;
    nint lenQuery = len(query);
    nint lastIdx = 0;

    foreach (var i in range(lenQuery)) {
        var currentChar = query[i];
        if (state == stateEscape && !((currentChar == QUOTE_BYTE && singleQuotes) || (currentChar == DBL_QUOTE_BYTE && !singleQuotes))) {
            state = stateString;
            lastChar = currentChar;
            continue;
        }
        switch (currentChar) {
        case STAR_BYTE: {
            if (state == stateNormal && lastChar == SLASH_BYTE) {
                state = stateSlashStarComment;
            }
            break;
        }
        case SLASH_BYTE: {
            if (state == stateSlashStarComment && lastChar == STAR_BYTE) {
                state = stateNormal;
                lastChar = 0;
                continue;
            }
            break;
        }
        case HASH_BYTE: {
            if (state == stateNormal) {
                state = stateEOLComment;
            }
            break;
        }
        case MINUS_BYTE: {
            if (state == stateNormal && lastChar == MINUS_BYTE) {
                if (i + 1 < lenQuery) {
                    var nextChar = query[i + 1];
                    if (nextChar == ' ' || nextChar == '\t' || nextChar == '\n' || nextChar == '\r') {
                        state = stateEOLComment;
                    }
                } else {
                    state = stateEOLComment;
                }
            }
            break;
        }
        case LINE_FEED_BYTE: {
            if (state == stateEOLComment) {
                state = stateNormal;
            }
            break;
        }
        case DBL_QUOTE_BYTE: {
            if (state == stateNormal) {
                state = stateString;
                singleQuotes = false;
            } else if (state == stateString && !singleQuotes) {
                state = stateNormal;
            } else if (state == stateEscape) {
                state = stateString;
            }
            break;
        }
        case QUOTE_BYTE: {
            if (state == stateNormal) {
                state = stateString;
                singleQuotes = true;
            } else if (state == stateString && singleQuotes) {
                state = stateNormal;
            } else if (state == stateEscape) {
                state = stateString;
            }
            break;
        }
        case BACKSLASH_BYTE: {
            if (state == stateString && !noBackslashEscapes) {
                state = stateEscape;
            }
            break;
        }
        case QUESTION_MARK_BYTE: {
            if (state == stateNormal) {
                if (argPos >= len(args)) {
                    return ("", driver.ErrSkip);
                }
                buf = append(buf, query.slice(lastIdx, i).ꓸꓸꓸ);
                var arg = args[argPos];
                argPos++;

                if (arg == nil) {
                    buf = append(buf, ((@string)"NULL").ꓸꓸꓸ);
                    lastIdx = i + 1;
                    break;
                }

                switch (arg.type()) {
                case int64 v: {
                    buf = strconv.AppendInt(buf, v, 10);
                    break;
                }
                case uint64 v: {
                    buf = strconv.AppendUint(buf, v, 10);
                    break;
                }
                case float64 v: {
                    buf = strconv.AppendFloat(buf, v, (byte)'g', -1, 64);
                    break;
                }
                case bool v: {
                    if (v) {
                        buf = append(bufᴷ, buf, (byte)'1');
                    } else {
                        buf = append(buf, (byte)'0');
                    }
                    break;
                }
                case time.Time v: {
                    if (v.IsZero()) {
                        buf = append(buf, ((@string)"'0000-00-00'").ꓸꓸꓸ);
                    } else {
                        buf = append(buf, (byte)'\'');
                        (buf, err) = appendDateTime(buf, v.In(mc.cfg.Loc), mc.cfg.timeTruncate);
                        if (err != nil) {
                            return ("", err);
                        }
                        buf = append(buf, (byte)'\'');
                    }
                    break;
                }
                case json.RawMessage v: {
                    if (noBackslashEscapes) {
                        buf = escapeBytesQuotes(buf, v, false);
                    } else {
                        buf = escapeBytesBackslash(buf, v, false);
                    }
                    break;
                }
                case slice<byte> v: {
                    if (v == nil) {
                        buf = append(buf, ((@string)"NULL").ꓸꓸꓸ);
                    } else {
                        if (noBackslashEscapes) {
                            buf = escapeBytesQuotes(buf, v, true);
                        } else {
                            buf = escapeBytesBackslash(buf, v, true);
                        }
                    }
                    break;
                }
                case @string v: {
                    if (noBackslashEscapes) {
                        buf = escapeStringQuotes(buf, v);
                    } else {
                        buf = escapeStringBackslash(buf, v);
                    }
                    break;
                }
                default: {
                    var v = arg;
                    return ("", driver.ErrSkip);
                }}

                if (len(buf) + 4 > mc.maxAllowedPacket) {
                    return ("", driver.ErrSkip);
                }
                lastIdx = i + 1;
            }
            break;
        }
        case BACKTICK_BYTE: {
            if (state == stateBacktick) {
                state = stateNormal;
            } else if (state == stateNormal) {
                state = stateBacktick;
            }
            break;
        }}

        lastChar = currentChar;
    }
    buf = append(buf, query.slice(lastIdx).ꓸꓸꓸ);
    if (argPos != len(args)) {
        return ("", driver.ErrSkip);
    }
    return ((@string)buf, default);
}

internal static (driver.Result, error) Exec⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (Ꮡmc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }
    if (len(args) != 0) {
        if (!mc.cfg.InterpolateParams) {
            return (default, driver.ErrSkip);
        }
        var (prepared, errΔ1) = Ꮡmc.interpolateParams(query, args);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        query = prepared;
    }

    var err = Ꮡmc.exec(query);
    if (err == nil) {
        ref var copied = ref heap<mysqlResult>(mc.result, out var Ꮡcopied);
        return (new mysqlResultжResult(Ꮡcopied), err);
    }
    return (default, mc.markBadConn(err));
}

internal static error exec⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string query) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var handleOk = Ꮡmc.clearResult();
    var errΔ1 = Ꮡmc.writeCommandPacketStr(comQuery, query); if (errΔ1 != nil) {
        return mc.markBadConn(errΔ1);
    }

    var (resLen, _, err) = handleOk.readResultSetHeaderPacket();
    if (err != nil) {
        return err;
    }

    if (resLen > 0) {
        var errΔ2 = Ꮡmc.skipColumns(resLen); if (errΔ2 != nil) {
            return errΔ2;
        }

        var errΔ3 = Ꮡmc.skipRows(); if (errΔ3 != nil) {
            return errΔ3;
        }
    }

    return handleOk.discardResults();
}

internal static partial (driver.Rows, error) Query⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) {
    var (ᴛ1, ᴛ2) = Ꮡmc.query(query, args);
    return (new textRowsжRows(ᴛ1), ᴛ2);
}

internal static (ж<textRows>, error) query⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var handleOk = Ꮡmc.clearResult();

    if (Ꮡmc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }
    if (len(args) != 0) {
        if (!mc.cfg.InterpolateParams) {
            return (default, driver.ErrSkip);
        }
        var (prepared, errΔ1) = Ꮡmc.interpolateParams(query, args);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        query = prepared;
    }
    var err = Ꮡmc.writeCommandPacketStr(comQuery, query);
    if (err != nil) {
        return (default, mc.markBadConn(err));
    }

    nint resLen = default;
    (resLen, _, err) = handleOk.readResultSetHeaderPacket();
    if (err != nil) {
        return (default, err);
    }

    var rows = @new<textRows>();
    rows.mc = Ꮡmc;

    if (resLen == 0) {
        rows.rs.done = true;

        var errΔ2 = rows.NextResultSet();
        switch (errΔ2) {
        case var ᴛ when AreEqual(ᴛ, default) || AreEqual(ᴛ, io.EOF): {
            return (rows, default);
        }
        default: {
            return (default, errΔ2);
        }}

    }

    (rows.rs.columns, err) = Ꮡmc.readColumns(resLen, default);
    return (rows, err);
}

internal static (@string, error) getSystemVar⁔(/*this*/ ж<mysqlConn> Ꮡmc, @string name) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var handleOk = Ꮡmc.clearResult();
    var errΔ1 = Ꮡmc.writeCommandPacketStr(comQuery, "SELECT @@"u8 + name); if (errΔ1 != nil) {
        return ("", errΔ1);
    }

    var (resLen, _, err) = handleOk.readResultSetHeaderPacket();
    if (err == nil) {
        var rows = @new<textRows>();
        rows.mc = Ꮡmc;
        rows.rs.columns = [new(fieldType: fieldTypeVarChar)];

        if (resLen > 0) {
            var errΔ2 = Ꮡmc.skipColumns(resLen); if (errΔ2 != nil) {
                return ("", errΔ2);
            }
        }

        var dest = new slice<driverꓸValue>(resLen);
        err = rows.readRow(dest); if (err == nil) {
            @string val = (@string)(dest[0]._<slice<byte>>());
            return (val, Ꮡmc.skipRows());
        }
    }
    return ("", err);
}

internal static partial void cancel⁔(/*this*/ ж<mysqlConn> Ꮡmc, error err) {
    Ꮡmc.Ꮡcanceled.Set(err);
    Ꮡmc.cleanup();
}

internal static void finish⁔(/*this*/ ref mysqlConn mc) {
    if (!mc.watching || mc.finished == nil) {
        return;
    }
    var selᴛ1 = mc.finished.ᐸꟷ(new EmptyStruct(), ꓸꓸꓸ);
    var selᴛ2 = mc.closech;
    switch (select(selᴛ1, ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0: {
        mc.watching = false;
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        break;
    }}
}

internal static error /*err*/ Ping⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx) { error err = default; GoFrame ᒐ = default; try {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (Ꮡmc.Ꮡclosed.Load()) {
        err = driver.ErrBadConn; goto ᒐdone;
    }

    err = Ꮡmc.watchCancel(ctx); if (err != nil) {
        goto ᒐdone;
    }
    defer(Ꮡmc.finish, ref ᒐ);

    var handleOk = Ꮡmc.clearResult();
    err = Ꮡmc.writeCommandPacket(comPing); if (err != nil) {
        err = mc.markBadConn(err); goto ᒐdone;
    }

    err = handleOk.readResultOK();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return err; }

internal static (driver.Tx, error) BeginTx⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx, driver.TxOptions opts) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    if (Ꮡmc.Ꮡclosed.Load()) {
        return (default, driver.ErrBadConn);
    }

    {
        var err = Ꮡmc.watchCancel(ctx); if (err != nil) {
            return (default, err);
        }
    }
    /* defer mc.finish() */ ᒐd1 = true;

    if (((sql.IsolationLevel)(nint)opts.Isolation) != sql.LevelDefault) {
        var (level, err) = mapIsolationLevel(opts.Isolation);
        if (err != nil) {
            return (default, err);
        }
        err = Ꮡmc.exec("SET TRANSACTION ISOLATION LEVEL "u8 + level);
        if (err != nil) {
            return (default, err);
        }
    }

    return Ꮡmc.begin(opts.ReadOnly);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡmc.DerefOrNull().finish(); ᒐ.Run(); } }

internal static (driver.Rows, error) QueryContext⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx, @string query, slice<driver.NamedValue> args) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var (dargs, err) = namedValueToValue(args);
    if (err != nil) {
        return (default, err);
    }

    var errΔ1 = Ꮡmc.watchCancel(ctx); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    (var rows, err) = Ꮡmc.query(query, dargs);
    if (err != nil) {
        mc.finish();
        return (default, err);
    }
    rows.finish = () => Ꮡmc.finish();
    return (new textRowsжRows(rows), err);
}

internal static (driver.Result, error) ExecContext⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx, @string query, slice<driver.NamedValue> args) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var (dargs, err) = namedValueToValue(args);
    if (err != nil) {
        return (default, err);
    }

    var errΔ1 = Ꮡmc.watchCancel(ctx); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    /* defer mc.finish() */ ᒐd1 = true;

    return Ꮡmc.Exec(query, dargs);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡmc.DerefOrNull().finish(); ᒐ.Run(); } }

internal static (driver.Stmt, error) PrepareContext⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx, @string query) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var errΔ1 = Ꮡmc.watchCancel(ctx); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    var (stmt, err) = Ꮡmc.Prepare(query);
    mc.finish();
    if (err != nil) {
        return (default, err);
    }

    var selᴛ3 = ctx.Done();
    switch (builtin.trySelect(ᐸꟷ(selᴛ3, ꓸꓸꓸ))) {
    case 0 when selᴛ3.ꟷᐳ(out _): {
        stmt.Close();
        return (default, ctx.Err());
    }
    default: {
        break;
    }}
    return (stmt, default);
}

internal static (driver.Rows, error) QueryContext⁔(/*this*/ ref mysqlStmt stmt, context.Context ctx, slice<driver.NamedValue> args) {
    var (dargs, err) = namedValueToValue(args);
    if (err != nil) {
        return (default, err);
    }

    var errΔ1 = stmt.mc.watchCancel(ctx); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    (var rows, err) = stmt.query(dargs);
    if (err != nil) {
        stmt.mc.finish();
        return (default, err);
    }
    var recvʗ1 = stmt.mc;
    rows.finish = () => recvʗ1.finish();
    return (new binaryRowsжRows(rows), err);
}

internal static (driver.Result, error) ExecContext⁔(/*this*/ ж<mysqlStmt> Ꮡstmt, context.Context ctx, slice<driver.NamedValue> args) { GoFrame ᒐ = default; try {
    ref var stmt = ref Ꮡstmt.DerefOrNull();

    var (dargs, err) = namedValueToValue(args);
    if (err != nil) {
        return (default, err);
    }

    var errΔ1 = stmt.mc.watchCancel(ctx); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    defer(Ꮡstmt.Value.mc.finish, ref ᒐ);

    return stmt.Exec(dargs);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial error watchCancel⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (mc.watching) {
        Ꮡmc.cleanup();
        return default;
    }
    var err = ctx.Err(); if (err != nil) {
        return err;
    }
    if (ctx.Done() == nil) {
        return default;
    }
    if (mc.watcher == nil) {
        return default;
    }

    mc.watching = true;
    mc.watcher.ᐸꟷ(ctx);
    return default;
}

internal static partial void startWatcher⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var watcher = new channel<context.Context>(1);
    mc.watcher = watcher.AsSendOnly();
    var finished = new channel<EmptyStruct>(0);
    mc.finished = finished.AsSendOnly();
    var finishedʗ1 = finished;
    var watcherʗ1 = watcher;
    goǃ([GoFunc("(*mysqlConn).startWatcher.func1")] () => {
        for (;;) {
            context.Context ctx = default;
            var watcherᴛ1 = watcherʗ1;
            var selᴛ5 = Ꮡmc.Value.closech;
            switch (select(ᐸꟷ(watcherᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ5, ꓸꓸꓸ))) {
            case 0 when watcherᴛ1.ꟷᐳ(out ctx): {
                break;
            }
            case 1 when selᴛ5.ꟷᐳ(out _): {
                return;
            }}

            var selᴛ6 = ctx.Done();
            var finishedᴛ1 = finishedʗ1;
            var selᴛ8 = Ꮡmc.Value.closech;
            switch (select(ᐸꟷ(selᴛ6, ꓸꓸꓸ), ᐸꟷ(finishedᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ8, ꓸꓸꓸ))) {
            case 0 when selᴛ6.ꟷᐳ(out _): {
                Ꮡmc.cancel(ctx.Err());
                break;
            }
            case 1 when finishedᴛ1.ꟷᐳ(out _): {
                break;
            }
            case 2 when selᴛ8.ꟷᐳ(out _): {
                return;
            }}
        }
    });
}

internal static error /*err*/ CheckNamedValue⁔(/*this*/ ref mysqlConn mc, ж<driver.NamedValue> Ꮡnv) {
    error err = default;
    ref var nv = ref Ꮡnv.DerefOrNull();

    (nv.Value, err) = new converter().ConvertValue(nv.Value);
    return err;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object closingBadIdleConnectionˢ = (@string)"closing bad idle connection: "u8;

internal static partial error ResetSession⁔(/*this*/ ж<mysqlConn> Ꮡmc, context.Context ctx) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (Ꮡmc.Ꮡclosed.Load() || mc.buf.busy()) {
        return driver.ErrBadConn;
    }

    if (mc.cfg.CheckConnLiveness) {
        var conn = mc.netConn;
        if (mc.rawConn != nil) {
            conn = mc.rawConn;
        }
        error err = default;
        if (mc.cfg.ReadTimeout != 0) {
            err = conn.SetReadDeadline(time.Now().Add(mc.cfg.ReadTimeout));
        }
        if (err == nil) {
            err = connCheck(conn);
        }
        if (err != nil) {
            mc.log(closingBadIdleConnectionˢ, err);
            return driver.ErrBadConn;
        }
    }

    return default;
}

internal static bool IsValid⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    return !Ꮡmc.Ꮡclosed.Load() && !mc.buf.busy();
}

internal static driver.SessionResetter _ᴛ1ʗ = new mysqlConnжSessionResetter(Ꮡ(new mysqlConn()));
internal static driver.Validator _ᴛ2ʗ = new mysqlConnжValidator(Ꮡ(new mysqlConn()));

} // end mysql_package
