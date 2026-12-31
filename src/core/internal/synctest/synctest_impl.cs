// synctest_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// Hand-written bodies for internal/synctest's five //go:linkname pulls -- Run, Wait, acquire, release
// and inBubble. In Go the runtime pushes them from runtime/synctest.go (synctestRun, synctestWait,
// synctest_acquire, synctest_release, synctest_inBubble); go2cs emits them as bodyless `partial`
// methods, and without a body here the PartialStubGenerator fills each with a throwing stub, so every
// synctest.Run in net/http's suite and in this package's own was an infrastructure error.
//
// The bubble itself is go.golib.SyncTestBubble (Go's synctestGroup): membership, the park/READY
// accounting, bubbled channels and fake time all live in golib and in time's hand-owned companion
// (S1a-S3 of docs/phase4/DESIGN-gopark-goready-synctest.md). This file is S4: it only forwards. golib is
// the only home the bubble can have -- this package may reference nothing but golib and unsafe (the
// no-cycle rule internal/sync keeps), and the channels, the sync primitives and time all have to reach
// the same object.
//
// Go's `any` for a bubble is the golib object itself, as Go's is the *synctestGroup: release and
// inBubble cast it back where Go writes `sg.(*synctestGroup)`. Only Acquire's own result ever reaches
// them (through internal/synctest.Bubble), so the failing assertion is not a path either side takes.

// Aliased rather than imported wholesale, as sync's companions do: this file needs exactly two golib
// types.
using SyncTestAssociations = go.golib.SyncTestAssociations;
using SyncTestBubble = go.golib.SyncTestBubble;
using @unsafe = go.unsafe_package;

// Hand-owned (no synctest_impl.go exists, so a reconvert never regenerates it); marked for consistency
// with the other hand-owned linkname companions.
[module: go.GoManualConversion]

namespace go.@internal;

partial class synctest_package
{
    // synctestRun: the asynctimerchan refusal, the nested-Run panic, the bubble's timer loop and the
    // deadlock panic are all Go's, in SyncTestBubble.Run.
    public static partial void Run(Action f) => SyncTestBubble.Run(f);

    // synctestWait: "goroutine is not in a bubble" and "wait already in progress" included.
    public static partial void Wait() => SyncTestBubble.Wait();

    // synctest_acquire: the caller's bubble with one more active count, or nil outside a bubble.
    internal static partial any acquire() => SyncTestBubble.Acquire();

    // synctest_release: sg.(*synctestGroup).decActive().
    internal static partial void release(any _) => ((SyncTestBubble)_).Release();

    // synctest_inBubble: gp.syncGroup = sg.(*synctestGroup) for the duration of f.
    internal static partial void inBubble(any _Δp0, Action _Δp1) => SyncTestBubble.InBubble((SyncTestBubble)_Δp0, _Δp1);

    // Go 1.26 pushes four more from runtime/synctest.go. IsInBubble is `getg().bubble != nil`, which
    // is golib's membership test.
    public static partial bool IsInBubble() => SyncTestBubble.Current is not null;

    // synctest_associate, synctest_disassociate and synctest_isAssociated keep a bubble's number on the
    // HEAP OBJECT p points into. golib's SyncTestAssociations keeps it in a table that is weak in that
    // object. The unsafe.Pointer names the pointer it was made from (Referent): the pushes are reached only
    // through Associate, Disassociate and IsAssociated, which make it from a *T. As in Go, the caller is in
    // a bubble.
    internal static partial nint associate(@unsafe.Pointer p) =>
        SyncTestAssociations.Associate(p.Referent as INilPointer, SyncTestBubble.Current!);

    internal static partial void disassociate(@unsafe.Pointer b) =>
        SyncTestAssociations.Disassociate(b.Referent as INilPointer);

    internal static partial bool isAssociated(@unsafe.Pointer p) =>
        SyncTestAssociations.IsAssociated(p.Referent as INilPointer, SyncTestBubble.Current!);
}
