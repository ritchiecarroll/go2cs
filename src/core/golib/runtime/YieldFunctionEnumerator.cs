// YieldFunctionEnumerator.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections;
using System.Collections.Generic;
using System.Runtime.ExceptionServices;

namespace go.golib;

/// <summary>
/// Go's range-over-func (<c>for v := range seq</c>) as a C# <c>foreach</c>: a PUSH sequence function
/// adapted into a PULL enumerator over golib's <see cref="Coro"/>.
/// </summary>
/// <remarks>
/// <para>
/// Go runs <c>seq</c> as an ordinary call on the ranging goroutine, with the loop body as its
/// <c>yield</c>. The conversion keeps the loop a <c>foreach</c> (so <c>break</c>, <c>continue</c> and
/// <c>return</c> stay C#'s own), which needs <c>seq</c> on a second stack. That stack is a
/// <see cref="Coro"/> -- the primitive <c>iter.Pull</c> stands on -- so <c>seq</c> runs on a real
/// goroutine that joins the ranging goroutine's synctest bubble and parks with Go's accounting when it
/// hands a value over. A thread-pool task stood here before: <c>seq</c> ran outside any bubble and any
/// goroutine identity (its <c>time.Now</c> read the real clock inside <c>synctest.Run</c> --
/// internal/synctest's TestIteratorPush), and a panic in <c>seq</c> faulted the task unobserved while
/// the loop simply ended.
/// </para>
/// <para>
/// A PANIC or a <c>runtime.Goexit</c> in <c>seq</c> is captured on the coro side and rethrown on the
/// ranging side, type and all -- so the ranging function's defers can recover the panic, and a Goexit
/// ends the ranging goroutine -- which is what Go gives it by running <c>seq</c> on that goroutine,
/// and the same hand-back <c>iter.Pull</c> performs with its <c>panicValue</c>.
/// </para>
/// <para>
/// An EARLY EXIT (<c>break</c>, <c>return</c>) disposes the enumerator, which switches back in once with
/// <c>yield</c> answering false, so <c>seq</c> unwinds to completion (its defers run) and the coro's
/// thread ends. A <c>seq</c> that keeps yielding after <c>false</c> gets Go's panic for it, raised where
/// the loop ends.
/// </para>
/// <para>
/// A PANIC or a <c>runtime.Goexit</c> in the loop BODY goes through <c>yield</c> in Go, so nothing after
/// that call runs in <c>seq</c> but its defers. The disposal cannot tell it from a <c>break</c>; the
/// loop's <see cref="RangeFuncLoop"/> can, and <c>yield</c> then raises it in <c>seq</c>. When <c>seq</c>
/// lets it pass, the exception under way on the ranging side goes on as it was. When <c>seq</c> recovers
/// it, or raises another, that is what the loop raises instead, as Go does.
/// </para>
/// <para>
/// Residual, stated: <c>seq</c> runs on the coro's goroutine rather than on the ranging goroutine
/// itself, so its goroutine identity differs and <c>runtime.NumGoroutine</c> counts one more while the
/// loop is live -- Go's own <c>iter.Pull</c> has the same property; a converter lowering of the loop
/// into a direct call of <c>seq</c> is what would close it.
/// </para>
/// </remarks>
internal class YieldFunctionEnumerable<T>(Action<Func<T, bool>> enumerator, RangeFuncLoop? loop = null) : IEnumerable<T>
{
    public IEnumerator<T> GetEnumerator()
    {
        return new YieldFunctionEnumerator(enumerator, loop);
    }

    IEnumerator IEnumerable.GetEnumerator()
    {
        return GetEnumerator();
    }

    private sealed class YieldFunctionEnumerator(Action<Func<T, bool>> seq, RangeFuncLoop? loop) : IEnumerator<T>
    {
        // Every field is written by one side and read by the other only across a Coro switch, whose
        // semaphore handoff orders the accesses; exactly one side runs at any time.
        private Coro? m_coro;
        private bool m_hasValue;
        private bool m_stopped;
        private bool m_done;
        private Exception? m_bodyFailure; // what yield raises in seq for a panic or a Goexit of the loop body
        private bool m_panicked;          // yield raised a panic in seq (Go's RF_PANIC), which seq must let pass
        private ExceptionDispatchInfo? m_failure;

        public T Current { get; private set; } = default!;

        object IEnumerator.Current => Current!;

        public bool MoveNext()
        {
            if (m_done)
                return false;

            // Created on the first pull, from the ranging goroutine, so the coro joins its bubble.
            m_coro ??= Coro.Start(run);
            m_hasValue = false;
            m_coro.Switch();
            rethrowFailure();

            return m_hasValue;
        }

        // The coro body: seq, to completion or failure.
        private void run()
        {
            try
            {
                seq(yield);
            }
            catch (Exception ex)
            {
                m_failure = ExceptionDispatchInfo.Capture(ex);
            }
            finally
            {
                m_done = true;
            }
        }

        // seq's yield: hand the value to the ranging side and wait for the next pull, or for the loop's
        // end, which answers false.
        private bool yield(T value)
        {
            if (m_stopped)
            {
                bool again = m_panicked;
                m_panicked = true;
                throw again ? RuntimeErrorPanic.RangeFunctionContinuedAfterPanic() : RuntimeErrorPanic.RangeFunctionContinued();
            }

            Current = value;
            m_hasValue = true;
            m_coro!.Switch();

            // Resumed with the loop stopped: seq unwinds on this coro thread for a break, a panic or a
            // Goexit in the body alike, so runtime.Callers splices nothing here from now on
            // (GoFrame.RefuseSplicesOnThisThread).
            if (m_stopped)
                GoFrame.RefuseSplicesOnThisThread();

            if (m_bodyFailure is not null)
            {
                m_panicked = true;
                throw raiseInSeq();
            }

            return !m_stopped;
        }

        // The body's panic as seq's own frames meet it. A new object: the ranging side is still unwinding with the
        // body's, and two threads cannot throw one exception. What is no Go panic unwinds seq as a Goexit does: its
        // defers run and recover nothing. Made on the coro's thread, since a Goexit marks the thread it is made on.
        private Exception raiseInSeq()
        {
            if (m_bodyFailure is PanicException panic)
                return m_bodyFailure = new PanicException(panic.State) { StringSource = panic.StringSource, Overtaken = panic.Overtaken };

            return m_bodyFailure = new GoexitException();
        }

        private void rethrowFailure()
        {
            if (m_failure is not { } failure)
                return;

            m_failure = null;

            // seq's Goexit was raised on the coro's thread and marked THAT thread; it now ends the ranging
            // goroutine, so mark this one (GoexitException.MarkGoroutineExiting).
            if (failure.SourceException is GoexitException)
                GoexitException.MarkGoroutineExiting();

            failure.Throw();
        }

        public void Reset()
        {
            throw new NotSupportedException("Reset is not supported for this enumerator");
        }

        public void Dispose()
        {
            // Never pulled, or already finished: seq is not running, nothing to unwind.
            if (m_coro is null || m_done)
                return;

            // The loop ended early: resume seq once with yield answering false, so it unwinds. If it ended
            // for a panic in the loop body, that panic crossed frames Go has and this adapter does not
            // model (the body's rangefunc closure, seq): mark it so runtime.Callers splices nothing for it.
            PanicException.MarkLastAdoptedCrossedRangeFunc();
            m_stopped = true;

            // The body did not break: it panicked, or its goroutine is exiting.
            if (loop?.BodyFailure is { } failure)
                m_bodyFailure = failure is not PanicException && RuntimeErrorPanic.TryAsPanic(failure, out PanicException? panic) ? panic : failure;

            m_coro.Switch();

            // No frame has adopted the body's panic yet, since the loop's own catch takes it first, so the next adoption takes
            // the mark. It is set after the switch, on the thread the exception goes on from here; a Goexit is no panic.
            if (m_bodyFailure is not null and not GoexitException)
                PanicException.MarkNextAdoptedCrossedRangeFunc();

            // seq let it pass: the exception under way here is the one to go on.
            if (m_bodyFailure is not null && ReferenceEquals(m_failure?.SourceException, m_bodyFailure))
                return;

            // seq's panic overtook the body's Goexit, which seq met as one made for it (raiseInSeq): the body's own goes on.
            if (loop?.BodyFailure is GoexitException goexit && m_failure?.SourceException is PanicException overtook && ReferenceEquals(overtook.Overtaken, m_bodyFailure))
                overtook.Overtaken = goexit;

            rethrowFailure();

            // seq returned, and recovered what its yield raised.
            if (m_panicked)
                throw RuntimeErrorPanic.RangeFunctionMissingPanic();
        }
    }
}
