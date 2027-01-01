// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using fmt = fmt_package;
using Δos = os_package;
using filepath = path.filepath_package;
using eventlog = golang.org.x.sys.windows.svc.eventlog_package;
using mgr = golang.org.x.sys.windows.svc.mgr_package;
using fs = io.fs_package;
using golang.org.x.sys.windows.svc;
using io;
using path;

partial class main_package {

internal static partial (@string, error) exePath() {
    @string prog = Δos.Args[0];
    var (p, err) = filepath.Abs(prog);
    if (err != nil) {
        return ("", err);
    }
    (var fi, err) = Δos.Stat(p);
    if (err == nil) {
        if (!fi.Mode().IsDir()) {
            return (p, default);
        }
        err = fmt.Errorf("%s is directory"u8, p);
    }
    if (filepath.Ext(p) == ""u8) {
        p += ".exe"u8;
        var (fiΔ1, errΔ1) = Δos.Stat(p);
        if (errΔ1 == nil) {
            if (!fiΔ1.Mode().IsDir()) {
                return (p, default);
            }
            errΔ1 = fmt.Errorf("%s is directory"u8, p);
        }
    }
    return ("", err);
}

internal static error installService(@string name, @string desc) { GoFrame ᒐ = default; try {
    var (exepath, err) = exePath();
    if (err != nil) {
        return err;
    }
    (var m, err) = mgr.Connect();
    if (err != nil) {
        return err;
    }
    var mʗ1 = m;
    defer(() => mʗ1.Disconnect(), ref ᒐ);
    (var s, err) = m.OpenService(name);
    if (err == nil) {
        s.Close();
        return fmt.Errorf("service %s already exists"u8, name);
    }
    (s, err) = m.CreateService(name, exepath, new mgr.Config(DisplayName: desc), "is", "auto-started");
    if (err != nil) {
        return err;
    }
    var sʗ1 = s;
    defer(() => sʗ1.Close(), ref ᒐ);
    err = eventlog.InstallAsEventCreate(name, (uint32)((UntypedInt)(eventlog.Error | eventlog.Warning) | (uint32)eventlog.Info));
    if (err != nil) {
        s.Delete();
        return fmt.Errorf("SetupEventLogSource() failed: %s"u8, err);
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error removeService(@string name) { GoFrame ᒐ = default; try {
    var (m, err) = mgr.Connect();
    if (err != nil) {
        return err;
    }
    var mʗ1 = m;
    defer(() => mʗ1.Disconnect(), ref ᒐ);
    (var s, err) = m.OpenService(name);
    if (err != nil) {
        return fmt.Errorf("service %s is not installed"u8, name);
    }
    var sʗ1 = s;
    defer(() => sʗ1.Close(), ref ᒐ);
    err = s.Delete();
    if (err != nil) {
        return err;
    }
    err = eventlog.Remove(name);
    if (err != nil) {
        return fmt.Errorf("RemoveEventLogSource() failed: %s"u8, err);
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end main_package
