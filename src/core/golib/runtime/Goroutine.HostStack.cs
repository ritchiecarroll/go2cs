// Goroutine.HostStack.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Threading;

namespace go.golib;

// ---- The Go frames a host stands in for ----
//
// The CLR walks the calling thread only, so a traceback of every goroutine has no frames for the others. A host that
// runs Go code from its own C# does know some of them: the test host starts a test's goroutine where Go calls
// testing.tRunner, and waits for a subtest where Go waits in testing.(*T).Run. It publishes those frames here, on the
// goroutine's own thread, and runtime's traceback prints them for the goroutine when another one asks. Leak checkers read
// them: grpc's grpctest drops a goroutine whose block holds `testing.tRunner(`, and go.uber.org/goleak one whose first
// function is testing.(*T).Run and whose state begins with "chan receive".
public sealed partial class Goroutine
{
    // Written by this goroutine's own thread (HostStackScope), read by the thread that renders a traceback.
    private HostStack? m_hostStack;

    internal HostStack? HostFrames => Volatile.Read(ref m_hostStack);

    /// <summary>
    /// Publishes, for the calling goroutine and until the returned scope is disposed, that the host stands where Go is in
    /// <paramref name="frames"/> (innermost first), above the frames already published.
    /// </summary>
    /// <param name="waiting">What Go waits for in the innermost frame, or <see cref="WaitReason.Zero"/> when it runs.</param>
    /// <param name="frames">The Go frames.</param>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static HostStackScope StandIn(WaitReason waiting, params GoStackRootAttribute[] frames)
    {
        if (t_current is not { } goroutine)
            return default;

        HostStack? outer = goroutine.m_hostStack;
        Volatile.Write(ref goroutine.m_hostStack, new HostStack(waiting, frames, outer));

        return new HostStackScope(goroutine, outer);
    }

    internal sealed record HostStack(WaitReason Waiting, GoStackRootAttribute[] Frames, HostStack? Outer);

    /// <summary>The lifetime of one <see cref="StandIn"/>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public readonly struct HostStackScope : IDisposable
    {
        private readonly Goroutine? m_goroutine;
        private readonly HostStack? m_outer;

        internal HostStackScope(Goroutine goroutine, HostStack? outer)
        {
            m_goroutine = goroutine;
            m_outer = outer;
        }

        /// <summary>Restores the frames published before.</summary>
        public void Dispose()
        {
            if (m_goroutine is not null)
                Volatile.Write(ref m_goroutine.m_hostStack, m_outer);
        }
    }
}
