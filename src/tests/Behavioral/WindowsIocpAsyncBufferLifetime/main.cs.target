namespace go;

using fmt = fmt_package;
using os = os_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using fs = io.fs_package;
using path;

partial class main_package {

partial struct watch {
    internal syscall.Overlapped ov;
    internal @string path;
    internal slice<byte> buf;
}

internal static slice<slice<byte>> sink;

internal static void churn() {
    for (nint round = 0; round < 4; round++) {
        for (nint i = 0; i < 20000; i++) {
            sink = append(sink, new slice<byte>(64 + i % 192));
        }

        sink = default;
        runtime.GC();
    }
}

internal static void main() { GoFrame ᒐ = default; try {
    ref var dir = ref heap<@string>(out var Ꮡdir);
    (dir, var err) = os.MkdirTemp("", "iocplifetime");
    if (err != nil) {
        throw panic(err);
    }
    defer(os.RemoveAll, dir, ref ᒐ);

    (var port, err) = syscall.CreateIoCompletionPort(syscall.InvalidHandle, 0, 0, 0);
    if (err != nil) {
        throw panic(err);
    }
    defer(syscall.CloseHandle, port, ref ᒐ);

    var (name, _) = syscall.UTF16PtrFromString(dir);
    (var h, err) = syscall.CreateFile(name, syscall.FILE_LIST_DIRECTORY,
        (uint32)((UntypedInt)(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE) | (uint32)syscall.FILE_SHARE_DELETE), nil,
        syscall.OPEN_EXISTING, (uint32)((uint32)syscall.FILE_FLAG_BACKUP_SEMANTICS | (uint32)syscall.FILE_FLAG_OVERLAPPED), 0);
    if (err != nil) {
        throw panic(err);
    }
    defer(syscall.CloseHandle, h, ref ᒐ);

    var (_, errΔ1) = syscall.CreateIoCompletionPort(h, port, 0, 0); if (errΔ1 != nil) {
        throw panic(errΔ1);
    }

    var buf = new slice<byte>(4096);

    slice<slice<byte>> filler = default;
    for (nint i = 0; i < 2000; i++) {
        filler = append(filler, new slice<byte>(128));
    }

    var w = Ꮡ(new watch(path: dir, buf: buf));

    filler = default;

    var errΔ2 = syscall.ReadDirectoryChanges(h, Ꮡ(w.buf, 0), (uint32)len(w.buf), false,
        syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, w.Ꮡov, 0); if (errΔ2 != nil) {
        throw panic(errΔ2);
    }

    churn();

    var errΔ3 = os.WriteFile(filepath.Join(dir, "lifetime.txt"), slice<byte>("x"u8), 420); if (errΔ3 != nil) {
        throw panic(errΔ3);
    }

    ref var n = ref heap(new uint32(), out var Ꮡn);
    ref var key = ref heap(new uint32(), out var Ꮡkey);
    ref var ov = ref heap<ж<syscall.Overlapped>>(out var Ꮡov);

    var errΔ4 = syscall.GetQueuedCompletionStatus(port, Ꮡn, Ꮡkey, Ꮡov, 5000); if (errΔ4 != nil) {
        throw panic(errΔ4);
    }

    fmt.Println("status word written:", (uint32)w.ov.InternalHigh == n && n > 0);

    var raw = Ꮡ(w.buf, 0).Reinterpret<byte, syscall.FileNotifyInformation>();
    nint size = (nint)(raw.FileNameLength / 2);
    fmt.Println("name length nonzero:", size > 0);

    if (size > 0 && size < len(w.buf) / 2) {
        var chars = @unsafe.Slice(raw.ᏑFileName, size);
        fmt.Println("event:", raw.Action == syscall.FILE_ACTION_ADDED, syscall.UTF16ToString(chars));
    } else {
        fmt.Println("event: none");
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
