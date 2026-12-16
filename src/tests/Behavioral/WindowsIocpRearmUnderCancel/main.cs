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

internal static void submit(syscall.Handle h, ж<watch> Ꮡw) {
    ref var w = ref Ꮡw.DerefOrNull();

    var err = syscall.ReadDirectoryChanges(h, Ꮡ(w.buf, 0), (uint32)len(w.buf), false,
        syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, Ꮡw.Ꮡov, 0); if (err != nil) {
        throw panic(err);
    }
}

internal static void main() { GoFrame ᒐ = default; try {
    ref var dir = ref heap<@string>(out var Ꮡdir);
    (dir, var err) = os.MkdirTemp("", "iocprearm");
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
    defer([GoFunc("main.func1")] () => {
        if (h != syscall.InvalidHandle) {
            syscall.CloseHandle(h);
        }
    }, ref ᒐ);

    var (_, errΔ1) = syscall.CreateIoCompletionPort(h, port, 0, 0); if (errΔ1 != nil) {
        throw panic(errΔ1);
    }

    var w = Ꮡ(new watch(path: dir, buf: new slice<byte>(4096)));

    submit(h, w);

    var errΔ2 = syscall.CancelIo(h); if (errΔ2 != nil) {
        throw panic(errΔ2);
    }
    submit(h, w);

    var errΔ3 = os.WriteFile(filepath.Join(dir, "rearm.txt"), slice<byte>("x"u8), 420); if (errΔ3 != nil) {
        throw panic(errΔ3);
    }

    nint aborted = 0;
    nint events = 0;

    for (nint i = 0; i < 2; i++) {
        ref var nΔ1 = ref heap(new uint32(), out var ᏑnΔ1);
        ref var keyΔ1 = ref heap(new uint32(), out var ᏑkeyΔ1);
        ref var ovΔ1 = ref heap<ж<syscall.Overlapped>>(out var ᏑovΔ1);

        var errΔ4 = syscall.GetQueuedCompletionStatus(port, ᏑnΔ1, ᏑkeyΔ1, ᏑovΔ1, 5000);
        if (ovΔ1 == nil) {
            throw panic(fmt.Sprint("no packet: ", errΔ4));
        }

        var got = ovΔ1.Reinterpret<syscall.Overlapped, watch>();
        fmt.Println("packet", i + 1, "same watch:", got == w, "path kept:", got.path == dir);

        if (AreEqual(errΔ4, syscall.ERROR_OPERATION_ABORTED)) {
            aborted++;
            continue;
        }
        if (errΔ4 != nil) {
            throw panic(errΔ4);
        }

        var raw = Ꮡ(got.buf, 0).Reinterpret<byte, syscall.FileNotifyInformation>();
        var chars = @unsafe.Slice(raw.ᏑFileName, (nint)(raw.FileNameLength / 2));
        fmt.Println("event:", raw.Action == syscall.FILE_ACTION_ADDED, syscall.UTF16ToString(chars));
        events++;
    }

    fmt.Println("aborted:", aborted, "events:", events);

    submit(h, w);

    var errΔ5 = syscall.CancelIo(h); if (errΔ5 != nil) {
        throw panic(errΔ5);
    }

    syscall.CloseHandle(h);
    h = syscall.InvalidHandle;
    w = default;
    runtime.GC();
    runtime.GC();

    ref var n = ref heap(new uint32(), out var Ꮡn);
    ref var key = ref heap(new uint32(), out var Ꮡkey);
    ref var ov = ref heap<ж<syscall.Overlapped>>(out var Ꮡov);

    err = syscall.GetQueuedCompletionStatus(port, Ꮡn, Ꮡkey, Ꮡov, 5000);
    fmt.Println("remove: aborted packet dequeued:", AreEqual(err, syscall.ERROR_OPERATION_ABORTED));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
