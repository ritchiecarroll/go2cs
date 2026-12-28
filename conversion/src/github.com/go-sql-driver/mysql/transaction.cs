// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using go.sync;

partial class mysql_package {

partial struct mysqlTx {
    internal ж<mysqlConn> mc;
}

internal static error /*err*/ Commit⁔(/*this*/ ref mysqlTx tx) {
    error err = default;

    if (tx.mc == nil) {
        return ErrInvalidConn;
    }
    if (tx.mc.Ꮡclosed.Load()) {
        err = tx.mc.error();
        if (err == nil) {
            err = ErrInvalidConn;
        }
        return err;
    }
    err = tx.mc.exec("COMMIT");
    tx.mc = default;
    return err;
}

internal static error /*err*/ Rollback⁔(/*this*/ ref mysqlTx tx) {
    error err = default;

    if (tx.mc == nil) {
        return ErrInvalidConn;
    }
    if (tx.mc.Ꮡclosed.Load()) {
        err = tx.mc.error();
        if (err == nil) {
            err = ErrInvalidConn;
        }
        return err;
    }
    err = tx.mc.exec("ROLLBACK");
    tx.mc = default;
    return err;
}

} // end mysql_package
