// ж.PointerTokens.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Threading;
using go.golib;

namespace go;

// ---------------------------------------------------------------------------------------------
// POINTER TOKEN RECOVERY — making `unsafe.Pointer` round-trip for a MANAGED pointer.
// ---------------------------------------------------------------------------------------------
//
// A Go pointer to managed storage has no machine address to report, so every projection of one to
// a scalar — `uintptr(unsafe.Pointer(p))`, `reflect.Value.Pointer`, `reflect.Value.UnsafePointer` —
// answers with a stable ORDER TOKEN instead (see INilPointer.PointerOrderToken, whose own remarks
// say plainly that tokens "are order keys, never an identity substitute").
//
// That contract is sufficient for every consumer that only ORDERS or NIL-TESTS the result — fmt's
// `%p`, internal/fmtsort's map-key ordering — and it was written for exactly those. It is NOT
// sufficient for the other direction Go permits: converting the scalar back to a pointer and
// dereferencing it.
//
//     ps := (*bool)(v.FieldByName(name).Addr().UnsafePointer())   // go/types check_test.go:345
//     *ps = true
//
// Emitted, that is `(ж<bool>)(uintptr)(…)` followed by a `.Value` store — and the uintptr operator
// builds a NATIVE-address box over whatever number it was handed. Storing a bool at the numeric
// value of an order token writes to an arbitrary address: an access violation when the page is not
// mapped, and silent heap corruption when it is. It killed `go/types`' converted test host outright
// at the first test that reaches the idiom (TestCheck/blank.go), 542 verdicts behind it.
//
// The information needed to do better is never actually lost — `reflect.Value.Addr` surfaces the
// real aliasing ж box, and only the projection to a scalar discards it. So this table remembers the
// association the projection drops: the token that was handed out, and the box it named. The uintptr
// operator consults it FIRST, and a token that came from here recovers its own box and aliases the
// original storage exactly as Go's pointer would. Anything else keeps the pre-existing native-address
// route, unchanged.
//
// WHY THE TOKEN VALUE IS NOT CHANGED. The obvious alternative — mint handles from a reserved numeric
// range so a token is self-identifying — would also change what `%p` prints and what order pointer-
// keyed maps print in, because those read the very same token. Keeping the value byte-identical and
// carrying the association out of band costs one dictionary probe on a conversion that was already
// building an object, and leaves every existing observable untouched.
//
// COLLISION. A real machine address that numerically equals a live token would resolve to that
// token's box instead of the address. The window is remote in practice — the table only ever holds
// tokens that a reflect projection actually handed out, which is a handful — and the resolution is
// verified against the box's own current token before it is used, so a stale or reused entry can
// never answer. Where it did collide, the effect is a managed access in place of a wild one, i.e. it
// fails safe relative to the behavior this replaces.
//
// LIFETIME. Entries are weak: this table must never be the reason a box stays alive, or every
// pointer fmt ever printed would leak. Dead entries are swept opportunistically as the table grows.
//
// PUBLIC because the only party that mints these tokens is the hand-owned reflection bridge in the
// separate `reflect` assembly (reflect/value_impl.cs), the same way GoReflect is public for it. It is
// a runtime seam, not part of any Go surface.
[EditorBrowsable(EditorBrowsableState.Never)] public static class ManagedPointerTokens
{
    // minted opaque box → the referent box it stands for. What makes a MINTED opaque pointer behave
    // like the Go pointer it converts: holding the scalar-valued box keeps the referent reachable,
    // exactly as holding the real pointer would, so a boundary wrapper that resolves the token
    // mid-call can never lose a race against the collector — the emitted mint's referent is
    // otherwise reachable only through a local the JIT is free to retire before the call it feeds.
    // ConditionalWeakTable so the tie is exactly the minted box's own lifetime: when nothing holds
    // the mint, the referent is again governed by its own reachability alone, and the weak Register
    // entry beside it dies with the referent as designed.
    private static readonly ConditionalWeakTable<object, object> s_mintedReferents = new();

    // derived reinterpret box → the SOURCE box it was reinterpreted from, for the one class the
    // address-keyed table above provably cannot serve: a pointee that carries managed references
    // has no pinnable storage, so no provenance entry can ever validate on read and the scalar is
    // not an address a moment later either. Keyed on the DERIVED BOX rather than on a number, so
    // there is nothing to validate and nothing to go stale; ConditionalWeakTable so the tie is
    // exactly the derived pointer's own lifetime, the same lifetime doctrine as s_mintedReferents.
    // Written only from PointerExtensions.Reinterpret's unpinnable arm — see the rationale there.
    private static readonly ConditionalWeakTable<object, object> s_reinterpretSources = new();

    // token → the box that token named. WeakReference so a remembered pointer is still collectable.
    //
    // CONCURRENT, and read WITHOUT a lock, because Resolve sits on the `uintptr → ж<T>` conversion
    // operator — 875 emitted call sites across the corpus, 54 of them in the syscall wrappers. A
    // global lock there would serialize goroutines through a conversion that is otherwise free.
    private static readonly ConcurrentDictionary<nuint, WeakReference<object>> s_table = new();

    // The numbers above that C memory alone answered for (INativeRooted.IsInCMemory). Such an address stays what it is when
    // the last pointer to it is collected, where a Go value's may name something else by then (Resolve's `collected`). A
    // number is here only while the table holds it, and leaves when a Go value registers it.
    private static readonly ConcurrentDictionary<nuint, byte> s_inCMemory = new();
    private static volatile bool s_anyInCMemory;

    // A number the table held for something else, whose box may be dead, is not taken for C memory's: a pointer made from a
    // bare number (`(*T)(unsafe.Pointer(n))`) says it is over C memory and may be over a Go value that moved.
    private static void RememberCMemory(nuint number, object box, bool added)
    {
        if (box is INativeRooted { IsInCMemory: true })
        {
            if (added)
            {
                s_inCMemory[number] = 0;
                s_anyInCMemory = true;
            }
        }
        else if (s_anyInCMemory)
        {
            s_inCMemory.TryRemove(number, out _);
        }

        GC.KeepAlive(box);
    }

    // Removes an entry whose box is dead, by COMPARE, and answers whether it was C memory's.
    private static bool RemoveDead(nuint number, WeakReference<object> weak)
    {
        bool inCMemory = s_anyInCMemory && s_inCMemory.ContainsKey(number);

        if (s_table.TryRemove(new System.Collections.Generic.KeyValuePair<nuint, WeakReference<object>>(number, weak)))
        {
            Interlocked.Decrement(ref s_count);

            if (inCMemory)
                s_inCMemory.TryRemove(number, out _);
        }

        return inCMemory;
    }

    // A DELEGATE's token is derived from its TARGET METHOD rather than from the delegate instance
    // (see reflect's reflectPointerToken), which is what makes two method values of one method share
    // an identity the way Go's shared trampoline does. That collapse has one consequence this table
    // must answer: two delegates now share ONE slot above, and the slot holds a WEAK reference, so a
    // collected delegate can leave a live token resolving to nothing. Before the collapse each
    // delegate owned its own token and that could not happen.
    //
    // The remedy is not to strengthen the weak reference — it is to REMOVE the dependency. A
    // delegate token's only consumer wants the function's NAME (runtime.FuncForPC(fn.Pointer()).Name(),
    // which reflect's own abi_test.go uses to name every subtest), and the name is derivable from the
    // METHOD alone. So the method is remembered STRONGLY here, keyed by the same token.
    //
    // Two claims justify the strong hold beside a deliberately weak table. ONE IS MEASURED AND ONE
    // IS NOT, and an earlier revision of this comment asserted both:
    //
    //   BOUNDED BY DISTINCT METHODS — MEASURED. reflect's Method(i) tokens are per-METHOD, not
    //   per-call and not per-receiver: two receivers of one method token equally, the same method
    //   read twice tokens equally, and two different methods do not (0x22ea15d vs 0x3de9d2d,
    //   arm12, Release+TC0, reproduced across separate processes). So this map takes ONE entry per
    //   distinct method however many func values are minted — strictly smaller than what the weak
    //   table above held before the collapse.
    //
    //   "ADDS NO LIFETIME THAT WAS NOT ALREADY THERE" — WITHDRAWN, and it was wrong on the case
    //   this code exists for. It holds for an ordinary MethodInfo, which the runtime does keep
    //   forever; it does NOT hold for a DynamicMethod, which is collectible — and reflect's own
    //   Method(i) builds its func values as dynamic methods, the very fact that forced the
    //   MethodInfo-object identity a few lines up (MethodHandle throws for them). A strong entry
    //   therefore PINS a dynamic method that would otherwise be collectable.
    //
    // The honest position is bounded-but-pinning: a fixed cost proportional to distinct reflected
    // methods, not a growing one. That is a real cost and it is affordable; it is not "free", which
    // is what this comment used to say.
    private static readonly ConcurrentDictionary<nuint, System.Reflection.MethodBase> s_delegateMethods = new();

    /// <summary>
    /// The target method a delegate token was minted from, or <c>null</c> if this token never named a
    /// delegate. Survives collection of every delegate that shared the token, which is the whole point.
    /// </summary>
    public static System.Reflection.MethodBase? ResolveDelegateMethod(nuint token) =>
        token != 0 && s_delegateMethods.TryGetValue(token, out System.Reflection.MethodBase? method) ? method : null;

    // A Go METHOD VALUE (`t.M`, the receiver bound) and the METHOD EXPRESSION (`T.M`) invoke one C#
    // method, but Go gives them two functions: every method value of T.M runs through ONE `-fm`
    // wrapper (main.T.M-fm), whose pc differs from T.M's own. So a bound delegate tokens by a per-METHOD
    // key object rather than by the MethodInfo itself -- still one token per method however many
    // receivers bind it, which is the collapse Go performs, and a different token from the expression.
    //
    // In this host a method value is a delegate whose receiver is its TARGET: a static extension
    // method closed over its first argument (a Go method with its receiver bound), or an instance
    // method on a Go type (a generated interface implementation, i.e. a method value taken through an
    // interface). Neither is a function literal (a compiler-generated method, named `<...>`), whose
    // target is its closure, nor a reflect Value.Method(i) func (a DynamicMethod, with no declaring
    // type), which keeps the per-method token reflect's TestMethodValue asserts.
    private static readonly ConcurrentDictionary<System.Reflection.MethodInfo, object> s_methodValueKeys = new();
    private static readonly ConcurrentDictionary<nuint, byte> s_methodValueTokens = new();

    /// <summary>True when <paramref name="d"/> is a Go method value: a method with its receiver bound.</summary>
    public static bool IsMethodValue(Delegate d) =>
        golib.GoFuncPair.Underlying(d) is { Target: not null } underlying &&
        underlying.Method is { DeclaringType: not null } method &&
        method.Name.Length > 0 && method.Name[0] != '<';

    // A VALUE-receiver method value is a lambda over a copy of the receiver, one at each place it is written, and so is a
    // method expression with no C# method to name (`I.M`). The converter marks each with the name of Go's one wrapper
    // (GoWrapperAttribute, `T.M-fm`, `I.M`). The name with its package, and the type arguments where the name does not say
    // it, is what those lambdas have in common, so it is their key.
    private static readonly ConcurrentDictionary<System.Reflection.MethodInfo, object?> s_wrapperKeys = new();
    private static readonly ConcurrentDictionary<(string Package, string Name, string? TypeArguments), object> s_wrapperNameKeys = new();

    /// <summary>
    /// The identity the lambda of a method value or a method expression tokens by, one object per wrapper of Go's, or
    /// <c>null</c> when <paramref name="method"/> is no such lambda or its name leaves the instantiation open.
    /// </summary>
    public static object? WrapperKey(System.Reflection.MethodInfo method)
    {
        // The name test keeps every other func value off the attribute read, and a DynamicMethod out of the table.
        if (method.DeclaringType is null || method.Name.Length == 0 || method.Name[0] != '<')
            return null;

        return s_wrapperKeys.GetOrAdd(method, static method =>
        {
            if (method.GetCustomAttributes(typeof(GoWrapperAttribute), inherit: false) is not [GoWrapperAttribute wrapper] ||
                wrapper.TypeArguments is null && wrapper.GoName.Contains("[...]", StringComparison.Ordinal))
                return null;

            Type packageClass = method.DeclaringType!;

            while (packageClass.DeclaringType is { } outer)
                packageClass = outer;

            string package = wrapper.PackagePath ?? GoReflect.GoPackageClassPath(packageClass);

            return s_wrapperNameKeys.GetOrAdd((package, wrapper.GoName, wrapper.TypeArguments), static _ => new object());
        });
    }

    /// <summary>The identity a method value of <paramref name="method"/> tokens by: one object per method.</summary>
    /// <remarks>
    /// A method promoted from an embedded field is the field type's: Go's <c>e.P</c> and <c>t.P</c> run through one wrapper,
    /// where go2cs-gen writes a forwarder for <c>e.P</c>.
    /// </remarks>
    public static object MethodValueKey(System.Reflection.MethodInfo method) =>
        s_methodValueKeys.GetOrAdd(GoReflect.PromotedMethod(method), static _ => new object());

    // Native AOT builds a new MethodInfo on every read of Delegate.Method, equal to the last one and a different object, so
    // a token of the object was a new number each time. The first one seen stands for the method there. The JIT runtime
    // answers one object per method, which is its own key, with no lookup. No DynamicMethod reaches the table: they need
    // dynamic code, and one must not be held (s_delegateMethods).
    private static readonly ConcurrentDictionary<System.Reflection.MethodInfo, System.Reflection.MethodInfo> s_methodKeys = new();

    /// <summary>The identity a func value of <paramref name="method"/> tokens by: one object per method.</summary>
    public static object MethodKey(System.Reflection.MethodInfo method) =>
        System.Runtime.CompilerServices.RuntimeFeature.IsDynamicCodeSupported ? method : s_methodKeys.GetOrAdd(method, method);

    /// <summary>True when <paramref name="token"/> was minted for a Go method value (its name takes `-fm`).</summary>
    public static bool IsMethodValueToken(nuint token) =>
        token != 0 && s_methodValueTokens.ContainsKey(token);

    // The overwhelmingly common case is a program that never asks reflect for a pointer's scalar
    // form at all, and it must not pay even a hash: an empty table answers from this one load.
    // Volatile because the writer is a different thread than the reader in the general case.
    //
    // The fast path is exact for the sequence that matters. A round trip PROJECTS a pointer and then
    // CONVERTS the scalar back on ONE thread — `(*bool)(v.Addr().UnsafePointer())` is a single
    // expression — so the registration always happens-before the resolution that depends on it. A
    // reader on some OTHER thread racing the very first registration may still see zero and take the
    // native-address route, which is exactly what it would have done before this table existed: the
    // fast path can lose a race it was never in a position to win.
    //
    // A RUNNING count, never ConcurrentDictionary.Count on a registration: Count takes EVERY bucket lock,
    // and the lock array grows with the table and never shrinks, so reading it per registration cost
    // ~14-15 us once a process had registered a few thousand pointers (i9 sizing, ledger 6e59daa04c).
    // It is EXACT once the writers settle: a registration increments it before it stores, and takes the
    // increment back when the store only OVERWROTE a key (Store says which); every removal that succeeds
    // decrements it after the key is gone, in Resolve and in Sweep alike. A compare-exchange re-sync in Sweep
    // used to stand in for those decrements; it failed whenever a registration landed during the walk, and the
    // count then kept every swept entry until the next collection (a darwin golib leg read 4,375 against a
    // table of a few hundred). Because adds count before they are visible and removals after they happen, the
    // count never reads BELOW the table, the one direction that matters: the `== 0` fast paths below can then
    // only answer "nothing registered" when no key is there to find. It can read above the table while a
    // registration is in flight. Non-volatile, written only through Interlocked and read through Volatile.Read.
    private static int s_count;

    // Guards Sweep alone — registration and resolution never take it. Sweeping is rare and its
    // cost is proportional to the table, so one sweeper at a time is the point, not a bottleneck.
    private static readonly object s_sweepLock = new();

    // Sweep dead entries when the table has grown by this much since the last sweep. The table is
    // expected to hold a handful of live entries; the threshold exists so a program that projects
    // many short-lived pointers cannot grow it without bound.
    internal const int SweepThreshold = 256;

    private static int s_sweepAt = SweepThreshold;

    /// <summary>
    /// The number of token registrations the table currently holds, live and not-yet-swept alike.
    /// Read by the registry's growth guard (GolibTests), which measures the bound the sweep policy
    /// claims — a claim about growth is a prediction until a run reads it.
    /// </summary>
    internal static int RegisteredCount => Volatile.Read(ref s_count);

    /// <summary>
    /// The table's EXACT size. <c>ConcurrentDictionary.Count</c> takes every bucket lock, so this is a
    /// test-only reading, never a hot path; nothing in the registry itself reads it.
    /// </summary>
    internal static int TableCount => s_table.Count;

    /// <summary>
    /// Visits every live registrant that is still pinned at the address it registered: READ ONLY, for the pin-extent
    /// index's backfill when a cgo package switches it on (runtime/PinExtents.cs). The table is not changed, and a dead or
    /// moved entry is passed by as Resolve would miss it.
    /// </summary>
    internal static void VisitPinnedRegistrants(Action<object> visit)
    {
        foreach ((nuint address, WeakReference<object> weak) in s_table)
        {
            if (weak.TryGetTarget(out object? box) && box is INilPointer pinned && pinned.IsPinnedAt(address))
                visit(box);
        }
    }

    /// <summary>
    /// The array a live registrant holds still around <paramref name="number"/>, as <see cref="PinnedRuns.Around"/> answers,
    /// or null. Reads the whole table: asked only for a number inside the collector's heap that nothing else answers.
    /// </summary>
    internal static PinnedRuns.HeldRun? PinnedAround(nuint number) =>
        PinnedBoxAround(number) is { } box ? PinnedRuns.HeldRun.Of(box, number) : null;

    /// <summary>The live registrant that holds still an array <paramref name="number"/> is in or at the end of, or null.</summary>
    internal static object? PinnedBoxAround(nuint number)
    {
        object? ending = null;

        foreach ((nuint address, WeakReference<object> weak) in s_table)
        {
            if (!weak.TryGetTarget(out object? box) || box is not INilPointer pinned || !pinned.IsPinnedAt(address) || !PinnedRuns.TryExtent(box, out nuint first, out nuint last))
                continue;

            if (first <= number && number < last)
                return box;

            if (number == last)
                ending ??= box;
        }

        return ending;
    }

    /// <summary>
    /// Remembers that <paramref name="token"/> was handed out as the scalar form of
    /// <paramref name="box"/>, so a conversion back to a pointer can recover it.
    /// </summary>
    /// <remarks>
    /// A zero token is the reserved nil form and is never registered. Re-registering a token simply
    /// refreshes it: two projections of one pointer produce one token, and a token whose box has
    /// been collected is free to be reused by whatever the runtime hands the same identity to next.
    /// </remarks>
    /// <summary>
    /// Whether <paramref name="number"/> is a token somebody did ARITHMETIC on — inside a live
    /// token's own 4 GiB block, but not a token itself.
    /// </summary>
    /// <remarks>
    /// A token is <c>AllocationBase(id)</c> = <c>id &lt;&lt; 32</c>: 4 GiB-aligned, low
    /// half zero, one block per source allocation. So `unsafe.Add(unsafe.Pointer(&amp;v), offset)` over a
    /// box with no pinnable storage produces base+offset — still inside the block, no longer a key.
    /// Before this existed the inbound conversion answered a native box over that number and the
    /// write through it took the process down with an ACCESS VIOLATION, uncatchable; reflect's
    /// TestIsZero went from 388 verdicts to 167 because the host stopped surviving to report.
    ///
    /// The test is deliberately the NARROWEST one that answers it, and every clause is load-bearing:
    /// the base must be REGISTERED (so a real address is never in scope), its box must still be
    /// ALIVE (so a recycled identity hash cannot make us refuse an honest address later), and the
    /// number must DIFFER from the base (an exact token that missed Resolve is a dead box, not
    /// arithmetic — that keeps its old native-box answer).
    /// </remarks>
    /// <summary>
    /// The two bits <c>ж&lt;T&gt;.AllocationBase</c> forces into every minted token, and the mask
    /// that reads them back. Declared here, together, because a door testing for a tag the mint no
    /// longer applies is worse than no door: the packing and the predicate move together or not at
    /// all. See DESIGN-token-value-tag-refusal.md, outcome B.
    /// </summary>
    internal const ulong TagBit  = 1UL << 63;
    internal const ulong TagMask = (1UL << 63) | (1UL << 47);

    /// <summary>
    /// The band of IDENTITY tokens: the number <c>reflect.Value.Pointer()</c> answers for a map, a
    /// slice, a func, a channel or any other object that is not a <c>ж&lt;T&gt;</c>, and that
    /// <c>InterfaceData</c> answers for an interface word. Census CENSUS-reflect-hash-tokens-go1.24.13.md,
    /// ruled as option 2 of its 2026-09-29 sizing.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A token is <c>IdentityBand | id | displacement</c>:
    /// </para>
    /// <code>
    ///     bit 63 | bit 62 | 61..48 id hi | bit 47 | 46..32 id lo | 31..0 displacement
    ///        1   |    1   |    14 bits   |    0   |    15 bits   |      32 bits
    /// </code>
    /// <list type="bullet">
    /// <item>Bit 63 set and bit 47 clear: <see cref="NamesNoUserMemory"/> and <see cref="IsTaggedToken"/>
    /// both hold, so a dereference refuses with the nil-dereference panic and memmove, memclr and
    /// the syscall doors refuse by name. Before, these were identity HASHES below 2^32 -- low USER
    /// addresses, where a dereference is a fatal access violation or a silent garbage read.</item>
    /// <item>Bit 62 set: disjoint from ж tokens, whose bit 62 is identity-hash bit 29, never set by
    /// the CLR's 26-bit hash (GolibTests guards it). Also disjoint from caller spans (bit 62 clear)
    /// and from synthetic PCs (at and above 0xFFFF_8000_0000_0000, which is above this band).</item>
    /// <item>The id is UNIQUE: minted once per object, in order, and never reused while the process
    /// lives, so two live objects never share a token. Identity hashes collide (measured: 2 among 10k
    /// live objects, 80 among 100k), and a program that keys a map on Pointer() -- gojq's allocator
    /// does, to decide whether it may mutate in place -- would then mistake one object for another.
    /// THE WRAP: the id is 29 bits, so after 2^29 (5.4e8) objects have been asked for a token the ids
    /// repeat, and an object asked first could share a token with one asked 2^29 asks later.</item>
    /// <item>The displacement is a within-object offset: a slice's <c>&amp;s[low]</c> is its storage's
    /// token plus <c>low * elemsize</c>, as in Go.</item>
    /// </list>
    /// <para>
    /// These tokens lie inside <c>GoSyntheticTextRange()</c> (runtime managed_impl.cs, [caller base,
    /// ulong.Max)). That is harmless: only the proto readers use that range, to map profile PCs,
    /// which never carry an identity token (G's review of the census, amendment (a)).
    /// </para>
    /// </remarks>
    public const ulong IdentityBand = 0xC000_0000_0000_0000;

    private static readonly ConditionalWeakTable<object, IdentityCell> s_identities = new();
    private static long s_lastIdentity;

    private sealed class IdentityCell(ulong id)
    {
        internal readonly ulong Id = id;

        // Of an array's storage (HeldArrays.cs): the place of element 0, 0 until it is asked; a pointer to the array in a
        // variable, once one is known, and its place; and whether the place of element 0 counts from that variable.
        internal nuint Place;
        internal HeldArrayPointer? Holder;
        internal nuint HolderPlace;
        internal bool Counted;

        // Of a storage of arrays: Go's size of one, plus 1.
        internal nuint Stride;
    }

    internal static nuint StrideOfStorage(object storage, object rows, Func<object, nuint> read)
    {
        IdentityCell cell = s_identities.GetValue(storage, static _ => new IdentityCell(NextIdentity()));

        if (cell.Stride == 0)
            cell.Stride = read(rows) + 1;

        return cell.Stride - 1;
    }

    /// <summary>
    /// The place of element 0 of an array's storage: that of the array in its variable, which <paramref name="array"/> points
    /// to, or the storage's own number where the first who asked knew no variable (HeldArrays.cs).
    /// </summary>
    internal static nuint PlaceOfStorage(object storage, object? array)
    {
        IdentityCell cell = s_identities.GetValue(storage, static _ => new IdentityCell(NextIdentity()));
        nuint place = Volatile.Read(ref cell.Place);

        // Or the pointer that told it last, whose place in its variable does not change: a program that asks in a loop.
        if (place != 0 && (array is null || ReferenceEquals(Volatile.Read(ref cell.Holder)?.Pointer, array)))
            return place;

        nuint known = storage is Array elements ? HeldArrays.PlaceIn(array, elements) : 0;

        if (place != 0 && (known == 0 || known == Volatile.Read(ref cell.HolderPlace)))
            return place;

        HeldArrayPointer? holder = known == 0 ? null : new HeldArrayPointer(array!);

        lock (cell)
        {
            if (known != 0)
            {
                cell.Holder = holder;
                Volatile.Write(ref cell.HolderPlace, known);
            }

            // A struct that moved, `return t`, took the storage along: it is part of the variable it was last reached through.
            if (cell.Place == 0 || known != 0 && cell.Counted)
            {
                cell.Counted = known != 0;
                Volatile.Write(ref cell.Place, known != 0 ? known : AllocationBaseOf(cell.Id));
            }

            return cell.Place;
        }
    }

    // The same where it was asked before, else 0.
    internal static nuint KnownPlaceOfStorage(object storage) =>
        s_identities.TryGetValue(storage, out IdentityCell? cell) ? Volatile.Read(ref cell.Place) : 0;

    /// <summary>
    /// The pointer to the array in a variable that a storage is of, or null where none is known or, <paramref name="counted"/>,
    /// where the storage's places do not count from that variable.
    /// </summary>
    internal static object? HolderOf(object storage, bool counted = true) =>
        s_identities.TryGetValue(storage, out IdentityCell? cell) && (cell.Counted || !counted) ? cell.Holder?.Pointer : null;

    // Whether a storage's places count from a variable, which may be gone since.
    internal static bool CountsFromVariable(object storage) => s_identities.TryGetValue(storage, out IdentityCell? cell) && cell.Counted;

    /// <summary>
    /// The one number a Go pointer projects to wherever a Go program can compare two projections: reflect's
    /// <c>Pointer</c> and <c>UnsafePointer</c>, and through them fmt's <c>%p</c>. It is the pointer's own
    /// <c>uintptr</c> conversion, the number <c>unsafe.Pointer(p)</c> carries, so Go's
    /// <c>fmt.Sprintf("%p", p) == fmt.Sprintf("%v", unsafe.Pointer(p))</c> holds: a native alias answers its address,
    /// a reference-free box its pinned address, and a reference-bearing box its order token, registered.
    /// </summary>
    /// <remarks>
    /// Two kinds keep their order token. An <c>unsafe.Pointer</c> value IS a number, and its token is that number: its own
    /// conversion would pin and answer the slot that holds it. And an interior reference into an allocation with no
    /// pinnable slot (<see cref="PointerStorage.Unpinnable"/>): its conversion answers an address that nothing holds
    /// still, so two reads of one pointer could differ after a collection, and identity (fmtsort, encoding/json's cycle
    /// detection, a map keyed on <c>Pointer()</c>) needs one answer for as long as the pointer lives.
    /// </remarks>
    public static nuint PointerNumber(INilPointer pointer) =>
        pointer is IUnsafePointer word ? word.WordNumber : pointer is IGoReflectBox { StorageKind: PointerStorage.Unpinnable } ? remembered(pointer, pointer.PointerOrderToken) : pointer.Number();

    /// <summary>
    /// The number of reflect's <c>UnsafeAddr</c>: the pointer's order token, and for an element of an array held inline, whose
    /// token is an address that holds only while something holds the variable still, its place in the variable.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static nuint PlaceNumber(INilPointer pointer) =>
        pointer is INativeIdentity { NativeIdentityOrZero: not 0 } and IFieldHolder { NumberIsItsPlace: true } ? pointer.Number() : remembered(pointer, pointer.PointerOrderToken);

    // A program moves such a number to another place in the variable, `v.UnsafeAddr() + 4`, which is found by the variable.
    private static nuint remembered(INilPointer pointer, nuint number)
    {
        if (IsTaggedToken(number) && pointer is IFieldHolder)
            FieldPlaces.RememberRoot(pointer);

        return number;
    }

    /// <summary>
    /// Whether <paramref name="number"/> lies in the identity band: bits 63 and 62 set, bit 47 clear.
    /// The one definition the disjointness guards over the other token spaces assert against.
    /// </summary>
    internal static bool IsIdentityToken(nuint number) => ((ulong)number & (IdentityBand | (1UL << 47))) == IdentityBand;

    /// <summary>
    /// <paramref name="value"/>'s identity token (see <see cref="IdentityBand"/>): the same number for
    /// the same object for as long as it lives, and a different number from every other live object.
    /// </summary>
    public static nuint IdentityToken(object value)
    {
        ulong id = IdentityOf(value);

        return unchecked((nuint)(IdentityBand | ((id >> 15 & 0x3FFF) << 48) | ((id & 0x7FFF) << 32)));
    }

    /// <summary>
    /// The number of the one machine word a Go map or channel value is, the pointer to its storage: 0 for nil, else the
    /// identity token of the map's store or the channel's core, whatever box or named wrapper <paramref name="value"/> is
    /// held in. Null for any other value.
    /// </summary>
    /// <remarks>
    /// ONE definition, because a Go program may compare any two of them: reflect's <c>Pointer</c> and
    /// <c>UnsafePointer</c>, the word loaded from a map variable (<c>*(*unsafe.Pointer)(unsafe.Pointer(&amp;m))</c>) and the
    /// Data word of an interface holding the map are one number in Go.
    /// </remarks>
    public static nuint? MapOrChanNumber(object? value)
    {
        if (value is not (IMap or IChannel))
            return null;

        if (GoReflect.IsNilGoValue(value))
            return 0;

        // A named map or channel type's value is a generated wrapper that holds golib's own.
        object held = GoReflect.TryUnwrapWrapperValue(value, out object? underlying) && underlying is IMap or IChannel ? underlying : value;

        return held is IChannel channel ? channel.PointerOrderToken : IdentityToken((held as IGoReflectMapFirstEntry)?.ReflectStore ?? held);
    }

    /// <summary>
    /// The number of the machine word of any Go value that is ONE word and no pointer: a map's or channel's
    /// (<see cref="MapOrChanNumber"/>), or a func's cookie. Null for any other value. The word loaded from a variable
    /// (<c>unsafe.Pointer.OfWordValue</c>) and an interface's Data word both ask it, so the two are one number, as in Go.
    /// </summary>
    public static nuint? OneWordNumber(object? value) => value is Delegate fn ? GoFuncCookie.Of(fn) : MapOrChanNumber(value);

    // Whether number is the word of the map or channel that source, a box over one, holds: the number an interface's Data
    // word carries beside its box (unsafe.Pointer.FromInterfaceWord), which names that box at offset 0. The number that
    // reflect gives a slice names the element beside it in the same way (IsElementWord).
    internal static bool IsHeldWord(object? source, nuint number) =>
        IsIdentityToken(number) && (IsElementWord(source, number) || source is IGoReflectPointer box && MapOrChanNumber(box.ReadReflectSlot()) == number);

    // The number of a slice or string, reflect's Value.Pointer: the order token of the element it starts at, in the identity
    // band. The band tells it from the number of a pointer variable or a field, which reflect.NewAt refuses where nothing holds
    // the variable any more. An element with no token (native memory, the zerobase) answers its address.
    internal static nuint ElementWord(INilPointer element) =>
        element.PointerOrderToken is var token && IsTaggedToken(token) ? token | (nuint)IdentityBand : token;

    // Whether number is the ElementWord of source.
    internal static bool IsElementWord(object? source, nuint number) =>
        IsIdentityToken(number) && source is INilPointer element and not IUnsafePointer && ElementWord(element) == number;

    // The element that number, an ElementWord or one stepped from it, names in a slice's or a string's storage, and the bytes
    // left inside that element. Null where the storage is not known, or is collected.
    internal static object? ElementOfWord(nuint number, out nuint inside) =>
        ElementStorages.Element(orderTokenOfWord(number), out inside);

    private static nuint orderTokenOfWord(nuint number) => number & ~(nuint)(IdentityBand & ~TagBit);

    // The next id of the ONE id space identity tokens and ж tokens share: 29 bits, never 0.
    internal static ulong NextIdentity()
    {
        ulong id;

        do
            id = (ulong)Interlocked.Increment(ref s_lastIdentity) & 0x1FFF_FFFF;
        while (id == 0);

        return id;
    }

    // An object's id, minted on the first ask and held for its life by the identity table.
    internal static ulong IdentityOf(object value) =>
        s_identities.GetValue(value, static _ => new IdentityCell(NextIdentity())).Id;

    // The base of every ж token over the allocation with this id (the packing ж<T>.AllocationBase documents): ONE
    // definition, so the element-stride step (ElementStorages) recomputes exactly the base the tokens carry.
    internal static nuint AllocationBaseOf(ulong id) =>
        unchecked((nuint)(TagBit | ((id >> 15 & 0x3FFF) << 48) | ((id & 0x7FFF) << 32)));

    // The id of the allocation a ж token's base names: a box's own (IAllocationIdentity), else the
    // object's table id.
    internal static ulong AllocationIdOf(object source) =>
        source is IAllocationIdentity allocation ? allocation.AllocationId : IdentityOf(source);

    /// <summary>
    /// Whether <paramref name="address"/> lies where no user-mode memory can exist on any address
    /// space this corpus runs on: bit 63 set. A raw read or write there must never reach the hardware.
    /// </summary>
    /// <remarks>
    /// <para>
    /// WHY IT EXISTS. Every number this runtime MINTS in place of an address has bit 63 set: caller
    /// tokens (runtime.Caller's PCs, from 0x8000_8000_0000_0000), order tokens (<see cref="TagBit"/>,
    /// live or dead), and synthetic function PCs (<see cref="GoSyntheticPC"/>, from
    /// 0xFFFF_8000_0000_0000). A native box or native slice view over one of them, dereferenced, faults
    /// in hardware, and HOW that fault surfaces is platform-dependent and was measured (a standalone
    /// probe reading one byte in a child process, 2026-09-27):
    /// </para>
    /// <list type="bullet">
    /// <item>Non-canonical x64 (caller and order tokens) raises #GP. Linux reports it at address 0,
    /// so the CLR throws a catchable NullReferenceException; Windows reports the real address, so it
    /// is a FATAL AccessViolationException that ends the host.</item>
    /// <item>Canonical kernel-half (synthetic PCs) and unmapped user addresses are fatal on both.</item>
    /// <item>Only the null page (below 64 KiB) is caught on both.</item>
    /// </list>
    /// <para>
    /// runtime's TestFunctionAlignmentTraceback reads the byte before a caller token and took the
    /// Windows test host down, blanking every later verdict of the row (TRAIN C's caller-PC spans,
    /// 96ce90f997). Refusing here gives every platform linux's answer, a caught nil-dereference
    /// panic, for the whole minted class at once.
    /// </para>
    /// <para>
    /// THE THRESHOLD, per address space. It is bit 63, not 2^47, because 2^47 would refuse real
    /// memory on arm64.
    /// </para>
    /// <list type="bullet">
    /// <item>x64 Windows: user space ends below 2^47 (0x0000_7FFF_FFFF_FFFF).</item>
    /// <item>x64 Linux: user space is below 2^47 with 4-level paging. With LA57 (5-level) it can reach
    /// 2^56, but the kernel hands out addresses above 2^47 only to an mmap that asks for one with an
    /// explicit high hint, which the CLR never does. Either way it is below 2^63.</item>
    /// <item>arm64 Linux: user space is TTBR0, below 2^48 with 48-bit VA. mmap regions really do sit
    /// near 0x0000_FFFF_xxxx_xxxx, above 2^47, and that is why 2^47 is wrong there. 52-bit VA (LVA)
    /// raises the ceiling to 2^52, again only on an explicit hint. Bit 63 selects TTBR1, the kernel.</item>
    /// <item>arm64 Darwin: user space is below 2^47 (MACH_VM_MAX_ADDRESS).</item>
    /// <item>arm64 top-byte-ignore: MTE tags live in bits 59..56 and leave bit 63 alone. Android's
    /// HWASan-style heap tags (top byte 0xB4) would set bit 63, and Android is not a target of this
    /// corpus. Anyone porting there must revisit this line.</item>
    /// </list>
    /// <para>
    /// 32-bit is excluded by construction: the corpus is 64-bit only (GoSyntheticPC refuses 32-bit).
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool NamesNoUserMemory(nuint address) => ((ulong)address & TagBit) != 0;

    /// <summary>
    /// Answers, from the VALUE alone and with no registry lookup, whether <paramref name="number"/>
    /// was minted as a managed pointer's order token rather than being a real address, a HANDLE, a
    /// length or a flag word.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The soundness argument is x86-64 canonicality: a valid user-mode address has bits 63..47 ALL
    /// EQUAL, and a token has bit 63 set with bit 47 clear, so the two sets cannot overlap. HANDLEs,
    /// lengths and counts are small kernel-table indices and magnitudes, nowhere near 2^63.
    /// </para>
    /// <para>
    /// The one family that must be checked BY NAME rather than by magnitude is the negative integer
    /// widened to <c>uintptr</c>. <c>INVALID_HANDLE_VALUE</c> is -1, i.e.
    /// <c>0xFFFF_FFFF_FFFF_FFFF</c>, which has bit 63 set -- and is NOT refused, because bit 47 is
    /// set too. A guard arm pins it specifically, since it is the value a wrong predicate would
    /// most plausibly reject.
    /// </para>
    /// <para>
    /// Distinct from <see cref="IsTokenArithmetic"/>, which asks the REGISTRY whether a number was
    /// derived from a live token. This asks only what the number's own bits say, which is what lets
    /// the syscall trampoline use it: at that depth there is no box left to look up, and a registry
    /// answer would be wrong anyway -- <c>RegisterPinned</c> writes REAL addresses into the same
    /// table, so a registry-keyed door would refuse a pinned buffer on its first honest call.
    /// </para>
    /// <para>
    /// PLATFORM LIMIT, stated rather than assumed: this is x86-64's rule. Windows-on-ARM64 owes its
    /// own derivation -- address tagging and 48/52-bit VA configurations make "non-canonical" a
    /// different predicate -- and nothing here transfers to it by assumption.
    /// </para>
    /// </remarks>
    public static bool IsTaggedToken(nuint number)
    {
        return ((ulong)number & TagMask) == TagBit;
    }

    // The span of every address ever registered, and of the 4 MB blocks that hold an array a program took the address of
    // (PinnedRuns.AddBlocks): s_lowestAddress > s_highestAddress while there is none. It only grows, and
    // StoreKeeping grows it before the address is in the table, so a number outside it cannot be in the table.
    private static nuint s_lowestAddress = nuint.MaxValue;
    private static nuint s_highestAddress;

    // Whether number is a user-memory address that no Go value was ever registered at and that is in none of those blocks, told
    // without the table. False says nothing: the number may still be unregistered. C memory (mmap, malloc) lies outside the Go heap's span, so a
    // converted C library's loads and stores, each a number converted to a pointer, pay two compares here and no lookup.
    //
    // ACROSS THREADS. The number exists only once its registration has returned, and CoverAddress's exchange is a full fence
    // before that. The barrier here keeps the two reads after the read that got the number, whatever way it came (a plain
    // racy load included), so a thread that has the number has the span that covers it. It is no instruction on x64.
    internal static bool IsNeverRegistered(nuint number)
    {
        Volatile.ReadBarrier();

        return number != 0 && !NamesNoUserMemory(number) &&
               (number < Volatile.Read(ref s_lowestAddress) || number > Volatile.Read(ref s_highestAddress));
    }

    internal static void CoverAddress(nuint key)
    {
        if (NamesNoUserMemory(key))
            return;

        for (nuint low = Volatile.Read(ref s_lowestAddress); key < low;)
        {
            nuint seen = Interlocked.CompareExchange(ref s_lowestAddress, key, low);

            if (seen == low)
                break;

            low = seen;
        }

        for (nuint high = Volatile.Read(ref s_highestAddress); key > high;)
        {
            nuint seen = Interlocked.CompareExchange(ref s_highestAddress, key, high);

            if (seen == high)
                break;

            high = seen;
        }
    }

    // Whether the table holds an entry at number, alive or dead: the test of the order above.
    internal static bool HasEntryAt(nuint number) => s_table.ContainsKey(number);

    // Every number minted in place of an address has bit 63 set, so a number in user memory is an address and no arithmetic on
    // a token, though its low 32 bits cleared may be registered: a mapped file can start at a multiple of 4 GiB (bbolt).
    internal static bool IsTokenArithmetic(nuint number)
    {
        if (!NamesNoUserMemory(number) || Volatile.Read(ref s_count) == 0)
            return false;

        nuint allocationBase = number & ~(nuint)0xFFFFFFFFu;

        if (allocationBase == number)
            return false;

        // The latest registrant may be a view that is garbage already, `(*state)(unsafe.Pointer(m))` in another goroutine,
        // while the object's own box, registered before it, is alive: Resolve finds that one. Asking the latest alone said
        // that m's field was no such number, and a read of it was a nil dereference (2026-12-22, protobuf's
        // TestParallelMarshalMixed; TokenOwnerTests).
        return s_table.TryGetValue(allocationBase, out WeakReference<object>? weak) &&
               (weak.TryGetTarget(out _) || Resolve(allocationBase) is not null);
    }

    /// <summary>
    /// Whether two tokens are of one allocation, and then <paramref name="same"/>, whether they are one place. Those of two
    /// allocations can be one place all the same: an array's storage may have numbers of its own (HeldArrays.cs).
    /// </summary>
    internal static bool IsOnePlace(nuint token, nuint other, out bool same)
    {
        same = token == other;
        return token >> 32 == other >> 32;
    }

    /// <summary>The same for two pointers that were not moved. False for a pointer to native memory, which has no token.</summary>
    internal static bool IsOnePlace(object pointer, object other, out bool same)
    {
        same = false;

        if (pointer is IHeldElement element && element.IsElement(other) is { } known)
        {
            same = known;
            return true;
        }

        return pointer is INilPointer { PointerOrderToken: var token } and INativeIdentity { NativeIdentityOrZero: 0 } &&
               other is INilPointer { PointerOrderToken: var theirs } and INativeIdentity { NativeIdentityOrZero: 0 } &&
               IsTaggedToken(token) && IsTaggedToken(theirs) && IsOnePlace(token, theirs, out same);
    }

    /// <summary>
    /// The box a pointer CARRIES, for a number of its allocation, and the Go offset of <paramref name="number"/> in it; null
    /// where the pointer carries none, or one of another allocation. The table holds boxes weakly and by their latest number:
    /// what the pointer keeps alive is asked when the table has no answer.
    /// </summary>
    internal static object? CarriedAt(object? carried, nuint number, out nuint offset)
    {
        offset = 0;

        if (!IsTaggedToken(number) || carried is not INilPointer { IsNilPointer: false } pointer)
            return null;

        // The whole object where it is a box. An element's is an array, and the element itself is asked, for a field too.
        object root = pointer.ReferentObject is IGoReflectBox whole ? whole : NativeDerivation.OutermostSource(carried);
        nuint token = CurrentToken(root);

        // Out of an array, whose own places may count from itself: up through the arrays on the way to the variable.
        if (token != 0 && root is IHeldElement { Holder: { } array } element && unchecked((long)(number - token)) is > int.MinValue and < int.MaxValue)
            root = HeldArrays.VariableOf(element, array, unchecked(number - token), out offset);
        else if (token == 0 || token >> 32 != number >> 32)
            return null;
        else
            offset = unchecked(number - token);

        // The variable of `var m [3][4]int` is its storage: what lies beside a row of it is another row, and beside `&s[i]` another element.
        return root is IHeldElement row ? row.Step(ref offset) : (nint)offset >= 0 ? root : null;
    }

    /// <summary>
    /// The live box whose token a token-ARITHMETIC number was derived from, and the byte offset the
    /// arithmetic added — the base the interior-alias step (seat (c), M4) walks. Called ONLY where
    /// <see cref="IsTokenArithmetic"/> has already answered true, i.e. on a path that refused
    /// unconditionally before the step existed, so no conversion that works today reaches it.
    /// </summary>
    /// <summary>
    /// Whether the table still holds an entry for <paramref name="number"/> whose box has been collected, with no live
    /// earlier registrant to answer for it (cgo's number door, design 20.4 S4, P3's "a dead box is refused"). Asked
    /// BEFORE <see cref="Resolve"/>, which removes such an entry. An entry the opportunistic sweep has already removed
    /// answers false: that number is then indistinguishable from C memory (the stated residue).
    /// </summary>
    internal static bool HoldsCollectedEntry(nuint number)
    {
        if (number == 0 || Volatile.Read(ref s_count) == 0 || !s_table.TryGetValue(number, out WeakReference<object>? weak))
            return false;

        return !weak.TryGetTarget(out _) && Resolve(number) is null;
    }

    internal static object? ResolveArithmeticBase(nuint number, out nuint offset)
    {
        nuint allocationBase = number & ~(nuint)0xFFFFFFFFu;
        offset = number - allocationBase;

        return Resolve(allocationBase);
    }

    // Stores registrant under key, keeping beside it (KeepDisplaced) the registrant it REPLACES where `keeps` says that
    // one still answers here; reports whether it ADDED the key. The replace compares against the entry that was kept,
    // so a registrant another thread stored after this one looked is kept too, or the swap fails and the loop takes it:
    // reading the entry, keeping it and then replacing whatever the table held by then lost a live pinned box from both
    // the table and the list whenever two threads registered one address at once. Keeping an entry twice is harmless:
    // a full list keeps one per box (Registrants.Compact).
    private static bool StoreKeeping(nuint key, WeakReference<object> registrant, object box, Func<object, nuint, object, bool> keeps)
    {
        CoverAddress(key); // before the entry is visible (IsNeverRegistered)

        while (true)
        {
            if (!s_table.TryGetValue(key, out WeakReference<object>? current))
            {
                if (s_table.TryAdd(key, registrant))
                    return true;

                continue;
            }

            if (current.TryGetTarget(out object? held) && !ReferenceEquals(held, box) && keeps(held, key, box))
                KeepDisplaced(key, current, held.GetType());

            if (s_table.TryUpdate(key, registrant, current))
                return false;
        }
    }

    // RegisterPinned keeps an earlier registrant that is still pinned at the address; Register keeps one of another box
    // type that still answers for the number (G2: a container and its first element share it).
    private static readonly Func<object, nuint, object, bool> s_keepsPinned = static (held, key, _) =>
        held is INilPointer pinned && pinned.IsPinnedAt(key);

    private static readonly Func<object, nuint, object, bool> s_keepsAnotherType = static (held, key, box) =>
        held.GetType() != box.GetType() && answersFor(held, key);

    public static void Register(nuint token, object box)
    {
        if (token == 0 || box is null)
            return;

        // Already remembered — return without allocating or writing. This is the steady state, not
        // an edge case: `fmt` projects a pointer through this on every `%p` and on every nil-test of
        // a pointer, map, func or channel it prints, so printing one value in a loop would otherwise
        // allocate a WeakReference and take a bucket lock per iteration to store what is already
        // there.
        if (s_table.TryGetValue(token, out WeakReference<object>? existing) &&
            existing.TryGetTarget(out object? remembered))
        {
            if (ReferenceEquals(remembered, box))
                return;

            // ONE NUMBER, TWO GO OBJECTS (G2). A container and its first element or field share Go's address, and so
            // share this number: `p.UnsafePointer()` of a `*[4]bool` and `p.Elem().Index(0).Addr().UnsafePointer()`
            // are one key. Overwriting left the number naming only the element, so every later `reflect.NewAt` of the
            // container's type at that number resolved a bool, refused, and answered a fresh ZERO box: elements 1-3
            // were written into that copy and lost. A registrant of ANOTHER box type that still answers here is kept
            // beside the latest, as RegisterPinned keeps one (KeepDisplaced), and ResolveWhere asks it. A re-mint of
            // the same box type (a fresh FieldRefBox per call) still overwrites, which bounds the list by box types.
        }

        // Count BEFORE the key is visible, and uncount an overwrite after: the count never reads below the
        // table, so the `== 0` fast paths cannot skip a key this thread has just stored. The store keeps a registrant
        // of another box type that still answers here (StoreKeeping), whichever one it replaces.
        int count = Interlocked.Increment(ref s_count);
        bool added = StoreKeeping(token, new WeakReference<object>(box), box, s_keepsAnotherType);
        RememberCMemory(token, box, added);

        // An element token over a managed backing array remembers that backing, so a number stepped from it by the
        // element's Go size resolves to the sibling element (C45-INTERIOR-REACH (a), ж.ElementStorage.cs).
        if (box is IElementStorageAnchor anchor)
            anchor.RememberStorage(IsElementWord(box, token) ? orderTokenOfWord(token) : token);

        // Remember a delegate's METHOD strongly beside the weak box, so the token still answers its
        // name after every delegate sharing it has been collected. Written before the weak store is
        // observable to a reader, so a token that resolves at all resolves completely.
        if (box is Delegate del && golib.GoFuncPair.Underlying(del).Method is { } delMethod)
        {
            s_delegateMethods[token] = delMethod;

            if (IsMethodValue(del))
                s_methodValueTokens.TryAdd(token, 0);
        }

        // Only a new key counts: an overwrite replaces an entry the count already holds.
        if (!added)
        {
            Interlocked.Decrement(ref s_count);
            return;
        }

        if (Q44RegistryCensus.Enabled)
            Q44RegistryCensus.Mint();

        if (count >= s_sweepAt)
            Sweep();
    }

    /// <summary>
    /// Remembers that <paramref name="address"/> is the PINNED address of managed storage behind
    /// <paramref name="box"/> -- the provenance record of
    /// docs/phase4/DESIGN-pointer-provenance.md (RATIFIED), registered by the pointer-to-scalar
    /// conversions at the moment they pin.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The withdrawn native-array-view SAFETY FLOOR proved (six behavioral counterexamples, three
    /// classes) that no test on a pointee TYPE can decide whether reinterpreting an address is
    /// sound -- the deciding fact is where the ADDRESS CAME FROM, and before this record nothing
    /// carried that. With pins registered, a Resolve MISS becomes the meaningful statement
    /// "this address is not managed storage this process pinned": the exact predicate the floor
    /// needed and could not express, and the arm-selection test <c>unsafe.Slice</c> needs for the
    /// same ambiguity one container over.
    /// </para>
    /// <para>
    /// OVERWRITE-on-register, per the ratified OQ-P2 refinement: the latest pin owns the address,
    /// so same-storage re-pins are benign and an entry left by a DEAD box is displaced the moment
    /// the address is legitimately reused. The ABA residue -- a stale entry whose box is still
    /// alive but no longer pinned there -- is closed at READ instead (see Resolve), so the record
    /// needs no type key and no eager invalidation.
    /// </para>
    /// <para>
    /// Cost, measured before the mechanism was built (gate #1): ~163 bytes per DISTINCT pin and
    /// ~0 per repeat; the heaviest socket row on the roster (crypto/tls, 47.5k pins) holds ~500
    /// RESIDENT entries (~88 KB) under exactly these semantics, flat across the run -- the weak
    /// tie keeps the table at the LIVE population, not the cumulative one.
    /// </para>
    /// </remarks>
    public static void RegisterPinned(nuint address, object box)
    {
        if (address == 0 || box is null)
            return;

        // Each caller answers this address as a number, which may come back as a pointer to a word of the storage.
        GoHeapNumbers.NoteNumber(address, box);

        // The same no-allocation steady state Register keeps: a repeated pin of the same storage
        // reports the same address, and 70% of real pins are repeats (gate #1's census).
        if (s_table.TryGetValue(address, out WeakReference<object>? existing) &&
            existing.TryGetTarget(out object? remembered))
        {
            if (ReferenceEquals(remembered, box))
                return;
        }

        // A header may be given a number computed from this address, which the table does not answer.
        PinnedRuns.Remember(box);

        // Counted before the key is visible; only a new key keeps the count (as in Register). The entry is about to
        // name the LATEST registrant: the one it replaces, if alive and still pinned here, is kept beside it
        // (StoreKeeping), or its number would stop resolving the moment this later registrant died.
        int count = Interlocked.Increment(ref s_count);

        bool added = StoreKeeping(address, new WeakReference<object>(box), box, s_keepsPinned);
        RememberCMemory(address, box, added);

        if (!added)
        {
            Interlocked.Decrement(ref s_count);
            return;
        }

        if (count >= s_sweepAt)
            Sweep();
    }

    /// <summary>The live box registered last at <paramref name="address"/>, whatever holds it still, or null.</summary>
    internal static object? LatestAt(nuint address) =>
        s_table.TryGetValue(address, out WeakReference<object>? latest) && latest.TryGetTarget(out object? box) ? box : null;

    /// <summary>
    /// Converts a Go pointer to the opaque pointer-to-empty-struct form (Go's
    /// <c>type Pointer *struct{}</c>, e.g. <c>syscall.Pointer</c>) that Windows type definitions
    /// use for a "pointer to one of many types" field — preserving the REFERENT when the pointee
    /// has no native address to give.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The converter emits this for the conversion <c>T(unsafe.Pointer(p))</c> where <c>T</c>'s
    /// underlying type is <c>*struct{}</c> and <c>p</c> is a Go pointer. The numeric route that
    /// emission previously took — <c>(T)(ж&lt;EmptyStruct&gt;)(uintptr)(new @unsafe.Pointer(p))</c> —
    /// projects the box to a scalar at the <c>@unsafe.Pointer</c> constructor, and for a pointee
    /// CARRYING MANAGED REFERENCES that scalar is a transient GC-heap address with no recoverable
    /// box behind it (golib's uintptr operator pins only reference-free storage). crypto/x509's
    /// <c>checkChainSSLServerPolicy</c> is the measured victim: its
    /// <c>SSL_EXTRA_CERT_CHAIN_POLICY_PARA</c> — whose ServerName is itself a pointer — crossed
    /// into <c>CertVerifyCertificateChainPolicy</c> as exactly such an address, and crypt32
    /// reading 24 native bytes off it was an ACCESS_VIOLATION or a garbage verdict depending on
    /// the day's heap layout. This is the mint-site problem named in
    /// docs/phase4/BOARD-next-validation-candidates.md.
    /// </para>
    /// <para>
    /// The classes the numeric route already answers exactly keep it byte for byte: a nil pointer
    /// is address 0, a native-backed box aliases its real address, and a reference-free pointee
    /// pins and reports stable storage. Only the reference-bearing class diverges — its scalar
    /// becomes the box's own <see cref="INilPointer.PointerOrderToken"/>, registered here so the
    /// consuming boundary wrapper recovers the box with <see cref="Resolve"/> (the same round trip
    /// the ADDRINFOW hand-own mints for its sockaddr fields — this is the third minter). The
    /// returned box additionally holds the referent reachable for its own lifetime, so the minted
    /// pointer keeps its pointee alive exactly as the Go pointer it stands for would.
    /// </para>
    /// </remarks>
    public static ж<EmptyStruct> MintOpaque<T>(ж<T>? box)
    {
        if (box is null || box.IsNative || !RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return new NativeBox<EmptyStruct>((nuint)(uintptr)box!);

        nuint token = box.PointerOrderToken;

        // A nil-constructed box tokens 0, which is the nil form on the numeric route too.
        if (token == 0)
            return new NativeBox<EmptyStruct>((nuint)0);

        Register(token, box);

        ж<EmptyStruct> minted = new NativeBox<EmptyStruct>(token);

        s_mintedReferents.Add(minted, box);

        return minted;
    }

    /// <summary>
    /// Records that <paramref name="derived"/> is the reinterpretation of <paramref name="source"/>,
    /// for a source whose storage cannot be pinned and whose address therefore names nothing a
    /// boundary wrapper could read.
    /// </summary>
    /// <remarks>
    /// Called only from <c>PointerExtensions.Reinterpret</c>'s unpinnable arm, which owns the
    /// narrowing (reference-bearing source, reference-free destination — the
    /// <c>(*byte)(unsafe.Pointer(&amp;record))</c> boundary idiom, never reflect's prefix downcast).
    /// </remarks>
    public static void RememberReinterpretSource(object derived, object source)
    {
        if (derived is null || source is null)
            return;

        // AddOrUpdate rather than Add: one source box can legitimately be reinterpreted twice, and
        // a repeat must not throw the way Add does on a duplicate key.
        s_reinterpretSources.AddOrUpdate(derived, source);
    }

    /// <summary>
    /// Recovers the box <paramref name="derived"/> was reinterpreted FROM, or <c>null</c> when it
    /// was not produced by the unpinnable reinterpret arm.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This is the seam a hand-owned boundary wrapper uses when it is handed a pointer whose
    /// managed identity the address model has already discarded — the struct-passing class where
    /// the record reaching the wrapper is a <c>*byte</c> rather than a typed pointer, so the
    /// mirror-and-copy remedy has nothing to copy FROM. <c>internal/syscall/windows.NetShareAdd</c>
    /// is the worked instance.
    /// </para>
    /// <para>
    /// A <c>null</c> answer is a real answer and callers must treat it as one: it means the pointer
    /// is either genuinely native or came from a route that keeps its address meaningful, and a
    /// wrapper that cannot proceed without the source must say so loudly rather than read the
    /// scalar as a record.
    /// </para>
    /// </remarks>
    public static object? ReinterpretSource(object derived)
    {
        if (derived is null)
            return null;

        return s_reinterpretSources.TryGetValue(derived, out object? source) ? source : null;
    }

    /// <summary>
    /// Recovers the box <paramref name="token"/> was handed out for, or <c>null</c> when the token
    /// did not come from a reflect pointer projection, or its box has since been collected.
    /// </summary>
    public static object? Resolve(nuint token) => Resolve(token, out _);

    /// <summary>
    /// As above; <paramref name="collected"/> reports a miss on a number that was a Go value's and whose last pointer is
    /// collected, so the value may have moved from it. A header refuses such a number by name. One that C memory answered
    /// for is an address still, and is not reported.
    /// </summary>
    internal static object? Resolve(nuint token, out bool collected)
    {
        collected = false;

        // ⚠ A CENSUS COUNTER STOOD HERE AND IS DELIBERATELY GONE (2026-09-08). It counted Resolve
        // ENTRIES so a unit guard could assert "one resolve per conversion" -- the property COORD
        // ruled on. It was the wrong place to prove it: an Interlocked increment on this path runs a
        // quarter of a million times in one roster row, so the instrument built to show the census
        // was observation-only was ITSELF work the census-off path does not do. i9 named it as the
        // next candidate off the diff that removed the previous one, and that is the shape to stop
        // rather than iterate. The neutrality gate is the banked `os` row, which discriminates in
        // about 50 seconds per direction; a production-side counter cannot beat that and can only
        // perturb what it measures.

        // The fast path every non-reflect program takes: nothing was ever registered, so no token
        // can resolve and the conversion goes straight to its native-address route. Nor can an address outside the span.
        if (token == 0 || Volatile.Read(ref s_count) == 0 || IsNeverRegistered(token))
            return null;

        if (!s_table.TryGetValue(token, out WeakReference<object>? weak))
            return null;

        if (!weak.TryGetTarget(out object? box))
        {
            // The latest registrant is dead. An earlier one that is alive and still pinned here answers, and takes the
            // entry back; only when there is none does the entry go, and it goes by COMPARE, so a registration that
            // landed meanwhile is not removed with it.
            if (Volatile.Read(ref s_displacedCount) != 0 && Promote(token, weak) is { } kept)
                return kept;

            collected = !RemoveDead(token, weak);

            if (s_table.TryGetValue(token, out WeakReference<object>? now) && !ReferenceEquals(now, weak))
                return Resolve(token, out collected); // another thread promoted a live one meanwhile, or registered one

            return null;
        }

        // Verify the box still answers for this scalar before handing it back -- by ORDER TOKEN
        // for a projection entry, or by CURRENT PINNED ADDRESS for a provenance entry
        // (validate-on-read, the ratified OQ-P2 refinement: alive + still pinned there, else
        // MISS). A stale entry -- dead box, released pin, re-identified token -- must never
        // resolve, because the number may by now be a real native address that never carried it.
        if (CurrentToken(box) == token)
            return box;

        if (box is INilPointer pointer && pointer.IsPinnedAt(token))
            return box;

        // The latest registrant is alive and no longer pinned here: an earlier one may still be.
        return Volatile.Read(ref s_displacedCount) != 0 ? Promote(token, weak) : null;
    }

    // EVERY LIVE REGISTRANT OF A PINNED ADDRESS (cgo Phase 3 increment 3.1, the review's finding 6;
    // docs/phase4/DESIGN-cgo-phase3-marshaling.md 16.11). The table above names ONE registrant per address, the
    // latest: every evaluation of `&b[0]` mints a fresh box, and each registers the same address. So with p1 alive
    // and pinned, a temporary second pointer to the same element took the entry, died, and p1's number stopped
    // resolving. "Never replace a live entry" is not enough either: the unrecorded later registrant then outlives the
    // recorded one. So a registrant displaced while alive and still pinned is KEPT here, beside the table, and a read
    // whose latest registrant no longer answers asks these before it answers MISS.
    //
    // The table's own entry is untouched, one weak reference per registration exactly as before: a displaced
    // registrant's own weak reference is what is kept, so nothing is allocated for it but the list's growth. A list is
    // pruned only when a collection has happened since its last pruning (no weak target can die without one), so a
    // loop that pins one address again and again pays an append and never a scan.
    private static readonly ConcurrentDictionary<nuint, Registrants> s_displaced = new();

    // Addresses with a displaced list. The read path's one test: zero in a process that never pins one address twice.
    private static int s_displacedCount;

    private sealed class Registrants
    {
        internal WeakReference<object>[] Items = new WeakReference<object>[2];
        internal int Count;
        internal int PrunedAtCollection = -1;

        // The one box type every entry has, or null once two types were kept (or the list is empty). Set at each append,
        // recomputed from the live entries at each Prune and Compact; Promote's removal leaves it, since a removal never
        // adds a type. ResolveWhere reads it: a list of the latest registrant's own type has nothing else to offer.
        internal Type? OnlyType;

        internal void Kept(Type type) =>
            OnlyType = Count == 0 || OnlyType == type ? type : null;

        // Drops the registrants whose box is dead. Under the list's lock.
        internal void Prune()
        {
            int kept = 0;
            Type? only = null;
            bool mixed = false;

            for (int i = 0; i < Count; i++)
            {
                if (Items[i].TryGetTarget(out object? box))
                {
                    Items[kept++] = Items[i];
                    mixed |= only is not null && only != box.GetType();
                    only ??= box.GetType();
                }
            }

            Array.Clear(Items, kept, Count - kept);
            Count = kept;
            OnlyType = mixed ? null : only;
        }

        // Drops the dead and all but the newest entry of each BOX. A number whose latest registrant alternates between a
        // container and its first element mints a new weak reference to the same live box at each turn, which would grow
        // the list by one per turn with nothing for Prune to drop. Under the list's lock.
        internal void Compact()
        {
            System.Collections.Generic.HashSet<object> seen = new(System.Collections.Generic.ReferenceEqualityComparer.Instance);
            int kept = Items.Length;
            Type? only = null;
            bool mixed = false;

            for (int i = Count - 1; i >= 0; i--)
            {
                if (Items[i].TryGetTarget(out object? box) && seen.Add(box))
                {
                    Items[--kept] = Items[i];
                    mixed |= only is not null && only != box.GetType();
                    only ??= box.GetType();
                }
            }

            int live = Items.Length - kept;
            Array.Copy(Items, kept, Items, 0, live);
            Array.Clear(Items, live, Items.Length - live);
            Count = live;
            OnlyType = mixed ? null : only;
        }
    }

    private static void KeepDisplaced(nuint address, WeakReference<object> registrant, Type type)
    {
        while (true)
        {
            if (!s_displaced.TryGetValue(address, out Registrants? list))
            {
                Registrants fresh = new();
                list = s_displaced.GetOrAdd(address, fresh);

                if (ReferenceEquals(list, fresh))
                    Interlocked.Increment(ref s_displacedCount);
            }

            if (KeepIn(list, address, registrant, type))
                return;
        }
    }

    // False when the list was emptied and removed before its lock was taken: the caller takes the address's list again.
    private static bool KeepIn(Registrants list, nuint address, WeakReference<object> registrant, Type type)
    {
        lock (list)
        {
            if (!s_displaced.TryGetValue(address, out Registrants? current) || !ReferenceEquals(current, list))
                return false;

            int collections = GC.CollectionCount(0);

            if (list.PrunedAtCollection != collections)
            {
                list.Prune();
                list.PrunedAtCollection = collections;
            }

            // Only a full list is compacted, and it doubles unless that freed half of it: the walk is paid for by the
            // appends since the last one. Looking for the box at every append made the k-th pin of one address cost k
            // (gorilla/websocket's maskBytes pins &b[0] once per word).
            if (list.Count == list.Items.Length)
            {
                list.Compact();

                if (list.Count > list.Items.Length / 2)
                    Array.Resize(ref list.Items, list.Items.Length * 2);
            }

            list.Kept(type);
            list.Items[list.Count++] = registrant;
            return true;
        }
    }

    // Resolve's validate-on-read for any registrant: the box still answers for `number`, by its ORDER TOKEN (a Register
    // entry) or by being pinned there (a RegisterPinned entry).
    private static bool answersFor(object box, nuint number) =>
        CurrentToken(box) == number || box is INilPointer pinned && pinned.IsPinnedAt(number);

    /// <summary>
    /// The first answer <paramref name="accept"/> gives for a live registrant of <paramref name="number"/>: the one
    /// <see cref="Resolve"/> answers first, then each displaced registrant that still answers there, newest first; or
    /// <c>null</c> when none is taken. A number names a container and its first element or field at once (G2), and
    /// only the caller knows which Go object it asked for. Adds and promotes nothing.
    /// </summary>
    internal static object? ResolveWhere(nuint number, Func<object, object?> accept) =>
        ResolveWhere(number, Resolve(number), accept);

    /// <summary>
    /// The pointer to a Go value that <paramref name="number"/> is, or null. A pointer to C memory is registered too, once its number is
    /// printed (reflect's Pointer), and C memory it stays.
    /// </summary>
    internal static object? ResolveGoValue(nuint number) => ResolveWhere(number, s_goValue);

    private static readonly Func<object, object?> s_goValue = static box => GoPointerWords.IsCMemoryAlone(box) ? null : box;

    /// <summary>
    /// <see cref="ResolveWhere(nuint, Func{object, object?})"/> for a caller that already holds <see cref="Resolve"/>'s
    /// answer for <paramref name="number"/> as <paramref name="latest"/>, so the number is not resolved twice (a
    /// resolve evicts a dead entry, and the number conversion's census counts what one resolve saw).
    /// <paramref name="acceptByTypeAlone"/> says <paramref name="accept"/>'s answer depends on nothing but the box's
    /// type (a type test), so a registrant of a type it has already refused need not be offered. Never for an interior
    /// WALK: an array's length is in the box's value and not in its type, so a walk that a [1]int box refuses is
    /// answered by a [4]int box of the same type at the same number.
    /// </summary>
    internal static object? ResolveWhere(nuint number, object? latest, Func<object, object?> accept, bool acceptByTypeAlone = false)
    {

        if (latest is not null && accept(latest) is { } taken)
            return taken;

        if (Volatile.Read(ref s_displacedCount) == 0 || !s_displaced.TryGetValue(number, out Registrants? list))
            return null;

        // Read under the list's lock, asked outside it: accept walks reflect's layout, and that may register.
        System.Collections.Generic.List<object> candidates;

        lock (list)
        {
            // Nothing to offer, for an accept that answers by the box's type alone, when every kept registrant is of
            // the latest's own box type: accept refused the latest, so it refuses each of them. This is the steady
            // state of a loop that takes one address again and again (gorilla/websocket's maskBytes converts &b[0] to
            // a number once per word, and each number back to a pointer): the list then holds every box pinned there
            // since the last collection, and walking it at each read made a frame's cost grow with the frames before
            // it. An accept that tells boxes of one type apart (by identity, by the storage each reaches, or by the
            // array length each holds, as every interior walk does) is offered every live registrant, as before.
            if (acceptByTypeAlone && latest is not null && list.OnlyType == latest.GetType())
                return null;

            candidates = [];

            for (int i = list.Count - 1; i >= 0; i--)
            {
                if (list.Items[i].TryGetTarget(out object? box) && !ReferenceEquals(box, latest) && answersFor(box, number))
                    candidates.Add(box);
            }
        }

        foreach (object candidate in candidates)
        {
            if (accept(candidate) is { } answer)
                return answer;
        }

        return null;
    }

    // The latest registrant of `address` no longer answers for it. Finds a displaced one that is alive and still
    // answers there (pinned there, or by its order token), gives it the table's entry back (by compare against the
    // entry that failed) and answers its box.
    private static object? Promote(nuint address, WeakReference<object> failed)
    {
        if (!s_displaced.TryGetValue(address, out Registrants? list))
            return null;

        lock (list)
        {
            for (int i = list.Count - 1; i >= 0; i--)
            {
                WeakReference<object> candidate = list.Items[i];

                if (!candidate.TryGetTarget(out object? box) || !answersFor(box, address))
                    continue;

                // Out of the list and back into the table. A registration that landed meanwhile keeps the entry, and
                // this registrant stays kept beside it.
                if (s_table.TryUpdate(address, candidate, failed))
                {
                    // Removed in place, so the rest keep their order: newest last, as ResolveWhere offers them.
                    Array.Copy(list.Items, i + 1, list.Items, i, list.Count - i - 1);
                    list.Items[--list.Count] = null!;
                }

                return box;
            }

            list.Prune();

            if (list.Count == 0 && s_displaced.TryRemove(new System.Collections.Generic.KeyValuePair<nuint, Registrants>(address, list)))
                Interlocked.Decrement(ref s_displacedCount);
        }

        return null;
    }

    // The token the box would report today — the same projection reflect used to mint the entry.
    // INTERNAL rather than private because the §10.5 census's 2a/2b discriminator asks the SAME
    // question ("is this number the box's own token, i.e. offset 0?") and a second copy of the rule
    // is a copy that can be wrong: the census carried a two-arm copy that omitted the fallback below,
    // so a registered object implementing neither interface projected to 0 and every such site was
    // classified 2b — the SOUND bucket — when it is 2a. One definition, one answer.
    internal static nuint CurrentToken(object box)
    {
        return box switch
        {
            INilPointer p => p.PointerOrderToken,
            _ => MapOrChanNumber(box) ?? IdentityToken(box)
        };
    }

    // Drops entries whose box has been collected. One sweeper at a time; concurrent registrations
    // and resolutions continue against the table throughout.
    //
    // GATED ON A COLLECTION: no weak target can die without one, so a sweep with no collection since the
    // last sweep can remove nothing, and walking the table for nothing was the running count's remaining
    // cost (1.15 against 0.19-0.21 us per fresh registration, i9 sizing). An ungated call is then one
    // CollectionCount read; the first registration after a collection sweeps.
    private static int s_sweptAtCollection = -1;

    private static void Sweep()
    {
        int collections = GC.CollectionCount(0);

        if (collections == Volatile.Read(ref s_sweptAtCollection))
            return;

        if (!Monitor.TryEnter(s_sweepLock))
            return;

        try
        {
            // Re-check under the gate: a thread that queued behind a sweep has nothing left to do.
            if (Volatile.Read(ref s_count) < s_sweepAt)
                return;

            Volatile.Write(ref s_sweptAtCollection, collections);

            foreach ((nuint token, WeakReference<object> weak) in s_table)
            {
                // By compare, and never while an earlier registrant of the address is alive and pinned there.
                if (!weak.TryGetTarget(out _) && (Volatile.Read(ref s_displacedCount) == 0 || Promote(token, weak) is null))
                    RemoveDead(token, weak);
            }

            // And the kept registrants: the dead go, and a list left empty goes with them.
            foreach ((nuint address, Registrants list) in s_displaced)
            {
                lock (list)
                {
                    list.Prune();

                    if (list.Count == 0 && s_displaced.TryRemove(new System.Collections.Generic.KeyValuePair<nuint, Registrants>(address, list)))
                        Interlocked.Decrement(ref s_displacedCount);
                }
            }

            // Re-arm above the surviving population so a table that is legitimately large does not
            // sweep on every registration. The count needs no re-sync: each removal above decremented it.
            s_sweepAt = Volatile.Read(ref s_count) + SweepThreshold;
        }
        finally
        {
            Monitor.Exit(s_sweepLock);
        }
    }
}

// The allocation identity a ж token's base is minted from (option 3).
internal interface IAllocationIdentity
{
    ulong AllocationId { get; }
}
