namespace go.github.com.lib;

using bufio = bufio_package;
using context = context_package;
using md5 = crypto.md5_package;
using sha256 = crypto.sha256_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using binary = encoding.binary_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using math = math_package;
using net = net_package;
using os = os_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using sync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using pgpass = go.github.com.lib.pq.@internal.pgpass_package;
using pqsql = go.github.com.lib.pq.@internal.pqsql_package;
using pqutil = go.github.com.lib.pq.@internal.pqutil_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using oid = go.github.com.lib.pq.oid_package;
using scram = go.github.com.lib.pq.scram_package;
using crypto;
using database;
using database.sql;
using encoding;
using go.github.com.lib.pq;
using go.github.com.lib.pq.@internal;
using go.sync;
using hash = hash_package;

partial class pq_package {

public static error ErrNotSupported = errors.New("pq: unsupported command");
public static error ErrInFailedTransaction = errors.New("pq: could not complete operation in a failed transaction");
public static error ErrSSLNotSupported = errors.New("pq: SSL is not enabled on the server");
public static error ErrCouldNotDetectUsername = errors.New("pq: could not detect default username; please provide one explicitly");
public static error ErrSSLKeyUnknownOwnership;
internal static void initᴛErrSSLKeyUnknownOwnership() { ErrSSLKeyUnknownOwnership = pqutil.ErrSSLKeyUnknownOwnership; }
public static error ErrSSLKeyHasWorldPermissions;
internal static void initᴛErrSSLKeyHasWorldPermissions() { ErrSSLKeyHasWorldPermissions = pqutil.ErrSSLKeyHasWorldPermissions; }
internal static error errQueryInProgress = errors.New("pq: there is already a query being processed on this connection");
internal static error errUnexpectedReady = errors.New("unexpected ReadyForQuery");
internal static error errNoRowsAffected = errors.New("no RowsAffected available after the empty statement");
internal static error errNoLastInsertID = errors.New("no LastInsertId available after the empty statement");

internal static driver.Driver _ᴛ1ʗ = new Driver();
internal static driver.ConnBeginTx _ᴛ2ʗ = new connжConnBeginTx(((ж<conn>)nil));
internal static driver.ConnPrepareContext _ᴛ3ʗ = new connжConnPrepareContext(((ж<conn>)nil));
internal static driver.Execer _ᴛ4ʗ = new connжExecer(((ж<conn>)nil));
internal static driver.ExecerContext _ᴛ5ʗ = new connжExecerContext(((ж<conn>)nil));
internal static driver.NamedValueChecker _ᴛ6ʗ = new connжNamedValueChecker(((ж<conn>)nil));
internal static driver.Pinger _ᴛ7ʗ = new connжPinger(((ж<conn>)nil));
internal static driver.Queryer _ᴛ8ʗ = new connжQueryer(((ж<conn>)nil));
internal static driver.QueryerContext _ᴛ9ʗ = new connжQueryerContext(((ж<conn>)nil));
internal static driver.SessionResetter _ᴛ10ʗ = new connжSessionResetter(((ж<conn>)nil));
internal static driver.Validator _ᴛ11ʗ = new connжValidator(((ж<conn>)nil));
internal static driver.StmtExecContext _ᴛ12ʗ = new stmtжStmtExecContext(((ж<stmt>)nil));
internal static driver.StmtQueryContext _ᴛ13ʗ = new stmtжStmtQueryContext(((ж<stmt>)nil));

internal static void init() {
    sql.Register("postgres", new DriverжDriver(Ꮡ(new Driver())));
}

internal static bool debugProto;
internal static void initᴛdebugProto() { debugProto = func([GoFunc("init.func1")] bool () => {
    return os.Getenv("PQGO_DEBUG") == "1"u8;
})(); }

partial struct Driver {
}

internal static (driver.Conn, error) Open⁔(/*this*/ Driver d, @string name) {
    return Open(name);
}

partial struct parameterStatus {
    internal nint serverVersion;
    internal ж<time.Location> currentLocation;
    internal sql.NullBool inHotStandby, defaultTransactionReadOnly;
}

partial struct format /*num:nint*/;

internal static format formatText => 0;
internal static format formatBinary => 1;

internal static slice<byte> colFmtDataAllBinary = [0, 1, 0, 1];
internal static slice<byte> colFmtDataAllText = [0, 0];

partial struct transactionStatus /*num:byte*/;

internal static transactionStatus txnStatusIdle => /* 'I' */ 73;
internal static transactionStatus txnStatusIdleInTransaction => /* 'T' */ 84;
internal static transactionStatus txnStatusInFailedTransaction => /* 'E' */ 69;

internal static @string String⁔(/*this*/ transactionStatus s) {
    switch (s) {
    case var ᴛ when ᴛ == txnStatusIdle: {
        return "idle";
    }
    case var ᴛ when ᴛ == txnStatusIdleInTransaction: {
        return "idle in transaction";
    }
    case var ᴛ when ᴛ == txnStatusInFailedTransaction: {
        return "in a failed transaction";
    }
    default: {
        throw panic(fmt.Sprintf("pq: unknown transactionStatus %d"u8, s));
        break;
    }}

}

partial interface Dialer {
    (net.Conn, error) Dial(@string network, @string address);
    (net.Conn, error) DialTimeout(@string network, @string address, time.Duration timeout);
}

partial interface DialerContext {
    (net.Conn, error) DialContext(context.Context ctx, @string network, @string address);
}

partial struct defaultDialer {
    internal net.Dialer d;
}

internal static (net.Conn, error) Dial⁔(/*this*/ defaultDialer dʗp, @string network, @string address) {
    ref var d = ref heap(dʗp, out var Ꮡd);

    return Ꮡd.Ꮡd.Dial(network, address);
}

internal static (net.Conn, error) DialTimeout⁔(/*this*/ defaultDialer d, @string network, @string address, time.Duration timeout) { GoFrame ᒐ = default; try {
    var (ctx, cancel) = context.WithTimeout(context.Background(), timeout);
    var cancelʗ1 = cancel;
    defer(() => cancelʗ1(), ref ᒐ);
    return d.DialContext(ctx, network, address);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (net.Conn, error) DialContext⁔(/*this*/ defaultDialer dʗp, context.Context ctx, @string network, @string address) {
    ref var d = ref heap(dʗp, out var Ꮡd);

    return Ꮡd.Ꮡd.DialContext(ctx, network, address);
}

partial struct conn {
    internal net.Conn c;
    internal ж<bufio.Reader> buf;
    internal nint namei;
    internal array<byte> scratch = new(512);
    internal transactionStatus txnStatus;
    internal Action txnFinish;
    internal Dialer dialer;
    internal Config cfg;
    internal parameterStatus parameterStatus;
    internal proto.ResponseCode saveMessageType;
    internal slice<byte> saveMessageBuffer;
    internal syncErr err;
    internal slice<byte> secretKey;
    internal nint pid;
    internal atomic.Bool inProgress;
    internal Action<ж<Error>> noticeHandler;
    internal Action<ж<Notification>> notificationHandler;
    internal GSS gss;
}

partial struct syncErr {
    internal error err;
    /*embed*/ public sync_package.Mutex Mutex;
}

internal static error get⁔(/*this*/ ж<syncErr> Ꮡe) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.of(syncErr.ᏑMutex).Lock();
    /* defer e.Unlock() */ ᒐd1 = true;
    if (e.err != nil) {
        return driver.ErrBadConn;
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡe.of(syncErr.ᏑMutex).Unlock(); ᒐ.Run(); } }

internal static error getForNext⁔(/*this*/ ж<syncErr> Ꮡe) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.of(syncErr.ᏑMutex).Lock();
    /* defer e.Unlock() */ ᒐd1 = true;
    return e.err;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡe.of(syncErr.ᏑMutex).Unlock(); ᒐ.Run(); } }

internal static void set⁔(/*this*/ ж<syncErr> Ꮡe, error err) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var e = ref Ꮡe.DerefOrNull();

    if (err == nil) {
        throw panic("attempt to set nil err");
    }
    Ꮡe.of(syncErr.ᏑMutex).Lock();
    /* defer e.Unlock() */ ᒐd1 = true;
    if (e.err == nil) {
        e.err = err;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡe.of(syncErr.ᏑMutex).Unlock(); ᒐ.Run(); } }

internal static ж<writeBuf> writeBuf⁔(/*this*/ ref conn cn, proto.RequestCode b) {
    cn.scratch[0] = (byte)b;
    return Ꮡ(new writeBuf(
        buf: cn.scratch[..5],
        pos: 1
    ));
}

public static (driver.Conn, error err) Open(@string dsn) {
    return DialOpen(new defaultDialer(), dsn);
}

public static (driver.Conn, error err) DialOpen(Dialer d, @string dsn) {
    error err = default;

    (var c, err) = NewConnector(dsn);
    if (err != nil) {
        return (default, err);
    }
    c.Dialer(d);
    var (ᴛ1, ᴛ2) = c.open(context.Background());
    return (new connжConn(ᴛ1), ᴛ2);
}

internal static (ж<conn>, error) open⁔(/*this*/ ref Connector c, context.Context ctx) {
    TargetSessionAttrs tsa = c.cfg.TargetSessionAttrs;
restartAll:
    {
        ref var errs = ref heap<slice<error>>(out var Ꮡerrs);
        Func<error, Config, bool> app = [GoFunc("(*Connector).open.func1")] (error err, Config cfg) => {
            if (err != nil) {
                if (debugProto) {
                    fmt.Fprintln(new os.FileжWriter(os.Stderr), "CONNECT  (error)", err);
                }
                var evalᴛ1 = fmt.Errorf("connecting to %s:%d: %w"u8, cfg.Host, cfg.Port, err);
                Ꮡerrs.ValueSlot = append(Ꮡerrs.ValueSlot, evalᴛ1);
            }
            return err != nil;
        };
        {
            ref var cfg = ref heap(new Config(), out var Ꮡcfg);
            foreach (var (_, vᴛ1) in range(c.cfg.hosts())) {
                cfg = vᴛ1;

                SSLMode mode = cfg.SSLMode;
restartHost:
                if (debugProto) {
                    var evalᴛ2 = cfg.@string();
                    fmt.Fprintln(new os.FileжWriter(os.Stderr), "CONNECT ", evalᴛ2);
                }

                cfg.SSLMode = mode;
                var cn = Ꮡ(new conn(cfg: cfg, dialer: c.dialer));
                var evalᴛ3 = strconv.Itoa((nint)cn.cfg.Port);
                cn.cfg.Password = pgpass.PasswordFromPgpass(cn.cfg.Passfile, cn.cfg.User, cn.cfg.Password,
                    cn.cfg.Host, evalᴛ3, cn.cfg.Database);

                error err = default;
                (cn.c, err) = dial(ctx, c.dialer, cn.cfg);
                if (app(err, cfg)) {
                    continue;
                }

                err = cn.ssl(cn.cfg, mode);
                if (err != nil && mode == SSLModePrefer) {
                    mode = SSLModeDisable;
                    goto restartHost;
                }
                if (app(err, cfg)) {
                    if (cn.c != nil) {
                        _ = cn.c.Close();
                    }
                    continue;
                }

                cn.buf = bufio.NewReader(net_ConnᴠReader.ᐧFrom(cn.c));
                err = cn.startup(cn.cfg);
                if (err != nil && mode == SSLModeAllow) {
                    mode = SSLModeRequire;
                    goto restartHost;
                }
                if (app(err, cfg)) {
                    _ = cn.c.Close();
                    continue;
                }

                if (cn.cfg.ConnectTimeout > 0) {
                    var errΔ1 = cn.c.SetDeadline(new time.Time());
                    if (app(errΔ1, cfg)) {
                        _ = cn.c.Close();
                        continue;
                    }
                }

                err = cn.checkTSA(tsa);
                if (app(err, cfg)) {
                    _ = cn.c.Close();
                    continue;
                }

                return (cn, default);
            }
        }

        if (c.cfg.TargetSessionAttrs == TargetSessionAttrsPreferStandby) {
            tsa = TargetSessionAttrsAny;
            goto restartAll;
        }

        if (len(c.cfg.Multi) == 0) {
            return (default, errors.Unwrap(errs[0]));
        }
        return (default, fmt.Errorf("pq: could not connect to any of the hosts:\n%w"u8, errors.Join(errs.ꓸꓸꓸ)));
    }
}

internal static (bool, error) getBool⁔(/*this*/ ж<conn> Ꮡcn, @string query) { GoFrame ᒐ = default; try {
    var (res, err) = Ꮡcn.simpleQuery(query);
    if (err != nil) {
        return (false, err);
    }
    var resʗ1 = res;
    defer(() => resʗ1.Close(), ref ᒐ);

    var v = new slice<driverꓸValue>(1);
    err = res.Next(v);
    if (err != nil) {
        return (false, err);
    }

    switch (v[0].type()) {
    default: {
        var vv = v[0];
        return (false, fmt.Errorf("parseBool: unknown type %T: %[1]v"u8, v[0]));
    }
    case bool vv: {
        return (vv, default);
    }
    case @string vv: {
        (vv, var ok) = v[0]._<@string>(ᐧ);
        if (!ok) {
            return (false, err);
        }
        return (vv == "on"u8, default);
    }}
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error checkTSA⁔(/*this*/ ж<conn> Ꮡcn, TargetSessionAttrs tsa) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    Func<(bool, error)> geths = [GoFunc("(*conn).checkTSA.func1")] () => {
        bool hs = default;
        error err = default;
        hs = Ꮡcn.Value.parameterStatus.inHotStandby.Bool;
        if (!Ꮡcn.Value.parameterStatus.inHotStandby.Valid) {
            (hs, err) = Ꮡcn.getBool("select pg_catalog.pg_is_in_recovery()");
        }
        return (hs, err);
    };
    Func<(bool, error)> getro = [GoFunc("(*conn).checkTSA.func2")] () => {
        bool ro = default;
        error err = default;
        ro = Ꮡcn.Value.parameterStatus.defaultTransactionReadOnly.Bool;
        if (!Ꮡcn.Value.parameterStatus.defaultTransactionReadOnly.Valid) {
            (ro, err) = Ꮡcn.getBool("show transaction_read_only");
        }
        return (ro, err);
    };

    switch (ᐧ) {
    default: {
        throw panic("unreachable");
        break;
    }
    case {} when tsa == (TargetSessionAttrs)(""u8) || tsa == TargetSessionAttrsAny: {
        return default;
    }
    case {} when tsa == TargetSessionAttrsReadWrite || tsa == TargetSessionAttrsReadOnly: {
        var (@readonly, err) = getro();
        if (err != nil) {
            return err;
        }
        if (!cn.parameterStatus.defaultTransactionReadOnly.Valid) {
            error errΔ1 = default;
            (@readonly, errΔ1) = Ꮡcn.getBool("show transaction_read_only");
            if (errΔ1 != nil) {
                return errΔ1;
            }
        }
        switch (ᐧ) {
        case {} when tsa == TargetSessionAttrsReadOnly && !@readonly: {
            return errors.New("session is not read-only");
        }
        case {} when tsa == TargetSessionAttrsReadWrite: {
            if (@readonly) {
                return errors.New("session is read-only");
            }
            var (hs, errΔ3) = geths();
            if (errΔ3 != nil) {
                return errΔ3;
            }
            if (hs) {
                return errors.New("server is in hot standby mode");
            }
            return default;
        }
        default: {
            return default;
        }}

        break;
    }
    case {} when tsa == TargetSessionAttrsPrimary || tsa == TargetSessionAttrsStandby || tsa == TargetSessionAttrsPreferStandby: {
        var (hs, err) = geths();
        if (err != nil) {
            return err;
        }
        switch (ᐧ) {
        case {} when (tsa == TargetSessionAttrsStandby || tsa == TargetSessionAttrsPreferStandby) && !hs: {
            return errors.New("server is not in hot standby mode");
        }
        case {} when tsa == TargetSessionAttrsPrimary && hs: {
            return errors.New("server is in hot standby mode");
        }
        default: {
            return default;
        }}

        break;
    }}

}

internal static (net.Conn, error) dial(context.Context ctx, Dialer d, Config cfg) { GoFrame ᒐ = default; try {
    var (network, address) = cfg.network();

    if (cfg.ConnectTimeout > 0) {
        time.Time deadline = time.Now().Add(cfg.ConnectTimeout);
        net.Conn conn = default;
        error err = default;
        {
            var (dctx, ok) = d._<DialerContext>(ᐧ); if (ok) {
                var (ctxΔ1, cancel) = context.WithTimeout(ctx, cfg.ConnectTimeout);
                var cancelʗ1 = cancel;
                defer(() => cancelʗ1(), ref ᒐ);
                (conn, err) = dctx.DialContext(ctxΔ1, network, address);
            } else {
                (conn, err) = d.DialTimeout(network, address, cfg.ConnectTimeout);
            }
        }
        if (err != nil) {
            return (default, err);
        }
        err = conn.SetDeadline(deadline);
        return (conn, err);
    }
    {
        var (dctx, ok) = d._<DialerContext>(ᐧ); if (ok) {
            return dctx.DialContext(ctx, network, address);
        }
    }
    return d.Dial(network, address);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static bool isInTransaction⁔(/*this*/ ref conn cn) {
    return cn.txnStatus == txnStatusIdleInTransaction || cn.txnStatus == txnStatusInFailedTransaction;
}

internal static error checkIsInTransaction⁔(/*this*/ ж<conn> Ꮡcn, bool intxn) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    if (cn.isInTransaction() != intxn) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("pq: unexpected transaction status %v"u8, cn.txnStatus);
    }
    return default;
}

internal static (driver.Tx, error err) Begin⁔(/*this*/ ж<conn> Ꮡcn) {
    return Ꮡcn.begin("");
}

internal static (driver.Tx, error err) begin⁔(/*this*/ ж<conn> Ꮡcn, @string mode) {
    error err = default;
    ref var cn = ref Ꮡcn.DerefOrNull();

    var errΔ1 = Ꮡcn.Ꮡerr.get(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    var errΔ2 = Ꮡcn.checkIsInTransaction(false); if (errΔ2 != nil) {
        return (default, errΔ2);
    }

    (_, var commandTag, err) = Ꮡcn.simpleExec("BEGIN"u8 + mode);
    if (err != nil) {
        return (default, Ꮡcn.handleError(err));
    }
    if (commandTag != "BEGIN"u8) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return (default, fmt.Errorf("unexpected command tag %s"u8, commandTag));
    }
    if (cn.txnStatus != txnStatusIdleInTransaction) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return (default, fmt.Errorf("unexpected transaction status %v"u8, cn.txnStatus));
    }
    return (new connжTx(Ꮡcn), default);
}

internal static partial void closeTxn⁔(/*this*/ ref conn cn) {
    var finish = cn.txnFinish; if (finish != nil) {
        finish();
    }
}

internal static error Commit⁔(/*this*/ ж<conn> Ꮡcn) { GoFrame ᒐ = default; try {
    ref var cn = ref Ꮡcn.DerefOrNull();

    defer(Ꮡcn.closeTxn, ref ᒐ);
    var errΔ1 = Ꮡcn.Ꮡerr.get(); if (errΔ1 != nil) {
        return errΔ1;
    }
    var errΔ2 = Ꮡcn.checkIsInTransaction(true); if (errΔ2 != nil) {
        return errΔ2;
    }

    if (cn.txnStatus == txnStatusInFailedTransaction) {
        var errΔ3 = Ꮡcn.rollback(); if (errΔ3 != nil) {
            return errΔ3;
        }
        return ErrInFailedTransaction;
    }

    var (_, commandTag, err) = Ꮡcn.simpleExec("COMMIT");
    if (err != nil) {
        if (cn.isInTransaction()) {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        }
        return Ꮡcn.handleError(err);
    }
    if (commandTag != "COMMIT"u8) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("unexpected command tag %s"u8, commandTag);
    }
    return Ꮡcn.checkIsInTransaction(false);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error Rollback⁔(/*this*/ ж<conn> Ꮡcn) { GoFrame ᒐ = default; try {
    defer(Ꮡcn.closeTxn, ref ᒐ);
    var errΔ1 = Ꮡcn.Ꮡerr.get(); if (errΔ1 != nil) {
        return errΔ1;
    }

    var err = Ꮡcn.rollback();
    if (err != nil) {
        return Ꮡcn.handleError(err);
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error /*err*/ rollback⁔(/*this*/ ж<conn> Ꮡcn) {
    error err = default;
    ref var cn = ref Ꮡcn.DerefOrNull();

    var errΔ1 = Ꮡcn.checkIsInTransaction(true); if (errΔ1 != nil) {
        return errΔ1;
    }

    (_, var commandTag, err) = Ꮡcn.simpleExec("ROLLBACK");
    if (err != nil) {
        if (cn.isInTransaction()) {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        }
        return err;
    }
    if (commandTag != "ROLLBACK"u8) {
        return fmt.Errorf("unexpected command tag %s"u8, commandTag);
    }
    return Ꮡcn.checkIsInTransaction(false);
}

internal static @string gname⁔(/*this*/ ref conn cn) {
    cn.namei++;
    return strconv.FormatInt((int64)cn.namei, 10);
}

internal static (driver.Result res, @string commandTag, error resErr) simpleExec⁔(/*this*/ ж<conn> Ꮡcn, @string q) { driver.Result res = default; @string commandTag = default; error resErr = default; GoFrame ᒐ = default; try {
    ref var cn = ref Ꮡcn.DerefOrNull();

    if (debugProto) {
        fmt.Fprintln(new os.FileжWriter(os.Stderr), "         START conn.simpleExec");
        defer(ᴛ1 => fmt.Fprintln(ᴛ1, "         END conn.simpleExec"), new os.FileжWriter(os.Stderr), ref ᒐ);
    }

    var b = cn.writeBuf(proto.Query);
    b.@string(q);
    var err = cn.send(b);
    if (err != nil) {
        (res, commandTag, resErr) = (default, "", err); goto ᒐdone;
    }

    for (;;) {
        var (t, r, errΔ1) = Ꮡcn.recv1();
        if (errΔ1 != nil) {
            (res, commandTag, resErr) = (default, "", errΔ1); goto ᒐdone;
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.CommandComplete: {
            (res, commandTag, errΔ1) = Ꮡcn.parseComplete(r.@string());
            if (errΔ1 != nil) {
                (res, commandTag, resErr) = (default, "", errΔ1); goto ᒐdone;
            }
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            cn.processReadyForQuery(r);
            if (res == nil && resErr == nil) {
                resErr = errUnexpectedReady;
            }
            goto ᒐdone;
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            resErr = new Errorжerror(parseError(r, q));
            break;
        }
        case var ᴛ when ᴛ == proto.EmptyQueryResponse: {
            res = emptyRows;
            break;
        }
        case var ᴛ when ᴛ == proto.RowDescription || ᴛ == proto.DataRow: {
            break;
        }
        default: {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
            (res, commandTag, resErr) = (default, "", fmt.Errorf("pq: unknown response for simple query: %q"u8, t)); goto ᒐdone;
        }}

    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (res, commandTag, resErr); }

internal static (ж<rows>, error) simpleQuery⁔(/*this*/ ж<conn> Ꮡcn, @string q) { GoFrame ᒐ = default; try {
    ref var cn = ref Ꮡcn.DerefOrNull();

    if (debugProto) {
        fmt.Fprintln(new os.FileжWriter(os.Stderr), "         START conn.simpleQuery");
        defer(ᴛ1 => fmt.Fprintln(ᴛ1, "         END conn.simpleQuery"), new os.FileжWriter(os.Stderr), ref ᒐ);
    }

    var b = cn.writeBuf(proto.Query);
    b.@string(q);
    var err = cn.send(b);
    if (err != nil) {
        return (default, Ꮡcn.handleError(err, q));
    }

    ж<rows> res = default;
    error resErr = default;
    for (;;) {
        var (t, r, errΔ1) = Ꮡcn.recv1();
        if (errΔ1 != nil) {
            return (default, Ꮡcn.handleError(errΔ1, q));
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.CommandComplete || ᴛ == proto.EmptyQueryResponse: {
            if (resErr != nil) {
                Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
                return (default, fmt.Errorf("pq: unexpected message %q in simple query execution"u8, t));
            }
            if (res == nil) {
                res = Ꮡ(new rows(cn: Ꮡcn));
            }
            if (t == proto.CommandComplete) {
                (res.result, res.tag, errΔ1) = Ꮡcn.parseComplete(r.@string());
                if (errΔ1 != nil) {
                    return (default, Ꮡcn.handleError(errΔ1, q));
                }
                if (res.colNames != nil) {
                    return (res, Ꮡcn.handleError(resErr, q));
                }
            }
            res.done = true;
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            cn.processReadyForQuery(r);
            if (errΔ1 == nil && res == nil) {
                res = Ꮡ(new rows(done: true));
            }
            return (res, Ꮡcn.handleError(resErr, q));
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            res = default;
            resErr = new Errorжerror(parseError(r, q));
            break;
        }
        case var ᴛ when ᴛ == proto.DataRow: {
            if (res == nil) {
                Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
                return (default, fmt.Errorf("pq: unexpected DataRow in simple query execution"u8));
            }
            return (res, Ꮡcn.saveMessage(t, r));
        }
        case var ᴛ when ᴛ == proto.RowDescription: {
            res = Ꮡ(new rows(cn: Ꮡcn, rowsHeader: parsePortalRowDescribe(r)));
            break;
        }
        default: {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
            return (default, fmt.Errorf("pq: unknown response for simple query: %q"u8, t));
        }}

    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (slice<format> colFmts, slice<byte> colFmtData, error) decideColumnFormats(slice<fieldDesc> colTyps, bool forceText) {
    slice<format> colFmts = default;
    slice<byte> colFmtData = default;

    if (len(colTyps) == 0) {
        return (default, colFmtDataAllText, default);
    }

    colFmts = new slice<format>(len(colTyps));
    if (forceText) {
        return (colFmts, colFmtDataAllText, default);
    }

    var allBinary = true;
    var allText = true;
    foreach (var (i, t) in range(colTyps)) {
        var exprᴛ1 = t.OID;
        var matchᴛ1 = false;
        if (exprᴛ1 == oid.T_bytea) { matchᴛ1 = true;
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && exprᴛ1 == oid.T_int8) { matchᴛ1 = true;
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && exprᴛ1 == oid.T_int4) { matchᴛ1 = true;
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && exprᴛ1 == oid.T_int2) { matchᴛ1 = true;
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && exprᴛ1 == oid.T_uuid) {
            colFmts[i] = formatBinary;
            allText = false;
        }
        else if (!matchᴛ1) { /* default: */
            allBinary = false;
        }

    }

    if (allBinary) {
        return (colFmts, colFmtDataAllBinary, default);
    } else if (allText) {
        return (colFmts, colFmtDataAllText, default);
    } else {
        colFmtData = new slice<byte>(2 + len(colFmts) * 2);
        if (len(colFmts) > math.MaxUint16) {
            return (default, default, fmt.Errorf("pq: too many columns (%d > math.MaxUint16)"u8, len(colFmts)));
        }
        binary.BigEndian.PutUint16(colFmtData, (uint16)len(colFmts));
        foreach (var (i, v) in range(colFmts)) {
            binary.BigEndian.PutUint16(colFmtData.slice(2 + i * 2), (uint16)v);
        }
        return (colFmts, colFmtData, default);
    }
}

internal static (ж<stmt>, error) prepareTo⁔(/*this*/ ж<conn> Ꮡcn, @string q, @string stmtName) { GoFrame ᒐ = default; try {
    ref var cn = ref Ꮡcn.DerefOrNull();

    if (debugProto) {
        fmt.Fprintln(new os.FileжWriter(os.Stderr), "         START conn.prepareTo");
        defer(ᴛ1 => fmt.Fprintln(ᴛ1, "         END conn.prepareTo"), new os.FileжWriter(os.Stderr), ref ᒐ);
    }

    var st = Ꮡ(new stmt(cn: Ꮡcn, name: stmtName));

    var b = cn.writeBuf(proto.Parse);
    b.@string(st.name);
    b.@string(q);
    b.int16(0);

    b.next(proto.Describe);
    b.@byte(proto.Sync);
    b.@string(st.name);

    b.next(proto.Sync);
    var err = cn.send(b);
    if (err != nil) {
        return (default, err);
    }

    err = Ꮡcn.readParseResponse();
    if (err != nil) {
        return (default, err);
    }
    (st.paramTyps, st.colNames, st.colTyps, err) = Ꮡcn.readStatementDescribeResponse();
    if (err != nil) {
        return (default, err);
    }
    (st.colFmts, st.colFmtData, err) = decideColumnFormats(st.colTyps, cn.cfg.DisablePreparedBinaryResult);
    if (err != nil) {
        return (default, err);
    }

    err = Ꮡcn.readReadyForQuery();
    if (err != nil) {
        return (default, err);
    }
    return (st, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (driver.Stmt, error) Prepare⁔(/*this*/ ж<conn> Ꮡcn, @string q) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    var errΔ1 = Ꮡcn.Ꮡerr.get(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }

    if (pqsql.StartsWithCopy(q)) {
        var (sΔ1, errΔ2) = Ꮡcn.prepareCopyIn(q);
        if (errΔ2 == nil) {
            Ꮡcn.ᏑinProgress.Store(true);
        }
        return (sΔ1, Ꮡcn.handleError(errΔ2, q));
    }
    var (s, err) = Ꮡcn.prepareTo(q, cn.gname());
    if (err != nil) {
        return (default, Ꮡcn.handleError(err, q));
    }
    return (new stmtжStmt(s), default);
}

internal static partial error Close⁔(/*this*/ ж<conn> Ꮡcn) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    var err = cn.sendSimpleMessage(proto.Terminate);
    if (err != nil) {
        _ = cn.c.Close();
        return Ꮡcn.handleError(err);
    }
    return cn.c.Close();
}

internal static slice<driver.NamedValue> toNamedValue(slice<driverꓸValue> v) {
    var v2 = new slice<driver.NamedValue>(len(v));
    foreach (var i in range(len(v))) {
        v2[i] = new driver.NamedValue(Ordinal: i + 1, Value: v[i]);
    }
    return v2;
}

internal partial interface CheckNamedValue_type /*dyn*/ {
    (slice<byte>, error) BinaryValue();
}

internal static error CheckNamedValue⁔(/*this*/ ref conn cn, ж<driver.NamedValue> Ꮡnv) {
    ref var nv = ref Ꮡnv.DerefOrNull();

    if (cn.cfg.BinaryParameters) {
        var (bin, ok) = nv.Value._<CheckNamedValue_type>(ᐧ); if (ok) {
            error err = default;
            (nv.Value, err) = bin.BinaryValue();
            return err;
        }
    }

    if (nv.Value._<driver.Valuer>(out _)) {
        return driver.ErrSkip;
    }

    var v = reflect.ValueOf(nv.Value);
    if (!v.IsValid()) {
        return driver.ErrSkip;
    }
    var t = v.Type();
    while (t.Kind() == reflect.Pointer) {
        (t, v) = (t.Elem(), v.Elem());
    }

    if (t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8) {
        return driver.ErrSkip;
    }

    switch (v.Kind()) {
    default: {
        return driver.ErrSkip;
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        error err = default;
        (nv.Value, err) = Array(v.Interface()).Value();
        return err;
    }
    case var ᴛ when ᴛ == reflect.Uint64: {
        var value = v.Uint();
        if (value >= math.MaxInt64) {
            nv.Value = strconv.FormatUint(value, 10);
        } else {
            nv.Value = (int64)value;
        }
        return default;
    }}

}

internal static (driver.Rows, error) Query⁔(/*this*/ ж<conn> Ꮡcn, @string query, slice<driverꓸValue> args) {
    var (ᴛ3, ᴛ4) = Ꮡcn.query(query, toNamedValue(args));
    return (new rowsжRows(ᴛ3), ᴛ4);
}

internal static (ж<rows>, error) query⁔(/*this*/ ж<conn> Ꮡcn, @string query, slice<driver.NamedValue> args) { GoFrame ᒐ = default; try {
    ref var cn = ref Ꮡcn.DerefOrNull();

    if (debugProto) {
        fmt.Fprintln(new os.FileжWriter(os.Stderr), "         START conn.query");
        defer(ᴛ1 => fmt.Fprintln(ᴛ1, "         END conn.query"), new os.FileжWriter(os.Stderr), ref ᒐ);
    }
    var errΔ1 = Ꮡcn.Ꮡerr.get(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    if (!Ꮡcn.ᏑinProgress.CompareAndSwap(false, true)) {
        return (default, errQueryInProgress);
    }

    if (len(args) == 0) {
        return Ꮡcn.simpleQuery(query);
    }

    if (cn.cfg.BinaryParameters) {
        var errΔ2 = cn.sendBinaryModeQuery(query, args);
        if (errΔ2 != nil) {
            return (default, Ꮡcn.handleError(errΔ2, query));
        }
        errΔ2 = Ꮡcn.readParseResponse();
        if (errΔ2 != nil) {
            return (default, Ꮡcn.handleError(errΔ2, query));
        }
        errΔ2 = Ꮡcn.readBindResponse();
        if (errΔ2 != nil) {
            return (default, Ꮡcn.handleError(errΔ2, query));
        }

        var rows = Ꮡ(new rows(cn: Ꮡcn));
        (rows.rowsHeader, errΔ2) = Ꮡcn.readPortalDescribeResponse();
        if (errΔ2 != nil) {
            return (default, Ꮡcn.handleError(errΔ2, query));
        }
        errΔ2 = Ꮡcn.postExecuteWorkaround();
        if (errΔ2 != nil) {
            return (default, Ꮡcn.handleError(errΔ2, query));
        }
        return (rows, default);
    }

    var (st, err) = Ꮡcn.prepareTo(query, "");
    if (err != nil) {
        return (default, Ꮡcn.handleError(err, query));
    }
    err = st.exec(args);
    if (err != nil) {
        return (default, Ꮡcn.handleError(err, query));
    }
    return (Ꮡ(new rows(
        cn: Ꮡcn,
        rowsHeader: st.rowsHeader
    )), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (driver.Result, error) Exec⁔(/*this*/ ж<conn> Ꮡcn, @string query, slice<driverꓸValue> args) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    var errΔ1 = Ꮡcn.Ꮡerr.get(); if (errΔ1 != nil) {
        return (default, errΔ1);
    }
    if (!Ꮡcn.ᏑinProgress.CompareAndSwap(false, true)) {
        return (default, errQueryInProgress);
    }

    if (len(args) == 0) {
        var (rΔ1, _, errΔ2) = Ꮡcn.simpleExec(query);
        return (rΔ1, Ꮡcn.handleError(errΔ2, query));
    }

    if (cn.cfg.BinaryParameters) {
        var errΔ3 = cn.sendBinaryModeQuery(query, toNamedValue(args));
        if (errΔ3 != nil) {
            return (default, Ꮡcn.handleError(errΔ3, query));
        }
        errΔ3 = Ꮡcn.readParseResponse();
        if (errΔ3 != nil) {
            return (default, Ꮡcn.handleError(errΔ3, query));
        }
        errΔ3 = Ꮡcn.readBindResponse();
        if (errΔ3 != nil) {
            return (default, Ꮡcn.handleError(errΔ3, query));
        }

        (_, errΔ3) = Ꮡcn.readPortalDescribeResponse();
        if (errΔ3 != nil) {
            return (default, Ꮡcn.handleError(errΔ3, query));
        }
        errΔ3 = Ꮡcn.postExecuteWorkaround();
        if (errΔ3 != nil) {
            return (default, Ꮡcn.handleError(errΔ3, query));
        }
        (var res, _, errΔ3) = Ꮡcn.readExecuteResponse("Execute");
        return (res, Ꮡcn.handleError(errΔ3, query));
    }

    var (st, err) = Ꮡcn.prepareTo(query, "");
    if (err != nil) {
        return (default, Ꮡcn.handleError(err, query));
    }
    (var r, err) = st.Exec(args);
    if (err != nil) {
        return (default, Ꮡcn.handleError(err, query));
    }
    return (r, default);
}

partial struct safeRetryError {
    public error Err;
}

internal static partial @string Error⁔(/*this*/ ref safeRetryError se) { return se.Err.Error(); }

internal static error send⁔(/*this*/ ref conn cn, ж<writeBuf> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    if (debugProto) {
        var w = m.wrap();
        while (len(w) > 0) {
            var c = (proto.RequestCode)w[0];
            nint l = (nint)binary.BigEndian.Uint32(w[1..5]) - 4;
            fmt.Fprintf(new os.FileжWriter(os.Stderr), "CLIENT → %-20s %5d  %q\n"u8, c, l, w.slice(5, l + 5));
            w = w.slice(l + 5);
        }
    }

    var evalᴛ1 = m.wrap();
    var (n, err) = cn.c.Write(evalᴛ1);
    if (err != nil && n == 0) {
        err = new safeRetryErrorжerror(Ꮡ(new safeRetryError(Err: err)));
    }
    return err;
}

internal static partial error sendStartupPacket⁔(/*this*/ ref conn cn, ж<writeBuf> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    if (debugProto) {
        var w = m.wrap();
        var evalᴛ1 = w[1..5];
        var evalᴛ2 = binary.BigEndian.Uint32(evalᴛ1);
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "CLIENT → %-20s %5d  %q\n"u8, "Startup", (nint)evalᴛ2 - 4, w[5..]);
    }
    var evalᴛ3 = m.wrap();
    var (_, err) = cn.c.Write((evalᴛ3)[1..]);
    return err;
}

internal static partial error sendSimpleMessage⁔(/*this*/ ref conn cn, proto.RequestCode typ) {
    if (debugProto) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "CLIENT → %-20s %5d  %q\n"u8, typ, (nint)0, slice<byte>([]));
    }
    var (_, err) = cn.c.Write([(byte)typ, (byte)'\x00', (byte)'\x00', (byte)'\x00', (byte)'\x04']);
    return err;
}

internal static error saveMessage⁔(/*this*/ ж<conn> Ꮡcn, proto.ResponseCode typ, ж<readBuf> Ꮡbuf) {
    ref var cn = ref Ꮡcn.DerefOrNull();
    ref var buf = ref Ꮡbuf.DerefOrNull();

    if (cn.saveMessageType != 0) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("unexpected saveMessageType %d"u8, cn.saveMessageType);
    }
    cn.saveMessageType = typ;
    cn.saveMessageBuffer = buf;
    return default;
}

internal static (proto.ResponseCode, error) recvMessage⁔(/*this*/ ж<conn> Ꮡcn, ж<readBuf> Ꮡr) {
    ref var cn = ref Ꮡcn.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    if (cn.saveMessageType != 0) {
        var tΔ1 = cn.saveMessageType;
        r = cn.saveMessageBuffer;
        cn.saveMessageType = 0;
        cn.saveMessageBuffer = default;
        return (tΔ1, default);
    }

    var x = cn.scratch[..5];
    var (_, err) = io.ReadFull(new bufio_ReaderжReader(cn.buf), x);
    if (err != nil) {
        return (0, err);
    }

    var t = (proto.ResponseCode)x[0];
    nint n = (nint)binary.BigEndian.Uint32(x[1..]) - 4;

    if (t == proto.ReadyForQuery) {
        Ꮡcn.ᏑinProgress.Store(false);
    }

    if (t == proto.ErrorResponse && (n < 4 || n > proto.MaxErrlen)) {
        var (msg, _) = cn.buf.ReadString((byte)'\x00');
        var evalᴛ1 = x[1..];
        var evalᴛ2 = strings.TrimSuffix(msg, "\x00");
        return (0, fmt.Errorf("pq: server error: %s%s"u8, (@string)(evalᴛ1), evalᴛ2));
    }

    slice<byte> y = default;
    if (n <= len(cn.scratch)) {
        y = cn.scratch.slice(0, n);
    } else {
        y = new slice<byte>(n);
    }
    (_, err) = io.ReadFull(new bufio_ReaderжReader(cn.buf), y);
    if (err != nil) {
        return (0, err);
    }
    r = y;
    if (debugProto) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "SERVER ← %-20s %5d  %q\n"u8, t, n, y);
    }
    return (t, default);
}

internal static (proto.ResponseCode, ж<readBuf>, error) recv⁔(/*this*/ ж<conn> Ꮡcn) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    for (;;) {
        var r = @new<readBuf>();
        var (t, err) = Ꮡcn.recvMessage(r);
        if (err != nil) {
            return (0, default, err);
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            return (0, default, new Errorжerror(parseError(r, "")));
        }
        case var ᴛ when ᴛ == proto.NoticeResponse: {
            {
                var n = cn.noticeHandler; if (n != nil) {
                    n(parseError(r, ""));
                }
            }
            break;
        }
        case var ᴛ when ᴛ == proto.NotificationResponse: {
            {
                var n = cn.notificationHandler; if (n != nil) {
                    n(recvNotification(r));
                }
            }
            break;
        }
        default: {
            return (t, r, default);
        }}

    }
}

internal static (proto.ResponseCode, error) recv1Buf⁔(/*this*/ ж<conn> Ꮡcn, ж<readBuf> r) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    for (;;) {
        var (t, err) = Ꮡcn.recvMessage(r);
        if (err != nil) {
            return (0, err);
        }

        switch (t) {
        case var ᴛ when ᴛ == proto.NotificationResponse: {
            {
                var n = cn.notificationHandler; if (n != nil) {
                    n(recvNotification(r));
                }
            }
            break;
        }
        case var ᴛ when ᴛ == proto.NoticeResponse: {
            {
                var n = cn.noticeHandler; if (n != nil) {
                    n(parseError(r, ""));
                }
            }
            break;
        }
        case var ᴛ when ᴛ == proto.ParameterStatus: {
            cn.processParameterStatus(r);
            break;
        }
        default: {
            return (t, default);
        }}

    }
}

internal static (proto.ResponseCode, ж<readBuf>, error) recv1⁔(/*this*/ ж<conn> Ꮡcn) {
    var r = @new<readBuf>();
    var (t, err) = Ꮡcn.recv1Buf(r);
    if (err != nil) {
        return (0, default, err);
    }
    return (t, r, default);
}

internal static partial error ssl⁔(/*this*/ ref conn cn, Config cfg, SSLMode mode) {
    var (upgrade, err) = ssl(cfg, mode);
    if (err != nil) {
        return err;
    }
    if (upgrade == nil) {
        return default;
    }

    if (cfg.SSLNegotiation != SSLNegotiationDirect) {
        var w = cn.writeBuf(0);
        w.int32(proto.NegotiateSSLCode);
        err = cn.sendStartupPacket(w); if (err != nil) {
            return err;
        }

        var b = cn.scratch[..1];
        (_, err) = io.ReadFull(net_ConnᴠReader.ᐧFrom(cn.c), b);
        if (err != nil) {
            return err;
        }

        if (b[0] != 'S') {
            return ErrSSLNotSupported;
        }
    }

    (cn.c, err) = upgrade(cn.c);
    return err;
}

internal static error startup⁔(/*this*/ ж<conn> Ꮡcn, Config cfg) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    var w = cn.writeBuf(0);
    w.int32(cfg.MaxProtocolVersion.proto());

    if (cfg.User != ""u8) {
        w.@string("user");
        w.@string(cfg.User);
    }
    if (cfg.Database != ""u8) {
        w.@string("database");
        w.@string(cfg.Database);
    }
    if (cfg.Options != ""u8) {
        w.@string("options");
        w.@string(cfg.Options);
    }
    if (cfg.ApplicationName != ""u8) {
        w.@string("application_name");
        w.@string(cfg.ApplicationName);
    }
    if (cfg.ClientEncoding != ""u8) {
        w.@string("client_encoding");
        w.@string(cfg.ClientEncoding);
    }
    if (cfg.Datestyle != ""u8) {
        w.@string("datestyle");
        w.@string(cfg.Datestyle);
    }
    foreach (var (k, v) in cfg.Runtime) {
        w.@string(k);
        w.@string(v);
    }

    w.@string("");
    {
        var err = cn.sendStartupPacket(w); if (err != nil) {
            return err;
        }
    }

    for (;;) {
        var (t, r, err) = Ꮡcn.recv();
        if (err != nil) {
            return err;
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.BackendKeyData: {
            cn.pid = r.int32();
            if (len(r.ValueSlot) > 256) {
                return fmt.Errorf("pq: cancellation key longer than 256 bytes: %d bytes"u8, len(r.ValueSlot));
            }
            cn.secretKey = new slice<byte>(len(r.ValueSlot));
            copy(cn.secretKey, r.ValueSlot);
            break;
        }
        case var ᴛ when ᴛ == proto.ParameterStatus: {
            cn.processParameterStatus(r);
            break;
        }
        case var ᴛ when ᴛ == proto.AuthenticationRequest: {
            var errΔ2 = Ꮡcn.auth(r, cfg);
            if (errΔ2 != nil) {
                return errΔ2;
            }
            break;
        }
        case var ᴛ when ᴛ == proto.NegotiateProtocolVersion: {
            nint newestMinor = r.int32();
            nint serverVersion = (nint)((nint)(nint)((nint)proto.ProtocolVersion30 & (nint)unchecked((nint)0xFFFF0000L)) | newestMinor);
            if (serverVersion < cfg.MinProtocolVersion.proto()) {
                return fmt.Errorf("pq: protocol version mismatch: min_protocol_version=%s; server supports up to 3.%d"u8, cfg.MinProtocolVersion, newestMinor);
            }
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            cn.processReadyForQuery(r);
            return default;
        }
        default: {
            return fmt.Errorf("pq: unknown response for startup: %q"u8, t);
        }}

    }
}

internal static error auth⁔(/*this*/ ж<conn> Ꮡcn, ж<readBuf> Ꮡr, Config cfg) {
    ref var cn = ref Ꮡcn.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    var code = (proto.AuthCode)(int32)r.int32();
    switch (code) {
    default: {
        return fmt.Errorf("pq: unknown authentication response: %s"u8, code);
    }
    case var ᴛ when ᴛ == proto.AuthReqKrb4 || ᴛ == proto.AuthReqKrb5 || ᴛ == proto.AuthReqCrypt || ᴛ == proto.AuthReqSSPI: {
        return fmt.Errorf("pq: unsupported authentication method: %s"u8, code);
    }
    case var ᴛ when ᴛ == proto.AuthReqOk: {
        return default;
    }
    case var ᴛ when ᴛ == proto.AuthReqPassword: {
        var w = cn.writeBuf(proto.PasswordMessage);
        w.@string(cfg.Password);
        return cn.send(w);
    }
    case var ᴛ when ᴛ == proto.AuthReqMD5: {
        @string s = (@string)r.next(4);
        var w = cn.writeBuf(proto.PasswordMessage);
        w.@string("md5"u8 + md5s(md5s(cfg.Password + cfg.User) + s));
        return cn.send(w);
    }
    case var ᴛ when ᴛ == proto.AuthReqGSS: {
        if (newGss == nil) {
            return fmt.Errorf("pq: kerberos error: no GSSAPI provider registered (import github.com/lib/pq/auth/kerberos)"u8);
        }
        var (cli, err) = newGss();
        if (err != nil) {
            return fmt.Errorf("pq: kerberos error: %w"u8, err);
        }

        slice<byte> token = default;
        if (cfg.KrbSpn != ""u8) {
            (token, err) = cli.GetInitTokenFromSpn(cfg.KrbSpn);
        } else {
            @string service = "postgres";
            if (cfg.KrbSrvname != ""u8) {
                service = cfg.KrbSrvname;
            }
            (token, err) = cli.GetInitToken(cfg.Host, service);
        }
        if (err != nil) {
            return fmt.Errorf("pq: failed to get Kerberos ticket: %w"u8, err);
        }

        var w = cn.writeBuf(proto.GSSResponse);
        w.bytes(token);
        err = cn.send(w);
        if (err != nil) {
            return err;
        }

        cn.gss = cli;
        return default;
    }
    case var ᴛ when ᴛ == proto.AuthReqGSSCont: {
        if (cn.gss == nil) {
            return errors.New("pq: GSSAPI protocol error");
        }

        var (done, tokOut, err) = cn.gss.Continue((slice<byte>)(r));
        if (err == nil && !done) {
            var w = cn.writeBuf(proto.SASLInitialResponse);
            w.bytes(tokOut);
            err = cn.send(w);
            if (err != nil) {
                return err;
            }
        }

        return default;
    }
    case var ᴛ when ᴛ == proto.AuthReqSASL: {
        var sc = scram.NewClient(sha256.New, cfg.User, cfg.Password);
        sc.Step(default);
        if (sc.Err() != nil) {
            return fmt.Errorf("pq: SCRAM-SHA-256 error: %w"u8, sc.Err());
        }
        var scOut = sc.Out();

        var w = cn.writeBuf(proto.SASLResponse);
        w.@string("SCRAM-SHA-256");
        w.int32(len(scOut));
        w.bytes(scOut);
        var err = cn.send(w);
        if (err != nil) {
            return err;
        }

        (var t, var rΔ2, err) = Ꮡcn.recv();
        if (err != nil) {
            return err;
        }
        if (t != proto.AuthenticationRequest) {
            return fmt.Errorf("pq: unexpected password response: %q"u8, t);
        }

        if (rΔ2.int32() != (nint)proto.AuthReqSASLCont) {
            return fmt.Errorf("pq: unexpected authentication response: %q"u8, t);
        }

        var nextStep = rΔ2.next(len(rΔ2.ValueSlot));
        sc.Step(nextStep);
        if (sc.Err() != nil) {
            return fmt.Errorf("pq: SCRAM-SHA-256 error: %w"u8, sc.Err());
        }

        scOut = sc.Out();
        w = cn.writeBuf(proto.SASLResponse);
        w.bytes(scOut);
        err = cn.send(w);
        if (err != nil) {
            return err;
        }

        (t, rΔ2, err) = Ꮡcn.recv();
        if (err != nil) {
            return err;
        }
        if (t != proto.AuthenticationRequest) {
            return fmt.Errorf("pq: unexpected password response: %q"u8, t);
        }

        if (rΔ2.int32() != (nint)proto.AuthReqSASLFin) {
            return fmt.Errorf("pq: unexpected authentication response: %q"u8, t);
        }

        nextStep = rΔ2.next(len(rΔ2.ValueSlot));
        sc.Step(nextStep);
        if (sc.Err() != nil) {
            return fmt.Errorf("pq: SCRAM-SHA-256 error: %w"u8, sc.Err());
        }

        return default;
    }}

}

internal static (driver.Result, @string, error) parseComplete⁔(/*this*/ ж<conn> Ꮡcn, @string commandTag) {
    var commandsWithAffectedRows = slice<@string>([
        "SELECT ",
        "UPDATE ",
        "DELETE ",
        "FETCH ",
        "MOVE ",
        "COPY "
    ]);

    ж<@string> affectedRows = default;
    foreach (var (_, tag) in range(commandsWithAffectedRows)) {
        if (strings.HasPrefix(commandTag, tag)) {
            ref var t = ref heap<@string>(commandTag.slice(len(tag)), out var Ꮡt);
            affectedRows = Ꮡt;
            commandTag = tag.slice(0, len(tag) - 1);
            break;
        }
    }
    if (affectedRows == nil && strings.HasPrefix(commandTag, "INSERT ")) {
        var parts = strings.Split(commandTag, " ");
        if (len(parts) != 3) {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
            return (default, "", fmt.Errorf("pq: unexpected INSERT command tag %s"u8, commandTag));
        }
        affectedRows = Ꮡ(parts, len(parts) - 1);
        commandTag = "INSERT";
    }
    if (affectedRows == nil) {
        return (((driver.RowsAffected)0), commandTag, default);
    }
    var (n, err) = strconv.ParseInt(affectedRows.Value, 10, 64);
    if (err != nil) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return (default, "", fmt.Errorf("pq: could not parse commandTag: %w"u8, err));
    }
    return (((driver.RowsAffected)n), commandTag, default);
}

internal static partial @string md5s(@string s) {
    var h = md5.New();
    h.Write(slice<byte>(s));
    return fmt.Sprintf("%x"u8, h.Sum(default));
}

internal static error sendBinaryParameters⁔(/*this*/ ref conn cn, ж<writeBuf> Ꮡb, slice<driver.NamedValue> args) {
    ref var b = ref Ꮡb.DerefOrNull();

    slice<nint> paramFormats = default;
    foreach (var (i, x) in range(args)) {
        var (_, ok) = x.Value._<slice<byte>>(ᐧ);
        if (ok) {
            if (paramFormats == nil) {
                paramFormats = new slice<nint>(len(args));
            }
            paramFormats[i] = 1;
        }
    }
    if (paramFormats == nil) {
        b.int16(0);
    } else {
        b.int16(len(paramFormats));
        foreach (var (_, x) in range(paramFormats)) {
            b.int16(x);
        }
    }

    b.int16(len(args));
    foreach (var (_, x) in range(args)) {
        if (x.Value == nil) {
            b.int32(-1);
        } else if (x.Value._<slice<byte>>(ᐧ) is var (xx, ok) && ok && xx == nil) {
            b.int32(-1);
        } else {
            var (datum, err) = binaryEncode(x.Value);
            if (err != nil) {
                return err;
            }
            b.int32(len(datum));
            b.bytes(datum);
        }
    }
    return default;
}

internal static error sendBinaryModeQuery⁔(/*this*/ ref conn cn, @string query, slice<driver.NamedValue> args) {
    if (len(args) >= 65536) {
        return fmt.Errorf("pq: got %d parameters but PostgreSQL only supports 65535 parameters"u8, len(args));
    }

    var b = cn.writeBuf(proto.Parse);
    b.@byte(0);
    b.@string(query);
    b.int16(0);

    b.next(proto.Bind);
    b.int16(0);
    var err = cn.sendBinaryParameters(b, args);
    if (err != nil) {
        return err;
    }
    b.bytes(colFmtDataAllText);

    b.next(proto.Describe);
    b.@byte(proto.Parse);
    b.@byte(0);

    b.next(proto.Execute);
    b.@byte(0);
    b.int32(0);

    b.next(proto.Sync);
    return cn.send(b);
}

internal static void processParameterStatus⁔(/*this*/ ref conn cn, ж<readBuf> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var exprᴛ1 = r.@string();
    switch (ᐧ) {
    default: {
        break;
    }
    case {} when exprᴛ1 == "server_version"u8: {
        ref var major1 = ref heap(new nint(), out var Ꮡmajor1);
        ref var major2 = ref heap(new nint(), out var Ꮡmajor2);
        var (_, err) = fmt.Sscanf(r.@string(), "%d.%d"u8, Ꮡmajor1, Ꮡmajor2);
        if (err == nil) {
            cn.parameterStatus.serverVersion = major1 * 10000 + major2 * 100;
        }
        break;
    }
    case {} when exprᴛ1 == "TimeZone"u8: {
        @string tz = r.@string();
        switch (ᐧ) {
        case {} when tz == "UTC"u8 || tz == "Etc/UTC"u8 || tz == "Etc/Universal"u8 || tz == "Etc/Zulu"u8 || tz == "Etc/UCT"u8: {
            cn.parameterStatus.currentLocation = time.UTC;
            break;
        }
        default: {
            error err = default;
            (cn.parameterStatus.currentLocation, err) = time.LoadLocation(tz);
            if (err != nil) {
                cn.parameterStatus.currentLocation = default;
            }
            break;
        }}

        break;
    }
    case {} when exprᴛ1 == "in_hot_standby"u8: {
        var (b, err) = pqutil.ParseBool(r.@string());
        if (err == nil) {
            cn.parameterStatus.inHotStandby = new sql.NullBool(Valid: true, Bool: b);
        }
        break;
    }
    case {} when exprᴛ1 == "default_transaction_read_only"u8: {
        var (b, err) = pqutil.ParseBool(r.@string());
        if (err == nil) {
            cn.parameterStatus.defaultTransactionReadOnly = new sql.NullBool(Valid: true, Bool: b);
        }
        break;
    }}

}

internal static void processReadyForQuery⁔(/*this*/ ref conn cn, ж<readBuf> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    cn.txnStatus = (transactionStatus)r.@byte();
}

internal static error readReadyForQuery⁔(/*this*/ ж<conn> Ꮡcn) {
    ref var cn = ref Ꮡcn.DerefOrNull();

    var (t, r, err) = Ꮡcn.recv1();
    if (err != nil) {
        return err;
    }
    switch (t) {
    case var ᴛ when ᴛ == proto.ReadyForQuery: {
        cn.processReadyForQuery(r);
        return default;
    }
    case var ᴛ when ᴛ == proto.ErrorResponse: {
        var errΔ2 = parseError(r, "");
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return new Errorжerror(errΔ2);
    }
    default: {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("pq: unexpected message %q; expected ReadyForQuery"u8, t);
    }}

}

internal static error readParseResponse⁔(/*this*/ ж<conn> Ꮡcn) {
    var (t, r, err) = Ꮡcn.recv1();
    if (err != nil) {
        return err;
    }
    switch (t) {
    case var ᴛ when ᴛ == proto.ParseComplete: {
        return default;
    }
    case var ᴛ when ᴛ == proto.ErrorResponse: {
        var errΔ2 = parseError(r, "");
        _ = Ꮡcn.readReadyForQuery();
        return new Errorжerror(errΔ2);
    }
    default: {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("pq: unexpected Parse response %q"u8, t);
    }}

}

internal static (slice<oid.Oid> paramTyps, slice<@string> colNames, slice<fieldDesc> colTyps, error) readStatementDescribeResponse⁔(/*this*/ ж<conn> Ꮡcn) {
    slice<oid.Oid> paramTyps = default;
    slice<@string> colNames = default;
    slice<fieldDesc> colTyps = default;

    for (;;) {
        var (t, r, err) = Ꮡcn.recv1();
        if (err != nil) {
            return (default, default, default, err);
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.ParameterDescription: {
            nint nparams = r.int16();
            paramTyps = new slice<oid.Oid>(nparams);
            foreach (var i in range(len(paramTyps))) {
                paramTyps[i] = r.oid();
            }
            break;
        }
        case var ᴛ when ᴛ == proto.NoData: {
            return (paramTyps, default, default, default);
        }
        case var ᴛ when ᴛ == proto.RowDescription: {
            (colNames, colTyps) = parseStatementRowDescribe(r);
            return (paramTyps, colNames, colTyps, default);
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            var errΔ2 = parseError(r, "");
            _ = Ꮡcn.readReadyForQuery();
            return (default, default, default, new Errorжerror(errΔ2));
        }
        default: {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
            return (default, default, default, fmt.Errorf("pq: unexpected Describe statement response %q"u8, t));
        }}

    }
}

internal static (rowsHeader, error) readPortalDescribeResponse⁔(/*this*/ ж<conn> Ꮡcn) {
    var (t, r, err) = Ꮡcn.recv1();
    if (err != nil) {
        return (new rowsHeader(), err);
    }
    switch (t) {
    case var ᴛ when ᴛ == proto.RowDescription: {
        return (parsePortalRowDescribe(r), default);
    }
    case var ᴛ when ᴛ == proto.NoData: {
        return (new rowsHeader(), default);
    }
    case var ᴛ when ᴛ == proto.ErrorResponse: {
        var errΔ2 = parseError(r, "");
        _ = Ꮡcn.readReadyForQuery();
        return (new rowsHeader(), new Errorжerror(errΔ2));
    }
    default: {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return (new rowsHeader(), fmt.Errorf("pq: unexpected Describe response %q"u8, t));
    }}

}

internal static error readBindResponse⁔(/*this*/ ж<conn> Ꮡcn) {
    var (t, r, err) = Ꮡcn.recv1();
    if (err != nil) {
        return err;
    }
    switch (t) {
    case var ᴛ when ᴛ == proto.BindComplete: {
        return default;
    }
    case var ᴛ when ᴛ == proto.ErrorResponse: {
        var errΔ2 = parseError(r, "");
        _ = Ꮡcn.readReadyForQuery();
        return new Errorжerror(errΔ2);
    }
    default: {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        return fmt.Errorf("pq: unexpected Bind response %q"u8, t);
    }}

}

internal static error postExecuteWorkaround⁔(/*this*/ ж<conn> Ꮡcn) {
    for (;;) {
        var (t, r, err) = Ꮡcn.recv1();
        if (err != nil) {
            return err;
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            var errΔ2 = parseError(r, "");
            _ = Ꮡcn.readReadyForQuery();
            return new Errorжerror(errΔ2);
        }
        case var ᴛ when ᴛ == proto.CommandComplete || ᴛ == proto.DataRow || ᴛ == proto.EmptyQueryResponse: {
            return Ꮡcn.saveMessage(t, r);
        }
        default: {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
            return fmt.Errorf("pq: unexpected message during extended query execution: %q"u8, t);
        }}

    }
}

internal static (driver.Result res, @string commandTag, error resErr) readExecuteResponse⁔(/*this*/ ж<conn> Ꮡcn, @string protocolState) {
    driver.Result res = default;
    @string commandTag = default;
    error resErr = default;
    ref var cn = ref Ꮡcn.DerefOrNull();

    for (;;) {
        var (t, r, err) = Ꮡcn.recv1();
        if (err != nil) {
            return (default, "", err);
        }
        switch (t) {
        case var ᴛ when ᴛ == proto.CommandComplete: {
            if (resErr != nil) {
                Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
                return (default, "", fmt.Errorf("pq: unexpected CommandComplete after error %s"u8, resErr));
            }
            (res, commandTag, err) = Ꮡcn.parseComplete(r.@string());
            if (err != nil) {
                return (default, "", err);
            }
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            cn.processReadyForQuery(r);
            if (res == nil && resErr == nil) {
                resErr = errUnexpectedReady;
            }
            return (res, commandTag, resErr);
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            resErr = new Errorжerror(parseError(r, ""));
            break;
        }
        case var ᴛ when ᴛ == proto.RowDescription || ᴛ == proto.DataRow || ᴛ == proto.EmptyQueryResponse: {
            if (resErr != nil) {
                Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
                return (default, "", fmt.Errorf("pq: unexpected %q after error %s"u8, t, resErr));
            }
            if (t == proto.EmptyQueryResponse) {
                res = emptyRows;
            }
            break;
        }
        default: {
            Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
            return (default, "", fmt.Errorf("pq: unknown %s response: %q"u8, protocolState, t));
        }}

    }
}

internal static (slice<@string> colNames, slice<fieldDesc> colTyps) parseStatementRowDescribe(ж<readBuf> Ꮡr) {
    slice<@string> colNames = default;
    slice<fieldDesc> colTyps = default;
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.int16();
    colNames = new slice<@string>(n);
    colTyps = new slice<fieldDesc>(n);
    foreach (var i in range(len(colNames))) {
        colNames[i] = r.@string();
        r.next(6);
        colTyps[i].OID = r.oid();
        colTyps[i].Len = r.int16();
        colTyps[i].Mod = r.int32();
        r.next(2);
    }
    return (colNames, colTyps);
}

internal static rowsHeader parsePortalRowDescribe(ж<readBuf> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    nint n = r.int16();
    var colNames = new slice<@string>(n);
    var colFmts = new slice<format>(n);
    var colTyps = new slice<fieldDesc>(n);
    foreach (var i in range(len(colNames))) {
        colNames[i] = r.@string();
        r.next(6);
        colTyps[i].OID = r.oid();
        colTyps[i].Len = r.int16();
        colTyps[i].Mod = r.int32();
        colFmts[i] = (format)r.int16();
    }
    return new rowsHeader(
        colNames: colNames,
        colFmts: colFmts,
        colTyps: colTyps
    );
}

internal static error ResetSession⁔(/*this*/ ж<conn> Ꮡcn, context.Context ctx) {
    return Ꮡcn.Ꮡerr.get();
}

internal static bool IsValid⁔(/*this*/ ж<conn> Ꮡcn) {
    return Ꮡcn.Ꮡerr.get() == nil;
}

} // end pq_package
