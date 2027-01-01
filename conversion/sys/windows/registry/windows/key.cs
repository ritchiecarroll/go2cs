// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows;

using io = io_package;
using runtime = runtime_package;
using syscall = syscall_package;
using time = time_package;

partial class registry_package {

public static UntypedInt ALL_ACCESS => 0xf003f;
public static UntypedInt CREATE_LINK => 0x00020;
public static UntypedInt CREATE_SUB_KEY => 0x00004;
public static UntypedInt ENUMERATE_SUB_KEYS => 0x00008;
public static UntypedInt EXECUTE => 0x20019;
public static UntypedInt NOTIFY => 0x00010;
public static UntypedInt QUERY_VALUE => 0x00001;
public static UntypedInt READ => 0x20019;
public static UntypedInt SET_VALUE => 0x00002;
public static UntypedInt WOW64_32KEY => 0x00200;
public static UntypedInt WOW64_64KEY => 0x00100;
public static UntypedInt WRITE => 0x20006;

partial struct Key /*num:uintptr*/;

public static Key CLASSES_ROOT => /* Key(syscall.HKEY_CLASSES_ROOT) */ unchecked((Key)2147483648);
public static Key CURRENT_USER => /* Key(syscall.HKEY_CURRENT_USER) */ unchecked((Key)2147483649);
public static Key LOCAL_MACHINE => /* Key(syscall.HKEY_LOCAL_MACHINE) */ unchecked((Key)2147483650);
public static Key USERS => /* Key(syscall.HKEY_USERS) */ unchecked((Key)2147483651);
public static Key CURRENT_CONFIG => /* Key(syscall.HKEY_CURRENT_CONFIG) */ unchecked((Key)2147483653);
public static Key PERFORMANCE_DATA => /* Key(syscall.HKEY_PERFORMANCE_DATA) */ unchecked((Key)2147483652);

internal static error Close⁔(/*this*/ Key k) {
    return syscall.RegCloseKey((syscall.Handle)(uintptr)k);
}

public static (Key, error) OpenKey(Key k, @string path, uint32 access) {
    var (p, err) = syscall.UTF16PtrFromString(path);
    if (err != nil) {
        return (0, err);
    }
    ref var subkey = ref heap(new syscall.Handle(), out var Ꮡsubkey);
    err = syscall.RegOpenKeyEx((syscall.Handle)(uintptr)k, p, 0, access, Ꮡsubkey);
    if (err != nil) {
        return (0, err);
    }
    return ((Key)(uintptr)subkey, default);
}

public static (Key, error) OpenRemoteKey(@string pcname, Key k) {
    error err = default;
    ж<uint16> p = default;
    if (pcname != ""u8) {
        (p, err) = syscall.UTF16PtrFromString(@"\\"u8 + pcname);
        if (err != nil) {
            return (0, err);
        }
    }
    ref var remoteKey = ref heap(new syscall.Handle(), out var ᏑremoteKey);
    err = regConnectRegistry(p, (syscall.Handle)(uintptr)k, ᏑremoteKey);
    if (err != nil) {
        return (0, err);
    }
    return ((Key)(uintptr)remoteKey, default);
}

internal static (slice<@string>, error) ReadSubKeyNames⁔(/*this*/ Key k, nint n) { GoFrame ᒐ = default; try {
    runtime.LockOSThread();
    defer(runtime.UnlockOSThread, ref ᒐ);

    var names = new slice<@string>(0);
    var buf = new slice<uint16>(256);
loopItems:
    for (var i = (uint32)0; ; i++) {
        if (n > 0) {
            if (len(names) == n) {
                return (names, default);
            }
        }
        ref var l = ref heap<uint32>((uint32)len(buf), out var Ꮡl);
        for (;;) {
            var err = syscall.RegEnumKeyEx((syscall.Handle)(uintptr)k, i, Ꮡ(buf, 0), Ꮡl, nil, nil, nil, nil);
            if (err == nil) {
                break;
            }
            if (AreEqual(err, syscall.ERROR_MORE_DATA)) {
                l = (uint32)(2 * len(buf));
                buf = new slice<uint16>((nint)(l));
                continue;
            }
            if (AreEqual(err, _ERROR_NO_MORE_ITEMS)) {
                goto break_loopItems;
            }
            return (names, err);
        }
        names = append(names, syscall.UTF16ToString(buf.slice(0, (nint)(l))));
continue_loopItems:;
    }
break_loopItems:;
    if (n > len(names)) {
        return (names, io.EOF);
    }
    return (names, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static (Key newk, bool openedExisting, error err) CreateKey(Key k, @string path, uint32 access) {
    error err = default;

    ref var h = ref heap(new syscall.Handle(), out var Ꮡh);
    ref var d = ref heap(new uint32(), out var Ꮡd);
    ж<uint16> pathPointer = default;
    (pathPointer, err) = syscall.UTF16PtrFromString(path);
    if (err != nil) {
        return (0, false, err);
    }
    err = regCreateKeyEx((syscall.Handle)(uintptr)k, pathPointer,
        0, nil, _REG_OPTION_NON_VOLATILE, access, nil, Ꮡh, Ꮡd);
    if (err != nil) {
        return (0, false, err);
    }
    return ((Key)(uintptr)h, d == _REG_OPENED_EXISTING_KEY, default);
}

public static error DeleteKey(Key k, @string path) {
    var (pathPointer, err) = syscall.UTF16PtrFromString(path);
    if (err != nil) {
        return err;
    }
    return regDeleteKey((syscall.Handle)(uintptr)k, pathPointer);
}

partial struct KeyInfo {
    public uint32 SubKeyCount;
    public uint32 MaxSubKeyLen;
    public uint32 ValueCount;
    public uint32 MaxValueNameLen;
    public uint32 MaxValueLen;
    internal syscall.Filetime lastWriteTime;
}

internal static time.Time ModTime⁔(/*this*/ ref KeyInfo ki) {
    var (lastHigh, lastLow) = (ki.lastWriteTime.HighDateTime, ki.lastWriteTime.LowDateTime);
    var hsec = ((uint64)lastHigh << 32) + (uint64)lastLow;
    var sec = (int64)(hsec / 10000000) - 11644473600L;
    var nsec = (int64)(hsec % 10000000) * 100;
    return time.Unix(sec, nsec);
}

internal static bool modTimeZero⁔(/*this*/ ref KeyInfo ki) {
    return ki.lastWriteTime.LowDateTime == 0 && ki.lastWriteTime.HighDateTime == 0;
}

internal static (ж<KeyInfo>, error) Stat⁔(/*this*/ Key k) {
    ref var ki = ref heap(new KeyInfo(), out var Ꮡki);
    var err = syscall.RegQueryInfoKey((syscall.Handle)(uintptr)k, nil, nil, nil,
        Ꮡki.ᏑSubKeyCount, Ꮡki.ᏑMaxSubKeyLen, nil, Ꮡki.ᏑValueCount,
        Ꮡki.ᏑMaxValueNameLen, Ꮡki.ᏑMaxValueLen, nil, Ꮡki.ᏑlastWriteTime);
    if (err != nil) {
        return (default, err);
    }
    return (Ꮡki, default);
}

} // end registry_package
