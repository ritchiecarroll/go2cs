// Converted from Go source: "trap_windows.go" in module github.com/inconshreveable/mousetrap@v1.1.0.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.github.com.inconshreveable;

using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class mousetrap_package {

internal static (ж<syscall.ProcessEntry32>, error) getProcessEntry(nint pid) { GoFrame ᒐ = default; try {
    var (snapshot, err) = syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0);
    if (err != nil) {
        return (default, err);
    }
    defer(syscall.CloseHandle, snapshot, ref ᒐ);
    ref var procEntry = ref heap(new syscall.ProcessEntry32(), out var ᏑprocEntry);
    procEntry.Size = (uint32)/* unsafe.Sizeof(procEntry) */ (uintptr)568;
    err = syscall.Process32First(snapshot, ᏑprocEntry); if (err != nil) {
        return (default, err);
    }
    for (;;) {
        if (procEntry.ProcessID == (uint32)pid) {
            return (ᏑprocEntry, default);
        }
        err = syscall.Process32Next(snapshot, ᏑprocEntry);
        if (err != nil) {
            return (default, err);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static bool StartedByExplorer() {
    var (pe, err) = getProcessEntry(syscall.Getppid());
    if (err != nil) {
        return false;
    }
    return "explorer.exe"u8 == syscall.UTF16ToString(pe.ExeFile[..]);
}

} // end mousetrap_package
