namespace go.github.com.lib;

using context = context_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using fmt = fmt_package;
using io = io_package;
using time = time_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using database;
using database.sql;
using go.github.com.lib.pq.@internal;
using net = net_package;

partial class pq_package {

internal static time.Duration watchCancelDialContextTimeout => /* 10 * time.Second */ 10000000000;

internal static partial (driver.Rows, error) QueryContext⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx, @string query, slice<driver.NamedValue> args) {
    var finish = Ꮡcn.watchCancel(ctx);
    var (r, err) = Ꮡcn.query(query, args);
    if (err != nil) {
        if (finish != nil) {
            finish();
        }
        return (default, err);
    }
    r.finish = finish;
    return (new rowsжRows(r), default);
}

internal static (driver.Result, error) ExecContext⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx, @string query, slice<driver.NamedValue> args) { GoFrame ᒐ = default; try {
    var list = new slice<driverꓸValue>(len(args));
    foreach (var (i, nv) in range(args)) {
        list[i] = nv.Value;
    }

    {
        var finish = Ꮡcn.watchCancel(ctx); if (finish != nil) {
            var finishʗ1 = finish;
            defer(finishʗ1, ref ᒐ);
        }
    }

    return Ꮡcn.Exec(query, list);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (driver.Stmt, error) PrepareContext⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx, @string query) { GoFrame ᒐ = default; try {
    {
        var finish = Ꮡcn.watchCancel(ctx); if (finish != nil) {
            var finishʗ1 = finish;
            defer(finishʗ1, ref ᒐ);
        }
    }
    return Ꮡcn.Prepare(query);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (driver.Tx, error) BeginTx⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx, driver.TxOptions opts) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    @string mode = default;
    switch (((sql.IsolationLevel)(nint)opts.Isolation)) {
    case var ᴛ when ᴛ == sql.LevelDefault: {
        break;
    }
    case var ᴛ when ᴛ == sql.LevelReadUncommitted: {
        mode = " ISOLATION LEVEL READ UNCOMMITTED";
        break;
    }
    case var ᴛ when ᴛ == sql.LevelReadCommitted: {
        mode = " ISOLATION LEVEL READ COMMITTED";
        break;
    }
    case var ᴛ when ᴛ == sql.LevelRepeatableRead: {
        mode = " ISOLATION LEVEL REPEATABLE READ";
        break;
    }
    case var ᴛ when ᴛ == sql.LevelSerializable: {
        mode = " ISOLATION LEVEL SERIALIZABLE";
        break;
    }
    default: {
        return (default, fmt.Errorf("pq: isolation level not supported: %d"u8, opts.Isolation));
    }}

    if (opts.ReadOnly) {
        mode += " READ ONLY"u8;
    } else {
        mode += " READ WRITE"u8;
    }

    var (tx, err) = Ꮡcn.begin(mode);
    if (err != nil) {
        return (default, err);
    }
    cn.txnFinish = Ꮡcn.watchCancel(ctx);
    return (tx, default);
}

internal static error Ping⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx) { GoFrame ᒐ = default; try {
    {
        var finish = Ꮡcn.watchCancel(ctx); if (finish != nil) {
            var finishʗ1 = finish;
            defer(finishʗ1, ref ᒐ);
        }
    }
    var (rows, err) = Ꮡcn.simpleQuery(";");
    if (err != nil) {
        return driver.ErrBadConn;
    }
    _ = rows.Close();
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial Action watchCancel⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx) {
    {
        var done = ctx.Done(); if (done != nil) {
            var finished = new channel<EmptyStruct>(1);
            var doneʗ1 = done;
            var finishedʗ1 = finished;
            goǃ([GoFunc("(*conn).watchCancel.func1")] () => { GoFrame ᒐ = default; try {
                var doneᴛ1 = doneʗ1;
                var finishedᴛ1 = finishedʗ1;
                switch (select(ᐸꟷ(doneᴛ1, ꓸꓸꓸ), ᐸꟷ(finishedᴛ1, ꓸꓸꓸ))) {
                case 0 when doneᴛ1.ꟷᐳ(out _): {
                    var finishedᴛ2 = finishedʗ1.ᐸꟷ(new EmptyStruct(), ꓸꓸꓸ);
                    switch (builtin.trySelect(finishedᴛ2)) {
                    case 0: {
                        break;
                    }
                    default: {
                        return;
                    }}

                    Ꮡcn.Ꮡerr.set(ctx.Err());

                    var (ctxCancel, cancel) = context.WithTimeout(context.Background(), watchCancelDialContextTimeout);
                    var cancelʗ1 = cancel;
                    defer(() => cancelʗ1(), ref ᒐ);

                    _ = Ꮡcn.cancel(ctxCancel);
                    break;
                }
                case 1 when finishedᴛ1.ꟷᐳ(out _): {
                    break;
                }}
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
            var finishedʗ2 = finished;
            return [GoFunc("(*conn).watchCancel.func2")] () => {
                var finishedᴛ3 = finishedʗ2;
                var finishedᴛ4 = finishedʗ2.ᐸꟷ(new EmptyStruct(), ꓸꓸꓸ);
                switch (select(ᐸꟷ(finishedᴛ3, ꓸꓸꓸ), finishedᴛ4)) {
                case 0 when finishedᴛ3.ꟷᐳ(out _): {
                    Ꮡcn.Ꮡerr.set(ctx.Err());
                    _ = Ꮡcn.Close();
                    break;
                }
                case 1: {
                    break;
                }}
            };
        }
    }
    return default;
}

internal static error cancel⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx) { GoFrame ᒐ = default; try {
    ref var cn = ref Ꮡcn.DerefOrNull();

    var cfg = cn.cfg.Clone();

    var (c, err) = dial(ctx, cn.dialer, cfg);
    if (err != nil) {
        return err;
    }
    var cʗ1 = c;
    defer([GoFunc("(*conn).cancel.func1")] () => {
        _ = cʗ1.Close();
    }, ref ᒐ);

    var cn2 = new conn(c: c);
    err = cn2.ssl(cfg, cfg.SSLMode);
    if (err != nil) {
        return err;
    }

    var w = cn2.writeBuf(0);
    w.int32(proto.CancelRequestCode);
    w.int32(cn.pid);
    w.bytes(cn.secretKey);
    var errΔ1 = cn2.sendStartupPacket(w); if (errΔ1 != nil) {
        return errΔ1;
    }

    (_, err) = io.Copy(io.Discard, net_ConnᴠReader.ᐧFrom(c));
    return err;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial (driver.Rows, error) QueryContext⁔(/*this*/ ж<stmt> Ꮡst, context.Context ctx, slice<driver.NamedValue> args) {
    var finish = Ꮡst.watchCancel(ctx);
    var (r, err) = Ꮡst.query(args);
    if (err != nil) {
        if (finish != nil) {
            finish();
        }
        return (default, err);
    }
    r.finish = finish;
    return (new rowsжRows(r), default);
}

internal static (driver.Result, error) ExecContext⁔(/*this*/ ж<stmt> Ꮡst, context.Context ctx, slice<driver.NamedValue> args) { GoFrame ᒐ = default; try {
    ref var st = ref Ꮡst.DerefOrNull();

    {
        var finish = Ꮡst.watchCancel(ctx); if (finish != nil) {
            var finishʗ1 = finish;
            defer(finishʗ1, ref ᒐ);
        }
    }
    var errΔ1 = st.cn.Ꮡerr.get(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    var err = Ꮡst.exec(args);
    if (err != nil) {
        return (default, st.cn.handleError(err));
    }
    (var res, _, err) = st.cn.readExecuteResponse("simple query");
    return (res, st.cn.handleError(err));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial Action watchCancel⁔(/*this*/ ж<stmt> Ꮡst, context.Context ctx) {
    {
        var done = ctx.Done(); if (done != nil) {
            var finished = new channel<EmptyStruct>(0);
            var doneʗ1 = done;
            var finishedʗ1 = finished;
            goǃ([GoFunc("(*stmt).watchCancel.func1")] () => { GoFrame ᒐ = default; try {
                var doneᴛ1 = doneʗ1;
                var finishedᴛ1 = finishedʗ1;
                switch (select(ᐸꟷ(doneᴛ1, ꓸꓸꓸ), ᐸꟷ(finishedᴛ1, ꓸꓸꓸ))) {
                case 0 when doneᴛ1.ꟷᐳ(out _): {
                    var (ctxCancel, cancel) = context.WithTimeout(context.Background(), watchCancelDialContextTimeout);
                    var cancelʗ1 = cancel;
                    defer(() => cancelʗ1(), ref ᒐ);

                    _ = Ꮡst.Value.cancel(ctxCancel);
                    finishedʗ1.ᐸꟷ(new EmptyStruct());
                    break;
                }
                case 1 when finishedᴛ1.ꟷᐳ(out _): {
                    break;
                }}
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
            var finishedʗ2 = finished;
            return [GoFunc("(*stmt).watchCancel.func2")] () => {
                var finishedᴛ2 = finishedʗ2;
                var finishedᴛ3 = finishedʗ2.ᐸꟷ(new EmptyStruct(), ꓸꓸꓸ);
                switch (select(ᐸꟷ(finishedᴛ2, ꓸꓸꓸ), finishedᴛ3)) {
                case 0 when finishedᴛ2.ꟷᐳ(out _): {
                    break;
                }
                case 1: {
                    break;
                }}
            };
        }
    }
    return default;
}

internal static error cancel⁔(/*this*/ ref stmt st, context.Context ctx) {
    return st.cn.cancel(ctx);
}

} // end pq_package
