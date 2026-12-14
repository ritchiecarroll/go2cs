// GoDeferredRegistrations.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Threading;

namespace go;

/// <summary>
/// The registrations one golib registry is handed by the module initializers go2cs-gen emits, held until that
/// registry MISSES: a lookup that finds nothing runs the registrations deferred so far that could answer it, then
/// looks again.
/// </summary>
/// <remarks>
/// <para>
/// WHY (startup, COORD's ruling of 2026-10-21). Each registry below is read only through a lookup, and a lookup that
/// misses is the only place a registration can be observed. Run eagerly, the registrations JIT-compiled before
/// <c>main</c> a module initializer per needy struct and per pointer adapter, every opener's delegate, and the
/// operations every escaping container names. Deferred, a package's module initializer compiles one call that queues
/// its registration method, and a program that never misses compiles none of them. Measured on PerfStartup
/// (2026-10-22, win-x64 JIT, median of 9 interleaved runs): 4,402 -> 3,188 methods compiled at startup, 706 -> 627 ms
/// wall, against 597 ms on master before the Go 1.26 hop.
/// </para>
/// <para>
/// WHICH registrations a miss runs (2026-11-29, G, docs/phase4/DESIGN-type-registry-reach.md section 5.1). A
/// registration names the types it registers in C#, so its assembly either declares each of them or references the
/// assembly that does. A miss therefore runs only the queued registrations of assemblies that can NAME every converted
/// type in its key (<see cref="RunFor"/>); no other queued registration can answer it. Before, the first miss ran every
/// registration of every loaded assembly: typescript-go-cs's checkdemo compiled and ran 675 registration methods at
/// its first adapter miss, and with the key rule 32 (start-up 3,712 -> 3,580 ms, -3.6% beyond an A/A of -0.5%, 20
/// rotated rounds; PerfStartup, which never misses, unchanged). Framework assemblies are left out of the key, since
/// facades and type forwarding hide where their types live and every converted assembly references the framework.
/// The rule's premise is that no converted assembly forwards a type: the assembly that defines a converted type is
/// the one a registration's metadata references to name it. A registration whose assembly cannot be read, and any
/// registration golib itself queues, always runs; a type whose assembly cannot be read is left out of a key.
/// </para>
/// <para>
/// A miss the queue cannot answer (P3's review, 2026-11-29) is remembered per key until the next registration is
/// queued, so a lookup that keeps missing, such as the zero of a generic needy struct (which no factory registers),
/// scans the queue once, not on every call.
/// </para>
/// <para>
/// Native AOT is unchanged: it keeps no assembly references (GetReferencedAssemblies is not supported), so there a miss
/// runs every queued registration, as before the key rule. Those are compiled ahead of time, so the full run costs no
/// JIT, the cost the key rule removes. An assembly loaded after a run queues its own, and the next miss runs those that
/// can answer it.
/// </para>
/// <para>
/// The queues live on this class rather than on their registries so that queueing does not run a registry's static
/// constructor (<see cref="GoTypeOps"/> registers the builtins in its own).
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoDeferredRegistrations
{
    /// <summary>The doors of <see cref="go.NativeArrayOpeners"/>, run on a native array no door is open for.</summary>
    public static readonly GoDeferredRegistrations NativeArrayOpeners = new();

    /// <summary>The factories of <see cref="GoZeroFactory{T}"/>, run on a constructed zero no factory is set for.</summary>
    public static readonly GoDeferredRegistrations ZeroFactories = new();

    /// <summary>The adapters of <see cref="AdapterRegistry"/>, run on a (box, interface) pair no adapter is found for.</summary>
    public static readonly GoDeferredRegistrations Adapters = new();

    /// <summary>
    /// The escape registries: the escaping containers' operations of <see cref="go.GoTypeOps"/> and the variadic trampolines
    /// of GoReflect.VariadicRegistry.cs, run on a type no operations are found for or a variadic family none are found for.
    /// </summary>
    public static readonly GoDeferredRegistrations EscapeRegistry = new();

    /// <summary>
    /// The header types of <see cref="go.golib.SliceHeaderViewRegistrations"/>, run on a slice read through a pointer to a
    /// struct no header view is registered for.
    /// </summary>
    public static readonly GoDeferredRegistrations SliceHeaderViews = new();

    private static readonly Assembly s_golib = typeof(GoDeferredRegistrations).Assembly;
    private static readonly string? s_golibName = s_golib.GetName().Name;

    // Whether this runtime can read an assembly's references. Native AOT cannot (PlatformNotSupportedException, or an
    // empty list); there a miss runs the whole queue, and no registration's assembly is asked for.
    private static readonly bool s_keyed = ReferencesReadable();

    // Per assembly, read once: its simple name, the simple names of the assemblies its metadata references, and whether
    // it is converted code. Weak, so an assembly of a collectible load context is not kept alive by this table.
    private static readonly ConditionalWeakTable<Assembly, AssemblyFacts> s_facts = new();

    // Why reading references is sound under trimming (IL2026: the trimmer may drop an assembly reference no kept code
    // uses).
    private const string KeptReferences =
        "A registration that names a type uses it, so the trimmer keeps its reference to that type's assembly. An " +
        "assembly whose golib reference is trimmed leaves the key, and a smaller key runs more registrations, never fewer.";

    private readonly object m_lock = new();

    // The queue, in queuing order, with each registration's assembly beside it (null: unknown, so it always runs). A
    // registration that has run is nulled in place, so a run that re-enters, or a keyed run inside a full one, skips it.
    private readonly List<Action?> m_pending = [];
    private readonly List<Assembly?> m_owners = [];
    private int m_next;
    private int m_remaining;

    // How many runs of this queue are in progress on the thread that holds m_lock: a registration that misses again
    // re-enters. Only the outermost run resets the queue or remembers a miss.
    private int m_depth;

    // Registrations queued so far, ever. A remembered miss holds the count it was scanned at.
    private long m_deferred;

    private volatile bool m_hasPending;

    // Whether any registration of this queue has started: set before it runs, so one that registers and then throws
    // counts. Once one has, a caller whose lookup missed may have missed what it registered.
    private volatile bool m_ran;

    // Per miss key (the first type, then the second or typeof(void)): the m_deferred at which no queued registration
    // could name it. Weak in the first type only: the second (an interface, for Adapters) is held while its first
    // lives, so a collectible second outlives its load context only as long as a first type it was missed with.
    private readonly ConditionalWeakTable<Type, ConcurrentDictionary<Type, long>> m_unanswerable = new();

    private GoDeferredRegistrations()
    {
    }

    /// <summary>Queues <paramref name="register"/> to run on a miss it can answer.</summary>
    public void Defer(Action register)
    {
        Assembly? owner = s_keyed ? OwnerOf(register) : null;

        lock (m_lock)
        {
            m_pending.Add(register);
            m_owners.Add(owner);
            m_remaining++;
            m_deferred++;
            m_hasPending = true;
        }
    }

    /// <summary>
    /// Runs every registration queued so far, each once. Answers <c>true</c> when the caller should look again: this
    /// call took the queue, or a registration of this queue has run before. <c>false</c> means nothing was ever
    /// registered through this queue, so the miss stands.
    /// </summary>
    /// <remarks>
    /// A caller that finds another thread running the queue waits for it, so a <c>true</c> answer always follows every
    /// registration queued before the call. Re-entrant: a registration that itself queues or misses continues this
    /// same run.
    /// </remarks>
    internal bool Run()
    {
        if (!m_hasPending)
            return m_ran;

        lock (m_lock)
        {
            m_depth++;

            try
            {
                while (m_next < m_pending.Count)
                {
                    Action? register = m_pending[m_next];
                    m_pending[m_next++] = null;

                    if (register is null)
                        continue;

                    m_remaining--;
                    m_ran = true;
                    register();
                }
            }
            finally
            {
                m_depth--;
            }

            if (m_depth == 0)
                Reset();
        }

        return true;
    }

    /// <summary>
    /// Runs, each once, the registrations queued so far whose assembly can name every converted type in a miss's key:
    /// <paramref name="first"/> and, when given, <paramref name="second"/>. Answers <c>true</c> when the caller should
    /// look again: this call took the queue (whether it ran a registration or waited for another thread's run, which
    /// may have registered the answer), or a registration of this queue has run before (the caller's lookup may have
    /// come before it). <c>false</c> means nothing was ever registered through this queue, so the miss stands.
    /// </summary>
    /// <remarks>
    /// The same waiting and re-entrancy as <see cref="Run"/>: a <c>true</c> answer follows every registration queued
    /// before the call that could answer it, which is every registration a full run would have added for this key. A
    /// key no queued registration can name is remembered until the next <see cref="Defer"/>, and a miss on it skips the
    /// scan: it is remembered only by an outermost run, when no registration of this queue is running, so every
    /// registration that could have answered it has finished.
    /// </remarks>
    internal bool RunFor(Type first, Type? second = null)
    {
        if (!m_hasPending)
            return m_ran;

        if (!s_keyed)
            return Run();

        Type other = second ?? typeof(void);

        if (m_unanswerable.TryGetValue(first, out ConcurrentDictionary<Type, long>? seconds) &&
            seconds.TryGetValue(other, out long scannedAt) && scannedAt == Volatile.Read(ref m_deferred))
            return m_ran;

        HashSet<Assembly> key = [];
        AddConverted(first, key);

        if (second is not null)
            AddConverted(second, key);

        lock (m_lock)
        {
            m_depth++;

            try
            {
                // By index, re-reading the count: a registration that queues more appends to this list, and one that is
                // run by a nested call is nulled before this loop reaches it.
                for (int i = 0; i < m_pending.Count; i++)
                {
                    Action? register = m_pending[i];

                    if (register is null || !CanName(m_owners[i], key))
                        continue;

                    m_pending[i] = null;
                    m_remaining--;
                    m_ran = true;
                    register();
                }
            }
            finally
            {
                m_depth--;
            }

            if (m_depth == 0)
            {
                // The loop reached every entry, appended ones included, so nothing queued now can name this key.
                m_unanswerable.GetOrCreateValue(first)[other] = m_deferred;

                if (m_remaining == 0)
                    Reset();
            }
        }

        return true;
    }

    private void Reset()
    {
        m_pending.Clear();
        m_owners.Clear();
        m_next = 0;
        m_remaining = 0;
        m_hasPending = false;
    }

    // The assembly a registration was compiled in, or null when the runtime cannot say (a delegate whose target has no
    // reflection metadata under Native AOT), which makes it run on every miss, as before.
    private static Assembly? OwnerOf(Action register)
    {
        try
        {
            return register.Method.Module.Assembly;
        }
        catch (NotSupportedException)
        {
            return null;
        }
    }

    [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = KeptReferences)]
    private static bool ReferencesReadable()
    {
        try
        {
            return s_golib.GetReferencedAssemblies().Length > 0;
        }
        catch (NotSupportedException)
        {
            return false;
        }
    }

    // Whether a registration of owner's could name every assembly in key. golib's own registrations, and those of an
    // unknown assembly, always could. By the premise above, naming a type means referencing the assembly that defines it.
    private static bool CanName(Assembly? owner, HashSet<Assembly> key)
    {
        if (owner is null || owner == s_golib)
            return true;

        AssemblyFacts? facts = null;

        foreach (Assembly assembly in key)
        {
            if (assembly == owner)
                continue;

            facts ??= FactsOf(owner);

            if (!facts.Readable)
                return true;

            if (FactsOf(assembly).Name is not { } name || !facts.References.Contains(name))
                return false;
        }

        return true;
    }

    // The converted-code assemblies a type's name spells: its definition's and every type argument's, through arrays,
    // pointers and by-refs.
    private static void AddConverted(Type type, HashSet<Assembly> key)
    {
        while (type.HasElementType)
            type = type.GetElementType()!;

        if (type.IsGenericParameter)
            return;

        if (type.IsConstructedGenericType)
        {
            foreach (Type argument in type.GenericTypeArguments)
                AddConverted(argument, key);

            type = type.GetGenericTypeDefinition();
        }

        if (FactsOf(type.Assembly).Converted)
            key.Add(type.Assembly);
    }

    private static AssemblyFacts FactsOf(Assembly assembly) =>
        s_facts.GetValue(assembly, static candidate => new AssemblyFacts(candidate));

    // What the key rule reads of one assembly, fixed for its lifetime.
    private sealed class AssemblyFacts
    {
        public readonly string? Name;
        public readonly HashSet<string> References = new(StringComparer.Ordinal);

        // golib, or an assembly that references golib.
        public readonly bool Converted;

        // Whether its name and references could be read. One that cannot (P3's review, 2026-11-29) is blind: as an
        // owner its registrations always run, and its types are left out of a key, as if not converted. Either way a
        // miss runs more registrations, never fewer, and the caller's lookup never throws for it.
        public readonly bool Readable;

        [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = KeptReferences)]
        public AssemblyFacts(Assembly assembly)
        {
            try
            {
                Name = assembly.GetName().Name;

                foreach (AssemblyName reference in assembly.GetReferencedAssemblies())
                {
                    if (reference.Name is { } name)
                        References.Add(name);
                }
            }
            catch (Exception)
            {
                Name = null;
                References.Clear();
                return;
            }

            Readable = true;
            Converted = assembly == s_golib || s_golibName is not null && References.Contains(s_golibName);
        }
    }
}
