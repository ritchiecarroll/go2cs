// GoFrame.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// The per-call defer list of a converted Go function — a Go stack frame's deferred-call
/// records, and nothing else.
/// </summary>
/// <remarks>
/// <para>
/// A Go function that defers or recovers is emitted with its body INLINE inside
/// <c>try</c>/<c>catch</c>/<c>finally</c> and one of these declared beside it:
/// </para>
/// <code>
/// //  Go:   func f() { defer g(); … }
/// GoFrame ᒐ = default;
/// try
/// {
///     defer(g, ref ᒐ);
///     …
/// }
/// catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
/// finally { ᒐ.Run(); }
/// </code>
/// <para>
/// That replaces the <c>func&lt;T&gt;((defer, recover) =&gt; …)</c> execution context, which
/// modelled the same three things — a catch, a finally, and a defer list — as an OBJECT that owned
/// the body. Owning the body forced the body to be a delegate, which forced a display class for
/// everything it touched, which forced the <c>GoFunc&lt;TRef1…TRef16&gt;</c> ladder for everything
/// a delegate cannot capture. None of that is needed: <c>try</c>/<c>catch</c>/<c>finally</c> are
/// STATEMENTS, and <c>recover()</c> reads a static thread-local slot rather than a handle on the
/// frame — so a deferred closure never needs to reach the frame, and only the defer LIST is
/// genuinely per-call. A plain struct holds it in the caller's own stack frame and allocates nothing. It is
/// not a <c>ref struct</c>, so an M:N twin can hold it across an await; go2cs-gen's GO2CS0016 refuses every copy.
/// </para>
/// <para>
/// Design: <c>docs/Phase4/DESIGN-closure-emission.md</c> §4.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public partial struct GoFrame // not a ref struct; GO2CS0016 (GoFrameRuleGenerator) refuses a copy, a store or a capture
{
    // Inline slots for the common defer arities; m_overflow is the correctness tail past them.
    // FOUR comes from a census of the Go standard library, not from a guess: of its 1,454 deferring
    // scopes (defer statements counted per function or literal, the way Go scopes them), 85.7%
    // register one, 96.3% two or fewer, and 99.2% four or fewer — one scope reaches sixteen. So the
    // overflow list exists for correctness and is allocated by a vanishing fraction of frames.
    // A defer inside a LOOP registers once per iteration and is what actually reaches it, which is
    // also why the count cannot be a purely syntactic property (see docs/Phase4/DESIGN-closure-emission.md §4.2).
    // What a nil deferred func does when it is called: Go's nil-dereference runtime error (panicmem).
    private static readonly Action s_nilDeferredCall = static () => throw RuntimeErrorPanic.NilPointerDereference();

    // A slot holds an Action, or a DeferredCall where the frame must know more than how to run it: a call with arguments, one
    // with a result to discard, one whose function calls recover.
    private object? m_d0, m_d1, m_d2, m_d3;
    private List<object>? m_overflow;
    private int m_count;
    private System.Runtime.ExceptionServices.ExceptionDispatchInfo? m_foreignRethrow;

    /// <summary>
    /// Gets the number of deferred calls registered in this frame and not yet run.
    /// </summary>
    public readonly int Count => m_count;

    /// <summary>
    /// Registers a deferred call, i.e. Go's <c>defer</c> statement.
    /// </summary>
    /// <param name="deferred">Deferred call to register; a null (Go's nil func) is registered too, and
    /// raises the nil-dereference runtime error when it is called at function exit.</param>
    /// <remarks>
    /// Go evaluates a deferred call's ARGUMENTS at the <c>defer</c> statement and runs the call on
    /// function exit, so the emission captures the arguments here — see the <c>defer</c> arity
    /// ladder in <c>builtin.DeferRegistrations.cs</c>, which is what closes over them.
    /// <para>
    /// Go's spec: a deferred function value that is nil panics when the function is INVOKED, not when
    /// the defer statement runs. A null registration used to be IGNORED, so `var f func(); defer f()`
    /// returned normally (runtime's TestCallersDeferNilFuncPanic and its loop form). The argument-taking
    /// rungs already wrap the call in a closure and fault correctly; the zero-argument rung hands the
    /// delegate straight here.
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public void Push(Action? deferred) => PushSlot(deferred ?? s_nilDeferredCall);

    // Registers a deferred call, marked where the function it calls may call recover (TakeDeferredCall). A nil func has no
    // function to mark, and faults when it is called.
    internal void Push(Action? deferred, bool recovers) => PushSlot(deferred is null ? s_nilDeferredCall : recovers ? new RecoveringCall(deferred) : deferred);

    internal void Push(DeferredCall deferred, bool recovers) => PushSlot(recovers ? new RecoveringCall(deferred) : deferred);

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private void PushSlot(object deferred)
    {
        switch (m_count)
        {
            case 0:
                m_d0 = deferred;
                break;
            case 1:
                m_d1 = deferred;
                break;
            case 2:
                m_d2 = deferred;
                break;
            case 3:
                m_d3 = deferred;
                break;
            default:
                (m_overflow ??= new List<object>()).Add(deferred);
                break;
        }

        m_count++;
    }

    /// <summary>
    /// Runs this frame's deferred calls, last registered first, then re-raises an unrecovered panic.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Called from the emitted <c>finally</c>, so it runs on EVERY exit path — normal return,
    /// panic, <c>runtime.Goexit</c>, or a mapped runtime fault — which is Go's whole guarantee for
    /// <c>defer</c>. It runs AFTER the panic has been parked by <see cref="Capture"/>, which is
    /// what lets a deferred call recover the panic raised by the body it was registered in.
    /// </para>
    /// <para>
    /// This is <c>GoFunc.HandleFinally</c>'s logic — the <c>HandledPanic</c> save/restore, the
    /// re-panic <c>InheritThrowSite</c> rule, and the final re-throw of an unrecovered panic — with
    /// TWO corrections. First: a panic raised BY a deferred call now becomes the frame's in-flight
    /// panic and the sequence CONTINUES, instead of aborting it. See the catch below. Second: the
    /// re-throw is the OWNING frame's, claimed from <see cref="Capture"/>, rather than a read of the
    /// thread's captured-panic slot — a frame called from another frame's deferred sequence must not
    /// re-raise a panic it never caught. See the claim below.
    /// </para>
    /// </remarks>
    // NoInlining is a CONTRACT here, not a heuristic: runtime's captureCallers pairs each Run frame it
    // walks with this thread's panic-sequence entries (see GoThreadState.SequenceDepth), so an inlined Run would leave
    // no frame to pair and shift every splice by one sequence.
    //
    // DebuggerNonUserCode, not DebuggerStepThrough: this frame CALLS the user's deferred functions, so
    // under Just My Code a step into the function's exit lands in the deferred call rather than here. It
    // changes only the debugger's view; StackTrace (and so captureCallers' pairing) still sees the frame.
    [MethodImpl(MethodImplOptions.NoInlining)]
    [System.Diagnostics.DebuggerNonUserCode]
    public void Run()
    {
        // The panic THIS frame is responsible for continuing, if any: the one its own catch just
        // captured. Claiming it here — rather than reading the thread's captured-panic slot at the
        // tail — is what keeps the re-raise frame-owned. A frame that caught nothing claims null and
        // must leave an in-flight panic exactly where it is, because it is being CALLED from some
        // other frame's deferred sequence and that frame's Run is the one that continues the panic.
        //
        // Reading the slot instead made every such callee re-raise the caller's panic from its own
        // finally, aborting the rest of the deferred cleanup at an arbitrary point: database/sql's
        // Conn.Raw panic path left the connection open because withLock — three calls below the
        // deferred release, panicking nothing itself — threw the parked panic on the way out and
        // Conn.close never reached `c.dc = nil`.
        // This thread's panic and defer state, fetched ONCE: every slot below is a field of it (the
        // defer-cost cut; see GoThreadState).
        GoThreadState state = GoThreadState.Current;
        PanicException? owned = GoFuncRoot.ClaimPanic(state);
        GoexitException? exiting = null;

        // A Goexit the MAIN goroutine raised, which this frame's own catch took (Capture). Claimed here, as the
        // panic is: a frame called from another frame's deferred sequence claims nothing and leaves it alone.
        bool mainGoexit = state.MainGoexitCaught;

        if (mainGoexit)
            state.MainGoexitCaught = false;

        // This activation's number, once it has one: a panic it raises again carries it (PanicException.ReRaisedBy).
        long activation = 0;

        // A function that registered no deferred call on this path still caught the panic, and passes it on.
        if (m_count == 0 && owned is not null)
            OwnSite(owned, activation = ++t_lastActivation);

        if (m_count > 0)
        {
            // The panic this deferred sequence is handling, if any. It stays observable through
            // InFlightPanic for the whole sequence — recover() clears the captured panic, but Go's
            // traceback keeps showing the panicking frames until the panic completes. Strictly
            // save/restore scoped, so it cannot outlive the sequence.
            PanicException? handling = owned;
            PanicException? outer = state.HandledPanic;

            state.HandledPanic = handling ?? outer;

            // What a recover() in THIS sequence's deferred calls may stop: the panic being handled,
            // or nothing for a normal-return sequence — NOT the outer sequence's panic, even when this
            // frame is itself a deferred call that panic is running (Go's direct-call rule; runtime's
            // TestRecoverMatching). Written only when it changes, and restored on exit below.
            PanicException? outerRecoverable = state.RecoverablePanic;

            if (!ReferenceEquals(outerRecoverable, handling))
                state.RecoverablePanic = handling;

            // This sequence's slot for runtime's captureCallers. EVERY deferring Run takes one, since a
            // normal-return Run can sit between a Callers and a panicking one ([P2-1]), but a normal
            // return pays only this depth: the entry itself (the panic and the activation) is written
            // once a panic is running in, or raised into, the sequence. An unwritten slot reads as a
            // normal-return entry (SequenceFromTop).
            int sequence = state.SequenceDepth++;
            bool recorded = handling is not null;

            if (recorded)
                SetSequence(state, sequence, handling);

            if (owned is not null)
                OwnSite(owned, activation = state.Sequences![sequence].Activation);

            // The delegate the loop last invoked: the one accepted re-raise is recognised by its OWN method
            // (ReRaisedByTheDeferredDelegate), never by frames missing from a trace.
            object? deferred = null;

            // Whether a recovery completed in this sequence. Go then runs the frame's remaining deferred calls
            // from runtime.deferreturn, so a nil deferred func faulting after it shows deferreturn beneath
            // sigpanic, which is not modelled (COORD's second verification, item 3).
            bool recoveryCompleted = false;

            try
            {
                while (m_count > 0)
                {
                    try
                    {
                        // THE NORMAL-RETURN LOOP, at base's per-call cost: no delegate kept live into the
                        // catch and no recovery check. The slot is cleared only AFTER the call returns, so
                        // when the call panics, the catch below re-reads the raising delegate from its slot.
                        // A panic makes `handling` non-null for good, so every later call takes the loop below.
                        if (handling is null)
                        {
                            int top = --m_count;

                            // Written here and below rather than in a helper, which would put a frame between
                            // Run and the call where the JIT does not inline it.
                            object slot = Slot(top);

                            if (slot is Action plain)
                                plain();
                            else
                                Unsafe.As<DeferredCall>(slot).Invoke();

                            ClearSlot(top);
                            continue;
                        }

                        deferred = Pop();
                        handling.DeferredCall = deferred;

                        if (deferred is Action action)
                            action();
                        else
                            Unsafe.As<DeferredCall>(deferred).Invoke();

                        // A deferred call that recovered this sequence's panic has RETURNED: Go's recovery
                        // completes here and the panicking frames leave the stack, so a later deferred
                        // call's Callers no longer shows them (runtime's TestCallersAfterRecovery).
                        if (handling.Recovered)
                        {
                            SetSequence(state, sequence, null);
                            recoveryCompleted = true;

                            // Go's recovery does not jump past a pending Goexit (runtime/panic.go, func recovery): the
                            // one this panic overtook goes on from here, through this frame's remaining deferred calls.
                            if (handling.Overtaken is { } overtaken)
                            {
                                handling.Overtaken = null;
                                exiting = overtaken;
                            }
                        }
                    }
                    catch (Exception ex) when (ex is not GoexitException && IsPanic(ex, out PanicException? raised))
                    {
                        // Raised from the normal-return loop: its delegate is still in its slot.
                        if (handling is null)
                        {
                            deferred = Slot(m_count);
                            ClearSlot(m_count);
                        }

                        // A deferred call PANICKED. Go does not stop the sequence here: the new
                        // panic joins the one already unwinding (replacing it as the value a
                        // recover() answers), and this frame's REMAINING deferred calls still run —
                        // which is exactly what lets an earlier-registered deferred recover() catch
                        // a panic that a later-registered one raised. `defer panic(v)` is the
                        // smallest case (guarded by the DeferPanicArg behavioral test): the panic
                        // thunk runs first, the recover thunk second. Parking the panic where
                        // recover() reads it and continuing the loop is the whole correction; if
                        // nothing recovers it, the tail below re-raises it to the caller, unchanged.
                        //
                        // Before this, the catch was `when (handling is not null)` + `throw;`, so a
                        // deferred panic in a NON-panicking frame escaped the loop uncaught (the
                        // remaining defers were skipped and no recover() ever saw it), and one in a
                        // panicking frame aborted the rest of the sequence.
                        //
                        // The filter is IsPanic, matching the emitted frame's own catch, so a
                        // runtime fault in a deferred call is recoverable here exactly as it is in
                        // the body. GoexitException deliberately FAILS that filter, so a
                        // runtime.Goexit still unwinds through this frame as before.
                        //
                        // The FOREIGN-UNWIND correction (exec-wall design OQ-6, ratified
                        // 2026-08-22): when this frame is unwinding on a foreign (.NET) exception —
                        // owned/handling are null, because IsPanic rightly refused to adopt it —
                        // a deferred `panic(recover())` re-panics NIL, since recover() sees no Go
                        // panic. Adopting that nil panic here would REPLACE the original defect at
                        // the tail, which is exactly how every OnceValue-guarded probe reported
                        // `panic: nil` instead of naming the NotImplementedException underneath.
                        // The original is preserved (IsPanic's filter pass captured it with its
                        // stack); consume it, let the remaining defers run per Go's sequence rules,
                        // and the tail continues the ORIGINAL unwind. A later real panic from
                        // another deferred call still supersedes it — Go's own replacement rule —
                        // because the tail prefers `owned`.
                        if (handling is null && raised.State is null &&
                            state.InFlightForeign is { } preservedForeign)
                        {
                            state.InFlightForeign = null;
                            m_foreignRethrow = preservedForeign;
                            continue;
                        }

                        if (handling is not null)
                        {
                            // Go's re-panic idiom (`defer func(){ panic(recover()) }()`, which is how
                            // sync.OnceFunc replays a panic on every call) raises a NEW panic from the
                            // deferred frame. Go's traceback still shows the original panic's frames, so
                            // the new panic adopts the origin rather than starting a fresh, shallower one.
                            raised.InheritThrowSite(handling);
                        }

                        // The panic this sequence was running when the deferred call raised: Go keeps it
                        // beneath the new one until a recovery completes, because the deferred call was
                        // called by its gopanic. A recovery that already completed nulled the entry.
                        PanicException? running = recorded ? state.Sequences![sequence].Panic : null;

                        // The Goexit whose deferred call this panic leaves, if any: one that a deferred call of this
                        // sequence ran, one the panic replaced here had overtaken, or the one unwinding this frame.
                        raised.Overtaken ??= exiting ?? handling?.Overtaken ?? (m_panic as MainGoexitMarker)?.Goexit;

                        // Go's _panic.link, which the crash report prints: the first catch with a panic running is
                        // the innermost panicking sequence, the panic gopanic found on the goroutine. A catch further
                        // out sees the same panic re-raised and keeps the link it has.
                        if (running is not null && !ReferenceEquals(running, raised))
                            raised.Link ??= running;

                        // The entry (and its activation) exists from here on.
                        SetSequence(state, sequence, running);
                        recorded = true;

                        // Whether this activation OWNS the new panic's site (review B1, B2, C3). It does
                        // when this catch is the panic's FIRST: the deferred call raised it with no
                        // deferring frame of its own, so the site ends here. It also does in the one
                        // accepted re-raise: the deferred delegate IS the frame that caught the panic
                        // first, and that frame's Run re-raised it straight here (`defer D()` where D
                        // defers and panics). Anything else leaves the site unowned here, so it splices
                        // nothing rather than a list with frames missing. A panic raised while a Goexit
                        // runs this sequence is left unowned too: Go shows runtime.Goexit beneath the
                        // deferred call, and that frame is not modelled. (runtime's captureCallers
                        // accepts only some owned ends-at-Run sites: see splicePanic.)
                        bool firstHere = raised is { SiteOwner: 0, Catches: 1 };
                        bool reRaised = !firstHere && ReRaisedByTheDeferredDelegate(deferred, raised);

                        // The nil-func thunk faulting with no newer panic running, after this sequence's recovery
                        // completed: Go's frames there include runtime.deferreturn beneath sigpanic (only when the
                        // nil call itself faults), so it is left unowned too.
                        bool afterCompletedRecovery = running is null && recoveryCompleted && ReferenceEquals(deferred, s_nilDeferredCall);

                        if ((firstHere || reRaised) && !(running is null && GoexitException.Started) && !afterCompletedRecovery)
                        {
                            raised.SiteOwner = state.Sequences![sequence].Activation;
                            raised.SiteOwnerThread = ThreadToken;
                            raised.SiteEndsAtRun = true;
                            raised.SiteIsTheDeferredCall = reRaised;
                            raised.CaughtFirstByARun = firstHere;

                            if (running is not null && !ReferenceEquals(running, raised))
                                raised.Beneath = running;
                        }

                        // A panic that a deferred call's own Run raised again, past its function: the site goes on to this
                        // Run, with the panic this sequence was running beneath it.
                        else if (!firstHere && raised.ReRaisedBy != 0 && deferred is not null &&
                                 !(running is null && GoexitException.Started) && !afterCompletedRecovery)
                        {
                            raised.ExtendSite(state.Sequences![sequence].Activation, ThreadToken, RegisteredCall(deferred).Function.Method,
                                running);
                        }

                        state.CapturedPanic = raised;
                        state.HandledPanic = raised;
                        state.RecoverablePanic = raised;
                        handling = raised;

                        // The new panic REPLACES the one this sequence was running, so the sequence's
                        // later deferred calls see it (the TestCallersAbortedPanic shape).
                        SetSequence(state, sequence, raised);
                        activation = state.Sequences![sequence].Activation;

                        // A panic raised by THIS frame's own deferred call is this frame's to
                        // continue, whether or not the frame was already panicking — so the tail
                        // re-raises it even when nothing was claimed on entry.
                        owned = raised;

                        // A panic raised in a normal return's deferred call starts running deferred calls too.
                        MainExit.PanicDefersStarted(state);
                    }
                    catch (GoexitException goexit)
                    {
                        // A deferred call ran runtime.Goexit. Go's Goexit still runs this frame's
                        // remaining deferred calls, a recover() in them reads nil, and the goroutine
                        // exits after them. The panic this sequence was running is abandoned, but it
                        // stays on the sequence, so a panic a later call raises still links to it.
                        if (handling is null)
                            ClearSlot(m_count);

                        exiting = goexit;
                        owned = null;
                        state.RecoverablePanic = null;
                    }
                }
            }
            finally
            {
                // Only an entry this activation wrote is cleared (so no stale panic outlives it); the depth
                // is the normal return's one store.
                if (recorded)
                    state.Sequences![sequence] = default;

                state.SequenceDepth = sequence;
                state.HandledPanic = outer;

                if (!ReferenceEquals(state.RecoverablePanic, outerRecoverable))
                    state.RecoverablePanic = outerRecoverable;
            }
        }

        // The owned panic continues exactly when nothing recovered IT. This used to read the thread's
        // captured-panic slot instead, which a NESTED panic overwrites and its recover() clears — so a
        // panic recovered inside one of this frame's deferred calls silently swallowed the panic this
        // frame was running (runtime's TestIssue43921), or left an outer recover() reading nil
        // (TestIssue43920). `owned` and the sequence's `handling` are always the same panic here.
        if (owned is { Recovered: false })
        {
            owned.ReRaisedBy = owned.SiteOwner == activation && ReferenceEquals(owned.SiteOwnerThread, ThreadToken) ? activation : 0;
            throw owned;
        }

        // The foreign-unwind correction's second half: no real panic superseded the sequence, so
        // the ORIGINAL foreign exception continues unwinding with its stack intact — instead of
        // the nil re-panic that used to replace it here.
        if (m_foreignRethrow is { } foreignRethrow)
        {
            m_foreignRethrow = null;
            foreignRethrow.Throw();
        }

        // A Goexit from a deferred call resumes once the remaining deferred calls have run, unless one
        // of them raised a panic that is still unrecovered (thrown above).
        if (exiting is not null)
            throw exiting;

        // Main's Goexit, caught by this frame: its deferred calls have run, so it goes on to the next deferring frame
        // out, and past the outermost one to golib's main-thread park (MainGoexit). Thrown from the finally, it
        // replaces the catch's return, so the function does not return to its caller, as Go's Goexit does not.
        if (mainGoexit)
            throw new GoexitException(fromMain: true);

        // This frame returns normally. With no outer sequence handling a panic, nothing is in flight on the
        // goroutine any more (a recovery completed here, or a C# catch stopped the panic): it leaves Go's
        // runningPanicDefers. One field read on the normal return.
        if (state.RunningPanicDefers && state.HandledPanic is null)
            MainExit.PanicDefersEnded(state);
    }

    // THE PANIC SEQUENCES (docs/phase4/DESIGN-panic-stack-frames.md §3.B). Go runs a panic's deferred
    // calls ON the panicking stack, so a Callers from one still finds runtime.gopanic and the frames it
    // panicked through. Here the CLR has already unwound those frames, and runtime's captureCallers
    // splices them back from the panic's SiteTrace. To know WHICH panic a Run frame on the live stack
    // is running, every deferring Run takes one slot: its own panic, or null. The k-th Run frame met
    // walking down from the top pairs with the k-th slot from the top. Per thread, as the other panic
    // slots are (GoFuncRoot), and the array is allocated once per thread, on the first panic, and reused.
    // A normal return pays the depth alone (Go's commonest idiom is `mu.Lock(); defer mu.Unlock()`):
    // a slot's entry is written only while a panic is running in it, and cleared by whoever wrote it.
    //
    // Each entry also carries its ACTIVATION: a per-thread number no other Run activation on the thread
    // ever shares (a slot index is reused as soon as its Run returns, so it cannot tell two activations
    // apart). A panic's SiteOwner names the activation its site provably ends at, and the splice
    // requires it on every link.
    internal struct Sequence
    {
        internal PanicException? Panic;
        internal long Activation;
    }

    [ThreadStatic] private static long t_lastActivation;

    // The panic this frame's own catch caught FIRST has its site ending at this frame, so this activation owns it. Owned by
    // ACTIVATION, not by method: a recursive activation of the same function is a different owner (review C1 of the cut). A
    // panic that the last deferring function raised again straight to this one has its site moved on to it.
    private static void OwnSite(PanicException owned, long activation)
    {
        if (owned is { Catches: 1, SiteOwner: 0 })
        {
            owned.SiteOwner = activation;
            owned.SiteOwnerThread = ThreadToken;
        }
        else
        {
            owned.ExtendSite(activation, ThreadToken);
        }
    }

    // Writes a sequence's entry on first need: grows the array and numbers the activation lazily, once.
    private static void SetSequence(GoThreadState state, int index, PanicException? panic)
    {
        Sequence[] entries = state.Sequences ??= new Sequence[16];

        if (index >= entries.Length)
        {
            Array.Resize(ref state.Sequences, Math.Max(index + 1, entries.Length * 2));
            entries = state.Sequences;
        }

        ref Sequence entry = ref entries[index];
        entry.Panic = panic;

        if (entry.Activation == 0)
            entry.Activation = ++t_lastActivation;
    }


    // The one re-raise an activation accepts as its own site (see Run's catch): the panic was caught FIRST
    // by an emitted frame (its site ends at that frame, not at a Run), caught exactly once since, here, and
    // the delegate this Run just invoked IS that frame's method, so no Go frame lies between. Decided by the
    // delegate's own method: a trace cannot be read for "no frame between", because the JIT's implicit
    // tail calls remove exactly those frames (COORD's verification of the re-cut, B1). A catcher whose Run
    // registered no defer (an unreached conditional defer) left the site unstamped, and passes too.
    // The catcher is compared by METHOD IDENTITY, which only a MethodBase answers: a name cannot tell apart the
    // ref and ж<T> receiver overloads go2cs-gen writes under one name.
    [UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Reads only the frame method's identity, which a running method keeps under any trim. Without its metadata " +
                        "(Native AOT) it answers 'not re-raised': the site stays unowned, so a trace on that path omits its frames; recover " +
                        "is unaffected. Proof: GolibAotProbe's recover, re-panic, recovers:true and goroutine scenarios, same stdout on JIT and TrimMode=full.")]
    private static bool ReRaisedByTheDeferredDelegate(object? deferred, PanicException raised)
    {
        if (deferred is null || raised.Catches != 2 || raised.SiteEndsAtRun || raised.SiteTrace?.GetFrames() is not { Length: > 0 } site)
            return false;

        System.Reflection.MethodBase? catcher = site[^1].GetMethod();

        return catcher is not null && catcher != RunMethod && RegisteredCall(deferred).Function.Method == catcher;
    }

    // The Go function a registration stands for, and what stands between golib and that function when it runs: a thunk the
    // converter wrote (`defer(ᴛ0 => ᴛ0(), h, ref ᒐ)`), or reflect, where reflect.MakeFunc made the deferred func out of it.
    // Called names the functions a closure of the converter's calls, where the closure's code says it (CalledFunctions).
    // ThunkIsRead says that the thunk's code calls the func it is handed.
    private readonly record struct Registered(Delegate Function, Delegate? Thunk, bool MadeByReflect, string[]? Called, bool ThunkIsRead);

    private static Registered RegisteredCall(object deferred)
    {
        if (deferred is RecoveringCall recovering)
            deferred = recovering.Deferred;

        DeferredCall? call = deferred as DeferredCall;
        Delegate function = GoFuncPair.Underlying(call?.Call ?? (Action)deferred);
        Delegate? thunk = null;

        string[]? called = CalledByClosure(function);
        bool thunkIsRead = false;

        // A thunk that calls its first argument, a func, stands for that func. Where the code of the thunk cannot be read, one
        // that hands a func to a named function instead, `ᴛ1 => run(ᴛ1)`, looks the same, and is taken for the first kind.
        if (called is null or [] && call?.FirstArgument is Delegate argument && IsClosure(function))
        {
            thunk = function;
            thunkIsRead = called is [];
            function = GoFuncPair.Underlying(argument);
            called = CalledByClosure(function);
        }

        if (!GoReflect.TryMadeFrom(function, out Delegate? body))
            return new Registered(function, thunk, false, called, thunkIsRead);

        function = GoFuncPair.Underlying(body);

        return new Registered(function, thunk, true, CalledByClosure(function), thunkIsRead);
    }

    private static bool IsClosure(Delegate function) =>
        DiagnosticMethodInfo.Create(function) is { } method && IsConverterClosure(method.Name, function);

    private static string[]? CalledByClosure(Delegate function) => IsClosure(function) ? CalledFunctions(function) : null;

    /// <summary>
    /// Whether the function literal that called golib's caller of this method, <c>recoverChecked</c> or
    /// <c>deferredRecoverChecked</c>, is the deferred call that runs for <paramref name="panic"/>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The caller alone does not say. In <c>defer func() { f() }()</c> the call of <c>f</c> ends the deferred literal, so
    /// optimized code (the JIT's once a method is hot, ReadyToRun's, Native AOT's) jumps to <c>f</c>, and the stack shows
    /// golib calling <c>f</c>. So the literal is compared with the function that was registered. And the converter
    /// registers a func value of a defined type, or one with a result, through a closure of its own,
    /// <c>ᴛ0 => ᴛ0()</c>, which is not a Go function: called from it, <c>f</c> is the deferred call. So it is where
    /// <c>reflect.MakeFunc</c> made the deferred func out of the literal, and reflect calls it.
    /// </para>
    /// <para>
    /// By name, which every build keeps. Where a name is missing, or a closure was registered that does not say what it calls
    /// (<c>() => t.clean()</c>, a method value), the caller decides: a panic recovered too often is the old behavior, a lost
    /// recover is not. A method value whose method does not recover says so itself: it takes the mark of the call.
    /// </para>
    /// </remarks>
    [UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Reads only whether the caller carries GoFuncAttribute. Where the method cannot be read (Native AOT) the literal recovers.")]
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static bool IsTheDeferredCall(PanicException panic)
    {
        // Frame 0 is this method's and frame 1 its caller's, both kept by NoInlining; the literal and its caller follow.
        StackFrame literal = new(2, false), caller = new(3, false);
        DiagnosticMethodInfo? calledFrom = DiagnosticMethodInfo.Create(caller);

        // A func value made in a twin body is called through its pair (GoFuncPair), whose Invoke calls the literal and
        // is no Go function: the literal's caller is the pair's.
        if (calledFrom is { Name: "Invoke" } && calledFrom.DeclaringTypeName?.StartsWith("go2cs.TwinPairs.", StringComparison.Ordinal) == true)
        {
            caller = new StackFrame(4, false);
            calledFrom = DiagnosticMethodInfo.Create(caller);
        }

        bool calledByGolib = calledFrom is null || IsGolib(calledFrom);

        if (panic.DeferredCall is not { } deferred)
            return calledByGolib;

        // The deferred function is a named one that recovers, or that says it does not, and has taken the mark: a literal
        // further down is not the deferred call.
        if (deferred is RecoveringCall { Taken: true })
            return false;

        (Delegate call, Delegate? thunk, bool madeByReflect, string[]? called, _) = RegisteredCall(deferred);

        // A named function was deferred, which called the literal.
        if (called is { Length: > 0 })
            return false;

        if (DiagnosticMethodInfo.Create(call) is not { } registered || IsGolib(registered))
            return calledByGolib || IsConverterClosure(calledFrom!.Name, caller.GetMethod());

        if (IsConverterClosure(registered.Name, call))
            return calledByGolib || calledFrom!.Name == registered.Name;

        bool direct = madeByReflect ? calledFrom is null || IsAssembly(calledFrom, ReflectName)
            : calledByGolib || thunk is not null && DiagnosticMethodInfo.Create(thunk)?.Name == calledFrom!.Name;

        return direct && (DiagnosticMethodInfo.Create(literal) is not { } running || IsGolib(running) || running.Name == registered.Name);
    }

    // A C# lambda or local function has a name in angle brackets, and one the converter wrote for a Go literal carries
    // the literal's Go name.
    private static bool IsConverterClosure(string name, System.Reflection.MethodBase? method) =>
        name.StartsWith('<') && method?.IsDefined(typeof(GoFuncAttribute), inherit: false) != true;

    [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = "Reads a delegate's own method, for GoFuncAttribute alone.")]
    private static bool IsConverterClosure(string name, Delegate function) => name.StartsWith('<') && IsConverterClosure(name, function.Method);

    /// <summary>
    /// Whether <paramref name="method"/> is golib's. By the assembly's simple name: a Native AOT image's stack-trace data
    /// gives its name and version alone, never the whole <see cref="System.Reflection.Assembly.FullName"/>.
    /// </summary>
    internal static bool IsGolib(DiagnosticMethodInfo method) => IsAssembly(method, s_golibName);

    private static bool IsAssembly(DiagnosticMethodInfo method, string name)
    {
        ReadOnlySpan<char> assembly = method.DeclaringAssemblyName;
        int end = assembly.IndexOf(',');

        return (end < 0 ? assembly : assembly[..end]).SequenceEqual(name);
    }

    private static readonly string s_golibName = typeof(GoFrame).Assembly.GetName().Name!;

    // The converted reflect package, whose MakeFunc calls the function it is given.
    private const string ReflectName = "go.reflect";

    // GO'S DIRECT-CALL RULE FOR recover (COORD ruling 2026-10-22, Option B). recover returns nil unless it is called
    // directly by the deferred function, and whether a function IS the deferred function depends on how it was called:
    // `defer catchError(&err)` recovers, `defer func() { catchError(&err) }()` does not. A function whose body calls
    // recover() opens with `var calledByDefer = GoFrame.TakeDeferredCall();` and hands that to its recover calls, and
    // every defer of such a function registers with `recovers: true`, which makes the call a RecoveringCall: it marks
    // the thread just before the call and clears the mark after. The callee's first line takes the mark, so a
    // converter thunk in between (`ᴛ1 => catchError(ref ᴛ1.DerefOrNull())`) changes nothing, and any other call of
    // the function, a helper call included, finds it clear. An unflagged defer and every other call pay nothing.
    //
    // A FUNC VALUE is flagged when it may hold a function that recovers (the converter's collectRecoverForms), and may hold
    // another: with `f := helper; defer f()`, where helper calls catchError, helper leaves the mark, and catchError took
    // it, stopped the panic and said nothing, where Go's recover returns nil. So the mark names the call (DeferredCallee),
    // and only the function it stands for takes it. A method value is a closure, `() => t.clean()`, that hides its method's
    // name: golib reads it from the closure's code (GoFrame.CalledFunction.cs), and a method of the package that does not
    // recover opens with `GoFrame.TakeDeferredCall();`, for a build that keeps no such code. So does a function that does not
    // recover and has the name of one that does (A.handle and B.handle).
    //
    // ACROSS PACKAGES no mark says it: a package does not know that another one's function recovers, nor what a func that it
    // is handed does. There the name alone decides, and only while a panic waits: an exported function asks IsDeferredCall,
    // and TakeDeferredCall compares names where it finds no mark and the defer that runs set none.

    /// <summary>
    /// Whether the running call of the calling function is the deferred call Go's <c>recover</c> rule asks about:
    /// reads and clears the mark a <c>recovers: true</c> registration sets just before its call.
    /// </summary>
    /// <param name="function">The calling function's name, which the C# compiler writes.</param>
    /// <returns><c>true</c> when the caller was invoked as a deferred call; otherwise, <c>false</c>.</returns>
    public static bool TakeDeferredCall([System.Runtime.CompilerServices.CallerMemberName] string function = "")
    {
        GoThreadState state = GoThreadState.Current;

        if (!state.DeferredCallPending)
            return state.RecoverablePanic is { Recovered: false, DeferredCall: { } unmarked } && unmarked is not RecoveringCall && IsUnmarkedDeferredCall(unmarked, function);

        state.DeferredCallPending = false;

        // The answer matters only while a panic waits to be recovered: a name is read then alone.
        if (state.RecoverablePanic is null or { Recovered: true } || state.DeferredCallee is not { } callee)
            return true;

        Registered registered = RegisteredCall(callee);
        bool? answer = StandsFor(registered, function);

        // Behind a thunk whose code cannot be read, another name says nothing: `defer run(f)` is `ᴛ1 => run(ᴛ1)`, and run is
        // the deferred function.
        if (answer == false && registered is { Thunk: not null, ThunkIsRead: false, Called: null or [] })
            answer = null;

        bool taken = answer ?? CalledByAnotherFunction(function) != true;

        // A thunk of that kind leaves open which of the two took the mark.
        if (taken && (answer == true || registered.Thunk is null || registered.ThunkIsRead))
            callee.Taken = true;

        return taken;
    }

    // A defer without a mark: another package's, whose converter did not know that the func or the interface's method it is
    // handed recovers. Here only a function that is known to be the deferred one recovers. A program published without
    // stack-trace data (StackTraceSupport=false) has no name for any frame, so nothing is known there: the function recovers,
    // as every function that calls recover does in such a program.
    private static bool IsUnmarkedDeferredCall(object deferred, string function)
    {
        if (StandsFor(RegisteredCall(deferred), function) is { } standsFor)
            return standsFor;

        return CalledByAnotherFunction(function) is { } calledByAnother
            ? !calledByAnother
            : DiagnosticMethodInfo.Create(new StackFrame(0, false)) is null;
    }

    /// <summary>
    /// The form that code compiled against golib before 1.26.12.1 calls. It cannot say which function asks, so it takes
    /// whatever mark is set, as it did then.
    /// </summary>
    /// <returns><c>true</c> when a mark was set; otherwise, <c>false</c>.</returns>
    /// <remarks>The priority makes <c>GoFrame.TakeDeferredCall()</c>, as the converter writes it, choose the form above.</remarks>
    [System.Runtime.CompilerServices.OverloadResolutionPriority(-1)]
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static bool TakeDeferredCall()
    {
        GoThreadState state = GoThreadState.Current;
        bool pending = state.DeferredCallPending;
        state.DeferredCallPending = false;

        return pending;
    }

    // Whether the function a defer named is the one called `function`, or null where nothing says. By name, which every build keeps, as
    // IsTheDeferredCall compares a literal: false only for a function of another name and for a Go literal, which is the
    // deferred call itself. A closure of the converter's stands for the function it calls; one whose code cannot be read, one of golib's
    // and a function without a name say nothing.
    [UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Reads a delegate's own method, and whether it carries GoFuncAttribute. Where it cannot be read (Native AOT) the stack is.")]
    private static bool? StandsFor(Registered registered, string function)
    {
        if (registered.Called is { Length: > 0 } called)
            return Array.Exists(called, name => SameFunction(name, function));

        if (DiagnosticMethodInfo.Create(registered.Function) is not { } method || IsGolib(method) || IsConverterClosure(method.Name, registered.Function))
            return null;

        // A delegate made at run time has a method without a declaring type, or with one of .NET's own. The one that reflect
        // makes for a method has the method's name (GoReflect.CompileBoundFactory).
        if (method.DeclaringTypeName is not { } declaring || declaring.StartsWith("System.", StringComparison.Ordinal))
            return SameFunction(method.Name, function) ? true : null;

        return SameFunction(method.Name, function);
    }

    // A function's name without what marks its other bodies: a method's own beside its forwarder (`M⁔`) and its M:N twin
    // (`Mꞏtwin`). A method taken from an interface (`defer i.M()`, `f := i.M`) is bound to the explicit implementation go2cs-gen
    // writes, whose name has the interface's before its own (`go.main_package.I.M`).
    private static bool SameFunction(string name, string other) => FunctionName(name).SequenceEqual(FunctionName(other));

    private static ReadOnlySpan<char> FunctionName(string name)
    {
        ReadOnlySpan<char> bare = name.AsSpan(name.LastIndexOf('.') + 1);

        if (bare.EndsWith("ꞏtwin"))
            bare = bare[..^"ꞏtwin".Length];

        // A name that another one in its scope takes away has the mark in front (`ΔClose`), and the interface's method of the name has not.
        return bare.TrimStart('Δ').TrimEnd('⁔');
    }

    /// <summary>
    /// A deferred call that the frame keeps as an object of golib's own, where an <see cref="Action"/> would hide which
    /// function is called.
    /// </summary>
    internal abstract class DeferredCall
    {
        /// <summary>The function the call names: the Go function, or a thunk the converter wrote for it.</summary>
        internal abstract Delegate Call { get; }

        /// <summary>The first argument the call hands that function, or null.</summary>
        internal virtual object? FirstArgument => null;

        internal abstract void Invoke();
    }

    /// <summary>
    /// A deferred call whose function may call <c>recover</c>, and must be able to tell that it is the deferred one
    /// (see <see cref="TakeDeferredCall"/>).
    /// </summary>
    internal sealed class RecoveringCall(object deferred) : DeferredCall
    {
        /// <summary>The call itself: an <see cref="Action"/> or another <see cref="DeferredCall"/>.</summary>
        internal object Deferred { get; } = deferred;

        /// <summary>Whether the function the call stands for has taken the mark, to recover or because it does not.</summary>
        internal bool Taken { get; set; }

        internal override Delegate Call => (Deferred as DeferredCall)?.Call ?? (Action)Deferred;
        internal override object? FirstArgument => (Deferred as DeferredCall)?.FirstArgument;

        internal override void Invoke()
        {
            GoThreadState state = GoThreadState.Current;
            state.DeferredCallPending = true;
            state.DeferredCallee = this;

            try
            {
                if (Deferred is Action action)
                    action();
                else
                    Unsafe.As<DeferredCall>(Deferred).Invoke();
            }
            finally
            {
                state.DeferredCallPending = false;
                state.DeferredCallee = null;
            }
        }
    }

    /// <summary>
    /// A deferred method group with a result, which Go discards (<c>deferᶠ</c>). The frame keeps this one object beside
    /// the method's own delegate, where an <see cref="Action"/> that discards the result takes a closure and a second
    /// delegate.
    /// </summary>
    internal sealed class DiscardingCall<TResult>(Func<TResult> call) : DeferredCall
    {
        internal override Delegate Call => call;

        internal override void Invoke() => call();
    }

    // Identifies this thread for SiteOwnerThread: an object, so no two threads ever share one (a managed
    // thread id can be reused once a thread ends). Read only on the panic path.
    [ThreadStatic] private static object? t_threadToken;

    internal static object ThreadToken => t_threadToken ??= new object();

    /// <summary>The zero-argument nil-deferred-func thunk's method: the one site-less ends-at-Run site runtime's captureCallers accepts.</summary>
    internal static System.Reflection.MethodInfo NilDeferredCallMethod => s_nilDeferredCall.Method;

    // A range-over-func seq resumed with its loop STOPPED (a break, a panic or a Goexit in the loop body,
    // which the adapter cannot tell apart) runs the rest of seq on its coro's thread, where Go would show
    // the body's frames beneath it. Every splice on that thread is refused from then on (a missing splice,
    // never a partial one); the pooled thread is reset with the rest of its state.
    [ThreadStatic] private static bool t_splicesRefused;

    internal static void RefuseSplicesOnThisThread() => t_splicesRefused = true;

    internal static bool SplicesRefused => t_splicesRefused;

    // A goroutine's thread starts with no sequences and no refusal (GoFuncRoot.ResetThread): the entries and the
    // depth are cleared with the rest of GoThreadState. Run's finally always pops, so this only matters for a
    // thread reused after an abnormal end.
    internal static void ResetSequences()
    {
        t_splicesRefused = false;
    }

    /// <summary>The <see cref="Run"/> method, for matching its frames by identity rather than by name ([P2-4]).</summary>
    internal static readonly System.Reflection.MethodBase RunMethod = typeof(GoFrame).GetMethod(nameof(Run))!;

    /// <summary>
    /// The panic the <paramref name="fromTop"/>-th deferring <see cref="Run"/> frame below the caller
    /// is running (0 is the innermost), or null for a normal-return sequence or no such frame, with that
    /// Run's activation.
    /// </summary>
    internal static (PanicException? Panic, long Activation) SequenceFromTop(int fromTop)
    {
        GoThreadState state = GoThreadState.Current;
        int index = state.SequenceDepth - 1 - fromTop;
        return index >= 0 && state.Sequences is { } entries && index < entries.Length ? (entries[index].Panic, entries[index].Activation) : (null, 0);
    }

    // LIFO removal. The slot is cleared on the way out so a frame that outlives its drain (it
    // cannot, but the JIT does not know that) holds no reference to a run delegate.
    private object Pop()
    {
        m_count--;

        if (m_count > 3)
        {
            int index = m_count - 4;
            object overflowed = m_overflow![index];
            m_overflow.RemoveAt(index);
            return overflowed;
        }

        object deferred;

        switch (m_count)
        {
            case 0:
                deferred = m_d0!;
                m_d0 = null;
                break;
            case 1:
                deferred = m_d1!;
                m_d1 = null;
                break;
            case 2:
                deferred = m_d2!;
                m_d2 = null;
                break;
            default:
                deferred = m_d3!;
                m_d3 = null;
                break;
        }

        return deferred;
    }

    // The normal-return loop's halves of Pop: read a slot, and clear it once its call has returned (Run).
    private readonly object Slot(int index) => index switch
    {
        0 => m_d0!,
        1 => m_d1!,
        2 => m_d2!,
        3 => m_d3!,
        _ => m_overflow![index - 4]
    };

    private void ClearSlot(int index)
    {
        switch (index)
        {
            case 0:
                m_d0 = null;
                break;
            case 1:
                m_d1 = null;
                break;
            case 2:
                m_d2 = null;
                break;
            case 3:
                m_d3 = null;
                break;
            default:
                m_overflow!.RemoveAt(index - 4);
                break;
        }
    }

    /// <summary>
    /// The emitted <c>catch</c> FILTER: reports whether an exception is (or maps to) a Go panic.
    /// </summary>
    /// <param name="ex">Exception to inspect.</param>
    /// <param name="panic">Resulting panic when the exception maps to a Go panic.</param>
    /// <returns><c>true</c> if <paramref name="ex"/> is (or maps to) a Go panic; otherwise <c>false</c>.</returns>
    /// <remarks>
    /// A pure forward to <see cref="RuntimeErrorPanic.TryAsPanic"/> — which is the ONE adoption
    /// point where a .NET exception becomes a Go panic and where the panic's origin is snapshotted.
    /// It exists so an emitted <c>catch</c> filter can name it without the converted file having to
    /// import <c>go.golib</c>; a non-panic exception fails the filter and propagates unchanged,
    /// exactly as it does past <c>GoFunc.Execute</c>. <see cref="GoexitException"/> fails it by
    /// design, so a <c>runtime.Goexit</c> unwinds through the frame while the <c>finally</c> still
    /// runs the defers.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static bool IsPanic(Exception ex, [NotNullWhen(true)] out PanicException? panic)
    {
        if (RuntimeErrorPanic.TryAsPanic(ex, out panic))
            return true;

        // A Goexit the MAIN goroutine raised: this frame must catch it, or nothing runs its deferred calls (main has
        // no goroutine root, and an unhandled exception runs no finally). The marker parks nothing recover() can read
        // (Capture). Every other GoexitException still fails this filter. docs/DESIGN-goexit-main.md.
        if (ex is GoexitException { FromMain: true })
        {
            panic = new MainGoexitMarker((GoexitException)ex);
            return true;
        }

        // A non-panic exception fails the filter and propagates unchanged — but PRESERVE it first:
        // the filter's first pass is the one reliable point every foreign exception crosses before
        // any finally runs its defers, and a deferred `panic(recover())` in those defers would
        // otherwise replace this original with `panic: nil` (Run's foreign-unwind correction,
        // exec-wall design OQ-6). GoexitException is deliberate control flow, not a defect, and is
        // excluded exactly as it is from panic adoption.
        if (ex is not GoexitException)
            GoFuncRoot.InFlightForeignException = System.Runtime.ExceptionServices.ExceptionDispatchInfo.Capture(ex);

        return false;
    }

    /// <summary>
    /// The emitted <c>catch</c> BODY: parks a caught panic where <c>recover()</c> can read it.
    /// </summary>
    /// <param name="panic">Panic caught by the emitted frame.</param>
    /// <remarks>
    /// Deliberately separate from <see cref="IsPanic"/> rather than folded into the filter: an
    /// exception filter runs during the FIRST pass of managed exception handling, before any
    /// intervening <c>finally</c>, and parking the panic is what the <c>finally</c> then observes.
    /// Keeping it in the catch BODY preserves <c>GoFunc.Execute</c>'s ordering exactly. The origin
    /// snapshot is not repeated here — <see cref="RuntimeErrorPanic.TryAsPanic"/> already took it
    /// at the adoption point, and it is once-only.
    /// <para>
    /// It also ARMS the re-raise claim, which is what tells the <c>finally</c>'s <see cref="Run"/>
    /// that the parked panic is this frame's to continue. Arming here rather than in the filter is
    /// deliberate for the same ordering reason, and it needs no change to the emitted frame: a catch
    /// body and its finally are adjacent, so the next <see cref="Run"/> on the thread is always this
    /// frame's.
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining), DebuggerStepperBoundary]
    public static void Capture(PanicException panic)
    {
        // Main's Goexit is not a panic: no recover() may read it, and nothing counts it as running a panic's deferred
        // calls. The frame's Run claims the mark, runs the deferred calls, and raises the Goexit again.
        if (panic is MainGoexitMarker)
        {
            GoThreadState.Current.MainGoexitCaught = true;
            return;
        }

        GoFuncRoot.InFlightForeignException = null; // a REAL panic supersedes any preserved foreign unwind
        panic.Recovered = false; // a panic arriving at a catch is in flight: unrecovered by definition
        GoFuncRoot.CapturedPanicValue = panic;
        GoFuncRoot.ArmPanicClaim(panic);

        // The panic is about to run this frame's deferred calls: Go's runningPanicDefers, which keeps a
        // returning main from exiting before this goroutine's report (MainExit).
        MainExit.PanicDefersStarted(GoThreadState.Current);
    }

    /// <summary>
    /// The emitted catch FILTER of the frame-local tail: <see cref="IsPanic"/>, with the adopted panic kept in
    /// this frame for <see cref="Capture()"/>.
    /// </summary>
    /// <param name="ex">Exception reaching the frame's catch.</param>
    /// <returns><c>true</c> when <paramref name="ex"/> is a Go panic this frame catches.</returns>
    /// <remarks>
    /// The converter emits <c>catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); }</c>, which is the static pair
    /// <c>when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }</c> with the out variable
    /// moved into the frame. The ordering is the static pair's, and it is what matters: the filter only ADOPTS,
    /// in the first pass of exception handling, and the catch body PARKS, after every intervening finally has run.
    /// A filter that also parked would let a finally between the throw and this frame (one that runs a deferring
    /// function which panics and recovers) overwrite the parked panic, and this frame would recover nil
    /// (docs/phase4/SCOUT-defer-emission-parity.md, 10.4).
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public bool Is(Exception ex) => IsPanic(ex, out m_panic) || IsUnwoundBy(ex);

    // The panic Is adopted, parked by Capture. A field of the frame rather than a local of the method, so the
    // emitted tail names the frame alone; declared here, beside its two members. A frame that a Goexit unwinds holds
    // its marker instead, which Run hands to a panic that one of the frame's deferred calls raises.
    private PanicException? m_panic;

    // Never the frame's to catch: a goroutine's Goexit unwinds to the goroutine's root. The filter sees it on its way.
    private bool IsUnwoundBy(Exception ex)
    {
        if (ex is GoexitException goexit)
            m_panic = new MainGoexitMarker(goexit);

        return false;
    }

    /// <summary>
    /// The emitted catch BODY of the frame-local tail: <see cref="Capture(PanicException)"/> for the panic
    /// <see cref="Is"/> adopted.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining), DebuggerStepperBoundary]
    public void Capture() => Capture(m_panic!);
}

/// <summary>
/// <see cref="GoFrame.IsPanic"/>'s answer for a Goexit the MAIN goroutine raised: what lets the emitted catch take it
/// without that catch changing. It is never thrown, so the sites that catch a <see cref="PanicException"/> by type
/// (channel operations, the test host) never see one; <see cref="GoFrame.Capture"/> parks nothing for it.
/// A frame also keeps one, uncaught, for any other goroutine's Goexit that unwinds it (<see cref="GoFrame.Is"/>).
/// </summary>
internal sealed class MainGoexitMarker(GoexitException goexit) : PanicException(null)
{
    /// <summary>The Goexit that unwinds the frame.</summary>
    internal GoexitException Goexit { get; } = goexit;
}
