// InheritedTypeTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using System.Text;
using go2cs.Templates.StructType;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates.InheritedType;

internal class InheritedTypeTemplate : TemplateBase
{
    // Template Parameters
    public required string ObjectName;
    public string ObjectKind = "struct";
    public bool ReadOnlyValue = true;
    public required string TypeName;
    public required string TargetTypeName;
    public string? TargetValueTypeName = null;
    public string? TargetTypeSize = null;

    // For the "Channel" TypeClass: the lengths of an unnamed array element, outermost first; null for any other element.
    public long[]? ElementDims = null;

    public required string TypeClass;

    // For the "Array" TypeClass: the construction expression for ONE element of the lazy backing, or
    // null when `default(element)` is already the element's Go zero value — which is nearly always.
    //
    // `new array<E>(N)` fills its backing with `default(E)`, and that is NOT the Go zero value for an
    // element that has to be built: a nested unnamed array (`type nn [2][3]int` — the inner length
    // lives only in the Go type, so every element keeps a length-ZERO backing) or a struct whose own
    // zero value needs construction (`type semTable [251]struct{ root semaRoot; pad [40]byte }` —
    // `default` skips the generated constructor that runs the `pad = new(40)` initializer). Measured
    // against `go run` before the fix: `var d nn` printed `2 0 [[] []]` where Go prints
    // `2 3 [[0 0 0] [0 0 0]]`, and the first indexed write PANICKED.
    //
    // This is the ONE place every such zero value converges. The wrapper's backing is allocated
    // lazily, so `default(nn)` — a `var`, a `new(T)`, a struct field, a named result, an element of
    // an `array<nn>`/`slice<nn>`, a map read — all reach the Go zero value THROUGH this property;
    // that is why the outer dimensions of `[2]nn` were already correct while only the innermost was
    // wrong, and why fixing it here fixes all of them at once rather than one declaration site at a
    // time. See TypeGenerator's Array arm for where the expression comes from.
    public string? ElementZeroFactory = null;

    // W3a wrapper-scaffolding (docs/phase4/DESIGN-w3a-wrapper-scaffolding.md). True (the existing,
    // unconditional-public behavior) unless the caller knows the wrapped type (TypeName) is itself
    // not effectively public — set only by the test-file-declared defined-type-over-struct case
    // today (TypeGenerator.cs). Governs MemberScope below, which the constructor/.Value/conversion
    // operators use instead of a bare `public`.
    public bool WrappedTypeIsPublic = true;

    // The accessibility for a member whose signature names TypeName directly (the constructor,
    // .Value, the underlying conversion operators) — public only when BOTH the wrapper itself
    // (Scope) and the wrapped type are, the same narrowest-wins rule ForwardedMembers already
    // applies per forwarded field. A public wrapper over an unexported production type (runtime's
    // white-box `MSpan` bridging `mspan`) still needs these members internal: IVT already makes
    // internal free for every consumer, all of which are sibling files in the same test assembly.
    // StartsWith, not ==: Scope can carry a trailing " readonly" (the "Numeric" TypeClass —
    // ArbitraryType, ArchFamilyType, ... — sets `Scope = $"{scope} readonly"`), and an exact-match
    // check against the bare word silently read every numeric wrapper as non-public regardless of
    // WrappedTypeIsPublic, which is exactly the corpus-wide CS0558 an earlier, unscoped attempt at
    // this fix measured (see TypeGenerator.cs's isTestFileDeclaration comment for the other half of
    // that same regression).
    private string MemberScope => Scope!.StartsWith("public") && WrappedTypeIsPublic ? "public" : "internal";

    // For a defined type whose underlying is a STRUCT (`type winlibcall libcall`), the underlying
    // struct's fields are accessible on the named type in Go (`w.fn`). C# has no such access on the
    // wrapper, so the underlying struct's members are forwarded here as get/set properties over the
    // (mutable) `m_value`. Null/empty for every other inherited kind (slice/map/array/numeric/…).
    public List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)>? ForwardedStructMembers = null;

    // The layout twins (TwinFields) of the struct `m_value` holds DIRECTLY, by Go name: a twin's Go field is a by-value
    // property, which has no reference, so its forward reaches the storage through GoTwin's door instead
    // (TwinFields.RefTo). Null when m_value is another defined type: that wrapper's own forward is already a ref.
    public IReadOnlyDictionary<string, (string door, string storage)>? ForwardedTwins = null;
    // The readonly zero-size fields of the underlying struct (`type D S`, S with a field of type `struct{}` under explicit
    // layout), by C# name: a writable ref to one is CS8160, so its forward answers golib's shared slot, as the accessor of
    // the struct itself does (StructTypeTemplate.ReadOnlyZeroSizeMembers).
    public HashSet<string> ReadOnlyZeroSizeMembers = new(StringComparer.Ordinal);

    // What the forward of a member refers to, where `value` holds the underlying struct.
    private string ForwardTarget(string value, (string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic) member) =>
        ReadOnlyZeroSizeMembers.Contains(member.memberName) ?
            StructTypeTemplate.ZeroSizeSlotRef(member.typeName) :
            $"ref {TwinFields.RefTo(value, member.memberName, ForwardedTwins)}";

    // The EMBEDS among ForwardedStructMembers, by C# name. Both an embed and a by-value property report isProperty, and
    // only the embed is a field Go can take the address of (`&d.T`, and the `Ꮡd.of(D.ᏑT)` a promoted pointer method
    // through it lowers to), so only the embed gains a field-box accessor beside the plain fields.
    public HashSet<string> EmbedMembers = new(StringComparer.Ordinal);

    // The underlying struct's PROMOTED fields (`type D S`, S embedding T{n} and *U{hits}: Go's `d.n`, `d.hits`), which
    // the underlying's own template GENERATES, so a syntax read of its declaration never sees them: the accessors
    // (`n`) and their field-box references (`Ꮡn`), already in this wrapper's type arguments. A same-package underlying
    // supplies both from its StructTypeTemplate (PromotedFieldAccessors / PromotedFieldReferences); a foreign one
    // supplies the references from metadata, where its accessors already arrive among ForwardedStructMembers.
    public List<(string typeName, string accessorName, string scope)> PromotedFieldAccessors = [];

    public List<(string typeName, string referenceName, string scope, bool returnsBox)> PromotedFieldReferences = [];

    // The Go methods of the type `m_value` holds. This type does not have them, so a promoted field one of them hides there
    // is a field here (PromotedForwards).
    public HashSet<string> WrappedGoMethodNames = new(StringComparer.Ordinal);

    // The forwarded fields carrying a [GoName] stamp on the underlying struct, by unescaped C# name: the Go name
    // (StructDeclarationSyntaxExtensions.GetGoNameMembers), which keys the field-box table.
    public Dictionary<string, string> GoNameMembers = new(StringComparer.Ordinal);

    // For a defined type whose underlying is ITSELF an array-backed [GoType] wrapper
    // (`type pallocBits pageBits`, `type pageBits [8]uint64`), the element type of that underlying
    // array — set to implement IArray<elem> on this wrapper as a view over `m_value` (golib `len()`
    // and indexing bind IArray). Null for every other inherited kind.
    public string? UnderlyingArrayElementType = null;

    // The constraint clauses of a generic declaration as it writes them, on one line, for a member generic over the same
    // parameters (PointerTypeTemplate.DerefAlias); empty where the declaration has none.
    public string ConstraintClauses = "";

    // Whether that array converts to and from this type: each wrapper of the chain converts the next one.
    public bool ConvertsFromUnderlyingArray = false;

    // Set when the converter stamped [GoValueClone("Value")] on this wrapper — a defined type whose
    // underlying is a STRUCT carrying fixed-size ARRAY fields (`type IpMaskString IpAddressString`,
    // whose underlying holds a `[16]byte`). The wrapper's entire deep copy is its one Value member's,
    // so Clone() forwards to it. See GoValueCloneAttribute; the array-backed kinds already carry a
    // strongly-typed Clone() from their own templates and are excluded below.
    public bool ValueClone = false;

    // Set for a named MAP whose VALUE contains the wrapper itself BY VALUE: directly (`type M
    // map[int]M`, go-cmp's cycleTests), or through any chain of struct fields, fixed-size array
    // elements, slice elements or map keys/values (`map[int]struct{ m M }`, `map[int][]M`,
    // `map[int]map[int]M`); NOT through a pointer, channel, func or interface. TypeGenerator's
    // MapValueContainsSelf owns the predicate. The KEY side never qualifies: Go forbids a map key that
    // contains a map by value (a map is not comparable).
    //
    // Such a wrapper cannot hold its golib `map<K,V>` inline. .NET 10 fails to LOAD the wrapper type
    // -- a SIGSEGV inside the runtime's type loader for the direct, array, slice and map shapes, a
    // TypeLoadException for the struct shapes -- before any of its code runs; measured on .NET 10.0.12,
    // where every shape above crashed and every excluded one loaded. The fault reproduces with BCL
    // types alone (a struct implementing IEnumerable<KeyValuePair<K, Self>> that holds, by value, a
    // generic struct implementing the same interface; docs/phase4/REPRO-clr-typeload-self-containing-
    // struct.md), so it is the runtime's and not golib's. The wrapper therefore holds its map in the
    // same one-word StrongBox the Array kind publishes its backing through: a class field breaks the
    // load-time cycle and keeps every member. `default` stays the nil map (a null holder reads as
    // `default(map<K,V>)`), and golib's reflection already unwraps the holder (TryUnwrapWrapperValue's
    // IStrongBox step), so the Go value seen through reflect is the map itself.
    public bool HoldsMapInHolder = false;

    // A named slice or channel type whose OWN value closes a struct cycle .NET cannot load ([GoTwinValue], stamped by the
    // converter's structTwinFieldsOf; `type Nodes []Node` under `type Node struct{ Kids Nodes }`). Holding the value in a
    // class, as HoldsMapInHolder does, would share one slice header between two copies of the wrapper; instead the value
    // is stored as golib's non-generic layout twin of the same layout (GoSliceCell, GoChanCell), reinterpreted in place,
    // so the cycle no longer passes through a generic struct and copies stay copies. A PRIVATE [UnscopedRef] ref property
    // named m_value stands for the field: only this template's own code names it, so every site below (`ref m_value`,
    // `m_value = v`, `source.m_value`) is unchanged, and the write-to-a-temporary hazard of a ref property (the reason a
    // twinned struct FIELD is a value property, structTwinEmission.go) needs a Go-visible name an rvalue can reach.
    public bool TwinValue = false;

    // A defined type over a struct that contributes fields (`type CacheHashKey key`). Without its own
    // equality the wrapper falls back to ValueType.Equals and ValueType.GetHashCode, which box it and
    // read m_value by reflection (the inner struct overrides Equals, so the runtime cannot compare bits)
    // and then call m_value's own Equals(object) and GetHashCode. EqualityOverrides states that same
    // answer directly, and GoEquatablePart adds IEquatable<T> so a Dictionary key takes it unboxed.
    public bool StructEquality = false;

    // The Go methods declared on this type, and its own name (TypeGenerator.GoMethodNames). A Go method
    // is an extension method, which loses to any applicable instance member, and a member may not share
    // its type's name, so a map or channel wrapper YIELDS each of these names: a member implementing an interface becomes its explicit implementation, and Set is
    // dropped for its door (Symbols.MapWrapperSet). IChannelTypeTemplate's explicit-only Close is the
    // same rule, applied before there was a census.
    public ICollection<string> GoMethodNames = [];

    // The Go methods declared on this type WITHOUT its own name (TypeGenerator.DeclaredGoMethodNames); set only for a
    // defined type over a struct, whose forwarded fields tell the two apart (ForwardName).
    public ICollection<string> DeclaredGoMethodNames = [];

    // The name a forwarded struct field (its simple name, '@'-escaped for a keyword) is declared under on this wrapper,
    // or null when the wrapper must not carry it:
    // - "_" is never forwarded;
    // - a Go method of this type shadows the field (the method is at depth 0), so it is dropped;
    // - a field named like this TYPE cannot be declared as itself (CS0542), so it takes the converter's marked spelling
    //   (typeCollidingFieldName in convSelectorExpr.go): one marker, or two when the field arrived '@'-escaped (a
    //   keyword, `type file` over a struct with a promoted `file`) or this type is itself marker-renamed (`type union`,
    //   emitted as Δunion). The converter spells the read `t.ΔTag` and the address `Tag.ᏑΔTag` the same way.
    private string? ForwardName(string simpleName)
    {
        if (simpleName == "_" || DeclaredGoMethodNames.Contains(simpleName.TrimStart('@')))
            return null;

        return OwnNameSpelling(simpleName) ?? (GoMethodNames.Contains(simpleName) ? null : simpleName);
    }

    // The marked spelling of a field named like this type, or null for any other name. It reads the TYPE's escape, not
    // the field's: a field-box reference arrives unescaped (Ꮡfile), and a field equal to an '@'-escaped type name is
    // that same keyword.
    private string? OwnNameSpelling(string simpleName)
    {
        string raw = simpleName.TrimStart('@');
        string ownName = GetSimpleName(ObjectName, dropGeneric: true);
        string own = ownName.TrimStart('@');

        if (own == raw)
            return ownName.StartsWith("@", StringComparison.Ordinal) ? $"{ShadowVarMarker}{ShadowVarMarker}{raw}" : $"{ShadowVarMarker}{raw}";

        return own == $"{ShadowVarMarker}{raw}" ? $"{ShadowVarMarker}{ShadowVarMarker}{raw}" : null;
    }

    // The name a forwarded member is declared under: its own (simple or qualified) name, or ForwardName's marked one.
    private static string DeclaredName(string memberName, string forwardName) =>
        forwardName == GetSimpleName(memberName) ? memberName : forwardName;

    // The suffix of a forwarded field's box reference (Ꮡ + suffix): the unescaped name, or the marked one for a field
    // named like this type (the converter's `Tag.ᏑΔTag`).
    private string ReferenceSuffix(string memberName) =>
        OwnNameSpelling(GetSimpleName(memberName)) ?? GetUnsanitizedIdentifier(memberName);

    private bool UsesHolder => TypeClass == "Array" || HoldsMapInHolder;

    // The wrapper's one field (TwinValue above). A generic wrapper's [GoTwinField] names the unbound generic, which golib
    // closes through the m_value property's type (CS0416 refuses a type parameter in an attribute argument). The
    // property is readonly, so a readonly member reads the storage itself rather than a defensive copy.
    private string ValueFieldDeclaration => TwinValue && TypeClass is "Slice" or "Channel" ?
        $"[global::go.golib.GoTwinField(typeof({(ObjectName.Contains('<') ? (TypeClass == "Slice" ? "slice<>" : "channel<>") : TypeName)}), \"m_value\")] private global::go.golib.{(TypeClass == "Slice" ? "GoSliceCell" : "GoChanCell")} ᵂm_value;\r\n" +
        $"        [global::System.Diagnostics.CodeAnalysis.UnscopedRef] private readonly ref {TypeName} m_value => ref global::go.golib.GoTwin.{(TypeClass == "Slice" ? "Slice" : "Chan")}<{TargetTypeName}>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂm_value));" :
        $"private {ReadOnly}{ValueFieldType}{Nullable} m_value;";

    private string ImplementedInterface => TypeClass switch
    {
        // A named []byte also implements IByteSeq, Go's `~[]byte | ~string` union, and IGoByteSliceWrapper, golib's
        // conversion into a type parameter of that union (ISliceTypeTemplate.ByteSeqMembers).
        "Slice" => $" : ISlice<{TargetTypeName}>, ISupportMake<{ObjectName}>, ISliceWrap<{ObjectName}, {TargetTypeName}>" +
            (ISliceTypeTemplate.IsByteSlice(TargetTypeName) ? $", IByteSeq<{ObjectName}, byte>, global::go.golib.IGoByteSliceWrapper<{ObjectName}>" : ""),
        "Map" => $" : IMap<{TargetTypeName}, {TargetValueTypeName}>, ISupportMake<{ObjectName}>",
        // A Go method named GetEnumerator takes the public enumerator, so `foreach` reads IEnumerable<T> (IChannelTypeTemplate).
        "Channel" => $" : IChannel<{TargetTypeName}>, ISupportMake<{ObjectName}>" +
            (GoMethodNames.Contains("GetEnumerator") ? $", global::System.Collections.Generic.IEnumerable<{TargetTypeName}>" : ""),
        "Array" => $" : IArray<{TargetTypeName}>, ISupportMake<{ObjectName}>, global::go.golib.IGoValueAssign<{ObjectName}>, global::go.golib.IGoArrayStorage<{ObjectName}, {TargetTypeName}>",
        "Pointer" => $" : IPointer<{TargetTypeName}>, ICorePointer<{ObjectName}, {TargetTypeName}>, INilPointer, global::System.IEquatable<{ObjectName}>",
        // Generic-math declarations so a [GoType num:] wrapper satisfies converter-emitted
        // numeric constraints as a type ARGUMENT — slices.Sort's `cmp.Ordered` maps to
        // IAddition/IEquality/IComparisonOperators (time.Duration in runtime/debug's
        // SetGCPercent sort was CS0315 ×3); the operators below already exist for every
        // numeric kind, only the interface declarations were missing (the golib uintptr
        // struct precedent).
        "Numeric" => NumericInterfaces,
        _ when TypeName == "@string" => StringInterfaces,
        // A `~bool` type parameter reads and makes a defined bool type through this interface (golib BoolToType, TypeToBool).
        _ when TypeName == "bool" => $" : global::go.golib.IGoBoolWrapper<{ObjectName}>",
        _ => UnderlyingArrayElementType is null ? "" : $" : IArray<{UnderlyingArrayElementType}>, global::go.golib.IGoValueAssign<{ObjectName}>, global::go.golib.IGoArrayStorage<{ObjectName}, {UnderlyingArrayElementType}>"
    };

    // A named type over `string` is ORDERED in Go: `cmp.Ordered` admits it, so `slices.Sort` over `[]Path` (`type Path
    // string`) is legal, as are cmp.Compare, slices.Max/Min/BinarySearch and the builtin min/max. The converter maps
    // cmp.Ordered to IAddition/IEquality/IComparisonOperators, and golib's N-argument min/max binds IComparable<T>, so
    // the wrapper declares all of them (IEqualityOperators rides IComparisonOperators). @string declares the same set,
    // and the numeric wrappers above are the precedent; the operators and CompareTo they need are in
    // StringSurfaceMembers. Without these, every Ordered consumer instantiated with a named string was CS0315 (TS
    // readiness C6: tspath's `slices.Sort(orderedGroups)`).
    //
    // A `~string` type parameter converts a string INTO the wrapper (`T(s)`, an untyped string constant used as T) through
    // golib's StringToType<T>(@string), which reaches this constructor through IGoStringWrapper<TSelf> with no reflection,
    // as the numeric wrappers' IGoNumericWrapper does for `~int`.
    //
    // It is also a member of Go's `~[]byte | ~string` union, which the converter emits as IByteSeq<TSelf, byte>:
    // jsontext passes its named strings and named []byte to the same `~[]byte | ~string` functions (TS readiness
    // C16). The surface below implements it, @string's own way: the sub-slices return the wrapper.
    //
    // A Go method named GetEnumerator takes the public rune enumerator, so `foreach` (Go's range over the string) reads
    // IEnumerable<(nint, int)>, which C# binds before an extension GetEnumerator (R7; StringSurfaceMembers).
    private string StringInterfaces =>
        $" : global::System.IComparable<{ObjectName}>, global::System.Numerics.IComparisonOperators<{ObjectName}, {ObjectName}, bool>, global::System.Numerics.IAdditionOperators<{ObjectName}, {ObjectName}, {ObjectName}>, IByteSeq<{ObjectName}, byte>, global::go.golib.IGoStringWrapper<{ObjectName}>" +
        (GoMethodNames.Contains("GetEnumerator") ? ", global::System.Collections.Generic.IEnumerable<(nint, int)>" : "");

    // A numeric wrapper over an INTEGER underlying (not float/complex) — the modulus, bitwise and
    // shift operators exist for it (NumericTypeTemplate.GetComplementOperator, same kind-gate), so
    // it can ALSO satisfy a converter-emitted `~integer` operator constraint that lifts to
    // IModulus/IBitwise/IShiftOperators. internal/trace's `type dataTable[EI ~uint64, E]`
    // instantiated with `type stringID uint64` was CS0315 ×48 on exactly these three interfaces.
    // Float/complex keep only the common set below (they have no %/&/<<). IShiftOperators uses the
    // BCL shape <T, int, T> — the shift count is int (see the converter's lifted-shift note).
    private bool IsIntegerNumeric => TypeClass == "Numeric" && !TypeName.StartsWith("float") && !TypeName.StartsWith("complex");

    private string NumericInterfaces
    {
        get
        {
            // Complex kinds have no ordered comparisons (Go spec: == / != only; C# complex has no
            // <//<=/>/>= either) — the operators are gated in NumericTypeTemplate, so declaring
            // IComparisonOperators here would be CS0535.
            //
            // IComparable<T> rides the SAME gate and is the ordering interface's other half: the
            // operators satisfy a constraint that lifts to IComparisonOperators, but the BCL's own
            // ordering surface — Array/List.Sort, SortedSet, Comparer<T>.Default, and golib's
            // N-argument `min`/`max` (`where T : IComparable<T>`) — binds IComparable<T> instead,
            // which a named numeric could not satisfy. Go's `min(a-got, got-a, a-got+q, got-a+q)`
            // over `type fieldElement uint16` (crypto/internal/mlkem768's TestDecompressCompress)
            // was CS0315 for exactly that reason. The wrapper is IEquatable<T> already; this makes
            // it ordered as well, matching the golib `uintptr`/`@string` structs, which are both.
            string comparisonInterface = TypeName.StartsWith("complex") ? "" : $" global::System.IComparable<{TargetTypeName}>, global::System.Numerics.IComparisonOperators<{TargetTypeName}, {TargetTypeName}, bool>,";

            string interfaces = $" : global::System.IEquatable<{TargetTypeName}>, global::System.Numerics.IAdditionOperators<{TargetTypeName}, {TargetTypeName}, {TargetTypeName}>, global::System.Numerics.ISubtractionOperators<{TargetTypeName}, {TargetTypeName}, {TargetTypeName}>, global::System.Numerics.IMultiplyOperators<{TargetTypeName}, {TargetTypeName}, {TargetTypeName}>, global::System.Numerics.IDivisionOperators<{TargetTypeName}, {TargetTypeName}, {TargetTypeName}>, global::System.Numerics.IEqualityOperators<{TargetTypeName}, {TargetTypeName}, bool>,{comparisonInterface} global::System.Numerics.IIncrementOperators<{TargetTypeName}>, global::System.Numerics.IDecrementOperators<{TargetTypeName}>, global::System.Numerics.IUnaryNegationOperators<{TargetTypeName}, {TargetTypeName}>";

            if (IsIntegerNumeric)
                interfaces += $", global::System.Numerics.IModulusOperators<{TargetTypeName}, {TargetTypeName}, {TargetTypeName}>, global::System.Numerics.IBitwiseOperators<{TargetTypeName}, {TargetTypeName}, {TargetTypeName}>, global::System.Numerics.IShiftOperators<{TargetTypeName}, int, {TargetTypeName}>";

            // golib's type-parameter conversions reach a named numeric type through this interface, not reflection
            // (NumericTypeTemplate.GetNumericWrapperMembers implements it, on the same gate).
            interfaces += NumericTypeTemplate.ImplementsNumericWrapper(TypeName) ?
                $", global::go.golib.IGoNumericWrapper<{TargetTypeName}>" :
                $", global::go.golib.IGoComplexWrapper<{TargetTypeName}>";

            return interfaces;
        }
    }

    private string InterfaceImplementation => TypeClass switch
    {
        "Slice" => ISliceTypeTemplate.Generate(ObjectName, ConstructorName, TypeName, TargetTypeName, GoMethodNames),
        "Map" => HoldsMapInHolder ?
            IMapTypeTemplate.Generate(ObjectName, ConstructorName, TargetTypeName, TargetValueTypeName!, GoMethodNames, ValueMember, made => $"new {ValueFieldType}({made})") :
            IMapTypeTemplate.Generate(ObjectName, ConstructorName, TargetTypeName, TargetValueTypeName!, GoMethodNames),
        "Channel" => IChannelTypeTemplate.Generate(ObjectName, ConstructorName, TypeName, TargetTypeName, GoMethodNames, ElementDims),
        "Array" => IArrayTypeTemplate.Generate(ObjectName, TypeName, TargetTypeName, TargetTypeSize, GoMethodNames),
        "Numeric" => NumericTypeTemplate.Generate(TypeName, TargetTypeName, GoMethodNames),
        "Pointer" => PointerTypeTemplate.Generate(ObjectName, TargetTypeName),
        _ => UnderlyingArrayElementType is null ? "" : IArrayViewTypeTemplate.Generate(ObjectName, TypeName, UnderlyingArrayElementType, GoMethodNames)
    };

    // Only the plain (struct-underlying) wrapper needs this: every array/slice-backed kind already
    // declares its own Clone()/ICloneable through IArrayTypeTemplate, IArrayViewTypeTemplate or
    // ISliceTypeTemplate, and re-declaring would be CS0102/CS0111.
    private bool EmitsValueClone => ValueClone && UnderlyingArrayElementType is null &&
        TypeClass is not ("Array" or "Slice" or "Map" or "Channel" or "Pointer" or "Numeric");

    private string ValueCloneInterface => EmitsValueClone ?
        (string.IsNullOrEmpty(ImplementedInterface) ? " : IGoValueClone" : ", IGoValueClone") + $", global::go.golib.IGoValueAssign<{ObjectName}>" : "";

    // Go's whole assignment into an existing location of this defined struct type: the inner struct's own in-place copy
    // (StructTypeTemplate.ValueAssignImplementation), reached through GoValueAssign.Into so the inner struct's member name
    // never matters. A Go method named AssignFrom on THIS type makes the member ΔAssignFrom (the converter agrees).
    private string AssignFromMethod => GoMethodNames.Contains("AssignFrom") ? "ΔAssignFrom" : "AssignFrom";

    private string ValueCloneImplementation => EmitsValueClone ?
        $$"""

                // Go by-value copy of {{ObjectKind}} '{{ObjectName}}'
                public {{EscapeCsTypeName(ObjectName)}} {{ValueCloneMethod}}() => new {{ObjectName}}({{Value}}.{{ValueCloneMethod}}());

                object global::System.ICloneable.Clone() => {{ValueCloneMethod}}();

                // Go whole assignment into this value's own storage
                public void {{AssignFromMethod}}(in {{EscapeCsTypeName(ObjectName)}} source) => global::go.golib.GoValueAssign.Into(ref m_value, source.m_value);

                {{EscapeCsTypeName(ObjectName)}} global::go.golib.IGoValueAssign<{{ObjectName}}>.AssignedFrom(in {{EscapeCsTypeName(ObjectName)}} source)
                {
                    {{EscapeCsTypeName(ObjectName)}} target = this;
                    target.{{AssignFromMethod}}(source);
                    return target;
                }

        """ : "";

    private string ValueGetter => TypeClass switch
    {
        // The Array kind supplies its own BLOCK-bodied Value (see ValueProperty): its lazy backing is
        // published with an interlocked CAS, which an expression-bodied `??=` cannot express.
        // The array-view wrapper's `Value` must route through `view` (ensure the underlying's lazy
        // backing materializes on THIS wrapper's own m_value, then return a copy sharing that T[]):
        // the converter emits `b.Value[i] = v` inside the wrapper's pointer-receiver methods, and a
        // plain by-value `m_value` would lazily allocate on the returned temp — silently dropping
        // every write on virgin storage (the pallocBits fill-loop shape).
        _ => UnderlyingArrayElementType is null ? "m_value" : "view‿"
    };

    private string Value => TypeClass switch
    {
        "Array" => ValueMember, // Null-coalescing property auto-creates array on first reference
        _ => HoldsMapInHolder ? ValueMember : "m_value"
    };

    // The underlying-value property's name: `Value`, or NamedWrapperValue when this wrapper's own type is named
    // Value, since a member may not share its type's name (CS0542; Common.WrapperValueMember).
    //
    // A defined type over a struct with a field named Value takes NamedWrapperValue as well. The wrapper forwards
    // that field under its Go name (`gt.Value` IS the field in Go), so the accessor named alike was a second
    // `Value` member: gorm's `type Gt Eq`, Eq holding `Column, Value interface{}`, was CS0102. The wrapper reads its
    // underlying through m_value, never this property, and no reader outside the template names a STRUCT
    // wrapper's accessor (every WrapperValueMember reader is a numeric, slice, map, chan or array wrapper's).
    private string ValueMember => ForwardedStructMembers?.Any(member => GetSimpleName(member.memberName) == "Value") is true
        ? NamedWrapperValue
        : WrapperValueMember(ObjectName);

    // The Pointer struct supplies its own ref-returning Value (PointerTypeTemplate); emitting the
    // base value property too is a duplicate member (CS0102).
    private string EqualityExpression => TypeClass switch
    {
        // A named pointer is a struct over its box: the pointers are equal when the boxes are (ж<T>'s == answers a null
        // box and the nil box alike, so nil == nil), with nothing boxed.
        "Pointer" => "left.m_value == right.m_value",
        UnsafePointerTypeClass => "left.m_value == right.m_value",
        // The values' own ==. Such a wrapper has no Equals of its own type: left.Equals(right) boxed both sides and compared
        // by reflection for a string, bool or channel, and boxed one side for an array.
        "Channel" => "left.m_value == right.m_value",
        "Array" => $"left.{Value} == right.{Value}",
        _ when TypeName is "@string" or "bool" => "left.m_value == right.m_value",
        _ => "left.Equals(right)"
    };

    // A defined type over unsafe.Pointer (`type Pointer unsafe.Pointer`, protobuf's internal/impl) stores a CLASS, and a
    // nil unsafe.Pointer has TWO representations: a null reference (the wrapper's zero value) and a nil-constructed box
    // (what `nil` converts to, e.g. `atomic.StorePointer(pp, nil)` through the wrapper's own storage). The default arms
    // reach ValueType.Equals, which calls the field's Equals(object), and a nil box answers false against a null
    // reference: after a nil store the wrapper would read non-nil, unequal to its zero value, miss its own map key and
    // compare unequal through an interface (NamedUnsafePointerReverseAndNil). Every comparison here goes through golib's
    // box operator instead, which treats both representations as nil and otherwise compares by Go pointer identity
    // (unsafe.Pointer.Equals), and the hash answers the same fact (a nil box hashes as its zero order token).
    private const string UnsafePointerTypeClass = "global::go.unsafe_package.Pointer";

    // A named slice/map/channel's `s == nil` — the ONLY comparison Go permits on these kinds — renders
    // as `s == default!` (nil literal in value context) or `s == nil` (pointer context), and BOTH bind
    // THIS `operator ==(S, NilType)` overload, not the same-type operator above (verified against the
    // emitted C# — reverting EqualityExpression has no effect; reverting this flips the result). The
    // SLICE wrapper's default `value.Equals(default(S))` is structural CONTENT equality (its
    // ISliceTypeTemplate Equals(ISlice<T>?) compares the backing arrays element-wise), so a non-nil
    // EMPTY named slice (`S{}`, `make(S, 0)`, an `s[len(s):]` tail) was misclassified as nil. Delegate
    // to slice<T>'s own == NilType — REPRESENTATION nilness (null backing array, R13) — so `IntSlice{}
    // == nil` is false while the zero value stays nil. Map/channel delegate the same way, to map<K,V>'s
    // and channel<T>'s own == NilType (no backing store): the wrapper declares no Equals(S), so the old
    // `value.Equals(default(S))` boxed both values into ValueType.Equals, which reads the fields by
    // reflection, and answered the same question (map<K,V>.Equals is ReferenceEquals(m_map); channel<T>
    // compares its core) at that cost on every `m == nil`. Pointer reads its box, and array/numeric/string/struct/any are
    // not nil-comparable in Go — all keep the default.
    private string NilComparisonExpression => TypeClass switch
    {
        "Slice" => "value.m_value == nil",
        "Map" => $"value.{Value} == nil",
        "Channel" => "value.m_value == nil",
        // STRUCTURAL nil for pointers: the zero value holds a null box and a typed nil holds the nil box, and both are
        // the same Go nil pointer. Read off the box, so a wrapper whose name claims IsNilPointer is not boxed to ask.
        "Pointer" => "value.m_value is null || value.m_value.IsNilPointer",
        UnsafePointerTypeClass => "value.m_value == nil",
        _ => $"value.Equals(default({ObjectName}))"
    };

    // A nil→named-POINTER conversion yields the type's CANONICAL typed nil instance (mirrors
    // ж<T>.NilBox): the boxed value keeps its Go type (`%T`, reflect.TypeOf((*T)(nil)), typed-nil
    // interface semantics) and reference-compares equal across conversion sites. Every other kind
    // keeps its plain zero value.
    private string NilConversionExpression => TypeClass switch
    {
        "Pointer" => PointerWrapperMember(ObjectName, "NilInstance"),
        _ => $"default({ObjectName})!"
    };

    // A named fixed-size Go array's backing is allocated LAZILY, and the lazy slot is shared mutable
    // state: `m_value ??= new array<E>(N)` is a read-modify-write, so two threads that first-touch the
    // SAME zero-valued wrapper each allocate a backing and the second store ORPHANS the first — along
    // with every element pointer already derived from it. The loss is silent (no fault, no exception),
    // bounded to a microsecond-wide start-up window, and measured at ~97% of concurrent first-touch
    // trials (`src/tests/ElemAliasProbe`, arm7 — 872 of 900 at the `??=` emission, 0 of 900 here).
    //
    // The publish is therefore an interlocked CAS: every racing thread allocates, exactly one wins the
    // slot, and the losers DISCARD their allocation before anything can derive an element address from
    // it — which is what makes the fix correct rather than merely narrower. The cold path pays one CAS,
    // once per wrapper for the life of the value; the warm path pays a reference load and a null test.
    //
    // The slot is a REFERENCE rather than `array<E>?` because an interlocked publish needs ONE machine
    // word. `array<E>` is a 3-field readonly struct (backing + window low/length), so `array<E>?` is 24
    // bytes: it can neither be CAS'd nor even READ without tearing while another thread writes it. The
    // holder carries the WHOLE value, which the narrower alternative — holding the bare `E[]` — would
    // not: a constructor-supplied array may be an ALIAS WINDOW (`array<E>.Alias`, Go's `(*[N]E)(s)`)
    // whose `Source` is WIDER than the array, and flattening it to its backing would silently widen the
    // named array to the whole allocation and shift its origin. It is allocated only where a value was
    // already being allocated (the lazy backing, `Clone()`, an explicit conversion); `default(T)`
    // allocates nothing, and the wrapper struct itself SHRINKS from 24 bytes to 8.
    //
    // `StrongBox<array<E>>` and not plain `object`: both are one word and both preserve the value, but
    // an `object` slot makes every warm read an `unbox.any` — a type-check helper CALL in the hot loop
    // — while the typed holder reads a field at a fixed offset. Measured on the element-address path
    // (`ref Value[i]`, the form converted element reads and writes emit), 64 cold tables: 1.97 ns/op at
    // the `??=` emission, 4.13 with an `object` slot, 2.45 with the holder.
    //
    // The cost that remains is one dependent load, and the probe reports it honestly (arm9, both
    // emissions measured in one process): the raw `Value` getter gets FASTER (1.03 -> 0.87 ns/op — the
    // wrapper struct shrank from 24 bytes to 8, so every Go by-value array copy moved too), the element
    // path over ONE long-lived table — what the corpus's named arrays actually are, and where the JIT
    // hoists the loop-invariant getter — moves between -1% and +12% run to run (1.70..1.77 ->
    // 1.79..1.93 ns/op), and the pathological shape of 64 separate non-resident tables costs +17..25%.
    // That is the price of closing a silent lost write.
    //
    // This closes DOOR 2 of the element-aliasing family (`docs/phase4/INVESTIGATION-element-aliasing.md`):
    // the wrapper's own getter, reached by ref with no golib on the path, which door 1's per-box publish
    // gate in `ж<T>.at()` structurally cannot see. It does NOT close a materialization that happens on a
    // by-value COPY of the wrapper (the copy's field is the one published) — that is the mpallocbits
    // operator-copy door, tracked separately.
    //
    // The two paths are split so the warm one inlines (P-256 R2, COORD ruling 2026-10-22). With the
    // allocation and the CAS in the getter's body, the JIT kept `get_Value` as a call, and every element
    // read of a named array paid it: crypto/internal/fips140/nistec's fiat `p256Mul` reads 24 limbs of
    // its [4]uint64 wrappers per multiply. Now the getter is the reference load and the null test,
    // marked AggressiveInlining, and the first touch, which allocates and publishes exactly as above,
    // is `materialize‿` (U+203F, which no Go type's name can hold: CS0542), marked NoInlining so its body never counts
    // against a caller's budget.
    // The lazy backing's constructor arguments: the length alone when `default(element)` is already
    // the element's Go zero value, and the length plus a construction lambda when it is not. golib's
    // `array<T>(nint length, Func<T> elementFactory)` overload is the same one the CONVERTER's
    // arrayLengthArgs renders for every zero-value site it can spell; this is that argument list
    // reached from the generator side, so a named array's zero value is built the same way whichever
    // half of the toolchain gets there first.
    private string LazyBackingArguments => ElementZeroFactory is { Length: > 0 } factory ?
        $"{TargetTypeSize ?? "0"}, static () => {factory}" :
        TargetTypeSize ?? "0";

    private string ValueProperty => TypeClass switch
    {
        "Pointer" => "",
        "Array" =>
            $$"""
                      public {{TypeName}} {{ValueMember}}
                      {
                          [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
                          get => m_value is { } value ? value.Value : materialize‿();
                      }

                      [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
                      private {{TypeName}} materialize‿()
                      {
                          {{ValueFieldType}} created = new {{ValueFieldType}}(new {{TypeName}}({{LazyBackingArguments}}));
                          return (global::System.Threading.Interlocked.CompareExchange(ref m_value, created, null) ?? created).Value;
                      }
              """,
        // A self-containing map's holder (see HoldsMapInHolder): a null holder is the nil map. READONLY,
        // because the map template's readonly indexer reads the map through this property.
        _ when HoldsMapInHolder => $"        {MemberScope} readonly {TypeName} {ValueMember} => m_value is {{ }} holder ? holder.Value : default;",
        _ => $"        {MemberScope} {TypeName} {ValueMember} => {ValueGetter};"
    };

    // A wrapper over golib's `uintptr` STRUCT needs its own bridges to the plain numeric world:
    // `gclinkptr x = 0` / `(gclinkptr)someNuint` would otherwise chain TWO user-defined
    // conversions (nuint→uintptr, uintptr→gclinkptr), which C# never composes. The nuint bridge
    // (plus UntypedInt for named untyped consts) restores the reachability the old
    // System.UIntPtr alias provided for free.
    // A named type over `any` (`type Symbol any` — plugin; also crypto.PublicKey/PrivateKey,
    // driver.Value, json.Token) cannot declare user-defined conversions to or from its
    // underlying: `any` is System.Object, the base type of everything (CS0553 ×2). No bridge is
    // lost — boxing already converts any value to object, `(Symbol)obj` is the unbox-cast, and
    // the `new Symbol(value)` constructor plus the NilType operators are unaffected.
    // C# requires a user-defined conversion operator to be public — there is no legal non-public
    // form (CS0558), so the MemberScope narrowing every OTHER wrapped-type-facing member takes
    // (the constructor, .Value) is not an option here. When the wrapper is public but the wrapped
    // type is not, NEITHER modifier is legal — public would expose the type (CS0053), internal
    // would be CS0558 — so the pair is omitted outright rather than weakened. This costs nothing Go
    // promised: TypeName here is always a Go DEFINED type's underlying (never a true alias — see
    // the design doc), and Go itself requires an EXPLICIT conversion between a defined type and its
    // underlying, never an implicit one. The constructor and `.Value` (now correctly internal in
    // this same case) remain the explicit path for every consumer, all of which are sibling files
    // in the one test assembly under the whitebox-reference model.
    private bool OmitUnderlyingConversionOperators => Scope!.StartsWith("public") && !WrappedTypeIsPublic;

    // For a defined type over another defined SLICE type (`type fermat nat`): the base the Go source names,
    // and whether it is public. The wrapper holds the bottom slice, so it converts to and from the base
    // through that slice; a public wrapper over a non-public base omits the pair, as above.
    public string? NamedBaseTypeName = null;
    public bool NamedBaseIsPublic = true;

    private string NamedBaseConversionOperators => NamedBaseTypeName is null || Scope!.StartsWith("public") && !NamedBaseIsPublic ? "" :
        $$"""

                // Handle conversions between '{{NamedBaseTypeName}}' and {{ObjectKind}} '{{ObjectName}}', the type it is defined over
                public static implicit operator {{ObjectName}}({{NamedBaseTypeName}} value) => new {{ObjectName}}(({{TypeName}})value);

                public static implicit operator {{NamedBaseTypeName}}({{ObjectName}} value) => ({{NamedBaseTypeName}})value.{{Value}};
        """;

    // Go converts between a type defined over a named array and the array itself, `board([2]int{1, 2})` and
    // `[2]int(b)` with `type board grid`, and C# applies one implicit conversion, which stops at `grid`.
    private string ArrayConversionOperators => !ConvertsFromUnderlyingArray ? "" :
        $$"""


                // Handle conversions between 'array<{{UnderlyingArrayElementType}}>' and struct '{{ObjectName}}'
                public static implicit operator {{ObjectName}}(array<{{UnderlyingArrayElementType}}> value) => new {{ObjectName}}(({{TypeName}})value);

                public static implicit operator array<{{UnderlyingArrayElementType}}>({{ObjectName}} value) => (array<{{UnderlyingArrayElementType}}>)value.view‿;
        """;

    private string UnderlyingConversionOperators => TypeName is "any" or "object" || OmitUnderlyingConversionOperators ? "" :
        $$"""
                // Handle implicit conversions between '{{TypeName}}' and {{ObjectKind}} '{{ObjectName}}'
                public static implicit operator {{ObjectName}}({{TypeName}} value) => new {{ObjectName}}(value{{ConversionCopy}});

                public static implicit operator {{TypeName}}({{ObjectName}} value) => value.{{Value}}{{ConversionCopy}};
        """;

    // Go's conversion between a defined type and the struct it is defined over (`counts(c)`, `Counts(x)`)
    // yields a COPY. A wrapper the converter stamped [GoValueClone("Value")] holds reference-backed array
    // storage at some depth, so handing the value over as-is ALIASED it: writes through the converted value
    // reached the source's arrays (DefinedStructArrayFields found `99 99` where Go prints `5 99`). Go has no
    // implicit conversion between named struct types, so these operators run only where Go converts, and
    // copying there is always Go's semantics. Every other wrapper keeps the plain hand-over.
    private string ConversionCopy => EmitsValueClone ? $".{ValueCloneMethod}()" : "";

    private string UintptrBridgeOperators => TypeName != "uintptr" ? "" :
        $"""

                public static implicit operator {ObjectName}(nuint value) => new {ObjectName}((uintptr)value);

                public static implicit operator nuint({ObjectName} value) => ((uintptr)value.{Value}).Value;

                public static implicit operator {ObjectName}(UntypedInt value) => new {ObjectName}((uintptr)(nuint)value);

        """;

    // A named type over a plain INTEGER needs the UntypedInt bridge for named untyped
    // consts: `(token)(endBlockMarker)` (compress/flate, CS0030 ×2) would otherwise chain
    // two user-defined conversions (UntypedInt→uint32, uint32→token), which C# never
    // composes. A named FLOAT needs it for the same reason: Go converts an untyped integer
    // constant to a defined float type implicitly (`NewLimiter(limit, burst)` with a local
    // `const limit = 1` and `type Limit float64`, golang.org/x/time/rate's tests, CS1503),
    // and UntypedInt reaches float64 only through its own user-defined conversion.
    private string UntypedIntBridgeOperator => TypeName is "byte" or "uint8" or "uint16" or "uint32" or "uint64" or "int8" or "int16" or "int32" or "int64" or "nint" or "nuint" or "rune" or "float32" or "float64" ?
        $"""

                public static implicit operator {ObjectName}(UntypedInt value) => new {ObjectName}(({TypeName})value);

        """ : "";

    // Go converts a named numeric to ANY numeric type in one step (`int(k)`, `uint64(off)`, `float64(t)`);
    // the implicit operator to the underlying reaches only the targets C# widens to implicitly, so a
    // narrowing, a sign change or a float-to-integer conversion needed the converter to hop through the
    // underlying (`(nint)(uint8)k`). One explicit operator per basic numeric type makes the Go form a single
    // cast. Each is the underlying's own C# conversion, so the value is the hop's. The underlying itself is
    // skipped (its implicit operator is that conversion), and so is `nuint` over `uintptr`, which the bridge
    // above declares. Explicit operators never take part in an implicit conversion, and a cast to one of
    // these types binds the exact-target operator, so no existing cast changes meaning.
    private static readonly string[] s_basicNumericTargets = ["int8", "int16", "int32", "int64", "nint", "uint8", "uint16", "uint32", "uint64", "nuint", "uintptr", "float32", "float64"];

    private static string? BasicNumericName(string typeName) => typeName switch
    {
        "sbyte" => "int8",
        "short" => "int16",
        "int" or "rune" => "int32",
        "long" => "int64",
        "byte" => "uint8",
        "ushort" => "uint16",
        "uint" => "uint32",
        "ulong" => "uint64",
        "float" => "float32",
        "double" => "float64",
        _ => Array.IndexOf(s_basicNumericTargets, typeName) >= 0 ? typeName : null
    };

    private string BasicNumericConversionOperators
    {
        get
        {
            if (TypeClass != "Numeric" || BasicNumericName(TypeName) is not { } underlying)
                return "";

            StringBuilder operators = new();

            foreach (string target in s_basicNumericTargets)
            {
                if (target == underlying || target == "nuint" && underlying == "uintptr")
                    continue;

                operators.Append($"""

                        public static explicit operator {target}({ObjectName} value) => ({target})value.{Value};

                """);
            }

            return operators.ToString();
        }
    }

    // The float twin of the bridge above — needed because a Go literal with an EXPONENT (`const
    // gcCPULimiterUpdatePeriod = 10e6`) is a FLOAT literal syntactically even when its value is a
    // whole number, so go/types classifies the untyped constant as UntypedFloat, not UntypedInt.
    // A BARE reference to it (or arithmetic over it, `x / 2`) renders as the golib UntypedFloat
    // WRAPPER struct exactly like a named untyped INT constant renders as UntypedInt
    // (exprRendersUntypedConstWrapper) — go/types only accepts this at an integer-typed call site
    // (runtime's `advance(gcCPULimiterUpdatePeriod)`, a time.Duration parameter) when the value IS
    // exactly representable as one, so by the time this operator is ever reached the cast through
    // UntypedFloat's own existing conversion to the primitive underlying type can never truncate a
    // fraction Go itself would have rejected. A named FLOAT takes the same bridge for any untyped
    // float constant (`const half = 0.5` into a `type Limit float64` parameter); the cast to float32
    // rounds exactly as Go's constant conversion to a float32-based type does.
    private string UntypedFloatBridgeOperator => TypeName is "byte" or "uint8" or "uint16" or "uint32" or "uint64" or "int8" or "int16" or "int32" or "int64" or "nint" or "nuint" or "rune" or "float32" or "float64" ?
        $"""

                public static implicit operator {ObjectName}(UntypedFloat value) => new {ObjectName}(({TypeName})value);

        """ : "";

    // A named type over a COMPLEX type needs the bridges from the values an untyped constant renders
    // as: a real literal (`0D`, or `0F` for complex64) and the golib Untyped* wrapper of a named untyped
    // const. Each reaches the underlying (System.Numerics.Complex or golib complex64) only through a
    // user-defined conversion, so `C128 c = 0D` would chain two, which C# never composes (CS0029,
    // CS1503; CS0019 on `c * 2D`, since the wrapper's own operators hide Complex's). The bridges only
    // ever see what go/types already accepted: Go converts an untyped constant to a defined complex type
    // implicitly, and never a typed float value.
    private string ComplexBridgeOperators => TypeName switch
    {
        "complex128" => $"""

                public static implicit operator {ObjectName}(float64 value) => new {ObjectName}(value);

                public static implicit operator {ObjectName}(UntypedInt value) => new {ObjectName}((complex128)value);

                public static implicit operator {ObjectName}(UntypedFloat value) => new {ObjectName}((float64)value);

                public static implicit operator {ObjectName}(UntypedComplex value) => new {ObjectName}((complex128)value);

        """,
        "complex64" => $"""

                public static implicit operator {ObjectName}(float32 value) => new {ObjectName}(value);

                public static implicit operator {ObjectName}(UntypedInt value) => new {ObjectName}((complex64)value);

                public static implicit operator {ObjectName}(UntypedFloat value) => new {ObjectName}((float32)value);

                public static implicit operator {ObjectName}(UntypedComplex value) => new {ObjectName}((complex64)value);

        """,
        _ => ""
    };

    // A named type over `string` is indexed and sub-sliced in Go (`tag[i]`, `tag[i:j]` -
    // reflect StructTag.Get); C# indexing never applies user-defined conversions, so the
    // wrapper forwards the @string surface: element indexers, a Range indexer returning the
    // WRAPPER (a Go sub-slice of a named string keeps the named type), Length for len(), and
    // the u8-literal bridge so span comparisons/assignments bind (census F5, CS0021 x14 +
    // CS0019 x2).
    //
    // The members of that surface under an ASCII name a Go method can also declare (R7; see
    // ISliceTypeTemplate.ClaimableMembers). GenTests' NamedChanMapNumericClaimedMemberTests.
    internal static readonly string[] StringClaimableMembers = ["CompareTo", "GetEnumerator", "Length"];

    // A claimed member of the string surface moves to its explicit IByteSeq / IComparable<T> / IEnumerable<(nint, int)> form.
    private string StringClaimed(string name, string own, string claimed) => GoMethodNames.Contains(name) ? claimed : own;

    private string BoolWrapperMembers => TypeName != "bool" ? "" :
        $"""

                // Go's `T(b)` and `bool(t)` with a `~bool` type parameter instantiated with this type.
                {ObjectName} global::go.golib.IGoBoolWrapper<{ObjectName}>.FromBool(bool value) => new {ObjectName}(value);

                bool global::go.golib.IGoBoolWrapper<{ObjectName}>.ToBool({ObjectName} value) => value.{Value};

        """;

    private string StringSurfaceMembers => TypeName != "@string" ? "" :
        $$"""

                public byte this[int index] => {{Value}}[index];

                public byte this[nint index] => {{Value}}[index];

                public byte this[ulong index] => {{Value}}[index];

                public {{ObjectName}} this[global::System.Range range] => new {{ObjectName}}({{Value}}[range]);

                // The same sub-slice when a bound is not a constant that fits int32: @string's sentinel-free
                // pair, which panics as Go does, keeping the named type (S-c R1-A).
                public {{ObjectName}} slice(nint low) => new {{ObjectName}}({{Value}}.slice(low));

                public {{ObjectName}} slice(nint low, nint high) => new {{ObjectName}}({{Value}}.slice(low, high));

                // The same for an unsigned bound: SliceBound keeps the number Go's panic names.
                [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public {{ObjectName}} slice(global::go.golib.SliceBound low) => new {{ObjectName}}({{Value}}.slice(low));

                [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public {{ObjectName}} slice(global::go.golib.SliceBound low, global::go.golib.SliceBound high) => new {{ObjectName}}({{Value}}.slice(low, high));

                {{StringClaimed("Length", $"public nint Length => {Value}.Length;", $"nint IByteSeq.Length => {Value}.Length;")}}

                // The read-only spread: Go's `append(buf, p...)` emits `append(buf, p.ꓸꓸꓸ)`, as @string's own does, so it is
                // public like a named slice's (an explicit-only member bound nothing there, CS1061 - golang.org/x/text's
                // catmsg.Raw). It, Length, the nint indexer, the Range indexer and the slice pair above implement the
                // read-only half of Go's `~[]byte | ~string` union (IByteSeq; see StringInterfaces) implicitly.
                public global::System.ReadOnlySpan<byte> {{EllipsisOperator}} => {{Value}}.{{EllipsisOperator}};

                // A string member of the union: `string(b)` returns the wrapper's @string unchanged (free, as Go's is), and
                // `[]byte(b)` copies its bytes (ByteSeqExtensions).
                bool IByteSeq<byte>.TryGetSlice(out global::go.slice<byte> window)
                {
                    window = default;
                    return false;
                }

                bool IByteSeq<byte>.TryGetString(out @string value)
                {
                    value = {{Value}};
                    return true;
                }

                // Go's `T(s)` into a `~string` type parameter instantiated with this type (golib StringToType<T>(@string)).
                {{ObjectName}} global::go.golib.IGoStringWrapper<{{ObjectName}}>.FromString(@string value) => new {{ObjectName}}(value);

                public static implicit operator {{ObjectName}}(global::System.ReadOnlySpan<byte> value) => new {{ObjectName}}(new @string(value));

                // Comparisons directly against a `ReadOnlySpan<byte>` — a `u8` string literal, which is
                // zero-allocation static ROM. Without them `v != ""u8` (go/types' goVersion checks) bound
                // the same-type operators through the implicit span conversion above, materializing a
                // fresh @string on EVERY comparison; @string itself carries the identical set, so the
                // named wrapper now has the same literal-comparison cost model as its underlying. Exact
                // match beats the user-defined conversion, so these bind ahead of `==({{ObjectName}}, {{ObjectName}})`;
                // both operand orders are declared because the literal can be written on either side.
                public static bool operator ==({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => left.{{Value}} == right;

                public static bool operator !=({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => left.{{Value}} != right;

                public static bool operator ==(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => left == right.{{Value}};

                public static bool operator !=(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => left != right.{{Value}};

                public static bool operator <({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => left.{{Value}} < right;

                public static bool operator <=({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => left.{{Value}} <= right;

                public static bool operator >({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => left.{{Value}} > right;

                public static bool operator >=({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => left.{{Value}} >= right;

                public static bool operator <(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => left < right.{{Value}};

                public static bool operator <=(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => left <= right.{{Value}};

                public static bool operator >(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => left > right.{{Value}};

                public static bool operator >=(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => left >= right.{{Value}};

                // CONCATENATION, the twin of the comparison set above. Without these the wrapper had no
                // `+` candidate at all, so C# fell back to converting both operands to a C# `string` and
                // using string.Concat — which yields a `string`, not the named type, so every use site
                // that needed the wrapper back failed (`[]S{q + "-e"}`, CS0029), and a `u8` operand had
                // no candidate to reach at all (`S b = q + "-b"u8`, CS0019). Go keeps the named type
                // across a concat (`type S string; s + "x"` is an S), so the same-type overload returns
                // {{ObjectName}}. The span overload forwards to @string's own, whose bytes block-copy
                // straight into the result buffer — no intermediate @string, no UTF-16 transcode; exact
                // match beats the user-defined span conversion, so it binds ahead of the same-type form.
                public static {{ObjectName}} operator +({{ObjectName}} left, {{ObjectName}} right) => new {{ObjectName}}(left.{{Value}} + right.{{Value}});

                public static {{ObjectName}} operator +({{ObjectName}} left, global::System.ReadOnlySpan<byte> right) => new {{ObjectName}}(left.{{Value}} + right);

                public static {{ObjectName}} operator +(global::System.ReadOnlySpan<byte> left, {{ObjectName}} right) => new {{ObjectName}}(left + right.{{Value}});

                // ORDERED, as Go's named string is (cmp.Ordered admits it; see StringInterfaces). The same-type
                // operators and CompareTo forward to @string's byte-wise order, which is Go's string order. Before
                // these, `a < b` over two named strings had no candidate at all (CS0019), so the ordering interfaces
                // could not be declared either.
                public static bool operator <({{ObjectName}} left, {{ObjectName}} right) => left.{{Value}} < right.{{Value}};

                public static bool operator <=({{ObjectName}} left, {{ObjectName}} right) => left.{{Value}} <= right.{{Value}};

                public static bool operator >({{ObjectName}} left, {{ObjectName}} right) => left.{{Value}} > right.{{Value}};

                public static bool operator >=({{ObjectName}} left, {{ObjectName}} right) => left.{{Value}} >= right.{{Value}};

                {{StringClaimed("CompareTo",
                    $"public int CompareTo({ObjectName} other) => {Value}.CompareTo(other.{Value});",
                    $"int global::System.IComparable<{ObjectName}>.CompareTo({ObjectName} other) => {Value}.CompareTo(other.{Value});")}}

                // Go converts a []byte or a []rune straight to a named string (`Pointer(b)`, jsontext's `type Pointer
                // string`). The converter writes that as a cast from the slice, and C# will not chain the slice ->
                // @string -> wrapper conversions on its own (CS0030), so the wrapper converts from each slice kind
                // directly, through @string's own conversion (which copies, as Go's does). Explicit, as Go's is: a
                // conversion is always written. `int` is rune (every converted project aliases rune = System.Int32).
                public static explicit operator {{ObjectName}}(global::go.slice<byte> value) => new {{ObjectName}}((@string)value);

                public static explicit operator {{ObjectName}}(global::go.slice<int> value) => new {{ObjectName}}((@string)value);

                // `for i, r := range s` over a named string: Go decodes it rune by rune exactly as it does a string
                // (index of each rune's first byte, U+FFFD for an invalid byte). The converter emits
                // `foreach (var (i, r) in s)`, which binds this pattern member; it forwards @string's decoding enumerator.
                // Before it the loop had no GetEnumerator to bind (CS1579; TS readiness C12). A Go method GetEnumerator takes it
                // (R7): the loop then reads IEnumerable<(nint, int)>, which StringInterfaces declares for exactly that case.
                {{StringClaimed("GetEnumerator",
                    $"public global::System.Collections.Generic.IEnumerator<(nint, int)> GetEnumerator() => {Value}.GetEnumerator();",
                    $"global::System.Collections.Generic.IEnumerator<(nint, int)> global::System.Collections.Generic.IEnumerable<(nint, int)>.GetEnumerator() => {Value}.GetEnumerator();\r\n\r\n        global::System.Collections.IEnumerator global::System.Collections.IEnumerable.GetEnumerator() => {Value}.GetEnumerator();")}}

        """;

    private string ToStringImplementation => TypeClass switch
    {
        "bool" => $"{Value}.ToString().ToLowerInvariant()",
        // A nil named pointer holds a null box, and prints as a nil *T does.
        "Pointer" => $"(m_value ?? {PointerPrefix}<{TargetTypeName}>.NilBox).ToString()",
        _ => $"{Value}.ToString()"
    };

    // A Go fixed-size array is COMPARABLE and legal as a map key, so equal arrays must be equal and
    // hash alike. With no overrides a C# struct inherits ValueType.Equals/GetHashCode, and BOTH read
    // the single m_value FIELD — which for the Array kind is now a publish holder (see ValueProperty),
    // i.e. a REFERENCE. Two distinct wrappers over equal content then compared unequal and hashed
    // differently, so they missed each other in a map and in reflect.DeepEqual: precisely the silent
    // wrong answer door 2 exists to remove, traded for a different one.
    //
    // Both overrides are needed and the `==` operator is neither of them: `EqualityExpression` binds
    // the wrapper's own `Equals(IArray<E>)` at COMPILE time, which was structural all along and stayed
    // so — which is exactly why the regression is invisible from the source and had to be measured
    // (ElemAliasProbe arm10 checks the compile-time and the runtime overload separately: structural
    // before, `object.Equals` false after, structural again with these).
    //
    // The `is {ObjectName}` test keeps ValueType.Equals's type-strictness (a different Go named array
    // over the same underlying is a different Go type and never equal), while the comparison itself
    // delegates to array<E>'s element-wise Equals/GetHashCode — so neither depends on the slot's shape
    // any more, and a future change of carrier cannot move them again.
    // A self-containing map's holder is a REFERENCE too, so it takes the same pair: ValueType.Equals
    // would compare holder identity, and two wrappers over the same map (or two nil maps, one carried
    // in a holder) would differ where the inline field compared map<K,V>'s own identity. map<K,V>.Equals
    // is that identity, so delegating to it keeps the inline wrapper's answer exactly, nil included.
    private string EqualityOverrides => UsesHolder ?
        $"""

                public override bool Equals(object? obj) => obj is {ObjectName} other && {Value}.Equals(other.{Value});

                public override int GetHashCode() => {Value}.GetHashCode();

        """ : StructEquality ?
        $"""

                public bool Equals({ObjectName} other) => m_value.Equals(other.m_value);

                public override bool Equals(object? obj) => obj is {ObjectName} other && Equals(other);

                public override int GetHashCode() => m_value.GetHashCode();

        """ : TypeClass == UnsafePointerTypeClass ?
        $"""

                public override bool Equals(object? obj) => obj is {ObjectName} other && m_value == other.m_value;

                public override int GetHashCode() => m_value is null ? 0 : m_value.GetHashCode();

        """ : "";

    // AssignFrom (ValueCloneImplementation) writes the value in place, so a wrapper that has it never holds a readonly one:
    // a type over another package's struct with an array and no exported field, circl's kyber768.PublicKey, was CS0192.
    private string ReadOnly => ReadOnlyValue && !EmitsValueClone ? "readonly " : "";

    // Only the lazily-allocated Array backing needs a nullable slot (null == "not yet materialized").
    // Other mutable cases (a struct-forwarding named type) keep a non-nullable value slot — decoupled
    // from ReadOnlyValue so struct forwarding can be mutable yet non-nullable.
    private string Nullable => UsesHolder ? "?" : "";

    // The Array kind's slot holds its `array<E>` inside a StrongBox, so the lazy backing can be
    // published with an interlocked CAS — see ValueProperty for why one machine word is the
    // requirement, why the holder (not the bare `E[]`) is what preserves the value, and why the holder
    // is TYPED rather than a plain `object`.
    private string ValueFieldType => UsesHolder ? $"global::System.Runtime.CompilerServices.StrongBox<{TypeName}>" : TypeName;

    // The Array kind's constructor wraps its incoming value in the publish holder; every other kind
    // stores it directly.
    private string ValueConstructorArgument => UsesHolder ? $"new {ValueFieldType}(value)" : "value";

    // Forwarding properties for a defined-type-over-struct, exposing the underlying struct's fields on
    // the wrapper. `m_value` is mutable (ReadOnlyValue=false) so a write through a ж<T>.Value ref —
    // `box.Value.fn = x`, where `box.Value` is `ref winlibcall` — reaches the real storage and persists.
    // A blank `_` field is unaddressable/unselectable in Go and would collide.
    //
    // REF-RETURNING, not get/set: in Go the selection IS the underlying field, so it is a variable —
    // addressable, and usable as the receiver of a method whose receiver the converter emits `this ref`
    // (every value-receiver method). A get/set property yields a VALUE, so `x.sa.len()` and
    // `x.sa.get(i)` — index/suffixarray's `type index Index`, whose `sa` is an `ints` with `len`/`get`
    // methods — were CS0206 ("a non ref-returning property may not be used as a ref value"). The ref
    // property keeps every use the setter form supported (`w.fn = v` assigns through the ref) and adds
    // the variable-requiring ones, so it is a strict superset.
    //
    // [UnscopedRef] is what makes it legal at all: a struct member returning a ref to instance state is
    // CS8170 by default, because the receiver could be a temporary. The attribute states the ref's
    // lifetime is the RECEIVER's, which is exactly the guarantee Go gives — the selection aliases the
    // wrapper's own storage — and it moves the burden to the call site, where C#'s ref-safety rules
    // then reject precisely the cases Go also rejects (taking the address of a non-variable).
    private string ForwardedMembers
    {
        get
        {
            if (ForwardedStructMembers is null || ForwardedStructMembers.Count == 0)
                return "";

            // A forwarded accessor is public only when BOTH the wrapper itself is public AND the
            // forwarded member's own type is — the narrowest-wins rule ReceiverMethodTemplate.
            // TargetScope already applies to a receiver mismatch. Without it, a deliberately PUBLIC
            // bridge wrapping an unexported production type (runtime's white-box `MSpan`, `type MSpan
            // = mspan` in export_test.go, exposed so external tests can name it) forwarded `mspan`'s
            // still-internal field types — `gcBits`, `mutex`, `special`, `addrRange` — through
            // unconditionally `public` accessors: the wrapper's OWN publicization says nothing about
            // its FIELDS' accessibility, which stays whatever production emitted per field (W3a).
            string MemberScope((string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic) member) =>
                Scope == "public" && member.isPublic ? "public" : "internal";

            // A Go method of this type shadows a PROMOTED field of the same name (depth 0 against depth 1 or more), so the
            // wrapper must not carry that field: it would be a member Go says the type does not have, visible to
            // reflection, a ref read, or a method value converted as a property read. (A converted CALL still binds the
            // method: C# drops a non-invocable property when the member is invoked.) Go forbids a method and a direct
            // field of one name, so only a promoted accessor -- the foreign route's metadata carries those -- can match
            // here; PromotedForwards applies the same rule on the same-package route. A field named like the TYPE is a
            // different case: Go reads it (`t.Tag` on `type Tag S`), so it is forwarded under the converter's marked
            // spelling (ForwardName), on both routes and for a direct field too.
            IEnumerable<string> props = ForwardedStructMembers
                .Select(member => (member, name: ForwardName(GetSimpleName(member.memberName))))
                .Where(forward => forward.name is not null)
                .Select(forward => $"\r\n        [global::System.Diagnostics.CodeAnalysis.UnscopedRef] {MemberScope(forward.member)} ref {forward.member.typeName} {DeclaredName(forward.member.memberName, forward.name!)} => {ForwardTarget("m_value", forward.member)};");

            // The field-box accessors (`Ꮡfield`) that a plain struct's partial generates (used by the
            // converter's `receiver.of(Type.Ꮡfield)` field-address form — `&p.x` on a *pinnerBits, where
            // `type pinnerBits gcBits`) must exist on the WRAPPER type too, since the accessor names the
            // wrapper (`pinnerBits.Ꮡx`, CS0117 otherwise). Forward them as true refs THROUGH `m_value`
            // into the underlying struct's field — `ref instance.m_value.x` is a genuine ref chain into
            // the wrapper's own storage (no copy, so writes through the resulting box persist; `m_value`
            // is mutable whenever members are forwarded). Property members cannot be ref'd and get no
            // accessor (matching the plain-struct template, which only emits them for fields).
            // An EMBED is a field too (`&d.T`), so it takes an accessor as well; a by-value property does not.
            HashSet<string> referenceNames = new(StringComparer.Ordinal);

            IEnumerable<string> fieldRefs = ForwardedStructMembers
                .Where(HasFieldReference)
                .Where(member => referenceNames.Add($"{AddressPrefix}{ReferenceSuffix(member.memberName)}"))
                .Select(member => $"\r\n        {MemberScope(member)} static ref {member.typeName} {AddressPrefix}{ReferenceSuffix(member.memberName)}(ref {ObjectName} instance) => {ForwardTarget("instance.m_value", member)};")
                .ToList();

            return $"\r\n\r\n        // Forwarded fields of the underlying '{TypeName}'{string.Concat(props)}{string.Concat(fieldRefs)}{PromotedForwards(referenceNames)}";
        }
    }

    // The underlying struct's PROMOTED fields, forwarded through `m_value` to the underlying's own generated members, so
    // the promotion rules (depth, ambiguity, own-field shadowing, a path through a pointer embed) are decided once, by
    // the template that generates them. A name this wrapper declares a Go method with is skipped: the method is at
    // depth 0 and shadows the promoted field in Go, and a C# instance property would bind ahead of the extension method
    // the converter emits for it. A reference keeps the underlying's shape — a ref into this wrapper's own storage, or a
    // box rooted in the pointed-to allocation for a path through a pointer embed (StructTypeTemplate explains why).
    //
    // A method does not pass to a type defined over this one (`type md MD`, MD with a method Kind over a promoted field
    // Kind: `md.Kind` is the field). So a hidden field keeps its reference, a static the converter never names for this
    // type, and the next type's accessor and reference go through it, where `m_value.Kind` is the method (CS1657).
    private string PromotedForwards(HashSet<string> referenceNames)
    {
        StringBuilder result = new();

        string ForwardScope(string scope) => Scope == "public" && scope == "public" ? "public" : "internal";

        foreach ((string typeName, string accessorName, string scope) in PromotedFieldAccessors)
        {
            if (ForwardName(GetSimpleName(accessorName)) is not { } name)
                continue;

            string target = $"m_value.{accessorName}";

            if (WrappedGoMethodNames.Contains(GetSimpleName(accessorName).TrimStart('@')))
            {
                string referenceName = $"{AddressPrefix}{GetUnsanitizedIdentifier(accessorName)}";
                target = $"{TypeName}.{referenceName}(ref m_value){(PromotedFieldReferences.Any(reference => reference.referenceName == referenceName && reference.returnsBox) ? ".Value" : "")}";
            }

            result.Append($"\r\n        [global::System.Diagnostics.CodeAnalysis.UnscopedRef] {ForwardScope(scope)} ref {typeName} {DeclaredName(accessorName, name)} => ref {target};");
        }

        foreach ((string typeName, string referenceName, string scope, bool returnsBox) in PromotedFieldReferences)
        {
            string fieldName = referenceName.Substring(AddressPrefix.Length);

            if ((ForwardName(fieldName) ?? (DeclaredGoMethodNames.Contains(fieldName) ? fieldName : null)) is not { } name)
                continue;

            string declared = $"{AddressPrefix}{name}";

            if (!referenceNames.Add(declared))
                continue;

            result.Append(returnsBox
                ? $"\r\n        {ForwardScope(scope)} static {PointerPrefix}<{typeName}> {declared}(ref {ObjectName} instance) => {TypeName}.{referenceName}(ref instance.m_value);"
                : $"\r\n        {ForwardScope(scope)} static ref {typeName} {declared}(ref {ObjectName} instance) => ref {TypeName}.{referenceName}(ref instance.m_value);");
        }

        return result.Length == 0 ? "" : $"\r\n\r\n        // Promoted fields of the underlying '{TypeName}'{result}";
    }

    // The nil-constructed value of a defined-type-over-STRUCT wrapper must construct the wrapped
    // struct through its own NilType constructor: the wrapped struct may carry promoted-embed
    // boxes (readonly `ж<T>` fields only its constructors allocate), so a `default!` m_value
    // would NRE on the first forwarded promoted-member access. Every other inherited kind
    // (slice/map/array/numeric/…) keeps the plain default — its zero value is already correct.
    private string NilValueExpression => !ConstructsUnderlying ?
        "default!" : $"new {TypeName}(nil)";

    // The wrapped struct is constructed when the wrapper forwards a field of it, and when it holds an array by value
    // (EmitsValueClone) although none of its fields is visible here: circl's kyber768.PublicKey is a type over another
    // package's struct of unexported arrays, and its seed had no storage.
    private bool ConstructsUnderlying => ForwardedStructMembers is { Count: > 0 } || EmitsValueClone;

    // A defined type over a STRUCT (`type TimeHistogram timeHistogram`) is zero-constructed with `new T()`,
    // and without a parameterless constructor of its own that is C#'s default: m_value stays
    // default(underlying), whose field initializers never ran, so a fixed-size array field keeps no
    // backing and indexes as length 0 where Go's zero value holds a zeroed array. Constructing the
    // underlying struct through its own parameterless constructor runs those initializers. Every other
    // inherited kind emits nothing here: its default is already its zero value.
    private string ParameterlessConstructor => !ConstructsUnderlying ?
        "" : $"\r\n\r\n        public {ConstructorName}() => m_value = new {TypeName}();{ZeroConstructionHook}";

    // golib's construction hook (IGoZeroConstructed; trim stage 3b), on exactly the struct wrappers that have the
    // constructor above: their zero is the underlying struct's constructed zero, which golib built through Activator
    // before. Whether that differs from `default` is the underlying's own question (StructTypeTemplate's
    // NeedsZeroConstruction), so the wrapper does not repeat it; GolibTests' GoZeroConstructionGuardTests holds the hook
    // to what construction builds.
    private bool ZeroConstructed => ObjectKind == "struct" && ConstructsUnderlying;

    private string ZeroConstructionHook => ZeroConstructed ?
        $"\r\n\r\n        object global::go.IGoZeroConstructed.GoZeroNew() => new {ObjectName}();" : "";

    private string ZeroConstructionInterface => !ZeroConstructed ? "" :
        string.IsNullOrEmpty(ImplementedInterface) && !EmitsValueClone ? " : global::go.IGoZeroConstructed" : ", global::go.IGoZeroConstructed";

    // reflect's operations for this named type (golib's IGoTypeOpsSource; trim stage 3c-2b), on EVERY struct wrapper (a
    // named slice, map, array, channel, numeric or struct type): exactly GoTypeOps<itself>, since a decoder reflect.News a
    // map value of such a type that no source points to (StructTypeTemplate.TypeOpsSourceMembers). A defined POINTER type
    // carries it too: it is a struct over its box (option A, 2026-12-16), a value type, so with no source of its own
    // golib's fallback would MakeGenericType over it, which Native AOT cannot load. The face names GoTypeOps<itself> and no
    // level over it: GoTypeOps<T> reaches ж<T> only as a reference type, so the expansion stops there.
    private bool TypeOpsSource => ObjectKind == "struct";

    private string TypeOpsSourceInterface => !TypeOpsSource ? "" :
        string.IsNullOrEmpty(ImplementedInterface) && !EmitsValueClone && !ZeroConstructed ? " : global::go.IGoTypeOpsSource" : ", global::go.IGoTypeOpsSource";

    // Whether a forwarded member has a field-box accessor (`Ꮡfield`): a field that is not blank, or an embed. A by-value
    // property has none. The accessors and reflect's table below ask this one question, so no arm names a missing accessor.
    private bool HasFieldReference((string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic) member) =>
        GetSimpleName(member.memberName) != "_" && (!member.isProperty || EmbedMembers.Contains(member.memberName));

    // reflect's field-box table (golib's IGoFieldBoxSource; trim stage 3d, family E) on a defined type over a STRUCT, keyed
    // by the GO field names it forwards: each answers box.of(W.Ꮡfield), the forwarded accessor above (StructTypeTemplate
    // carries the same table for a plain struct). The wrappers that forward fields are all among the ZeroConstructed ones, so the
    // interface follows IGoZeroConstructed in the base list. An EMBED is a property here and still a Go field with an accessor
    // of its own, so it is keyed like the others: without its arm, reflect's pointer to it needs IL (J445: json over
    // `type Alias Event`, Event embedding a struct).
    private IEnumerable<string> FieldBoxNames => ForwardedStructMembers is null ? [] : ForwardedStructMembers
        .Where(HasFieldReference)
        .Select(member => GetUnsanitizedIdentifier(member.memberName));

    private bool FieldBoxTable => ZeroConstructed && FieldBoxNames.Any();

    private string FieldBoxInterface => !FieldBoxTable ? "" : ", global::go.IGoFieldBoxSource";

    private string FieldBoxTableMembers
    {
        get
        {
            if (!FieldBoxTable)
                return "";

            StringBuilder arms = new();
            HashSet<string> keys = new(StringComparer.Ordinal);

            foreach (string csName in FieldBoxNames)
            {
                string goName = GoNameMembers.TryGetValue(csName, out string? stamped) ? stamped :
                    csName.StartsWith(ShadowVarMarker, StringComparison.Ordinal) ? csName.Substring(ShadowVarMarker.Length) : csName;

                // A field named like this type keys on its Go name and boxes through its marked reference (ReferenceSuffix).
                if (keys.Add(goName))
                    arms.Append($"\r\n            {Microsoft.CodeAnalysis.CSharp.SymbolDisplay.FormatLiteral(goName, true)} => ((global::go.{PointerPrefix}<{ObjectName}>)parentBox).of({AddressPrefix}{OwnNameSpelling(csName) ?? csName}),");
            }

            return $"\r\n\r\n        object? global::go.IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch\r\n        {{{arms}\r\n            _ => null\r\n        }};";
        }
    }

    private string TypeOpsSourceMembers => !TypeOpsSource ? "" :
        $"\r\n\r\n        global::go.IGoTypeOps global::go.IGoTypeOpsSource.TypeOps => global::go.GoTypeOps<{ObjectName}>.Instance;";

    // A C# constructor name must not carry the type's generic parameters (e.g. the constructor for
    // a generic named array type `vec<T>` is `vec(...)`, not `vec<T>(...)`). Non-generic types have
    // no '<' so ConstructorName equals ObjectName — emitting byte-identical output.
    private string ConstructorName
    {
        get
        {
            int angle = ObjectName.IndexOf('<');
            return angle < 0 ? ObjectName : ObjectName.Substring(0, angle);
        }
    }

    // Go's == through an interface (golib builtin.AreEqual): a second partial part implements golib's IGoEquatable
    // EXPLICITLY, through this type's own == (EqualityExpression; IEEE for a float underlying, where its Equals is
    // NaN-equal), so the comparison runs in compiled code and no member is added.
    private string GoEquatablePart =>
        $"\r\n\r\n    partial {ObjectKind} {ObjectName} : global::go.IGoEquatable{(StructEquality ? $", global::System.IEquatable<{ObjectName}>" : "")}\r\n    {{\r\n        bool global::go.IGoEquatable.GoEquals(object? other) => other is {ObjectName} value && this == value;\r\n    }}";

    // A named pointer's deref alias, an extension method of the package class (PointerTypeTemplate.DerefAlias).
    private string PointerDerefAlias => TypeClass == "Pointer" ? PointerTypeTemplate.DerefAlias(MemberScope, ObjectName, TargetTypeName, ConstraintClauses) : "";

    public override string TemplateBody =>
        $$"""
            {{GoTypeAttributePrefix}}[{{GeneratedCodeAttribute}}, {{NonUserCodeAttribute}}]
            {{Scope}} partial {{ObjectKind}} {{ObjectName}}{{ImplementedInterface}}{{ValueCloneInterface}}{{ZeroConstructionInterface}}{{FieldBoxInterface}}{{TypeOpsSourceInterface}}
            {
                // Value of the {{ObjectKind}} '{{ObjectName}}'
                {{ValueFieldDeclaration}}
                {{InterfaceImplementation}}{{ForwardedMembers}}{{ValueCloneImplementation}}

                {{MemberScope}} {{ConstructorName}}({{TypeName}} value) => m_value = {{ValueConstructorArgument}};

                public {{ConstructorName}}(NilType _) => m_value = {{NilValueExpression}};{{ParameterlessConstructor}}{{TypeOpsSourceMembers}}{{FieldBoxTableMembers}}

        {{ValueProperty}}
                public override string ToString() => global::go.GoMethodText.Of(this) ?? {{ToStringImplementation}};
        {{EqualityOverrides}}
                public static bool operator ==({{ObjectName}} left, {{ObjectName}} right) => {{EqualityExpression}};
        
                public static bool operator !=({{ObjectName}} left, {{ObjectName}} right) => !(left == right);
        
        {{UnderlyingConversionOperators}}{{ArrayConversionOperators}}{{NamedBaseConversionOperators}}
                    {{UintptrBridgeOperators}}{{UntypedIntBridgeOperator}}{{UntypedFloatBridgeOperator}}{{BasicNumericConversionOperators}}{{ComplexBridgeOperators}}{{StringSurfaceMembers}}{{BoolWrapperMembers}}
                // Handle comparisons between 'nil' and {{ObjectKind}} '{{ObjectName}}'
                public static bool operator ==({{ObjectName}} value, NilType nil) => {{NilComparisonExpression}};
        
                public static bool operator !=({{ObjectName}} value, NilType nil) => !(value == nil);
        
                public static bool operator ==(NilType nil, {{ObjectName}} value) => value == nil;
        
                public static bool operator !=(NilType nil, {{ObjectName}} value) => value != nil;
        
                public static implicit operator {{ObjectName}}(NilType nil) => {{NilConversionExpression}};
            }{{GoEquatablePart}}{{PointerDerefAlias}}
        """;
}
