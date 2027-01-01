namespace go.golang.org.x.sys;

using @unsafe = unsafe_package;

partial class unix_package {

public static error PtraceGetRegSetArm64(nint pid, nint addr, ж<PtraceRegsArm64> regsout) {
    ref var iovec = ref heap<Iovec>(new Iovec(regsout.Reinterpret<PtraceRegsArm64, byte>(), (uint64)/* unsafe.Sizeof(*regsout) */ (uintptr)272), out var Ꮡiovec);
    return ptracePtr(PTRACE_GETREGSET, pid, (uintptr)addr, @unsafe.Pointer.FromPinnedBox(Ꮡiovec));
}

public static error PtraceSetRegSetArm64(nint pid, nint addr, ж<PtraceRegsArm64> regs) {
    ref var iovec = ref heap<Iovec>(new Iovec(regs.Reinterpret<PtraceRegsArm64, byte>(), (uint64)/* unsafe.Sizeof(*regs) */ (uintptr)272), out var Ꮡiovec);
    return ptracePtr(PTRACE_SETREGSET, pid, (uintptr)addr, @unsafe.Pointer.FromPinnedBox(Ꮡiovec));
}

} // end unix_package
