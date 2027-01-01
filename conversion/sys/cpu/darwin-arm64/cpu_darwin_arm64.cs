// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class cpu_package {

internal static void doinit() {
    setMinimalFeatures();

    ARM64.HasAES = true || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_AES\x00"u8));
    ARM64.HasPMULL = true || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_PMULL\x00"u8));
    ARM64.HasSHA1 = true || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_SHA1\x00"u8));
    ARM64.HasSHA2 = true || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_SHA256\x00"u8));

    ARM64.HasSHA3 = darwinSysctlEnabled(slice<byte>("hw.optional.armv8_2_sha3\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_SHA3\x00"u8));
    ARM64.HasSHA512 = darwinSysctlEnabled(slice<byte>("hw.optional.armv8_2_sha512\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_SHA512\x00"u8));

    ARM64.HasCRC32 = darwinSysctlEnabled(slice<byte>("hw.optional.armv8_crc32\x00"u8));

    ARM64.HasATOMICS = darwinSysctlEnabled(slice<byte>("hw.optional.armv8_1_atomics\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_LSE\x00"u8));
    ARM64.HasLRCPC = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_LRCPC\x00"u8));

    ARM64.HasFPHP = darwinSysctlEnabled(slice<byte>("hw.optional.neon_fp16\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_FP16\x00"u8));
    ARM64.HasASIMDHP = darwinSysctlEnabled(slice<byte>("hw.optional.neon_hpfp\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.AdvSIMD_HPFPCvt\x00"u8));
    ARM64.HasASIMDRDM = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_RDM\x00"u8));
    ARM64.HasASIMDDP = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_DotProd\x00"u8));
    ARM64.HasASIMDFHM = darwinSysctlEnabled(slice<byte>("hw.optional.armv8_2_fhm\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_FHM\x00"u8));
    ARM64.HasI8MM = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_I8MM\x00"u8));

    ARM64.HasJSCVT = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_JSCVT\x00"u8));
    ARM64.HasFCMA = darwinSysctlEnabled(slice<byte>("hw.optional.armv8_3_compnum\x00"u8)) || darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_FCMA\x00"u8));

    ARM64.HasDCPOP = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_DPB\x00"u8));
    ARM64.HasEVTSTRM = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_ECV\x00"u8));
    ARM64.HasDIT = darwinSysctlEnabled(slice<byte>("hw.optional.arm.FEAT_DIT\x00"u8));

    ARM64.HasCPUID = false;

    ARM64.HasSM3 = false;
    ARM64.HasSM4 = false;
    ARM64.HasSVE = false;
    ARM64.HasSVE2 = false;
}

} // end cpu_package
