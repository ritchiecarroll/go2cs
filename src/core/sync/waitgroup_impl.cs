// waitgroup_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// This file is inspired by Go, whose notice it carries (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE:
// - WaitGroup.Waitꞏtwin: INSPIRED BY src/sync/waitgroup.go, Go 1.26.12, method WaitGroup.Wait. The same loop over the same
//   state word, with a wait that gives its carrier back in place of runtime_SemacquireWaitGroup.

using synctest = go.@internal.synctest_package;
using go.sync;
using GoScheduler = go.golib.GoScheduler;
using GoTask = go.golib.GoTask;
using RuntimeSemaphore = go.golib.RuntimeSemaphore;
using WaitReason = go.golib.WaitReason;

namespace go;

using static sync_package;

partial class sync_package {

// PUBLIC SURFACE: up to 1.26.12.2 the state was not in Go's fields, and reflect.DeepEqual had to ask for it here. Now the fields
// hold it, and the answer is Go's == over them: every field of a WaitGroup is a number or empty, so == and DeepEqual agree.
public partial struct WaitGroup : IGoDeepEquatable {
    bool IGoDeepEquatable.GoDeepEquals(object other) => Equals(other);
}

} partial class syncᴛWaitGroup {

// The M:N twin of Wait, which a twinned program's twin awaits (M:N scheduler, opt-in: GoTwins=true and GO2CS_MN=1; inert
// otherwise). FROZEN SURFACE from .5 (the owner's ruling of 2026-11-27, docs/phase4/FREEZE-mn-surface.md;
// docs/phase4/DESIGN-mn-waitgroup-twin.md): generated code in user assemblies names it, so its signature holds.
//
// It is Wait (waitgroup.cs), line for line, but for two things. The wait itself is RuntimeSemaphore.AcquireParked, so the
// goroutine gives its carrier back. And the scheduler is asked for the park BEFORE the waiter is counted in state: a park
// refused after that would leave a waiter in the count whom no Done finds, and the permit released for it would wake
// the next Wait early (docs/phase4/DESIGN-waitgroup-reuse.md, section 9.4). Wait's lines for the race detector are left
// out: race.Enabled is false here. Off a carrier (the scheduler off, or a thread it did not make) it takes plain Wait.
//
// The front is not async, so the zero-count return allocates nothing.
//
// NOT WEAK: a Wait with a non-zero count always parks, and its caller is exactly the goroutine that must give its carrier
// back, so a call to Wait makes its caller a twin. (In a twin build the generator runs over sync as well, sees this twin,
// and emits none of its own: its report reads `refused has-twin=1`.)
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public static GoTask Waitꞏtwin(this ж<WaitGroup> Ꮡwg) {
    if (!GoScheduler.OnCarrier) {
        Ꮡwg.Wait();
        return default;
    }

    for (;;) {
        var state = Ꮡwg.of(WaitGroup.Ꮡstate).Load();
        var v = (int32)(state >> 32);
        var w = (uint32)(state & 0x7fffffff);

        if (v == 0) {
            if (w == 0 && (state & (uint64)waitGroupBubbleFlag) != 0 && synctest.IsAssociated(Ꮡwg)) {
                if (Ꮡwg.of(WaitGroup.Ꮡstate).CompareAndSwap(state, 0)) {
                    synctest.Disassociate(Ꮡwg);
                }
            }

            return default;
        }

        GoScheduler.RequireParkable();

        if (Ꮡwg.of(WaitGroup.Ꮡstate).CompareAndSwap(state, state + 1)) {
            var synctestDurable = (state & (uint64)waitGroupBubbleFlag) != 0 && synctest.IsInBubble() && synctest.IsAssociated(Ꮡwg);
            return waitParked(Ꮡwg, synctestDurable ? WaitReason.SynctestWaitGroupWait : WaitReason.SyncWaitGroupWait);
        }
    }
}

private static async GoTask waitParked(ж<WaitGroup> Ꮡwg, WaitReason reason) {
    await RuntimeSemaphore.AcquireParked(Ꮡwg.of(WaitGroup.Ꮡsema), reason);

    if (Ꮡwg.of(WaitGroup.Ꮡstate).Load() != 0) {
        throw panic("sync: WaitGroup is reused before previous Wait has returned");
    }
}

} // end syncᴛWaitGroup
