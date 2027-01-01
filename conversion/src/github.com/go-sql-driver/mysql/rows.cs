// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using driver = database.sql.driver_package;
using io = io_package;
using math = math_package;
using reflect = reflect_package;
using database.sql;

partial class mysql_package {

partial struct resultSet {
    internal slice<mysqlField> columns;
    internal slice<@string> columnNames;
    internal bool done;
}

partial struct mysqlRows {
    internal ж<mysqlConn> mc;
    internal resultSet rs;
    internal Action finish;
}

partial struct binaryRows {
    /*embed*/ internal mysqlRows mysqlRows;
}

partial struct textRows {
    /*embed*/ internal mysqlRows mysqlRows;
}

internal static slice<@string> Columns⁔(/*this*/ ref mysqlRows rows) {
    if (rows.rs.columnNames != nil) {
        return rows.rs.columnNames;
    }

    var columns = new slice<@string>(len(rows.rs.columns));
    if (rows.mc != nil && rows.mc.cfg.ColumnsWithAlias) {
        foreach (var i in range(len(columns))) {
            @string tableName = rows.rs.columns[i].tableName; if (len(tableName) > 0) {
                columns[i] = tableName + "."u8 + rows.rs.columns[i].name;
            } else {
                columns[i] = rows.rs.columns[i].name;
            }
        }
    } else {
        foreach (var i in range(len(columns))) {
            columns[i] = rows.rs.columns[i].name;
        }
    }

    rows.rs.columnNames = columns;
    return columns;
}

internal static @string ColumnTypeDatabaseTypeName⁔(/*this*/ ref mysqlRows rows, nint i) {
    return rows.rs.columns[i].typeDatabaseName();
}

internal static (bool nullable, bool ok) ColumnTypeNullable⁔(/*this*/ ref mysqlRows rows, nint i) {
    return ((fieldFlag)(rows.rs.columns[i].flags & flagNotNULL) == 0, true);
}

internal static (int64, int64, bool) ColumnTypePrecisionScale⁔(/*this*/ ref mysqlRows rows, nint i) {
    var column = rows.rs.columns[i];
    var decimals = (int64)column.decimals;

    switch (column.fieldType) {
    case var ᴛ when ᴛ == fieldTypeDecimal || ᴛ == fieldTypeNewDecimal: {
        if (decimals > 0) {
            return ((int64)column.length - 2, decimals, true);
        }
        return ((int64)column.length - 1, decimals, true);
    }
    case var ᴛ when ᴛ == fieldTypeTimestamp || ᴛ == fieldTypeDateTime || ᴛ == fieldTypeTime: {
        return (decimals, decimals, true);
    }
    case var ᴛ when ᴛ == fieldTypeFloat || ᴛ == fieldTypeDouble: {
        if (decimals == 0x1f) {
            return (math.MaxInt64, math.MaxInt64, true);
        }
        return (math.MaxInt64, decimals, true);
    }}

    return (0, 0, false);
}

internal static reflect.Type ColumnTypeScanType⁔(/*this*/ ref mysqlRows rows, nint i) {
    return rows.rs.columns[i].scanType();
}

internal static partial error /*err*/ Close⁔(/*this*/ ref mysqlRows rows) {
    error err = default;

    var f = rows.finish; if (f != nil) {
        f();
        rows.finish = default;
    }

    var mc = rows.mc;
    if (mc == nil) {
        return default;
    }
    var errΔ1 = mc.error(); if (errΔ1 != nil) {
        return errΔ1;
    }

    if (!rows.rs.done) {
        err = mc.skipRows();
    }
    if (err == nil) {
        var handleOk = mc.clearResult();
        err = handleOk.discardResults(); if (err != nil) {
            return err;
        }
    }

    rows.mc = default;
    return err;
}

internal static bool /*b*/ HasNextResultSet⁔(/*this*/ ref mysqlRows rows) {
    if (rows.mc == nil) {
        return false;
    }
    return (statusFlag)(rows.mc.status & statusMoreResultsExists) != 0;
}

internal static (nint, error) nextResultSet⁔(/*this*/ ref mysqlRows rows) {
    if (rows.mc == nil) {
        return (0, io.EOF);
    }
    var errΔ1 = rows.mc.error(); if (errΔ1 != nil) {
        return (0, errΔ1);
    }

    if (!rows.rs.done) {
        var errΔ2 = rows.mc.skipRows(); if (errΔ2 != nil) {
            return (0, errΔ2);
        }
        rows.rs.done = true;
    }

    if (!rows.HasNextResultSet()) {
        rows.mc = default;
        return (0, io.EOF);
    }
    rows.rs = new resultSet();
    var (resLen, _, err) = rows.mc.resultUnchanged().readResultSetHeaderPacket();
    if (err != nil) {
        rows.rs.done = true;
        rows.mc.status = (statusFlag)(rows.mc.status & (~((statusFlag)statusMoreResultsExists)));
    }
    return (resLen, err);
}

internal static (nint, error) nextNotEmptyResultSet⁔(/*this*/ ref mysqlRows rows) {
    for (;;) {
        var (resLen, err) = rows.nextResultSet();
        if (err != nil) {
            return (0, err);
        }

        if (resLen > 0) {
            return (resLen, default);
        }

        rows.rs.done = true;
    }
}

internal static error NextResultSet⁔(/*this*/ ref binaryRows rows) {
    var (resLen, err) = rows.mysqlRows.nextNotEmptyResultSet();
    if (err != nil) {
        return err;
    }

    (rows.rs.columns, err) = rows.mc.readColumns(resLen, default);
    return err;
}

internal static error Next⁔(/*this*/ ref binaryRows rows, slice<driverꓸValue> dest) {
    var mc = rows.mc; if (mc != nil) {
        var err = mc.error(); if (err != nil) {
            return err;
        }

        return rows.readRow(dest);
    }
    return io.EOF;
}

internal static error /*err*/ NextResultSet⁔(/*this*/ ref textRows rows) {
    error err = default;

    (var resLen, err) = rows.mysqlRows.nextNotEmptyResultSet();
    if (err != nil) {
        return err;
    }

    (rows.rs.columns, err) = rows.mc.readColumns(resLen, default);
    return err;
}

internal static error Next⁔(/*this*/ ref textRows rows, slice<driverꓸValue> dest) {
    var mc = rows.mc; if (mc != nil) {
        var err = mc.error(); if (err != nil) {
            return err;
        }

        return rows.readRow(dest);
    }
    return io.EOF;
}

} // end mysql_package
