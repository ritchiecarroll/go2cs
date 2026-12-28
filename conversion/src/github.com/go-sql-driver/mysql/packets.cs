// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using bytes = bytes_package;
using tls = crypto.tls_package;
using driver = database.sql.driver_package;
using binary = encoding.binary_package;
using json = encoding.json_package;
using fmt = fmt_package;
using io = io_package;
using math = math_package;
using os = os_package;
using strconv = strconv_package;
using time = time_package;
using crypto;
using database.sql;
using encoding;
using net = net_package;

partial class mysql_package {

internal static (slice<byte>, error) readNext⁔(/*this*/ ж<mysqlConn> Ꮡmc, nint n) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (mc.buf.len() < n) {
        var err = mc.buf.fill(n, new readerFunc(Ꮡmc.readWithTimeout));
        if (err != nil) {
            return (default, err);
        }
    }
    return (mc.buf.readNext(n), default);
}

internal static (slice<byte>, error) readPacket⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    slice<byte> prevData = default;
    var invalidSequence = false;

    var readNext = (nint p1) => Ꮡmc.readNext(p1);
    if (mc.compress) {
        var recvʗ1 = mc.compIO;
        readNext = (nint p1) => recvʗ1.readNext(p1);
    }

    for (;;) {
        var (data, err) = readNext(4);
        if (err != nil) {
            Ꮡmc.close();
            var cerr = Ꮡmc.Ꮡcanceled.Value(); if (cerr != nil) {
                return (default, cerr);
            }
            mc.log(err);
            return (default, ErrInvalidConn);
        }

        nint pktLen = getUint24(data[..3]);
        var seq = data[3];

        if (seq != mc.sequence) {
            mc.log(fmt.Sprintf("[warn] unexpected sequence nr: expected %v, got %v"u8, mc.sequence, seq));
            if (!mc.compress) {
                if (len(prevData) > 0) {
                    Ꮡmc.close();
                    return (default, ErrPktSyncMul);
                }
                invalidSequence = true;
            }
        }
        mc.sequence = (uint8)(seq + 1);

        if (pktLen == 0) {
            if (prevData == nil) {
                mc.log(ErrMalformPkt);
                Ꮡmc.close();
                return (default, ErrInvalidConn);
            }
            return (prevData, default);
        }

        (data, err) = readNext(pktLen);
        if (err != nil) {
            Ꮡmc.close();
            var cerr = Ꮡmc.Ꮡcanceled.Value(); if (cerr != nil) {
                return (default, cerr);
            }
            mc.log(err);
            return (default, ErrInvalidConn);
        }

        if (pktLen < maxPacketSize) {
            if (prevData != nil) {
                data = appendꓸꓸꓸ(prevData, data);
            }
            if (invalidSequence) {
                Ꮡmc.close();
                if (data[0] != iERR) {
                    return (default, ErrPktSync);
                }
            }
            return (data, default);
        }

        prevData = appendꓸꓸꓸ(prevData, data);
    }
}

internal static error writePacket⁔(/*this*/ ж<mysqlConn> Ꮡmc, slice<byte> data) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    nint pktLen = len(data) - 4;
    if (pktLen > mc.maxAllowedPacket) {
        return ErrPktTooLarge;
    }

    var writeFunc = (slice<byte> p1) => Ꮡmc.writeWithTimeout(p1);
    if (mc.compress) {
        var recvʗ1 = mc.compIO;
        writeFunc = (slice<byte> p1) => recvʗ1.writePackets(p1);
    }

    for (;;) {
        nint size = min((nint)(maxPacketSize), pktLen);
        putUint24(data[..3], size);
        data[3] = mc.sequence;

        if (debug) {
            fmt.Fprintf(new os.FileжWriter(os.Stderr), "writePacket: size=%v seq=%v\n"u8, size, mc.sequence);
        }

        var (n, err) = writeFunc(data.slice(0, 4 + size));
        if (err != nil) {
            Ꮡmc.cleanup();
            var cerr = Ꮡmc.Ꮡcanceled.Value(); if (cerr != nil) {
                return cerr;
            }
            if (n == 0 && pktLen == len(data) - 4) {
                mc.log(err);
                return errBadConnNoWrite;
            } else {
                return err;
            }
        }
        if (n != 4 + size) {
            Ꮡmc.cleanup();
            return io.ErrShortWrite;
        }

        mc.sequence++;
        if (size != maxPacketSize) {
            return default;
        }
        pktLen -= size;
        data = data.slice(size);
    }
}

internal static (slice<byte> data, capabilityFlag capabilities, extendedCapabilityFlag extendedCapabilities, @string plugin, error err) readHandshakePacket⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    slice<byte> data = default;
    capabilityFlag capabilities = default;
    extendedCapabilityFlag extendedCapabilities = default;
    @string plugin = default;
    error err = default;
    ref var mc = ref Ꮡmc.DerefOrNull();

    (data, err) = Ꮡmc.readPacket();
    if (err != nil) {
        return (data, capabilities, extendedCapabilities, plugin, err);
    }

    if (data[0] == iERR) {
        err = Ꮡmc.handleErrorPacket(data);
        return (data, capabilities, extendedCapabilities, plugin, err);
    }

    if (data[0] < minProtocolVersion) {
        return (default, 0, 0, "", fmt.Errorf(
            "unsupported protocol version %d. Version %d or higher is required"u8,
            data[0],
            (nint)(minProtocolVersion)));
    }

    nint pos = 1 + bytes.IndexByte(data[1..], 0x00) + 1 + 4;

    var authData = data.slice(pos, pos + 8);

    pos += 8 + 1;

    capabilities = (capabilityFlag)(uint32)binary.LittleEndian.Uint16(data.slice(pos, pos + 2));
    if ((capabilityFlag)(capabilities & clientProtocol41) == 0) {
        return (default, capabilities, 0, "", ErrOldProtocol);
    }
    if ((capabilityFlag)(capabilities & clientSSL) == 0 && mc.cfg.TLS != nil) {
        if (mc.cfg.AllowFallbackToPlaintext) {
            mc.cfg.TLS = default;
        } else {
            return (default, capabilities, 0, "", ErrNoTLS);
        }
    }
    pos += 2;

    if (len(data) > pos) {
        pos += 3;
        capabilities |= (capabilityFlag)((((capabilityFlag)(uint32)binary.LittleEndian.Uint16(data.slice(pos, pos + 2))) << 16));
        pos += 2;
        pos += 7;
        if ((capabilityFlag)(capabilities & clientMySQL) == 0) {
            extendedCapabilities = (extendedCapabilityFlag)binary.LittleEndian.Uint32(data.slice(pos, pos + 4));
        }
        pos += 4;

        authData = appendꓸꓸꓸ(authData, data.slice(pos, pos + 12));
        pos += 13;

        nint end = bytes.IndexByte(data.slice(pos), 0x00); if (end != -1) {
            plugin = (@string)(data.slice(pos, pos + end));
        } else {
            plugin = (@string)(data.slice(pos));
        }

        array<byte> bΔ1 = new(20);
        copy(bΔ1[..], authData);
        return (bΔ1[..], capabilities, extendedCapabilities, plugin, default);
    }

    array<byte> b = new(8);
    copy(b[..], authData);
    return (b[..], capabilities, 0, plugin, default);
}

internal static void initCapabilities⁔(/*this*/ ref mysqlConn mc, capabilityFlag serverCapabilities, extendedCapabilityFlag serverExtCapabilities, ж<Config> Ꮡcfg) {
    ref var cfg = ref Ꮡcfg.DerefOrNull();

    var clientCapabilities = (capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)((capabilityFlag)(clientMySQL | clientLongFlag) | clientProtocol41) | clientSecureConn) | clientTransactions) | clientPluginAuthLenEncClientData) | clientLocalFiles) | clientPluginAuth) | clientMultiResults) | clientConnectAttrs) | clientDeprecateEOF);

    if (cfg.ClientFoundRows) {
        clientCapabilities |= (capabilityFlag)(clientFoundRows);
    }
    if (cfg.compress) {
        clientCapabilities |= (capabilityFlag)(clientCompress);
    }
    if (mc.cfg.TLS != nil) {
        clientCapabilities |= (capabilityFlag)(clientSSL);
    }

    if (mc.cfg.MultiStatements) {
        clientCapabilities |= (capabilityFlag)(clientMultiStatements);
    }
    nint n = len(cfg.DBName); if (n > 0) {
        clientCapabilities |= (capabilityFlag)(clientConnectWithDB);
    }

    mc.capabilities = (capabilityFlag)(clientCapabilities & serverCapabilities);

    mc.extCapabilities = (extendedCapabilityFlag)(clientCacheMetadata & serverExtCapabilities);
}

internal static error writeHandshakeResponsePacket⁔(/*this*/ ж<mysqlConn> Ꮡmc, slice<byte> authResp, @string plugin) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var (data, err) = mc.buf.takeSmallBuffer(4 * 3 + 24);
    if (err != nil) {
        Ꮡmc.cleanup();
        return err;
    }
    _ = data[4 * 3 + 23];

    binary.LittleEndian.PutUint32(data[4..], (uint32)mc.capabilities);

    binary.LittleEndian.PutUint32(data[8..], 0);

    data[12] = defaultCollationID;
    @string cname = mc.cfg.Collation; if (cname != ""u8) {
        var (colID, ok) = collations[cname, ꟷ];
        if (ok) {
            data[12] = colID;
        } else if (len(mc.cfg.charsets) > 0) {
            return fmt.Errorf("unknown collation: %q"u8, cname);
        }
    }

    nint pos = 13;
    if ((capabilityFlag)(mc.capabilities & clientMySQL) == 0) {
        for (; pos < 13 + 19; pos++) {
            data[pos] = 0;
        }
        binary.LittleEndian.PutUint32(data[(int)(13 + 19)..], (uint32)mc.extCapabilities);
    } else {
        for (; pos < 13 + 23; pos++) {
            data[pos] = 0;
        }
    }

    if (mc.cfg.TLS != nil) {
        var errΔ1 = Ꮡmc.writePacket(data); if (errΔ1 != nil) {
            return errΔ1;
        }

        var tlsConn = tls.Client(mc.netConn, mc.cfg.TLS);
        var errΔ2 = tlsConn.Handshake(); if (errΔ2 != nil) {
            var cerr = Ꮡmc.Ꮡcanceled.Value(); if (cerr != nil) {
                return cerr;
            }
            return errΔ2;
        }
        mc.netConn = new tls.ConnжConn(tlsConn);
    }

    if (len(mc.cfg.User) > 0) {
        data = append(data, mc.cfg.User.ꓸꓸꓸ);
    }
    data = append(data, (byte)0);

    data = appendLengthEncodedInteger(data, (uint64)len(authResp));
    data = appendꓸꓸꓸ(data, authResp);

    if ((capabilityFlag)(mc.capabilities & clientConnectWithDB) != 0) {
        data = append(data, mc.cfg.DBName.ꓸꓸꓸ);
        data = append(data, (byte)0);
    }

    data = append(data, plugin.ꓸꓸꓸ);
    data = append(data, (byte)0);

    if ((capabilityFlag)(mc.capabilities & clientConnectAttrs) != 0) {
        nint connAttrsLen = len(mc.connector.encodedAttributes);
        data = appendLengthEncodedInteger(data, (uint64)connAttrsLen);
        data = append(data, mc.connector.encodedAttributes.ꓸꓸꓸ);
    }

    return Ꮡmc.writePacket(data);
}

internal static error writeAuthSwitchPacket⁔(/*this*/ ж<mysqlConn> Ꮡmc, slice<byte> authData) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    nint pktLen = 4 + len(authData);
    var (data, err) = mc.buf.takeBuffer(pktLen);
    if (err != nil) {
        Ꮡmc.cleanup();
        return err;
    }

    copy(data[4..], authData);
    return Ꮡmc.writePacket(data);
}

internal static error writeCommandPacket⁔(/*this*/ ж<mysqlConn> Ꮡmc, byte command) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    mc.resetSequence();

    var (data, err) = mc.buf.takeSmallBuffer(4 + 1);
    if (err != nil) {
        return err;
    }

    data[4] = command;

    err = Ꮡmc.writePacket(data);
    mc.syncSequence();
    return err;
}

internal static error writeCommandPacketStr⁔(/*this*/ ж<mysqlConn> Ꮡmc, byte command, @string arg) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    mc.resetSequence();

    nint pktLen = 1 + len(arg);
    var (data, err) = mc.buf.takeBuffer(pktLen + 4);
    if (err != nil) {
        return err;
    }

    data[4] = command;

    copy(data[5..], arg);

    err = Ꮡmc.writePacket(data);
    mc.syncSequence();
    return err;
}

internal static error writeCommandPacketUint32⁔(/*this*/ ж<mysqlConn> Ꮡmc, byte command, uint32 arg) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    mc.resetSequence();

    var (data, err) = mc.buf.takeSmallBuffer(4 + 1 + 4);
    if (err != nil) {
        return err;
    }

    data[4] = command;

    binary.LittleEndian.PutUint32(data[5..], arg);

    err = Ꮡmc.writePacket(data);
    mc.syncSequence();
    return err;
}

internal static (slice<byte>, @string, error) readAuthResult⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    var (data, err) = Ꮡmc.readPacket();
    if (err != nil) {
        return (default, "", err);
    }

    switch (data[0]) {
    case iOK: {
        return (default, "", Ꮡmc.resultUnchanged().handleOkPacket(data));
    }
    case iAuthMoreData: {
        return (data[1..], "", err);
    }
    case iEOF: {
        if (len(data) == 1) {
            return (default, "mysql_old_password", default);
        }
        nint pluginEndIndex = bytes.IndexByte(data, 0x00);
        if (pluginEndIndex < 0) {
            return (default, "", ErrMalformPkt);
        }
        @string plugin = (@string)(data.slice(1, pluginEndIndex));
        var authData = data.slice(pluginEndIndex + 1);
        if (len(authData) > 0 && authData[len(authData) - 1] == 0) {
            authData = authData.slice(0, len(authData) - 1);
        }
        return (authData, plugin, default);
    }
    default: {
        return (default, "", Ꮡmc.handleErrorPacket(data));
    }}

}

internal static error readResultOK⁔(/*this*/ ж<okHandler> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var (data, err) = Ꮡmc.conn().readPacket();
    if (err != nil) {
        return err;
    }

    if (data[0] == iOK) {
        return mc.handleOkPacket(data);
    }
    return Ꮡmc.conn().handleErrorPacket(data);
}

internal static (nint, bool, error) readResultSetHeaderPacket⁔(/*this*/ ж<okHandler> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    mc.result.affectedRows = append(mc.result.affectedRows, (int64)0);
    mc.result.insertIds = append(mc.result.insertIds, (int64)0);

    var (data, err) = Ꮡmc.conn().readPacket();
    if (err != nil) {
        return (0, false, err);
    }

    switch (data[0]) {
    case iOK: {
        return (0, false, mc.handleOkPacket(data));
    }
    case iERR: {
        return (0, false, Ꮡmc.conn().handleErrorPacket(data));
    }
    case iLocalInFile: {
        return (0, false, Ꮡmc.handleInFileRequest((@string)(data[1..])));
    }}

    var (num, _, len) = readLengthEncodedInteger(data);

    if ((extendedCapabilityFlag)(mc.extCapabilities & clientCacheMetadata) != 0) {
        return ((nint)num, data[len] == 0x01, default);
    }
    return ((nint)num, true, default);
}

internal static error handleErrorPacket⁔(/*this*/ ж<mysqlConn> Ꮡmc, slice<byte> data) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if (data[0] != iERR) {
        return ErrMalformPkt;
    }

    ref var errno = ref heap<uint16>(binary.LittleEndian.Uint16(data[1..3]), out var Ꮡerrno);

    if ((errno == 1792 || errno == 1290 || errno == 1836) && mc.cfg.RejectReadOnly) {
        Ꮡmc.Close();
        return driver.ErrBadConn;
    }

    var me = Ꮡ(new MySQLError(Number: errno));

    nint pos = 3;

    if (data[3] == 0x23) {
        copy(me.SQLState[..], data[4..(int)(4 + 5)]);
        pos = 9;
    }

    me.Message = (@string)(data.slice(pos));

    return new MySQLErrorжerror(me);
}

internal static statusFlag readStatus(slice<byte> b) {
    return (statusFlag)(((statusFlag)(uint16)b[0]) | (statusFlag)(uint16)(((statusFlag)(uint16)b[1]) << 8));
}

internal static ж<okHandler> resultUnchanged⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    return Ꮡmc.Reinterpret<mysqlConn, okHandler>();
}

partial struct okHandler /*mysqlConn*/;

internal static ж<mysqlConn> conn⁔(/*this*/ ж<okHandler> Ꮡmc) {
    return Ꮡmc.Reinterpret<okHandler, mysqlConn>();
}

internal static ж<okHandler> clearResult⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    mc.result = new mysqlResult();
    return Ꮡmc.Reinterpret<mysqlConn, okHandler>();
}

internal static error handleOkPacket⁔(/*this*/ ref okHandler mc, slice<byte> data) {
    nint n = default, m = default;
    uint64 affectedRows = default, insertId = default;

    (affectedRows, _, n) = readLengthEncodedInteger(data[1..]);

    (insertId, _, m) = readLengthEncodedInteger(data.slice(1 + n));

    if (len(mc.result.affectedRows) > 0) {
        mc.result.affectedRows[len(mc.result.affectedRows) - 1] = (int64)affectedRows;
    }
    if (len(mc.result.insertIds) > 0) {
        mc.result.insertIds[len(mc.result.insertIds) - 1] = (int64)insertId;
    }

    mc.status = readStatus(data.slice(1 + n + m, 1 + n + m + 2));
    if ((statusFlag)(mc.status & statusMoreResultsExists) != 0) {
        return default;
    }

    return default;
}

internal static (slice<mysqlField>, error) readColumns⁔(/*this*/ ж<mysqlConn> Ꮡmc, nint count, slice<mysqlField> old) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var columns = new slice<mysqlField>(count);
    if (len(old) != count) {
        old = default;
    }

    foreach (var i in range(count)) {
        var (data, err) = Ꮡmc.readPacket();
        if (err != nil) {
            return (default, err);
        }

        (var pos, err) = skipLengthEncodedString(data);
        if (err != nil) {
            return (default, err);
        }

        (var n, err) = skipLengthEncodedString(data.slice(pos));
        if (err != nil) {
            return (default, err);
        }
        pos += n;

        if (mc.cfg.ColumnsWithAlias) {
            var (tableName, _, nΔ1, errΔ1) = readLengthEncodedString(data.slice(pos));
            if (errΔ1 != nil) {
                return (default, errΔ1);
            }
            pos += nΔ1;
            if (old != nil && old[i].tableName == ((sstring)tableName)) {
                columns[i].tableName = old[i].tableName;
            } else {
                columns[i].tableName = (@string)tableName;
            }
        } else {
            (n, err) = skipLengthEncodedString(data.slice(pos));
            if (err != nil) {
                return (default, err);
            }
            pos += n;
        }

        (n, err) = skipLengthEncodedString(data.slice(pos));
        if (err != nil) {
            return (default, err);
        }
        pos += n;

        (var name, _, n, err) = readLengthEncodedString(data.slice(pos));
        if (err != nil) {
            return (default, err);
        }
        if (old != nil && old[i].name == ((sstring)name)) {
            columns[i].name = old[i].name;
        } else {
            columns[i].name = (@string)name;
        }
        pos += n;

        (n, err) = skipLengthEncodedString(data.slice(pos));
        if (err != nil) {
            return (default, err);
        }
        pos += n;

        pos++;

        columns[i].charSet = data[pos];
        pos += 2;

        columns[i].length = binary.LittleEndian.Uint32(data.slice(pos, pos + 4));
        pos += 4;

        columns[i].fieldType = (fieldType)data[pos];
        pos++;

        columns[i].flags = (fieldFlag)binary.LittleEndian.Uint16(data.slice(pos, pos + 2));
        pos += 2;

        columns[i].decimals = data[pos];
    }

    {
        var err = Ꮡmc.skipEof(); if (err != nil) {
            return (default, err);
        }
    }
    return (columns, default);
}

internal static error readRow⁔(/*this*/ ref textRows rows, slice<driverꓸValue> dest) {
    var mc = rows.mc;

    if (rows.rs.done) {
        return io.EOF;
    }

    var (data, err) = mc.readPacket();
    if (err != nil) {
        return err;
    }

    if (data[0] == iEOF && len(data) <= 0xffffff) {
        if ((capabilityFlag)(mc.capabilities & clientDeprecateEOF) == 0) {
            mc.status = readStatus(data[3..]);
        } else {
            var (_, _, nΔ1) = readLengthEncodedInteger(data[1..]);
            var (_, _, m) = readLengthEncodedInteger(data.slice(1 + nΔ1));
            mc.status = readStatus(data.slice(1 + nΔ1 + m));
        }
        rows.rs.done = true;
        if (!rows.mysqlRows.HasNextResultSet()) {
            rows.mc = default;
        }
        return io.EOF;
    }
    if (data[0] == iERR) {
        rows.mc = default;
        return mc.handleErrorPacket(data);
    }

    nint n = default;
    bool isNull = default;
    nint pos = 0;

    foreach (var i in range(len(dest))) {
        slice<byte> buf = default;
        (buf, isNull, n, err) = readLengthEncodedString(data.slice(pos));
        pos += n;

        if (err != nil) {
            return err;
        }

        if (isNull) {
            dest[i] = default;
            continue;
        }

        switch (rows.rs.columns[i].fieldType) {
        case var ᴛ when ᴛ == fieldTypeTimestamp || ᴛ == fieldTypeDateTime || ᴛ == fieldTypeDate || ᴛ == fieldTypeNewDate: {
            if (mc.parseTime) {
                (dest[i], err) = parseDateTime(buf, mc.cfg.Loc);
            } else {
                dest[i] = buf;
            }
            break;
        }
        case var ᴛ when ᴛ == fieldTypeTiny || ᴛ == fieldTypeShort || ᴛ == fieldTypeInt24 || ᴛ == fieldTypeYear || ᴛ == fieldTypeLong: {
            (dest[i], err) = strconv.ParseInt((@string)buf, 10, 64);
            break;
        }
        case var ᴛ when ᴛ == fieldTypeLongLong: {
            if ((fieldFlag)(rows.rs.columns[i].flags & flagUnsigned) != 0) {
                (dest[i], err) = strconv.ParseUint((@string)buf, 10, 64);
            } else {
                (dest[i], err) = strconv.ParseInt((@string)buf, 10, 64);
            }
            break;
        }
        case var ᴛ when ᴛ == fieldTypeFloat: {
            float64 d = default;
            (d, err) = strconv.ParseFloat((@string)buf, 32);
            dest[i] = (float32)d;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeDouble: {
            (dest[i], err) = strconv.ParseFloat((@string)buf, 64);
            break;
        }
        default: {
            dest[i] = buf;
            break;
        }}

        if (err != nil) {
            return err;
        }
    }

    return default;
}

internal static error skipPackets⁔(/*this*/ ж<mysqlConn> Ꮡmc, nint n) {
    foreach (var _ᴛ1 in range(n)) {
        var (_, err) = Ꮡmc.readPacket(); if (err != nil) {
            return err;
        }
    }
    return default;
}

internal static error skipEof⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    if ((capabilityFlag)(mc.capabilities & clientDeprecateEOF) == 0) {
        var (_, err) = Ꮡmc.readPacket(); if (err != nil) {
            return err;
        }
    }
    return default;
}

internal static error skipColumns⁔(/*this*/ ж<mysqlConn> Ꮡmc, nint n) {
    var err = Ꮡmc.skipPackets(n); if (err != nil) {
        return err;
    }
    return Ꮡmc.skipEof();
}

internal static error skipRows⁔(/*this*/ ж<mysqlConn> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    for (;;) {
        var (data, err) = Ꮡmc.readPacket();
        if (err != nil) {
            return err;
        }

        switch (data[0]) {
        case iERR: {
            return Ꮡmc.handleErrorPacket(data);
        }
        case iEOF: {
            if (len(data) <= 0xffffff) {
                if ((capabilityFlag)(mc.capabilities & clientDeprecateEOF) == 0) {
                    mc.status = readStatus(data[3..]);
                } else {
                    var (_, _, n) = readLengthEncodedInteger(data[1..]);
                    var (_, _, m) = readLengthEncodedInteger(data.slice(1 + n));
                    mc.status = readStatus(data.slice(1 + n + m));
                }
                return default;
            }
            break;
        }}

    }
}

internal static (uint16, error) readPrepareResultPacket⁔(/*this*/ ref mysqlStmt stmt) {
    var (data, err) = stmt.mc.readPacket();
    if (err == nil) {
        if (data[0] != iOK) {
            return (0, stmt.mc.handleErrorPacket(data));
        }

        stmt.id = binary.LittleEndian.Uint32(data[1..5]);

        var columnCount = binary.LittleEndian.Uint16(data[5..7]);

        stmt.paramCount = (nint)binary.LittleEndian.Uint16(data[7..9]);

        return (columnCount, default);
    }
    return (0, err);
}

internal static error writeCommandLongData⁔(/*this*/ ref mysqlStmt stmt, nint paramID, slice<byte> arg) {
    nint maxLen = stmt.mc.maxAllowedPacket - 1;
    nint pktLen = maxLen;

    UntypedInt dataOffset = /* 1 + 4 + 2 */ 7;

    var data = new slice<byte>(4 + 1 + 4 + 2 + len(arg));

    copy(data[(int)(4 + dataOffset)..], arg);

    for (nint argLen = len(arg); argLen > 0; argLen -= pktLen - (nint)dataOffset) {
        if ((nint)dataOffset + argLen < maxLen) {
            pktLen = (nint)dataOffset + argLen;
        }

        data[4] = comStmtSendLongData;

        binary.LittleEndian.PutUint32(data[5..], stmt.id);

        binary.LittleEndian.PutUint16(data[9..], (uint16)paramID);

        var err = stmt.mc.writePacket(data.slice(0, 4 + pktLen));
        stmt.mc.resetSequence();
        if (err == nil) {
            data = data.slice(pktLen - (nint)dataOffset);
            continue;
        }
        return err;
    }

    return default;
}

internal static error writeExecutePacket⁔(/*this*/ ref mysqlStmt stmt, slice<driverꓸValue> args) {
    var paramValuesᴷ = new stackAppend<byte>();

    if (len(args) != stmt.paramCount) {
        return fmt.Errorf(
            "argument count mismatch (got: %d; has: %d)"u8,
            len(args),
            stmt.paramCount);
    }

    const nint minPktLen = /* 4 + 1 + 4 + 1 + 4 */ 14;
    var mc = stmt.mc;

    nint longDataSize = max(quo(mc.maxAllowedPacket, (stmt.paramCount + 1)), 64);

    mc.resetSequence();

    slice<byte> data = default;
    error err = default;

    if (len(args) == 0) {
        (data, err) = mc.Ꮡbuf.takeBuffer(minPktLen);
    } else {
        (data, err) = mc.Ꮡbuf.takeCompleteBuffer();
    }
    if (err != nil) {
        return err;
    }

    data[4] = comStmtExecute;

    binary.LittleEndian.PutUint32(data[5..], stmt.id);

    data[9] = 0x00;

    binary.LittleEndian.PutUint32(data[10..], 1);

    if (len(args) > 0) {
        nint pos = minPktLen;

        slice<byte> nullMask = default;
        nint maskLen = (len(args) + 7) / 8;
        nint typesLen = 1 + 2 * len(args); if (pos + maskLen + typesLen >= cap(data)) {
            var tmp = new slice<byte>(pos + maskLen + typesLen);
            copy(tmp.slice(0, pos), data.slice(0, pos));
            data = tmp;
            nullMask = data.slice(pos, pos + maskLen);
            pos += maskLen;
        } else {
            nullMask = data.slice(pos, pos + maskLen);
            foreach (var i in range(len(nullMask))) {
                nullMask[i] = 0;
            }
            pos += maskLen;
        }

        data[pos] = 0x01;
        pos++;

        var paramTypes = data.slice(pos);
        pos += len(args) * 2;

        var paramValues = data.slice(pos, pos);
        nint valuesCap = cap(paramValues);

        foreach (var (i, vᴛ1) in range(args)) {
            var arg = vᴛ1;

            if (arg == nil) {
                nullMask[i / 8] |= (byte)((byte)(1 << (int)((nuint)i & 7)));
                paramTypes[i + i] = (byte)fieldTypeNULL;
                paramTypes[i + i + 1] = 0x00;
                continue;
            }

            {
                var (v, ok) = arg._<json.RawMessage>(ᐧ); if (ok) {
                    arg = (slice<byte>)v;
                }
            }
            switch (arg.type()) {
            case int64 v: {
                paramTypes[i + i] = (byte)fieldTypeLongLong;
                paramTypes[i + i + 1] = 0x00;
                paramValues = binary.LittleEndian.AppendUint64(paramValues, (uint64)v);
                break;
            }
            case uint64 v: {
                paramTypes[i + i] = (byte)fieldTypeLongLong;
                paramTypes[i + i + 1] = 0x80;
                paramValues = binary.LittleEndian.AppendUint64(paramValues, (uint64)v);
                break;
            }
            case float64 v: {
                paramTypes[i + i] = (byte)fieldTypeDouble;
                paramTypes[i + i + 1] = 0x00;
                var evalᴛ1 = math.Float64bits(v);
                paramValues = binary.LittleEndian.AppendUint64(paramValues, evalᴛ1);
                break;
            }
            case bool v: {
                paramTypes[i + i] = (byte)fieldTypeTiny;
                paramTypes[i + i + 1] = 0x00;

                if (v) {
                    paramValues = append(paramValuesᴷ, paramValues, (byte)0x01);
                } else {
                    paramValues = append(paramValues, (byte)0x00);
                }
                break;
            }
            case slice<byte> v: {
                if (v != nil) {
                    paramTypes[i + i] = (byte)fieldTypeString;
                    paramTypes[i + i + 1] = 0x00;

                    if (len(v) < longDataSize) {
                        paramValues = appendLengthEncodedInteger(paramValues,
                            (uint64)len(v));
                        paramValues = appendꓸꓸꓸ(paramValues, v);
                    } else {
                        var errΔ1 = stmt.writeCommandLongData(i, v); if (errΔ1 != nil) {
                            return errΔ1;
                        }
                    }
                    continue;
                }

                nullMask[i / 8] |= (byte)((byte)(1 << (int)((nuint)i & 7)));
                paramTypes[i + i] = (byte)fieldTypeNULL;
                paramTypes[i + i + 1] = 0x00;
                break;
            }
            case @string v: {
                paramTypes[i + i] = (byte)fieldTypeString;
                paramTypes[i + i + 1] = 0x00;

                if (len(v) < longDataSize) {
                    paramValues = appendLengthEncodedInteger(paramValues,
                        (uint64)len(v));
                    paramValues = append(paramValues, v.ꓸꓸꓸ);
                } else {
                    var errΔ2 = stmt.writeCommandLongData(i, slice<byte>(v)); if (errΔ2 != nil) {
                        return errΔ2;
                    }
                }
                break;
            }
            case time.Time v: {
                paramTypes[i + i] = (byte)fieldTypeString;
                paramTypes[i + i + 1] = 0x00;

                array<byte> a = new(64);
                slice<byte> b = a[..0];

                if (v.IsZero()) {
                    b = append(b, ((@string)"0000-00-00").ꓸꓸꓸ);
                } else {
                    (b, err) = appendDateTime(b, v.In(mc.cfg.Loc), mc.cfg.timeTruncate);
                    if (err != nil) {
                        return err;
                    }
                }

                paramValues = appendLengthEncodedInteger(paramValues,
                    (uint64)len(b));
                paramValues = appendꓸꓸꓸ(paramValues, b);
                break;
            }
            default: {
                var v = arg;
                return fmt.Errorf("cannot convert type: %T"u8, arg);
            }}
        }

        if (valuesCap != cap(paramValues)) {
            data = appendꓸꓸꓸ(data.slice(0, pos), paramValues);
            mc.Ꮡbuf.store(data);
        }

        pos += len(paramValues);
        data = data.slice(0, pos);
    }

    err = mc.writePacket(data);
    mc.syncSequence();
    return err;
}

internal static error discardResults⁔(/*this*/ ж<okHandler> Ꮡmc) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    while ((statusFlag)(mc.status & statusMoreResultsExists) != 0) {
        var (resLen, _, err) = Ꮡmc.readResultSetHeaderPacket();
        if (err != nil) {
            return err;
        }
        if (resLen > 0) {
            var errΔ1 = Ꮡmc.conn().skipColumns(resLen); if (errΔ1 != nil) {
                return errΔ1;
            }
            var errΔ2 = Ꮡmc.conn().skipRows(); if (errΔ2 != nil) {
                return errΔ2;
            }
        }
    }
    return default;
}

internal static error readRow⁔(/*this*/ ref binaryRows rows, slice<driverꓸValue> dest) {
    var (data, err) = rows.mc.readPacket();
    if (err != nil) {
        return err;
    }

    if (data[0] != iOK) {
        if (data[0] == iEOF) {
            if ((capabilityFlag)(rows.mc.capabilities & clientDeprecateEOF) == 0) {
                var evalᴛ1 = data[3..];
                var evalᴛ2 = readStatus(evalᴛ1);
                rows.mc.status = evalᴛ2;
            } else {
                var (_, _, n) = readLengthEncodedInteger(data[1..]);
                var (_, _, m) = readLengthEncodedInteger(data.slice(1 + n));
                var evalᴛ3 = data.slice(1 + n + m);
                var evalᴛ4 = readStatus(evalᴛ3);
                rows.mc.status = evalᴛ4;
            }
            rows.rs.done = true;
            if (!rows.mysqlRows.HasNextResultSet()) {
                rows.mc = default;
            }
            return io.EOF;
        }
        var mc = rows.mc;
        rows.mc = default;

        return mc.handleErrorPacket(data);
    }

    nint pos = 1 + ((len(dest) + 7 + 2) >> 3);
    var nullMask = data.slice(1, pos);

    foreach (var i in range(len(dest))) {
        if (((byte)((nullMask[((i + 2) >> 3)].Rsh((nuint)((i + 2) & 7))) & 1)) == 1) {
            dest[i] = default;
            continue;
        }

        switch (rows.rs.columns[i].fieldType) {
        case var ᴛ when ᴛ == fieldTypeNULL: {
            dest[i] = default;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeTiny: {
            if ((fieldFlag)(rows.rs.columns[i].flags & flagUnsigned) != 0) {
                dest[i] = (int64)data[pos];
            } else {
                dest[i] = (int64)(int8)data[pos];
            }
            pos++;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeShort || ᴛ == fieldTypeYear: {
            if ((fieldFlag)(rows.rs.columns[i].flags & flagUnsigned) != 0) {
                dest[i] = (int64)binary.LittleEndian.Uint16(data.slice(pos, pos + 2));
            } else {
                dest[i] = (int64)(int16)binary.LittleEndian.Uint16(data.slice(pos, pos + 2));
            }
            pos += 2;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeInt24 || ᴛ == fieldTypeLong: {
            if ((fieldFlag)(rows.rs.columns[i].flags & flagUnsigned) != 0) {
                dest[i] = (int64)binary.LittleEndian.Uint32(data.slice(pos, pos + 4));
            } else {
                dest[i] = (int64)(int32)binary.LittleEndian.Uint32(data.slice(pos, pos + 4));
            }
            pos += 4;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeLongLong: {
            if ((fieldFlag)(rows.rs.columns[i].flags & flagUnsigned) != 0) {
                var val = binary.LittleEndian.Uint64(data.slice(pos, pos + 8));
                if (val > math.MaxInt64) {
                    dest[i] = uint64ToString(val);
                } else {
                    dest[i] = (int64)val;
                }
            } else {
                dest[i] = (int64)binary.LittleEndian.Uint64(data.slice(pos, pos + 8));
            }
            pos += 8;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeFloat: {
            dest[i] = math.Float32frombits(binary.LittleEndian.Uint32(data.slice(pos, pos + 4)));
            pos += 4;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeDouble: {
            dest[i] = math.Float64frombits(binary.LittleEndian.Uint64(data.slice(pos, pos + 8)));
            pos += 8;
            continue;
            break;
        }
        case var ᴛ when ᴛ == fieldTypeDecimal || ᴛ == fieldTypeNewDecimal || ᴛ == fieldTypeVarChar || ᴛ == fieldTypeBit || ᴛ == fieldTypeEnum || ᴛ == fieldTypeSet || ᴛ == fieldTypeTinyBLOB || ᴛ == fieldTypeMediumBLOB || ᴛ == fieldTypeLongBLOB || ᴛ == fieldTypeBLOB || ᴛ == fieldTypeVarString || ᴛ == fieldTypeString || ᴛ == fieldTypeGeometry || ᴛ == fieldTypeJSON || ᴛ == fieldTypeVector: {
            bool isNull = default;
            nint n = default;
            (dest[i], isNull, n, err) = readLengthEncodedString(data.slice(pos));
            pos += n;
            if (err == nil) {
                if (!isNull) {
                    continue;
                } else {
                    dest[i] = default;
                    continue;
                }
            }
            return err;
        }
        case var ᴛ when ᴛ == fieldTypeDate || ᴛ == fieldTypeNewDate || ᴛ == fieldTypeTime || ᴛ == fieldTypeTimestamp || ᴛ == fieldTypeDateTime: {
            var (num, isNull, n) = readLengthEncodedInteger(data.slice(pos));
            pos += n;

            switch (ᐧ) {
            case {} when isNull: {
                dest[i] = default;
                continue;
                break;
            }
            case {} when rows.rs.columns[i].fieldType == fieldTypeTime: {
                uint8 dstlen = default;
                {
                    var decimals = rows.rs.columns[i].decimals;
                    switch (decimals) {
                    case 0x00 or 0x1f: {
                        dstlen = 8;
                        break;
                    }
                    case 1 or 2 or 3 or 4 or 5 or 6: {
                        dstlen = (uint8)(8 + 1 + decimals);
                        break;
                    }
                    default: {
                        return fmt.Errorf(
                            "protocol error, illegal decimals value %d"u8,
                            rows.rs.columns[i].decimals);
                    }}
                }

                (dest[i], err) = formatBinaryTime(data.slice(pos, pos + (nint)num), dstlen);
                break;
            }
            case {} when rows.mc.parseTime: {
                (dest[i], err) = parseBinaryDateTime(num, data.slice(pos), rows.mc.cfg.Loc);
                break;
            }
            default: {
                uint8 dstlen = default;
                if (rows.rs.columns[i].fieldType == fieldTypeDate) {
                    dstlen = 10;
                } else {
                    var decimals = rows.rs.columns[i].decimals;
                    switch (decimals) {
                    case 0x00 or 0x1f: {
                        dstlen = 19;
                        break;
                    }
                    case 1 or 2 or 3 or 4 or 5 or 6: {
                        dstlen = (uint8)(19 + 1 + decimals);
                        break;
                    }
                    default: {
                        return fmt.Errorf(
                            "protocol error, illegal decimals value %d"u8,
                            rows.rs.columns[i].decimals);
                    }}

                }
                (dest[i], err) = formatBinaryDateTime(data.slice(pos, pos + (nint)num), dstlen);
                break;
            }}

            if (err == nil) {
                pos += (nint)num;
                continue;
            } else {
                return err;
            }
            break;
        }
        default: {
            return fmt.Errorf("unknown field type %d"u8, rows.rs.columns[i].fieldType);
        }}

    }

    return default;
}

} // end mysql_package
