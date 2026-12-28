// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2013 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using errors = errors_package;
using fmt = fmt_package;
using log = log_package;
using os = os_package;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;

partial class mysql_package {

public static error ErrInvalidConn = errors.New("invalid connection");
public static error ErrMalformPkt = errors.New("malformed packet");
public static error ErrNoTLS = errors.New("TLS requested but server does not support TLS");
public static error ErrCleartextPassword = errors.New("this user requires clear text authentication. If you still want to use it, please add 'allowCleartextPasswords=1' to your DSN");
public static error ErrNativePassword = errors.New("this user requires mysql native password authentication");
public static error ErrOldPassword = errors.New("this user requires old password authentication. If you still want to use it, please add 'allowOldPasswords=1' to your DSN. See also https://github.com/go-sql-driver/mysql/wiki/old_passwords");
public static error ErrUnknownPlugin = errors.New("this authentication plugin is not supported");
public static error ErrOldProtocol = errors.New("MySQL server does not support required protocol 41+");
public static error ErrPktSync = errors.New("commands out of sync. You can't run this command now");
public static error ErrPktSyncMul = errors.New("commands out of sync. Did you run multiple statements at once?");
public static error ErrPktTooLarge = errors.New("packet for query is too large. Try adjusting the `Config.MaxAllowedPacket`");
public static error ErrBusyBuffer = errors.New("busy buffer");
internal static error errBadConnNoWrite = errors.New("bad connection");

internal static Logger defaultLogger = ((Logger)new log_LoggerжLogger(log.New(new os.FileжWriter(os.Stderr), "[mysql] ", (nint)((nint)log.Ldate | (nint)log.Ltime))));

partial interface Logger {
    void Print(params ꓸꓸꓸany vʗp);
}

partial struct NopLogger {
}

internal static void Print⁔(/*this*/ ref NopLogger nl, params ꓸꓸꓸany _ʗp) { }

public static error SetLogger(Logger logger) {
    if (logger == nil) {
        return errors.New("logger is nil");
    }
    defaultLogger = logger;
    return default;
}

partial struct MySQLError {
    public uint16 Number;
    public array<byte> SQLState = new(5);
    public @string Message;
}

internal static @string Error⁔(/*this*/ ref MySQLError me) {
    if (me.SQLState != new byte[]{}.array(5)) {
        return fmt.Sprintf("Error %d (%s): %s"u8, me.Number, me.SQLState, me.Message);
    }

    return fmt.Sprintf("Error %d: %s"u8, me.Number, me.Message);
}

internal static bool Is⁔(/*this*/ ref MySQLError me, error err) {
    var (merr, ok) = err._<ж<MySQLError>>(ᐧ); if (ok) {
        return merr.Number == me.Number;
    }
    return false;
}

} // end mysql_package
