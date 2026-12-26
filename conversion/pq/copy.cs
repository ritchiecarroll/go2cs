namespace go.github.com.lib;

using context = context_package;
using driver = database.sql.driver_package;
using binary = encoding.binary_package;
using errors = errors_package;
using fmt = fmt_package;
using os = os_package;
using sync = sync_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using database.sql;
using encoding;
using go.github.com.lib.pq.@internal;
using go.sync;
using io = io_package;

partial class pq_package {

internal static error errCopyInClosed = errors.New("pq: copyin statement has already been closed");
internal static error errBinaryCopyNotSupported = errors.New("pq: only text format supported for COPY");
internal static error errCopyToNotSupported = errors.New("pq: COPY TO is not supported");
internal static error errCopyNotSupportedOutsideTxn = errors.New("pq: COPY is only allowed inside a transaction");

partial struct copyin_mu /*dyn*/ {
    /*embed*/ public sync_package.Mutex Mutex;
    internal error err;
    /*embed*/ public database.sql.driver_package.Result Result;
}

partial struct copyin {
    internal ж<conn> cn;
    internal slice<byte> buffer;
    internal channel<slice<byte>> rowData;
    internal channel<bool> done;
    internal bool closed;
    internal copyin_mu mu;
}

internal static UntypedInt ciBufferSize => /* 64 * 1024 */ 65536;
internal static UntypedInt ciBufferFlushSize => /* 63 * 1024 */ 64512;

internal static partial (driver.Stmt, error resErr) prepareCopyIn⁔(/*this*/ ж<conn> Ꮡcn, @string q) {
    error resErr = default;
    ref var cn = ref Ꮡcn.DerefOrNull();

    if (!cn.isInTransaction()) {
        return (default, errCopyNotSupportedOutsideTxn);
    }

    var ci = Ꮡ(new copyin(
        cn: Ꮡcn,
        buffer: new slice<byte>(0, ciBufferSize),
        rowData: new channel<slice<byte>>(0),
        done: new channel<bool>(1)
    ));
    ci.buffer = append(ci.buffer, (byte)proto.CopyDataRequest, (byte)0, (byte)0, (byte)0, (byte)0);

    var b = cn.writeBuf(proto.Query);
    b.@string(q);
    var err = cn.send(b);
    if (err != nil) {
        return (default, err);
    }

awaitCopyInResponse:
    for (;;) {
        var (t, r, errΔ1) = Ꮡcn.recv1();
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.CopyInResponse: {
            if (r.@byte() != 0) {
                resErr = errBinaryCopyNotSupported;
                goto break_awaitCopyInResponse;
            }
            var ciʗ1 = ci;
            goǃ(ciʗ1.resploop);
            return (new copyinжStmt(ci), default);
        }
        case var ᴛ when ᴛ == proto.CopyOutResponse: {
            resErr = errCopyToNotSupported;
            goto break_awaitCopyInResponse;
            break;
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            resErr = new Errorжerror(parseError(r, q));
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            if (resErr == nil) {
                ci.setBad(driver.ErrBadConn);
                return (default, fmt.Errorf("pq: unexpected ReadyForQuery in response to COPY"u8));
            }
            cn.processReadyForQuery(r);
            return (default, resErr);
        }
        default: {
            ci.setBad(driver.ErrBadConn);
            return (default, fmt.Errorf("pq: unknown response for copy query: %q"u8, t));
        }}

continue_awaitCopyInResponse:;
    }
break_awaitCopyInResponse:;

    b = cn.writeBuf(proto.CopyFail);
    b.@string(resErr.Error());
    err = cn.send(b);
    if (err != nil) {
        return (default, err);
    }

    for (;;) {
        var (t, r, errΔ2) = Ꮡcn.recv1();
        if (errΔ2 != nil) {
            return (default, errΔ2);
        }

        switch (t) {
        case var ᴛ when ᴛ == proto.CopyDoneResponse || ᴛ == proto.CommandComplete || ᴛ == proto.ErrorResponse: {
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            cn.processReadyForQuery(r);
            return (default, resErr);
        }
        default: {
            ci.setBad(driver.ErrBadConn);
            return (default, fmt.Errorf("pq: unknown response for CopyFail: %q"u8, t));
        }}

    }
}

internal static partial error flush⁔(/*this*/ ref copyin ci, slice<byte> buf) {
    if (len(buf) - 1 > proto.MaxUint32) {
        return errors.New("pq: too many columns");
    }
    if (debugProto) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "CLIENT → %-20s %5d  %q\n"u8, (proto.RequestCode)buf[0], len(buf) - 5, buf[5..]);
    }
    binary.BigEndian.PutUint32(buf[1..], (uint32)(len(buf) - 1));
    var (_, err) = ci.cn.c.Write(buf);
    return err;
}

internal static void resploop⁔(/*this*/ ж<copyin> Ꮡci) {
    ref var ci = ref Ꮡci.DerefOrNull();

    for (;;) {
        ref var r = ref heap<readBuf>(out var Ꮡr);
        var (t, err) = ci.cn.recvMessage(Ꮡr);
        if (err != nil) {
            ci.setBad(driver.ErrBadConn);
            Ꮡci.setError(err);
            ci.done.ᐸꟷ(true);
            return;
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.CommandComplete: {
            var evalᴛ1 = r.@string();
            var (res, _, errΔ2) = ci.cn.parseComplete(evalᴛ1);
            if (errΔ2 != nil) {
                throw panic(errΔ2);
            }
            Ꮡci.setResult(res);
            break;
        }
        case var ᴛ when ᴛ == proto.NoticeResponse: {
            var n = ci.cn.noticeHandler; if (n != nil) {
                n(parseError(Ꮡr, ""));
            }
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            ci.cn.processReadyForQuery(Ꮡr);
            ci.done.ᐸꟷ(true);
            return;
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            var errΔ3 = parseError(Ꮡr, "");
            Ꮡci.setError(new Errorжerror(errΔ3));
            break;
        }
        default: {
            ci.setBad(driver.ErrBadConn);
            Ꮡci.setError(fmt.Errorf("unknown response during CopyIn: %q"u8, t));
            ci.done.ᐸꟷ(true);
            return;
        }}

    }
}

internal static void setBad⁔(/*this*/ ref copyin ci, error err) {
    ci.cn.Ꮡerr.set(err);
}

internal static error getBad⁔(/*this*/ ref copyin ci) {
    return ci.cn.Ꮡerr.get();
}

internal static error err⁔(/*this*/ ж<copyin> Ꮡci) {
    ref var ci = ref Ꮡci.DerefOrNull();

    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Lock();
    var err = ci.mu.err;
    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Unlock();
    return err;
}

internal static void setError⁔(/*this*/ ж<copyin> Ꮡci, error err) {
    ref var ci = ref Ꮡci.DerefOrNull();

    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Lock();
    if (ci.mu.err == nil) {
        ci.mu.err = err;
    }
    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Unlock();
}

internal static void setResult⁔(/*this*/ ж<copyin> Ꮡci, driver.Result result) {
    ref var ci = ref Ꮡci.DerefOrNull();

    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Lock();
    ci.mu.Result = result;
    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Unlock();
}

internal static driver.Result getResult⁔(/*this*/ ж<copyin> Ꮡci) {
    ref var ci = ref Ꮡci.DerefOrNull();

    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Lock();
    var result = ci.mu.Result;
    Ꮡci.Ꮡmu.of(copyin_mu.ᏑMutex).Unlock();
    if (result == nil) {
        return ((driver.RowsAffected)0);
    }
    return result;
}

internal static nint NumInput⁔(/*this*/ ref copyin ci) {
    return -1;
}

internal static (driver.Rows r, error err) Query⁔(/*this*/ ref copyin ci, slice<driverꓸValue> v) {
    return (default, ErrNotSupported);
}

internal static (driver.Result, error) Exec⁔(/*this*/ ж<copyin> Ꮡci, slice<driverꓸValue> v) {
    ref var ci = ref Ꮡci.DerefOrNull();

    if (ci.closed) {
        return (default, errCopyInClosed);
    }
    var errΔ1 = ci.getBad(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    var errΔ2 = Ꮡci.err(); if (errΔ2 != nil) {
        return (default, errΔ2);
    }

    if (len(v) == 0) {
        var errΔ3 = Ꮡci.Close(); if (errΔ3 != nil) {
            return (((driver.RowsAffected)0), errΔ3);
        }
        return (Ꮡci.getResult(), default);
    }

    nint numValues = len(v);
    error err = default;
    foreach (var (i, value) in range(v)) {
        (ci.buffer, err) = appendEncodedText(ci.buffer, value);
        if (err != nil) {
            return (default, ci.cn.handleError(err));
        }
        if (i < numValues - 1) {
            ci.buffer = append(ci.buffer, (byte)'\t');
        }
    }

    ci.buffer = append(ci.buffer, (byte)'\n');

    if (len(ci.buffer) > ciBufferFlushSize) {
        var errΔ4 = ci.flush(ci.buffer);
        if (errΔ4 != nil) {
            return (default, ci.cn.handleError(errΔ4));
        }
        ci.buffer = ci.buffer[..5];
    }

    return (((driver.RowsAffected)0), default);
}

internal static (driver.Result, error) CopyData⁔(/*this*/ ж<copyin> Ꮡci, context.Context ctx, @string line) { GoFrame ᒐ = default; try {
    ref var ci = ref Ꮡci.DerefOrNull();

    if (ci.closed) {
        return (default, errCopyInClosed);
    }
    {
        var finish = ci.cn.watchCancel(ctx); if (finish != nil) {
            var finishʗ1 = finish;
            defer(finishʗ1, ref ᒐ);
        }
    }
    {
        var err = ci.getBad(); if (err != nil) {
            return (default, err);
        }
    }
    {
        var err = Ꮡci.err(); if (err != nil) {
            return (default, err);
        }
    }

    ci.buffer = appendꓸꓸꓸ(ci.buffer, slice<byte>(line));
    ci.buffer = append(ci.buffer, (byte)'\n');

    if (len(ci.buffer) > ciBufferFlushSize) {
        var err = ci.flush(ci.buffer);
        if (err != nil) {
            return (default, ci.cn.handleError(err));
        }

        ci.buffer = ci.buffer[..5];
    }

    return (((driver.RowsAffected)0), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error Close⁔(/*this*/ ж<copyin> Ꮡci) {
    ref var ci = ref Ꮡci.DerefOrNull();

    if (ci.closed) {
        return default;
    }
    ci.closed = true;

    var errΔ1 = ci.getBad(); if (errΔ1 != nil) {
        return errΔ1;
    }

    if (len(ci.buffer) > 0) {
        var errΔ2 = ci.flush(ci.buffer);
        if (errΔ2 != nil) {
            return ci.cn.handleError(errΔ2);
        }
    }
    var err = ci.cn.sendSimpleMessage(proto.CopyDoneRequest);
    if (err != nil) {
        return ci.cn.handleError(err);
    }

    ᐸꟷ(ci.done);
    ci.cn.ᏑinProgress.Store(false);

    var errΔ3 = Ꮡci.err(); if (errΔ3 != nil) {
        return errΔ3;
    }
    return default;
}

} // end pq_package
