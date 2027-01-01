// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using syscall = syscall_package;

partial class main_package {

internal static ж<syscall.Proc> beepFunc = syscall.MustLoadDLL("user32.dll").MustFindProc("MessageBeep");

internal static void beep() {
    beepFunc.Call(0xffffffffU);
}

} // end main_package
