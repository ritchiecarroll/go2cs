namespace go.github.com.lib;

using context = context_package;
using driver = database.sql.driver_package;
using errors = errors_package;
using fmt = fmt_package;
using net = net_package;
using sync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using database.sql;
using go.github.com.lib.pq.@internal;
using go.sync;

partial class pq_package {

partial struct Notification {
    public nint BePid;
    public @string Channel;
    public @string Extra;
}

internal static ж<Notification> recvNotification(ж<readBuf> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    ref var bePid = ref heap<nint>(r.int32(), out var ᏑbePid);
    ref var Δchannel = ref heap<@string>(r.@string(), out var Ꮡchannel);
    ref var extra = ref heap<@string>(r.@string(), out var Ꮡextra);
    return Ꮡ(new Notification(bePid, Δchannel, extra));
}

public static void SetNotificationHandler(driver.Conn c, Action<ж<Notification>> handler) {
    c._<ж<conn>>().notificationHandler = handler;
}

partial struct NotificationHandlerConnector {
    /*embed*/ public database.sql.driver_package.Connector Connector;
    internal Action<ж<Notification>> notificationHandler;
}

// Go method set entry for the promoted 'Connector.Driver()' - provided ONLY by the embedded
// interface field in *NotificationHandlerConnector's method set; see the pointer-only satisfaction record.
internal static driver.Driver Driver⁔(/*this*/ NotificationHandlerConnector recvᴛ) => recvᴛ.Connector.Driver();

internal static partial (driver.Conn, error) Connect⁔(/*this*/ ref NotificationHandlerConnector n, context.Context ctx) {
    var (c, err) = n.Connector.Connect(ctx);
    if (err == nil) {
        SetNotificationHandler(c, n.notificationHandler);
    }
    return (c, err);
}

public static Action<ж<Notification>> ConnectorNotificationHandler(driver.Connector c) {
    var (cΔ1, ok) = c._<ж<NotificationHandlerConnector>>(ᐧ); if (ok) {
        return cΔ1.notificationHandler;
    }
    return default;
}

public static ж<NotificationHandlerConnector> ConnectorWithNotificationHandler(driver.Connector c, Action<ж<Notification>> handler) {
    var (cΔ1, ok) = c._<ж<NotificationHandlerConnector>>(ᐧ); if (ok) {
        cΔ1.notificationHandler = handler;
        return cΔ1;
    }
    return Ꮡ(new NotificationHandlerConnector(Connector: c, notificationHandler: handler));
}

internal const int32 connStateIdle = /* iota */ 0;
internal const int32 connStateExpectResponse = 1;
internal const int32 connStateExpectReadyForQuery = 2;

partial struct message {
    internal proto.ResponseCode typ;
    internal error err;
}

internal static error errListenerConnClosed = errors.New("pq: ListenerConn has been closed");

partial struct ListenerConn {
    internal sync.Mutex connectionLock;
    internal sync.Mutex senderLock;
    internal ж<conn> cn;
    internal error err;
    internal int32 connState;
    internal channel/*<-*/<ж<Notification>> notificationChan = channel/*<-*/<ж<Notification>>.SendOnly;
    internal channel<message> replyChan;
}

public static (ж<ListenerConn>, error) NewListenerConn(@string name, channel/*<-*/<ж<Notification>> notificationChan) {
    return newDialListenerConn(new defaultDialer(), name, notificationChan);
}

internal static partial (ж<ListenerConn>, error) newDialListenerConn(Dialer d, @string name, channel/*<-*/<ж<Notification>> c) {
    var (cn, err) = DialOpen(d, name);
    if (err != nil) {
        return (default, err);
    }

    var l = Ꮡ(new ListenerConn(
        cn: cn._<ж<conn>>(),
        notificationChan: c,
        connState: connStateIdle,
        replyChan: new channel<message>(2)
    ));

    var lʗ1 = l;
    goǃ(lʗ1.listenerConnMain);
    return (l, default);
}

internal static error acquireSenderLock⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.senderLock.Lock();

    l.connectionLock.Lock();
    var err = l.err;
    l.connectionLock.Unlock();
    if (err != nil) {
        l.senderLock.Unlock();
        return err;
    }
    return default;
}

internal static void releaseSenderLock⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.senderLock.Unlock();
}

internal static bool setState⁔(/*this*/ ж<ListenerConn> Ꮡl, int32 newState) {
    int32 expectedState = default;

    switch (newState) {
    case connStateIdle: {
        expectedState = connStateExpectReadyForQuery;
        break;
    }
    case connStateExpectResponse: {
        expectedState = connStateIdle;
        break;
    }
    case connStateExpectReadyForQuery: {
        expectedState = connStateExpectResponse;
        break;
    }
    default: {
        throw panic(fmt.Sprintf("unexpected listenerConnState %d"u8, newState));
        break;
    }}

    return atomic.CompareAndSwapInt32(Ꮡl.ᏑconnState, expectedState, newState);
}

internal static error /*err*/ listenerConnLoop⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    var r = Ꮡ(new readBuf(new byte[]{}.slice()));
    for (;;) {
        var (t, errΔ1) = l.cn.recvMessage(r);
        if (errΔ1 != nil) {
            return errΔ1;
        }

        switch (t) {
        case var ᴛ when ᴛ == proto.NotificationResponse: {
            var evalᴛ1 = recvNotification(r);
            l.notificationChan.ᐸꟷ(evalᴛ1);
            break;
        }
        case var ᴛ when ᴛ == proto.RowDescription || ᴛ == proto.DataRow: {
            break;
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            if (!Ꮡl.setState(connStateExpectReadyForQuery)) {
                return new Errorжerror(parseError(r, ""));
            }
            var evalᴛ2 = parseError(r, "");
            l.replyChan.ᐸꟷ(new message(t, new Errorжerror(evalᴛ2)));
            break;
        }
        case var ᴛ when ᴛ == proto.CommandComplete || ᴛ == proto.EmptyQueryResponse: {
            if (!Ꮡl.setState(connStateExpectReadyForQuery)) {
                return fmt.Errorf("unexpected CommandComplete"u8);
            }
            break;
        }
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            if (!Ꮡl.setState(connStateIdle)) {
                return fmt.Errorf("unexpected ReadyForQuery"u8);
            }
            l.replyChan.ᐸꟷ(new message(t, default));
            break;
        }
        case var ᴛ when ᴛ == proto.ParameterStatus: {
            break;
        }
        case var ᴛ when ᴛ == proto.NoticeResponse: {
            var n = l.cn.noticeHandler; if (n != nil) {
                n(parseError(r, ""));
            }
            break;
        }
        default: {
            return fmt.Errorf("unexpected message %q from server in listenerConnLoop"u8, t);
        }}

    }
}

internal static void listenerConnMain⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    var err = Ꮡl.listenerConnLoop();

    l.connectionLock.Lock();
    if (l.err == nil) {
        l.err = err;
    }
    _ = l.cn.Close();
    l.connectionLock.Unlock();

    close(l.replyChan);

    close(l.notificationChan);
}

internal static (bool, error) Listen⁔(/*this*/ ж<ListenerConn> Ꮡl, @string Δchannel) {
    return Ꮡl.ExecSimpleQuery("LISTEN "u8 + QuoteIdentifier(Δchannel));
}

internal static (bool, error) Unlisten⁔(/*this*/ ж<ListenerConn> Ꮡl, @string Δchannel) {
    return Ꮡl.ExecSimpleQuery("UNLISTEN "u8 + QuoteIdentifier(Δchannel));
}

internal static (bool, error) UnlistenAll⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    return Ꮡl.ExecSimpleQuery("UNLISTEN *");
}

internal static error Ping⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    var (sent, err) = Ꮡl.ExecSimpleQuery("");
    if (!sent) {
        return err;
    }
    if (err != nil) {
        throw panic(err);
    }
    return default;
}

internal static error /*err*/ sendSimpleQuery⁔(/*this*/ ж<ListenerConn> Ꮡl, @string q) {
    ref var l = ref Ꮡl.DerefOrNull();

    if (!Ꮡl.setState(connStateExpectResponse)) {
        return errors.New("pq: two queries running at the same time");
    }

    var b = Ꮡ(new writeBuf(
        buf: slice<byte>("Q\x00\x00\x00\x00"u8),
        pos: 1
    ));
    b.@string(q);
    return l.cn.send(b);
}

internal static (bool executed, error err) ExecSimpleQuery⁔(/*this*/ ж<ListenerConn> Ꮡl, @string q) { bool executed = default; error err = default; GoFrame ᒐ = default; try {
    ref var l = ref Ꮡl.DerefOrNull();

    err = Ꮡl.acquireSenderLock(); if (err != nil) {
        (executed, err) = (false, err); goto ᒐdone;
    }
    defer(Ꮡl.releaseSenderLock, ref ᒐ);

    err = Ꮡl.sendSimpleQuery(q);
    if (err != nil) {
        l.connectionLock.Lock();
        if (l.err == nil) {
            l.err = err;
        }
        l.connectionLock.Unlock();
        _ = l.cn.c.Close();
        (executed, err) = (false, err); goto ᒐdone;
    }

    for (;;) {
        var (m, ok) = ᐸꟷ(l.replyChan, ꟷ);
        if (!ok) {
            l.connectionLock.Lock();
            var errΔ1 = l.err;
            l.connectionLock.Unlock();
            (executed, err) = (false, errΔ1); goto ᒐdone;
        }
        switch (m.typ) {
        case var ᴛ when ᴛ == proto.ReadyForQuery: {
            if (m.err != nil) {
                throw panic("m.err != nil");
            }
            (executed, err) = (true, err); goto ᒐdone;
        }
        case var ᴛ when ᴛ == proto.ErrorResponse: {
            if (m.err == nil) {
                throw panic("m.err == nil");
            }
            err = m.err;
            break;
        }
        default: {
            (executed, err) = (false, fmt.Errorf("unknown response for simple query: %q"u8, m.typ)); goto ᒐdone;
        }}

    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (executed, err); }

internal static partial error Close⁔(/*this*/ ж<ListenerConn> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.connectionLock.Lock();
    if (l.err != nil) {
        l.connectionLock.Unlock();
        return errListenerConnClosed;
    }
    l.err = errListenerConnClosed;
    l.connectionLock.Unlock();
    return l.cn.c.Close();
}

internal static error Err⁔(/*this*/ ref ListenerConn l) {
    return l.err;
}

public static error ErrChannelAlreadyOpen = errors.New("pq: channel is already open");

public static error ErrChannelNotOpen = errors.New("pq: channel is not open");

partial struct ListenerEventType /*num:nint*/;

public static ListenerEventType ListenerEventConnected => /* iota */ 0;
public static ListenerEventType ListenerEventDisconnected => 1;
public static ListenerEventType ListenerEventReconnected => 2;
public static ListenerEventType ListenerEventConnectionAttemptFailed => 3;

public delegate void EventCallbackType(ListenerEventType @event, error err);

internal static @string String⁔(/*this*/ ListenerEventType l) {
    return new map<ListenerEventType, @string>{
        [ListenerEventConnected] = "connected",
        [ListenerEventDisconnected] = "disconnected",
        [ListenerEventReconnected] = "reconnected",
        [ListenerEventConnectionAttemptFailed] = "connectionAttemptFailed"
    }[l];
}

partial struct Listener {
    public channel<ж<Notification>> Notify;
    internal @string dsn;
    internal time.Duration minReconnectInterval;
    internal time.Duration maxReconnectInterval;
    internal Dialer dialer;
    internal EventCallbackType eventCallback;
    internal sync.Mutex @lock;
    internal bool isClosed;
    internal ж<sync.Cond> reconnectCond;
    internal ж<ListenerConn> cn;
    internal /*<-*/channel<ж<Notification>> connNotificationChan = /*<-*/channel<ж<Notification>>.RecvOnly;
    internal map<@string, EmptyStruct> channels;
}

public static ж<Listener> NewListener(@string dsn, time.Duration minReconnect, time.Duration maxReconnect, EventCallbackType cb) {
    return NewDialListener(new defaultDialer(), dsn, minReconnect, maxReconnect, cb);
}

public static partial ж<Listener> NewDialListener(Dialer d, @string dsn, time.Duration minReconnect, time.Duration maxReconnect, EventCallbackType cb) {
    var l = Ꮡ(new Listener(
        dsn: dsn,
        minReconnectInterval: minReconnect,
        maxReconnectInterval: maxReconnect,
        dialer: d,
        eventCallback: cb,
        channels: new map<@string, EmptyStruct>(),
        Notify: new channel<ж<Notification>>(32)
    ));
    l.reconnectCond = sync.NewCond(new sync.MutexжLocker(l.Ꮡlock));
    var lʗ1 = l;
    goǃ(lʗ1.listenerMain);
    return l;
}

internal static /*<-*/channel<ж<Notification>> NotificationChannel⁔(/*this*/ ref Listener l) {
    return l.Notify.AsRecvOnly();
}

internal static error Listen⁔(/*this*/ ж<Listener> Ꮡl, @string Δchannel) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;
    if (l.isClosed) {
        return net.ErrClosed;
    }

    var (_, exists) = l.channels[Δchannel, ꟷ];
    if (exists) {
        return ErrChannelAlreadyOpen;
    }

    if (l.cn != nil) {
        var (resp, err) = l.cn.Listen(Δchannel);
        if (resp && err != nil) {
            return err;
        }
    }

    l.channels[Δchannel] = new EmptyStruct();
    while (l.cn == nil) {
        l.reconnectCond.Wait();
        if (l.isClosed) {
            return net.ErrClosed;
        }
    }

    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static error Unlisten⁔(/*this*/ ж<Listener> Ꮡl, @string Δchannel) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;

    if (l.isClosed) {
        return net.ErrClosed;
    }

    var (_, exists) = l.channels[Δchannel, ꟷ];
    if (!exists) {
        return ErrChannelNotOpen;
    }

    if (l.cn != nil) {
        var (resp, err) = l.cn.Unlisten(Δchannel);
        if (resp && err != nil) {
            return err;
        }
    }

    delete(l.channels, Δchannel);
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static error UnlistenAll⁔(/*this*/ ж<Listener> Ꮡl) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;

    if (l.isClosed) {
        return net.ErrClosed;
    }

    if (l.cn != nil) {
        var (gotResponse, err) = l.cn.UnlistenAll();
        if (gotResponse && err != nil) {
            return err;
        }
    }

    l.channels = new map<@string, EmptyStruct>();
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static error Ping⁔(/*this*/ ж<Listener> Ꮡl) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;

    if (l.isClosed) {
        return net.ErrClosed;
    }
    if (l.cn == nil) {
        return errors.New("no connection");
    }

    return l.cn.Ping();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static error disconnectCleanup⁔(/*this*/ ж<Listener> Ꮡl) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;

    var selᴛ10 = l.connNotificationChan;
    switch (builtin.trySelect(ᐸꟷ(selᴛ10, ꓸꓸꓸ))) {
    case 0 when selᴛ10.ꟷᐳ(out var _, out var ok): {
        if (ok) {
            throw panic("connNotificationChan not closed");
        }
        break;
    }
    default: {
        throw panic("connNotificationChan not closed");
        break;
    }}

    var err = l.cn.Err();
    _ = l.cn.Close();
    l.cn = default;
    return err;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static partial error resync⁔(/*this*/ ж<Listener> Ꮡl, ж<ListenerConn> cn, /*<-*/channel<ж<Notification>> notificationChan) {
    var doneChan = new channel<error>(0);
    var doneChanʗ1 = doneChan;
    goǃ([GoFunc("(*Listener).resync.func1")] (/*<-*/channel<ж<Notification>> notificationChanΔ1) => {
        foreach (var (Δchannel, _) in Ꮡl.Value.channels) {
            var (gotResponse, err) = cn.Listen(Δchannel);
            if (gotResponse && err != nil) {
                doneChanʗ1.ᐸꟷ(err);
                return;
            }

            if (err != nil) {
                foreach (var _ᴛ1 in notificationChanΔ1) {
                }
                doneChanʗ1.ᐸꟷ(cn.Value.Err());
                return;
            }
        }
        doneChanʗ1.ᐸꟷ(default);
    }, notificationChan);

    for (;;) {
        var notificationChanᴛ1 = notificationChan;
        var doneChanᴛ1 = doneChan;
        switch (select(ᐸꟷ(notificationChanᴛ1, ꓸꓸꓸ), ᐸꟷ(doneChanᴛ1, ꓸꓸꓸ))) {
        case 0 when notificationChanᴛ1.ꟷᐳ(out var _, out var ok): {
            if (!ok) {
                notificationChan = default;
            }
            break;
        }
        case 1 when doneChanᴛ1.ꟷᐳ(out var err): {
            return err;
        }}
    }
}

internal static bool closed⁔(/*this*/ ж<Listener> Ꮡl) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;

    return l.isClosed;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static error connect⁔(/*this*/ ж<Listener> Ꮡl) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;
    if (l.isClosed) {
        return net.ErrClosed;
    }

    var notificationChan = new channel<ж<Notification>>(32);

    error err = default;
    (l.cn, err) = newDialListenerConn(l.dialer, l.dsn, notificationChan.AsSendOnly());
    if (err != nil) {
        return err;
    }

    err = Ꮡl.resync(l.cn, notificationChan.AsRecvOnly());
    if (err != nil) {
        _ = l.cn.Close();
        return err;
    }

    l.connNotificationChan = notificationChan.AsRecvOnly();
    l.reconnectCond.Broadcast();
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static error Close⁔(/*this*/ ж<Listener> Ꮡl) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var l = ref Ꮡl.DerefOrNull();

    l.@lock.Lock();
    /* defer l.lock.Unlock() */ ᒐd1 = true;

    if (l.isClosed) {
        return net.ErrClosed;
    }

    if (l.cn != nil) {
        _ = l.cn.Close();
    }
    l.isClosed = true;

    l.reconnectCond.Broadcast();

    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡl.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

internal static partial void emitEvent⁔(/*this*/ ref Listener l, ListenerEventType @event, error err) {
    if (l.eventCallback != nil) {
        l.eventCallback(@event, err);
    }
}

internal static void listenerConnLoop⁔(/*this*/ ж<Listener> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    time.Time nextReconnect = default;
    time.Duration reconnectInterval = l.minReconnectInterval;
    for (;;) {
        for (;;) {
            var errΔ1 = Ꮡl.connect();
            if (errΔ1 == nil) {
                break;
            }
            if (Ꮡl.closed()) {
                return;
            }

            l.emitEvent(ListenerEventConnectionAttemptFailed, errΔ1);
            time.Sleep(reconnectInterval);
            reconnectInterval *= 2;
            if (reconnectInterval > l.maxReconnectInterval) {
                reconnectInterval = l.maxReconnectInterval;
            }
        }

        if (nextReconnect.IsZero()) {
            l.emitEvent(ListenerEventConnected, default);
        } else {
            l.emitEvent(ListenerEventReconnected, default);
            l.Notify.ᐸꟷ(default);
        }

        reconnectInterval = l.minReconnectInterval;
        nextReconnect = time.Now().Add(reconnectInterval);

        for (;;) {
            var (notification, ok) = ᐸꟷ(l.connNotificationChan, ꟷ);
            if (!ok) {
                break;
            }
            l.Notify.ᐸꟷ(notification);
        }

        var err = Ꮡl.disconnectCleanup();
        if (Ꮡl.closed()) {
            return;
        }
        l.emitEvent(ListenerEventDisconnected, err);

        time.Sleep(time.Until(nextReconnect));
    }
}

internal static void listenerMain⁔(/*this*/ ж<Listener> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    Ꮡl.listenerConnLoop();
    close(l.Notify);
}

} // end pq_package
