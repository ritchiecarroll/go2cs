// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using race = @internal.race_package;
using synctest = @internal.synctest_package;
using atomic = go.sync.atomic_package;
using @unsafe = unsafe_package;
using @internal;
using System.Runtime.InteropServices;
using go.sync;

partial class sync_package {

// A WaitGroup is a counting semaphore typically used to wait
// for a group of goroutines or tasks to finish.
//
// Typically, a main goroutine will start tasks, each in a new
// goroutine, by calling [WaitGroup.Go] and then wait for all tasks to
// complete by calling [WaitGroup.Wait]. For example:
//
//	var wg sync.WaitGroup
//	wg.Go(task1)
//	wg.Go(task2)
//	wg.Wait()
//
// A WaitGroup may also be used for tracking tasks without using Go to
// start new goroutines by using [WaitGroup.Add] and [WaitGroup.Done].
//
// The previous example can be rewritten using explicitly created
// goroutines along with Add and Done:
//
//	var wg sync.WaitGroup
//	wg.Add(1)
//	go func() {
//		defer wg.Done()
//		task1()
//	}()
//	wg.Add(1)
//	go func() {
//		defer wg.Done()
//		task2()
//	}()
//	wg.Wait()
//
// This pattern is common in code that predates [WaitGroup.Go].
//
// A WaitGroup must not be copied after first use.
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct WaitGroup {
    [FieldOffset(0)] internal readonly noCopy noCopy;
    // Bits (high to low):
    //   bits[0:32]  counter
    //   bits[32]    flag: synctest bubble membership
    //   bits[33:64] wait count
    [FieldOffset(0)] internal atomic.Uint64 state;
    [FieldOffset(8)] internal uint32 sema;
}

// waitGroupBubbleFlag indicates that a WaitGroup is associated with a synctest bubble.
internal static UntypedInt waitGroupBubbleFlag => 0x8000_0000;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string syncWaitGroupAddCalledˢ => ref syncWaitGroupAddCalledˢᵇ;
private static readonly @string syncWaitGroupAddCalledˢᵇ = "sync: WaitGroup.Add called from multiple synctest bubbles"u8;
internal static ref readonly @string syncWaitGroupAddCalledˢ2 => ref syncWaitGroupAddCalledˢ2ᵇ;
private static readonly @string syncWaitGroupAddCalledˢ2ᵇ = "sync: WaitGroup.Add called from inside and outside synctest bubble"u8;

// Add adds delta, which may be negative, to the [WaitGroup] task counter.
// If the counter becomes zero, all goroutines blocked on [WaitGroup.Wait] are released.
// If the counter goes negative, Add panics.
//
// Callers should prefer [WaitGroup.Go].
//
// Note that calls with a positive delta that occur when the counter is zero
// must happen before a Wait. Calls with a negative delta, or calls with a
// positive delta that start when the counter is greater than zero, may happen
// at any time.
// Typically this means the calls to Add should execute before the statement
// creating the goroutine or other event to be waited for.
// If a WaitGroup is reused to wait for several independent sets of events,
// new Add calls must happen after all previous Wait calls have returned.
// See the WaitGroup example.
internal static void Add⁔(/*this*/ ж<WaitGroup> Ꮡwg, nint delta) { GoFrame ᒐ = default; try {
    ref var wg = ref Ꮡwg.DerefOrNull();

    if (race.Enabled) {
        if (delta < 0) {
            // Synchronize decrements with Wait.
            race.ReleaseMerge(@unsafe.Pointer.FromPinnedBox(Ꮡwg));
        }
        race.Disable();
        defer(race.Enable, ref ᒐ);
    }
    var bubbled = false;
    if (synctest.IsInBubble()) {
        // If Add is called from within a bubble, then all Add calls must be made
        // from the same bubble.
        switch (synctest.Associate(Ꮡwg)) {
        case var ᴛ when ᴛ == synctest.Unbubbled: {
            break;
        }
        case var ᴛ when ᴛ == synctest.OtherBubble: {
            // wg is already associated with a different bubble.
            fatal(syncWaitGroupAddCalledˢ);
            break;
        }
        case var ᴛ when ᴛ == synctest.CurrentBubble: {
            bubbled = true;
            var stateΔ2 = wg.state.Or(waitGroupBubbleFlag);
            if (stateΔ2 != 0 && (stateΔ2 & (uint64)waitGroupBubbleFlag) == 0) {
                // Add has been called from outside this bubble.
                fatal(syncWaitGroupAddCalledˢ2);
            }
            break;
        }}
    }
    var state = wg.state.Add((uint64)delta << 32);
    if ((state & (uint64)waitGroupBubbleFlag) != 0 && !bubbled) {
        // Add has been called from within a synctest bubble (and we aren't in one).
        fatal(syncWaitGroupAddCalledˢ2);
    }
    var v = (int32)(state >> 32);
    var w = (uint32)(state & 0x7fffffff);
    if (race.Enabled && delta > 0 && v == (int32)delta) {
        // The first increment must be synchronized with Wait.
        // Need to model this as a read, because there can be
        // several concurrent wg.counter transitions from 0.
        race.Read(@unsafe.Pointer.FromPinnedBox(Ꮡwg.Ꮡsema));
    }
    if (v < 0) {
        throw panic("sync: negative WaitGroup counter");
    }
    if (w != 0 && delta > 0 && v == (int32)delta) {
        throw panic("sync: WaitGroup misuse: Add called concurrently with Wait");
    }
    if (v > 0 || w == 0) {
        return;
    }
    // This goroutine has set counter to 0 when waiters > 0.
    // Now there can't be concurrent mutations of state:
    // - Adds must not happen concurrently with Wait,
    // - Wait does not increment waiters if it sees counter == 0.
    // Still do a cheap sanity check to detect WaitGroup misuse.
    if (wg.state.Load() != state) {
        throw panic("sync: WaitGroup misuse: Add called concurrently with Wait");
    }
    // Reset waiters count to 0.
    wg.state.Store(0);
    if (bubbled) {
        // Adds must not happen concurrently with wait when counter is 0,
        // so we can safely disassociate wg from its current bubble.
        synctest.Disassociate(Ꮡwg);
    }
    for (; w != 0; w--) {
        runtime_Semrelease(Ꮡwg.Ꮡsema, false, 0);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Done decrements the [WaitGroup] task counter by one.
// It is equivalent to Add(-1).
//
// Callers should prefer [WaitGroup.Go].
//
// In the terminology of [the Go memory model], a call to Done
// "synchronizes before" the return of any Wait call that it unblocks.
//
// [the Go memory model]: https://go.dev/ref/mem
internal static void Done⁔(/*this*/ ж<WaitGroup> Ꮡwg) {
    Ꮡwg.Add(-1);
}

// Wait blocks until the [WaitGroup] task counter is zero.
internal static void Wait⁔(/*this*/ ж<WaitGroup> Ꮡwg) {
    ref var wg = ref Ꮡwg.DerefOrNull();

    if (race.Enabled) {
        race.Disable();
    }
    for (;;) {
        var state = wg.state.Load();
        var v = (int32)(state >> 32);
        var w = (uint32)(state & 0x7fffffff);
        if (v == 0) {
            // Counter is 0, no need to wait.
            if (race.Enabled) {
                race.Enable();
                race.Acquire(@unsafe.Pointer.FromPinnedBox(Ꮡwg));
            }
            if (w == 0 && (state & (uint64)waitGroupBubbleFlag) != 0 && synctest.IsAssociated(Ꮡwg)) {
                // Adds must not happen concurrently with wait when counter is 0,
                // so we can disassociate wg from its current bubble.
                if (wg.state.CompareAndSwap(state, 0)) {
                    synctest.Disassociate(Ꮡwg);
                }
            }
            return;
        }
        // Increment waiters count.
        if (wg.state.CompareAndSwap(state, state + 1)) {
            if (race.Enabled && w == 0) {
                // Wait must be synchronized with the first Add.
                // Need to model this is as a write to race with the read in Add.
                // As a consequence, can do the write only for the first waiter,
                // otherwise concurrent Waits will race with each other.
                race.Write(@unsafe.Pointer.FromPinnedBox(Ꮡwg.Ꮡsema));
            }
            var synctestDurable = false;
            if ((state & (uint64)waitGroupBubbleFlag) != 0 && synctest.IsInBubble()) {
                if (race.Enabled) {
                    race.Enable();
                }
                if (synctest.IsAssociated(Ꮡwg)) {
                    // Add was called within the current bubble,
                    // so this Wait is durably blocking.
                    synctestDurable = true;
                }
                if (race.Enabled) {
                    race.Disable();
                }
            }
            runtime_SemacquireWaitGroup(Ꮡwg.Ꮡsema, synctestDurable);
            var isReset = wg.state.Load() != 0;
            if (race.Enabled) {
                race.Enable();
                race.Acquire(@unsafe.Pointer.FromPinnedBox(Ꮡwg));
            }
            if (isReset) {
                throw panic("sync: WaitGroup is reused before previous Wait has returned");
            }
            return;
        }
    }
}

// Go calls f in a new goroutine and adds that task to the [WaitGroup].
// When f returns, the task is removed from the WaitGroup.
//
// The function f must not panic.
//
// If the WaitGroup is empty, Go must happen before a [WaitGroup.Wait].
// Typically, this simply means Go is called to start tasks before Wait is called.
// If the WaitGroup is not empty, Go may happen at any time.
// This means a goroutine started by Go may itself call Go.
// If a WaitGroup is reused to wait for several independent sets of tasks,
// new Go calls must happen after all previous Wait calls have returned.
//
// In the terminology of [the Go memory model], the return from f
// "synchronizes before" the return of any Wait call that it unblocks.
//
// [the Go memory model]: https://go.dev/ref/mem
internal static partial void Go⁔(/*this*/ ж<WaitGroup> Ꮡwg, Action f) {
    Ꮡwg.Add(1);
    goǃ([GoFunc("(*WaitGroup).Go.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("(*WaitGroup).Go.func1.1")] () => {
            var x = recover(); if (x != nil) {
                // f panicked, which will be fatal because
                // this is a new goroutine.
                //
                // Calling Done will unblock Wait in the main goroutine,
                // allowing it to race with the fatal panic and
                // possibly even exit the process (os.Exit(0))
                // before the panic completes.
                //
                // This is almost certainly undesirable,
                // so instead avoid calling Done and simply panic.
                throw panic(x);
            }

            // f completed normally, or abruptly using goexit.
            // Either way, decrement the semaphore.
            Ꮡwg.Done();
        }, ref ᒐ);
        f();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

} // end sync_package
