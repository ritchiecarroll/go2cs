// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows;

using errors = errors_package;
using io = io_package;
using syscall = syscall_package;
using utf16 = unicode.utf16_package;
using @unsafe = unsafe_package;
using unicode;

partial class registry_package {

public static UntypedInt NONE => 0;
public static UntypedInt SZ => 1;
public static UntypedInt EXPAND_SZ => 2;
public static UntypedInt BINARY => 3;
public static UntypedInt DWORD => 4;
public static UntypedInt DWORD_BIG_ENDIAN => 5;
public static UntypedInt LINK => 6;
public static UntypedInt MULTI_SZ => 7;
public static UntypedInt RESOURCE_LIST => 8;
public static UntypedInt FULL_RESOURCE_DESCRIPTOR => 9;
public static UntypedInt RESOURCE_REQUIREMENTS_LIST => 10;
public static UntypedInt QWORD => 11;

public static readonly ж<syscall.Errno> ᏑErrShortBuffer = new StaticBox<syscall.Errno>(syscall.ERROR_MORE_DATA);
public static ref syscall.Errno ErrShortBuffer => ref ((StaticBox<syscall.Errno>)ᏑErrShortBuffer).ValueSlot;
public static readonly ж<syscall.Errno> ᏑErrNotExist = new StaticBox<syscall.Errno>(syscall.ERROR_FILE_NOT_FOUND);
public static ref syscall.Errno ErrNotExist => ref ((StaticBox<syscall.Errno>)ᏑErrNotExist).ValueSlot;
public static error ErrUnexpectedType = errors.New("unexpected key value type");

internal static (nint n, uint32 valtype, error err) GetValue⁔(/*this*/ Key k, @string name, slice<byte> buf) {
    ref var valtype = ref heap(new uint32(), out var Ꮡvaltype);
    error err = default;

    (var pname, err) = syscall.UTF16PtrFromString(name);
    if (err != nil) {
        (nint ᴛ1, valtype, error ᴛ2) = (0, 0, err); return (ᴛ1, valtype, ᴛ2);
    }
    ж<byte> pbuf = default;
    if (len(buf) > 0) {
        pbuf = Ꮡ(buf, 0);
    }
    ref var l = ref heap<uint32>((uint32)len(buf), out var Ꮡl);
    err = syscall.RegQueryValueEx((syscall.Handle)(uintptr)k, pname, nil, Ꮡvaltype, pbuf, Ꮡl);
    if (err != nil) {
        return ((nint)l, valtype, err);
    }
    return ((nint)l, valtype, default);
}

internal static (slice<byte> data, uint32 valtype, error err) getValue⁔(/*this*/ Key k, @string name, slice<byte> buf) {
    error err = default;

    (var p, err) = syscall.UTF16PtrFromString(name);
    if (err != nil) {
        return (default, 0, err);
    }
    ref var t = ref heap(new uint32(), out var Ꮡt);
    ref var n = ref heap<uint32>((uint32)len(buf), out var Ꮡn);
    for (;;) {
        err = syscall.RegQueryValueEx((syscall.Handle)(uintptr)k, p, nil, Ꮡt, Ꮡ(buf, 0), Ꮡn);
        if (err == nil) {
            return (buf.slice(0, (nint)(n)), t, default);
        }
        if (!AreEqual(err, syscall.ERROR_MORE_DATA)) {
            return (default, 0, err);
        }
        if (n <= (uint32)len(buf)) {
            return (default, 0, err);
        }
        buf = new slice<byte>((nint)(n));
    }
}

internal static (@string val, uint32 valtype, error err) GetStringValue⁔(/*this*/ Key k, @string name) {
    var (data, typ, err2) = k.getValue(name, new slice<byte>(64));
    if (err2 != nil) {
        return ("", typ, err2);
    }
    switch (typ) {
    case var ᴛ when ᴛ == SZ || ᴛ == EXPAND_SZ: {
        break;
    }
    default: {
        return ("", typ, ErrUnexpectedType);
    }}

    if (len(data) == 0) {
        return ("", typ, default);
    }
    var u = @unsafe.Pointer.View<uint16>(@unsafe.Pointer.FromPinnedBox(Ꮡ(data, 0)), 0, len(data) / 2, len(data) / 2, 536870912);
    return (syscall.UTF16ToString(u), typ, default);
}

internal static (@string, error) GetMUIStringValue⁔(/*this*/ Key k, @string name) {
    var (pname, err) = syscall.UTF16PtrFromString(name);
    if (err != nil) {
        return ("", err);
    }

    var buf = new slice<uint16>(1024);
    ref var buflen = ref heap(new uint32(), out var Ꮡbuflen);
    ж<uint16> pdir = default;

    err = regLoadMUIString((syscall.Handle)(uintptr)k, pname, Ꮡ(buf, 0), (uint32)len(buf), Ꮡbuflen, 0, pdir);
    if (AreEqual(err, syscall.ERROR_FILE_NOT_FOUND)) {
        @string s = default;
        (s, err) = ExpandString("%SystemRoot%\\system32\\");
        if (err != nil) {
            return ("", err);
        }
        (pdir, err) = syscall.UTF16PtrFromString(s);
        if (err != nil) {
            return ("", err);
        }

        err = regLoadMUIString((syscall.Handle)(uintptr)k, pname, Ꮡ(buf, 0), (uint32)len(buf), Ꮡbuflen, 0, pdir);
    }

    while (AreEqual(err, syscall.ERROR_MORE_DATA)) {
        if (buflen <= (uint32)len(buf)) {
            break;
        }
        buf = new slice<uint16>((nint)(buflen));
        err = regLoadMUIString((syscall.Handle)(uintptr)k, pname, Ꮡ(buf, 0), (uint32)len(buf), Ꮡbuflen, 0, pdir);
    }

    if (err != nil) {
        return ("", err);
    }

    return (syscall.UTF16ToString(buf), default);
}

public static (@string, error) ExpandString(@string value) {
    if (value == ""u8) {
        return ("", default);
    }
    var (p, err) = syscall.UTF16PtrFromString(value);
    if (err != nil) {
        return ("", err);
    }
    var r = new slice<uint16>(100);
    for (;;) {
        var (n, errΔ1) = expandEnvironmentStrings(p, Ꮡ(r, 0), (uint32)len(r));
        if (errΔ1 != nil) {
            return ("", errΔ1);
        }
        if (n <= (uint32)len(r)) {
            return (syscall.UTF16ToString(r.slice(0, (nint)(n))), default);
        }
        r = new slice<uint16>((nint)(n));
    }
}

internal static (slice<@string> val, uint32 valtype, error err) GetStringsValue⁔(/*this*/ Key k, @string name) {
    slice<@string> val = default;

    var (data, typ, err2) = k.getValue(name, new slice<byte>(64));
    if (err2 != nil) {
        return (default, typ, err2);
    }
    if (typ != MULTI_SZ) {
        return (default, typ, ErrUnexpectedType);
    }
    if (len(data) == 0) {
        return (default, typ, default);
    }
    var p = @unsafe.Pointer.View<uint16>(@unsafe.Pointer.FromPinnedBox(Ꮡ(data, 0)), 0, len(data) / 2, len(data) / 2, 536870912);
    if (len(p) == 0) {
        return (default, typ, default);
    }
    if (p[len(p) - 1] == 0) {
        p = p.slice(0, len(p) - 1);
    }
    val = new slice<@string>(0, 5);
    nint from = 0;
    foreach (var (i, c) in range(p)) {
        if (c == 0) {
            val = append(val, (@string)utf16.Decode(p.slice(from, i)));
            from = i + 1;
        }
    }
    return (val, typ, default);
}

internal static (uint64 val, uint32 valtype, error err) GetIntegerValue⁔(/*this*/ Key k, @string name) {
    ref var val = ref heap(new uint64(), out var Ꮡval);

    var (data, typ, err2) = k.getValue(name, new slice<byte>(8));
    if (err2 != nil) {
        return (val = 0, typ, err2);
    }
    switch (typ) {
    case var ᴛ when ᴛ == DWORD: {
        if (len(data) != 4) {
            (val, uint32 ᴛ3, error ᴛ4) = (0, typ, errors.New("DWORD value is not 4 bytes long")); return (val, ᴛ3, ᴛ4);
        }
        ref var val32 = ref heap(new uint32(), out var Ꮡval32);
        @unsafe.Pointer.CopyInto<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡval32), 0, 4, data);
        return (val = (uint64)val32, DWORD, default);
    }
    case var ᴛ when ᴛ == QWORD: {
        if (len(data) != 8) {
            (val, uint32 ᴛ5, error ᴛ6) = (0, typ, errors.New("QWORD value is not 8 bytes long")); return (val, ᴛ5, ᴛ6);
        }
        @unsafe.Pointer.CopyInto<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡval), 0, 8, data);
        return (val, QWORD, default);
    }
    default: {
        return (val = 0, typ, ErrUnexpectedType);
    }}

}

internal static (slice<byte> val, uint32 valtype, error err) GetBinaryValue⁔(/*this*/ Key k, @string name) {
    var (data, typ, err2) = k.getValue(name, new slice<byte>(64));
    if (err2 != nil) {
        return (default, typ, err2);
    }
    if (typ != BINARY) {
        return (default, typ, ErrUnexpectedType);
    }
    return (data, typ, default);
}

internal static error setValue⁔(/*this*/ Key k, @string name, uint32 valtype, slice<byte> data) {
    var (p, err) = syscall.UTF16PtrFromString(name);
    if (err != nil) {
        return err;
    }
    if (len(data) == 0) {
        return regSetValueEx((syscall.Handle)(uintptr)k, p, 0, valtype, nil, 0);
    }
    return regSetValueEx((syscall.Handle)(uintptr)k, p, 0, valtype, Ꮡ(data, 0), (uint32)len(data));
}

internal static error SetDWordValue⁔(/*this*/ Key k, @string name, uint32 valueʗp) {
    ref var value = ref heap(valueʗp, out var Ꮡvalue);

    return k.setValue(name, DWORD, @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡvalue), 0, 4));
}

internal static error SetQWordValue⁔(/*this*/ Key k, @string name, uint64 valueʗp) {
    ref var value = ref heap(valueʗp, out var Ꮡvalue);

    return k.setValue(name, QWORD, @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡvalue), 0, 8));
}

internal static error setStringValue⁔(/*this*/ Key k, @string name, uint32 valtype, @string value) {
    var (v, err) = syscall.UTF16FromString(value);
    if (err != nil) {
        return err;
    }
    var buf = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(v, 0)), 0, len(v) * 2, len(v) * 2, 536870912);
    return k.setValue(name, valtype, buf);
}

internal static error SetStringValue⁔(/*this*/ Key k, @string name, @string value) {
    return k.setStringValue(name, SZ, value);
}

internal static error SetExpandStringValue⁔(/*this*/ Key k, @string name, @string value) {
    return k.setStringValue(name, EXPAND_SZ, value);
}

internal static error SetStringsValue⁔(/*this*/ Key k, @string name, slice<@string> value) {
    @string ss = "";
    foreach (var (_, s) in range(value)) {
        for (nint i = 0; i < len(s); i++) {
            if (s[i] == 0) {
                return errors.New("string cannot have 0 inside");
            }
        }
        ss += s + "\x00"u8;
    }
    var v = utf16.Encode(slice<rune>(ss + "\x00"));
    var buf = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(v, 0)), 0, len(v) * 2, len(v) * 2, 536870912);
    return k.setValue(name, MULTI_SZ, buf);
}

internal static error SetBinaryValue⁔(/*this*/ Key k, @string name, slice<byte> value) {
    return k.setValue(name, BINARY, value);
}

internal static error DeleteValue⁔(/*this*/ Key k, @string name) {
    var (namePointer, err) = syscall.UTF16PtrFromString(name);
    if (err != nil) {
        return err;
    }
    return regDeleteValue((syscall.Handle)(uintptr)k, namePointer);
}

internal static (slice<@string>, error) ReadValueNames⁔(/*this*/ Key k, nint n) {
    var (ki, err) = k.Stat();
    if (err != nil) {
        return (default, err);
    }
    var names = new slice<@string>(0, (nint)(ki.ValueCount));
    var buf = new slice<uint16>((nint)(ki.MaxValueNameLen + 1));
loopItems:
    for (var i = (uint32)0; ; i++) {
        if (n > 0) {
            if (len(names) == n) {
                return (names, default);
            }
        }
        ref var l = ref heap<uint32>((uint32)len(buf), out var Ꮡl);
        for (;;) {
            var errΔ1 = regEnumValue((syscall.Handle)(uintptr)k, i, Ꮡ(buf, 0), Ꮡl, nil, nil, nil, nil);
            if (errΔ1 == nil) {
                break;
            }
            if (AreEqual(errΔ1, syscall.ERROR_MORE_DATA)) {
                l = (uint32)(2 * len(buf));
                buf = new slice<uint16>((nint)(l));
                continue;
            }
            if (AreEqual(errΔ1, _ERROR_NO_MORE_ITEMS)) {
                goto break_loopItems;
            }
            return (names, errΔ1);
        }
        names = append(names, syscall.UTF16ToString(buf.slice(0, (nint)(l))));
continue_loopItems:;
    }
break_loopItems:;
    if (n > len(names)) {
        return (names, io.EOF);
    }
    return (names, default);
}

} // end registry_package
