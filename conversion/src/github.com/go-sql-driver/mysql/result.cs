// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using slices = slices_package;
using driver = database.sql.driver_package;
using database.sql;

partial class mysql_package {

partial interface Result :
    driver.Result
{
    slice<int64> AllRowsAffected();
    slice<int64> AllLastInsertIds();
}

partial struct mysqlResult {
    internal slice<int64> affectedRows;
    internal slice<int64> insertIds;
}

internal static (int64, error) LastInsertId⁔(/*this*/ ref mysqlResult res) {
    return (res.insertIds[len(res.insertIds) - 1], default);
}

internal static (int64, error) RowsAffected⁔(/*this*/ ref mysqlResult res) {
    return (res.affectedRows[len(res.affectedRows) - 1], default);
}

internal static slice<int64> AllLastInsertIds⁔(/*this*/ ref mysqlResult res) {
    return slices.Clone<slice<int64>, int64>(res.insertIds);
}

internal static slice<int64> AllRowsAffected⁔(/*this*/ ref mysqlResult res) {
    return slices.Clone<slice<int64>, int64>(res.affectedRows);
}

} // end mysql_package
