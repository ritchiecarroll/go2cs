// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - WaitGroup.Add, WaitGroup.Done, WaitGroup.Wait, WaitGroup.Go: INSPIRED BY src/sync/waitgroup.go, Go 1.26.11,
//   methods WaitGroup.Add, WaitGroup.Done, WaitGroup.Wait, WaitGroup.Go. The same counter contract and panics over a
//   managed wait.
// - the counter helpers, and WaitGroup.Waitꞏtwin (the M:N twin of Wait): original go2cs code.

// go2cs NATIVE IMPLEMENTATION (hand-owned; replaces the converted waitgroup.go output). Go's WaitGroup
// packs a counter and a waiter count into one atomic uint64 and parks waiters on the runtime sleeping
// semaphore — the same primitive that cannot be faithfully emulated (see mutex.cs / runtime_impl.cs).
// Reimplemented natively: a counter and a waiter list guarded by one lock. Wait sleeps on that lock
// until the Add that drives the counter to zero ends its generation, which releases every waiter.
using System.Collections.Generic;
using System.Threading;
// Aliased rather than imported wholesale: this file needs a handful of golib types, and a blanket
// `using go.golib` would also pull that namespace's extension methods into a hand-owned file sitting
// beside converted code.
using GoParkSlot = go.golib.GoParkSlot;
using GoScheduler = go.golib.GoScheduler;
using GoTask = go.golib.GoTask;
using Goroutine = go.golib.Goroutine;
using SyncTestBubble = go.golib.SyncTestBubble;
using WaitReason = go.golib.WaitReason;

// Hand-owned native replacement of the converted waitgroup.go output — the marker makes a -stdlib
// reconvert skip regenerating this file (see containsManualConversionMarker).
[module: go.GoManualConversion]

// The Go lines of this file's `go` statements, so a goroutine it starts names its creator's Go
// position in a traceback's "created by" line. Hand-kept: the converter emits no record for a
// hand-owned file. One table entry per statement, each followed by a zero entry, so every other
// line of the file still reports its own C# position. repoguard's TestHandOwnedGoStatementsMapToGo
// checks it.
[assembly: go.GoPositionMap("sync/waitgroup.go", "waitgroup.cs", "AMQC3AMAANsD")]

namespace go;

using static sync_package;

partial class sync_package {

// A WaitGroup waits for a collection of goroutines to finish.
// A WaitGroup must not be copied after first use.
[GoType] public partial struct WaitGroup {
    // Lazily-created shared state; a WaitGroup is always used through a pointer (ж<WaitGroup>).
    internal WaitGroupState? st;
}

// WaitGroupState is the native backing for a WaitGroup: a counter, a waiter list and a generation
// number, all guarded by Gate. A zero counter lets Wait return at once.
//
// Parked lists the goroutines blocked in Wait for the current count to drain -- Go's semaphore
// queue for wg.sema: WHOM the Add that reaches zero wakes. That Add readies each of them (golib's
// Goroutine.Ready, on the waker's side), so no waiter reads parked until its own thread resumes. Each
// entry pairs the goroutine with the GoParkSlot a twin waiter awaits (Waitꞏtwin), or null for a plain
// waiter, which sleeps on Gate.
//
// Generation counts the zero-reaching Adds that released a plain waiter. A plain waiter records it
// under the hold of Gate in which it registers and sleeps in Monitor.Wait(Gate) until it has moved; the
// Add advances it and pulses Gate. It only counts up and is tested under the lock that writes it, so an
// Add from zero back up cannot put a released waiter back to sleep. (Until the reuse seat the plain
// waiters shared one event, set at zero and reset at any other count: an Add from zero reset it under
// a waiter that was signalled and had not looked yet, and that waiter slept through its own
// generation. docs/phase4/DESIGN-waitgroup-reuse.md.)
//
// Bubble and Bubbled are Go 1.26's synctest association (waitgroup.go:86-105): Bubble is the
// _KindSpecialBubble record runtime/synctest.go keeps on the WaitGroup's heap object, and Bubbled is
// waitGroupBubbleFlag in wg.state. They live here, on the WaitGroup's own state, because this state is
// the one identity every pointer to the WaitGroup reaches -- what Go's special is keyed on. (The
// internal/synctest pulls cannot keep it: a pointer there is a box, and two pointers to one field are
// two boxes; see synctest_impl.cs.) Guarded by Gate.
//
// Go answers Unbubbled for a WaitGroup that is not in a heap span, such as a package-level variable
// (runtime/synctest.go:383-386, "This is probably a package var"): no association, no flag, and a Wait
// that is never durable. A converted global's box is a StaticBox (the converter's package-level
// declaration), so wgBubbleOf answers the same; a field of a global reads through its view's source.
internal sealed class WaitGroupState {
    internal int Counter;
    internal long Generation;
    internal readonly object Gate = new();
    internal readonly List<(Goroutine? Goroutine, GoParkSlot? Slot)> Parked = new();
    internal SyncTestBubble? Bubble;
    internal bool Bubbled;
}

internal static WaitGroupState wgStateOf(ж<WaitGroup> Ꮡwg) {
    ref var wg = ref Ꮡwg.Value;

    WaitGroupState? s = Volatile.Read(ref wg.st);

    if (s is not null) {
        return s;
    }

    var created = new WaitGroupState();
    return Interlocked.CompareExchange(ref wg.st, created, null) ?? created;
}

// wgBubbleOf is the calling goroutine's bubble as synctest.Associate and synctest.IsAssociated see it for
// this WaitGroup: none for a package-level WaitGroup, which Go leaves Unbubbled, so Add records no
// association and sets no flag, and Wait is never durable -- exactly the path of a caller outside every
// bubble (waitgroup.go: `case synctest.Unbubbled:` does nothing).
internal static SyncTestBubble? wgBubbleOf(ж<WaitGroup> Ꮡwg) =>
    PackageLevelStorage.Holds(Ꮡwg) ? null : SyncTestBubble.Current;

} partial class syncᴛWaitGroup {

// Add adds delta, which may be negative, to the WaitGroup counter.
// If the counter becomes zero, all goroutines blocked on Wait are released.
// If the counter goes negative, Add panics.
//
// Go's two bubble fatals are raised after Gate is released: the process exits on them either way, and
// not under a lock another goroutine's exit path could want.
public static void Add(this ж<WaitGroup> Ꮡwg, nint delta) {
    WaitGroupState s = wgStateOf(Ꮡwg);
    string? fault;

    lock (s.Gate) {
        fault = wgAddBubble(wgBubbleOf(Ꮡwg), ref s.Bubble, ref s.Bubbled, s.Counter != 0 || s.Parked.Count != 0, out bool bubbled);

        if (fault is null) {
            int c = s.Counter + ((int)delta);
            s.Counter = c;

            if (c < 0) {
                throw panic("sync: negative WaitGroup counter");
            }

            if (c == 0) {
                if (s.Parked.Count != 0) {
                    // Go resets wg.state to 0 here, the bubble flag with it, and a bubbled Add
                    // disassociates: no Add may run concurrently with Wait at zero.
                    s.Bubbled = false;

                    if (bubbled) {
                        s.Bubble = null;
                    }
                }

                // Go's Add at zero: semrelease for every waiter, each readied (goready) before it is
                // signalled -- here, readied, then a twin waiter's slot woken (the channel waiter's order).
                // The plain waiters sleep on Gate: their generation ends here, and one pulse releases them
                // all. A count that drains with no plain waiter moves nothing and pulses nobody.
                bool plain = false;

                foreach ((Goroutine? parked, GoParkSlot? slot) in s.Parked) {
                    Goroutine.Ready(parked);

                    if (slot is null) {
                        plain = true;
                    } else {
                        slot.Wake();
                    }
                }

                s.Parked.Clear();

                if (plain) {
                    s.Generation++;
                    Monitor.PulseAll(s.Gate);
                }
            }
        }
    }

    if (fault is not null) {
        fatal(fault);
    }
}

} partial class sync_package {

// wgAddBubble is the bubble half of Go 1.26's Add (waitgroup.go:86-108), over the association it
// updates in place: caller is the calling goroutine's bubble, and busy is Go's `state != 0` with the
// flag bit set aside (a non-zero counter or a parked waiter). It returns Go's fatal text, or null, and
// bubbled is Go's local of that name. Kept apart from the WaitGroup so a test can reach both fatal
// arms without the process exit they end in.
internal static string? wgAddBubble(SyncTestBubble? caller, ref SyncTestBubble? bubble, ref bool flag, bool busy, out bool bubbled) {
    bubbled = false;

    if (caller is not null) {
        // synctest.Associate(wg): the first association records the caller's bubble; after that the
        // record answers CurrentBubble or OtherBubble.
        bubble ??= caller;

        if (!ReferenceEquals(bubble, caller)) {
            return "sync: WaitGroup.Add called from multiple synctest bubbles";
        }

        bubbled = true;
        bool wasFlagged = flag;
        flag = true;

        if (busy && !wasFlagged) {
            // Add has been called from outside this bubble.
            return "sync: WaitGroup.Add called from inside and outside synctest bubble";
        }
    }

    if (flag && !bubbled) {
        // Add has been called from within a synctest bubble (and we aren't in one).
        return "sync: WaitGroup.Add called from inside and outside synctest bubble";
    }

    return null;
}

} partial class syncᴛWaitGroup {

// Done decrements the WaitGroup counter by one.
public static void Done(this ж<WaitGroup> Ꮡwg) => Ꮡwg.Add(-1);

// Wait blocks until the WaitGroup counter is zero.
//
// `sync.WaitGroup.Wait`, Go 1.24's own reason: WaitGroup.Wait calls runtime_SemacquireWaitGroup, which
// is sema.go's sync_runtime_SemacquireWaitGroup, which parks with waitReasonSyncWaitGroupWait -- so
// that is what a Go 1.24 traceback prints for a blocked Wait. (At Go 1.23 it called
// runtime_Semacquire and printed `semacquire`; this file said so until the corpus moved to 1.24, and
// the GoroutineWaitState behavioral guard read the stale word against go1.24.13.)
//
// Go 1.25 made the wait durable inside a bubble: when Add was called from the waiter's own bubble (the
// flag is set and the WaitGroup is associated with the caller's bubble), Wait passes synctestDurable
// and sema.go parks with waitReasonSynctestWaitGroupWait, the reason SyncTestBubble.IsIdle counts as
// durably blocked. Any other wait parks with the plain reason.
//
// A zero counter returns at once without parking, as Go's does (`if v == 0 { return }`); since Go 1.25
// a zero-count Wait with no waiter left also disassociates a WaitGroup bubbled to the caller's bubble,
// so it can be reused from another. Otherwise the goroutine registers itself and parks in Go's commit
// order -- under Gate, the lock that publishes it to Add, which Monitor.Wait releases as it sleeps -- so
// the Add that reaches zero can only ever find it parked.
//
// Released, the waiter does what Go's does after its semaphore returns (waitgroup.go:207-213): it reads
// the state, and a state that is not zero is a WaitGroup reused before this Wait returned, which panics.
// Go's state word is the counter, the waiter count and the bubble flag; the read here is of the same
// three, under the hold of Gate the wake returns with. The Add that released this waiter left all three
// zero, so only a later Add or Wait makes the read non-zero. A waiter that reads before that Add returns
// normally, in Go and here: the misuse is a race, and both outcomes are Go's.
//
// Gate is released before the park scope ends: leaving a plain park on the M:N scheduler re-takes a P,
// which can block, and the goroutines that hold the Ps may want Gate.
//
// The waiter SPINS before it sleeps, outside Gate, for as long as ManualResetEventSlim spins before its
// own wait: the event the plain waiters shared until the reuse seat did that, and a Done that follows
// the registration closely ends most waits inside the spin. Measured without it (the reuse note,
// section 8): 9 times the cost per generation for one waiter and 7 times for 64, the price of a thread
// that sleeps and wakes and then queues for Gate. The spin's read of Generation is a hint. The test that
// decides is the one under Gate, before every Monitor.Wait, so a pulse cannot be missed.
public static void Wait(this ж<WaitGroup> Ꮡwg) {
    WaitGroupState s = wgStateOf(Ꮡwg);
    bool locked = false;
    bool reused;

    try {
        Monitor.Enter(s.Gate, ref locked);

        // synctest.IsAssociated(wg): associated with the caller's bubble, so never outside one, and never
        // for a package-level WaitGroup.
        SyncTestBubble? caller = wgBubbleOf(Ꮡwg);
        bool associated = caller is not null && ReferenceEquals(s.Bubble, caller);

        if (s.Counter == 0) {
            if (s.Parked.Count == 0 && s.Bubbled && associated) {
                s.Bubbled = false;
                s.Bubble = null;
            }

            return;
        }

        bool synctestDurable = s.Bubbled && associated;
        s.Parked.Add((Goroutine.Current, null));
        long generation = s.Generation;

        using (Goroutine.Park(synctestDurable ? WaitReason.SynctestWaitGroupWait : WaitReason.SyncWaitGroupWait)) {
            Monitor.Exit(s.Gate);
            locked = false;

            int spins = Environment.ProcessorCount == 1 ? 1 : 35;       // ManualResetEventSlim's own defaults
            SpinWait spinner = default;

            while (spinner.Count < spins && Volatile.Read(ref s.Generation) == generation) {
                spinner.SpinOnce(sleep1Threshold: -1);
            }

            Monitor.Enter(s.Gate, ref locked);

            while (s.Generation == generation) {
                Monitor.Wait(s.Gate);
            }

            reused = s.Counter != 0 || s.Parked.Count != 0 || s.Bubbled;
            Monitor.Exit(s.Gate);
            locked = false;
        }
    }
    finally {
        if (locked) {
            Monitor.Exit(s.Gate);
        }
    }

    if (reused) {
        throw panic("sync: WaitGroup is reused before previous Wait has returned");
    }
}

// Go calls f in a new goroutine and adds that task to the WaitGroup.
// When f returns, the task is removed from the WaitGroup.
//
// The function f must not panic.
//
// Go 1.26's body: a panicking f does not call Done -- Done would release Wait to race the fatal panic,
// possibly to os.Exit(0) first -- so the panic propagates and ends the process as any unrecovered
// goroutine panic does. An f that ends in runtime.Goexit still calls Done, as Go's deferred Done runs
// on Goexit; the Goexit then goes on to end the goroutine.
public static void Go(this ж<WaitGroup> Ꮡwg, Action f) {
    Ꮡwg.Add(1);

    goǃ(() => {
        try {
            f();
        }
        catch (GoexitException) {
            Ꮡwg.Done();
            throw;
        }

        Ꮡwg.Done();
    });
}

// The M:N twin of Wait, which a twinned program's twin awaits (M:N scheduler, opt-in: GoTwins=true and GO2CS_MN=1;
// inert otherwise). FROZEN SURFACE from .5 (the owner's ruling of 2026-11-27, docs/phase4/FREEZE-mn-surface.md;
// docs/phase4/DESIGN-mn-waitgroup-twin.md): generated code in user assemblies names it, so its signature holds.
//
// A Wait with a non-zero count PARKS here instead of blocking its carrier on Gate. The protocol is Wait's, under the same
// Gate: the zero-count return with Go 1.25's disassociation, then the goroutine registers itself, now with a GoParkSlot,
// and parks with Wait's reason (the synctest-durable one included, so a bubble counts a twin waiter as it counts a plain
// one). The Add that reaches zero readies it and wakes the slot; a wake that lands before the await commits is kept by
// the slot. Off a carrier (the scheduler off, or a thread it did not make) it takes plain Wait. Plain Wait charges no
// block profile, so no profiling branch is needed (unlike Lockꞏtwin).
//
// The front is not async, so the zero-count return allocates nothing; the await runs outside Gate.
//
// NOT WEAK: a Wait with a non-zero count always parks, and its caller is exactly the goroutine that must give its carrier
// back, so a call to Wait makes its caller a twin. Wait is hand-written, so its twin is too. (In a twin build the generator
// runs over sync as well, sees this twin, and emits none of its own: its report reads `refused has-twin=1`.)
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public static GoTask Waitꞏtwin(this ж<WaitGroup> Ꮡwg) {
    if (!GoScheduler.OnCarrier) {
        Ꮡwg.Wait();
        return default;
    }

    WaitGroupState s = wgStateOf(Ꮡwg);
    GoParkSlot slot;
    Goroutine.ParkScope scope;

    lock (s.Gate) {
        SyncTestBubble? caller = wgBubbleOf(Ꮡwg);
        bool associated = caller is not null && ReferenceEquals(s.Bubble, caller);

        if (s.Counter == 0) {
            if (s.Parked.Count == 0 && s.Bubbled && associated) {
                s.Bubbled = false;
                s.Bubble = null;
            }

            return default;
        }

        bool synctestDurable = s.Bubbled && associated;
        scope = Goroutine.ParkTwin(synctestDurable ? WaitReason.SynctestWaitGroupWait : WaitReason.SyncWaitGroupWait);
        slot = new GoParkSlot();
        s.Parked.Add((Goroutine.Current, slot));
    }

    return waitParkedAsync(s, slot, scope);
}

// The await is the park, and the scheduler can REFUSE it: GoScheduler.ParkPending throws when the step has already
// recorded a park (and when the goroutine is off its carrier, which the front rules out). A refused park wakes
// nobody, so waitRefused undoes the registration before the refusal reaches the caller.
//
// The shape is forced by the compiler. When an await throws out of the awaiter's OnCompleted, the state machine has
// already marked itself suspended, and it runs NO finally of the method from then on: not one around the await, and
// not one inside a catch, which includes the exit of a `lock`. A catch does run. So the scope ends in the catch and
// after the await, never in a finally, and the catch calls a method that is not async for the work under Gate.
// Measured: with `finally { scope.Dispose(); }` the scope stayed open, and with `lock (s.Gate)` written in the catch
// Gate stayed held. WaitGroupTwinTests' refused-park row holds both.
//
// Woken, the twin does what Wait does and what Go does: it reads the state, and panics on a state that is not zero
// (Wait's comment). The slot kept the twin from the sleep a plain waiter fell into, and until the reuse seat the twin
// returned from a reused WaitGroup as if nothing were wrong. The read takes Gate in waitReused, a method that is not
// async, so the question of what a lock does in this state machine does not arise.
private static async GoTask waitParkedAsync(WaitGroupState s, GoParkSlot slot, Goroutine.ParkScope scope) {
    try {
        await slot;
    }
    catch {
        waitRefused(s, slot, scope);
        throw;
    }

    scope.Dispose();

    if (waitReused(s)) {
        throw panic("sync: WaitGroup is reused before previous Wait has returned");
    }
}

// Go's `wg.state.Load() != 0` for a woken twin waiter: the counter, the waiter count and the bubble flag, under one hold
// of Gate. NOT async: see waitParkedAsync.
private static bool waitReused(WaitGroupState s) {
    lock (s.Gate) {
        return s.Counter != 0 || s.Parked.Count != 0 || s.Bubbled;
    }
}

// The waiter whose park was refused takes its entry off Parked and ends its park scope. An entry left behind makes
// the next Add that reaches zero ready a goroutine that does not wait here, and Goroutine.Ready panics on that before
// the Add clears the list and ends the generation: every other waiter stays blocked. If that Add already ran, it woke
// the slot and cleared the list, and the loop finds nothing. NOT async: see waitParkedAsync.
private static void waitRefused(WaitGroupState s, GoParkSlot slot, Goroutine.ParkScope scope) {
    lock (s.Gate) {
        for (int i = 0; i < s.Parked.Count; i++) {
            if (ReferenceEquals(s.Parked[i].Slot, slot)) {
                s.Parked.RemoveAt(i);
                break;
            }
        }
    }

    scope.Dispose();
}

} partial class sync_package {

public partial struct WaitGroup : IGoDeepEquatable {
    // reflect.DeepEqual compares Go's one word of state: the count, the number of waiters and the bubble flag.
    bool IGoDeepEquatable.GoDeepEquals(object other) => other is WaitGroup wg && stateOf(st) == stateOf(wg.st);

    private static (int count, int waiters, bool bubbled) stateOf(WaitGroupState? s) {
        if (s is null) {
            return default;
        }

        lock (s.Gate) {
            return (s.Counter, s.Parked.Count, s.Bubbled);
        }
    }
}

} // end sync_package
