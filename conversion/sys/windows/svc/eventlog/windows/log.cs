// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using errors = errors_package;
using syscall = syscall_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;

partial class eventlog_package {

partial struct Log {
    public windows.Handle Handle;
}

public static (ж<Log>, error) Open(@string source) {
    return OpenRemote("", source);
}

public static (ж<Log>, error) OpenRemote(@string host, @string source) {
    if (source == ""u8) {
        return (default, errors.New("Specify event log source"));
    }
    ж<uint16> hostPointer = default;
    if (host != ""u8) {
        error errΔ1 = default;
        (hostPointer, errΔ1) = syscall.UTF16PtrFromString(host);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
    }
    var (sourcePointer, err) = syscall.UTF16PtrFromString(source);
    if (err != nil) {
        return (default, err);
    }
    ref var h = ref heap<windows.Handle>(out var Ꮡh);
    (h, err) = windows.RegisterEventSource(hostPointer, sourcePointer);
    if (err != nil) {
        return (default, err);
    }
    return (Ꮡ(new Log(Handle: h)), default);
}

internal static error Close⁔(/*this*/ ref Log l) {
    return windows.DeregisterEventSource(l.Handle);
}

internal static error report⁔(/*this*/ ref Log l, uint16 etype, uint32 eid, @string msg) {
    var (msgPointer, err) = syscall.UTF16PtrFromString(msg);
    if (err != nil) {
        return err;
    }
    var ss = slice<ж<uint16>>([msgPointer]);
    return windows.ReportEvent(l.Handle, etype, 0, eid, 0, 1, 0, Ꮡ(ss, 0), nil);
}

internal static error Info⁔(/*this*/ ref Log l, uint32 eid, @string msg) {
    return l.report(windows.EVENTLOG_INFORMATION_TYPE, eid, msg);
}

internal static error Warning⁔(/*this*/ ref Log l, uint32 eid, @string msg) {
    return l.report(windows.EVENTLOG_WARNING_TYPE, eid, msg);
}

internal static error Error⁔(/*this*/ ref Log l, uint32 eid, @string msg) {
    return l.report(windows.EVENTLOG_ERROR_TYPE, eid, msg);
}

} // end eventlog_package
