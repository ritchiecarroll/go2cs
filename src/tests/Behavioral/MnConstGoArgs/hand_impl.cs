// hand_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// The hand-written half of MnConstGoArgs (see main.go). This file has no .go counterpart, so a transpile never
// regenerates it. Under GO2CS_MN=1 it reports whether the calling goroutine runs on the scheduler; in default mode
// nothing does, and it reports true, as main.go does under Go.
namespace go;

partial class main_package {

[System.Runtime.CompilerServices.ModuleInitializer]
internal static void ConstGoArgsInit() {
    onScheduler = () => !go.golib.GoScheduler.Enabled || go.golib.GoScheduler.OnCarrier;
}

} // end main_package
