// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using errors = errors_package;
using windows = go.golang.org.x.sys.windows_package;
using registry = go.golang.org.x.sys.windows.registry_package;
using go.golang.org.x.sys;
using go.golang.org.x.sys.windows;

partial class eventlog_package {

public static UntypedInt Info => /* windows.EVENTLOG_INFORMATION_TYPE */ 4;
public static UntypedInt Warning => /* windows.EVENTLOG_WARNING_TYPE */ 2;
public static UntypedInt Error => /* windows.EVENTLOG_ERROR_TYPE */ 1;

internal static readonly @string addKeyName = @"SYSTEM\CurrentControlSet\Services\EventLog\Application"u8;

public static error Install(@string src, @string msgFile, bool useExpandKey, uint32 eventsSupported) { GoFrame ᒐ = default; try {
    var (appkey, err) = registry.OpenKey(registry.LOCAL_MACHINE, addKeyName, registry.CREATE_SUB_KEY);
    if (err != nil) {
        return err;
    }
    defer(ᴛ0 => ᴛ0.Close(), appkey, ref ᒐ);

    (var sk, var alreadyExist, err) = registry.CreateKey(appkey, src, registry.SET_VALUE);
    if (err != nil) {
        return err;
    }
    defer(ᴛ0 => ᴛ0.Close(), sk, ref ᒐ);
    if (alreadyExist) {
        return errors.New(addKeyName + @"\" + src + " registry key already exists");
    }

    err = sk.SetDWordValue("CustomSource", 1);
    if (err != nil) {
        return err;
    }
    if (useExpandKey) {
        err = sk.SetExpandStringValue("EventMessageFile", msgFile);
    } else {
        err = sk.SetStringValue("EventMessageFile", msgFile);
    }
    if (err != nil) {
        return err;
    }
    err = sk.SetDWordValue("TypesSupported", eventsSupported);
    if (err != nil) {
        return err;
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static error InstallAsEventCreate(@string src, uint32 eventsSupported) {
    return Install(src, "%SystemRoot%\\System32\\EventCreate.exe", true, eventsSupported);
}

public static error Remove(@string src) { GoFrame ᒐ = default; try {
    var (appkey, err) = registry.OpenKey(registry.LOCAL_MACHINE, addKeyName, registry.SET_VALUE);
    if (err != nil) {
        return err;
    }
    defer(ᴛ0 => ᴛ0.Close(), appkey, ref ᒐ);
    return registry.DeleteKey(appkey, src);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end eventlog_package
