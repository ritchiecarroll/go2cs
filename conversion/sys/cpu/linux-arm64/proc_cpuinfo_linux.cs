// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using errors = errors_package;
using io = io_package;
using os = os_package;
using strings = strings_package;

partial class cpu_package {

internal static error readLinuxProcCPUInfo() { GoFrame ᒐ = default; try {
    var (f, err) = os.Open("/proc/cpuinfo");
    if (err != nil) {
        return err;
    }
    var fʗ1 = f;
    defer(() => fʗ1.Close(), ref ᒐ);

    array<byte> buf = new(1024); /* (1 << 10) */
    (var n, err) = io.ReadFull(new os_FileжReader(f), buf[..]);
    if (err != nil && !AreEqual(err, io.ErrUnexpectedEOF)) {
        return err;
    }
    @string @in = (@string)(buf.slice(0, n));
    @string features = "\nFeatures	: ";
    nint i = strings.Index(@in, features);
    if (i == -1) {
        return errors.New("no CPU features found");
    }
    @in = @in.slice(i + len(features));
    nint iΔ1 = strings.Index(@in, "\n"); if (iΔ1 != -1) {
        @in = @in.slice(0, iΔ1);
    }
    var m = new map<@string, ж<bool>>{};

    initOptions();
    foreach (var (_, o) in range(options)) {
        m[o.Name] = o.Feature;
    }
    m["evtstrm"] = ᏑARM64.of(ARM64ᴛ1.ᏑHasEVTSTRM);

    foreach (var (_, fΔ1) in range(strings.Fields(@in))) {
        var (p, ok) = m[fΔ1, ꟷ]; if (ok) {
            p.Value = true;
        }
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end cpu_package
