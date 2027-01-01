// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2017 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using sql = database.sql_package;
using reflect = reflect_package;
using database;

partial class mysql_package {

internal static @string typeDatabaseName⁔(/*this*/ ref mysqlField mf) {
    switch (mf.fieldType) {
    case var ᴛ when ᴛ == fieldTypeBit: {
        return "BIT";
    }
    case var ᴛ when ᴛ == fieldTypeBLOB: {
        if (mf.charSet != binaryCollationID) {
            return "TEXT";
        }
        return "BLOB";
    }
    case var ᴛ when ᴛ == fieldTypeDate: {
        return "DATE";
    }
    case var ᴛ when ᴛ == fieldTypeDateTime: {
        return "DATETIME";
    }
    case var ᴛ when ᴛ == fieldTypeDecimal: {
        return "DECIMAL";
    }
    case var ᴛ when ᴛ == fieldTypeDouble: {
        return "DOUBLE";
    }
    case var ᴛ when ᴛ == fieldTypeEnum: {
        return "ENUM";
    }
    case var ᴛ when ᴛ == fieldTypeFloat: {
        return "FLOAT";
    }
    case var ᴛ when ᴛ == fieldTypeGeometry: {
        return "GEOMETRY";
    }
    case var ᴛ when ᴛ == fieldTypeInt24: {
        if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
            return "UNSIGNED MEDIUMINT";
        }
        return "MEDIUMINT";
    }
    case var ᴛ when ᴛ == fieldTypeJSON: {
        return "JSON";
    }
    case var ᴛ when ᴛ == fieldTypeLong: {
        if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
            return "UNSIGNED INT";
        }
        return "INT";
    }
    case var ᴛ when ᴛ == fieldTypeLongBLOB: {
        if (mf.charSet != binaryCollationID) {
            return "LONGTEXT";
        }
        return "LONGBLOB";
    }
    case var ᴛ when ᴛ == fieldTypeLongLong: {
        if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
            return "UNSIGNED BIGINT";
        }
        return "BIGINT";
    }
    case var ᴛ when ᴛ == fieldTypeMediumBLOB: {
        if (mf.charSet != binaryCollationID) {
            return "MEDIUMTEXT";
        }
        return "MEDIUMBLOB";
    }
    case var ᴛ when ᴛ == fieldTypeNewDate: {
        return "DATE";
    }
    case var ᴛ when ᴛ == fieldTypeNewDecimal: {
        return "DECIMAL";
    }
    case var ᴛ when ᴛ == fieldTypeNULL: {
        return "NULL";
    }
    case var ᴛ when ᴛ == fieldTypeSet: {
        return "SET";
    }
    case var ᴛ when ᴛ == fieldTypeShort: {
        if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
            return "UNSIGNED SMALLINT";
        }
        return "SMALLINT";
    }
    case var ᴛ when ᴛ == fieldTypeString: {
        if ((fieldFlag)(mf.flags & flagEnum) != 0) {
            return "ENUM";
        } else if ((fieldFlag)(mf.flags & flagSet) != 0) {
            return "SET";
        }
        if (mf.charSet == binaryCollationID) {
            return "BINARY";
        }
        return "CHAR";
    }
    case var ᴛ when ᴛ == fieldTypeTime: {
        return "TIME";
    }
    case var ᴛ when ᴛ == fieldTypeTimestamp: {
        return "TIMESTAMP";
    }
    case var ᴛ when ᴛ == fieldTypeTiny: {
        if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
            return "UNSIGNED TINYINT";
        }
        return "TINYINT";
    }
    case var ᴛ when ᴛ == fieldTypeTinyBLOB: {
        if (mf.charSet != binaryCollationID) {
            return "TINYTEXT";
        }
        return "TINYBLOB";
    }
    case var ᴛ when ᴛ == fieldTypeVarChar: {
        if (mf.charSet == binaryCollationID) {
            return "VARBINARY";
        }
        return "VARCHAR";
    }
    case var ᴛ when ᴛ == fieldTypeVarString: {
        if (mf.charSet == binaryCollationID) {
            return "VARBINARY";
        }
        return "VARCHAR";
    }
    case var ᴛ when ᴛ == fieldTypeYear: {
        return "YEAR";
    }
    case var ᴛ when ᴛ == fieldTypeVector: {
        return "VECTOR";
    }
    default: {
        return "";
    }}

}

internal static reflect.Type scanTypeFloat32;
internal static void initᴛscanTypeFloat32() { scanTypeFloat32 = reflect.TypeFor<float32>(); }
internal static reflect.Type scanTypeFloat64;
internal static void initᴛscanTypeFloat64() { scanTypeFloat64 = reflect.TypeFor<float64>(); }
internal static reflect.Type scanTypeInt8;
internal static void initᴛscanTypeInt8() { scanTypeInt8 = reflect.TypeFor<int8>(); }
internal static reflect.Type scanTypeInt16;
internal static void initᴛscanTypeInt16() { scanTypeInt16 = reflect.TypeFor<int16>(); }
internal static reflect.Type scanTypeInt32;
internal static void initᴛscanTypeInt32() { scanTypeInt32 = reflect.TypeFor<int32>(); }
internal static reflect.Type scanTypeInt64;
internal static void initᴛscanTypeInt64() { scanTypeInt64 = reflect.TypeFor<int64>(); }
internal static reflect.Type scanTypeNullFloat;
internal static void initᴛscanTypeNullFloat() { scanTypeNullFloat = reflect.TypeFor<sql.NullFloat64>(); }
internal static reflect.Type scanTypeNullInt;
internal static void initᴛscanTypeNullInt() { scanTypeNullInt = reflect.TypeFor<sql.NullInt64>(); }
internal static reflect.Type scanTypeNullUint;
internal static void initᴛscanTypeNullUint() { scanTypeNullUint = reflect.TypeFor<sql.Null<uint64>>(); }
internal static reflect.Type scanTypeNullTime;
internal static void initᴛscanTypeNullTime() { scanTypeNullTime = reflect.TypeFor<sql.NullTime>(); }
internal static reflect.Type scanTypeUint8;
internal static void initᴛscanTypeUint8() { scanTypeUint8 = reflect.TypeFor<uint8>(); }
internal static reflect.Type scanTypeUint16;
internal static void initᴛscanTypeUint16() { scanTypeUint16 = reflect.TypeFor<uint16>(); }
internal static reflect.Type scanTypeUint32;
internal static void initᴛscanTypeUint32() { scanTypeUint32 = reflect.TypeFor<uint32>(); }
internal static reflect.Type scanTypeUint64;
internal static void initᴛscanTypeUint64() { scanTypeUint64 = reflect.TypeFor<uint64>(); }
internal static reflect.Type scanTypeString;
internal static void initᴛscanTypeString() { scanTypeString = reflect.TypeFor<@string>(); }
internal static reflect.Type scanTypeNullString;
internal static void initᴛscanTypeNullString() { scanTypeNullString = reflect.TypeFor<sql.NullString>(); }
internal static reflect.Type scanTypeBytes;
internal static void initᴛscanTypeBytes() { scanTypeBytes = reflect.TypeFor<slice<byte>>(); }
internal static reflect.Type scanTypeUnknown;
internal static void initᴛscanTypeUnknown() { scanTypeUnknown = reflect.TypeFor<ж<any>>(); }

partial struct mysqlField {
    internal @string tableName;
    internal @string name;
    internal uint32 length;
    internal fieldFlag flags;
    internal fieldType fieldType;
    internal byte decimals;
    internal uint8 charSet;
}

internal static reflect.Type scanType⁔(/*this*/ ref mysqlField mf) {
    var exprᴛ1 = mf.fieldType;
    var matchᴛ1 = false;
    if (exprᴛ1 == fieldTypeTiny) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
                return scanTypeUint8;
            }
            return scanTypeInt8;
        }
        return scanTypeNullInt;
    }
    if (exprᴛ1 == fieldTypeShort || exprᴛ1 == fieldTypeYear) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
                return scanTypeUint16;
            }
            return scanTypeInt16;
        }
        return scanTypeNullInt;
    }
    if (exprᴛ1 == fieldTypeInt24 || exprᴛ1 == fieldTypeLong) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
                return scanTypeUint32;
            }
            return scanTypeInt32;
        }
        return scanTypeNullInt;
    }
    if (exprᴛ1 == fieldTypeLongLong) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
                return scanTypeUint64;
            }
            return scanTypeInt64;
        }
        if ((fieldFlag)(mf.flags & flagUnsigned) != 0) {
            return scanTypeNullUint;
        }
        return scanTypeNullInt;
    }
    if (exprᴛ1 == fieldTypeFloat) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            return scanTypeFloat32;
        }
        return scanTypeNullFloat;
    }
    if (exprᴛ1 == fieldTypeDouble) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            return scanTypeFloat64;
        }
        return scanTypeNullFloat;
    }
    if (exprᴛ1 == fieldTypeBit || exprᴛ1 == fieldTypeTinyBLOB || exprᴛ1 == fieldTypeMediumBLOB || exprᴛ1 == fieldTypeLongBLOB || exprᴛ1 == fieldTypeBLOB || exprᴛ1 == fieldTypeVarString || exprᴛ1 == fieldTypeString || exprᴛ1 == fieldTypeGeometry || exprᴛ1 == fieldTypeVector) { matchᴛ1 = true;
        if (mf.charSet == binaryCollationID) {
            return scanTypeBytes;
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && (exprᴛ1 == fieldTypeDecimal || exprᴛ1 == fieldTypeNewDecimal || exprᴛ1 == fieldTypeVarChar || exprᴛ1 == fieldTypeEnum || exprᴛ1 == fieldTypeSet || exprᴛ1 == fieldTypeJSON || exprᴛ1 == fieldTypeTime)) { matchᴛ1 = true;
        if ((fieldFlag)(mf.flags & flagNotNULL) != 0) {
            return scanTypeString;
        }
        return scanTypeNullString;
    }
    if (exprᴛ1 == fieldTypeDate || exprᴛ1 == fieldTypeNewDate || exprᴛ1 == fieldTypeTimestamp || exprᴛ1 == fieldTypeDateTime) {
        return scanTypeNullTime;
    }
    if (!matchᴛ1) { /* default: */
        return scanTypeUnknown;
    }
    return default;

}

} // end mysql_package
