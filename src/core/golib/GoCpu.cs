// GoCpu.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.InteropServices;
using System.Runtime.Intrinsics.X86;

namespace go.golib;

// ---------------------------------------------------------------------------------------------
// GoCpu -- managed bodies for the assembly functions of golang.org/x/sys/cpu: two on x86 (sqlite-cs S21,
// docs/phase4/DESIGN-sqlite-cs-funcptr.md sections 2.3 and 3.7) and four on arm64 (issue 106).
//
// x/sys/cpu's init decodes its feature flags from `cpuid` and `xgetbv`, which it implements in
// assembly. A converted program that imports it (modernc.org/libc does on windows and darwin) would
// otherwise die in that init. The converter forwards the two bodyless functions here, by name and
// checked signature (asmForwardBodies, src/go2cs/asmForwardBodies.go), so x/sys/cpu keeps Go's own
// decoding of the bits:
//   - Cpuid reads the processor through X86Base.CpuId: the same leaves and bits Go's assembly reads.
//   - Xgetbv is SYNTHESISED. .NET has no XGETBV, so XCR0 is built from what .NET reports the OS
//     enables: x87 always, SSE state from Sse.IsSupported, AVX state from Avx.IsSupported, the three
//     AVX-512 states from Avx512F.IsSupported. It is a register image from .NET's view of the CPU,
//     not a hardware read.
//
// On linux/arm64 the init takes its flags from the kernel's hardware bits in /proc/self/auxv. A program that
// may not read that file, such as one with file capabilities, reads the ID registers with MRS instead, which
// the kernel traps and answers. Managed code has no MRS, so Getisar0, Getisar1, Getpfr0 and Getzfr0 are
// SYNTHESISED from getauxval, libc's copy of the same bits: each field holds the value the Arm architecture
// gives the feature that the kernel reports. Go's own decoding of the registers then sets the same flags.
// internal/cpu's getisar0 and getpfr0 answer here too.
// ---------------------------------------------------------------------------------------------

/// <summary>
/// Managed bodies for golang.org/x/sys/cpu's assembly: <c>cpuid</c> through <see cref="X86Base.CpuId"/>,
/// a SYNTHESISED <c>xgetbv</c>, and four SYNTHESISED arm64 ID registers.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoCpu
{
    /// <summary>
    /// x/sys/cpu's <c>cpuid(eaxArg, ecxArg uint32) (eax, ebx, ecx, edx uint32)</c>: the processor's
    /// CPUID leaf <paramref name="eaxArg"/>, subleaf <paramref name="ecxArg"/>. All zero where the
    /// process does not run on x86, as Go's flags are all false there.
    /// </summary>
    public static (uint eax, uint ebx, uint ecx, uint edx) Cpuid(uint eaxArg, uint ecxArg)
    {
        if (!X86Base.IsSupported)
            return (0, 0, 0, 0);

        (int eax, int ebx, int ecx, int edx) = X86Base.CpuId(unchecked((int)eaxArg), unchecked((int)ecxArg));

        return (unchecked((uint)eax), unchecked((uint)ebx), unchecked((uint)ecx), unchecked((uint)edx));
    }

    /// <summary>
    /// x/sys/cpu's <c>xgetbv() (eax, edx uint32)</c>, XCR0 with ecx = 0, SYNTHESISED from .NET's view
    /// of the CPU: bit 0 (x87) on x86, bit 1 (SSE) when <see cref="Sse.IsSupported"/>, bit 2 (AVX) when
    /// <see cref="Avx.IsSupported"/>, bits 5 to 7 (opmask, ZMM_Hi256, Hi16_ZMM) when
    /// <see cref="Avx512F.IsSupported"/> as well. The high word is zero. .NET reports a feature only when
    /// the OS also enables its state, which is what x/sys/cpu reads XCR0 to learn.
    /// </summary>
    public static (uint eax, uint edx) Xgetbv() =>
        (SynthesizedXcr0(X86Base.IsSupported, Sse.IsSupported, Avx.IsSupported, Avx512F.IsSupported), 0);

    /// <summary>The low word of the synthesised XCR0, from the four answers .NET gives.</summary>
    internal static uint SynthesizedXcr0(bool x86, bool sse, bool avx, bool avx512)
    {
        if (!x86)
            return 0;

        uint eax = 1;

        if (sse)
            eax |= 1u << 1;

        if (avx)
            eax |= 1u << 2;

        if (avx && avx512)
            eax |= (1u << 5) | (1u << 6) | (1u << 7);

        return eax;
    }

    /// <summary>x/sys/cpu's <c>getisar0() uint64</c>, ID_AA64ISAR0_EL1, SYNTHESISED from the kernel's bits.</summary>
    public static ulong Getisar0() => SynthesizedIsar0(HardwareBits(AT_HWCAP));

    /// <summary>x/sys/cpu's <c>getisar1() uint64</c>, ID_AA64ISAR1_EL1, SYNTHESISED from the kernel's bits.</summary>
    public static ulong Getisar1() => SynthesizedIsar1(HardwareBits(AT_HWCAP), HardwareBits(AT_HWCAP2));

    /// <summary>x/sys/cpu's <c>getpfr0() uint64</c>, ID_AA64PFR0_EL1, SYNTHESISED from the kernel's bits.</summary>
    public static ulong Getpfr0() => SynthesizedPfr0(HardwareBits(AT_HWCAP));

    /// <summary>x/sys/cpu's <c>getzfr0() uint64</c>, ID_AA64ZFR0_EL1, SYNTHESISED from the kernel's bits.</summary>
    public static ulong Getzfr0() => SynthesizedZfr0(HardwareBits(AT_HWCAP2));

    // The bits are the kernel's, arch/arm64/include/uapi/asm/hwcap.h; x/sys/cpu has the same list.
    internal static ulong SynthesizedIsar0(nuint hwcap) =>
        Field(4, Has(hwcap, 4) ? 2 : Has(hwcap, 3) ? 1 : 0) |    // PMULL, AES
        Field(8, Has(hwcap, 5) ? 1 : 0) |                        // SHA1
        Field(12, Has(hwcap, 21) ? 2 : Has(hwcap, 6) ? 1 : 0) |  // SHA512, SHA2
        Field(16, Has(hwcap, 7) ? 1 : 0) |                       // CRC32
        Field(20, Has(hwcap, 8) ? 2 : 0) |                       // ATOMICS
        Field(28, Has(hwcap, 12) ? 1 : 0) |                      // ASIMDRDM
        Field(32, Has(hwcap, 17) ? 1 : 0) |                      // SHA3
        Field(36, Has(hwcap, 18) ? 1 : 0) |                      // SM3
        Field(40, Has(hwcap, 19) ? 1 : 0) |                      // SM4
        Field(44, Has(hwcap, 20) ? 1 : 0) |                      // ASIMDDP
        Field(48, Has(hwcap, 23) ? 1 : 0);                       // ASIMDFHM

    internal static ulong SynthesizedIsar1(nuint hwcap, nuint hwcap2) =>
        Field(0, Has(hwcap, 16) ? 1 : 0) |                       // DCPOP
        Field(12, Has(hwcap, 13) ? 1 : 0) |                      // JSCVT
        Field(16, Has(hwcap, 14) ? 1 : 0) |                      // FCMA
        Field(20, Has(hwcap, 15) ? 1 : 0) |                      // LRCPC
        Field(52, Has(hwcap2, 13) ? 1 : 0);                      // I8MM

    // Floating point and SIMD: 0 is present, 1 adds half precision, 15 is absent.
    internal static ulong SynthesizedPfr0(nuint hwcap) =>
        Field(16, !Has(hwcap, 0) ? 15 : Has(hwcap, 9) ? 1 : 0) |   // FP, FPHP
        Field(20, !Has(hwcap, 1) ? 15 : Has(hwcap, 10) ? 1 : 0) |  // ASIMD, ASIMDHP
        Field(32, Has(hwcap, 22) ? 1 : 0) |                        // SVE
        Field(48, Has(hwcap, 24) ? 1 : 0);                         // DIT

    internal static ulong SynthesizedZfr0(nuint hwcap2) => Field(0, Has(hwcap2, 1) ? 1 : 0); // SVE2

    private const nuint AT_HWCAP = 16;
    private const nuint AT_HWCAP2 = 26;

    private static bool Has(nuint bits, int bit) => (bits >> bit & 1) != 0;

    private static ulong Field(int shift, int value) => (ulong)value << shift;

    // Only linux/arm64 has these registers to read: another system refuses the instruction, which ends a Go
    // program, and no caller in x/sys/cpu or internal/cpu runs there.
    private static nuint HardwareBits(nuint type) =>
        OperatingSystem.IsLinux() && RuntimeInformation.ProcessArchitecture == Architecture.Arm64
            ? getauxval(type)
            : throw new PlatformNotSupportedException("go2cs: the arm64 ID registers are readable on linux/arm64 only");

    [DllImport("libc")]
    private static extern nuint getauxval(nuint type);
}
