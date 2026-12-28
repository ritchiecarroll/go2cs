// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2018 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using context = context_package;
using driver = database.sql.driver_package;
using fmt = fmt_package;
using net = net_package;
using os = os_package;
using strconv = strconv_package;
using strings = strings_package;
using database.sql;
using iter = iter_package;
using time = time_package;

partial class mysql_package {

partial struct connector {
    internal ж<Config> cfg;
    internal @string encodedAttributes;
}

internal static @string encodeConnectionAttributes(ref Config cfg) {
    ref var connAttrsBuf = ref heap<slice<byte>>(new slice<byte>(0), out var ᏑconnAttrsBuf);

    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrClientName);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrClientNameValue);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrOS);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrOSValue);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrPlatform);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrPlatformValue);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrPid);
    var evalᴛ1 = os.Getpid();
    var evalᴛ2 = strconv.Itoa(evalᴛ1);
    connAttrsBuf = appendLengthEncodedString(connAttrsBuf, evalᴛ2);
    var (serverHost, _, _) = net.SplitHostPort(cfg.Addr);
    if (serverHost != ""u8) {
        connAttrsBuf = appendLengthEncodedString(connAttrsBuf, connAttrServerHost);
        connAttrsBuf = appendLengthEncodedString(connAttrsBuf, serverHost);
    }

    // for connAttr := range strings.SplitSeq(cfg.ConnectionAttributes, ",")
    var seqᴛ1 = strings.SplitSeq(cfg.ConnectionAttributes, ",");
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("encodeConnectionAttributes-range1")] (@string connAttr) => {
        rangeᴛ1.Enter();
        var (k, v, found) = strings.Cut(connAttr, ":");
        if (!found) {
            return rangeᴛ1.Continue();
        }
        ᏑconnAttrsBuf.ValueSlot = appendLengthEncodedString(ᏑconnAttrsBuf.ValueSlot, k);
        ᏑconnAttrsBuf.ValueSlot = appendLengthEncodedString(ᏑconnAttrsBuf.ValueSlot, v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();

    return (@string)connAttrsBuf;
}

internal static ж<connector> newConnector(ж<Config> cfg) {
    ref var encodedAttributes = ref heap<@string>(encodeConnectionAttributes(ref (cfg).DerefOrNull()), out var ᏑencodedAttributes);
    return Ꮡ(new connector(
        cfg: cfg,
        encodedAttributes: encodedAttributes
    ));
}

internal static (driver.Conn, error) Connect⁔(/*this*/ ж<connector> Ꮡc, context.Context ctx) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    error err = default;

    var cfg = c.cfg;
    if (c.cfg.beforeConnect != nil) {
        cfg = c.cfg.Clone();
        err = c.cfg.beforeConnect(ctx, cfg);
        if (err != nil) {
            return (default, err);
        }
    }

    var mc = Ꮡ(new mysqlConn(
        maxAllowedPacket: maxPacketSize,
        maxWriteSize: maxPacketSize - 1,
        closech: new channel<EmptyStruct>(0),
        cfg: cfg,
        connector: Ꮡc
    ));
    mc.parseTime = mc.cfg.ParseTime;

    var dctx = ctx;
    if (mc.cfg.Timeout > 0) {
        context.CancelFunc cancel = default;
        (dctx, cancel) = context.WithTimeout(ctx, c.cfg.Timeout);
        var cancelʗ1 = cancel;
        defer(() => cancelʗ1(), ref ᒐ);
    }

    if (c.cfg.DialFunc != nil) {
        (mc.netConn, err) = c.cfg.DialFunc(dctx, mc.cfg.Net, mc.cfg.Addr);
    } else {
        ᏑdialsLock.RLock();
        var (dial, ok) = dials[mc.cfg.Net, ꟷ];
        ᏑdialsLock.RUnlock();
        if (ok) {
            (mc.netConn, err) = dial(dctx, mc.cfg.Addr);
        } else {
            ref var nd = ref heap<net.Dialer>(new net.Dialer(), out var Ꮡnd);
            (mc.netConn, err) = Ꮡnd.DialContext(dctx, mc.cfg.Net, mc.cfg.Addr);
        }
    }
    if (err != nil) {
        return (default, err);
    }
    mc.rawConn = mc.netConn;

    if (mc.netConn._<ж<net.TCPConn>>(out var tc)) {
        var errΔ1 = tc.SetKeepAlive(true); if (errΔ1 != nil) {
            c.cfg.Logger.Print(errΔ1);
        }
    }

    mc.startWatcher();
    var errΔ2 = mc.watchCancel(ctx); if (errΔ2 != nil) {
        mc.cleanup();
        return (default, errΔ2);
    }
    var mcʗ1 = mc;
    defer(mcʗ1.finish, ref ᒐ);

    mc.buf = newBuffer();

    (var authData, var serverCapabilities, var serverExtCapabilities, var plugin, err) = mc.readHandshakePacket();
    if (err != nil) {
        mc.cleanup();
        return (default, err);
    }

    if (plugin == ""u8) {
        plugin = defaultAuthPlugin;
    }

    (var authResp, err) = mc.auth(authData, plugin);
    if (err != nil) {
        var evalᴛ1 = err.Error();
        c.cfg.Logger.Print("could not use requested auth plugin '" + plugin + "': ", evalᴛ1);
        plugin = defaultAuthPlugin;
        (authResp, err) = mc.auth(authData, plugin);
        if (err != nil) {
            mc.cleanup();
            return (default, err);
        }
    }
    mc.initCapabilities(serverCapabilities, serverExtCapabilities, mc.cfg);
    err = mc.writeHandshakeResponsePacket(authResp, plugin); if (err != nil) {
        mc.cleanup();
        return (default, err);
    }

    err = mc.handleAuthResult(authData, plugin); if (err != nil) {
        mc.cleanup();
        return (default, err);
    }

    if ((capabilityFlag)(mc.capabilities & clientCompress) > 0) {
        mc.compress = true;
        mc.compIO = newCompIO(mc);
    }
    if (mc.cfg.MaxAllowedPacket > 0) {
        mc.maxAllowedPacket = mc.cfg.MaxAllowedPacket;
    } else {
        var (maxap, errΔ3) = mc.getSystemVar("max_allowed_packet");
        if (errΔ3 != nil) {
            mc.Close();
            return (default, errΔ3);
        }
        (var n, errΔ3) = strconv.Atoi(maxap);
        if (errΔ3 != nil) {
            mc.Close();
            return (default, fmt.Errorf("invalid max_allowed_packet value (%q): %w"u8, maxap, errΔ3));
        }
        mc.maxAllowedPacket = n - 1;
    }
    if (mc.maxAllowedPacket < maxPacketSize) {
        mc.maxWriteSize = mc.maxAllowedPacket;
    }

    if (len(mc.cfg.charsets) > 0) {
        foreach (var (_, cs) in range(mc.cfg.charsets)) {
            if (mc.cfg.Collation != ""u8) {
                err = mc.exec("SET NAMES "u8 + cs + " COLLATE "u8 + mc.cfg.Collation);
            } else {
                err = mc.exec("SET NAMES "u8 + cs);
            }
            if (err == nil) {
                break;
            }
        }
        if (err != nil) {
            mc.Close();
            return (default, err);
        }
    }

    err = mc.handleParams();
    if (err != nil) {
        mc.Close();
        return (default, err);
    }

    return (new mysqlConnжConn(mc), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static driver.Driver Driver⁔(/*this*/ ref connector c) {
    return new MySQLDriverжDriver(Ꮡ(new MySQLDriver()));
}

} // end mysql_package
