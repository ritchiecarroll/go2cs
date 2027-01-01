// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using syscall = syscall_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;

partial class mgr_package {

public static UntypedInt StartManual => /* windows.SERVICE_DEMAND_START */ 3;
public static UntypedInt StartAutomatic => /* windows.SERVICE_AUTO_START */ 2;
public static UntypedInt StartDisabled => /* windows.SERVICE_DISABLED */ 4;
public static UntypedInt ErrorCritical => /* windows.SERVICE_ERROR_CRITICAL */ 3;
public static UntypedInt ErrorIgnore => /* windows.SERVICE_ERROR_IGNORE */ 0;
public static UntypedInt ErrorNormal => /* windows.SERVICE_ERROR_NORMAL */ 1;
public static UntypedInt ErrorSevere => /* windows.SERVICE_ERROR_SEVERE */ 2;

partial struct Config {
    public uint32 ServiceType;
    public uint32 StartType;
    public uint32 ErrorControl;
    public @string BinaryPathName;
    public @string LoadOrderGroup;
    public uint32 TagId;
    public slice<@string> Dependencies;
    public @string ServiceStartName;
    public @string DisplayName;
    public @string Password;
    public @string Description;
    public uint32 SidType;
    public bool DelayedAutoStart;
}

internal static slice<@string> toStringSlice(ж<uint16> ps) {
    var r = new slice<@string>(0);
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(ps);

    for (;;) {
        @string s = windows.UTF16PtrToString(@unsafe.Pointer.To<uint16>(p));
        if (len(s) == 0) {
            break;
        }

        r = append(r, s);
        var offset = /* unsafe.Sizeof(uint16(0)) */ (uintptr)2 * (uintptr)(len(s) + 1);
        p = @unsafe.Add(p, offset);
    }

    return r;
}

internal static (Config, error) Config⁔(/*this*/ ref Service s) {
    ж<windows.QUERY_SERVICE_CONFIG> p = default;
    ref var n = ref heap<uint32>((uint32)1024, out var Ꮡn);
    for (;;) {
        var bΔ1 = new slice<byte>((nint)(n));
        p = Ꮡ(bΔ1, 0).Reinterpret<byte, windows.QUERY_SERVICE_CONFIG>();
        var errΔ1 = windows.QueryServiceConfig(s.Handle, p, n, Ꮡn);
        if (errΔ1 == nil) {
            break;
        }
        if (errΔ1._<syscall.Errno>() != syscall.ERROR_INSUFFICIENT_BUFFER) {
            return (new Config(), errΔ1);
        }
        if (n <= (uint32)len(bΔ1)) {
            return (new Config(), errΔ1);
        }
    }

    var (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_DESCRIPTION);
    if (err != nil) {
        return (new Config(), err);
    }
    var p2 = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_DESCRIPTION>();

    (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO);
    if (err != nil) {
        return (new Config(), err);
    }
    var p3 = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_DELAYED_AUTO_START_INFO>();
    var delayedStart = false;
    if (p3.IsDelayedAutoStartUp != 0) {
        delayedStart = true;
    }

    (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_SERVICE_SID_INFO);
    if (err != nil) {
        return (new Config(), err);
    }
    var sidType = ~Ꮡ(b, 0).Reinterpret<byte, uint32>();

    var evalᴛ1 = windows.UTF16PtrToString(p.BinaryPathName);
    var evalᴛ2 = windows.UTF16PtrToString(p.LoadOrderGroup);
    var evalᴛ3 = toStringSlice(p.Dependencies);
    var evalᴛ4 = windows.UTF16PtrToString(p.ServiceStartName);
    var evalᴛ5 = windows.UTF16PtrToString(p.DisplayName);
    var evalᴛ6 = windows.UTF16PtrToString(p2.Description);
    return (new Config(
        ServiceType: p.ServiceType,
        StartType: p.StartType,
        ErrorControl: p.ErrorControl,
        BinaryPathName: evalᴛ1,
        LoadOrderGroup: evalᴛ2,
        TagId: p.TagId,
        Dependencies: evalᴛ3,
        ServiceStartName: evalᴛ4,
        DisplayName: evalᴛ5,
        Description: evalᴛ6,
        DelayedAutoStart: delayedStart,
        SidType: sidType
    ), default);
}

internal static error updateDescription(windows.Handle handle, @string desc) {
    var (descPointer, err) = toPtr(desc);
    if (err != nil) {
        return err;
    }
    ref var d = ref heap<windows.SERVICE_DESCRIPTION>(new windows.SERVICE_DESCRIPTION(Description: descPointer), out var Ꮡd);
    return windows.ChangeServiceConfig2(handle,
        windows.SERVICE_CONFIG_DESCRIPTION, Ꮡd.Reinterpret<windows.SERVICE_DESCRIPTION, byte>());
}

internal static error updateSidType(windows.Handle handle, uint32 sidTypeʗp) {
    ref var sidType = ref heap(sidTypeʗp, out var ᏑsidType);

    return windows.ChangeServiceConfig2(handle, windows.SERVICE_CONFIG_SERVICE_SID_INFO, ᏑsidType.Reinterpret<uint32, byte>());
}

internal static error updateStartUp(windows.Handle handle, bool isDelayed) {
    ref var d = ref heap(new windows.SERVICE_DELAYED_AUTO_START_INFO(), out var Ꮡd);
    if (isDelayed) {
        d.IsDelayedAutoStartUp = 1;
    }
    return windows.ChangeServiceConfig2(handle,
        windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO, Ꮡd.Reinterpret<windows.SERVICE_DELAYED_AUTO_START_INFO, byte>());
}

internal static error UpdateConfig⁔(/*this*/ ref Service s, Config c) {
    var (binaryPathNamePointer, err) = toPtr(c.BinaryPathName);
    if (err != nil) {
        return err;
    }
    (var loadOrderGroupPointer, err) = toPtr(c.LoadOrderGroup);
    if (err != nil) {
        return err;
    }
    (var serviceStartNamePointer, err) = toPtr(c.ServiceStartName);
    if (err != nil) {
        return err;
    }
    (var passwordPointer, err) = toPtr(c.Password);
    if (err != nil) {
        return err;
    }
    (var displayNamePointer, err) = toPtr(c.DisplayName);
    if (err != nil) {
        return err;
    }
    var evalᴛ1 = toStringBlock(c.Dependencies);
    err = windows.ChangeServiceConfig(s.Handle, c.ServiceType, c.StartType,
        c.ErrorControl, binaryPathNamePointer, loadOrderGroupPointer,
        nil, evalᴛ1, serviceStartNamePointer,
        passwordPointer, displayNamePointer);
    if (err != nil) {
        return err;
    }
    err = updateSidType(s.Handle, c.SidType);
    if (err != nil) {
        return err;
    }

    err = updateStartUp(s.Handle, c.DelayedAutoStart);
    if (err != nil) {
        return err;
    }

    return updateDescription(s.Handle, c.Description);
}

internal static (slice<byte>, error) queryServiceConfig2⁔(/*this*/ ref Service s, uint32 infoLevel) {
    ref var n = ref heap<uint32>((uint32)1024, out var Ꮡn);
    for (;;) {
        var b = new slice<byte>((nint)(n));
        var err = windows.QueryServiceConfig2(s.Handle, infoLevel, Ꮡ(b, 0), n, Ꮡn);
        if (err == nil) {
            return (b, default);
        }
        if (err._<syscall.Errno>() != syscall.ERROR_INSUFFICIENT_BUFFER) {
            return (default, err);
        }
        if (n <= (uint32)len(b)) {
            return (default, err);
        }
    }
}

} // end mgr_package
