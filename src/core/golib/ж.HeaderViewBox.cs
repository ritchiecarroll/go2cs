// ж.HeaderViewBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System.Threading;

namespace go.golib;

/// <summary>
/// The pointer to the header of a variable, <c>(*eface)(unsafe.Pointer(&amp;i))</c>: the words are not in memory here, so
/// the box builds them from the variable and keeps them in one place, where a store through the pointer lands too.
/// </summary>
/// <remarks>
/// <para>
/// A read is a read. Go loads the words, and any number of goroutines may load them at once: xsync's MapOf reads
/// <c>i.typ</c> of one key's header in every goroutine that hashes the key. So the words are written only when the variable is
/// no longer what they were built from, and a reader that finds them current writes nothing and takes no lock.
/// </para>
/// <para>
/// The first readers after a change of the variable build the words under the box's lock, one of them for all. The version is
/// odd while the words are current; it is even before the first read, after a store and while they are written. A reader takes
/// what it saw only when the version was odd before and is the same after, so it never judges a half written header, neither
/// as the variable's words nor as a store that nothing committed.
/// </para>
/// </remarks>
internal abstract class HeaderViewBox<TDst> : ж<TDst>
{
    /// <summary>The words handed out through <see cref="Value"/>, by reference.</summary>
    protected TDst m_value = default!;

    private int m_version;

    public sealed override ref TDst Value
    {
        get
        {
            int version = Volatile.Read(ref m_version);

            if ((version & 1) != 0 && IsCurrent())
            {
                Volatile.ReadBarrier();

                if (version == m_version)
                {
                    HandedOut();
                    return ref m_value;
                }
            }

            Refresh();
            HandedOut();
            return ref m_value;
        }
    }

    public sealed override ref TDst ValueSlot => ref Value;

    /// <summary>
    /// Whether the variable is still what <see cref="m_value"/> was built from, and <see cref="m_value"/> what was handed out.
    /// Another reader may be writing both: the answer is then dropped, so it must not write, and must not throw on a mixture.
    /// </summary>
    protected abstract bool IsCurrent();

    /// <summary>Builds <see cref="m_value"/> from the variable, after refusing a store that nothing committed. The lock is held.</summary>
    protected abstract void Build();

    /// <summary>What a read owes its own goroutine, whether it built the words or found them.</summary>
    protected virtual void HandedOut()
    {
    }

    /// <summary>
    /// Builds the words of a new view, which only the goroutine that makes it has: no lock, for a view that a program reads
    /// once and drops, <c>*(*string)(unsafe.Pointer(&amp;b))</c>.
    /// </summary>
    protected void BuildFirst()
    {
        Build();
        m_version = 1;
    }

    /// <summary>After a store: the next read builds the words again.</summary>
    protected void Stale()
    {
        if ((m_version & 1) != 0)
            m_version++;
    }

    /// <summary>Builds the words, unless another reader has just built them.</summary>
    protected void Refresh()
    {
        lock (this)
        {
            if ((m_version & 1) != 0 && IsCurrent())
                return;

            Stale();
            Volatile.WriteBarrier();
            Build();
            Volatile.Write(ref m_version, m_version + 1);
        }
    }
}
