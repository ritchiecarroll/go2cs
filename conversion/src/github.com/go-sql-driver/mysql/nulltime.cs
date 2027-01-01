// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2013 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using sql = database.sql_package;
using driver = database.sql.driver_package;
using fmt = fmt_package;
using time = time_package;
using database;
using database.sql;

partial class mysql_package {

partial struct NullTime /*global::go.database.sql_package.NullTime*/;

internal static error /*err*/ Scan⁔(/*this*/ ref NullTime nt, any value) {
    error err = default;

    if (value == nil) {
        (nt.Time, nt.Valid) = (new time.Time(), false);
        return err;
    }

    switch (value.type()) {
    case time.Time v: {
        (nt.Time, nt.Valid) = (v, true);
        return err;
    }
    case slice<byte> v: {
        (nt.Time, err) = parseDateTime(v, time.UTC);
        nt.Valid = (err == nil);
        return err;
    }
    case @string v: {
        (nt.Time, err) = parseDateTime(slice<byte>(v), time.UTC);
        nt.Valid = (err == nil);
        return err;
    }}

    nt.Valid = false;
    return fmt.Errorf("can't convert %T to time.Time"u8, value);
}

internal static (driverꓸValue, error) Value⁔(/*this*/ NullTime nt) {
    if (!nt.Valid) {
        return (default, default);
    }
    return (nt.Time, default);
}

} // end mysql_package
