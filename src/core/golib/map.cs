// map.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable UnusedMember.Global
// ReSharper disable InconsistentNaming

using System.Collections;
using System.Collections.Generic;
using System.Linq;
using System.Runtime.CompilerServices;
using go.golib;
using static go.golib.MapHelpers;

namespace go;

[EditorBrowsable(EditorBrowsableState.Never)] public interface IMap
{
    nint Length { get; }

    /// <summary>
    /// Gets a flag indicating whether the map is nil — no backing store; an empty but
    /// allocated map is NOT nil (Go's only legal map comparison is against nil).
    /// </summary>
    bool IsNil { get; }

    /// <summary>
    /// Gets the map's NIL-KEY entry: <c>(false, null)</c> when the key type cannot be nil or no
    /// nil-key entry is present, otherwise <c>(true, value)</c> with the value boxed.
    /// </summary>
    /// <remarks>
    /// Go's <c>range</c> visits a nil key like any other, but the nil entry cannot live in the
    /// backing <see cref="Dictionary{TKey, TValue}"/> (which rejects a null key), so it occupies a
    /// dedicated slot. This member is how a NON-generic consumer — the reflection bridge's
    /// <c>DeepEqual</c>, which walks the backing <see cref="IDictionary"/> directly — observes the
    /// entry that walk cannot see.
    /// </remarks>
    (bool present, object? value) NilKeyEntry { get; }

    /// <summary>
    /// Returns a shallow clone of this map with an INDEPENDENT backing store — the runtime
    /// intrinsic behind <c>maps.Clone</c> (Go's <c>runtime.mapclone</c>). Keys and values are
    /// copied by ordinary assignment; mutating the clone does not affect the original. A nil
    /// map clones to a nil map.
    /// </summary>
    IMap CloneMap();

    /// <summary>
    /// Removes every entry, the way Go's <c>clear(m)</c> and <c>reflect.Value.Clear</c> do. A nil
    /// map clears to a nil map without panicking, matching Go — <c>clear</c> on a nil map is a no-op.
    /// </summary>
    /// <remarks>
    /// Declared on the NON-generic interface because the callers that need it hold a map whose key
    /// and value types are not known statically: <c>reflect.Value.Clear</c> reaches an arbitrary
    /// map through a boxed <c>object</c>, and the generic <c>IDictionary{TKey, TValue}.Clear</c> is
    /// unreachable from there without reflection. <c>map{TKey, TValue}</c> already declares a
    /// matching public <c>Clear()</c>, so it satisfies this with no change of its own.
    /// </remarks>
    void Clear();
}

[EditorBrowsable(EditorBrowsableState.Never)] public interface IMap<TKey, TValue> : IMap, IDictionary<TKey, TValue>, IGoReflectMap where TKey : notnull
{
    (TValue, bool) this[TKey key, bool _] { get; }

    /// <summary>
    /// Reads an element whose Go zero value carries run-time SHAPE its C# type does not, taking
    /// that zero from the CALL SITE. See <see cref="map{TKey, TValue}.this[TKey, Func{TValue}]"/>,
    /// which is where the reasoning lives; this is the surface a map-cored TYPE PARAMETER reaches.
    /// </summary>
    TValue this[TKey key, Func<TValue> zero] => TryGetValue(key, out TValue? value) ? value : zero();

    /// <summary>
    /// Comma-ok form of the shaped-zero read, for a map-cored type parameter. See
    /// <see cref="map{TKey, TValue}.this[TKey, Func{TValue}, bool]"/>.
    /// </summary>
    (TValue, bool) this[TKey key, Func<TValue> zero, bool _] => TryGetValue(key, out TValue? value) ? (value!, true) : (zero(), false);

    /// <summary>
    /// Default <see cref="IMap.CloneMap"/> for any <see cref="IMap{TKey, TValue}"/> — the concrete
    /// <see cref="map{TKey, TValue}"/>. A generated named-map wrapper implements its own, so that
    /// <c>maps.Clone</c> of a named map keeps the named type (go2cs-gen's IMapTypeTemplate). Builds a fresh <see cref="map{TKey, TValue}"/>
    /// populated from this map's entries, so the clone's backing store is independent of the
    /// original (Go's shallow clone: keys/values set by ordinary assignment). A nil map clones to nil.
    /// </summary>
    IMap IMap.CloneMap()
    {
        return IsNil ? default(map<TKey, TValue>) : new map<TKey, TValue>(this);
    }
    /// <summary>
    /// This map as golib's concrete <see cref="map{TKey, TValue}"/>, SHARING its store: Go's assignability of a
    /// map-cored type parameter to its core type. `return dst`, with dst an <c>M ~map[K]V</c> and the result
    /// <c>map[K]V</c> (tsc's internal/core CopyMapInto), emits <c>return dst.AsMap();</c>. Go's two values name one
    /// hash table, so a write through either is visible through the other.
    /// </summary>
    /// <remarks>
    /// A DEFAULT, for the reason <see cref="IMap.Clear"/> gives: a generated named-map wrapper in an already-built
    /// assembly must still load. <see cref="map{TKey, TValue}"/> implements it as itself and go2cs-gen's
    /// IMapTypeTemplate as the map it wraps. Any other implementer has no golib map to share, so it refuses by
    /// name. A copy would read right and drop every write made through the result.
    /// A constructor overload was refused for this: both CloneMap implementations pass a map to
    /// <c>new map&lt;K, V&gt;(...)</c> and mean a COPY, and an <see cref="IMap{TKey, TValue}"/> overload would be
    /// the more specific candidate there, so <c>maps.Clone</c> would silently start sharing.
    /// </remarks>
    map<TKey, TValue> AsMap() => this is map<TKey, TValue> self ? self :
        throw new InvalidOperationException($"{GetType().FullName} implements IMap<{typeof(TKey).Name}, {typeof(TValue).Name}> without AsMap: it holds no golib map to share");

    /// <summary>
    /// Default <see cref="IMap.Clear"/> for any <see cref="IMap{TKey, TValue}"/> — Go's
    /// <c>clear(m)</c>, forwarded to the storage this map already exposes as an
    /// <see cref="ICollection{T}"/> of entries, which both the concrete
    /// <see cref="map{TKey, TValue}"/> and the generated named-map wrappers implement.
    /// </summary>
    /// <remarks>
    /// A DEFAULT rather than a plain interface member, for the same reason
    /// <see cref="IMap.CloneMap"/> and <see cref="IMap.NilKeyEntry"/> are: every named Go map type
    /// in the corpus becomes a GENERATED wrapper implementing this interface
    /// (go2cs-gen's InheritedTypeTemplate), and none of them declares a Clear of its own. Requiring
    /// one is a breaking change that does not surface at compile time in this repository — the
    /// wrappers live in already-built package assemblies, so they fail to LOAD instead, and the
    /// symptom is a ReflectionTypeLoadException from the extension-method scan that reads like an
    /// unrelated bridge fault. Measured exactly that way: 19 reflect tests went pass -&gt;
    /// infrastructure-error on a merge, all of them inside GetGoMethodSetCandidates.
    ///
    /// Being an EXPLICIT implementation also keeps <c>Clear()</c> unambiguous through an
    /// <c>IMap{TKey, TValue}</c> reference: it is not a candidate there, so the inherited
    /// <c>ICollection</c> member wins on its own and <c>builtin.clear</c> still binds.
    /// </remarks>
    void IMap.Clear()
    {
        ((ICollection<KeyValuePair<TKey, TValue>>)this).Clear();
    }

    /// <summary>
    /// Default <see cref="IMap.NilKeyEntry"/> for any <see cref="IMap{TKey, TValue}"/> — asks the
    /// comma-ok indexer about the nil key, which both the concrete map and the generated named-map
    /// wrappers already answer. A value-type key can never BE nil, and that test is a JIT-time
    /// constant, so those instantiations fold to a constant <c>(false, null)</c>.
    /// </summary>
    (bool present, object? value) IMap.NilKeyEntry
    {
        get
        {
            if (typeof(TKey).IsValueType)
                return (false, null);

            (TValue value, bool present) = this[default!, true];

            return (present, value);
        }
    }

    // Reflect's object-form map operations (trim stage 3a; see IGoReflectMap): the bodies the reflect bridge closed
    // over (TKey, TValue) with MakeGenericMethod, compiled here for every map type the program has.
    Type IGoReflectMap.ReflectKeyType => typeof(TKey);

    Type IGoReflectMap.ReflectElemType => typeof(TValue);

    void IGoReflectMap.ReflectSet(object? key, object? value) => ((IDictionary<TKey, TValue>)this)[(TKey)key!] = (TValue)value!;

    // The same Remove the bridge called through IMap<TKey, TValue>, so golib's dedicated NIL-key slot is reached: the
    // backing Dictionary cannot hold a null key and the non-generic surface cannot see that entry.
    void IGoReflectMap.ReflectDelete(object? key) => ((IMap<TKey, TValue>)this).Remove((TKey)key!);

    // Through the comma-ok indexer, so the NIL key is found like any other.
    bool IGoReflectMap.ReflectTryGet(object? key, out object? value)
    {
        (TValue found, bool present) = this[(TKey)key!, true];
        value = present ? found : null;
        return present;
    }
}

/// <summary>
/// Reflect's object-form operations on a live map (<c>GoReflect.SetMapEntry</c>, <c>DeleteMapEntry</c>,
/// <c>TryGetMapEntry</c>), implemented once, generically, by <see cref="IMap{TKey, TValue}"/>'s default members.
/// </summary>
/// <remarks>
/// Trim stage 3a (docs/PLAN-golib-full-trim.md, section 9): the bridge closed a generic helper over the key and element
/// types with <c>MakeGenericMethod</c>, which Native AOT cannot do for a value-type instantiation it never compiled. A
/// default member of a generic interface is compiled for every implementing type the program has, and a generated
/// named-map wrapper inherits it. PUBLIC only because <see cref="IMap{TKey, TValue}"/> is.
/// </remarks>
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public interface IGoReflectMap
{
    /// <summary>The map's key type.</summary>
    Type ReflectKeyType { get; }

    /// <summary>The map's element type.</summary>
    Type ReflectElemType { get; }

    /// <summary>Stores <paramref name="value"/> under <paramref name="key"/> (<c>reflect.Value.SetMapIndex</c>).</summary>
    void ReflectSet(object? key, object? value);

    /// <summary>Deletes the entry under <paramref name="key"/>; an absent key is a no-op, as Go's <c>delete</c> is.</summary>
    void ReflectDelete(object? key);

    /// <summary>Reads the entry under <paramref name="key"/>, with Go's comma-ok presence.</summary>
    bool ReflectTryGet(object? key, out object? value);

    /// <summary>The map's entries under keys that are not nil, as its own types; null for a nil map or another implementer.</summary>
    IDictionary? ReflectEntries => null;
}

/// <summary>
/// One entry of a live map, read from its store: what reflect's type layout measures an array or pointer
/// side from (<c>GoReflect.MapElemArrayDims</c>). Go's range contract snapshots every entry before it
/// produces one, which is right for a range and O(n) for a question about a single entry.
/// </summary>
internal interface IGoReflectMapFirstEntry
{
    /// <summary>Reads one entry (the nil-key entry first, as a range does); false when the map is empty.</summary>
    bool ReflectFirstEntry(out object? key, out object? value);

    /// <summary>
    /// The map's store, the identity a creation site's recorded array lengths are keyed on
    /// (<c>GoReflect.WithMapElemDims</c>); null for a nil map.
    /// </summary>
    object? ReflectStore { get; }
}

[System.Diagnostics.DebuggerDisplay("len = {Count}")]
[System.Diagnostics.DebuggerTypeProxy(typeof(map<,>.DebugView))]
public readonly struct map<TKey, TValue> : IMap<TKey, TValue>, ISupportMake<map<TKey, TValue>>, IGoReflectMapFirstEntry where TKey : notnull
{
    // The debugger's view (DebuggerTypeProxy): the map's key/value pairs, the nil-key entry first. It
    // reads the store DIRECTLY rather than through Go's range contract (enumerateStore), so expanding a
    // huge map costs SHOWN entries, not the whole map; More counts the rest. A Go map takes no lock, so
    // the view takes none, and a write that lands while the debugger reads (another thread left
    // running) ends the read early: the view shows what it read instead of throwing into the debugger.
    internal sealed class DebugView(map<TKey, TValue> value)
    {
        private const int Shown = 1000;

        private KeyValuePair<TKey, TValue>[]? m_items;
        private int m_more;

        public int Count => value.Count;

        [System.Diagnostics.DebuggerBrowsable(System.Diagnostics.DebuggerBrowsableState.RootHidden)]
        public KeyValuePair<TKey, TValue>[] Items
        {
            get
            {
                read();
                return m_items!;
            }
        }

        public int More
        {
            get
            {
                read();
                return m_more;
            }
        }

        private void read()
        {
            if (m_items is not null)
                return;

            NilKeyDictionary? store = value.Entries;
            List<KeyValuePair<TKey, TValue>> items = new(Math.Min(value.Count, Shown));

            if (store is not null)
            {
                if (store.HasNilKey)
                    items.Add(new KeyValuePair<TKey, TValue>(default!, store.NilKeyValue));

                try
                {
                    foreach (KeyValuePair<TKey, TValue> pair in store)
                    {
                        if (items.Count == Shown)
                            break;

                        items.Add(pair);
                    }
                }
                catch (InvalidOperationException)
                {
                    // Written while the debugger read it.
                }
            }

            m_items = items.ToArray();
            m_more = Math.Max(0, value.Count - m_items.Length);
        }
    }

    /// <summary>
    /// The backing store — a <see cref="Dictionary{TKey, TValue}"/> that additionally carries Go's
    /// NIL-KEY slot. Go's map accepts a nil key whenever the key type can be nil (<c>map[any]V</c>,
    /// <c>map[error]V</c>, <c>map[*T]V</c>, a named-interface key…), while
    /// <see cref="Dictionary{TKey, TValue}"/> rejects one with an
    /// <see cref="System.ArgumentNullException"/> before the comparer is ever consulted — so the nil
    /// entry gets a slot of its own instead of a bucket.
    /// </summary>
    /// <remarks>
    /// The slot belongs to the STORE, not to this struct. A Go map is a reference type: every copy
    /// of a <c>map&lt;TKey, TValue&gt;</c> value must observe the same nil entry, and a field on the
    /// struct would make a write through one copy invisible through another. DERIVING from
    /// Dictionary (rather than wrapping it) also keeps the struct exactly one reference wide — no
    /// extra allocation, no widened value — and leaves every existing Dictionary interop path (the
    /// implicit conversions, <c>Keys</c>/<c>Values</c>, the <see cref="ICollection{T}"/> casts, the
    /// reflection bridge's backing-field probe) binding exactly as before.
    /// </remarks>
    private sealed class NilKeyDictionary : Dictionary<TKey, TValue>, ILinkedMapStore
    {
        public NilKeyDictionary() : base(s_comparer)
        {
        }

        public NilKeyDictionary(int capacity) : base(capacity, s_comparer)
        {
        }

        public NilKeyDictionary(IDictionary<TKey, TValue> source) : base(source, s_comparer)
        {
        }

        public NilKeyDictionary(IEnumerable<KeyValuePair<TKey, TValue>> source) : base(source, s_comparer)
        {
        }

        /// <summary>Gets or sets a flag indicating whether an entry is stored under the nil key.</summary>
        public bool HasNilKey;

        /// <summary>Gets or sets the value stored under the nil key (meaningful only when <see cref="HasNilKey"/>).</summary>
        public TValue NilKeyValue = default!;

        /// <summary>
        /// Counts the overwrites that REPLACED a stored key (a signed zero; see setReplacingKey). A
        /// range over a store where this is non-zero re-reads the stored key of a zero-bearing entry,
        /// since a key it snapshotted can have been replaced underneath it.
        /// </summary>
        public int KeyEpoch;

        /// <summary>
        /// The memory profile's model of Go's table (see <c>Growth model</c> below): Go's entry count at
        /// which the modelled table next grows. It encodes the whole table state, since Go's schedule gives
        /// every state a distinct mark: 0 no group yet, 8 one small group, and otherwise
        /// <c>tables * capacity * 7/8</c>, where only a 1024-slot table ever shares the map with another.
        /// </summary>
        public int GoGrowAt;

        /// <summary>Whether a sample was ever taken from this map's modelled storage (see setSampled).</summary>
        public bool GoSampled;

        /// <summary>The stores of the other map types this map was read as, or null (see <see cref="LinkedMapStores"/>).</summary>
        public LinkedMapStores? Links { get; set; }

        void ILinkedMapStore.CopyTo(ILinkedMapStore other)
        {
            if (!typeof(TKey).IsValueType && HasNilKey)
            {
                TKey nilKey = default!;
                other.Store(ref Unsafe.As<TKey, byte>(ref nilKey), ref Unsafe.As<TValue, byte>(ref NilKeyValue));
            }

            foreach ((TKey entryKey, TValue entryValue) in this)
            {
                TKey key = entryKey;
                TValue value = entryValue;
                other.Store(ref Unsafe.As<TKey, byte>(ref key), ref Unsafe.As<TValue, byte>(ref value));
            }
        }

        void ILinkedMapStore.Store(ref byte key, ref byte value) => over(this).storeEntry(Unsafe.As<byte, TKey>(ref key), Unsafe.As<byte, TValue>(ref value));

        void ILinkedMapStore.Delete(ref byte key) => over(this).removeEntry(Unsafe.As<byte, TKey>(ref key));

        void ILinkedMapStore.Empty() => over(this).clearEntries();
    }

    // Go compares interface KEYS by (dynamic type, dynamic value) — the same relation `==` uses — but
    // a converted interface value is presented through whichever generated adapter its current static
    // interface calls for, so Dictionary's default comparer (wrapper identity) makes the SAME Go key
    // unfindable after a type assertion. Null for every other key type, which keeps
    // EqualityComparer<TKey>.Default's fast path. See GoEqualityComparer.
    private static readonly IEqualityComparer<TKey>? s_comparer = GoEqualityComparer.ForKeys<TKey>();

    // Go's map hashes an INTERFACE key's dynamic value before it touches the table, so an
    // unhashable one (a slice, map or func) panics on every operation -- including on an empty or nil
    // map, where Dictionary never hashes. A per-instantiation constant: no other key type pays.
    private static readonly bool s_hashMayPanic = typeof(TKey).IsInterface || typeof(TKey) == typeof(object);

    // A CONCRETE key type with an interface part (`[1]any`, a struct with an `any` field) is refused the same way on
    // an empty or nil map, where Dictionary never hashes: Go's hash follows the dynamic values inside the key and
    // panics ("hash of unhashable type func()") even there. A store, and a lookup or delete on a populated map, hash
    // the key, and the hash checks each interface part itself (array<T>.GetHashCode, go.golib.HashCode.Combine), with
    // no box and no reflection. Decided once per key type; no other key type pays.
    private static readonly bool s_refusalMayPanic = s_hashMayPanic || GoEqualityComparer.HasInterfaceParts(typeof(TKey));

    // Go REPLACES the stored key on an overwrite when == admits distinguishable keys (NeedKeyUpdate),
    // and for a Go program the observable case is a signed zero: `m[+0] = v; m[-0] = v` keeps -0.
    // Dictionary keeps the FIRST key and has no way to replace one. A per-instantiation constant.
    private static readonly bool s_keyMayNeedUpdate = GoEqualityComparer.MayHoldSignedZero(typeof(TKey));

    // A Go map KEY is a value, so storing one copies it. golib's array<T> (and any value type carrying
    // one -- IGoValueClone) is a struct over a SHARED T[] backing, so a stored key that is the caller's
    // array ALIASES it and moves with the caller's later writes: runtime's TestBigItems mutates key[37]
    // between inserts of `m[key] = key` and every stored key followed the buffer ("missing key"). The
    // predicate is array<T>.s_elementNeedsDeepCopy's, the one definition of "a Go copy must re-copy this":
    // an array kind that is not a slice (a slice key cannot exist in Go), or a value-clone struct. An
    // INTERFACE key decides per value (keyNeedsClone). A per-instantiation constant otherwise.
    private static readonly bool s_keyNeedsClone =
        (typeof(IArray).IsAssignableFrom(typeof(TKey)) && !typeof(ISlice).IsAssignableFrom(typeof(TKey))) ||
        typeof(IGoValueClone).IsAssignableFrom(typeof(TKey));

    private static readonly bool s_keyMayHoldClonable = typeof(TKey).IsInterface || typeof(TKey) == typeof(object);

    // In a slot that is read as another map type (LinkedMapStores) this holds that type's store: null and identity are
    // asked of it, and nothing else is. What reads or writes entries asks Entries, or takes the isLinked branch.
    private readonly NilKeyDictionary m_map;

    private NilKeyDictionary Entries
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => !LinkedMapStores.InUse || holdsOwnType ? m_map : ownStore(slot)!;
    }

    // The one field of a map as an object. The class is sealed, so of a field declared as a NilKeyDictionary the compiler knows
    // the type of what it holds, however it is read: a test for that type is then always true (Native AOT answered so).
    private readonly struct AnyStore
    {
#pragma warning disable CS0649 // never assigned: a map is read as this struct
        public readonly object? Value;
#pragma warning restore CS0649
    }

    private object? slot
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => Unsafe.As<map<TKey, TValue>, AnyStore>(ref Unsafe.AsRef(in this)).Value;
    }

    // Asked of every map once a program has read one as another type, and answered in place: only a map that was read so
    // goes on to ownStore or to the linked changes. The store cannot be marked instead. A slot that is read as another type
    // may be given a map made before or after, which nothing has marked, and the type of its store always tells.
    private bool holdsOwnType
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => slot is not { } store || store.GetType() == typeof(NilKeyDictionary);
    }

    // Whether a change of this map has to be made in other stores as well, or in a store that is not in the slot.
    private bool isLinked
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => LinkedMapStores.InUse && (!holdsOwnType || m_map is { Links: not null });
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static NilKeyDictionary? ownStore(object? store) => store switch
    {
        null => null,
        NilKeyDictionary own => own,
        _ => (NilKeyDictionary)LinkedMapStores.Of((ILinkedMapStore)store, typeof(NilKeyDictionary), static () => new NilKeyDictionary())
    };

    private static map<TKey, TValue> over(NilKeyDictionary store) => Unsafe.As<NilKeyDictionary, map<TKey, TValue>>(ref store);

    // Each of these charges ONE object: the store itself. The bucket and entry arrays Dictionary
    // allocates behind its own constructor are BCL-internal and uncharged by policy — Go's own
    // make(map) allocates an hmap plus its buckets, so the two runtimes differ here by exactly the
    // structures neither exposes. See AllocationCounter's coverage statement.
    public map()
    {
        m_map = new NilKeyDictionary();
        AllocationCounter.Count();
    }

    // A size hint is ADVICE, never an error, in Go: runtime.makemap clamps `hint < 0` to 0
    // (map_swiss.go:72) and makemap64 clamps a hint that does not fit an int to 0 (:33), so
    // `make(map[int]int, n)` with a negative or oversized runtime n yields an empty map. Dictionary's
    // capacity argument throws on a negative value instead, which turned internal/runtime/maps'
    // TestTableGroupCount/makemap*/n=-1 cases into a host exception where Go passes.
    public map(nint size)
    {
        m_map = new NilKeyDictionary(size < 0 || size > int.MaxValue ? 0 : (int)size);
        AllocationCounter.Count();
        growHinted(m_map, size);
    }

    public map(IEnumerable<KeyValuePair<TKey, TValue>> map)
    {
        // A value-type key can never BE nil — a JIT-time constant — so no source can carry a nil-key
        // entry and Dictionary's own bulk copy applies exactly as it did before nil keys existed.
        if (typeof(TKey).IsValueType)
        {
            m_map = new NilKeyDictionary(map);
            AllocationCounter.Count();
            return;
        }

        // A concrete golib map copies through its store directly, carrying the nil-key entry over as
        // the slot it is (no Dictionary constructor would accept it as a pair).
        if (map is map<TKey, TValue> source)
        {
            NilKeyDictionary? entries = source.Entries;
            m_map = entries is null ? new NilKeyDictionary() : new NilKeyDictionary((IDictionary<TKey, TValue>)entries);
            AllocationCounter.Count();

            if (entries is { HasNilKey: true })
            {
                m_map.NilKeyValue = entries.NilKeyValue;
                m_map.HasNilKey = true;
            }

            return;
        }

        // Any other source — a generated named-map wrapper, a plain Dictionary — is copied entry by
        // entry through the indexer, so a null key ROUTES to the slot rather than throwing.
        m_map = new NilKeyDictionary();
        AllocationCounter.Count();

        foreach (KeyValuePair<TKey, TValue> entry in map)
            this[entry.Key] = entry.Value;
    }

    // Reports whether key is Go's NIL key. `typeof(TKey).IsValueType` is a JIT-time constant, so for
    // a value-type key — the overwhelmingly common shape, and the one PerfMap measures — this test
    // and every nil-slot branch it guards are folded away entirely: those instantiations compile to
    // exactly the code they had before nil keys were supported. Only a reference-typed key (`any`,
    // an interface, `*T`, a func/map/slice-typed key) pays a null check. A POINTER key type also routes
    // the nil literal's NilBox to the slot: it and a zero's null are one Go nil (PointerNilIdentity), so a
    // `map[*T]V` holds one nil key however the nil was made. An interface key type keeps them apart.
    private static bool isNilKey(TKey key)
    {
        return !typeof(TKey).IsValueType && ((object?)key is null || PointerNilIdentity<TKey>.IsPointerType && PointerNilIdentity<TKey>.IsNil(key));
    }

    /// <inheritdoc />
    public int Count
    {
        get
        {
            if (m_map is null)
                return 0;

            // The nil entry counts toward len(m) like any other key.
            NilKeyDictionary entries = Entries;
            return !typeof(TKey).IsValueType && entries.HasNilKey ? entries.Count + 1 : entries.Count;
        }
    }

    public TValue this[TKey key]
    {
        // Reading from a nil map yields the zero value in Go, so route through the
        // null-safe TryGetValue rather than dereferencing m_map directly.
        get => TryGetValue(key, out TValue? value) ? value : GoZeroUnchecked<TValue>();
        set
        {
            // Writing to a nil map panics in Go ("assignment to entry in nil map").
            if (m_map is null)
                throw RuntimeErrorPanic.NilMapAssignment(typeof(TKey), typeof(TValue));

            if (isLinked)
            {
                storeLinked(key, value);
                return;
            }

            if (s_keyMayBeType && GoReflect.CarriersInUse)
                key = entryKey(m_map, key);

            if (isNilKey(key))
                setNilKey(value);
            else if (s_keyMayNeedUpdate && keyCarriesZero(key))
                setReplacingKey(key, value);
            else if (s_keyNeedsClone || s_keyMayHoldClonable && keyNeedsClone(key))
                setCopyingKey(key, value);
            else
                m_map[key] = value;

            noteStore();
        }
    }

    public (TValue, bool) this[TKey key, bool _]
    {
        // Comma-ok read of a nil (or absent) key yields (zero, false).
        get => TryGetValue(key, out TValue? value) ? (value!, true) : (GoZeroUnchecked<TValue>(), false);
    }

    /// <summary>
    /// Reads an element whose Go ZERO VALUE carries run-time SHAPE its C# type does not, taking
    /// that zero from the CALL SITE — Go's <c>m[k]</c> where the element is a fixed-size array.
    /// </summary>
    /// <param name="key">Key to read.</param>
    /// <param name="zero">
    /// Factory for the element type's Go zero value, invoked ONLY on a miss. The converter emits a
    /// non-capturing lambda, so the delegate is cached and a HIT costs nothing beyond the read.
    /// </param>
    /// <remarks>
    /// <para>
    /// A Go map read of an absent key — including every read of a NIL map — yields the element
    /// type's zero value, and for a fixed-size array that zero is <c>[N]T</c> with N zeroed
    /// elements. <c>default(array&lt;T&gt;)</c> is a LENGTH-ZERO array instead (the Go length lives
    /// only in the instance — see <see cref="IGoZeroShaped"/>), so the first index into a missed
    /// entry panicked <c>index out of range [0] with length 0</c> where Go reads a zero. The live
    /// witness is <c>html</c>'s <c>unescapeEntity</c>, whose <c>entity2 map[string][2]rune</c> miss
    /// is the NORMAL path for any text whose <c>&amp;…</c> run is not a two-rune entity.
    /// </para>
    /// <para>
    /// The shape cannot come from the map: it is a property of the Go map TYPE, and neither
    /// <c>map&lt;TKey, TValue&gt;</c> nor a <c>default</c> (nil) one carries it — inferring it from
    /// an existing entry would answer only for a POPULATED map and guess for an empty or nil one.
    /// The READ SITE always knows it statically, and it is the same zero-value ladder every
    /// declaration site already uses (the converter's <c>zeroValueInitializer</c>); this overload is
    /// the seat that ladder had nowhere to sit for a map read.
    /// </para>
    /// </remarks>
    public TValue this[TKey key, Func<TValue> zero] => TryGetValue(key, out TValue? value) ? value : missZero(zero);

    /// <summary>
    /// Comma-ok form of the shaped-zero read — Go's <c>v, ok := m[k]</c> where the element type's
    /// zero value carries shape. See <see cref="this[TKey, Func{TValue}]"/>.
    /// </summary>
    /// <param name="key">Key to read.</param>
    /// <param name="zero">Factory for the element's Go zero value, invoked ONLY on a miss.</param>
    /// <param name="_">Overload discriminator (the emitted <c>ꟷ</c>).</param>
    public (TValue, bool) this[TKey key, Func<TValue> zero, bool _] => TryGetValue(key, out TValue? value) ? (value!, true) : (missZero(zero), false);

    // The zero a miss reads. Generic code passes builtin.GoZero, which refuses by name for an element that is an unnamed
    // array: `func (c *Cache[K, V]) Get(k K) (V, bool)` cannot say how long V's zero is. The map often can, exactly: the
    // site that made it recorded the length, or an entry has it. An empty map no site gave a length still refuses. The
    // test is a per-T constant, asked only on a miss.
    private TValue missZero(Func<TValue> zero)
    {
        if (typeof(TValue).IsValueType && UnsizedZeroRefuses(zero) && GoReflect.MapElemArrayDims(this) is { Length: > 0 } dims)
            return (TValue)GoReflect.MakeSizedArray(typeof(TValue), dims, 0);

        return zero();
    }

    /// <inheritdoc />
    public void Add(TKey key, TValue value)
    {
        // Adding to a nil map panics in Go, the same as an index assignment.
        if (m_map is null)
            throw RuntimeErrorPanic.NilMapAssignment(typeof(TKey), typeof(TValue));

        if (isLinked)
        {
            addLinked(key, value);
            return;
        }

        if (s_keyMayBeType && GoReflect.CarriersInUse)
            key = entryKey(m_map, key);

        if (isNilKey(key))
            addNilKey(value);
        else
            m_map.Add(storableKey(key), value);

        noteStore();
    }

    // Set writes a key with Go's OVERWRITE semantics (unlike Add, which throws on a duplicate
    // key). It exists so a nested map assignment `m[k1][k2] = v` can emit as
    // `m[k1].Set(k2, v)`: `m[k1]` returns a map VALUE (readonly struct), and a C# indexer
    // SETTER cannot run on that rvalue (CS1612) — but a METHOD can, and it mutates the shared
    // backing dictionary, so the write is visible through the original (internal/dag).
    public void Set(TKey key, TValue value)
    {
        if (m_map is null)
            throw RuntimeErrorPanic.NilMapAssignment(typeof(TKey), typeof(TValue));

        if (isLinked)
        {
            storeLinked(key, value);
            return;
        }

        storeEntry(key, value);
        noteStore();
    }

    private void storeEntry(TKey key, TValue value)
    {
        if (s_keyMayBeType && GoReflect.CarriersInUse)
            key = entryKey(m_map, key);

        if (isNilKey(key))
            setNilKey(value);
        else if (s_keyMayNeedUpdate && keyCarriesZero(key))
            setReplacingKey(key, value);
        else if (s_keyNeedsClone || s_keyMayHoldClonable && keyNeedsClone(key))
            setCopyingKey(key, value);
        else
            m_map[key] = value;
    }

    /// <inheritdoc />
    public bool Remove(TKey key) => isLinked ? removeLinked(key) : removeEntry(key);

    private bool removeEntry(TKey key)
    {
        if (isNilKey(key))
            return removeNilKey();

        // delete() on a nil map is a no-op in Go (no panic) -- but the key is hashed first, so an
        // unhashable one still panics there.
        if (s_refusalMayPanic && m_map is not { Count: > 0 })
            GoEqualityComparer.CheckHashable(key);

        if (m_map is null)
            return false;

        return m_map.Remove(s_keyMayBeType && GoReflect.CarriersInUse ? entryKey(m_map, key) : key);
    }

    public void Clear()
    {
        // clear() on a nil map is a no-op in Go.
        if (m_map is null)
            return;

        if (isLinked)
            clearLinked();
        else
            clearEntries();
    }

    private void clearEntries()
    {
        m_map.Clear();

        if (!typeof(TKey).IsValueType)
        {
            m_map.HasNilKey = false;
            m_map.NilKeyValue = default!;
        }
    }

    /// <inheritdoc />
    public bool TryGetValue(TKey key, out TValue value)
    {
        if (isNilKey(key))
            return tryGetNilKey(out value);

        NilKeyDictionary? entries = Entries;

        // A populated store hashes the key itself; an empty or nil one does not, and Go still does.
        if (s_refusalMayPanic && entries is not { Count: > 0 })
            GoEqualityComparer.CheckHashable(key);

        if (entries is not null)
            return entries.TryGetValue(key, out value!) || s_keyMayBeType && GoReflect.CarriersInUse && entries.TryGetValue(entryKey(entries, key), out value!);

        value = default!;
        return false;
    }

    // A reflect.Type can be equal to one that the map has though the two differ (GoReflect.SharedTypes.cs). Every operation asks what == asks:
    // it is about the entry of the key itself, and without one about that of an equal key, whose key it keeps.
    private static readonly bool s_keyMayBeType = typeof(TKey).IsInterface || typeof(TKey) == typeof(object);

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static TKey entryKey(NilKeyDictionary entries, TKey key)
    {
        if (GoReflect.SharedTypeOf(key) is not { } shared || entries.ContainsKey(key))
            return key;

        TKey found = key;
        int count = 0;

        for (int next = 0; shared.NextRelative(ref next) is { } relative;)
        {
            if (relative is TKey other && entries.ContainsKey(other) && count++ == 0)
                found = other;
        }

        if (count < 2)
            return found;

        // Several are equal to it, and differ from each other: the first in the order in which a range goes.
        foreach (TKey stored in entries.Keys)
        {
            if (GoReflect.SharedTypeOf(stored) is { } type && shared.MayBe(type))
                return stored;
        }

        return found;
    }

    /// <inheritdoc />
    public bool ContainsKey(TKey key)
    {
        NilKeyDictionary? entries = Entries;

        if (isNilKey(key))
            return entries is { HasNilKey: true };

        if (s_refusalMayPanic && entries is not { Count: > 0 })
            GoEqualityComparer.CheckHashable(key);

        // A nil map contains no keys.
        return entries is not null && (entries.ContainsKey(key) || s_keyMayBeType && GoReflect.CarriersInUse && entries.ContainsKey(entryKey(entries, key)));
    }

    #region [ Linked stores ]

    // The four changes of a map that was read as another map type: this type's store changes as it does
    // elsewhere, and then the stores it is linked to. Out of line, behind isLinked.

    [MethodImpl(MethodImplOptions.NoInlining)]
    private void storeLinked(TKey key, TValue value)
    {
        map<TKey, TValue> own = over(Entries);
        own.storeEntry(key, value);
        own.noteStore();
        own.m_map.Links?.Store(own.m_map, ref Unsafe.As<TKey, byte>(ref key), ref Unsafe.As<TValue, byte>(ref value));
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private void addLinked(TKey key, TValue value)
    {
        if (ContainsKey(key))
            throw new System.ArgumentException("An item with the same key has already been added.", nameof(key));

        storeLinked(key, value);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private bool removeLinked(TKey key)
    {
        if (m_map is null)
            return removeEntry(key);

        map<TKey, TValue> own = over(Entries);
        bool removed = own.removeEntry(key);

        if (removed)
            own.m_map.Links?.Delete(own.m_map, ref Unsafe.As<TKey, byte>(ref key));

        return removed;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private void clearLinked()
    {
        map<TKey, TValue> own = over(Entries);
        own.clearEntries();
        own.m_map.Links?.Empty(own.m_map);
    }

    #endregion

    #region [ Key replacement ]

    // Whether a key may carry a zero whose sign an overwrite must keep. The typeof tests are JIT-time
    // constants, so a raw float or complex key reads its own value without boxing; any other
    // signed-zero-capable key (an interface, a struct or array holding a float, a defined float type)
    // takes the general test, which is conservative for the composite shapes.
    private static bool keyCarriesZero(TKey key)
    {
        // A reference-type key runs SHARED generic code, where each typeof(TKey) test below is a
        // run-time lookup rather than a constant; send it straight to the general test.
        if (!typeof(TKey).IsValueType)
            return GoEqualityComparer.KeyMayCarryZero(key);

        if (typeof(TKey) == typeof(double))
            return (double)(object)key! == 0;

        if (typeof(TKey) == typeof(float))
            return (float)(object)key! == 0;

        if (typeof(TKey) == typeof(System.Numerics.Complex))
            return ((System.Numerics.Complex)(object)key!).Real == 0 || ((System.Numerics.Complex)(object)key!).Imaginary == 0;

        return GoEqualityComparer.KeyMayCarryZero(key);
    }

    // Go's key update. Dictionary cannot replace a stored key in place, so an existing entry is
    // removed and re-added under the new key. Remove puts the freed entry on Dictionary's free list
    // and the very next Add takes it, so the entry keeps its position and the enumeration order
    // holds -- a BCL implementation fact, guarded loudly by GolibTests (MapKeyReplacementTests).
    // An absent key (a NaN, which equals nothing, is always absent) takes the ordinary store.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private void setReplacingKey(TKey key, TValue value)
    {
        if (m_map.Remove(key))
        {
            m_map.Add(storableKey(key), value);
            m_map.KeyEpoch++;
        }
        else
        {
            m_map.Add(storableKey(key), value);
        }
    }

    // A NEW key is stored as a COPY (see s_keyNeedsClone); an existing one keeps its stored key, which is
    // what Go does on an overwrite (only NeedKeyUpdate's signed zero replaces it -- setReplacingKey). The
    // extra lookup is paid only by a clone-needing key.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private void setCopyingKey(TKey key, TValue value)
    {
        if (m_map.ContainsKey(key))
            m_map[key] = value;
        else
            m_map.Add(storableKey(key), value);
    }

    // The key as the store must hold it: a copy when it carries shared backing, else itself.
    private static TKey storableKey(TKey key) =>
        s_keyNeedsClone || s_keyMayHoldClonable && keyNeedsClone(key) ? (TKey)((ICloneable)key!).Clone() : key;

    // An INTERFACE key's dynamic value decides (the same predicate as s_keyNeedsClone, per value).
    private static bool keyNeedsClone(TKey key) =>
        key is IArray and not ISlice || key is IGoValueClone;

    // The key a range must produce for a snapshotted entry when a key was replaced during the range:
    // the stored one, found by the store's own comparer. Paid only after a replacement happened.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static TKey storedKey(NilKeyDictionary store, TKey snapshotKey)
    {
        foreach (TKey key in store.Keys)
        {
            if (store.Comparer.Equals(key, snapshotKey))
                return key;
        }

        return snapshotKey;
    }

    #endregion

    #region [ Growth model ]

    // The memory profile's MODEL of Go's map growth (COORD ruling 2026-09-26 19:01): Go's map allocates its
    // storage at fixed entry counts, and runtime/pprof's TestHeapRuntimeFrames reads those samples under the
    // inserting function, while the Dictionary here grows inside the BCL, where nothing charges it. So each
    // store that takes the map past the mark charges what go1.24.13's swiss map (internal/runtime/maps)
    // allocates at that insert, with Go's sizes, through GoMemProfile.ChargeBytes, whose samples walk the
    // stack to the Go function that stored. The schedule, for an empty map:
    //   - the 1st insert: growToSmall, one group of 8 slots;
    //   - the 9th: growToTable, new(table), a 16-slot table's 2 groups, and make([]*table, 1);
    //   - past 7/8 load: table.grow, new(table) and the groups of a table twice the size, up to 1024 slots;
    //   - past 1024 slots: table.split, two 1024-slot tables per table, and the directory doubled once.
    // make(map, hint) with hint > 8 charges NewMap's directory and tables at make. The model is state only
    // (GoGrowAt) plus, for a map a sample was taken from, the stand-ins its storage lives with.
    //
    // Differences, stated rather than modelled: Go keeps a non-escaping map's first group on the stack, and
    // its header too (both uncharged in Go); a delete here always frees its slot, where Go sometimes leaves
    // a tombstone that brings the next growth forward; a split here happens to every table at once, where
    // Go splits each table when its own share fills; a map literal grows from empty, where Go makes it with
    // its length as the hint; and a map built from another (the enumerable constructor) is not charged.
    // And the model is compiled out of a program that cannot reach runtime/pprof, so such a program that
    // sets MemProfileRate > 0 itself samples golib's other allocation doors but not a map's growth.
    // AllocationCounter (testing.AllocsPerRun) is untouched: it counts the store object only, by policy.

    // The model exists only in a program that can reach runtime/pprof (COORD ruling 2026-09-29 08:43,
    // option (a)): GoMemProfile.PprofReachable is a static readonly the JIT folds, so without runtime/pprof
    // a store compiles to exactly what it was before the model, with no mark load and no compare. With it,
    // the store gains one compare against the mark and a branch. len(m) is read without the nil-key slot for
    // a value-type key (a JIT-time constant, so that test folds away). Everything else, the rate included,
    // is behind the branch, which a map takes only at the entry counts where Go's grows, whether or not the
    // rate is above 0: at rate 0 the model still advances, charging nothing.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private void noteStore()
    {
        if (GoMemProfile.PprofReachable && (typeof(TKey).IsValueType ? m_map.Count : Count) > m_map.GoGrowAt)
            growModel(m_map, Count);
    }

    // Advances the model to hold count entries. Only the step this very insert takes is charged: a step
    // the model missed while the profile was off happened in Go unsampled, and its tables are gone now.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void growModel(NilKeyDictionary store, int count)
    {
        bool profiling = GoMemProfile.Rate > 0;

        while (count > store.GoGrowAt)
            growStep(store, charge: profiling && count == store.GoGrowAt + 1);
    }

    // The stand-ins a SAMPLED map's current tables and directory live and die with, kept beside the store
    // rather than on it so an unsampled map carries nothing: replacing one at a growth frees the old.
    private sealed class GoSampledStorage
    {
        public object? Tables, Directory;
    }

    private static readonly ConditionalWeakTable<NilKeyDictionary, GoSampledStorage> s_sampledStorage = new();

    // The table is consulted only for a map already sampled (GoSampled): a lookup hashes the store's
    // identity, which a growth step must not pay for a map nothing was ever sampled from.
    private static void setSampled(NilKeyDictionary store, object? tables, object? directory, bool replacesDirectory)
    {
        if (store.GoSampled && s_sampledStorage.TryGetValue(store, out GoSampledStorage? sampled))
        {
            sampled.Tables = tables;

            if (replacesDirectory)
                sampled.Directory = directory;
        }
        else if (tables is not null || directory is not null)
        {
            store.GoSampled = true;
            s_sampledStorage.AddOrUpdate(store, new GoSampledStorage { Tables = tables, Directory = directory });
        }
    }

    private static void growStep(NilKeyDictionary store, bool charge)
    {
        int mark = store.GoGrowAt;

        if (mark == 0)
        {
            // growToSmall: one group.
            setSampled(store, charge ? chargeTables(1, 0, GoMapLayout.GroupBytes) : null, null, replacesDirectory: false);
            store.GoGrowAt = GroupSlots;
            return;
        }

        if (mark == GroupSlots)
        {
            // growToTable: a 16-slot table, then its one-entry directory.
            object? table = charge ? chargeTables(1, 2 * GroupSlots, 0) : null;
            setSampled(store, table, charge ? chargeDirectory(1) : null, replacesDirectory: true);
            store.GoGrowAt = growthLeft(2 * GroupSlots);
            return;
        }

        (int tables, int capacity) = decodeMark(mark);

        if (2 * capacity <= GoMaxTableCapacity)
        {
            // table.grow: each table replaced by one twice its size.
            setSampled(store, charge ? chargeTables(tables, 2 * capacity, 0) : null, null, replacesDirectory: false);
            store.GoGrowAt = tables * growthLeft(2 * capacity);
            return;
        }

        // table.split: each full table replaced by two, and the directory doubled once (by the first split;
        // the rest find their local depth already below the new global depth).
        object? replaced = null, directory = null;

        for (int i = 0; i < tables; i++)
        {
            if (charge && GoMapLayout.Sized)
            {
                chargeTable(ref replaced, GoMaxTableCapacity);
                chargeTable(ref replaced, GoMaxTableCapacity);
            }

            if (i == 0 && charge)
                directory = chargeDirectory(2 * tables);
        }

        setSampled(store, replaced, directory, replacesDirectory: true);
        store.GoGrowAt = 2 * tables * growthLeft(GoMaxTableCapacity);
    }

    // make(map, hint): NewMap sizes a directory of tables to hold hint entries at 7/8 load, and allocates it
    // at make. A hint of 8 or less allocates nothing until the first insert.
    private static void growHinted(NilKeyDictionary store, nint hint)
    {
        if (!GoMemProfile.PprofReachable || hint <= GroupSlots || hint > int.MaxValue)
            return;

        long target = (long)hint * GroupSlots / 7;
        long directory = alignUpPow2((target + GoMaxTableCapacity - 1) / GoMaxTableCapacity);

        if (directory > int.MaxValue / (2 * GoMaxTableCapacity))
            return;

        int capacity = (int)alignUpPow2(System.Math.Max(GroupSlots, target / directory));

        store.GoGrowAt = (int)directory * growthLeft(capacity);

        if (GoMemProfile.Rate <= 0)
            return;

        object? charged = chargeDirectory((int)directory);
        setSampled(store, chargeTables((int)directory, capacity, 0), charged, replacesDirectory: true);
    }

    // Charges `tables` tables of `capacity` slots (newTable: new(table), then its groups), or, for the
    // small map, `groupBytes` alone. Returns the stand-in the allocations live and die with.
    // The stand-in is made only when a charge is sampled, so an unsampled growth allocates nothing.
    private static object? chargeTables(int tables, int capacity, long groupBytes)
    {
        object? allocation = null;

        if (!GoMapLayout.Sized)
            return null;

        if (capacity == 0)
        {
            GoMemProfile.ChargeBytes(ref allocation, groupBytes, GoMapLayout.GroupNoScan, GoAllocEntry.NewArray);
            return allocation;
        }

        for (int i = 0; i < tables; i++)
            chargeTable(ref allocation, capacity);

        return allocation;
    }

    private static void chargeTable(ref object? allocation, int capacity)
    {
        GoMemProfile.ChargeBytes(ref allocation, GoMapLayout.TableBytes, noscan: false, GoAllocEntry.NewObject);
        GoMemProfile.ChargeBytes(ref allocation, capacity / GroupSlots * GoMapLayout.GroupBytes, GoMapLayout.GroupNoScan, GoAllocEntry.NewArray);
    }

    // make([]*table, entries).
    private static object? chargeDirectory(int entries)
    {
        object? allocation = null;

        if (!GoMapLayout.Sized)
            return null;

        GoMemProfile.ChargeBytes(ref allocation, 8L * entries, noscan: false, GoAllocEntry.MakeSlice);
        return allocation;
    }

    // Go's layout of this map type's storage, read on the first charge only. A group is a control word and
    // 8 slots; a slot is struct{ key K; elem V }, where a key or elem over 128 bytes is stored indirect, as a
    // pointer. A table (Go's `table` struct: three uint16, a uint8, an int and a groups reference) is 32
    // bytes on a 64-bit target and holds a pointer.
    private static class GoMapLayout
    {
        internal const long TableBytes = 32;

        internal static readonly long GroupBytes;

        internal static readonly bool GroupNoScan;

        // False when a key or elem type has no Go layout to read: the map then charges nothing, since a
        // store must never fail for the profiler's sake.
        internal static readonly bool Sized;

        static GoMapLayout()
        {
            try
            {
                (long keySize, long keyAlign, bool keyPointers) = slotField(typeof(TKey));
                (long elemSize, long elemAlign, bool elemPointers) = slotField(typeof(TValue));

                long slotAlign = System.Math.Max(1, System.Math.Max(keyAlign, elemAlign));
                long slotSize = alignUp(alignUp(keySize, elemAlign) + elemSize, slotAlign);

                GroupBytes = alignUp(8 + GroupSlots * slotSize, System.Math.Max(8, slotAlign));
                GroupNoScan = !keyPointers && !elemPointers;
                Sized = true;
            }
            catch (System.Exception)
            {
                Sized = false;
            }
        }
    }

    #endregion

    #region [ Nil-key slot ]

    // The nil-key operations live out of line so the members above stay small enough for the JIT to
    // inline: a value-type key never reaches them (the guard folds to false and the call site is
    // dropped), and a reference-type key only pays the call on the nil-key path itself.

    [MethodImpl(MethodImplOptions.NoInlining)]
    private void setNilKey(TValue value)
    {
        m_map.NilKeyValue = value;
        m_map.HasNilKey = true;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private void addNilKey(TValue value)
    {
        // Matches Dictionary<TKey, TValue>.Add's duplicate-key contract (the emitted converted code
        // always writes through the indexer or Set, both of which OVERWRITE like Go).
        if (m_map.HasNilKey)
            throw new System.ArgumentException("An item with the same key has already been added.", nameof(value));

        m_map.NilKeyValue = value;
        m_map.HasNilKey = true;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private bool removeNilKey()
    {
        if (m_map is not { HasNilKey: true })
            return false;

        m_map.HasNilKey = false;
        m_map.NilKeyValue = default!;
        return true;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private bool tryGetNilKey(out TValue value)
    {
        if (Entries is { HasNilKey: true } entries)
        {
            value = entries.NilKeyValue;
            return true;
        }

        value = default!;
        return false;
    }

    // Go's RANGE-OVER-MAP contract, which is NOT Dictionary's enumeration contract.
    //
    // The Go spec permits the body of a range to mutate the map it is ranging over:
    //
    //     "If a map entry that has not yet been reached is removed during iteration, the
    //      corresponding iteration value will not be produced. If a map entry is created during
    //      iteration, that entry may be produced during the iteration or may be skipped."
    //
    // Dictionary<TKey, TValue>'s enumerator permits neither reading: a structural ADD bumps its
    // version and the very next MoveNext throws InvalidOperationException ("Collection was
    // modified"). (An overwrite of an existing key, and a Remove, are both version-free since
    // .NET Core 3.0 — only the insert bites, which is what made this so easy to miss.) Handing
    // that enumerator to converted code turned a legal Go loop into a runtime fault.
    //
    // It is not a corner case. net/http's h2 server hits it in promoteUndeclaredTrailers, which
    // ranges the handler's header map and writes each promoted "Trailer:Foo" entry back under
    // "Foo" — a NEW key. The exception escaped the handler goroutine, the Phase-4 test host's
    // containment policy absorbed it, the h2 stream was consequently never completed with its
    // trailers and END_STREAM, and the client blocked in http2pipe.Read forever. That is the
    // deterministic hang of TestServerUndeclaredTrailers/h2, and it is guarded from the Go side
    // by tests/Behavioral/MapMutateDuringRange.
    //
    // So range walks a SNAPSHOT OF THE ENTRIES and re-reads each value at the moment it is
    // visited:
    //
    //   * an entry removed before it is reached fails the lookup and is not produced — exactly
    //     the clause Go guarantees;
    //   * an entry created during the range is absent from the snapshot and so is never produced
    //     — the "or may be skipped" half of the clause Go leaves free;
    //   * a value overwritten during the range is produced at its CURRENT value, which is what
    //     Go's own range reads out of the bucket when it arrives there;
    //   * every pre-existing entry is still produced exactly once, so a body that inserts cannot
    //     be re-entered for a key it has already handled.
    //
    // …with ONE key shape where the visit-time lookup is the wrong instrument, and it is a real
    // Go shape rather than a curiosity: a NaN key is equal to NOTHING, itself included, so
    // `m[NaN] = v` twice stores TWO entries and neither can ever be read back OR deleted (see
    // GoEqualityComparer, which gives the float representations Go's `==` rather than the BCL's
    // NaN-finds-itself rule). For such a key the lookup ALWAYS misses, so re-reading on arrival
    // silently dropped every NaN entry from every range — which is a worse defect than the one
    // this method exists to fix, because it is silent. encoding/json read it out immediately:
    // mapEncoder sizes `sv = make([]reflectWithString, v.Len())` and fills it by index from
    // MapRange, so a range that yields fewer entries than len() leaves ZERO reflect.Values in
    // the tail and panics in stringEncoder's v.Type() (TestMarshalTextFloatMap).
    //
    // A miss is therefore disambiguated with the store's OWN comparer: if the key is not even
    // equal to itself, no lookup can ever match it and no delete can ever remove it, so the
    // SNAPSHOTTED entry is produced. Using the dictionary's comparer means "unretrievable" is
    // settled by exactly the relation whose failure is being interpreted, rather than by a
    // hardcoded list of float types — a custom comparer gets the same treatment for free. The
    // one way such an entry does disappear is `clear`, which empties the store outright, so a
    // now-empty store suppresses it.
    //
    // The cost is one KeyValuePair[] per non-empty range where there was none, and the
    // self-equality test only ever runs on the miss path. That is deliberate: this is the
    // construct's SEMANTICS, and go2cs converts behavior first. If a range ever measures hot
    // enough to care, the snapshot is the one thing to pool here — the shape above does not
    // change.
    //
    // THE ORDER IS RANDOMIZED, as Go's is: each range starts the snapshot walk at a random entry and
    // wraps, the way Go's iterator starts at a random group and slot (runtime's TestMapIterOrder and
    // TestMapSparseIterOrder assert two ranges can differ). Only the START moves, so everything above
    // holds whatever it is. The walk is two passes, start..count then 0..start, so no entry pays a
    // wrap test, and the start comes from GoCheapRand (Go's cheaprand, thread-static): no allocation,
    // and a map of 0 or 1 entries draws nothing.
    //
    // The nil-key entry goes first. Go's range order over a map is unspecified (and deliberately
    // randomized), so the position is free.
    private static IEnumerator<KeyValuePair<TKey, TValue>> enumerateStore(NilKeyDictionary store)
    {
        // The snapshot is taken BEFORE anything is produced — including before the nil-key entry —
        // so "created during the range is never produced" holds UNIFORMLY. Taking it after that
        // first yield would leave an entry the body inserted while handling the nil key inside the
        // snapshot and therefore produced, while every later insert was skipped. Both readings are
        // legal Go ("may be produced… or may be skipped"), but only one of them is a rule.
        int count = store.Count;
        KeyValuePair<TKey, TValue>[] entries = count == 0 ? [] : new KeyValuePair<TKey, TValue>[count];

        if (count > 0)
            ((ICollection<KeyValuePair<TKey, TValue>>)store).CopyTo(entries, 0);

        // Go's range visits the nil key like any other key.
        if (!typeof(TKey).IsValueType && store.HasNilKey)
            yield return new KeyValuePair<TKey, TValue>(default!, store.NilKeyValue);

        int start = count > 1 ? (int)GoCheapRand.Next((uint)count) : 0;

        for (int pass = 0, from = start, to = count; pass < 2; pass++, from = 0, to = start)
        for (int index = from; index < to; index++)
        {
            KeyValuePair<TKey, TValue> entry = entries[index];

            // Re-read rather than carrying the value from the snapshot: the body may have
            // overwritten it, and Go reads the bucket on arrival.
            if (store.TryGetValue(entry.Key, out TValue? value))
            {
                // A key REPLACED during the range (a signed zero overwritten) is produced as the
                // stored key, as Go reads the bucket's key on arrival; the snapshot holds the old one.
                // Keyed on "this map has EVER replaced a key", not on a snapshot of the count: a
                // snapshot is one more field on every range's iterator (measured +8 B per range),
                // while this costs nothing on a map that never saw a signed zero overwritten.
                TKey key = s_keyMayNeedUpdate && store.KeyEpoch != 0 && keyCarriesZero(entry.Key)
                    ? storedKey(store, entry.Key)
                    : entry.Key;

                yield return new KeyValuePair<TKey, TValue>(key, value);
                continue;
            }

            // The lookup missed: the entry was either deleted before it was reached — Go says
            // not to produce it — or its key is one NO lookup can match. Only the second kind is
            // still in the map, and only `clear` can have taken it out.
            if (store.Count > 0 && !store.Comparer.Equals(entry.Key, entry.Key))
                yield return entry;
        }
    }

    #endregion

    public bool Equals(map<TKey, TValue> other)
    {
        // Go maps are reference types: `m == nil` is true only for the nil map, and two
        // map values are equal only when they share the same backing store. Comparing by
        // reference identity captures both (and is null-safe — two nil maps share a null
        // backing store and so compare equal, while a nil map differs from an empty one).
        return ReferenceEquals(m_map, other.m_map);
    }

    /// <inheritdoc />
    public override bool Equals(object? obj)
    {
        return obj is map<TKey, TValue> other && Equals(other);
    }

    /// <inheritdoc />
    public override string ToString()
    {
        // Enumerates through this map (not the raw dictionary) so a nil-key entry appears, and
        // renders a nil key or value as Go's fmt does.
        return $"map[{(m_map is null ? "<nil>" : string.Join(" ", this.Select(static kvp => $"{render(kvp.Key)}:{render(kvp.Value)}").Take(20)))}{(Count > 20 ? " ..." : "")}]";
    }

    /// <inheritdoc />
    public override int GetHashCode()
    {
        // Reference-based hash, consistent with the identity Equals above; a nil map hashes to 0.
        return m_map?.GetHashCode() ?? 0;
    }

    #region [ Operators ]

    // Enable implicit conversions between map<TKey, TValue> and IDictionary<T>
    public static implicit operator map<TKey, TValue>(Dictionary<TKey, TValue> value)
    {
        return new map<TKey, TValue>(value);
    }

    public static implicit operator Dictionary<TKey, TValue>(map<TKey, TValue> value)
    {
        return value.Entries;
    }

    // map<TKey, TValue> to map<TKey, TValue> comparisons
    public static bool operator ==(map<TKey, TValue> a, map<TKey, TValue> b)
    {
        return a.Equals(b);
    }

    public static bool operator !=(map<TKey, TValue> a, map<TKey, TValue> b)
    {
        return !(a == b);
    }

    // map<T> to IMap comparisons
    public static bool operator ==(IMap a, map<TKey, TValue> b)
    {
        return b.Equals(a);
    }

    public static bool operator !=(IMap a, map<TKey, TValue> b)
    {
        return !(a == b);
    }

    public static bool operator ==(map<TKey, TValue> a, IMap b)
    {
        return a.Equals(b);
    }

    public static bool operator !=(map<TKey, TValue> a, IMap b)
    {
        return !(a == b);
    }

    /// <summary>
    /// Gets a flag indicating whether the map is nil — no backing store.
    /// </summary>
    public bool IsNil => m_map is null;

    // map<T> to nil comparisons
    public static bool operator ==(map<TKey, TValue> map, NilType _)
    {
        // A map is nil only when it has no backing store — an empty but allocated map is not nil.
        return map.m_map is null;
    }

    public static bool operator !=(map<TKey, TValue> map, NilType nil)
    {
        return !(map == nil);
    }

    public static bool operator ==(NilType nil, map<TKey, TValue> map)
    {
        return map == nil;
    }

    public static bool operator !=(NilType nil, map<TKey, TValue> map)
    {
        return map != nil;
    }

    public static implicit operator map<TKey, TValue>(NilType _)
    {
        return default;
    }

    #endregion

    #region [ Interface Implementations ]

    nint IMap.Length => Count;

    (bool present, object? value) IMap.NilKeyEntry
    {
        // Reads the slot directly rather than through the IMap<TKey, TValue> default (which asks the
        // comma-ok indexer) — same answer, no interface dispatch.
        get
        {
            if (typeof(TKey).IsValueType || Entries is not { HasNilKey: true } entries)
                return (false, null);

            return (true, entries.NilKeyValue);
        }
    }

    TValue IDictionary<TKey, TValue>.this[TKey key]
    {
        get => this[key];
        set => this[key] = value;
    }

    // Keys/Values MATERIALIZE when a nil-key entry is present — Dictionary's own live views cannot
    // represent it — and hand back those views unchanged otherwise. A nil map has neither.
    ICollection<TValue> IDictionary<TKey, TValue>.Values =>
        m_map is null ? System.Array.Empty<TValue>() :
        !typeof(TKey).IsValueType && Entries.HasNilKey ? this.Select(static kvp => kvp.Value).ToList() :
        Entries.Values;

    ICollection<TKey> IDictionary<TKey, TValue>.Keys =>
        m_map is null ? System.Array.Empty<TKey>() :
        !typeof(TKey).IsValueType && Entries.HasNilKey ? this.Select(static kvp => kvp.Key).ToList() :
        Entries.Keys;

    bool ICollection<KeyValuePair<TKey, TValue>>.Remove(KeyValuePair<TKey, TValue> item)
    {
        // ICollection's contract: remove only when the stored value matches too.
        return ((ICollection<KeyValuePair<TKey, TValue>>)this).Contains(item) && Remove(item.Key);
    }

    bool ICollection<KeyValuePair<TKey, TValue>>.IsReadOnly => false;

    void ICollection<KeyValuePair<TKey, TValue>>.Add(KeyValuePair<TKey, TValue> item)
    {
        Add(item.Key, item.Value);
    }

    void ICollection<KeyValuePair<TKey, TValue>>.Clear()
    {
        Clear();
    }

    bool ICollection<KeyValuePair<TKey, TValue>>.Contains(KeyValuePair<TKey, TValue> item)
    {
        return TryGetValue(item.Key, out TValue? value) && EqualityComparer<TValue>.Default.Equals(value, item.Value);
    }

    void ICollection<KeyValuePair<TKey, TValue>>.CopyTo(KeyValuePair<TKey, TValue>[] array, int arrayIndex)
    {
        foreach (KeyValuePair<TKey, TValue> entry in this)
            array[arrayIndex++] = entry;
    }

    IEnumerator<KeyValuePair<TKey, TValue>> IEnumerable<KeyValuePair<TKey, TValue>>.GetEnumerator()
    {
        // Ranging over a nil map performs zero iterations in Go.
        if (m_map is null)
            return Enumerable.Empty<KeyValuePair<TKey, TValue>>().GetEnumerator();

        // Go's range-over-map contract — including the nil-key entry, and including a body that
        // mutates the map it is ranging over. See enumerateStore.
        return enumerateStore(Entries);
    }

    // The store's first entry, without the range snapshot. A Go map takes no lock, so neither does this read,
    // and a write that lands between opening the store and reading it ends the read with no entry, as the
    // debugger view does: TypeOf then measures nothing, where Go never reads an entry at all.
    // IMap<TKey, TValue>.AsMap: this map IS the store to share. Explicit, so a constrained call over the struct does
    // not box it through the interface default.
    map<TKey, TValue> IMap<TKey, TValue>.AsMap() => this;

    // The store that made the map, also where this type reads another's: one map has one identity.
    object? IGoReflectMapFirstEntry.ReflectStore => m_map;

    IDictionary? IGoReflectMap.ReflectEntries => Entries;

    // The store a creation site records array lengths against (GoReflect.WithMapElemDims): every copy of the
    // map shares it, as every copy shares its entries.
    internal object? Store => m_map;

    bool IGoReflectMapFirstEntry.ReflectFirstEntry(out object? key, out object? value)
    {
        key = null;
        value = null;

        NilKeyDictionary? store = Entries;

        if (store is null)
            return false;

        if (!typeof(TKey).IsValueType && store.HasNilKey)
        {
            value = store.NilKeyValue;
            return true;
        }

        try
        {
            foreach (KeyValuePair<TKey, TValue> entry in store)
            {
                key = entry.Key;
                value = entry.Value;
                return true;
            }
        }
        catch (InvalidOperationException)
        {
        }

        return false;
    }

    IEnumerator IEnumerable.GetEnumerator()
    {
        // Yields KeyValuePair<TKey, TValue> entries, matching what Dictionary's own non-generic
        // enumerator produces (the reflection bridge's MapIter reads .Key/.Value off Current).
        return ((IEnumerable<KeyValuePair<TKey, TValue>>)this).GetEnumerator();
    }

    #endregion

    /// <inheritdoc />
    public static map<TKey, TValue> Make(nint p1 = 0, nint p2 = -1)
    {
        return new map<TKey, TValue>(p1);
    }
}
