// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows;

using strings = strings_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;

partial class svc_package {

internal static (ж<windows.SID>, error) allocSid(uint32 subAuth0) {
    ref var sid = ref heap<ж<windows.SID>>(out var Ꮡsid);
    var err = windows.AllocateAndInitializeSid(windows.ᏑSECURITY_NT_AUTHORITY,
        1, subAuth0, 0, 0, 0, 0, 0, 0, 0, Ꮡsid);
    if (err != nil) {
        return (default, err);
    }
    return (sid, default);
}

public static (bool, error) IsAnInteractiveSession() { GoFrame ᒐ = default; try {
    var (interSid, err) = allocSid(windows.SECURITY_INTERACTIVE_RID);
    if (err != nil) {
        return (false, err);
    }
    defer(windows.FreeSid, interSid, ref ᒐ);

    (var serviceSid, err) = allocSid(windows.SECURITY_SERVICE_RID);
    if (err != nil) {
        return (false, err);
    }
    defer(windows.FreeSid, serviceSid, ref ᒐ);

    (var t, err) = windows.OpenCurrentProcessToken();
    if (err != nil) {
        return (false, err);
    }
    defer(ᴛ0 => ᴛ0.Close(), t, ref ᒐ);

    (var gs, err) = t.GetTokenGroups();
    if (err != nil) {
        return (false, err);
    }

    foreach (var (_, g) in range(gs.AllGroups())) {
        if (windows.EqualSid(g.Sid, interSid)) {
            return (true, default);
        }
        if (windows.EqualSid(g.Sid, serviceSid)) {
            return (false, default);
        }
    }
    return (false, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static (bool, error) IsWindowsService() {
    ref var currentProcess = ref heap(new windows.PROCESS_BASIC_INFORMATION(), out var ᏑcurrentProcess);
    ref var infoSize = ref heap<uint32>((uint32)/* unsafe.Sizeof(currentProcess) */ (uintptr)48, out var ᏑinfoSize);
    var err = windows.NtQueryInformationProcess(windows.CurrentProcess(), windows.ProcessBasicInformation, @unsafe.Pointer.FromPinnedBox(ᏑcurrentProcess), infoSize, ᏑinfoSize);
    if (err != nil) {
        return (false, err);
    }
    ж<windows.SYSTEM_PROCESS_INFORMATION> parentProcess = default;
    for (infoSize = (uint32)((/* unsafe.Sizeof(*parentProcess) */ (uintptr)256 + /* unsafe.Sizeof(uintptr(0)) */ (uintptr)8) * 1024); ; ) {
        parentProcess = Ꮡ(new slice<byte>((nint)(infoSize)), 0).Reinterpret<byte, windows.SYSTEM_PROCESS_INFORMATION>();
        err = windows.NtQuerySystemInformation(windows.SystemProcessInformation, @unsafe.Pointer.FromPinnedBox(parentProcess), infoSize, ᏑinfoSize);
        if (err == nil) {
            break;
        } else if (!AreEqual(err, windows.STATUS_INFO_LENGTH_MISMATCH)) {
            return (false, err);
        }
    }
    for (; ; parentProcess = @unsafe.Pointer.To<windows.SYSTEM_PROCESS_INFORMATION>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(parentProcess), (uintptr)parentProcess.NextEntryOffset))) {
        if (parentProcess.UniqueProcessID == currentProcess.InheritedFromUniqueProcessId) {
            return (parentProcess.SessionID == 0 && strings.EqualFold("services.exe", parentProcess.ᏑImageName.String()), default);
        }
        if (parentProcess.NextEntryOffset == 0) {
            break;
        }
    }
    return (false, default);
}

} // end svc_package
