namespace go;

using fmt = fmt_package;
using os = os_package;
using filepath = path.filepath_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using fs = io.fs_package;
using path;

partial class main_package {

partial struct inode {
    internal syscall.Handle handle;
}

partial struct watch {
    internal syscall.Overlapped ov;
    internal ж<inode> ino;
    internal @string path;
    internal map<@string, uint64> names;
    internal slice<byte> buf;
}

internal static void main() { GoFrame ᒐ = default; try {
    ref var dir = ref heap<@string>(out var Ꮡdir);
    (dir, var err) = os.MkdirTemp("", "iocpcontainerof");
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
    ref var h = ref heap<syscall.Handle>(out var Ꮡh);
    (h, err) = syscall.CreateFile(name, syscall.FILE_LIST_DIRECTORY,
        (uint32)((UntypedInt)(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE) | (uint32)syscall.FILE_SHARE_DELETE), nil,
        syscall.OPEN_EXISTING, (uint32)((uint32)syscall.FILE_FLAG_BACKUP_SEMANTICS | (uint32)syscall.FILE_FLAG_OVERLAPPED), 0);
    if (err != nil) {
        throw panic(err);
    }
    defer(syscall.CloseHandle, h, ref ᒐ);

    var (_, errΔ1) = syscall.CreateIoCompletionPort(h, port, 0, 0); if (errΔ1 != nil) {
        throw panic(errΔ1);
    }

    var w = Ꮡ(new watch(ino: Ꮡ(new inode(handle: h)), path: dir, names: new map<@string, uint64>{["a.txt"] = 7}, buf: new slice<byte>(4096)));

    var errΔ2 = syscall.ReadDirectoryChanges(h, Ꮡ(w.buf, 0), (uint32)len(w.buf), false,
        syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, w.Ꮡov, 0); if (errΔ2 != nil) {
        throw panic(errΔ2);
    }

    var errΔ3 = os.WriteFile(filepath.Join(dir, "a.txt"), slice<byte>("x"u8), 420); if (errΔ3 != nil) {
        throw panic(errΔ3);
    }

    ref var n = ref heap(new uint32(), out var Ꮡn);
    ref var key = ref heap(new uint32(), out var Ꮡkey);
    ref var ov = ref heap<ж<syscall.Overlapped>>(out var Ꮡov);

    var errΔ4 = syscall.GetQueuedCompletionStatus(port, Ꮡn, Ꮡkey, Ꮡov, 5000); if (errΔ4 != nil) {
        throw panic(errΔ4);
    }

    var got = ov.Reinterpret<syscall.Overlapped, watch>();

    fmt.Println("same watch:", got == w);
    fmt.Println("path kept:", got.path == dir);
    fmt.Println("names kept:", got.names["a.txt"]);
    fmt.Println("handle kept:", got.ino.handle == h);

    var raw = Ꮡ(got.buf, 0).Reinterpret<byte, syscall.FileNotifyInformation>();
    nint size = (nint)(raw.FileNameLength / 2);
    var chars = @unsafe.Slice(raw.ᏑFileName, size);
    fmt.Println("event:", raw.Action == syscall.FILE_ACTION_ADDED, syscall.UTF16ToString(chars));
    fmt.Println("bytes reported:", n > 0);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
