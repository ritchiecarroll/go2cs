// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build linux || darwin
namespace go.crypto.@internal;

using syscall = syscall_package;
using testing = testing_package;

partial class cryptotest_package {

// BoundarySlices allocates a pair of slices of the given size one at the start
// of a page, another at the end. Any access beyond or before the slice
// boundaries should cause a fault.
public static (slice<byte> start, slice<byte> end) BoundarySlices(ж<testing.T> t, nint size) {
    nint pageSize = syscall.Getpagesize();
    nint needPages = 2 + quo((2 * size + pageSize - 1), pageSize);
    var (b, err) = syscall.Mmap(0, 0, needPages * pageSize, (nint)((nint)syscall.PROT_READ | (nint)syscall.PROT_WRITE),
        (nint)((nint)syscall.MAP_ANON | (nint)syscall.MAP_PRIVATE));
    if (err != nil) {
        t.Fatalf("mmap failed: %v", err);
    }
    var bʗ1 = b;
    t.Cleanup([GoFunc("BoundarySlices.func1")] () => {
        syscall.Munmap(bʗ1);
    });
    var errΔ1 = syscall.Mprotect(b.slice(0, pageSize), syscall.PROT_NONE); if (errΔ1 != nil) {
        t.Fatalf("mprotect low failed: %v", errΔ1);
    }
    var errΔ2 = syscall.Mprotect(b.slice(len(b) - pageSize), syscall.PROT_NONE); if (errΔ2 != nil) {
        t.Fatalf("mprotect high failed: %v", errΔ2);
    }
    return (b.slice(pageSize, pageSize + size, pageSize + size), b.slice(len(b) - pageSize - size, len(b) - pageSize, len(b) - pageSize));
}

} // end cryptotest_package
