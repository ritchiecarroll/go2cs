// AuxvLinknameTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// The body of a //go:linkname pull of runtime.getAuxv (golang.org/x/sys/cpu and unix): the kernel's pairs on Linux, nil
/// where Go's own auxv is nil.
/// </summary>
[TestClass]
public class AuxvLinknameTests
{
    private const ulong AT_PAGESZ = 6;

    [TestMethod]
    public void TheVectorIsTheKernelsOnLinuxAndNilElsewhere()
    {
        slice<uintptr> auxv = runtime_package.GoLinknameGetAuxv();

        if (!OperatingSystem.IsLinux())
        {
            Assert.IsTrue(auxv == nil);
            return;
        }

        Assert.IsTrue(auxv.Length > 0);
        Assert.AreEqual((nint)0, auxv.Length % 2, "(tag, value) pairs");

        ulong pageSize = 0;

        for (nint i = 0; i < auxv.Length; i += 2)
        {
            Assert.AreNotEqual(0UL, (ulong)(nuint)auxv[i], "AT_NULL ends the vector and is not part of it");

            if ((ulong)(nuint)auxv[i] == AT_PAGESZ)
                pageSize = (ulong)(nuint)auxv[i + 1];
        }

        Assert.AreEqual((ulong)Environment.SystemPageSize, pageSize);
    }
}
