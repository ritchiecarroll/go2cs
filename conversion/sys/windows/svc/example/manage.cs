// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using fmt = fmt_package;
using time = time_package;
using svc = golang.org.x.sys.windows.svc_package;
using mgr = golang.org.x.sys.windows.svc.mgr_package;
using golang.org.x.sys.windows;
using golang.org.x.sys.windows.svc;

partial class main_package {

internal static error startService(@string name) { GoFrame ᒐ = default; try {
    var (m, err) = mgr.Connect();
    if (err != nil) {
        return err;
    }
    var mʗ1 = m;
    defer(() => mʗ1.Disconnect(), ref ᒐ);
    (var s, err) = m.OpenService(name);
    if (err != nil) {
        return fmt.Errorf("could not access service: %v"u8, err);
    }
    var sʗ1 = s;
    defer(() => sʗ1.Close(), ref ᒐ);
    err = s.Start("is", "manual-started");
    if (err != nil) {
        return fmt.Errorf("could not start service: %v"u8, err);
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error controlService(@string name, svc.Cmd c, svc.State to) { GoFrame ᒐ = default; try {
    var (m, err) = mgr.Connect();
    if (err != nil) {
        return err;
    }
    var mʗ1 = m;
    defer(() => mʗ1.Disconnect(), ref ᒐ);
    (var s, err) = m.OpenService(name);
    if (err != nil) {
        return fmt.Errorf("could not access service: %v"u8, err);
    }
    var sʗ1 = s;
    defer(() => sʗ1.Close(), ref ᒐ);
    (var status, err) = s.Control(c);
    if (err != nil) {
        return fmt.Errorf("could not send control=%d: %v"u8, c, err);
    }
    var timeout = time.Now().Add((time.Duration)(10000000000L));
    while (status.State != to) {
        if (timeout.Before(time.Now())) {
            return fmt.Errorf("timeout waiting for service to go to state=%d"u8, to);
        }
        time.Sleep(300 * time.Millisecond);
        (status, err) = s.Query();
        if (err != nil) {
            return fmt.Errorf("could not retrieve service status: %v"u8, err);
        }
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end main_package
