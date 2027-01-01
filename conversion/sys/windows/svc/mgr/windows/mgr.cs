// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using syscall = syscall_package;
using time = time_package;
using utf16 = unicode.utf16_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;
using unicode;
using ꓸꓸꓸstring = variadic<@string>;

partial class mgr_package {

partial struct Mgr {
    public windows.Handle Handle;
}

public static (ж<Mgr>, error) Connect() {
    return ConnectRemote("");
}

public static (ж<Mgr>, error) ConnectRemote(@string host) {
    ж<uint16> s = default;
    if (host != ""u8) {
        error errΔ1 = default;
        (s, errΔ1) = syscall.UTF16PtrFromString(host);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
    }
    ref var h = ref heap<windows.Handle>(out var Ꮡh);
    (h, var err) = windows.OpenSCManager(s, nil, windows.SC_MANAGER_ALL_ACCESS);
    if (err != nil) {
        return (default, err);
    }
    return (Ꮡ(new Mgr(Handle: h)), default);
}

internal static error Disconnect⁔(/*this*/ ref Mgr m) {
    return windows.CloseServiceHandle(m.Handle);
}

partial struct LockStatus {
    public bool IsLocked;
    public time.Duration Age;
    public @string Owner;
}

internal static (ж<LockStatus>, error) LockStatus⁔(/*this*/ ref Mgr m) {
    ref var bytesNeeded = ref heap<uint32>((uint32)(/* unsafe.Sizeof(windows.QUERY_SERVICE_LOCK_STATUS{}) */ (uintptr)24 + 1024), out var ᏑbytesNeeded);
    for (;;) {
        var bytes = new slice<byte>((nint)(bytesNeeded));
        var lockStatus = Ꮡ(bytes, 0).Reinterpret<byte, windows.QUERY_SERVICE_LOCK_STATUS>();
        var err = windows.QueryServiceLockStatus(m.Handle, lockStatus, (uint32)len(bytes), ᏑbytesNeeded);
        if (AreEqual(err, windows.ERROR_INSUFFICIENT_BUFFER) && bytesNeeded >= (uint32)/* unsafe.Sizeof(windows.QUERY_SERVICE_LOCK_STATUS{}) */ (uintptr)24) {
            continue;
        }
        if (err != nil) {
            return (default, err);
        }
        var evalᴛ1 = windows.UTF16PtrToString(lockStatus.LockOwner);
        var status = Ꮡ(new LockStatus(
            IsLocked: lockStatus.IsLocked != 0,
            Age: ((time.Duration)(int64)lockStatus.LockDuration) * time.Second,
            Owner: evalᴛ1
        ));
        return (status, default);
    }
}

internal static (ж<uint16>, error) toPtr(@string s) {
    if (len(s) == 0) {
        return (default, default);
    }
    return syscall.UTF16PtrFromString(s);
}

internal static ж<uint16> toStringBlock(slice<@string> ss) {
    if (len(ss) == 0) {
        return default;
    }
    @string t = "";
    foreach (var (_, s) in range(ss)) {
        if (s != ""u8) {
            t += s + "\x00"u8;
        }
    }
    if (t == ""u8) {
        return default;
    }
    t += "\x00"u8;
    return Ꮡ(utf16.Encode(slice<rune>(t)), 0);
}

internal static (ж<Service>, error) CreateService⁔(/*this*/ ref Mgr m, @string name, @string exepath, Config c, params ꓸꓸꓸstring argsʗp) {
    var args = argsʗp.sslice();

    if (c.StartType == 0) {
        c.StartType = StartManual;
    }
    if (c.ServiceType == 0) {
        c.ServiceType = windows.SERVICE_WIN32_OWN_PROCESS;
    }
    @string s = syscall.EscapeArg(exepath);
    foreach (var (_, v) in range(args)) {
        s += " "u8 + syscall.EscapeArg(v);
    }
    var (namePointer, err) = toPtr(name);
    if (err != nil) {
        return (default, err);
    }
    (var displayNamePointer, err) = toPtr(c.DisplayName);
    if (err != nil) {
        return (default, err);
    }
    (var sPointer, err) = toPtr(s);
    if (err != nil) {
        return (default, err);
    }
    (var loadOrderGroupPointer, err) = toPtr(c.LoadOrderGroup);
    if (err != nil) {
        return (default, err);
    }
    (var serviceStartNamePointer, err) = toPtr(c.ServiceStartName);
    if (err != nil) {
        return (default, err);
    }
    (var passwordPointer, err) = toPtr(c.Password);
    if (err != nil) {
        return (default, err);
    }
    var evalᴛ1 = toStringBlock(c.Dependencies);
    ref var h = ref heap<windows.Handle>(out var Ꮡh);
    (h, err) = windows.CreateService(m.Handle, namePointer, displayNamePointer,
        windows.SERVICE_ALL_ACCESS, c.ServiceType,
        c.StartType, c.ErrorControl, sPointer, loadOrderGroupPointer,
        nil, evalᴛ1, serviceStartNamePointer, passwordPointer);
    if (err != nil) {
        return (default, err);
    }
    if (c.SidType != windows.SERVICE_SID_TYPE_NONE) {
        err = updateSidType(h, c.SidType);
        if (err != nil) {
            windows.DeleteService(h);
            windows.CloseServiceHandle(h);
            return (default, err);
        }
    }
    if (c.Description != ""u8) {
        err = updateDescription(h, c.Description);
        if (err != nil) {
            windows.DeleteService(h);
            windows.CloseServiceHandle(h);
            return (default, err);
        }
    }
    if (c.DelayedAutoStart) {
        err = updateStartUp(h, c.DelayedAutoStart);
        if (err != nil) {
            windows.DeleteService(h);
            windows.CloseServiceHandle(h);
            return (default, err);
        }
    }
    return (Ꮡ(new Service(Name: name, Handle: h)), default);
}

internal static (ж<Service>, error) OpenService⁔(/*this*/ ref Mgr m, @string name) {
    var (namePointer, err) = syscall.UTF16PtrFromString(name);
    if (err != nil) {
        return (default, err);
    }

    ref var h = ref heap<windows.Handle>(out var Ꮡh);
    (h, err) = windows.OpenService(m.Handle, namePointer, windows.SERVICE_ALL_ACCESS);
    if (err != nil) {
        return (default, err);
    }
    return (Ꮡ(new Service(Name: name, Handle: h)), default);
}

internal static (slice<@string>, error) ListServices⁔(/*this*/ ref Mgr m) {
    var namesᴷ = new stackAppend<@string>(moves: true);

    error err = default;
    ref var bytesNeeded = ref heap(new uint32(), out var ᏑbytesNeeded);
    ref var servicesReturned = ref heap(new uint32(), out var ᏑservicesReturned);
    slice<byte> buf = default;
    for (;;) {
        ж<byte> p = default;
        if (len(buf) > 0) {
            p = Ꮡ(buf, 0);
        }
        err = windows.EnumServicesStatusEx(m.Handle, windows.SC_ENUM_PROCESS_INFO,
            windows.SERVICE_WIN32, windows.SERVICE_STATE_ALL,
            p, (uint32)len(buf), ᏑbytesNeeded, ᏑservicesReturned, nil, nil);
        if (err == nil) {
            break;
        }
        if (!AreEqual(err, syscall.ERROR_MORE_DATA)) {
            return (default, err);
        }
        if (bytesNeeded <= (uint32)len(buf)) {
            return (default, err);
        }
        buf = new slice<byte>((nint)(bytesNeeded));
    }
    if (servicesReturned == 0) {
        return (default, default);
    }
    var services = @unsafe.Slice(Ꮡ(buf, 0).Reinterpret<byte, windows.ENUM_SERVICE_STATUS_PROCESS>(), (nint)servicesReturned);

    slice<@string> names = default;
    foreach (var (_, s) in range(services)) {
        @string name = windows.UTF16PtrToString(s.ServiceName);
        names = append(namesᴷ, names, name);
    }
    names = builtin.move2heap(namesᴷ, names);
    return (names, default);
}

} // end mgr_package
