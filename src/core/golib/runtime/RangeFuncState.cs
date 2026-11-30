// RangeFuncState.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The state of one range-over-func loop that is converted as a direct call: Go's <c>#state</c> variable, with the
/// run-time checks Go's compiler writes around the loop body.
/// </summary>
/// <remarks>
/// <para>
/// <c>for v := range seq { body }</c> converts to <c>seq(v => { body })</c>, the body running on the ranging
/// goroutine as <c>seq</c>'s <c>yield</c>, which is how Go's compiler lowers the statement
/// (cmd/compile/internal/rangefunc/rewrite.go). A <c>seq</c> is ordinary code and can misuse its <c>yield</c>: call
/// it again after it answered false, call it after the loop is over, or swallow a panic of the body. Go checks each
/// with a state variable per loop and panics with a fixed text. This type is that variable, and its four members are
/// the four places Go's lowering reads and writes it, in order: <see cref="Enter"/> at the top of the body,
/// <see cref="Continue"/> or <see cref="Break"/> where the body ends, and <see cref="Exit"/> after <c>seq</c>
/// returns.
/// </para>
/// <para>
/// A value type on purpose: the converter declares one as a local where the loop stood, so a loop inside another
/// loop's body gets a new state each time round, as Go's does, and the body's lambda captures the local. Nothing
/// else may hold one: a copy would check a state the loop no longer writes. The members are therefore not
/// <c>readonly</c>, and the type is not a <c>ref struct</c>, which a lambda could not capture.
/// </para>
/// <para>
/// Not thread-safe, as Go's variable is not: a <c>seq</c> that calls <c>yield</c> from two goroutines at once has a
/// data race in Go too.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public struct RangeFuncState
{
    // Go's abi.RF_State values, renumbered so that a new state is ready (Go writes RF_READY before the call).
    private const byte Ready = 0;     // the body has not exited and is not running
    private const byte Done = 1;      // the body exited by break, return or a jump out of the loop
    private const byte Panic = 2;     // the body is running, or it panicked
    private const byte Exhausted = 3; // seq returned

    private byte m_state;

    /// <summary>
    /// The top of the loop body: panics as Go does when <c>seq</c> calls <c>yield</c> at a time it may not, and
    /// marks the body as running.
    /// </summary>
    public void Enter()
    {
        byte prior = m_state;
        m_state = Panic;

        switch (prior)
        {
            case Ready:
                return;
            case Done:
                throw RuntimeErrorPanic.RangeFunctionContinued();
            case Panic:
                throw RuntimeErrorPanic.RangeFunctionContinuedAfterPanic();
            default:
                throw RuntimeErrorPanic.RangeFunctionContinuedAfterExit();
        }
    }

    /// <summary>
    /// The body ran to its end or reached <c>continue</c>: <c>yield</c> answers true and may be called again.
    /// </summary>
    public bool Continue()
    {
        m_state = Ready;
        return true;
    }

    /// <summary>
    /// The body left the loop: <c>yield</c> answers false and must not be called again.
    /// </summary>
    public bool Break()
    {
        m_state = Done;
        return false;
    }

    /// <summary>
    /// After <c>seq</c> returns: panics as Go does when the body panicked and <c>seq</c> recovered the panic
    /// without resuming it, and marks the loop as over.
    /// </summary>
    public void Exit()
    {
        if (m_state == Panic)
            throw RuntimeErrorPanic.RangeFunctionMissingPanic();

        m_state = Exhausted;
    }
}
