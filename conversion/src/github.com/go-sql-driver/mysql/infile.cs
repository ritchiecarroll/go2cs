// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2013 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using fmt = fmt_package;
using io = io_package;
using os = os_package;
using strings = strings_package;
using sync = sync_package;
using fs = go.io.fs_package;
using go.io;

partial class mysql_package {

internal static map<@string, EmptyStruct> fileRegister;
internal static readonly ж<sync.RWMutex> ᏑfileRegisterLock = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex fileRegisterLock => ref ((StaticBox<sync.RWMutex>)ᏑfileRegisterLock).ValueSlot;
internal static map<@string, Func<io.Reader>> readerRegister;
internal static readonly ж<sync.RWMutex> ᏑreaderRegisterLock = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex readerRegisterLock => ref ((StaticBox<sync.RWMutex>)ᏑreaderRegisterLock).ValueSlot;

public static void RegisterLocalFile(@string filePath) {
    ᏑfileRegisterLock.Lock();
    if (fileRegister == nil) {
        fileRegister = new map<@string, EmptyStruct>();
    }

    var evalᴛ1 = strings.Trim(filePath, @"""");
    fileRegister[evalᴛ1] = new EmptyStruct();
    ᏑfileRegisterLock.Unlock();
}

public static void DeregisterLocalFile(@string filePath) {
    ᏑfileRegisterLock.Lock();
    var evalᴛ1 = strings.Trim(filePath, @"""");
    delete(fileRegister, evalᴛ1);
    ᏑfileRegisterLock.Unlock();
}

public static void RegisterReaderHandler(@string name, Func<io.Reader> handler) {
    ᏑreaderRegisterLock.Lock();
    if (readerRegister == nil) {
        readerRegister = new map<@string, Func<io.Reader>>();
    }

    readerRegister[name] = handler;
    ᏑreaderRegisterLock.Unlock();
}

public static void DeregisterReaderHandler(@string name) {
    ᏑreaderRegisterLock.Lock();
    delete(readerRegister, name);
    ᏑreaderRegisterLock.Unlock();
}

internal static partial void deferredClose(ref error err, io.Closer closer) {
    var closeErr = closer.Close();
    if (err == nil) {
        err = closeErr;
    }
}

internal static UntypedInt defaultPacketSize => /* 16 * 1024 */ 16384;

internal static error /*err*/ handleInFileRequest⁔(/*this*/ ж<okHandler> Ꮡmc, @string name) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var mc = ref Ꮡmc.DerefOrNull();
    ref var err = ref Ꮡerr.ValueSlot;

    io.Reader rdr = default;
    nint packetSize = min(mc.maxWriteSize, (nint)(defaultPacketSize));

    {
        nint idx = strings.Index(name, "Reader::"); if (idx == 0 || (idx > 0 && name[idx - 1] == '/')) {
            name = name.slice(idx + 8);

            ᏑreaderRegisterLock.RLock();
            var (handler, inMap) = readerRegister[name, ꟷ];
            ᏑreaderRegisterLock.RUnlock();

            if (inMap) {
                rdr = handler();
                if (rdr != nil) {
                    {
                        var (cl, ok) = rdr._<io.Closer>(ᐧ); if (ok) {
                            defer((ᴛ1, ᴛ2) => deferredClose(ref ᴛ1.DerefOrNull(), ᴛ2), Ꮡerr, cl, ref ᒐ);
                        }
                    }
                } else {
                    err = fmt.Errorf("reader '%s' is <nil>"u8, name);
                }
            } else {
                err = fmt.Errorf("reader '%s' is not registered"u8, name);
            }
        } else {
            name = strings.Trim(name, @"""");
            ᏑfileRegisterLock.RLock();
            var (_, exists) = fileRegister[name, ꟷ];
            ᏑfileRegisterLock.RUnlock();
            if (mc.cfg.AllowAllFiles || exists) {
                ж<os.File> @file = default;
                fs.FileInfo fi = default;

                {
                    (@file, err) = os.Open(name); if (err == nil) {
                        defer((ᴛ1, ᴛ2) => deferredClose(ref ᴛ1.DerefOrNull(), ᴛ2), Ꮡerr, new os_FileжCloser(@file), ref ᒐ);

                        (fi, err) = @file.Stat(); if (err == nil) {
                            rdr = new os_FileжReader(@file);
                            nint fileSize = (nint)fi.Size(); if (fileSize < packetSize) {
                                packetSize = fileSize;
                            }
                        }
                    }
                }
            } else {
                err = fmt.Errorf("local file '%s' is not registered"u8, name);
            }
        }
    }

    slice<byte> data = default;

    if (err == nil && packetSize > 0) {
        data = new slice<byte>(4 + packetSize);
        nint n = default;
        while (err == nil) {
            (n, err) = rdr.Read(data[4..]);
            if (n > 0) {
                var ioErr = Ꮡmc.conn().writePacket(data.slice(0, 4 + n)); if (ioErr != nil) {
                    err = ioErr; goto ᒐdone;
                }
            }
        }
        if (AreEqual(err, io.EOF)) {
            err = default;
        }
    }

    if (data == nil) {
        data = new slice<byte>(4);
    }
    {
        var ioErr = Ꮡmc.conn().writePacket(data[..4]); if (ioErr != nil) {
            err = ioErr; goto ᒐdone;
        }
    }
    Ꮡmc.conn().syncSequence();

    if (err == nil) {
        err = Ꮡmc.readResultOK(); goto ᒐdone;
    }

    Ꮡmc.conn().readPacket();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return Ꮡerr.ValueSlot; }

} // end mysql_package
