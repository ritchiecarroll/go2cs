namespace go;

using fmt = fmt_package;
using os = os_package;
using filepath = path.filepath_package;
using sort = sort_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using fs = io.fs_package;
using path;

partial class main_package {

partial struct op {
    internal syscall.Overlapped ov;
    internal @string name;
    internal slice<byte> buf;
}

internal static void main() { GoFrame ᒐ = default; try {
    var (port, err) = syscall.CreateIoCompletionPort(syscall.InvalidHandle, 0, 0, 0);
    if (err != nil) {
        throw panic(err);
    }
    defer(syscall.CloseHandle, port, ref ᒐ);

    var ops = new slice<op>(2);
    var dirs = new slice<@string>(2);

    foreach (var i in range(len(ops))) {
        var (dir, errΔ1) = os.MkdirTemp("", "iocptwo");
        if (errΔ1 != nil) {
            throw panic(errΔ1);
        }
        defer(os.RemoveAll, dir, ref ᒐ);
        dirs[i] = dir;

        var (name, _) = syscall.UTF16PtrFromString(dir);
        (var h, errΔ1) = syscall.CreateFile(name, syscall.FILE_LIST_DIRECTORY,
            (uint32)((UntypedInt)(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE) | (uint32)syscall.FILE_SHARE_DELETE), nil,
            syscall.OPEN_EXISTING, (uint32)((uint32)syscall.FILE_FLAG_BACKUP_SEMANTICS | (uint32)syscall.FILE_FLAG_OVERLAPPED), 0);
        if (errΔ1 != nil) {
            throw panic(errΔ1);
        }
        defer(syscall.CloseHandle, h, ref ᒐ);

        var (_, errΔ2) = syscall.CreateIoCompletionPort(h, port, 0, 0); if (errΔ2 != nil) {
            throw panic(errΔ2);
        }

        ops[i] = new op(name: fmt.Sprint("op", i), buf: new slice<byte>(4096));

        var errΔ3 = syscall.ReadDirectoryChanges(h, Ꮡ(ops[i].buf, 0), (uint32)len(ops[i].buf), false,
            syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, Ꮡ(ops, i).Ꮡov, 0); if (errΔ3 != nil) {
            throw panic(errΔ3);
        }
    }

    foreach (var i in range(len(ops))) {
        @string @file = fmt.Sprint("file", i, ".txt");
        var errΔ4 = os.WriteFile(filepath.Join(dirs[i], @file), slice<byte>("x"u8), 420); if (errΔ4 != nil) {
            throw panic(errΔ4);
        }
    }

    slice<@string> lines = default;

    for (nint i = 0; i < 2; i++) {
        ref var n = ref heap(new uint32(), out var Ꮡn);
        ref var key = ref heap(new uint32(), out var Ꮡkey);
        ref var ov = ref heap<ж<syscall.Overlapped>>(out var Ꮡov);

        var errΔ5 = syscall.GetQueuedCompletionStatus(port, Ꮡn, Ꮡkey, Ꮡov, 5000); if (errΔ5 != nil) {
            throw panic(errΔ5);
        }

        var got = ov.Reinterpret<syscall.Overlapped, op>();
        nint index = -1;
        foreach (var j in range(len(ops))) {
            if (got == Ꮡ(ops, j)) {
                index = j;
            }
        }

        var raw = Ꮡ(got.buf, 0).Reinterpret<byte, syscall.FileNotifyInformation>();
        var chars = @unsafe.Slice(raw.ᏑFileName, (nint)(raw.FileNameLength / 2));
        var evalᴛ1 = syscall.UTF16ToString(chars);
        lines = append(lines, fmt.Sprint("element ", index, " ", got.name, " event ", evalᴛ1));
    }

    sort.Strings(lines);
    foreach (var (_, line) in range(lines)) {
        fmt.Println(line);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
