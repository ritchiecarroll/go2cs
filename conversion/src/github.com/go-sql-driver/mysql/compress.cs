// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2024 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using bytes = bytes_package;
using zlib = compress.zlib_package;
using fmt = fmt_package;
using io = io_package;
using sync = sync_package;
using compress;

partial class mysql_package {

internal static ж<sync.Pool> zrPool;
internal static ж<sync.Pool> zwPool;

internal static void init() {
    zrPool = Ꮡ(new sync.Pool(
        New: [GoFunc("init.0.func1")] () => default
    ));
    zwPool = Ꮡ(new sync.Pool(
        New: [GoFunc("init.0.func2")] () => {
            var (zw, err) = zlib.NewWriterLevel(new bytes_BufferжWriter(@new<bytes.Buffer>()), 2);
            if (err != nil) {
                throw panic(err);
            }
            return zw.OrTypedNil();
        }
    ));
}

internal static partial (nint, error) zDecompress(slice<byte> src, ж<bytes.Buffer> Ꮡdst) {
    ref var dst = ref Ꮡdst.DerefOrNull();

    var br = bytes.NewReader(src);
    io.ReadCloser zr = default;
    error err = default;

    var a = zrPool.Get(); if (a == nil) {
        (zr, err) = zlib.NewReader(new bytes_ReaderжReader(br)); if (err != nil) {
            return (0, err);
        }
    } else {
        zr = a._<io.ReadCloser>();
        var errΔ1 = zr._<zlib.Resetter>().Reset(new bytes_ReaderжReader(br), default); if (errΔ1 != nil) {
            return (0, errΔ1);
        }
    }

    var (n, _) = dst.ReadFrom(zr);
    err = zr.Close();
    zrPool.Put(zr);
    return ((nint)n, err);
}

internal static error zCompress(slice<byte> src, io.Writer dst) {
    var zw = zwPool.Get()._<ж<zlib.Writer>>();
    zw.Reset(dst);
    var (_, errΔ1) = zw.Write(src); if (errΔ1 != nil) {
        return errΔ1;
    }
    var err = zw.Close();
    zwPool.Put(zw.OrTypedNil());
    return err;
}

partial struct compIO {
    internal ж<mysqlConn> mc;
    internal bytes.Buffer buff;
}

internal static ж<compIO> newCompIO(ж<mysqlConn> mc) {
    return Ꮡ(new compIO(
        mc: mc
    ));
}

internal static void reset⁔(/*this*/ ref compIO c) {
    c.buff.Reset();
}

internal static (slice<byte>, error) readNext⁔(/*this*/ ж<compIO> Ꮡc, nint need) {
    ref var c = ref Ꮡc.DerefOrNull();

    while (c.buff.Len() < need) {
        var err = Ꮡc.readCompressedPacket(); if (err != nil) {
            return (default, err);
        }
    }
    var data = c.buff.Next(need);
    return (data.slice(0, need, need), default);
}

internal static error readCompressedPacket⁔(/*this*/ ж<compIO> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    var (header, err) = c.mc.readNext(7);
    if (err != nil) {
        return err;
    }
    _ = header[6];

    nint comprLength = getUint24(header[0..3]);
    var compressionSequence = header[3];
    nint uncompressedLength = getUint24(header[4..7]);
    if (debug) {
        fmt.Printf("uncompress cmplen=%v uncomplen=%v pkt_cmp_seq=%v expected_cmp_seq=%v\n"u8,
            comprLength, uncompressedLength, compressionSequence, c.mc.sequence);
    }
    if (debug && compressionSequence != c.mc.compressSequence) {
        fmt.Printf("WARN: unexpected cmpress seq nr: expected %v, got %v"u8,
            c.mc.compressSequence, compressionSequence);
    }
    c.mc.compressSequence = (uint8)(compressionSequence + 1);

    (var comprData, err) = c.mc.readNext(comprLength);
    if (err != nil) {
        return err;
    }

    if (uncompressedLength == 0) {
        c.buff.Write(comprData);
        return default;
    }

    c.buff.Grow(uncompressedLength);
    (var nread, err) = zDecompress(comprData, Ꮡc.Ꮡbuff);
    if (err != nil) {
        return err;
    }
    if (nread != uncompressedLength) {
        return fmt.Errorf("invalid compressed packet: uncompressed length in header is %d, actual %d"u8,
            uncompressedLength, nread);
    }
    return default;
}

internal static UntypedInt minCompressLength => 150;
internal static UntypedInt maxPayloadLen => /* maxPacketSize - 4 */ 16777211;

internal static (nint, error) writePackets⁔(/*this*/ ж<compIO> Ꮡc, slice<byte> packets) {
    ref var c = ref Ꮡc.DerefOrNull();

    nint totalBytes = len(packets);
    var blankHeader = new slice<byte>(7);
    var buf = Ꮡc.Ꮡbuff;

    while (len(packets) > 0) {
        nint payloadLen = min((nint)(maxPayloadLen), len(packets));
        var payload = packets.slice(0, payloadLen);
        nint uncompressedLen = payloadLen;

        buf.Reset();
        buf.Write(blankHeader);

        if (uncompressedLen < minCompressLength) {
            buf.Write(payload);
            uncompressedLen = 0;
        } else {
            var err = zCompress(payload, new bytes_BufferжWriter(buf));
            if (debug && err != nil) {
                fmt.Printf("zCompress error: %v"u8, err);
            }
            if (err != nil || buf.Len() >= uncompressedLen) {
                buf.Reset();
                buf.Write(blankHeader);
                buf.Write(payload);
                uncompressedLen = 0;
            }
        }

        {
            var (n, err) = c.writeCompressedPacket(buf.Bytes(), uncompressedLen); if (err != nil) {
                return (totalBytes - len(packets) + n, err);
            }
        }
        packets = packets.slice(payloadLen);
    }

    return (totalBytes, default);
}

internal static (nint, error) writeCompressedPacket⁔(/*this*/ ref compIO c, slice<byte> data, nint uncompressedLen) {
    var mc = c.mc;
    nint comprLength = len(data) - 7;
    if (debug) {
        fmt.Printf(
            "writeCompressedPacket: comprLength=%v, uncompressedLen=%v, seq=%v\n"u8,
            comprLength, uncompressedLen, mc.compressSequence);
    }

    putUint24(data[0..3], comprLength);
    data[3] = mc.compressSequence;
    putUint24(data[4..7], uncompressedLen);

    mc.compressSequence++;
    return mc.writeWithTimeout(data);
}

} // end mysql_package
