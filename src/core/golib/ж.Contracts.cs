// ж.Contracts.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Reflection.Emit;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// ---------------------------------------------------------------------------------------------
// POINTER CONTRACTS — what every Go pointer representation must be able to answer.
//
// WHAT LIVES HERE
//   The four declarations that describe a Go pointer without being one: the two field-reference
//   delegates, the IL-emitting FieldRef<T> factory that builds them, INilPointer (the NON-generic
//   nilness and identity surface) and IPointer<T> (the generic pointer surface). ж.cs holds ж<T>,
//   which is one implementation of these — the standard one, not the only one.
//
// WHY THAT DISTINCTION IS REAL AND NOT BOOKKEEPING
//   A Go named pointer type (`type P *T`) is emitted as a GENERATED WRAPPER STRUCT over a ж<T>, not as a ж<T>,
//   and it implements these same interfaces. So every rule stated here has at least two
//   implementers, and a rule that is really about the box belongs on the box. That is the test for
//   adding to this file: does EVERY pointer representation owe this answer? If yes it belongs on
//   an interface, with a default implementation covering the ordinary case and ж<T> overriding
//   where it can do better. If it needs ж<T>'s private storage, it is not a contract.
//
//   Both interfaces already carry defaults on exactly those terms — `PointerOrderToken` and
//   `ReferentObject` default to per-instance identity, which is correct for a plain heap box, and
//   ж<T> overrides both for element and field referents. A generated wrapper keeps the defaults;
//   that is a RECORDED fidelity residual (no consumer orders wrapped pointers), not an oversight.
//
// WHY INilPointer IS NON-GENERIC
//   Because the machinery that needs it does not know T. Equality tails, the reflection bridge's
//   IsNil/Elem probes and the type-assert paths all hold a pointer as `object`. Without a
//   non-generic surface they would have to ask the nil question by REFLECTION — per value, on
//   paths that run per element — and reflection is exactly what this runtime exists to avoid on
//   hot paths.
//
// THE ONE DISTINCTION TO GET RIGHT — STRUCTURAL NIL vs VALUE-PEEKING NIL
//   This is the recurring defect in this corner of the runtime, so it is stated here as well as on
//   the members:
//     * `IsNilPointer` is STRUCTURAL — is this box THE nil pointer. Everything about pointer
//       IDENTITY keys off it: equality, the hash, the order token, the reflection bridge's
//       IsNil/Elem, and the dereference guards.
//     * `IsNull` additionally reports a real heap box whose HELD reference-typed value is null.
//       That is a non-nil pointer holding a nil value, and it is a perfectly ordinary Go thing —
//       a captured `ж<ж<T>>` local holding a nil `*T`, or `&s.next` where the field is nil. An
//       address is an address even when what is stored there is nil.
//   Use the value-peeking one for a dereference guard and the structural one for everything else.
//   Getting it backwards is not a compile error and not a crash; it silently makes `&c == &d` true
//   for distinct pointers, collapses `map[**int]V` to one entry, and gives a box a hash that
//   MUTATES when its pointee is assigned — so a key inserted while the pointee was nil can never
//   be found again.
//
// FieldRef<T> IS THE SIMPLE CASE, AND IT KNOWS IT
//   Its emitted IL is `((ж<T>)obj).m_val.field` — the box's own value field, hardcoded. That is
//   right for the direct case and cannot reach a nested parent, because a box that is ITSELF a
//   field or element reference keeps its storage elsewhere and leaves `m_val` an unused default.
//   The reflection bridge needs the nested case and therefore emits its own accessor through
//   `ValueSlot` (GoReflect.FieldAccess.cs). Two IL emitters, deliberately, for two different
//   reaches — do not fold one into the other without carrying the ValueSlot walk into it.
// ---------------------------------------------------------------------------------------------

/// <summary>
/// Delegate that returns a <c>ref</c> to a field value within a struct <see cref="ж{T}"/> reference.
/// </summary>
/// <typeparam name="TElem">Field type.</typeparam>
/// <param name="structPtr"><see cref="ж{T}"/> heap reference of struct.</param>
/// <returns>A <c>ref</c> to the field value within the struct <see cref="ж{T}"/> reference.</returns>
[EditorBrowsable(EditorBrowsableState.Never)] public delegate ref TElem FieldRefFunc<TElem>(object structPtr);

/// <summary>
/// Delegate that returns a <c>ref</c> to a field value within a struct <see cref="ж{T}"/> reference.
/// </summary>
/// <typeparam name="T">Struct type.</typeparam>
/// <typeparam name="TElem">Field type.</typeparam>
/// <param name="structRef">Reference to struct.</param>
/// <returns>A <c>ref</c> to the field value within the struct <see cref="ж{T}"/> reference.</returns>
[EditorBrowsable(EditorBrowsableState.Never)] public delegate ref TElem FieldRefFunc<T, TElem>(ref T structRef);

/// <summary>
/// Delegate that returns a <see cref="ж{T}"/> POINTER to a field whose storage lives in a DIFFERENT
/// allocation than the struct it is selected from.
/// </summary>
/// <typeparam name="T">Struct type.</typeparam>
/// <typeparam name="TElem">Field type.</typeparam>
/// <param name="structRef">Reference to struct.</param>
/// <returns>Pointer to the field, rooted at the allocation that actually contains it.</returns>
/// <remarks>
/// <para>
/// This is the contract for a field promoted through an EMBEDDED POINTER — Go's
/// <c>type File struct { *file }</c>, where <c>f.pfd</c> is by definition <c>f.file.pfd</c> and so
/// names storage inside the <c>file</c> allocation, not inside <c>File</c>. A plain
/// <see cref="FieldRefFunc{T,TElem}"/> can REACH that storage (its <c>ref</c> is correct, so reads
/// and writes land in the right place) but it cannot say WHERE the storage lives, and a pointer's
/// identity is exactly that: <see cref="ж{T}"/> encodes a field reference as (containing allocation,
/// field token), so an accessor that silently hops to another allocation makes <c>&amp;f.pfd</c> and
/// <c>&amp;f.file.pfd</c> — ONE address in Go — compare unequal. Everything keyed on pointer identity
/// then splits in two: a <c>map[*T]V</c> grows a second entry for the same address, and the
/// address-keyed runtime semaphores paired a release with a different bucket than the acquire, which
/// is what hung <c>internal/poll</c>'s <c>Close</c> on a file whose <c>Read</c> was still in flight.
/// </para>
/// <para>
/// go2cs-gen emits the promoted accessor in THIS form whenever the promotion crosses a pointer, so
/// the hop is taken BEFORE the field reference is built and the result is rooted where Go roots it.
/// Call sites are unchanged: <c>Ꮡf.of(File.Ꮡpfd)</c> binds to the matching <c>of</c> overload by the
/// accessor's return type.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public delegate ж<TElem> FieldPtrFunc<T, TElem>(ref T structRef);

/// <summary>
/// Helper class for creating a <see cref="FieldRefFunc{TElem}"/> delegate for a struct field.
/// </summary>
/// <typeparam name="T">Type of struct.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public static class FieldRef<[DynamicallyAccessedMembers(DynamicallyAccessedMemberTypes.PublicFields | DynamicallyAccessedMemberTypes.NonPublicFields)] T> where T : struct
{
    /// <summary>
    /// Creates a <see cref="FieldRefFunc{TElem}"/> delegate for a struct field.
    /// </summary>
    /// <param name="fieldName">Field name.</param>
    /// <returns> A <see cref="FieldRefFunc{TElem}"/> delegate for a struct field. </returns>
    /// <typeparam name="TElem">Type of field.</typeparam>
    /// <exception cref="InvalidOperationException">
    /// Field <paramref name="fieldName"/> not found in type <typeparamref name="T"/>.
    /// </exception>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotNotReachedJustification)]
    public static FieldRefFunc<TElem> Create<TElem>(string fieldName)
    {
        // Get the FieldInfo for fieldName in struct T referenced by ж<T>
        FieldInfo structField = typeof(T).GetField(fieldName, BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic)
                             ?? throw new InvalidOperationException($"Field '{fieldName}' not found in type {typeof(T).FullName}");

        // Create a dynamic method that matches the delegate signature
        DynamicMethod method = new(
            name: $"ref_{fieldName}",
            returnType: typeof(TElem).MakeByRefType(),
            parameterTypes: [typeof(object)],
            m: typeof(FieldRef<>).Module, // Use the module where this code is running
            skipVisibility: true);

        ILGenerator il = method.GetILGenerator();

        // Emit IL code to load the field address: ((ж<T>)obj).ValueSlot.fieldName. The storage is
        // resolved through the KIND's own ValueSlot override — under the B1 per-kind split the box
        // arriving here can be ANY kind (a field reference into another allocation, an element
        // reference, the standard heap box), and the pre-split IL that cast to the standard kind
        // and poked its m_val/m_slot directly turned every other kind into an InvalidCastException
        // the caller read as "pointee unreadable" (debug/plan9obj's DeepEqual over &sh.SectionHeader
        // was the witness). Same shape as GoReflect.FieldAccess's accessor builder.
        il.Emit(OpCodes.Ldarg_0);                     // Load the object argument
        il.Emit(OpCodes.Castclass, typeof(ж<T>));     // Cast to the abstract box
        il.Emit(OpCodes.Callvirt,                     // ref T — the kind's own storage
            typeof(ж<T>).GetProperty(nameof(ж<T>.ValueSlot))!.GetGetMethod()!);

        il.Emit(OpCodes.Ldflda, structField);   // Load address of the struct field, type &TElem
        il.Emit(OpCodes.Ret);                   // Return

        // Create the delegate
        return (FieldRefFunc<TElem>)method.CreateDelegate(typeof(FieldRefFunc<TElem>));
    }

}

/// <summary>
/// Non-generic pointer-nilness surface: implemented by <see cref="ж{T}"/> and the generated
/// named-pointer wrapper structs, so runtime machinery holding a pointer only as <see cref="object"/>
/// (equality tails, the reflection bridge's <c>IsNil</c>/<c>Elem</c> probes) can ask the STRUCTURAL
/// nil question without reflection. See <see cref="ж{T}.IsNilPointer"/> for the structural-vs-
/// value-peeking distinction.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public interface INilPointer
{
    /// <summary>
    /// Gets a flag indicating whether this box IS the nil pointer (structural — the
    /// nil-constructed / canonical typed-nil form).
    /// </summary>
    bool IsNilPointer { get; }

    /// <summary>
    /// Gets a stable, order-consistent address token for the pointer — the value the reflection
    /// bridge reports from <c>reflect.Value.Pointer()</c>/<c>UnsafePointer()</c>. Equal Go
    /// pointers yield equal tokens, and pointers into the SAME backing storage order by element
    /// position (Go programs order same-object addresses arithmetically — internal/fmtsort's
    /// map-key ordering of <c>*T</c>/<c>unsafe.Pointer</c> keys). The default is per-instance
    /// identity; <see cref="ж{T}"/> supplies the canonical referent-based form (a generated
    /// named-pointer wrapper keeps the default — a recorded fidelity residual, no consumer
    /// orders wrapped pointers). The default is an identity token
    /// (<see cref="ManagedPointerTokens.IdentityBand"/>): unique, and refused as an address.
    /// </summary>
    nuint PointerOrderToken => ManagedPointerTokens.IdentityToken(this);

    /// <summary>
    /// Gets the managed object whose LIFETIME is the Go allocation this pointer references — the
    /// referent, not the pointer box. Go attaches a finalizer to the *object* a pointer points at
    /// (<c>runtime.SetFinalizer(&amp;buf[0], f)</c> finalizes <c>buf</c>'s allocation), so anything
    /// keyed on a Go pointer's lifetime must key on this, never on the <see cref="ж{T}"/> instance:
    /// a pointer box is routinely a per-expression TEMPORARY (<c>Ꮡ(target, index)</c> allocates a
    /// fresh box per call), whose lifetime has nothing to do with the storage it names. The default
    /// is the box itself — correct for a standard heap box, which IS its own allocation;
    /// <see cref="ж{T}"/> supplies the canonical form for element and field referents (a generated
    /// named-pointer wrapper keeps the default, the same recorded residual noted for
    /// <see cref="PointerOrderToken"/>).
    /// </summary>
    /// <remarks>
    /// It resolves to the ROOT allocation, not the immediate parent: a nested field reference
    /// (<c>Ꮡouter.of(Outer.Ꮡinner).of(Inner.Ꮡfield)</c>) hangs off a per-call intermediate box, so
    /// stopping at the immediate source would hand back a different object on every access. The
    /// root is what Go allocates and what Go's identity questions — "is this the same object?",
    /// "when does this object die?" — are asked about.
    /// </remarks>
    object ReferentObject => this;

    /// <summary>
    /// The number this pointer converts to as a <c>uintptr</c> -- the SAME stable address the box's
    /// own <c>uintptr</c> operator yields (pinned where the storage is pinnable, registered either
    /// way) -- reachable without the pointee type, so a non-generic caller such as
    /// <c>unsafe.Pointer</c>'s box-retaining constructor can mint the address AND keep the box.
    /// A generated named-pointer class reaches its wrapped box's answer through the wrapper unwrap;
    /// anything else answers its order token, which is never a real address and never resolves.
    /// </summary>
    nuint StableAddress() => GoReflect.TryUnwrapWrapperValue(this, out object? inner) && inner is INilPointer wrapped
        ? wrapped.StableAddress()
        : PointerOrderToken;

    /// <summary>
    /// Go's <c>uintptr(unsafe.Pointer(p))</c>, for a pointer whose pointee type the caller cannot name. It is
    /// <see cref="StableAddress"/> but for a number field of a value that holds references, whose number is its place in
    /// that value and names no memory: a caller that reads or writes the memory asks <see cref="StableAddress"/>.
    /// </summary>
    nuint Number() => GoReflect.TryUnwrapWrapperValue(this, out object? inner) && inner is INilPointer wrapped
        ? wrapped.Number()
        : PointerOrderToken;

    /// <summary>
    /// Gets the managed object that must be held still for this pointer's ADDRESS to stay valid — the
    /// root storage behind it — or <c>null</c> when there is none that can be pinned. Distinct from
    /// <see cref="ReferentObject"/>, which answers a LIFETIME question: a standard heap box IS its own
    /// allocation but is not itself pinnable (a class carrying references never is), so its answer here
    /// is the value slot inside it rather than the box.
    /// </summary>
    /// <remarks>
    /// Consumed by <see cref="ж{T}"/>'s address operators, which pin before handing an address to
    /// native code (see <c>EnsureStableAddress</c>), and implemented there per box kind. The default of
    /// <c>null</c> leaves a generated named-pointer wrapper at the pre-existing transient-address
    /// behavior — the same recorded residual noted for <see cref="PointerOrderToken"/> and
    /// <see cref="ReferentObject"/>.
    /// </remarks>
    object? PinnableStorage => null;

    /// <summary>
    /// Reports whether this pointer's storage is still pinned at <paramref name="address"/> -- the
    /// validate-on-read half of the pointer-PROVENANCE record
    /// (docs/phase4/DESIGN-pointer-provenance.md, RATIFIED).
    /// </summary>
    /// <remarks>
    /// A pinned-address registration outlives neither its box nor its pin, but an ADDRESS can be
    /// reused: after the box dies, the same numeric address may be handed out again by a later pin
    /// or a native allocation. The ratified OQ-P2 refinement closes that window on liveness
    /// itself -- an entry only answers when its box is ALIVE and still pinned at the very address
    /// being resolved, so a live box that matches genuinely occupies the storage and no native
    /// allocation can coexist there. The default is <c>false</c>: a type that never registers
    /// (a generated named-pointer wrapper) can never validate, which fails MISS-wards -- the safe
    /// direction, since a miss just takes the pre-existing native-address route.
    /// </remarks>
    bool IsPinnedAt(nuint address) => false;

    /// <summary>
    /// Reports whether <paramref name="number"/> is this box's ORDER TOKEN -- a projection number
    /// that NO MEMORY answers to -- rather than an address this box occupies.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The COMPANION of <see cref="IsPinnedAt"/>, and the two together are the non-generic form of
    /// the question <c>Resolve</c> already answers for itself: an entry validates either by ORDER
    /// TOKEN (the projection route, <c>Register</c>) or by CURRENT PINNED ADDRESS (the provenance
    /// route, <c>RegisterPinned</c>). A caller holding a resolved box only as <see cref="object"/> --
    /// the <c>uintptr -&gt; ж&lt;T&gt;</c> operator, which cannot name the box's pointee type -- has
    /// no other way to tell which of the two it is holding, and the difference decides whether a
    /// write through the result reaches storage or an unmapped page.
    /// </para>
    /// <para>
    /// The default is <c>false</c> -- "not known to be a token" -- which fails toward the
    /// pre-existing behaviour for anything that is not a golib box (a generated named-pointer
    /// wrapper), the same MISS-wards direction <see cref="IsPinnedAt"/> takes.
    /// </para>
    /// </remarks>
    bool IsOrderTokenAt(nuint number) => false;
}

/// <summary>
/// Marker for the ONE pointer type whose identity is the ADDRESS it carries rather than the
/// storage it is: <c>@unsafe.Pointer</c>. Implemented only by that class.
/// </summary>
/// <remarks>
/// <para>
/// The bridge used to detect it structurally — <c>t.BaseType == typeof(ж&lt;uintptr&gt;)</c> —
/// which is exact today and becomes ambiguous in BOTH directions under B1's per-kind split
/// (<c>Pointer : StandardBox&lt;uintptr&gt;</c> stops matching, while an ordinary
/// <c>*uintptr</c> box's <c>BaseType</c> BECOMES <c>ж&lt;uintptr&gt;</c> and would claim the
/// name — <c>encoding/json</c>'s <c>PUintptr</c> row is the banked instance). A marker is the
/// only unambiguous probe: a base-chain walk cannot separate the two, because both carry
/// <c>ж&lt;uintptr&gt;</c> in their chains. The probe ORDER at the consuming sites is
/// load-bearing — this test runs BEFORE any ж-box classification, or the box arm claims
/// <c>unsafe.Pointer</c> as an ordinary pointer first (<c>DESIGN-zh-box-b1.md</c> §3.1).
/// </para>
/// <para>
/// It is also the N5 EXCLUSION guard: <c>unsafe.Pointer</c> must never marshal into a
/// <c>ж&lt;uintptr&gt;</c> destination — it is not an ordinary <c>*uintptr</c>, and a
/// subsumption test without this guard would admit it
/// (<see cref="GoReflect"/>'s marshalling sites).
/// </para>
/// <para>
/// Its one member is the box a pointer was minted from, which golib's header boxes read to resolve a stored
/// <c>Data</c> word back to the storage it names (<see cref="SliceHeaderBox{TDst}"/>, <see cref="StringHeaderBox{TDst}"/>).
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public interface IUnsafePointer
{
    /// <summary>The managed box this pointer was minted from, when there is one; null for numeric and native mints.</summary>
    /// <remarks>unsafe.Pointer's own public property implements it; the default serves a probe type that carries none.</remarks>
    object? RetainedSource => null;

    /// <summary>Go's <c>uintptr(p)</c> for the pointer.</summary>
    nuint WordNumber => ((INilPointer)this).PointerOrderToken;
}

/// <summary>
/// The object-form slot pair reflect reads and writes a pointer through when it holds the pointer only as
/// <see cref="object"/> (<c>GoReflect.ReadPointerSlot</c> / <c>WritePointerSlot</c>, for a generated named-pointer
/// wrapper and <c>unsafe.Pointer</c>). Implemented once, generically, by <see cref="IPointer{T}"/>'s default members.
/// </summary>
/// <remarks>
/// Trim stage 3a (docs/PLAN-golib-full-trim.md, section 9): reflect closed a generic helper over the pointee type with
/// <c>MakeGenericMethod</c>, which Native AOT cannot do for a value-type pointee it never compiled. A default member
/// of a generic interface is compiled for every implementing type the program has, and a generated wrapper inherits
/// it without a generator change. PUBLIC only because <see cref="IPointer{T}"/> is, and a wrapper in another assembly
/// implements it; nothing outside the reflect bridge calls it.
/// </remarks>
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public interface IGoReflectPointer
{
    /// <summary>The pointee as <see cref="object"/>; a nil pointer reads as the pointee type's zero value.</summary>
    object? ReadReflectSlot();

    /// <summary>Stores <paramref name="value"/> through the pointer; a nil pointer panics as Go's nil store does.</summary>
    void WriteReflectSlot(object? value);
}

/// <summary>
/// Reflect's object-form slot pair through a plain <c>ж</c> box's own <c>ValueSlot</c> (<c>GoReflect.ReadPointerSlot</c>
/// / <c>WritePointerSlot</c>; trim stage 3a), which takes the slot pair where a named-pointer wrapper and
/// <c>unsafe.Pointer</c> take <see cref="IGoReflectPointer"/>. Implemented by <see cref="ж{T}"/>, so every closed box
/// the program constructs carries its compiled body.
/// </summary>
internal interface IGoReflectBox
{
    /// <summary>Whether the box's number is a token, a held address or an address nothing holds still.</summary>
    PointerStorage StorageKind { get; }

    /// <summary>Whether this is a nil pointer.</summary>
    bool IsNilPointer { get; }

    /// <summary>The native address this box aliases, or 0 for a managed box.</summary>
    nuint NativeAddress { get; }

    /// <summary>Whether this box names the zerobase (<see cref="ж{T}.NamesZeroBase"/>).</summary>
    bool NamesZeroBase { get; }

    /// <summary>
    /// The transient address of the box's <c>ValueSlot</c>, pinned only for the duration of the call: what
    /// <c>unsafe.Pointer.FromBox</c> numbers a managed box by (trim stage 3c-2a, so a header box can mint the pointer
    /// without closing <c>FromBox&lt;X&gt;</c> over a run-time element type).
    /// </summary>
    nuint TransientSlotAddress();

    /// <summary>
    /// The number this pointer crosses a syscall as: <c>uintptr(unsafe.Pointer(p))</c>, a native or pinned address,
    /// or an order token for a reference-bearing pointee (what <c>NativeStructMarshal.CallDeep</c> copies).
    /// </summary>
    nuint NativeArgumentAddress();

    /// <summary>The pointee through the kind's own <c>ValueSlot</c>.</summary>
    object? ReadBoxSlot();

    /// <summary>
    /// <see cref="ReadBoxSlot"/> for a pointee that is about to be re-typed and shared: a named array's lazily filled
    /// backing is first published into the box's own storage (<c>publishArrayBacking</c>), so the value read and the
    /// variable hold one backing. Any other pointee reads as <see cref="ReadBoxSlot"/> does.
    /// </summary>
    object? ReadBoxSlotPublished();

    /// <summary>
    /// The pointed-to array's elements, for a pointer to another array type that shares them (<see cref="SharedArrayBox{T}"/>),
    /// or null when the pointee is not an array or this box has no array value to share (a native box, a view over bytes).
    /// </summary>
    SharedElements? ShareArrayElements();

    /// <summary>Stores <paramref name="value"/> through the kind's own <c>ValueSlot</c>; a nil box panics as Go's nil store does.</summary>
    void WriteBoxSlot(object? value);

    /// <summary>
    /// The pointer to the memory of an array that is a window on it, as converted code makes it (<c>&amp;x.m[1]</c>, m an array of arrays held inline in its
    /// struct); this pointer for every other pointee.
    /// </summary>
    object InMemory() => this;

    /// <summary>
    /// <c>at&lt;E&gt;(index)</c> for an element type <paramref name="elementType"/> known only at run time
    /// (<c>GoReflect.ElementAliasBoxOfBox</c>; trim stage 3c-1): an element alias over the array or slice this box names.
    /// </summary>
    object ReflectElementAt(nint index, Type elementType);

    /// <summary>
    /// The elements of the array this box points to, as a window that shares their memory, where they are not golib's array
    /// (<see cref="ж{T}.TryGetNativeArrayView(Type)"/>); null where the pointee is one, whose value shares its elements.
    /// </summary>
    IArray? ArrayWindow(Type elementType);
}

/// <summary>
/// The element test <c>ж&lt;T&gt;</c>'s array view applies to the array or slice it names (trim stage 3c-1): a struct, so
/// the view is specialized per check and <see cref="TypedArrayViewCheck{Telem}"/> costs <c>at&lt;Telem&gt;</c> exactly
/// the <c>is IArray&lt;Telem&gt;</c> test it always made.
/// </summary>
internal interface IArrayViewCheck
{
    /// <summary>The requested element type (a native array box answers only its own).</summary>
    Type ElementType { get; }

    /// <summary>Whether <paramref name="view"/> is a view of the requested element type.</summary>
    bool Accepts(IArray view);
}

/// <summary>The element test of <c>at&lt;Telem&gt;</c>: the view is an <see cref="IArray{T}"/> of <typeparamref name="Telem"/>.</summary>
internal readonly struct TypedArrayViewCheck<Telem> : IArrayViewCheck
{
    public Type ElementType => typeof(Telem);

    public bool Accepts(IArray view) => view is IArray<Telem>;
}

/// <summary>
/// The same test for an element type known only at run time: every <see cref="IArray{T}"/> names its element through its
/// sequence face (a type cannot implement two <c>IArray&lt;&gt;</c> without its face's element type being ambiguous).
/// </summary>
internal readonly struct RuntimeArrayViewCheck(Type elementType) : IArrayViewCheck
{
    public Type ElementType => elementType;

    public bool Accepts(IArray view) => view is IGoReflectSequence sequence && sequence.ReflectElementType == elementType;
}

/// <summary>
/// The test of a pin path, which holds the whole array still whatever its element: every view is accepted. The publish
/// (<c>publishArrayBacking</c>) asks <see cref="Accepts"/> only; <see cref="ElementType"/> is the native-view
/// question of the element door, which a pin path answers before it reaches the publish, so no element is named.
/// </summary>
internal readonly struct AnyElementArrayViewCheck : IArrayViewCheck
{
    public Type ElementType => typeof(void);

    public bool Accepts(IArray view) => true;
}

/// <summary>
/// Defines an interface that represents a pointer <see cref="ж{T}"/> type.
/// </summary>
/// <typeparam name="T">Type for heap based reference.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public interface IPointer<T> : IGoReflectPointer
{
    // STRUCTURAL nil first: there is no storage to read, so the pointee reads as the zero value. Every other box
    // resolves its REAL storage through Value, including a struct-field or array-element reference, whose own `m_val`
    // is an unused default. That default is the trap: a nil test that PEEKS AT THE VALUE calls such a box nil whenever
    // the referenced field's type is a reference type, and hands back default(T) in place of the field's actual value.
    // So ж<T>.IsNull is STRUCTURAL for those kinds, and the case it still answers by value, a standard box whose
    // reference-typed pointee is legitimately null, has default(T) as the correct answer anyway.
    object? IGoReflectPointer.ReadReflectSlot()
    {
        if (this is INilPointer { IsNilPointer: true })
            return default(T);

        return IsNull ? default(T) : Value;
    }

    void IGoReflectPointer.WriteReflectSlot(object? value)
    {
        if (this is INilPointer { IsNilPointer: true })
            throw RuntimeErrorPanic.NilPointerDereference();

        Value = (T)value!;
    }

    /// <summary>
    /// Gets a reference to the value of type <typeparamref name="T"/>.
    /// </summary>
    /// <exception cref="PanicException">runtime error: invalid memory address or nil pointer dereference</exception>
    ref T Value { get; }

    /// <summary>
    /// Gets flag indicating if the pointer is null.
    /// </summary>
    bool IsNull { get; }

    // The field and element pointer doors, of<TElem> and at<TElem>, are members of ж<T> itself, not of this interface.
    // A generic method on an interface every box implements is a generic VIRTUAL method, and Native AOT compiles one
    // body per box type times every type argument that reaches a call; the four of them cost about 3 of the ~22 min
    // ILC took with folding on (P1, two A/B pairs, 2026-10-21) and 372,736 B of the nocall probe. Nothing reaches them
    // through IPointer<T>, so the converter's `p.of(...)`/`p.at<E>(i)` on a ж<T> bind the class members directly.

    /// <summary>
    /// Dereferences the heap allocated reference to the value of type <typeparamref name="T"/>.
    /// </summary>
    /// <param name="value">Pointer value to dereference.</param>
    /// <returns>Dereferenced pointer value.</returns>
    static abstract T operator ~(IPointer<T> value);
}

/// <summary>
/// Defines a pointer type whose core type is <c>*</c><typeparamref name="T"/>: the box <see cref="ж{T}"/> itself and every
/// named pointer type over it (<c>type P *T</c>), which go2cs-gen emits as its own type.
/// </summary>
/// <typeparam name="TSelf">The implementing pointer type.</typeparam>
/// <typeparam name="T">Type the pointer points to.</typeparam>
/// <remarks>
/// A type parameter whose type set is all pointers with one core type, <c>[P ~*T]</c> or <c>[P *T | Q]</c>, is not erased
/// to the box, since its type argument may be a named pointer type. The converter constrains it to this interface, so
/// that Go's conversions between <c>P</c> and <c>*T</c> are members rather than casts, which C# cannot write between a type
/// parameter and a class: <c>(*T)(p)</c> is <c>p.Box</c> and <c>P(q)</c> is <c>P.FromBox(q)</c>. Both members are
/// representation-neutral: <see cref="Box"/> reads the implementer's box, and <see cref="FromBox"/> is a static factory,
/// which a class or a struct implements alike.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public interface ICorePointer<TSelf, T> : IPointer<T> where TSelf : ICorePointer<TSelf, T>
{
    /// <summary>
    /// Gets the box this pointer holds, <c>(*T)(p)</c>; the nil pointer gives the nil box.
    /// </summary>
    ж<T> Box { get; }

    /// <summary>
    /// Gets the slot this pointer names, whatever it holds, as <see cref="ж{T}.ValueSlot"/> does: the converter
    /// reads a dereference whose result is itself reference-like through it.
    /// </summary>
    ref T ValueSlot { get; }

    /// <summary>
    /// Converts a box to this pointer type, <c>P(q)</c>; the nil box gives this type's nil pointer.
    /// </summary>
    /// <param name="box">The box to convert.</param>
    /// <returns>The pointer of this type that holds <paramref name="box"/>.</returns>
    static abstract TSelf FromBox(ж<T> box);
}

/// <summary>
/// Untyped (object-form) access to the slot a pointer names — the store-through/load-through seam
/// behind the bare-<c>unsafe.Pointer</c> atomic primitives (<c>StorepNoWB</c>/<c>Loadp</c>, the I5
/// ruling): <c>*(*unsafe.Pointer)(ptr) = val</c> must reach the slot the RETAINED referent names,
/// and the retainer holds that referent only as <see cref="object"/> — it cannot name the slot's
/// <c>T</c>. Implemented by <see cref="ж{T}"/> over its own kind's <c>ValueSlot</c>, so all four
/// kinds answer through one body.
/// </summary>
/// <remarks>
/// INTERNAL by design: this is a runtime seam for the hand-owned <c>unsafe.Pointer</c> recovery
/// path (reachable there via golib's existing <c>InternalsVisibleTo("go.unsafe")</c>), not part of any
/// Go surface — converted code never stores an untyped value through a pointer except via those
/// primitives. Both members fail SOFT (<c>false</c>) rather than throwing, so the caller owns the
/// loud named residual: a nil pointer cannot be stored through, and a value the slot's type cannot
/// hold is the caller's next candidate, not a fault here.
/// </remarks>
internal interface IUntypedSlotAccess
{
    /// <summary>
    /// Stores <paramref name="value"/> into the slot this pointer names, when the slot's type can
    /// hold it — <c>false</c> for a nil pointer or a type the slot cannot accept (a <c>null</c>
    /// stores the nil form into a reference-typed slot and is refused by a value-typed one).
    /// </summary>
    bool TryStoreThrough(object? value);

    /// <summary>
    /// Loads the slot this pointer names as an <see cref="object"/> — <c>false</c> for a nil
    /// pointer, which cannot be loaded through.
    /// </summary>
    bool TryLoadThrough(out object? value);

    /// <summary>
    /// Stores one machine word into a slot whose type is one word: 0 is that type's zero value, and the word of a map,
    /// channel or func is that value under the slot's type. <paramref name="carried"/> is what the word's
    /// <c>unsafe.Pointer</c> retains. Answers <c>false</c> for a nil pointer and for any other word.
    /// </summary>
    bool TryStoreOneWord(object? carried, nuint word);

    /// <summary>
    /// Copies the first bytes of the slot into <paramref name="bytes"/> and answers how many: the slot's size where that is
    /// less, and 0 for a nil pointer or a slot that holds a reference, whose bytes are not Go's.
    /// </summary>
    int CopyPlainBytes(global::System.Span<byte> bytes);
}
