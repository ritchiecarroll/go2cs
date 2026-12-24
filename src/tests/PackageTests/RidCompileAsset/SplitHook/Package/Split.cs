// Split.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.example.com;

// A converted Go package whose platform builds differ in one member, as cobra's do: a file only Windows compiles has a
// package variable to initialize, so the Windows build alone declares the package initializer.
public static partial class split_package
{
    public static int Answer() => 42;

#if SPLIT_WINDOWS
    public static void ᴛᴛinit() { }
#endif
}
