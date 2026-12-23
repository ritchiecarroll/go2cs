// Program.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.example.com;

// The initializer the converter writes for a program that imports example.com/split. go2cs-gen writes ᴛᴛinitImports from
// the attribute: a direct call when the split_package it COMPILES against declares ᴛᴛinit. When the assembly that LOADS
// is a build without it, that call throws MissingMethodException before the program's first statement.
public static partial class consumer_package
{
    [GoInitImports(typeof(global::go.example.com.split_package))]
    public static void ᴛᴛinit() => ᴛᴛinitImports();
}

internal static class Program
{
    private static int Main()
    {
        consumer_package.ᴛᴛinit();
        Console.WriteLine($"SPLIT-HOOK: ran, answer {split_package.Answer()}");
        return 0;
    }
}
