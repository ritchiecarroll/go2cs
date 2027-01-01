// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class cpu_package {

internal static bool darwinSupportsAVX512() {
    return darwinSysctlEnabled(slice<byte>("hw.optional.avx512f\x00"u8)) && darwinKernelVersionCheck(21, 3, 0);
}

internal static bool darwinKernelVersionCheck(nint major, nint minor, nint patch) {
    ref var release = ref heap(new array<byte>(256), out var Ꮡrelease);
    var err = darwinOSRelease(Ꮡrelease);
    if (err != nil) {
        return false;
    }

    array<nint> mmp = new(3);
    nint c = 0;
Loop:
    foreach (var (_, b) in range(release[..])) {
        switch (ᐧ) {
        case {} when b >= (byte)'0' && b <= (byte)'9': {
            mmp[c] = 10 * mmp[c] + (nint)((byte)(b - '0'));
            break;
        }
        case {} when b is (byte)'.': {
            c++;
            if (c > 2) {
                return false;
            }
            break;
        }
        case {} when b is 0: {
            goto break_Loop;
            break;
        }
        default: {
            return false;
        }}

continue_Loop:;
    }
break_Loop:;
    if (c != 2) {
        return false;
    }
    return mmp[0] > major || mmp[0] == major && (mmp[1] > minor || mmp[1] == minor && mmp[2] >= patch);
}

} // end cpu_package
