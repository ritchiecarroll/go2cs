// PointerTypeTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates.InheritedType;

internal static class PointerTypeTemplate
{
    // The members this wrapper declares for its own use under an ASCII name (R7; see ISliceTypeTemplate.ClaimableMembers).
    // Go declares no method on a named pointer type (an invalid receiver), so only the type's own NAME claims one (CS0542).
    // GenTests' NamedChanMapNumericClaimedMemberTests.
    internal static readonly string[] ClaimableMembers = ["IsNilPointer", "IsNull", "NilInstance", "ValueSlot", "at", "of"];

    // The box's deref alias (PointerExtensions.DerefOrNull) for a NAMED pointer, as an extension method of the package
    // class beside the wrapper: a ref to the pointee, or a null ref for a nil pointer, which faults where Go's
    // dereference panics. A *T parameter the converter lowers to `ref T` takes `ref p.DerefOrNull()` at the call
    // site, and a named pointer argument is this wrapper rather than the box, whose extension is not found through
    // the wrapper's conversion operator (TS row C18). Go's `f(p)` with a nil p enters f and panics at its first
    // dereference, after any side effect f performs first: a nil wrapper holds a null box, and the box's own
    // DerefOrNull answers a null box with a null ref, which faults only where it is read.
    //
    // The alias of a GENERIC pointer type (`type ref[T any] *T`, `partial struct ref<T>`) is generic over the type's
    // own parameters, under the constraint clauses the declaration gives them, which `this ref<T>` has to meet.
    public static string DerefAlias(string scope, string className, string targetTypeName, string constraintClauses)
    {
        int angle = className.IndexOf('<');
        string typeParameters = angle < 0 ? "" : className[angle..];
        string constraints = constraintClauses.Length == 0 ? "" : $" {constraintClauses}";

        return $$"""


            [{{GeneratedCodeAttribute}}, {{HiddenAttribute}}, global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
            {{scope}} static ref {{targetTypeName}} DerefOrNull{{typeParameters}}(this {{className}} ʗp){{constraints}} => ref (({{PointerPrefix}}<{{targetTypeName}}>)ʗp).DerefOrNull();
        """;
    }

    // A member the wrapper's own type NAME claims (CS0542) is spelled through Common.PointerWrapperMember, and the
    // interface members among them (IPointer<T>.Value / IsNull, INilPointer.IsNilPointer) are then implemented explicitly.
    public static string Generate(string className, string targetTypeName) =>
        Body(className, targetTypeName, member => PointerWrapperMember(className, member));

    // The wrapper is a STRUCT over one box (option A, COORD 2026-12-15), so default(PT) -- a zero field, an array element,
    // a `var` -- is Go's nil pointer, with a null box. Every member that reads the box reads `m_value ?? ж<T>.NilBox`,
    // which for a nil PT is the element type's canonical nil box, so a nil PT answers exactly as a nil *T does: a
    // dereference panics with Go's message, its address and order token are 0, and nothing is pinnable.
    private static string Body(string className, string targetTypeName, System.Func<string, string> name)
    {
        string box = $"(m_value ?? {PointerPrefix}<{targetTypeName}>.NilBox)";

        return $$"""

                // Equality is the pointers' (the box's == answers a null box and the nil box alike), with no boxing:
                // `p == q` is the operator below, and IEquatable keeps a map<PT, V> key off object.Equals.
                public bool Equals({{className}} other) => m_value == other.m_value;

                public override bool Equals(object? obj) => obj is {{className}} other && m_value == other.m_value;

                public override int GetHashCode() => m_value?.GetHashCode() ?? 0;

                public ref {{targetTypeName}} {{name("Value")}} => ref {{box}}.Value;{{(name("Value") == "Value" ? "" : $"\r\n\r\n        ref {targetTypeName} IPointer<{targetTypeName}>.Value => ref {box}.Value;")}}

                // The box's nil-check-free slot. The converter reads a dereference whose RESULT is
                // itself reference-like (a map, slice, pointer...) through `ValueSlot` rather than
                // `Value`, since Go's `*pp` may legally yield nil (convStarExpr). A NAMED pointer type
                // is this wrapper rather than the box, so it forwards the same slot: without it
                // `len(*p)` with `type P *M` was CS1061 at every such dereference.
                public ref {{targetTypeName}} {{name("ValueSlot")}} => ref m_value.ValueSlot;

                public bool {{name("IsNull")}} => m_value is null || m_value.IsNull;{{(name("IsNull") == "IsNull" ? "" : "\r\n\r\n        bool IPointer<" + targetTypeName + ">.IsNull => m_value is null || m_value.IsNull;")}}

                // STRUCTURAL nil — pointer identity and the reflection bridge's nil probes; the
                // value-peeking IsNull above remains the dereference guard. See ж<T>.IsNilPointer.
                public bool {{name("IsNilPointer")}} => m_value is null || m_value.IsNilPointer;{{(name("IsNilPointer") == "IsNilPointer" ? "" : "\r\n\r\n        bool INilPointer.IsNilPointer => m_value is null || m_value.IsNilPointer;")}}

                // The pointer's identity, FORWARDED to the box: INilPointer's defaults answer `this`, and a boxed struct
                // is a new `this` every time it is boxed. A finalizer keys on the referent (the pointee, as Go's does),
                // and an address, an order token and a pin are the pointee's. GenTests' PointerWrapperForwardsTests
                // fails if INilPointer or IPointer gains a default member this list does not forward.
                nuint INilPointer.PointerOrderToken => {{box}}.PointerOrderToken;

                object INilPointer.ReferentObject => {{box}}.ReferentObject;

                nuint INilPointer.StableAddress() => ((INilPointer){{box}}).StableAddress();

                nuint INilPointer.Number() => ((INilPointer){{box}}).Number();

                object? INilPointer.PinnableStorage => {{box}}.PinnableStorage;

                bool INilPointer.IsPinnedAt(nuint address) => {{box}}.IsPinnedAt(address);

                bool INilPointer.IsOrderTokenAt(nuint number) => {{box}}.IsOrderTokenAt(number);

                object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer){{box}}).ReadReflectSlot();

                void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer){{box}}).WriteReflectSlot(value);

                // The typed nil for this named pointer type, kept as the spelling of `(PT)nil` (COORD 2026-12-16 Q2): a
                // struct's nil is its zero value, so every site that names it answers default(PT).
                internal static {{className}} {{name("NilInstance")}} => default;
                
                public {{PointerPrefix}}<TElem> {{name("of")}}<TElem>(FieldRefFunc<TElem> fieldRefFunc) => {{box}}.of(fieldRefFunc);
                
                public {{PointerPrefix}}<TElem> {{name("of")}}<TElem>(FieldRefFunc<{{targetTypeName}}, TElem> fieldRefFunc) => {{box}}.of(fieldRefFunc);
                
                public {{PointerPrefix}}<TElem> {{name("at")}}<TElem>(nint index) => {{box}}.at<TElem>(index);

                public {{PointerPrefix}}<TElem> {{name("at")}}<TElem>(int index) => {{box}}.at<TElem>(index);

                public {{PointerPrefix}}<TElem> {{name("at")}}<TElem>(ulong index) => {{box}}.at<TElem>(index);

                {{FieldElementAt(targetTypeName, name("at"), box)}}

                static {{targetTypeName}} IPointer<{{targetTypeName}}>.operator ~(IPointer<{{targetTypeName}}> value) => value.Value;

                // Its core pointer (golib ICorePointer), for a type parameter whose core type is *T: `(*T)(p)` is `p.Box`, the
                // box this wrapper holds (null for a nil wrapper, as the outbound conversion operator gives), and `P(q)` is
                // `P.FromBox(q)`, which wraps q.
                {{PointerPrefix}}<{{targetTypeName}}> ICorePointer<{{className}}, {{targetTypeName}}>.Box => m_value;{{(name("ValueSlot") == "ValueSlot" ? "" : $"\r\n\r\n        ref {targetTypeName} ICorePointer<{className}, {targetTypeName}>.ValueSlot => ref {box}.ValueSlot;")}}

                static {{className}} ICorePointer<{{className}}, {{targetTypeName}}>.FromBox({{PointerPrefix}}<{{targetTypeName}}> box) => new(box);

                // Both INBOUND conversions defer to the box's own operator as well, for the mirror reason:
                // an address converted into a pointer must ALIAS that address. Reading `*(T*)value` into
                // a fresh box is a COPY -- a write through the result never reaches the storage the
                // address named, an order token is dereferenced as if it were memory, and for a pointee
                // that holds references the `T*` is CS8500. The box's operator resolves a token to the
                // box it named and builds a native box over a real address, reading nothing.
                public static unsafe implicit operator {{className}}(uintptr value) => new {{className}}(({{PointerPrefix}}<{{targetTypeName}}>)value);

                // Both OUTBOUND conversions defer to the box's own operator rather than take
                // `&value.Value`: that is a DEREFERENCE, which a native box over a pointer-order
                // token refuses by design (Q44 §10.3 arm 2a) although the token IS its address, and
                // for managed storage it is an unpinned, unregistered `fixed` address. The box's
                // operator returns a native address unread, 0 for nil, and pins and registers the rest.
                // A nil wrapper holds a null box, which the box's operators answer as nil (0 and null).
                public static unsafe implicit operator uintptr({{className}} value) => (uintptr)value.m_value;
                
                public static unsafe implicit operator {{className}}(void* value) => new {{className}}(({{PointerPrefix}}<{{targetTypeName}}>)value);
                
                public static unsafe implicit operator void*({{className}} value) => (void*)value.m_value;
        """;
    }

    // The box's field-element address overloads (ж<T>.at(field, index)), forwarded: the converter spells `&q.a[1]` off
    // a pointer to a struct with an array or slice field `q.at(St.Ꮡa, 1)`, and a NAMED pointer is this wrapper rather
    // than the box, so without them that address was CS1501 (COORD 12-02; AddressOfFieldOffExplicitDeref).
    private static string FieldElementAt(string targetTypeName, string at, string box)
    {
        string[] fields =
        [
            $"FieldRefFunc<{targetTypeName}, global::go.array<TElem>>", "FieldRefFunc<global::go.array<TElem>>",
            $"FieldRefFunc<{targetTypeName}, global::go.slice<TElem>>", "FieldRefFunc<global::go.slice<TElem>>",
            $"FieldPtrFunc<{targetTypeName}, global::go.array<TElem>>", $"FieldPtrFunc<{targetTypeName}, global::go.slice<TElem>>"
        ];

        System.Collections.Generic.List<string> members = [];

        foreach (string index in new[] { "int", "ulong", "nint" })
        {
            foreach (string field in fields)
                members.Add($"public {PointerPrefix}<TElem> {at}<TElem>({field} field, {index} index) => {box}.at<TElem>(field, index);");
        }

        return string.Join("\r\n\r\n        ", members);
    }
}
