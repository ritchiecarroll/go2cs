// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using context = context_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using net = net_package;
using sync = sync_package;
using database;
using database.sql;

partial class mysql_package {

partial struct MySQLDriver {
}

public delegate (net.Conn, error) DialFunc(@string addr);

public delegate (net.Conn, error) DialContextFunc(context.Context ctx, @string addr);

internal static readonly ж<sync.RWMutex> ᏑdialsLock = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex dialsLock => ref ((StaticBox<sync.RWMutex>)ᏑdialsLock).ValueSlot;
internal static map<@string, DialContextFunc> dials;

public static void RegisterDialContext(@string net, DialContextFunc dial) { GoFrame ᒐ = default; try {
    ᏑdialsLock.Lock();
    defer(ᏑdialsLock.Unlock, ref ᒐ);
    if (dials == nil) {
        dials = new map<@string, DialContextFunc>();
    }
    dials[net] = dial;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void DeregisterDialContext(@string net) { GoFrame ᒐ = default; try {
    ᏑdialsLock.Lock();
    defer(ᏑdialsLock.Unlock, ref ᒐ);
    if (dials != nil) {
        delete(dials, net);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void RegisterDial(@string network, DialFunc dial) {
    RegisterDialContext(network, [GoFunc("RegisterDial.func1")] (context.Context _, @string addr) => dial(addr));
}

internal static (driver.Conn, error) Open⁔(/*this*/ MySQLDriver d, @string dsn) {
    var (cfg, err) = ParseDSN(dsn);
    if (err != nil) {
        return (default, err);
    }
    var c = newConnector(cfg);
    return c.Connect(context.Background());
}

internal static @string driverName = "mysql";

internal static void initΔ1() {
    if (driverName != ""u8) {
        sql.Register(driverName, new MySQLDriverжDriver(Ꮡ(new MySQLDriver())));
    }
}

public static (driver.Connector, error) NewConnector(ж<Config> Ꮡcfg) {
    ref var cfg = ref Ꮡcfg.DerefOrNull();

    Ꮡcfg = cfg.Clone(); cfg = ref Ꮡcfg.DerefOrNull();
    var err = cfg.normalize(); if (err != nil) {
        return (default, err);
    }
    return (new connectorжConnector(newConnector(Ꮡcfg)), default);
}

internal static (driver.Connector, error) OpenConnector⁔(/*this*/ MySQLDriver d, @string dsn) {
    var (cfg, err) = ParseDSN(dsn);
    if (err != nil) {
        return (default, err);
    }
    return (new connectorжConnector(newConnector(cfg)), default);
}

} // end mysql_package
