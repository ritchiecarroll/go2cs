namespace go.golang.org.x.sys;

using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class unix_package {

[global::go.golib.GoInlineLayout(Size = 72, Align = 4), StructLayout(LayoutKind.Explicit, Size = 72)] partial struct PtraceRegsArm {
    [FieldOffset(0)] public array18<uint32> Uregs;
}

public static error PtraceGetRegsArm(nint pid, ж<PtraceRegsArm> regsout) {
    return ptracePtr(PTRACE_GETREGS, pid, 0, @unsafe.Pointer.FromPinnedBox(regsout));
}

public static error PtraceSetRegsArm(nint pid, ж<PtraceRegsArm> regs) {
    return ptracePtr(PTRACE_SETREGS, pid, 0, @unsafe.Pointer.FromPinnedBox(regs));
}

[global::go.golib.GoInlineLayout(Size = 272, Align = 8), StructLayout(LayoutKind.Explicit, Size = 272)] partial struct PtraceRegsArm64 {
    [FieldOffset(0)] public array31<uint64> Regs;
    [FieldOffset(248)] public uint64 Sp;
    [FieldOffset(256)] public uint64 Pc;
    [FieldOffset(264)] public uint64 Pstate;
}

public static error PtraceGetRegsArm64(nint pid, ж<PtraceRegsArm64> regsout) {
    return ptracePtr(PTRACE_GETREGS, pid, 0, @unsafe.Pointer.FromPinnedBox(regsout));
}

public static error PtraceSetRegsArm64(nint pid, ж<PtraceRegsArm64> regs) {
    return ptracePtr(PTRACE_SETREGS, pid, 0, @unsafe.Pointer.FromPinnedBox(regs));
}

} // end unix_package
