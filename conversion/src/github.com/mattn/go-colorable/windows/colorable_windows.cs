namespace go.github.com.mattn.go_colorable;

using bytes = bytes_package;
using io = io_package;
using os = os_package;
using strconv = strconv_package;
using strings = strings_package;
using sync = sync_package;
using stdsyscall = syscall_package;
using @unsafe = unsafe_package;
using syscall = golang.org.x.sys.windows_package;
using golang.org.x.sys;
using windows = golang.org.x.sys.windows_package;

partial class colorable_package {

internal static UntypedInt foregroundBlue => 0x1;
internal static UntypedInt foregroundGreen => 0x2;
internal static UntypedInt foregroundRed => 0x4;
internal static UntypedInt foregroundIntensity => 0x8;
internal static UntypedInt foregroundMask => /* (foregroundRed | foregroundBlue | foregroundGreen | foregroundIntensity) */ 15;
internal static UntypedInt backgroundBlue => 0x10;
internal static UntypedInt backgroundGreen => 0x20;
internal static UntypedInt backgroundRed => 0x40;
internal static UntypedInt backgroundIntensity => 0x80;
internal static UntypedInt backgroundMask => /* (backgroundRed | backgroundBlue | backgroundGreen | backgroundIntensity) */ 240;
internal static UntypedInt commonLvbUnderscore => 0x8000;
internal static UntypedInt cENABLE_VIRTUAL_TERMINAL_PROCESSING => 0x4;

internal static UntypedInt genericRead => 0x80000000;
internal static UntypedInt genericWrite => 0x40000000;

internal static UntypedInt consoleTextmodeBuffer => 0x1;

partial struct wchar /*num:uint16*/;
partial struct @short /*num:int16*/;
partial struct dword /*num:uint32*/;
partial struct word /*num:uint16*/;

partial struct coord {
    internal @short x;
    internal @short y;
}

internal static uintptr param⁔(/*this*/ coord c) {
    return (uintptr)((uintptr)(uint16)c.x | (uintptr)(uint16)c.y << 16);
}

partial struct smallRect {
    internal @short left;
    internal @short top;
    internal @short right;
    internal @short bottom;
}

partial struct consoleScreenBufferInfo {
    internal coord size;
    internal coord cursorPosition;
    internal word attributes;
    internal smallRect window;
    internal coord maximumWindowSize;
}

partial struct consoleCursorInfo {
    internal dword size;
    internal int32 visible;
}

internal static ж<syscall.LazyDLL> kernel32 = syscall.NewLazySystemDLL("kernel32.dll");
internal static ж<syscall.LazyProc> procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo");
internal static ж<syscall.LazyProc> procSetConsoleTextAttribute = kernel32.NewProc("SetConsoleTextAttribute");
internal static ж<syscall.LazyProc> procSetConsoleCursorPosition = kernel32.NewProc("SetConsoleCursorPosition");
internal static ж<syscall.LazyProc> procFillConsoleOutputCharacter = kernel32.NewProc("FillConsoleOutputCharacterW");
internal static ж<syscall.LazyProc> procFillConsoleOutputAttribute = kernel32.NewProc("FillConsoleOutputAttribute");
internal static ж<syscall.LazyProc> procGetConsoleCursorInfo = kernel32.NewProc("GetConsoleCursorInfo");
internal static ж<syscall.LazyProc> procSetConsoleCursorInfo = kernel32.NewProc("SetConsoleCursorInfo");
internal static ж<syscall.LazyProc> procSetConsoleTitle = kernel32.NewProc("SetConsoleTitleW");
internal static ж<syscall.LazyProc> procGetConsoleMode = kernel32.NewProc("GetConsoleMode");
internal static ж<syscall.LazyProc> procSetConsoleMode = kernel32.NewProc("SetConsoleMode");
internal static ж<syscall.LazyProc> procCreateConsoleScreenBuffer = kernel32.NewProc("CreateConsoleScreenBuffer");

partial struct writer {
    internal io.Writer @out;
    internal syscall.Handle handle;
    internal syscall.Handle althandle;
    internal word oldattr;
    internal word curattr;
    internal coord oldpos;
    internal bytes.Buffer rest;
    internal sync.Mutex mutex;
}

public static io.Writer NewColorable(ж<os.File> @file) {
    if (@file == nil) {
        throw panic("nil passed instead of *os.File to NewColorable()");
    }

    var fd = @file.Fd();
    ref var mode = ref heap(new uint32(), out var Ꮡmode);
    var err = syscall.GetConsoleMode((syscall.Handle)fd, Ꮡmode); if (err == nil) {
        if ((mode & (uint32)cENABLE_VIRTUAL_TERMINAL_PROCESSING) != 0) {
            return new os.FileжWriter(@file);
        }
        ref var csbi = ref heap(new consoleScreenBufferInfo(), out var Ꮡcsbi);
        ref var handle = ref heap<syscall.Handle>((syscall.Handle)fd, out var Ꮡhandle);
        var ᴋ0 = Ꮡcsbi;
                stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ0);
        System.GC.KeepAlive(ᴋ0);
        return new writerжWriter(Ꮡ(new writer(@out: new os.FileжWriter(@file), handle: handle, oldattr: csbi.attributes, curattr: csbi.attributes, oldpos: new coord(0, 0))));
    }
    return new os.FileжWriter(@file);
}

public static io.Writer NewColorableStdout() {
    return NewColorable(os.Stdout);
}

public static io.Writer NewColorableStderr() {
    return NewColorable(os.Stderr);
}

internal static (nint, error) doTitleSequence(slice<byte> data) {
    if (len(data) == 0) {
        return (0, io.EOF);
    }
    if (data[0] != '0' && data[0] != '2') {
        return (1, default);
    }
    if (len(data) < 2) {
        return (1, io.EOF);
    }
    if (data[1] != ';') {
        return (2, default);
    }
    nint end = bytes.IndexAny(data[2..], "\a\n");
    if (end < 0) {
        return (len(data), io.EOF);
    }
    if (end > 0) {
        var (title, err) = syscall.UTF16PtrFromString((@string)(data.slice(2, 2 + end)));
        if (err == nil) {
            var ᴋ1 = title;
                        stdsyscall.SyscallN(procSetConsoleTitle.Addr(), (uintptr)ᴋ1);
            System.GC.KeepAlive(ᴋ1);
        }
    }
    return (end + 3, default);
}

internal static (nint, error) atoiWithDefault(@string s, nint def) {
    if (s == ""u8) {
        return (def, default);
    }
    return strconv.Atoi(s);
}

internal static slice<@string> splitParameters(@string s, slice<@string> storage) {
    nint n = strings.Count(s, ";") + 1;
    if (n > cap(storage)) {
        storage = new slice<@string>(n);
    } else {
        storage = storage.slice(0, n);
    }
    for (nint i = 0; i < n - 1; i++) {
        nint end = strings.IndexByte(s, (byte)';');
        storage[i] = s.slice(0, end);
        s = s.slice(end + 1);
    }
    storage[n - 1] = s;
    return storage;
}

internal static (nint n, error err) Write⁔(/*this*/ ж<writer> Ꮡw, slice<byte> data) { nint n = default; error err = default; GoFrame ᒐ = default; try {
    ref var w = ref Ꮡw.DerefOrNull();

    w.mutex.Lock();
    defer(Ꮡw.Ꮡmutex.Unlock, ref ᒐ);

    if (w.rest.Len() == 0 && bytes.IndexByte(data, 0x1b) == -1) {
        w.@out.Write(data);
        (n, err) = (len(data), default); goto ᒐdone;
    }

    ref var csbi = ref heap(new consoleScreenBufferInfo(), out var Ꮡcsbi);
    var handle = w.handle;

    var input = data;
    if (w.rest.Len() > 0) {
        w.rest.Write(data);
        input = w.rest.Bytes();
        w.rest.Reset();
    }
    var er = bytes.NewReader(input);
loop:
    while (er.Len() > 0) {
        var remaining = input.slice(len(input) - er.Len());
        nint escape = bytes.IndexByte(remaining, 0x1b);
        if (escape < 0) {
            w.@out.Write(remaining);
            goto break_loop;
        }
        if (escape > 0) {
            var (nΔ1, errΔ1) = w.@out.Write(remaining.slice(0, escape)); if (errΔ1 != nil || nΔ1 != escape) {
                goto break_loop;
            }
        }
        er.Seek((int64)(escape + 1), io.SeekCurrent);
        var (c2, errΔ2) = er.ReadByte();
        if (errΔ2 != nil) {
            goto break_loop;
        }

        switch (c2) {
        case (byte)'>': {
            continue;
            break;
        }
        case (byte)']': {
            if (bytes.IndexByte(remaining.slice(escape + 2), 0x07) == -1) {
                w.rest.Write(remaining.slice(escape));
                goto break_loop;
            }
            var (consumed, errΔ4) = doTitleSequence(remaining.slice(escape + 2));
            er.Seek((int64)consumed, io.SeekCurrent);
            if (errΔ4 != nil) {
                w.rest.Write(remaining.slice(escape));
                goto break_loop;
            }
            continue;
            break;
        }
        case (byte)'7': {
            var ᴋ2 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ2);
            System.GC.KeepAlive(ᴋ2);
            w.oldpos = csbi.cursorPosition;
            continue;
            break;
        }
        case (byte)'8': {
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, w.oldpos.param());
            continue;
            break;
        }
        case 0x5b: {
            break;
        }
        default: {
            continue;
            break;
        }}

        var @params = remaining.slice(escape + 2);
        slice<byte> buf = default;
        byte m = default;
        foreach (var (i, c) in range(@params)) {
            if (('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || c == '@') {
                m = c;
                buf = @params.slice(0, i);
                er.Seek((int64)(i + 1), io.SeekCurrent);
                break;
            }
        }
        if (m == 0) {
            w.rest.Write(remaining.slice(escape));
            goto break_loop;
        }

        switch (m) {
        case (byte)'A': {
            (n, errΔ2) = atoiWithDefault((@string)buf, 1);
            if (errΔ2 != nil) {
                continue;
            }
            var ᴋ3 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ3);
            System.GC.KeepAlive(ᴋ3);
            csbi.cursorPosition.y -= ((@short)(int16)n);
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'B': {
            (n, errΔ2) = atoiWithDefault((@string)buf, 1);
            if (errΔ2 != nil) {
                continue;
            }
            var ᴋ4 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ4);
            System.GC.KeepAlive(ᴋ4);
            csbi.cursorPosition.y += ((@short)(int16)n);
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'C': {
            (n, errΔ2) = atoiWithDefault((@string)buf, 1);
            if (errΔ2 != nil) {
                continue;
            }
            var ᴋ5 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ5);
            System.GC.KeepAlive(ᴋ5);
            csbi.cursorPosition.x += ((@short)(int16)n);
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'D': {
            (n, errΔ2) = atoiWithDefault((@string)buf, 1);
            if (errΔ2 != nil) {
                continue;
            }
            var ᴋ6 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ6);
            System.GC.KeepAlive(ᴋ6);
            csbi.cursorPosition.x -= ((@short)(int16)n);
            if (csbi.cursorPosition.x < 0) {
                csbi.cursorPosition.x = 0;
            }
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'E': {
            (n, errΔ2) = atoiWithDefault((@string)buf, 1);
            if (errΔ2 != nil) {
                continue;
            }
            var ᴋ7 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ7);
            System.GC.KeepAlive(ᴋ7);
            csbi.cursorPosition.x = 0;
            csbi.cursorPosition.y += ((@short)(int16)n);
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'F': {
            (n, errΔ2) = atoiWithDefault((@string)buf, 1);
            if (errΔ2 != nil) {
                continue;
            }
            var ᴋ8 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ8);
            System.GC.KeepAlive(ᴋ8);
            csbi.cursorPosition.x = 0;
            csbi.cursorPosition.y -= ((@short)(int16)n);
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'G': {
            (n, errΔ2) = strconv.Atoi((@string)buf);
            if (errΔ2 != nil) {
                continue;
            }
            if (n < 1) {
                n = 1;
            }
            var ᴋ9 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ9);
            System.GC.KeepAlive(ᴋ9);
            csbi.cursorPosition.x = (@short)(int16)(n - 1);
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'H' or (byte)'f': {
            if (len(buf) > 0) {
                array<@string> storage = new(8);
                var token = splitParameters((@string)buf, storage[..]);
                switch (len(token)) {
                case 1: {
                    var (n1, errΔ13) = strconv.Atoi(token[0]);
                    if (errΔ13 != nil) {
                        continue;
                    }
                    var ᴋ10 = Ꮡcsbi;
                                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ10);
                    System.GC.KeepAlive(ᴋ10);
                    csbi.cursorPosition.y = (@short)(int16)(n1 - 1);
                    break;
                }
                case 2: {
                    var (n1, errΔ14) = strconv.Atoi(token[0]);
                    if (errΔ14 != nil) {
                        continue;
                    }
                    (var n2, errΔ14) = strconv.Atoi(token[1]);
                    if (errΔ14 != nil) {
                        continue;
                    }
                    csbi.cursorPosition.x = (@short)(int16)(n2 - 1);
                    csbi.cursorPosition.y = (@short)(int16)(n1 - 1);
                    break;
                }
                default: {
                    var ᴋ11 = Ꮡcsbi;
                                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ11);
                    System.GC.KeepAlive(ᴋ11);
                    break;
                }}

            } else {
                var ᴋ12 = Ꮡcsbi;
                                stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ12);
                System.GC.KeepAlive(ᴋ12);
                csbi.cursorPosition.y = 0;
            }
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, csbi.cursorPosition.param());
            break;
        }
        case (byte)'J': {
            nint nΔ3 = 0;
            if (len(buf) > 0) {
                (nΔ3, errΔ2) = strconv.Atoi((@string)buf);
                if (errΔ2 != nil) {
                    continue;
                }
            }
            dword count = default;
            ref var written = ref heap(new dword(), out var Ꮡwritten);
            coord cursor = default;
            var ᴋ13 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ13);
            System.GC.KeepAlive(ᴋ13);
            switch (nΔ3) {
            case 0: {
                cursor = new coord(x: csbi.cursorPosition.x, y: csbi.cursorPosition.y);
                count = ((dword)(uint32)csbi.size.x) - ((dword)(uint32)csbi.cursorPosition.x) + ((dword)(uint32)(csbi.size.y - csbi.cursorPosition.y)) * ((dword)(uint32)csbi.size.x);
                break;
            }
            case 1: {
                cursor = new coord(x: csbi.window.left, y: csbi.window.top);
                count = ((dword)(uint32)csbi.size.x) - ((dword)(uint32)csbi.cursorPosition.x) + ((dword)(uint32)(csbi.window.top - csbi.cursorPosition.y)) * ((dword)(uint32)csbi.size.x);
                break;
            }
            case 2: {
                cursor = new coord(x: csbi.window.left, y: csbi.window.top);
                count = ((dword)(uint32)csbi.size.x) - ((dword)(uint32)csbi.cursorPosition.x) + ((dword)(uint32)(csbi.size.y - csbi.cursorPosition.y)) * ((dword)(uint32)csbi.size.x);
                break;
            }}

            var ᴋ14 = Ꮡwritten;
                        stdsyscall.SyscallN(procFillConsoleOutputCharacter.Addr(), (uintptr)handle, (uintptr)(rune)' ', (uintptr)count, cursor.param(), (uintptr)ᴋ14);
            System.GC.KeepAlive(ᴋ14);
            var evalᴛ1 = procFillConsoleOutputAttribute.Addr();
            var evalᴛ2 = cursor.param();

            var ᴋ15 = Ꮡwritten;
                        stdsyscall.SyscallN(evalᴛ1, (uintptr)handle, (uintptr)csbi.attributes, (uintptr)count, evalᴛ2, (uintptr)ᴋ15);
            System.GC.KeepAlive(ᴋ15);
            break;
        }
        case (byte)'K': {
            nint nΔ4 = 0;
            if (len(buf) > 0) {
                (nΔ4, errΔ2) = strconv.Atoi((@string)buf);
                if (errΔ2 != nil) {
                    continue;
                }
            }
            var ᴋ16 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ16);
            System.GC.KeepAlive(ᴋ16);
            coord cursor = default;
            dword count = default;
            ref var written = ref heap(new dword(), out var Ꮡwritten);
            switch (nΔ4) {
            case 0: {
                cursor = new coord(x: csbi.cursorPosition.x, y: csbi.cursorPosition.y);
                count = (dword)(uint32)(csbi.size.x - csbi.cursorPosition.x);
                break;
            }
            case 1: {
                cursor = new coord(x: csbi.window.left, y: csbi.cursorPosition.y);
                count = (dword)(uint32)(csbi.size.x - csbi.cursorPosition.x);
                break;
            }
            case 2: {
                cursor = new coord(x: csbi.window.left, y: csbi.cursorPosition.y);
                count = (dword)(uint32)csbi.size.x;
                break;
            }}

            var ᴋ17 = Ꮡwritten;
                        stdsyscall.SyscallN(procFillConsoleOutputCharacter.Addr(), (uintptr)handle, (uintptr)(rune)' ', (uintptr)count, cursor.param(), (uintptr)ᴋ17);
            System.GC.KeepAlive(ᴋ17);
            var evalᴛ3 = procFillConsoleOutputAttribute.Addr();
            var evalᴛ4 = cursor.param();

            var ᴋ18 = Ꮡwritten;
                        stdsyscall.SyscallN(evalᴛ3, (uintptr)handle, (uintptr)csbi.attributes, (uintptr)count, evalᴛ4, (uintptr)ᴋ18);
            System.GC.KeepAlive(ᴋ18);
            break;
        }
        case (byte)'X': {
            nint nΔ5 = 0;
            if (len(buf) > 0) {
                (nΔ5, errΔ2) = strconv.Atoi((@string)buf);
                if (errΔ2 != nil) {
                    continue;
                }
            }
            var ᴋ19 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ19);
            System.GC.KeepAlive(ᴋ19);
            coord cursor = default;
            ref var written = ref heap(new dword(), out var Ꮡwritten);
            cursor = new coord(x: csbi.cursorPosition.x, y: csbi.cursorPosition.y);
            var ᴋ20 = Ꮡwritten;
                        stdsyscall.SyscallN(procFillConsoleOutputCharacter.Addr(), (uintptr)handle, (uintptr)(rune)' ', (uintptr)nΔ5, cursor.param(), (uintptr)ᴋ20);
            System.GC.KeepAlive(ᴋ20);
            var evalᴛ5 = procFillConsoleOutputAttribute.Addr();
            var evalᴛ6 = cursor.param();

            var ᴋ21 = Ꮡwritten;
                        stdsyscall.SyscallN(evalᴛ5, (uintptr)handle, (uintptr)csbi.attributes, (uintptr)nΔ5, evalᴛ6, (uintptr)ᴋ21);
            System.GC.KeepAlive(ᴋ21);
            break;
        }
        case (byte)'m': {
            var attr = w.curattr;
            @string cs = (@string)buf;
            if (cs == ""u8) {
                if (w.curattr != w.oldattr) {
                    stdsyscall.SyscallN(procSetConsoleTextAttribute.Addr(), (uintptr)handle, (uintptr)w.oldattr);
                    w.curattr = w.oldattr;
                }
                continue;
            }
            array<@string> storage = new(8);
            var token = splitParameters(cs, storage[..]);
            for (nint i = 0; i < len(token); i++) {
                @string ns = token[i];
                (n, errΔ2) = strconv.Atoi(ns); if (errΔ2 == nil) {
                    switch (ᐧ) {
                    case {} when n == 0 || n == 100: {
                        attr = w.oldattr;
                        break;
                    }
                    case {} when n is 4: {
                        attr |= (word)(commonLvbUnderscore);
                        break;
                    }
                    case {} when (1 <= n && n <= 3) || n == 5: {
                        attr |= (word)(foregroundIntensity);
                        break;
                    }
                    case {} when n == 7 || n == 27: {
                        attr = (word)((word)(((word)(attr & ~((word)((uint16)foregroundMask | (uint16)backgroundMask)))) | ((word)(uint16)(((word)(attr & (uint16)foregroundMask)) << 4))) | (((word)(attr & (uint16)backgroundMask)) >> 4));
                        break;
                    }
                    case {} when n is 22: {
                        attr &= unchecked((word)~(word)(foregroundIntensity));
                        break;
                    }
                    case {} when n is 24: {
                        attr &= unchecked((word)~(word)(commonLvbUnderscore));
                        break;
                    }
                    case {} when 30 <= n && n <= 37: {
                        attr &= (word)(backgroundMask);
                        if (((n - 30) & 1) != 0) {
                            attr |= (word)(foregroundRed);
                        }
                        if (((n - 30) & 2) != 0) {
                            attr |= (word)(foregroundGreen);
                        }
                        if (((n - 30) & 4) != 0) {
                            attr |= (word)(foregroundBlue);
                        }
                        break;
                    }
                    case {} when n is 38: {
                        if (i < len(token) - 2 && (token[i + 1] == "5" || token[i + 1] == "05")) {
                            var (n256, errΔ17) = strconv.Atoi(token[i + 2]); if (errΔ17 == nil) {
                                attr &= (word)(backgroundMask);
                                attr |= (word)(n256foreAttr[n256 % len(n256foreAttr)]);
                                i += 2;
                            }
                        } else if (len(token) == 5 && token[i + 1] == "2") {
                            nint r = default, g = default, b = default;
                            (r, _) = strconv.Atoi(token[i + 2]);
                            (g, _) = strconv.Atoi(token[i + 3]);
                            (b, _) = strconv.Atoi(token[i + 4]);
                            i += 4;
                            if (r > 127) {
                                attr |= (word)(foregroundRed);
                            }
                            if (g > 127) {
                                attr |= (word)(foregroundGreen);
                            }
                            if (b > 127) {
                                attr |= (word)(foregroundBlue);
                            }
                        } else {
                            attr = (word)(attr & ((word)(w.oldattr & (uint16)backgroundMask)));
                        }
                        break;
                    }
                    case {} when n is 39: {
                        attr &= (word)(backgroundMask);
                        attr |= (word)((word)(w.oldattr & (uint16)foregroundMask));
                        break;
                    }
                    case {} when 40 <= n && n <= 47: {
                        attr &= (word)(foregroundMask);
                        if (((n - 40) & 1) != 0) {
                            attr |= (word)(backgroundRed);
                        }
                        if (((n - 40) & 2) != 0) {
                            attr |= (word)(backgroundGreen);
                        }
                        if (((n - 40) & 4) != 0) {
                            attr |= (word)(backgroundBlue);
                        }
                        break;
                    }
                    case {} when n is 48: {
                        if (i < len(token) - 2 && token[i + 1] == "5") {
                            var (n256, errΔ18) = strconv.Atoi(token[i + 2]); if (errΔ18 == nil) {
                                attr &= (word)(foregroundMask);
                                attr |= (word)(((word)(uint16)(n256foreAttr[n256 % len(n256foreAttr)] << 4)));
                                i += 2;
                            }
                        } else if (len(token) == 5 && token[i + 1] == "2") {
                            nint r = default, g = default, b = default;
                            (r, _) = strconv.Atoi(token[i + 2]);
                            (g, _) = strconv.Atoi(token[i + 3]);
                            (b, _) = strconv.Atoi(token[i + 4]);
                            i += 4;
                            if (r > 127) {
                                attr |= (word)(backgroundRed);
                            }
                            if (g > 127) {
                                attr |= (word)(backgroundGreen);
                            }
                            if (b > 127) {
                                attr |= (word)(backgroundBlue);
                            }
                        } else {
                            attr = (word)(attr & ((word)(w.oldattr & (uint16)foregroundMask)));
                        }
                        break;
                    }
                    case {} when n is 49: {
                        attr &= (word)(foregroundMask);
                        attr |= (word)((word)(w.oldattr & (uint16)backgroundMask));
                        break;
                    }
                    case {} when 90 <= n && n <= 97: {
                        attr = ((word)(attr & (uint16)backgroundMask));
                        attr |= (word)(foregroundIntensity);
                        if (((n - 90) & 1) != 0) {
                            attr |= (word)(foregroundRed);
                        }
                        if (((n - 90) & 2) != 0) {
                            attr |= (word)(foregroundGreen);
                        }
                        if (((n - 90) & 4) != 0) {
                            attr |= (word)(foregroundBlue);
                        }
                        break;
                    }
                    case {} when 100 <= n && n <= 107: {
                        attr = ((word)(attr & (uint16)foregroundMask));
                        attr |= (word)(backgroundIntensity);
                        if (((n - 100) & 1) != 0) {
                            attr |= (word)(backgroundRed);
                        }
                        if (((n - 100) & 2) != 0) {
                            attr |= (word)(backgroundGreen);
                        }
                        if (((n - 100) & 4) != 0) {
                            attr |= (word)(backgroundBlue);
                        }
                        break;
                    }}

                }
            }
            if (attr != w.curattr) {
                stdsyscall.SyscallN(procSetConsoleTextAttribute.Addr(), (uintptr)handle, (uintptr)attr);
                w.curattr = attr;
            }
            break;
        }
        case (byte)'h': {
            ref var ci = ref heap(new consoleCursorInfo(), out var Ꮡci);
            @string cs = (@string)buf;
            if (cs == "5>"u8) {
                var ᴋ22 = Ꮡci;
                                stdsyscall.SyscallN(procGetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ22);
                System.GC.KeepAlive(ᴋ22);
                ci.visible = 0;
                var ᴋ23 = Ꮡci;
                                stdsyscall.SyscallN(procSetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ23);
                System.GC.KeepAlive(ᴋ23);
            } else if (cs == "?25"u8) {
                var ᴋ24 = Ꮡci;
                                stdsyscall.SyscallN(procGetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ24);
                System.GC.KeepAlive(ᴋ24);
                ci.visible = 1;
                var ᴋ25 = Ꮡci;
                                stdsyscall.SyscallN(procSetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ25);
                System.GC.KeepAlive(ᴋ25);
            } else if (cs == "?1049"u8) {
                if (w.althandle == 0) {
                    var (h, _, _) = stdsyscall.SyscallN(procCreateConsoleScreenBuffer.Addr(), (uintptr)((uintptr)((uintptr)genericRead | (uintptr)genericWrite)), 0, 0, (uintptr)consoleTextmodeBuffer, 0, 0);
                    w.althandle = (syscall.Handle)h;
                    if (w.althandle != 0) {
                        handle = w.althandle;
                        var ᴋ26 = Ꮡcsbi;
                                                stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ26);
                        System.GC.KeepAlive(ᴋ26);
                        w.curattr = csbi.attributes;
                    }
                }
            }
            break;
        }
        case (byte)'l': {
            ref var ci = ref heap(new consoleCursorInfo(), out var Ꮡci);
            @string cs = (@string)buf;
            if (cs == "5>"u8) {
                var ᴋ27 = Ꮡci;
                                stdsyscall.SyscallN(procGetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ27);
                System.GC.KeepAlive(ᴋ27);
                ci.visible = 1;
                var ᴋ28 = Ꮡci;
                                stdsyscall.SyscallN(procSetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ28);
                System.GC.KeepAlive(ᴋ28);
            } else if (cs == "?25"u8) {
                var ᴋ29 = Ꮡci;
                                stdsyscall.SyscallN(procGetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ29);
                System.GC.KeepAlive(ᴋ29);
                ci.visible = 0;
                var ᴋ30 = Ꮡci;
                                stdsyscall.SyscallN(procSetConsoleCursorInfo.Addr(), (uintptr)handle, (uintptr)ᴋ30);
                System.GC.KeepAlive(ᴋ30);
            } else if (cs == "?1049"u8) {
                if (w.althandle != 0) {
                    syscall.CloseHandle(w.althandle);
                    w.althandle = 0;
                    handle = w.handle;
                    var ᴋ31 = Ꮡcsbi;
                                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ31);
                    System.GC.KeepAlive(ᴋ31);
                    w.curattr = csbi.attributes;
                }
            }
            break;
        }
        case (byte)'s': {
            var ᴋ32 = Ꮡcsbi;
                        stdsyscall.SyscallN(procGetConsoleScreenBufferInfo.Addr(), (uintptr)handle, (uintptr)ᴋ32);
            System.GC.KeepAlive(ᴋ32);
            w.oldpos = csbi.cursorPosition;
            break;
        }
        case (byte)'u': {
            stdsyscall.SyscallN(procSetConsoleCursorPosition.Addr(), (uintptr)handle, w.oldpos.param());
            break;
        }}

continue_loop:;
    }
break_loop:;

    (n, err) = (len(data), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (n, err); }

public static Action EnableColorsStdout(ж<bool> Ꮡenabled) {
    ref var enabled = ref Ꮡenabled.DerefOrNull();

    ref var mode = ref heap(new uint32(), out var Ꮡmode);
    var h = os.Stdout.Fd();
    {
        var ᴋ33 = Ꮡmode;
                var (r, _, _) = stdsyscall.SyscallN(procGetConsoleMode.Addr(), h, (uintptr)ᴋ33);
        System.GC.KeepAlive(ᴋ33); if (r != 0) {
            {
                (r, _, _) = stdsyscall.SyscallN(procSetConsoleMode.Addr(), h, (uintptr)(mode | (uint32)cENABLE_VIRTUAL_TERMINAL_PROCESSING)); if (r != 0) {
                    if (Ꮡenabled != nil) {
                        enabled = true;
                    }
                    return [GoFunc("EnableColorsStdout.func1")] () => {
                        stdsyscall.SyscallN(procSetConsoleMode.Addr(), h, (uintptr)Ꮡmode.Value);
                    };
                }
            }
        }
    }
    if (Ꮡenabled != nil) {
        enabled = true;
    }
    return [GoFunc("EnableColorsStdout.func2")] () => {
    };
}

} // end colorable_package
