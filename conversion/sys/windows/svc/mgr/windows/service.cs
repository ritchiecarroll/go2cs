// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using syscall = syscall_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using svc = go.golang.org.x.sys.windows.svc_package;
using go.golang.org.x.sys;
using go.golang.org.x.sys.windows;
using ꓸꓸꓸstring = variadic<@string>;

partial class mgr_package {

partial struct Service {
    public @string Name;
    public windows.Handle Handle;
}

internal static error Delete⁔(/*this*/ ref Service s) {
    return windows.DeleteService(s.Handle);
}

internal static error Close⁔(/*this*/ ref Service s) {
    return windows.CloseServiceHandle(s.Handle);
}

internal static error Start⁔(/*this*/ ref Service s, params ꓸꓸꓸstring argsʗp) {
    var args = argsʗp.sslice();

    ж<ж<uint16>> p = default;
    if (len(args) > 0) {
        var vs = new slice<ж<uint16>>(len(args));
        foreach (var i in range(len(vs))) {
            var (argPointer, err) = syscall.UTF16PtrFromString(args[i]);
            if (err != nil) {
                return err;
            }
            vs[i] = argPointer;
        }
        p = Ꮡ(vs, 0);
    }
    return windows.StartService(s.Handle, (uint32)len(args), p);
}

internal static (svc.Status, error) Control⁔(/*this*/ ref Service s, svc.Cmd c) {
    ref var t = ref heap(new windows.SERVICE_STATUS(), out var Ꮡt);
    var err = windows.ControlService(s.Handle, (uint32)c, Ꮡt);
    if (err != nil && !AreEqual(err, windows.ERROR_INVALID_SERVICE_CONTROL) && !AreEqual(err, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) && !AreEqual(err, windows.ERROR_SERVICE_NOT_ACTIVE)) {
        return (new svc.Status(), err);
    }
    return (new svc.Status(
        State: ((svc.State)t.CurrentState),
        Accepts: ((svc.Accepted)t.ControlsAccepted)
    ), err);
}

internal static (svc.Status, error) Query⁔(/*this*/ ref Service s) {
    ref var t = ref heap(new windows.SERVICE_STATUS_PROCESS(), out var Ꮡt);
    ref var needed = ref heap(new uint32(), out var Ꮡneeded);
    var err = windows.QueryServiceStatusEx(s.Handle, windows.SC_STATUS_PROCESS_INFO, Ꮡt.Reinterpret<windows.SERVICE_STATUS_PROCESS, byte>(), (uint32)/* unsafe.Sizeof(t) */ (uintptr)36, Ꮡneeded);
    if (err != nil) {
        return (new svc.Status(), err);
    }
    return (new svc.Status(
        State: ((svc.State)t.CurrentState),
        Accepts: ((svc.Accepted)t.ControlsAccepted),
        ProcessId: t.ProcessId,
        Win32ExitCode: t.Win32ExitCode,
        ServiceSpecificExitCode: t.ServiceSpecificExitCode
    ), default);
}

internal static (slice<@string>, error) ListDependentServices⁔(/*this*/ ref Service s, svc.ActivityStatus status) {
    var dependentsᴷ = new stackAppend<@string>(moves: true);

    ref var bytesNeeded = ref heap(new uint32(), out var ᏑbytesNeeded);
    ref var returnedServiceCount = ref heap(new uint32(), out var ᏑreturnedServiceCount);
    slice<windows.ENUM_SERVICE_STATUS> services = default;
    for (;;) {
        ж<windows.ENUM_SERVICE_STATUS> servicesPtr = default;
        if (len(services) > 0) {
            servicesPtr = Ꮡ(services, 0);
        }
        var allocatedBytes = (uint32)len(services) * (uint32)/* unsafe.Sizeof(windows.ENUM_SERVICE_STATUS{}) */ (uintptr)48;
        var err = windows.EnumDependentServices(s.Handle, (uint32)status, servicesPtr, allocatedBytes, ᏑbytesNeeded,
            ᏑreturnedServiceCount);
        if (err == nil) {
            break;
        }
        if (!AreEqual(err, syscall.ERROR_MORE_DATA)) {
            return (default, err);
        }
        if (bytesNeeded <= allocatedBytes) {
            return (default, err);
        }
        var requiredSliceLen = bytesNeeded / (uint32)/* unsafe.Sizeof(windows.ENUM_SERVICE_STATUS{}) */ (uintptr)48;
        if (bytesNeeded % (uint32)/* unsafe.Sizeof(windows.ENUM_SERVICE_STATUS{}) */ (uintptr)48 != 0) {
            requiredSliceLen += 1;
        }
        services = new slice<windows.ENUM_SERVICE_STATUS>((nint)(requiredSliceLen));
    }
    if (returnedServiceCount == 0) {
        return (default, default);
    }

    slice<@string> dependents = default;
    for (nint i = 0; i < (nint)returnedServiceCount; i++) {
        dependents = append(dependentsᴷ, dependents, windows.UTF16PtrToString(services[i].ServiceName));
    }
    dependents = builtin.move2heap(dependentsᴷ, dependents);
    return (dependents, default);
}

} // end mgr_package
