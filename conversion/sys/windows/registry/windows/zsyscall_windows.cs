namespace go.golang.org.x.sys.windows;

using syscall = syscall_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;

partial class registry_package {

internal static @unsafe.Pointer _ᴛ1ʗ;

internal static UntypedInt errnoERROR_IO_PENDING => 997;

internal static error errERROR_IO_PENDING = ((syscall.Errno)errnoERROR_IO_PENDING);
internal static error errERROR_EINVAL = ((syscall.Errno)syscall.EINVAL);

internal static error errnoErr(syscall.Errno e) {
    switch (e) {
    case var ᴛ when ᴛ == (syscall.Errno)(0): {
        return errERROR_EINVAL;
    }
    case var ᴛ when ᴛ == errnoERROR_IO_PENDING: {
        return errERROR_IO_PENDING;
    }}

    return e;
}

internal static ж<windows.LazyDLL> modadvapi32 = windows.NewLazySystemDLL("advapi32.dll");
internal static ж<windows.LazyDLL> modkernel32 = windows.NewLazySystemDLL("kernel32.dll");
internal static ж<windows.LazyProc> procRegConnectRegistryW = modadvapi32.NewProc("RegConnectRegistryW");
internal static ж<windows.LazyProc> procRegCreateKeyExW = modadvapi32.NewProc("RegCreateKeyExW");
internal static ж<windows.LazyProc> procRegDeleteKeyW = modadvapi32.NewProc("RegDeleteKeyW");
internal static ж<windows.LazyProc> procRegDeleteValueW = modadvapi32.NewProc("RegDeleteValueW");
internal static ж<windows.LazyProc> procRegEnumValueW = modadvapi32.NewProc("RegEnumValueW");
internal static ж<windows.LazyProc> procRegLoadMUIStringW = modadvapi32.NewProc("RegLoadMUIStringW");
internal static ж<windows.LazyProc> procRegSetValueExW = modadvapi32.NewProc("RegSetValueExW");
internal static ж<windows.LazyProc> procExpandEnvironmentStringsW = modkernel32.NewProc("ExpandEnvironmentStringsW");

internal static error /*regerrno*/ regConnectRegistry(ж<uint16> machinename, syscall.Handle key, ж<syscall.Handle> result) {
    error regerrno = default;

    var ᴋ0 = machinename;
    var ᴋ1 = result;
        var (r0, _, _) = syscall.SyscallN(procRegConnectRegistryW.Addr(), (uintptr)ᴋ0, (uintptr)key, (uintptr)ᴋ1);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static error /*regerrno*/ regCreateKeyEx(syscall.Handle key, ж<uint16> subkey, uint32 reserved, ж<uint16> @class, uint32 options, uint32 desired, ж<syscall.SecurityAttributes> sa, ж<syscall.Handle> result, ж<uint32> disposition) {
    error regerrno = default;

    var ᴋ2 = subkey;
    var ᴋ3 = @class;
    var ᴋ4 = sa;
    var ᴋ5 = result;
    var ᴋ6 = disposition;
        var (r0, _, _) = syscall.SyscallN(procRegCreateKeyExW.Addr(), (uintptr)key, (uintptr)ᴋ2, (uintptr)reserved, (uintptr)ᴋ3, (uintptr)options, (uintptr)desired, (uintptr)ᴋ4, (uintptr)ᴋ5, (uintptr)ᴋ6);
    System.GC.KeepAlive(ᴋ2);
    System.GC.KeepAlive(ᴋ3);
    System.GC.KeepAlive(ᴋ4);
    System.GC.KeepAlive(ᴋ5);
    System.GC.KeepAlive(ᴋ6);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static error /*regerrno*/ regDeleteKey(syscall.Handle key, ж<uint16> subkey) {
    error regerrno = default;

    var ᴋ7 = subkey;
        var (r0, _, _) = syscall.SyscallN(procRegDeleteKeyW.Addr(), (uintptr)key, (uintptr)ᴋ7);
    System.GC.KeepAlive(ᴋ7);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static error /*regerrno*/ regDeleteValue(syscall.Handle key, ж<uint16> name) {
    error regerrno = default;

    var ᴋ8 = name;
        var (r0, _, _) = syscall.SyscallN(procRegDeleteValueW.Addr(), (uintptr)key, (uintptr)ᴋ8);
    System.GC.KeepAlive(ᴋ8);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static error /*regerrno*/ regEnumValue(syscall.Handle key, uint32 index, ж<uint16> name, ж<uint32> nameLen, ж<uint32> reserved, ж<uint32> valtype, ж<byte> buf, ж<uint32> buflen) {
    error regerrno = default;

    var ᴋ9 = name;
    var ᴋ10 = nameLen;
    var ᴋ11 = reserved;
    var ᴋ12 = valtype;
    var ᴋ13 = buf;
    var ᴋ14 = buflen;
        var (r0, _, _) = syscall.SyscallN(procRegEnumValueW.Addr(), (uintptr)key, (uintptr)index, (uintptr)ᴋ9, (uintptr)ᴋ10, (uintptr)ᴋ11, (uintptr)ᴋ12, (uintptr)ᴋ13, (uintptr)ᴋ14);
    System.GC.KeepAlive(ᴋ9);
    System.GC.KeepAlive(ᴋ10);
    System.GC.KeepAlive(ᴋ11);
    System.GC.KeepAlive(ᴋ12);
    System.GC.KeepAlive(ᴋ13);
    System.GC.KeepAlive(ᴋ14);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static error /*regerrno*/ regLoadMUIString(syscall.Handle key, ж<uint16> name, ж<uint16> buf, uint32 buflen, ж<uint32> buflenCopied, uint32 flags, ж<uint16> dir) {
    error regerrno = default;

    var ᴋ15 = name;
    var ᴋ16 = buf;
    var ᴋ17 = buflenCopied;
    var ᴋ18 = dir;
        var (r0, _, _) = syscall.SyscallN(procRegLoadMUIStringW.Addr(), (uintptr)key, (uintptr)ᴋ15, (uintptr)ᴋ16, (uintptr)buflen, (uintptr)ᴋ17, (uintptr)flags, (uintptr)ᴋ18);
    System.GC.KeepAlive(ᴋ15);
    System.GC.KeepAlive(ᴋ16);
    System.GC.KeepAlive(ᴋ17);
    System.GC.KeepAlive(ᴋ18);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static error /*regerrno*/ regSetValueEx(syscall.Handle key, ж<uint16> valueName, uint32 reserved, uint32 vtype, ж<byte> buf, uint32 bufsize) {
    error regerrno = default;

    var ᴋ19 = valueName;
    var ᴋ20 = buf;
        var (r0, _, _) = syscall.SyscallN(procRegSetValueExW.Addr(), (uintptr)key, (uintptr)ᴋ19, (uintptr)reserved, (uintptr)vtype, (uintptr)ᴋ20, (uintptr)bufsize);
    System.GC.KeepAlive(ᴋ19);
    System.GC.KeepAlive(ᴋ20);
    if ((uint32)r0 != 0) {
        regerrno = ((syscall.Errno)(uintptr)(uint32)r0);
    }
    return regerrno;
}

internal static (uint32 n, error err) expandEnvironmentStrings(ж<uint16> src, ж<uint16> dst, uint32 size) {
    uint32 n = default;
    error err = default;

    var ᴋ21 = src;
    var ᴋ22 = dst;
        var (r0, _, e1) = syscall.SyscallN(procExpandEnvironmentStringsW.Addr(), (uintptr)ᴋ21, (uintptr)ᴋ22, (uintptr)size);
    System.GC.KeepAlive(ᴋ21);
    System.GC.KeepAlive(ᴋ22);
    n = (uint32)r0;
    if (n == 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}

} // end registry_package
