namespace go;

using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using syscall = syscall_package;
using time = time_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static UntypedInt typeGeneric => 1;
internal static UntypedInt persistSession => 1;
internal static syscall.Errno errNotFound => /* syscall.Errno(1168) */ 1168;

partial struct credential {
    public uint32 Flags;
    public uint32 Type;
    public ж<uint16> TargetName;
    public ж<uint16> Comment;
    public syscall.Filetime LastWritten;
    public uint32 CredentialBlobSize;
    public ж<byte> CredentialBlob;
    public uint32 Persist;
    public uint32 AttributeCount;
    public ж<attribute> Attributes;
    public ж<uint16> TargetAlias;
    public ж<uint16> UserName;
}

public partial struct attribute {
    public ж<uint16> Keyword;
    public uint32 Flags;
    public uint32 ValueSize;
    public ж<byte> Value;
}

internal static ж<syscall.LazyDLL> advapi = syscall.NewLazyDLL("advapi32.dll");
internal static ж<syscall.LazyProc> credWrite = advapi.NewProc("CredWriteW");
internal static ж<syscall.LazyProc> credRead = advapi.NewProc("CredReadW");
internal static ж<syscall.LazyProc> credEnumerate = advapi.NewProc("CredEnumerateW");
internal static ж<syscall.LazyProc> credDelete = advapi.NewProc("CredDeleteW");
internal static ж<syscall.LazyProc> credFree = advapi.NewProc("CredFree");

partial struct entry {
    internal @string name, user, comment, alias;
    internal slice<byte> blob;
    internal uint32 persist, attributes;
    internal bool written;
}

internal static ж<uint16> wide(@string s) {
    var (p, err) = syscall.UTF16PtrFromString(s);

    if (err != nil) {
        throw panic(err);
    }

    return p;
}

internal static @string narrow(ж<uint16> p) {
    if (p == nil) {
        return "";
    }

    slice<uint16> units = default;

    for (@unsafe.Pointer at = @unsafe.Pointer.FromPinnedBox(p); ~@unsafe.Pointer.To<uint16>(at) != 0; at = @unsafe.Add(at, 2)) {
        units = append(units, ~@unsafe.Pointer.To<uint16>(at));
    }

    return syscall.UTF16ToString(units);
}

internal static slice<byte> copied(ж<byte> p, uint32 n) {
    if (p == nil || n == 0) {
        return [];
    }

    var b = new slice<byte>((nint)(n));
    copy(b, ~Ꮡ(new reflect.SliceHeader(Data: (uintptr)p, Len: (nint)n, Cap: (nint)n)).Reinterpret<reflect.SliceHeader, slice<byte>>());
    return b;
}

internal static entry fromWindows(ж<credential> cʗp) {
    ref var c = ref heap(cʗp, out var Ꮡc);

    var evalᴛ1 = narrow(c.TargetName);
    var evalᴛ2 = narrow(c.UserName);
    var evalᴛ3 = narrow(c.Comment);
    var evalᴛ4 = narrow(c.TargetAlias);
    var evalᴛ5 = copied(c.CredentialBlob, c.CredentialBlobSize);
    var evalᴛ6 = c.ᏑLastWritten.Nanoseconds();
    return new entry(
        name: evalᴛ1, user: evalᴛ2, comment: evalᴛ3, alias: evalᴛ4,
        blob: evalᴛ5, persist: c.Persist, attributes: c.AttributeCount,
        written: evalᴛ6 > 0
    );
}

internal static error write(entry e) {
    var c = @new<credential>();
    c.Type = typeGeneric;
    c.TargetName = wide(e.name);
    c.Comment = wide(e.comment);
    c.LastWritten = syscall.NsecToFiletime(time.Now().UnixNano());
    c.CredentialBlobSize = (uint32)len(e.blob);
    c.CredentialBlob = Ꮡ(e.blob, 0);
    c.Persist = e.persist;
    c.TargetAlias = wide(e.alias);
    c.UserName = wide(e.user);

    var (ok, _, err) = credWrite.Call((uintptr)c, 0);
    runtime.KeepAlive(c.OrTypedNil());

    if (ok == 0) {
        return err;
    }

    return default;
}

internal static (entry, error) read(@string name) { GoFrame ᒐ = default; try {
    ref var c = ref heap<ж<credential>>(out var Ꮡc);
    var ᴋ0 = wide(name);
    var ᴋ1 = Ꮡc;
        var (ok, _, err) = syscall.SyscallN(credRead.Addr(), (uintptr)ᴋ0, typeGeneric, 0, (uintptr)ᴋ1);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);

    if (ok == 0) {
        return (new entry(), err);
    }

    defer((ᴛ0, ᴛ1) => ᴛ0.Call(ᴛ1), credFree, (uintptr)c, ref ᒐ);
    return (fromWindows(c), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (slice<entry>, error) enumerate(@string filter, bool asSlice) { GoFrame ᒐ = default; try {
    ref var count = ref heap(new uint32(), out var Ꮡcount);
    ref var list = ref heap(new uintptr(), out var Ꮡlist);
    var ᴋ2 = wide(filter);
    var ᴋ3 = Ꮡcount;
    var ᴋ4 = Ꮡlist;
        var (ok, _, err) = syscall.SyscallN(credEnumerate.Addr(), (uintptr)ᴋ2, 0, (uintptr)ᴋ3, (uintptr)ᴋ4);
    System.GC.KeepAlive(ᴋ2);
    System.GC.KeepAlive(ᴋ3);
    System.GC.KeepAlive(ᴋ4);

    if (ok == 0) {
        return (default, err);
    }

    defer((ᴛ0, ᴛ1) => ᴛ0.Call(ᴛ1), credFree, list, ref ᒐ);
    slice<entry> entries = default;

    if (asSlice) {
        foreach (var (_, c) in range(~Ꮡ(new reflect.SliceHeader(Data: list, Len: (nint)count, Cap: (nint)count)).Reinterpret<reflect.SliceHeader, slice<ж<credential>>>())) {
            entries = append(entries, fromWindows(c));
        }

        return (entries, default);
    }

    for (var i = (uintptr)0; i < (uintptr)count; i++) {
        var at = ~@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)(list + i * /* unsafe.Sizeof(list) */ (uintptr)8));
        entries = append(entries, fromWindows(@unsafe.Pointer.To<credential>((@unsafe.Pointer)at)));
    }

    return (entries, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static bool /*good*/ listedOrRefused(entry want) { bool good = default; GoFrame ᒐ = default; try {
    defer([GoFunc("listedOrRefused.func1")] () => {
        var r = recover(); if (r != nil) {
            @string text = fmt.Sprint(r);
            good = strings.Contains(text, "cannot alias native memory") || strings.Contains(text, "cannot read native memory as");
        }
    }, ref ᒐ);

    var (list, err) = enumerate(want.name + "*"u8, true);
    good = err == nil && len(list) == 1 && list[0].name == want.name && ((sstring)list[0].blob) == ((sstring)want.blob);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return good; }

internal static error remove(@string name) {
    var evalᴛ1 = wide(name);
    var (ok, _, err) = credDelete.Call((uintptr)evalᴛ1, typeGeneric, 0);

    if (ok == 0) {
        return err;
    }

    return default;
}

internal static void compare(@string form, entry got, entry want) {
    fmt.Println(form, "name", got.name == want.name, "user", got.user, "comment", got.comment, "alias", got.alias == ""u8);
    fmt.Printf("%s blob %q persist %d attributes %d written %t\n"u8, form, got.blob, got.persist, got.attributes, got.written);
}

internal static void main() { GoFrame ᒐ = default; try {
    if (os.Getenv("GITHUB_ACTIONS") != "true"u8) {
        fmt.Println("not a hosted runner: the credential store was not touched");
        return;
    }

    ref var want = ref heap<entry>(new entry(
        name: fmt.Sprintf("go2cs-test-107-%d"u8, time.Now().UnixNano()), user: "a test user", comment: "written by a test of go2cs",
        blob: slice<byte>(((@string)(new byte[]{0x6f, 0x6e, 0x6c, 0x79, 0x20, 0x61, 0x20, 0x74, 0x65, 0x73, 0x74, 0x20, 0x00, 0xff}))), persist: persistSession
    ), out var Ꮡwant);

    var (_, err) = read(want.name);
    fmt.Println("absent before:", AreEqual(err, errNotFound));

    var errΔ1 = write(want); if (errΔ1 != nil) {
        fmt.Println("write:", errΔ1);
        os.Exit(1);
    }

    var wantʗ1 = want;
    defer([GoFunc("main.func1")] () => {
        fmt.Println("delete:", remove(wantʗ1.name));
        var (_, errΔ2) = read(wantʗ1.name);
        fmt.Println("absent after:", AreEqual(errΔ2, errNotFound));
        (_, errΔ2) = enumerate(wantʗ1.name + "*"u8, false);
        fmt.Println("none listed after:", AreEqual(errΔ2, errNotFound));
    }, ref ᒐ);

    (var got, err) = read(want.name);
    fmt.Println("read:", err);
    compare("read", got, want);

    (var list, err) = enumerate(want.name + "*"u8, false);
    fmt.Println("listed:", len(list), err);

    foreach (var (_, gotΔ1) in range(list)) {
        compare("listed", gotΔ1, want);
    }

    fmt.Println("listed or refused:", listedOrRefused(want));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
