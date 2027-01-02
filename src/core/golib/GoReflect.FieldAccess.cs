// GoReflect.FieldAccess.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Reflection.Emit;
using go.golib;
using static go2cs.Symbols;

namespace go;

// ---------------------------------------------------------------------------------------------
// FIELD ACCESS — reaching INSIDE a value, and handing back something writable.
//
// WHAT LIVES HERE
//   Reading and writing a pointer box's value slot; projecting a converted struct's Go-visible
//   FIELDS out of its C# fields; and minting the alias boxes that make `reflect.Value.Field(i)`,
//   `.Index(i)`, `.Slice(…)` and `.SetMapIndex(…)` write THROUGH to real storage.
//
// ADDRESSABILITY IS THE WHOLE PROBLEM
//   `reflect` in Go hands out an addressable `Value` for a field of an addressable struct, and a
//   write through it lands in the original. Boxed reflection in .NET gives you a COPY: read a
//   struct field with `FieldInfo.GetValue`, write it back, and you have written to a copy. So every
//   "alias box" here is a `ж<F>` built over a REF ACCESSOR — a DynamicMethod that walks
//   `ValueSlot` and `ldflda`s down the field path — rather than over a fetched value. That is the
//   contract: if a member in this file returns a box, a write through that box must be visible in
//   the parent, and any change that reintroduces a copy anywhere on the path silently breaks it.
//
//   The accessor is cached and DOUBLES AS THE POINTER-IDENTITY TOKEN, which is what preserves Go's
//   `&s.f == &s.f` — `ж` equality compares the source object and the field accessor delegate, so
//   the cache is load-bearing for correctness and not only for speed. `FieldRef<T>.Create` cannot
//   serve here: its IL hardcodes the box's own `m_val`, so it cannot reach a nested parent (a
//   field of a field, or a field of an element).
//
// THE `ValueSlot`-NOT-`Value` RULE, BOTH DIRECTIONS
//   Reads and writes both go through `ж<T>.ValueSlot`. Reads must not panic on a slot HOLDING a
//   nil value — Go's `*(&p)` where `p` is a nil `*T` yields nil, it does not dereference — and
//   writes must assign THROUGH the ref-returning property so they land in the real slot, alias
//   boxes included. A structurally nil box still panics on write, exactly like Go's nil-pointer
//   store, and the canonical typed-nil singleton is therefore write-protected.
//
//   The trap that rule avoids: a nil test that PEEKS AT THE VALUE calls a struct-field or
//   array-element reference "nil" whenever the referenced field's type is a reference type,
//   because such a box leaves its own `m_val` an unused default — and then hands back `default(T)`
//   in place of the field's actual value.
//
// WHAT COUNTS AS A GO FIELD IS NOT WHAT COUNTS AS A C# FIELD
//   `GoFields` projects, in metadata order, and every rule below exists because some converted
//   shape needs it:
//     * a defined-type-over-struct wrapper exposes the UNDERLYING struct's fields, so the
//       projection descends through its single `m_value`;
//     * a promoted embed is stored as a `ж<T>` backing box under a marker-prefixed name, and Go
//       sees it as a field named after the embedded TYPE — so the path records a "box hop" and
//       dereferences through it;
//     * the converter's blank renames (`_`, `__`, …) all map back to Go's single `_`;
//     * compiler backing fields and `[GoReflectCompanion]` bridge fields are not Go fields at all.
//   One documented exposure: a REAL Go field literally named `__` is indistinguishable from a
//   renamed blank here — the same class of collision as any marker-shaped identifier.
//
// PERFORMANCE SHAPE
//   Every generic entry point is a cached open-generic `MakeGenericMethod` + `CreateDelegate`, keyed
//   so the reflection is paid once per type (or type pair) and never per value. `reflect.Value.Field`
//   and `.Index` sit under `fmt`'s `%v` of any struct or slice, so a per-call `Invoke` here is a
//   per-element cost across the whole corpus. Keep new members in that shape.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    // ==== POINTER SLOTS — reading and writing THROUGH a box ====
    // Shared by the reflect and reflectlite bridges, and the foundation the field and element
    // aliases further down are built on: those mint a ж<F>, and this is what a caller holding one
    // as `object` reads and writes it with.

    // Cached ref-accessor reads/writes of a ж<T> box's value slot, keyed by the closed box type.
    // ValueSlot (not Value) both ways: reads must not panic on a slot HOLDING a nil value (Go's
    // `*(&p)` yields nil, no dereference), and writes assign THROUGH the ref-returning property so
    // they land in the real slot — field-ref and array-element alias boxes included, which is what
    // Field(i)/Index(i) addressability builds on in the next increment. Writes to a structurally
    // nil box panic exactly like Go's nil-pointer store (blessing condition Q1a: the canonical
    // typed-nil singleton is write-protected).
    // Which slot face a box type reads through, decided ONCE per box type: a plain ж box takes its own ValueSlot pair
    // (IGoReflectBox), a generated named-pointer wrapper and unsafe.Pointer the IPointer<T> pair (IGoReflectPointer).
    // Trim stage 3a: both faces are members of the box itself, compiled for every box the program has, where the bridge
    // used to close a generic helper over the pointee with MakeGenericMethod (Native AOT cannot; the probe's stop).
    private static readonly ConcurrentDictionary<Type, bool> s_slotViaInterface = new();

    /// <summary>Reads the value held by a pointer box — a closed <c>ж&lt;T&gt;</c> or a generated named-pointer
    /// wrapper (<c>IPointer&lt;T&gt;</c>) — nil-safe (a nil box reads as the zero value).</summary>
    public static object? ReadPointerSlot(object box)
    {
        return s_slotViaInterface.GetOrAdd(box.GetType(), static boxType => slotAccessorShape(boxType).viaInterface)
            ? ((IGoReflectPointer)box).ReadReflectSlot()
            : ((IGoReflectBox)box).ReadBoxSlot();
    }

    /// <summary>Writes a value through a pointer box's slot ref (panics Go-style on a nil box).</summary>
    public static void WritePointerSlot(object box, object? value)
    {
        if (s_slotViaInterface.GetOrAdd(box.GetType(), static boxType => slotAccessorShape(boxType).viaInterface))
            ((IGoReflectPointer)box).WriteReflectSlot(value);
        else
            ((IGoReflectBox)box).WriteBoxSlot(value);
    }

    /// <summary>
    /// Resolves the pointee a managed type hands out through a value slot — a closed
    /// <c>ж&lt;T&gt;</c> reads its own slot, a generated named-pointer wrapper reads through
    /// <see cref="IPointer{T}"/>'s ref-returning <c>Value</c> — reporting <c>false</c> when
    /// <paramref name="boxType"/> is not a pointer box at all.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The NEGATIVE answer is the load-bearing one, and it names a real Go shape rather than a
    /// misuse. <see cref="KindOf"/> classifies every managed REFERENCE it does not otherwise
    /// recognize as <c>Pointer</c> — the reflection bridge's descent rule: an opaque handle a
    /// hand-owned shim holds in place of Go's own representation (<c>sync.Mutex</c>, <c>sync.Pool</c>,
    /// <c>sync.RWMutex</c> and <c>sync.WaitGroup</c> each held one until they took Go's fields) is one pointer word wide
    /// and is never looked inside. That rule has a VALUE-side twin, and this is where it is
    /// asked: such a handle has no pointee, because whatever it refers to has no Go
    /// representation at all — so "one word, do not descend into it" is also "no slot, do not
    /// read through it".
    /// </para>
    /// <para>
    /// A caller holding a Pointer-kind value must therefore ask here before dereferencing:
    /// <c>reflect.Value.Elem</c> (and its <c>internal/reflectlite</c> twin) answer the invalid
    /// Value for a handle, exactly as they do for a nil pointer. Reading anyway threw
    /// <c>Not a pointer box type</c> out of <see cref="ReadPointerSlot"/>, which took out every
    /// <c>reflect.DeepEqual</c> over a struct holding a <c>sync</c> primitive.
    /// </para>
    /// </remarks>
    public static bool TryPointerBoxElement(Type? boxType, [NotNullWhen(true)] out Type? elemType)
    {
        return tryPointerBoxShape(boxType, out _, out elemType);
    }

    /// <summary>
    /// The box a pointer's pointee lives in, as reflect's ADDRESS box for that pointee: a closed
    /// <c>ж&lt;T&gt;</c> is its own, and a generated named-pointer wrapper (<c>type P *T</c>, a class
    /// over a <c>ж&lt;T&gt;</c>) hands back the <c>ж&lt;T&gt;</c> it wraps.
    /// </summary>
    /// <remarks>
    /// A named pointer type is a pointer TYPE, not a second box around the storage: in Go,
    /// <c>reflect.ValueOf(P(p)).Elem()</c> is the same addressable value as <c>reflect.ValueOf(p).Elem()</c>,
    /// and its <c>Addr()</c> is a plain <c>*T</c>. Every address-box consumer is written for the
    /// <c>ж&lt;T&gt;</c>: <see cref="FieldAliasBox"/>'s accessor reads its <c>ValueSlot</c> (the wrapper
    /// has none, so fmt's <c>%#v</c> through <c>type sPtr *s</c> died on a nil dereference -- testify's
    /// assert.Same printing its failure), <see cref="ElementAliasBoxOfBox"/> casts to <c>ж&lt;C&gt;</c>,
    /// and <c>Addr()</c> surfaces the box as the pointer, so the wrapper read back as <c>sPtr</c> where
    /// Go has <c>*s</c>. Unwrapping once, where the address box is taken, answers all three.
    /// </remarks>
    public static object AddressBoxOf(object pointer)
    {
        if (pointer is not IUnsafePointer &&
            tryPointerBoxShape(pointer.GetType(), out bool viaInterface, out _) && viaInterface &&
            TryUnwrapWrapperValue(pointer, out object? box) && TryBoxPointee(box.GetType(), out _))
        {
            return box;
        }

        return pointer;
    }

    // A raw closed ж<T> uses the ValueSlot pair; a generated named-pointer wrapper (a non-generic
    // class implementing IPointer<T>) routes through the interface's ref-returning Value.
    private static bool tryPointerBoxShape(Type? boxType, out bool viaInterface, [NotNullWhen(true)] out Type? elemType)
    {
        viaInterface = false;
        elemType = null;

        if (boxType is null)
            return false;

        // Fix W with the M exemption: a ж box at any base-chain depth takes the slot pair — the
        // severe B1 §3.1 site, where falling through to the interface arm silently flips
        // ReadPointerSlot/WritePointerSlot semantics (a ж<ж<T>> holding null starts panicking
        // where it succeeds — ValueSlot's own documented case). @unsafe.Pointer keeps its
        // interface route, exactly as it takes today.
        if (!typeof(IUnsafePointer).IsAssignableFrom(boxType) && TryBoxPointee(boxType, out Type? pointee))
        {
            elemType = pointee;
            return true;
        }

        if (ContainerInterfaceArguments(boxType, typeof(IPointer<>)) is not { } args)
            return false;

        viaInterface = true;
        elemType = args[0];
        return true;
    }

    // The reader/writer selection for a box whose shape the caller has already accepted. Reaching
    // the throw means a caller dereferenced without asking TryPointerBoxElement first — a bridge
    // invariant violation, not a Go state, so it stays loud.
    private static (bool viaInterface, Type elemType) slotAccessorShape(Type boxType)
    {
        if (!tryPointerBoxShape(boxType, out bool viaInterface, out Type? elemType))
            throw new PanicException($"go2cs: reflect: Not a pointer box type: {boxType}");

        return (viaInterface, elemType);
    }

    // -------- Go struct-field projection (embeds, named-struct wrappers, blanks, companions) --------

    /// <summary>A struct's Go-visible field: its Go name, static Go type, exportedness, and access path.</summary>
    public readonly struct GoFieldInfo
    {
        /// <summary>The Go field name (`_` for a blank field, the embed's type name for an embedded field).</summary>
        public readonly string Name;

        /// <summary>The field's STATIC Go type (an embedded field reports the embedded type, not its backing box).</summary>
        public readonly Type Type;

        /// <summary>Go exportedness (uppercase first rune of <see cref="Name"/>).</summary>
        public readonly bool Exported;

        /// <summary>
        /// Whether this is an EMBEDDED field — Go's <c>struct{ T }</c> rather than
        /// <c>struct{ T T }</c>. The two are otherwise indistinguishable through this projection:
        /// an embed's Go field name IS its type name, so name and type match and only this flag
        /// separates them. <c>reflect</c>'s struct-identity walk compares it for exactly that
        /// reason (Go's <c>haveIdenticalUnderlyingType</c> ends each field with
        /// <c>tf.Embedded() != vf.Embedded()</c>), which is what it exists for.
        /// </summary>
        public readonly bool Embedded;

        /// <summary>
        /// The array dims this field's descriptor hands down through <c>Elem()</c>: its OWN when
        /// <see cref="Type"/> is an array kind and the declaring zero instance reveals them, the
        /// POINTEE's or the map ELEMENT's when the converter stamped <c>[GoArrayDims]</c> for a hop
        /// no zero instance can measure.
        /// </summary>
        public readonly nint[]? ArrayDims;

        /// <summary>
        /// The array dims of a map field's KEY, from the converter's <c>[GoMapKeyDims]</c> stamp —
        /// what <c>reflect.Type.Key()</c> hands down. Null for every field that is not a map with a
        /// fixed-size-array key.
        /// </summary>
        public readonly nint[]? KeyDims;

        /// <summary>
        /// The Go channel DIRECTION when <see cref="Type"/> is a channel kind and the declaring
        /// zero instance reveals it — the converter emits a directional field as an initializer
        /// (<c>= channel&lt;@string&gt;.SendOnly</c>), which is the same route the array dims take.
        /// </summary>
        public readonly GoChanDir ChanDir;

        /// <summary>The unified channel-value cargo of a channel-typed field (increment D), or <c>null</c>.</summary>
        public readonly ChanCargo? ChanCargo;

        /// <summary>
        /// The DESCRIPTOR CARRIER for this field's own Go type — the uninhabited interface holding
        /// the Go name of a defined-over-interface type the emission erased to a `using` alias, from
        /// the converter's <c>[GoDescriptorType(Self = ...)]</c> stamp. Null for every field whose
        /// managed type already carries its Go name, which is almost all of them.
        /// </summary>
        public readonly Type? DescriptorSelf;

        /// <summary>
        /// The field's raw Go struct TAG, verbatim — <c>asn1:"optional,explicit,tag:0"</c> — or the
        /// empty string when the field carries none. The converter carries every tagged field's tag in a
        /// comment at the declaration, which go2cs-gen records on the struct (hand-written code may still
        /// stamp <c>[GoTag]</c>), so this is the declared text, not a reconstruction.
        /// </summary>
        public readonly string Tag;

        // The C# access path from the declaring struct: each step is an instance field; a step
        // whose IsBoxHop flag is set holds a ж<T> promoted-embed box the path derefs through.
        internal readonly FieldInfo[] Path;

        /// <summary>The managed type that DECLARES this Go field -- the last hop of its accessor path -- which is
        /// the field's package of origin: a defined type over a foreign struct is a wrapper whose projection
        /// descends to the underlying struct's fields, and Go's <c>StructField.PkgPath</c> answers the
        /// declaring package, not the defined type's (increment E2).</summary>
        public Type? DeclaringType => Path is { Length: > 0 } ? Path[^1].DeclaringType : null;
        internal readonly bool[] BoxHop;

        /// <summary>Whether the field is a Go array held inline (go.arrays): <see cref="Type"/> is the member.</summary>
        internal readonly bool IsInlineArray;

        /// <summary>
        /// The managed type of the field's Go VALUE, which a reflect.Value and a StructField carry: <see cref="Type"/>, and for
        /// an array held inline golib's array of its elements, the one form every Go array value has.
        /// </summary>
        public Type GoType => InlineArrayName?.GoType ?? (IsInlineArray ? InlineArrayDoorOf(this).GoArrayType : Type);

        /// <summary>The defined Go type of an array held inline (<see cref="GoInlineArrayNamedAttribute"/>), or null for a plain one.</summary>
        internal readonly GoInlineArrayNamedAttribute? InlineArrayName;

        /// <summary>Whether the field is the readonly alignment carrier of a Go [0]T field (<see cref="GoAlignmentCarrierAttribute"/>).</summary>
        internal readonly bool IsAlignmentCarrier;

        /// <summary>
        /// Whether the field is stored as a layout twin (<see cref="GoTwinFieldAttribute"/>): its C# field holds golib's
        /// non-generic cell of the generic struct <see cref="Type"/> names, and a read reboxes it as that type.
        /// </summary>
        internal readonly bool IsTwin;

        /// <summary>
        /// Whether the field is blank (<c>_</c>) and is an array, or a struct that holds one. The converter declares a
        /// variable of a struct whose only arrays are blank as C# <c>default</c>, since a Go program cannot read a blank
        /// field, and <c>default</c> leaves such an array without its elements. <c>fmt</c> and <c>reflect.DeepEqual</c>
        /// read the field through reflect, so a read there builds the zero Go has (<see cref="Read"/>,
        /// <see cref="FieldAliasBox"/>).
        /// </summary>
        internal readonly bool IsBlankOverArray;

        internal GoFieldInfo(string name, Type type, nint[]? arrayDims, FieldInfo[] path, bool[] boxHop, string tag = "", bool embedded = false, GoChanDir chanDir = GoChanDir.Unstamped, nint[]? keyDims = null, Type? descriptorSelf = null, ChanCargo? chanCargo = null, bool alignmentCarrier = false, bool twin = false)
        {
            IsInlineArray = InlineArrayLength(type) > 0;
            InlineArrayName = IsInlineArray ? path[^1].GetCustomAttribute<GoInlineArrayNamedAttribute>(false) : null;
            InlineArrayName?.RegisterOps();
            IsAlignmentCarrier = alignmentCarrier;
            IsTwin = twin;
            Name = name;
            Type = type;
            DescriptorSelf = descriptorSelf;

            if (descriptorSelf is not null)
                learnStoredType(descriptorSelf, type);
            Exported = name.Length > 0 && name != "_" && char.IsUpper(name[0]);
            ArrayDims = arrayDims;
            KeyDims = keyDims;
            ChanDir = chanDir;
            ChanCargo = chanCargo;
            Tag = tag;
            Embedded = embedded;
            Path = path;
            BoxHop = boxHop;
            IsBlankOverArray = name == "_" && !IsInlineArray && !alignmentCarrier && KindOf(type) is Array or Struct;
        }

        /// <summary>Reads this field's value from a live struct instance (path-following, boxed).</summary>
        public object? Read(object structValue)
        {
            // A Go [0]T field holds nothing: its value is the zero-length array, whatever the carrier's shared bytes read.
            if (IsAlignmentCarrier)
                return ZeroValueOf(Type, ArrayDims);

            object? current = structValue;

            for (int i = 0; i < Path.Length && current is not null; i++)
            {
                current = Path[i].GetValue(current);

                if (BoxHop[i] && current is not null)
                    current = ReadPointerSlot(current);
            }

            if (IsInlineArray && current is not null)
            {
                GoInlineArrayDoor door = InlineArrayDoorOf(this);
                return InlineArrayName is null ? door.CopyOf(current) : door.CopyAs(InlineArrayName.Shape, current);
            }

            // A twin's C# field holds the cell; the Go field is the generic struct it stores.
            if (IsTwin && current is not null)
                return GoTwin.Rebox(current, Type);

            return IsBlankOverArray && holdsUnsizedArray(current) ? ZeroValueOf(Type, ArrayDims) : current;
        }
    }

    private static readonly ConcurrentDictionary<Type, GoFieldInfo[]> s_goFields = new();

    private static readonly ConcurrentDictionary<Type, FieldInfo?> s_definedStructFields = new();

    /// <summary>
    /// The one field of a type defined over another struct type (<c>type termios syscall.Termios</c>), which holds the value
    /// of that struct; null for every other type.
    /// </summary>
    /// <remarks>
    /// go2cs writes such a type as <c>[GoType("&lt;underlying name&gt;")] struct termios { Termios m_value; }</c>. In Go the two
    /// have the same fields at the same offsets, so a walk that lays out, copies or checks a struct field by field steps to
    /// the struct this field holds.
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static FieldInfo? DefinedStructField(Type type) => s_definedStructFields.GetOrAdd(type, static t =>
        t.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic) is [var valueField] && GoFieldNameOf(valueField) == "m_value" &&
        t.GetCustomAttributes(typeof(GoTypeAttribute), false) is [GoTypeAttribute { Definition.Length: > 0 } def] &&
        def.Definition != "dyn" && valueField.FieldType.IsValueType && KindOf(valueField.FieldType) == Struct
            ? valueField
            : null);

    /// <summary>
    /// The Go-visible fields of a converted struct type, in metadata order: unwraps a defined-
    /// type-over-struct wrapper's <c>m_value</c>, projects a promoted-embed backing box
    /// (<c>Ꮡʗ</c>-prefixed <c>ж&lt;T&gt;</c> field) as the embedded Go field of type <c>T</c>,
    /// maps the converter's blank renames (<c>_</c>, <c>__</c>, …) to Go's <c>"_"</c> (a REAL Go
    /// field named <c>__</c> is a documented exposure, same class as marker-shaped identifiers),
    /// and excludes compiler backing fields and <c>[GoReflectCompanion]</c>-marked bridge fields.
    /// </summary>
    public static GoFieldInfo[] GoFields(Type structType)
    {
        return s_goFields.GetOrAdd(structType, static t =>
        {
            List<GoFieldInfo> result = new();
            collectGoFields(t, [], [], result);
            return result.ToArray();
        });
    }

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2067", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static void collectGoFields(Type t, FieldInfo[] prefixPath, bool[] prefixHops, List<GoFieldInfo> result)
    {
        if (DefinedStructField(t) is { } valueField)
        {
            collectGoFields(valueField.FieldType, [.. prefixPath, valueField], [.. prefixHops, false], result);
            return;
        }

        FieldInfo[] fields = t.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);
        int first = result.Count;

        foreach (FieldInfo field in fields)
        {
            string name = field.Name;

            if (name.Contains("k__BackingField", StringComparison.Ordinal))
                continue;

            if (field.GetCustomAttributes(typeof(GoReflectCompanionAttribute), false).Length != 0)
                continue;

            // Promoted-embed backing field: `private T ʗName` → Go field `Name` of type T, with the
            // field's own type projected verbatim so a VALUE embed reports the struct and a POINTER
            // embed reports the `ж<T>` pointer, exactly as Go's `struct{ T }` / `struct{ *T }` do.
            // No hop: the embed is an INLINE field of the enclosing struct, so the accessor path
            // reads it directly. (It was a `ж<T>` BOX named `ᏑʗName` until 2026-08-14 — a shared box
            // that made a struct value copy alias its embed, the defect behind go/types'
            // type-parameter identity wall — and the projection then had to unwrap the box and mark
            // the extra pointer hop. Keying on the box shape is what tied this walk to that model:
            // the moment the embed became a field, an unrecognized `ʗName` fell through to the
            // generic arm and reported the Go field under its MANGLED name.)
            if (name.StartsWith(CapturedVarMarker, StringComparison.Ordinal))
            {
                string goName = name[CapturedVarMarker.Length..];
                nint[]? embedDims = KindOf(field.FieldType) == Array ? FieldArrayDims(t, field) : FieldStampedDims(field);
                GoChanDir embedDir = KindOf(field.FieldType) == Chan ? FieldChanDir(t, field) : GoChanDir.Unstamped;
                ChanCargo? embedCargo = KindOf(field.FieldType) == Chan ? FieldChanCargo(t, field) : null;
                result.Add(new GoFieldInfo(goName, field.FieldType, embedDims, [.. prefixPath, field], [.. prefixHops, false], embedTagOf(t, field, goName), embedded: true, chanDir: embedDir, keyDims: FieldMapKeyDims(field), descriptorSelf: FieldDescriptorType(field), chanCargo: embedCargo));
                continue;
            }

            // A field stored as a layout twin (a cell standing for the slice, array, map or channel that closes a struct
            // cycle .NET cannot load) is the Go field it stores: its Go name and generic struct type. Its dims, direction
            // and cargo are read off the declaring type's zero instance reboxed as that type, as for any other field.
            if (field.GetCustomAttribute<GoTwinFieldAttribute>(false) is { } twin)
            {
                Type logical = TwinLogicalType(field, twin);
                object? zeroValue = null;

                if (t.IsValueType && s_zeroInstances.GetOrAdd(t, static type => Activator.CreateInstance(type)) is { } zeroInstance &&
                    field.GetValue(zeroInstance) is { } zeroCell)
                {
                    zeroValue = GoTwin.Rebox(zeroCell, logical);
                }

                nint[]? twinDims = KindOf(logical) == Array ? FieldStampedDims(field) ?? ArrayDimsOfValue(zeroValue) : FieldStampedDims(field);
                GoChanDir twinDir = KindOf(logical) == Chan ? ChanDirOfValue(zeroValue) : GoChanDir.Unstamped;
                ChanCargo? twinCargo = KindOf(logical) == Chan ? ChanCargoOfValue(zeroValue) : null;
                result.Add(new GoFieldInfo(twin.GoName, logical, twinDims, [.. prefixPath, field], [.. prefixHops, false], goTagOf(field), chanDir: twinDir, keyDims: FieldMapKeyDims(field), chanCargo: twinCargo, twin: true));
                continue;
            }

            // A field the Go source names with a leading Δ carries its Go name in a [GoName] stamp;
            // any other Δ-led field name is a converter rename, and the marker is removed.
            string projected = GoNameAttribute.GoNameOf(field, name);

            if (projected.Length > 0 && isAllUnderscores(projected))
                projected = "_";

            // An ARRAY field's dims come from the declaring type's zero instance, where the
            // converter's `= new(N)` initializer put them; every OTHER field's come from the
            // converter's [GoArrayDims] stamp, which is null unless the field reaches an array
            // through a pointer or a map element — the two hops no zero instance can measure.
            // A [GoAlignmentCarrier] field stands for a Go [0]T field: it is projected as that field, array<T> of length 0.
            if (tryAlignmentCarrier(field, out Type carrierType, out nint[] carrierDims))
            {
                result.Add(new GoFieldInfo(projected, carrierType, carrierDims, [.. prefixPath, field], [.. prefixHops, false], goTagOf(field), alignmentCarrier: true));
                continue;
            }

            nint[]? dims = KindOf(field.FieldType) == Array ? FieldArrayDims(t, field) : FieldStampedDims(field);
            GoChanDir fieldDir = KindOf(field.FieldType) == Chan ? FieldChanDir(t, field) : GoChanDir.Unstamped;
            ChanCargo? fieldCargo = KindOf(field.FieldType) == Chan ? FieldChanCargo(t, field) : null;
            // A plain field the converter marks `/*embed*/` (recorded on the type by go2cs-gen) or a
            // hand-written file stamps [GoEmbedded] is a Go EMBEDDED field of a predeclared type
            // (`struct{ int }`) or of an interface type (`struct{ io.Reader }`): neither has the
            // `partial ref` shape to key on, so the mark is what makes the field Anonymous (E2b).
            result.Add(new GoFieldInfo(projected, field.FieldType, dims, [.. prefixPath, field], [.. prefixHops, false], goTagOf(field), embedded: FieldIsEmbedded(field), chanDir: fieldDir, keyDims: FieldMapKeyDims(field), descriptorSelf: FieldDescriptorType(field), chanCargo: fieldCargo));
        }

        reorderToGoDeclarationOrder(t, result, first);
    }

    // Field order is Go DECLARATION order, and CLR metadata order stops being that the moment a
    // struct EMBEDS: go2cs-gen mints every embed's ʗ backing field in a GENERATED partial, and
    // partial parts concatenate, so a Go declaration that embeds first carries its embed LAST in
    // metadata. Everything indexed (Field(i)/rtype.Field(i)/GoFieldOffsets — which pairs with this
    // projection BY INDEX) and everything ordered (fmt's %v walk, json's member order) reads this
    // walk, so the wrong order sent reflectlite's TestCanSetField index chains into an int field
    // and printed Talias2's embeds reversed under %#v.
    //
    // The surviving record of the declaration order is the generator's ALL-FIELDS constructor —
    // emitted from the declaration syntax, its parameters named exactly by the Go field names, in
    // Go order. The reorder applies exactly when an embedded field is present and a constructor
    // whose parameter names form a BIJECTION with the projected field names exists; an embed-free
    // struct's metadata order IS declaration order (the converter declares every field inline),
    // and a struct with no matching constructor keeps metadata order — today's behavior, never a
    // half-applied guess.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static void reorderToGoDeclarationOrder(Type t, List<GoFieldInfo> result, int first)
    {
        int count = result.Count - first;

        if (count < 2)
            return;

        bool hasEmbed = false;

        for (int i = first; i < result.Count; i++)
        {
            if (result[i].Embedded)
            {
                hasEmbed = true;
                break;
            }
        }

        if (!hasEmbed)
            return;

        Dictionary<string, int> byName = new(count, StringComparer.Ordinal);

        for (int i = first; i < result.Count; i++)
        {
            // Duplicate projected names (a blank-field struct projects several "_") cannot form a
            // bijection with parameter names; keep metadata order.
            if (!byName.TryAdd(result[i].Name, i))
                return;
        }

        foreach (ConstructorInfo ctor in t.GetConstructors(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic))
        {
            ParameterInfo[] parameters = ctor.GetParameters();

            if (parameters.Length != count)
                continue;

            GoFieldInfo[] ordered = new GoFieldInfo[count];
            bool matched = true;

            for (int i = 0; i < parameters.Length; i++)
            {
                if (parameters[i].Name is { } name && byName.TryGetValue(name, out int index))
                {
                    ordered[i] = result[index];
                }
                else
                {
                    matched = false;
                    break;
                }
            }

            if (!matched)
                continue;

            for (int i = 0; i < count; i++)
                result[first + i] = ordered[i];

            return;
        }
    }

    // The declared Go struct tag of a converted field, or "" when it carries none: the field's
    // `[GoTag("…")]` (aliased to DescriptionAttribute; hand-written code and older converted code), or the
    // [GoMemberRecord(…, Tag, …)] go2cs-gen writes on the struct from the converter's tag comment
    // (`public @string Method; /*`json:"method"`*/`). Until the attribute was first read, reflect.StructField.Tag
    // came back empty for every converted struct and every tag-driven decoder saw an untagged type.
    private static string goTagOf(FieldInfo field)
    {
        if (field.GetCustomAttributes(typeof(GoTagAttribute), false) is [GoTagAttribute tag])
            return tag.Description;

        return field.DeclaringType is { } declaring ? RecordedTag(declaring, field.Name) ?? "" : "";
    }

    // The declared Go struct tag of an EMBEDDED field, which lives at a DIFFERENT declaration site
    // from every other field's and therefore needs its own read.
    //
    // An embed is emitted by the converter as a partial PROPERTY (`public partial ref ж<Embed0b> Embed0b
    // { get; } /*`json:"e,omitempty"`*/`, recorded on the struct by go2cs-gen; `[GoTag]` on the property in
    // older converted code) and by go2cs-gen as the backing FIELD the
    // property returns a ref to (`private ж<Embed0b> ʗEmbed0b;`). The generator does not carry the
    // declaration's attributes onto the field it mints, so reading the field alone reported EVERY
    // embedded field as untagged — silently, because "" is the right answer for most embeds. The
    // consequence is a tag-driven decoder seeing an untagged embed: encoding/json's TestMarshalEmbeds
    // emitted `"Embed0b":{…}` where Go emits `"e":{…}`, and marshalled the `json:"-"` embed it must
    // omit entirely.
    //
    // The property is the DECLARATION, so it is asked first (its attribute, then the record naming it);
    // the field keeps the fallback so a future generator that does propagate the attribute needs no
    // change here.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static string embedTagOf(Type declaringType, FieldInfo field, string goName)
    {
        PropertyInfo? declaration = declaringType.GetProperty(goName, BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);

        if (declaration is not null && declaration.GetCustomAttributes(typeof(GoTagAttribute), false) is [GoTagAttribute tag])
            return tag.Description;

        if (RecordedTag(declaringType, goName) is { } recorded)
            return recorded;

        return goTagOf(field);
    }

    private static bool isAllUnderscores(string name)
    {
        foreach (char c in name)
        {
            if (c != '_')
                return false;
        }

        return true;
    }

    // -------- addressable alias boxes (Field(i)/Index(i) write-through; the ref-accessor contract) --------

    private static readonly ConcurrentDictionary<(Type boxType, string fieldKey), Delegate> s_fieldAccessors = new();
    private static readonly ConcurrentDictionary<Type, Func<object, Delegate, object>> s_fieldBoxMakers = new();

    /// <summary>
    /// A field-alias <c>ж&lt;F&gt;</c> over a parent box's Go field: reads/writes route through the
    /// parent's <see cref="ж{T}.ValueSlot"/> and the projected field path, so nested parents
    /// (field-of-field, element parents) land in REAL storage — where <c>FieldRef&lt;T&gt;.Create</c>'s
    /// <c>m_val</c>-hardcoded IL would not. The cached accessor doubles as the ж equality-identity
    /// token, preserving Go's <c>&amp;s.f == &amp;s.f</c>.
    /// </summary>
    /// <remarks>
    /// The struct's GENERATED field-box table answers first (<see cref="IGoFieldBoxSource"/>, trim stage 3d family E): it
    /// builds the very view converted code builds for <c>&amp;s.f</c> (<c>box.of(S.Ꮡf)</c>), compiled, so Native AOT needs
    /// neither the accessor's IL nor a generic method closed at run time. The DynamicMethod below remains for a struct with
    /// no table, where only the JIT can run it.
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    public static object FieldAliasBox(object parentBox, GoFieldInfo field)
    {
        // A readonly [0]T carrier has no writable alias here (7.7.4, item 2).
        if (field.IsAlignmentCarrier)
            throw alignmentCarrierPanic(field);

        object box = fieldBox(parentBox, field);

        // The pointer to an array held inline names the member; Go's *[N]T is made from it.
        if (!field.IsInlineArray)
            return box;

        GoInlineArrayDoor door = InlineArrayDoorOf(field);
        return field.InlineArrayName is null ? door.PointerTo(box) : field.InlineArrayName.PointerTo(door, box);
    }

    // Whether FieldAliasBox answers: not for an array of arrays held inline (GoInlineArrayDoor.PointerTo), nor for a field that a
    // Native AOT program has no accessor for.
    internal static bool HasFieldAliasBox(object parentBox, GoFieldInfo field) =>
        !(field.IsInlineArray && InlineArrayLength(ElementType(field.Type)) > 0) &&
        (golib.TypeExtensions.IsDynamicCodeSupported || fieldBoxFromTable(parentBox, field) is not null);

    // The same for a caller that has another way: false where a Native AOT program has no accessor for the field.
    internal static bool TryFieldAliasBox(object parentBox, GoFieldInfo field, [System.Diagnostics.CodeAnalysis.NotNullWhen(true)] out object? alias)
    {
        alias = golib.TypeExtensions.IsDynamicCodeSupported ? FieldAliasBox(parentBox, field) : fieldBoxFromTable(parentBox, field);
        return alias is not null;
    }

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    private static object fieldBox(object parentBox, GoFieldInfo field)
    {
        if (fieldBoxFromTable(parentBox, field) is { } tabled)
            return field.IsBlankOverArray ? withBlankZero(tabled, field) : tabled;

        // Only a hand-written struct of golib or of a package reaches this line. Emitting the accessor would end a Native
        // AOT program with a .NET exception that a Go recover does not take.
        if (!golib.TypeExtensions.IsDynamicCodeSupported)
        {
            TryBoxPointee(parentBox.GetType(), out Type? parent);
            throw new PanicException($"go2cs: reflect: a pointer to the field {field.Name} of {(parent is null ? "a struct" : GoTypeName(parent))} needs an accessor generated at run time, which a Native AOT program cannot do");
        }

        Type boxType = parentBox.GetType();
        Delegate accessor = s_fieldAccessors.GetOrAdd((boxType, fieldPathKey(field)), _ => buildFieldAccessor(boxType, field));

        object box = s_fieldBoxMakers.GetOrAdd(field.Type, static ft =>
            typeof(GoReflect).GetMethod(nameof(makeFieldBox), BindingFlags.NonPublic | BindingFlags.Static)!
                .MakeGenericMethod(ft).CreateDelegate<Func<object, Delegate, object>>())(parentBox, accessor);

        return field.IsBlankOverArray ? withBlankZero(box, field) : box;
    }

    // The addressable half of GoFieldInfo.IsBlankOverArray: the box stands for the field's own storage, so the zero is
    // stored there. Two goroutines that print one variable may both store it, and both store the same value.
    private static object withBlankZero(object box, GoFieldInfo field)
    {
        if (holdsUnsizedArray(ReadPointerSlot(box)))
            WritePointerSlot(box, ZeroValueOf(field.Type, field.ArrayDims));

        return box;
    }

    // Whether a value of an array or struct type is, or holds below its own fields, an array no constructor sized.
    private static bool holdsUnsizedArray(object? value)
    {
        if (value is IUnsizedArray { IsUnsized: true })
            return true;

        if (value is null || value is IArray || KindOf(value.GetType()) != Struct)
            return false;

        foreach (GoFieldInfo field in GoFields(value.GetType()))
        {
            if (field.IsInlineArray || field.IsAlignmentCarrier || field.IsTwin || field.IsBlankOverArray)
                continue;

            if (KindOf(field.Type) is Array or Struct && holdsUnsizedArray(field.Read(value)))
                return true;
        }

        return false;
    }

    // A struct's generated field-box table, per pointee type: its zero value is the source (the same route GoTypeOps takes to
    // a value type's operations), or null when the struct carries none.
    private static readonly ConcurrentDictionary<Type, IGoFieldBoxSource?> s_fieldBoxSources = new();

    // The field's box from its struct's table, keyed by the GO field name: every Go field of a converted struct (its own,
    // an embed, a defined type's forwarded field) has a generated Ꮡ<name> accessor on the struct itself, so a multi-step C#
    // path (a defined type's m_value descent) is one lookup. A blank field, whose Go name `_` repeats, is keyed by its C#
    // field name. Null sends the caller to the DynamicMethod.
    private static object? fieldBoxFromTable(object parentBox, GoFieldInfo field)
    {
        if (field.Path is not { Length: > 0 } || !TryBoxPointee(parentBox.GetType(), out Type? element))
            return null;

        IGoFieldBoxSource? source = s_fieldBoxSources.GetOrAdd(element, static type =>
            type.IsValueType && !type.ContainsGenericParameters ? GoTypeOps.Uninitialized(type) as IGoFieldBoxSource : null);

        return source?.FieldBox(field.Name == "_" ? field.Path[^1].Name : field.Name, parentBox);
    }

    private static object makeFieldBox<F>(object parentBox, Delegate accessor)
    {
        FieldRefFunc<F> fieldRef = (FieldRefFunc<F>)accessor;
        return new FieldRefBox<F>(parentBox, fieldRef, accessor);
    }

    private static string fieldPathKey(GoFieldInfo field)
    {
        string key = "";

        for (int i = 0; i < field.Path.Length; i++)
            key += (field.BoxHop[i] ? "*" : ".") + field.Path[i].Name;

        return key;
    }

    /// <summary>
    /// The name prefix every reflect-built field accessor carries. It is a CONTRACT, not a label:
    /// <c>ж&lt;T&gt;.PointerOrderToken</c> reads the field name back off the delegate to look up the
    /// field's Go offset, so that a field pointer reached through reflect and the same field pointer
    /// reached through converted code (which arrives under the generated <c>Ꮡ&lt;field&gt;</c>
    /// spelling) resolve to ONE offset and therefore token alike.
    /// </summary>
    internal const string FieldAccessorPrefix = "goref_";

    private static readonly MethodInfo s_openBoxValueGetter = typeof(ж<>).GetProperty(nameof(ж<int>.Value))!.GetGetMethod()!;
    private static readonly MethodInfo s_openBoxValueSlotGetter = typeof(ж<>).GetProperty(nameof(ж<int>.ValueSlot))!.GetGetMethod()!;

    /// <summary>
    /// The getter of <c>ж&lt;T&gt;.Value</c> (or <c>.ValueSlot</c>) closed over the <c>ж&lt;T&gt;</c> that
    /// <paramref name="boxType"/> is or derives from, or null when it is no box. Both are abstract on <c>ж&lt;T&gt;</c>, so
    /// a <c>callvirt</c> on this getter dispatches to <paramref name="boxType"/>'s own override exactly as the getter
    /// looked up on it by name did. Closed from the statically named definition, so a trimmer keeps it (trim stage 1,
    /// docs/PLAN-golib-full-trim.md): a lookup by name on the closed type is one it cannot see.
    /// </summary>
    internal static MethodInfo? BoxGetter(Type boxType, bool valueSlot)
    {
        for (Type? type = boxType; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return (MethodInfo?)MethodBase.GetMethodFromHandle((valueSlot ? s_openBoxValueSlotGetter : s_openBoxValueGetter).MethodHandle, type.TypeHandle);
        }

        return null;
    }

    // DynamicMethod: (object box) => ref ((ж<S>)box).ValueSlot.path... — each plain step is an
    // ldflda; a box-hop step loads the ж<E> reference and re-enters through ITS ValueSlot.
    //
    // A plain step onto a READONLY ZERO-SIZE field answers golib's shared GoZeroSizeSlot instead, exactly
    // as go2cs-gen's generated accessor does (A17): under Go's explicit layout that field shares its offset
    // with the field Go puts there, so an ldflda would hand out a ref whose write lands C#'s one byte for the
    // empty struct on that neighbour, where Go stores nothing. The parent ref is still evaluated first (a
    // nil base still faults) and then dropped.
    // The fact GoZeroSizeFacts<T>.IsZeroSize caches, asked of the Type directly (its one source, GoZeroSizeFacts.Classify):
    // no generic type is closed per field (trim stage 3a).
    private static bool isReadonlyZeroSizeField(FieldInfo field) =>
        field.IsInitOnly && GoZeroSizeFacts.Classify(field.FieldType);

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    private static Delegate buildFieldAccessor(Type boxType, GoFieldInfo field)
    {
        DynamicMethod method = new(
            name: $"{FieldAccessorPrefix}{field.Name}",
            returnType: field.Type.MakeByRefType(),
            parameterTypes: [typeof(object)],
            m: typeof(GoReflect).Module,
            skipVisibility: true);

        ILGenerator il = method.GetILGenerator();

        il.Emit(OpCodes.Ldarg_0);
        il.Emit(OpCodes.Castclass, boxType);
        il.Emit(OpCodes.Callvirt, BoxGetter(boxType, valueSlot: true)!);

        for (int i = 0; i < field.Path.Length; i++)
        {
            if (!field.BoxHop[i])
            {
                if (isReadonlyZeroSizeField(field.Path[i]))
                {
                    il.Emit(OpCodes.Pop);
                    il.Emit(OpCodes.Call, typeof(GoZeroSizeSlot<>).MakeGenericType(field.Path[i].FieldType).GetProperty(nameof(GoZeroSizeSlot<int>.Ref))!.GetGetMethod()!);
                    continue;
                }

                il.Emit(OpCodes.Ldflda, field.Path[i]);
                continue;
            }

            il.Emit(OpCodes.Ldfld, field.Path[i]);
            il.Emit(OpCodes.Callvirt, BoxGetter(field.Path[i].FieldType, valueSlot: true)!);
        }

        il.Emit(OpCodes.Ret);

        return method.CreateDelegate(typeof(FieldRefFunc<>).MakeGenericType(field.Type));
    }

    /// <summary>
    /// An element-alias <c>ж&lt;E&gt;</c> over an ADDRESSABLE container box, via
    /// <see cref="ж{T}.at{TElem}(nint)"/> — which materializes a lazily-backed named-array
    /// wrapper on the REAL storage (the pallocBits lesson), validates the index, and yields a
    /// write-through element ref.
    /// </summary>
    public static object ElementAliasBoxOfBox(object containerBox, Type elemType, nint index)
    {
        // The box's own element door (trim stage 3c-1): at<E>'s view, publish, bounds panic and element box, for an
        // element type known only at run time, compiled for every ж<T> the program has.
        if (containerBox is not IGoReflectBox box)
            throw new PanicException($"go2cs: reflect: ElementAliasBoxOfBox: {containerBox.GetType()} is not a pointer box");

        return box.ReflectElementAt(index, CarriersInUse ? StoredTypeOf(elemType) : elemType);
    }

    /// <summary>
    /// The elements of the array <paramref name="containerBox"/> points to, as a window over their own memory, when they are
    /// not golib's array (native memory, an array held inline in its struct); null when they are, and the array's value,
    /// which shares them, is the container to slice.
    /// </summary>
    public static object? ArrayWindowOfBox(object containerBox, Type elemType) => (containerBox as IGoReflectBox)?.ArrayWindow(elemType);

    /// <summary>
    /// An element-alias <c>ж&lt;E&gt;</c> over a DETACHED container VALUE (a slice result of
    /// <c>MakeSlice</c>, a slice read out of a slot): golib slices/arrays share their backing
    /// store across struct copies, so the ref still lands in real storage.
    /// </summary>
    public static object ElementAliasBoxOfValue(object containerValue, Type elemType, nint index)
    {
        return ElementAliasAt(sequenceOf(containerValue, elemType, nameof(ElementAliasBoxOfValue)), index);
    }

    // Whether a container's own type argument is the one the caller names, or what stores a value of it (StoredTypeOf).
    private static bool stores(Type held, Type named) => held == named || CarriersInUse && held == StoredTypeOf(named);

    // An element box's index is an Int32. Past it there is only a native window, whose element is the first of a window
    // that starts there.
    internal static object ElementAliasAt(IGoReflectSequence sequence, nint index) =>
        index <= int.MaxValue ? sequence.ReflectElementAlias((int)index) : ((IGoReflectSequence)sequence.ReflectWindow(index, index + 1)).ReflectElementAlias(0);

    // The sequence face of a container value (trim stage 3a: IArray<T>'s default members, compiled for every sequence
    // the program has), checked against the element type the caller names: the bridge's generic helpers failed a cast on
    // a mismatch, and a dispatch that silently ignored one would not.
    private static IGoReflectSequence sequenceOf(object container, Type elemType, string operation)
    {
        if (container is not IGoReflectSequence sequence || !stores(sequence.ReflectElementType, elemType))
            throw new PanicException($"go2cs: reflect: {operation}: unsupported container {container.GetType()} for element type {elemType}");

        return sequence;
    }

    /// <summary>
    /// A <c>slice&lt;E&gt;</c> window <c>[low:high]</c> over a container value that SHARES the
    /// source's backing store (Go slice semantics — <c>reflect.Value.Slice</c>): a raw slice
    /// re-windows, a raw array wraps its backing, a named slice wrapper windows its underlying
    /// view.
    /// </summary>
    public static object SliceWindow(object container, Type elemType, nint low, nint high)
    {
        return sequenceOf(container, elemType, nameof(SliceWindow)).ReflectWindow(low, high);
    }

    /// <summary>
    /// The FULL slice expression's window — <c>[low:high:max]</c>, Go's
    /// <c>reflect.Value.Slice3</c>. Identical to <see cref="SliceWindow(object,Type,nint,nint)"/>
    /// except that <paramref name="max"/> bounds the result's CAPACITY, which may end before the
    /// shared backing store does.
    /// </summary>
    /// <remarks>
    /// Bounds are RELATIVE to the source container, exactly as Go's <c>s[i:j:k]</c> is — so a
    /// window of a window composes without the caller tracking absolute offsets. The caller has
    /// already applied Go's <c>0 &lt;= i &lt;= j &lt;= k &lt;= cap</c> test and its panic text;
    /// the golib bounds check behind this is the backstop, not the contract.
    /// </remarks>
    public static object SliceWindow(object container, Type elemType, nint low, nint high, nint max)
    {
        return sequenceOf(container, elemType, nameof(SliceWindow)).ReflectWindow(low, high, max);
    }


    /// <summary>
    /// A slice with room for <paramref name="extra"/> more elements past its LENGTH, preserving
    /// that length and its contents (<c>reflect.Value.Grow</c>). Returns the source unchanged when
    /// the spare capacity already suffices — Go's <c>growslice</c> is only reached past the
    /// capacity, and reallocating early would silently detach a caller that still holds the old
    /// backing store.
    /// </summary>
    /// <remarks>
    /// Go does not specify the capacity a grow lands on (its <c>growslice</c> rounds to a size
    /// class), only that it is at least <c>len+extra</c>; this doubles, which is Go's own growth
    /// shape for the small sizes reflection callers reach. The result is a plain
    /// <c>slice&lt;E&gt;</c> even when the source was a named wrapper — the caller converts it
    /// back into the slot's own type, the same single convertibility relation <c>SetLen</c> uses.
    /// </remarks>
    /// <remarks>
    /// Trim stage 3a: the body is <see cref="ISlice{T}"/>'s default member (<see cref="IGoReflectSlice"/>), compiled for
    /// every slice type the program has, where the bridge closed a generic helper over the element with
    /// <c>MakeGenericMethod</c>. A NULL container has no value to dispatch on. Both callers (<c>reflect.Value.Grow</c> and
    /// <c>extendSlice</c>, src/core/reflect/value_impl.cs) pass a Slice-kind value's live storage, a boxed struct that is
    /// never null, so only the null form's no-growth answer is kept (the source, null); growing from null is refused by
    /// name rather than invented.
    /// </remarks>
    public static object? GrowSlice(object? container, Type elemType, nint extra)
    {
        if (container is null)
        {
            if (extra <= 0)
                return null;

            throw new PanicException($"go2cs: reflect: GrowSlice: no slice value to grow for element type {elemType}");
        }

        if (container is not IGoReflectSlice slice || !stores(((IGoReflectSequence)container).ReflectElementType, elemType))
            throw new PanicException($"go2cs: reflect: GrowSlice: unsupported container {container.GetType()} for element type {elemType}");

        return slice.ReflectGrow(extra);
    }

    // The map face of a live map (trim stage 3a: IMap<TKey, TValue>'s default members, compiled for every map type the
    // program has), checked against the key and element types the caller names, as the generic helpers' casts did.
    private static IGoReflectMap mapOf(object map, Type keyType, Type elemType, string operation)
    {
        if (map is not IGoReflectMap typed || !stores(typed.ReflectKeyType, keyType) || !stores(typed.ReflectElemType, elemType))
            throw new PanicException($"go2cs: reflect: {operation}: unsupported map {map.GetType()} for map[{keyType}]{elemType}");

        return typed;
    }

    /// <summary>
    /// Stores a key/value pair through a live golib map — raw <c>map&lt;K,V&gt;</c> and named map
    /// wrappers both implement <c>IDictionary&lt;K,V&gt;</c> (<c>reflect.Value.SetMapIndex</c>).
    /// </summary>
    public static void SetMapEntry(object map, Type keyType, Type elemType, object? key, object? value)
    {
        mapOf(map, keyType, elemType, nameof(SetMapEntry)).ReflectSet(key, value);
    }

    /// <summary>
    /// Deletes the entry stored under a key in a live golib map — Go's <c>delete(m, k)</c>, reached
    /// from <c>reflect.Value.SetMapIndex</c> when the element Value is the ZERO Value.
    /// </summary>
    /// <remarks>
    /// Go gives <c>SetMapIndex</c> two operations behind one signature: an invalid <c>elem</c> DELETES
    /// the key, any other assigns it. That is not a detail of the API's shape — it is the only way
    /// <c>reflect</c> can delete at all, since there is no <c>Value.DeleteMapIndex</c>. Deleting an
    /// absent key is a no-op in Go, as is deleting from a nil map, so neither is an error here.
    /// </remarks>
    public static void DeleteMapEntry(object map, Type keyType, Type elemType, object? key)
    {
        mapOf(map, keyType, elemType, nameof(DeleteMapEntry)).ReflectDelete(key);
    }

    /// <summary>
    /// Reads the value stored under a key in a live golib map, reporting Go's comma-ok presence
    /// (<c>reflect.Value.MapIndex</c>, whose missing-key answer is the INVALID zero Value).
    /// </summary>
    /// <remarks>
    /// Routed through <see cref="IMap{TKey, TValue}"/>'s comma-ok indexer rather than the
    /// non-generic <see cref="IDictionary"/> walk <c>mapBacking</c> uses, so the NIL key is found
    /// like any other: the backing <see cref="Dictionary{TKey, TValue}"/> cannot hold one and golib
    /// keeps that entry in a dedicated slot, invisible to the non-generic surface.
    /// </remarks>
    public static bool TryGetMapEntry(object map, Type keyType, Type elemType, object? key, out object? value)
    {
        return mapOf(map, keyType, elemType, nameof(TryGetMapEntry)).ReflectTryGet(key, out value);
    }
}
