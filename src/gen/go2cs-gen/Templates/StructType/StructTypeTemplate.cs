// StructTypeTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using System.Text;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates.StructType;

internal class StructTypeTemplate : TemplateBase
{
    // Template Parameters
    public required GeneratorExecutionContext Context;
    public required string StructName;
    public required string FullyQualifiedStructType;
    public required List<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)> StructMembers;
    public required bool HasEqualityOperators;
    // True when a hand-owned partial declares the struct's own `Equals(T)` (and GetHashCode with it):
    // the generated memberwise pair is then omitted (see TypeGenerator.DeclaresOwnEquality).
    public bool HandWrittenEquality;
    // Non-null exactly when HasEqualityOperators is false: the members whose type cannot use ==
    // (see GetEqualityFallbackMembers). May be empty — a generic struct with no type-parameter-
    // dependent members compares every member with == despite failing the whole-struct gate.
    public HashSet<string>? EqualityFallbackMembers;
    // Members whose field initializer is a directional channel stamp (channel<T>.RecvOnly /
    // .SendOnly — see GetChanDirInitializerMembers). GenerateConstructor skips the field-wise
    // assignment for these when the argument is nil, so the field initializer that already ran
    // stands, exactly as the fixed-array member case preserves its own `= new(N)` initializer.
    public HashSet<string> ChanDirInitializerMembers = [];
    // The Go ZERO-SIZE fields the converter laid out READONLY at Go's offsets (the zero-size-field layout
    // arc; see GetReadOnlyExplicitLayoutMembers). Their `Ꮡ<field>` answers golib's shared per-type slot
    // (GoZeroSizeSlot<T>), since a writable ref to a readonly field is CS8160 and a zero-size write stores
    // nothing (A17, COORD ruling 2026-09-28).
    public HashSet<string> ReadOnlyZeroSizeMembers = [];
    public string[] ValueCloneFields = [];

    // The ValueCloneFields whose type is a type parameter of a generic struct (TypeGenerator.GetTypeParameterFields).
    public HashSet<string> TypeParameterValueCloneFields = [];
    // The Go methods declared on this struct (TypeGenerator.GoMethodNames): a Go method named AssignFrom would be shadowed
    // by the generated instance member, so the member is ΔAssignFrom then (the converter's structAssignMethod agrees).
    public ICollection<string> GoMethodNames = [];
    // The [GoAlignmentCarrier] fields (see GetAlignmentCarrierMembers): readonly stand-ins for Go [0]T fields that share
    // bytes with the field Go places at the same offset, so equality and hashing skip them
    // (docs/phase4/DESIGN-array-value-storage.md, 7.6.2).
    public HashSet<string> AlignmentCarrierMembers = [];

    // The fields carrying a [GoName] stamp, by unescaped C# name: the Go name, which starts with the Δ rename marker or
    // is all underscores without being blank (StructDeclarationSyntaxExtensions.GetGoNameMembers).
    public Dictionary<string, string> GoNameMembers = new(StringComparer.Ordinal);

    // A member's scope by its Go name: the [GoName] stamp where the field carries one (Δt and Δfoo are exported in Go),
    // else the export rule over the emitted name.
    private string MemberScope(string memberName) =>
        GetStampedScope(GoNameMembers.TryGetValue(memberName.TrimStart('@'), out string? goName) ? goName : null, GetSimpleName(memberName));
    // The instance fields of a [GoInlineLayout] struct, in declaration order; null for every other struct. Non-null
    // emits the IGoManagedLayout part golib's inline-layout gate reads (7.6.3).
    public List<(string spelling, string name)>? InlineLayoutFields;

    // The embeds this struct's converter declaration carries as FIELDS (`/*embed*/ public T T;`), in Go order: the
    // field is the embed's storage and its accessor, so the generator declares neither and stores through it.
    private HashSet<string>? m_declaredEmbedFields;

    private HashSet<string> DeclaredEmbedFields => m_declaredEmbedFields ??=
        Context.GetStructDeclaration(FullyQualifiedStructType) is (StructDeclarationSyntax declaration, _)
            ? new HashSet<string>(declaration.Members.OfType<FieldDeclarationSyntax>()
                .Where(MemberMarkers.HasEmbed)
                .SelectMany(declared => declared.Declaration.Variables.Select(variable => variable.Identifier.Text)), StringComparer.Ordinal)
            : new HashSet<string>(StringComparer.Ordinal);

    // The l-value of an embed's storage: the declared field itself, or the legacy generator-declared backing field.
    // A keyword-named embed composes the backing name from the UNESCAPED member name ('@' only leads an identifier).
    private string EmbedStorage(string memberName) =>
        DeclaredEmbedFields.Contains(memberName) ? $"this.{memberName}" : $"{CapturedVarMarker}{GetUnsanitizedIdentifier(memberName)}";

    // The readonly zero-size members of a promoted (embedded) struct type, cached per type: from its
    // declaration when it is in this compilation, else from metadata, where a readonly INSTANCE field of a
    // converted struct can only be one of the arc's (a declared embed field is readonly only when the arc made it so).
    private readonly Dictionary<string, HashSet<string>> m_embedReadOnlyZeroSize = new(StringComparer.Ordinal);

    private bool IsReadOnlyZeroSizeMemberOf(string structTypeName, string memberName)
    {
        if (!m_embedReadOnlyZeroSize.TryGetValue(structTypeName, out HashSet<string>? members))
        {
            (StructDeclarationSyntax? declaration, _) = Context.GetStructDeclaration(structTypeName);
            members = declaration is not null ? declaration.GetReadOnlyExplicitLayoutMembers() : ReadOnlyInstanceFieldsFromMetadata(structTypeName);
            m_embedReadOnlyZeroSize[structTypeName] = members;
        }

        return members.Contains(memberName);
    }

    private HashSet<string> ReadOnlyInstanceFieldsFromMetadata(string structTypeName)
    {
        HashSet<string> members = new(StringComparer.Ordinal);

        // The same source-form -> CLR metadata name normalization as getMetadataStructFields.
        string metadataName = GeneratorExecutionContextExtensions.GetUnderlyingTypeName(structTypeName).Replace("global::", "").Replace("@", "");

        if (!metadataName.StartsWith("go.", StringComparison.Ordinal))
            metadataName = $"go.{metadataName}";

        int lastDot = metadataName.LastIndexOf('.');

        if (lastDot < 0)
            return members;

        INamedTypeSymbol? typeSymbol = Context.Compilation.GetTypeByMetadataName($"{metadataName[..lastDot]}+{metadataName[(lastDot + 1)..]}");

        if (typeSymbol is null)
            return members;

        foreach (IFieldSymbol field in typeSymbol.GetMembers().OfType<IFieldSymbol>())
        {
            if (field.IsReadOnly && !field.IsStatic)
                members.Add(field.Name);
        }

        return members;
    }

    // The ref target a readonly zero-size member's accessor answers (see ReadOnlyZeroSizeMembers).
    internal static string ZeroSizeSlotRef(string typeName) => $"ref global::go.GoZeroSizeSlot<{typeName}>.Ref";

    private string? m_nonGenericStructName;
    public string NonGenericStructName => m_nonGenericStructName ??= GetSimpleName(StructName, true);

    // Go's == through an interface (golib builtin.AreEqual): a second partial part implements golib's IGoEquatable
    // EXPLICITLY, through this struct's own ==, so the comparison runs in compiled code and no member is added.
    // IEquatable<T> beside IGoEquatable lets EqualityComparer<T>.Default (a Dictionary key, a map<K,V>
    // keyed by this struct) call Equals(T) directly instead of boxing the probe key into Equals(object).
    // A hand-owned partial's own equality may not have that signature, so it gets IGoEquatable alone.
    private string GoEquatablePart =>
        $"\r\n\r\n    partial struct {StructName} : global::go.IGoEquatable{(HandWrittenEquality ? "" : $", global::System.IEquatable<{StructName}>")}\r\n    {{\r\n        bool global::go.IGoEquatable.GoEquals(object? other) => other is {StructName} value && this == value;\r\n    }}";

    // golib's IGoManagedLayout for a [GoInlineLayout] struct: the struct measures its own fields' CLR offsets with
    // Unsafe.ByteOffset over a default instance, its CLR size and its CLR alignment, so the inline-layout gate compares them
    // with the Go layout without reflection (docs/phase4/DESIGN-array-value-storage.md, 7.6.3).
    private string ManagedLayoutPart => InlineLayoutFields is not { } fields ? "" :
        $"\r\n\r\n    partial struct {StructName} : global::go.golib.IGoManagedLayout\r\n    {{\r\n" +
        $"        global::go.golib.GoManagedLayout global::go.golib.IGoManagedLayout.ManagedLayout\r\n        {{\r\n            get\r\n            {{\r\n" +
        $"                {StructName} probe = default;\r\n\r\n" +
        $"                return new(\r\n                    [{string.Join(", ", fields.Select(member => $"\"{member.name}\""))}],\r\n" +
        $"                    [{string.Join(", ", fields.Select(member => $"global::go.golib.GoManagedLayout.OffsetOf(in probe, in probe.{member.spelling})"))}],\r\n" +
        $"                    global::System.Runtime.CompilerServices.Unsafe.SizeOf<{StructName}>(),\r\n" +
        $"                    global::go.golib.GoManagedLayout.AlignmentOf<{StructName}>());\r\n" +
        $"            }}\r\n        }}\r\n    }}";

    private List<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)>? m_publicStructMembers;
    private List<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)> PublicStructMembers =>
        m_publicStructMembers ??= StructMembers.Where(item =>
        {
            string simpleName = GetSimpleName(item.memberName);

            // Blank/underscore fields (e.g. an embedded unexported marker like `_ noCopy`)
            // are not exported and must not drive a public constructor — their type can be
            // less accessible than the struct, which makes a public ctor invalid (CS0051).
            // A field whose Go name starts with Δ carries it in a [GoName] stamp: Go exports `Δt`, while the name rule
            // reads the emitted Δ as the collision marker and would drop the field from the public constructor.
            string scope = GoNameMembers.TryGetValue(item.memberName.TrimStart('@'), out string? goName) ? GetGoScope(goName) : GetScope(simpleName);

            return !simpleName.StartsWith("_") && scope == "public";
        }).ToList();

    public override string TemplateBody =>
        $$"""
            {{GoTypeAttributePrefix}}[{{GeneratedCodeAttribute}}, {{NonUserCodeAttribute}}]
            {{Scope}} partial struct {{StructName}}{{ValueCloneBaseList}}
            {
                // Promoted Struct Fields
                {{PromotedStructDeclarations}}

                // Field References
                {{FieldReferences}}

                // Constructors
                {{Constructors}}
                {{ValueCloneImplementation}}{{GoZeroConstructionHook}}{{TypeOpsSourceMembers}}{{FieldBoxTableMembers}}
                // Handle comparisons between struct '{{NonGenericStructName}}' instances
                {{EqualsMember}}
                public override bool Equals(object? obj) => obj is {{StructName}} other && Equals(other);
                {{HashCodeMember}}
                public static bool operator ==({{StructName}} left, {{StructName}} right) => left.Equals(right);
                
                public static bool operator !=({{StructName}} left, {{StructName}} right) => !(left == right);
        
                // Handle comparisons between 'nil' and struct '{{NonGenericStructName}}'
                public static bool operator ==({{StructName}} value, NilType nil) => value.Equals(default({{StructName}}));

                public static bool operator !=({{StructName}} value, NilType nil) => !(value == nil);

                public static bool operator ==(NilType nil, {{StructName}} value) => value == nil;

                public static bool operator !=(NilType nil, {{StructName}} value) => value != nil;

                public static implicit operator {{StructName}}(NilType nil) => default({{StructName}});

                public override string ToString() => global::go.GoMethodText.Of(this) ?? string.Concat("{", string.Join(" ",
                [
                    {{(PrintedMembers.Count > 0 ? string.Join(",\r\n            ", PrintedMembers.Select(GetToStringImplementation)) : "\"\"")}}
                ]), "}");
            }{{GoEquatablePart}}{{ManagedLayoutPart}}
        """;

    // The memberwise `Equals(T)` and `GetHashCode`, omitted when a hand-owned partial declares the
    // struct's own equality (HandWrittenEquality). Each carries the blank line that follows it in the
    // template, so the generated form is byte-identical to the unconditional one it replaced.
    private string EqualsMember =>
        HandWrittenEquality
            ? $"// Equals({NonGenericStructName}) and GetHashCode are hand-written in a hand-owned partial\r\n{TypeElemIndent}"
            : $"public bool Equals({StructName} other) =>\r\n{TypeElemIndent}    {CompareFields};\r\n{TypeElemIndent}";

    private string HashCodeMember =>
        HandWrittenEquality
            ? string.Empty
            : $"\r\n{TypeElemIndent}public override int GetHashCode() => {HashCode};\r\n{TypeElemIndent}";

    // A struct whose `default` is NOT its Go zero value (see IsNeedy) registers its parameterless
    // constructor, which runs the field initializers and builds the embed fields, as golib's
    // GoZeroFactory<T>. Generic code reads that registration through builtin.GoZero<T>() wherever
    // Go produces a zero of a type parameter (`var z T`, a named result, a map miss, a closed-channel
    // receive, a failed comma-ok assertion), where `default` is wrong only for a needy T. The
    // TypeGenerator writes the registrations of a package's structs into ONE method that its module
    // initializer defers to golib's first constructed zero (EmitGoTypeRegistrations), where a module
    // initializer per struct compiled each one at startup. A GENERIC struct has no closed type to
    // register; the residual option B stated is closed by its construction hook instead
    // (GoZeroConstructionHook; GolibTests' GoZeroResidualTests). Null when nothing registers.
    public string? GoZeroFactoryType =>
        StructName.Contains('<') || !IsNeedy ? null : StructName;

    // The rule NeedsConstruction applies to a FIELD of this type, asked of this struct's own members:
    // a promoted embed (each is constructor-built), a fixed-size array field (`default` skips its
    // `= new(N)` initializer), or a value field whose own type needs construction.
    private bool IsNeedy => StructMembers.Any(member =>
        GetSimpleName(member.memberName) != "_" &&
        (member.isPromotedStruct ||
         !member.isReferenceType && (member.typeName.Contains("go.array<") || StructTypeNeedsConstruction(member.typeName))));

    // A Go struct carrying FIXED-SIZE ARRAY fields is not completely copied by a plain C# struct
    // assignment: `array<T>` (and the generated named-array wrapper) is a struct over a shared T[]
    // backing, so the copy's array writes reach back into the source — crypto/sha256's `Sum` copies
    // the digest (`d0 := *d`) precisely so it can finalize the copy while the caller keeps writing
    // the original, and the aliased state made every second Sum wrong. The CONVERTER decides which
    // fields need the deep copy (it alone has the Go type information) and names them in
    // [GoValueClone(…)]; this emits the matching Clone(), and every Go by-value copy site calls it.
    // An EMBEDDED member needs no listing for its own sake — it is an INLINE field (see
    // PromotedStructDeclarations), so the C# struct copy already copies it, exactly as Go does. It is
    // listed only when the embedded TYPE itself carries a fixed array, and then the ordinary
    // `copy.<member> = <member>.ΔClone()` line is correct: the assignment lands in the copy's own
    // inline storage, never in the source's.
    private string ValueCloneBaseList
    {
        get
        {
            List<string> bases = [];

            if (ValueCloneFields.Length > 0)
            {
                bases.Add("IGoValueClone");
                bases.Add($"global::go.golib.IGoValueAssign<{StructName}>");
            }

            if (NeedsZeroConstruction)
                bases.Add("global::go.IGoZeroConstructed");

            bases.Add("global::go.IGoTypeOpsSource");

            if (WantsFieldBoxTable)
                bases.Add("global::go.IGoFieldBoxSource");

            return bases.Count == 0 ? "" : $" : {string.Join(", ", bases)}";
        }
    }

    // reflect's operations for this struct (golib's IGoTypeOpsSource; trim stage 3c-2b): EVERY struct names exactly
    // GoTypeOps<itself>, so golib reaches a value type it knows only at run time (reflect.New, a canonical nil pointer)
    // without closing a generic method over it. A decoder builds structs no source ever points to: encoding/json and
    // encoding/gob reflect.New each map value and key, so a face limited to the structs whose pointer the compilation
    // spelled (the rule until 2026-12-09) left those to golib's fallback, which Native AOT cannot run for a value type
    // (exit 2; behavioral AotDecodeStructValues). Never a deeper level: GenTests' GoTypeOpsSourceTests fails on a member that
    // names anything but the struct itself. A pointer to it is a reference type, whose operations golib's fallback loads
    // under Native AOT; naming them here per struct grew the package consumer's full-trim executable ~50% (measured).
    private string TypeOpsSourceMembers =>
        $"\r\n{TypeElemIndent}global::go.IGoTypeOps global::go.IGoTypeOpsSource.TypeOps => global::go.GoTypeOps<{StructName}>.Instance;\r\n";

    // reflect's field-box table (golib's IGoFieldBoxSource; trim stage 3d, family E): an addressable Value.Field(i) builds
    // the field's alias box through this compiled switch -- the same view converted code builds for `&s.f`, box.of(S.Ꮡf) --
    // where golib emitted a DynamicMethod, which Native AOT cannot run. Keyed by the GO field name (golib's projection:
    // the converter's Δ collision marker stripped); a blank field, whose `_` repeats, by its C# name, through a generated
    // object-parameter accessor (blanks have no Ꮡ accessor: Go gives them no address, but reflect still reads them).
    // On EVERY struct with fields: a struct's pointer is often reached only through `&s` of an inferred variable, which is
    // how most reflect.ValueOf(&s) calls look, so no rule keyed on a spelled pointer could find them.
    private bool WantsFieldBoxTable => StructMembers.Count > 0;

    private string FieldBoxTableMembers
    {
        get
        {
            if (!WantsFieldBoxTable)
                return "";

            StringBuilder accessors = new();
            StringBuilder arms = new();
            HashSet<string> keys = new(StringComparer.Ordinal);

            foreach ((string typeName, string memberName, _, _, _) in StructMembers)
            {
                string csName = GetUnsanitizedIdentifier(memberName);

                if (IsBlankMember(memberName))
                {
                    if (!keys.Add(csName))
                        continue;

                    string blankAccessor = $"goref_{csName}";
                    string blankTarget = ReadOnlyZeroSizeMembers.Contains(memberName) ? ZeroSizeSlotRef(typeName) : $"ref {TwinFields.RefTo($"(({PointerPrefix}<{StructName}>)box).ValueSlot", memberName, OwnTwins)}";

                    accessors.Append($"\r\n{TypeElemIndent}private static ref {typeName} {blankAccessor}(object box) => {blankTarget};");
                    arms.Append($"\r\n{TypeElemIndent}    {SymbolDisplay.FormatLiteral(csName, true)} => (({PointerPrefix}<{StructName}>)parentBox).of({blankAccessor}),");
                    continue;
                }

                // A field whose Go name starts with Δ carries it in a [GoName] stamp (GoNameMembers), which golib's
                // projection reads first; any other Δ-led name lost the converter's rename marker.
                string goName = GoNameMembers.TryGetValue(csName, out string? stamped) ? stamped :
                    csName.StartsWith(ShadowVarMarker, StringComparison.Ordinal) ? csName.Substring(ShadowVarMarker.Length) : csName;

                if (!keys.Add(goName))
                    continue;

                arms.Append($"\r\n{TypeElemIndent}    {SymbolDisplay.FormatLiteral(goName, true)} => (({PointerPrefix}<{StructName}>)parentBox).of({AddressPrefix}{csName}),");
            }

            return $"{accessors}\r\n{TypeElemIndent}object? global::go.IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch\r\n{TypeElemIndent}{{{arms}\r\n{TypeElemIndent}    _ => null\r\n{TypeElemIndent}}};\r\n";
        }
    }

    // golib's construction hook (IGoZeroConstructed; trim stage 3b, docs/PLAN-golib-full-trim.md section 9.6): a struct
    // whose constructor builds what `default` skips names its own zero here, generic or not, so golib never asks a type
    // parameter for its constructor. A generic struct gains what the GoZero factory registration cannot give it (see
    // GoZeroFactoryType). The rule is what the constructor BUILDS: a needy member (IsNeedy), a blank `_` fixed array
    // (which IsNeedy, the factory's rule, leaves out as unobservable), and every instance field initializer, which the
    // constructor runs and `default` skips. Besides a fixed array's `= new(N)`, the converter writes two: a directional
    // channel's stamp (`= channel<T>.RecvOnly`) and a channel-of-channels field's direction chain
    // (`= channel<...>.Nil(ChanCargo.Of(...))`). Until 2026-11-29 the rule named the stamp and missed the chain, so
    // new(T) and `var z T` of a struct whose only constructed member is such a field lost its cargo
    // (ChanDirectionChain's zero rows; P3's review of new<T>). GolibTests' GoZeroConstructionGuardTests holds every
    // converted struct whose constructed value differs from `default` to carrying the hook.
    //
    // A member whose type names a type parameter (TypeArgMayNeedConstruction) is a fourth: whether its zero must be built is
    // the type argument's question, so such a struct carries the hook for every type argument and golib asks, once per
    // closed type, whether the zero it builds differs from `default` (builtin.ZeroFacts). The constructor that takes the
    // fields stores its arguments as they are: a literal that leaves such a field out names its zero (the converter's
    // omittedFieldZero.go), since a test there cost every literal of a generic struct a copy (GoTypeArgZero).
    private bool NeedsZeroConstruction => IsNeedy || HasBlankArrayMember || HasInstanceFieldInitializer || StructMembers.Any(member =>
        GetSimpleName(member.memberName) != "_" && !member.isPromotedStruct && TypeArgMayNeedConstruction(member.typeName, member.isReferenceType));

    private bool HasBlankArrayMember => StructMembers.Any(member =>
        GetSimpleName(member.memberName) == "_" && !member.isReferenceType && member.typeName.Contains("go.array<"));

    // Set by TypeGenerator from the declaration's syntax (StructDeclarationSyntaxExtensions.HasInstanceFieldInitializer).
    public bool HasInstanceFieldInitializer;

    private string GoZeroConstructionHook =>
        NeedsZeroConstruction
            ? $"\r\n{TypeElemIndent}object global::go.IGoZeroConstructed.GoZeroNew() => new {StructName}();\r\n"
            : string.Empty;

    private string ValueCloneImplementation
    {
        get
        {
            if (ValueCloneFields.Length == 0)
                return "";

            StringBuilder result = new();

            result.Append($"\r\n{TypeElemIndent}// Go by-value copy of struct '{NonGenericStructName}'");
            // EscapeCsTypeName: a struct named after a CONTEXTUAL keyword makes
            // `public record ΔClone()` parse as a positional record declaration.
            string declaredName = EscapeCsTypeName(StructName);

            result.Append($"\r\n{TypeElemIndent}public {declaredName} {ValueCloneMethod}()");
            result.Append($"\r\n{TypeElemIndent}{{");
            result.Append($"\r\n{TypeElemIndent}    {declaredName} copy = this;");

            // One member name serves EVERY clone-needing field type: a nested struct declares
            // ValueCloneMethod itself, and the array kinds (golib's array<T>, the named-array and
            // array-view wrappers) alias it to their own public Clone(). The converter's stamp is
            // the authority on WHICH fields need it.
            foreach (string fieldName in ValueCloneFields)
            {
                // A type-parameter field has no Clone() to call: golib copies it, cloning the type arguments that need it.
                if (TypeParameterValueCloneFields.Contains(fieldName))
                    result.Append($"\r\n{TypeElemIndent}    copy.{fieldName} = global::go.golib.GoValueAssign.Copy({fieldName});");
                else
                    result.Append($"\r\n{TypeElemIndent}    copy.{fieldName} = {fieldName}.{ValueCloneMethod}();");
            }

            result.Append($"\r\n{TypeElemIndent}    return copy;");
            result.Append($"\r\n{TypeElemIndent}}}");
            result.Append($"\r\n\r\n{TypeElemIndent}object global::System.ICloneable.Clone() => {ValueCloneMethod}();");
            result.Append("\r\n");
            result.Append(ValueAssignImplementation(declaredName));

            return result.ToString();
        }
    }

    // Go's whole assignment INTO an existing location of this struct (docs/phase4/DESIGN-array-reassign-in-place.md §8):
    // `s = t` copies t's fields into s's own storage, so a slice or a pointer taken from one of s's array fields beforehand
    // still names it. Every field is copied by value (`this = from`), then each clone-needing field gets its own storage
    // back and takes the source's elements in place (GoValueAssign.Into, a constrained call: nothing boxed). The source is
    // read whole first, so `s = s`, or a source that a field of this struct reaches, copies as Go does. The converter
    // emits `L.AssignFrom(R)`; a Go method named AssignFrom makes the member ΔAssignFrom.
    private string AssignFromMethod => GoMethodNames.Contains("AssignFrom") ? "ΔAssignFrom" : "AssignFrom";

    // Every field is written `this.<field>`, and the two locals carry the converter's temp marker (ᴛ, symbols.go), so no
    // Go field name can shadow or be shadowed by them: a cgo struct with a field named `from` made the unqualified form
    // write its own local (behavioral CgoPseudoPackageTypes, CS0411 at Into).
    private string ValueAssignImplementation(string declaredName)
    {
        StringBuilder result = new();

        result.Append($"\r\n{TypeElemIndent}// Go whole assignment into this struct's own storage");
        result.Append($"\r\n{TypeElemIndent}public void {AssignFromMethod}(in {declaredName} source)");
        result.Append($"\r\n{TypeElemIndent}{{");
        result.Append($"\r\n{TypeElemIndent}    {declaredName} fromᴛ = source;");
        result.Append($"\r\n{TypeElemIndent}    {declaredName} ownᴛ = this;");
        result.Append($"\r\n{TypeElemIndent}    this = fromᴛ;");

        foreach (string fieldName in ValueCloneFields)
        {
            result.Append($"\r\n{TypeElemIndent}    this.{fieldName} = ownᴛ.{fieldName};");

            // A layout twin is a value property: its storage is taken by reference through GoTwin's door (TwinFields).
            string ownRef = TwinFields.RefTo("this", fieldName, OwnTwins);

            if (TypeParameterValueCloneFields.Contains(fieldName))
                result.Append($"\r\n{TypeElemIndent}    global::go.golib.GoValueAssign.CopyInto(ref {ownRef}, fromᴛ.{fieldName});");
            else
                result.Append($"\r\n{TypeElemIndent}    global::go.golib.GoValueAssign.Into(ref {ownRef}, fromᴛ.{fieldName});");
        }

        result.Append($"\r\n{TypeElemIndent}}}");
        result.Append($"\r\n\r\n{TypeElemIndent}{declaredName} global::go.golib.IGoValueAssign<{StructName}>.AssignedFrom(in {declaredName} source)");
        result.Append($"\r\n{TypeElemIndent}{{");
        result.Append($"\r\n{TypeElemIndent}    {declaredName} target = this;");
        result.Append($"\r\n{TypeElemIndent}    target.{AssignFromMethod}(source);");
        result.Append($"\r\n{TypeElemIndent}    return target;");
        result.Append($"\r\n{TypeElemIndent}}}");
        result.Append("\r\n");

        return result.ToString();
    }

    // The promoted FIELD surface PromotedStructDeclarations emits, recorded AS it emits it, so a defined type over this
    // struct (`type D S`, InheritedTypeTemplate) forwards exactly that surface and never a second derivation of Go's
    // promotion rules: in Go `type D S` has S's promoted fields, so `d.n` and `&d.n` select what `s.n` and `&s.n` do.
    // Accessors are the ref properties (`n`); references are the `Ꮡn` statics, whose shape is a ref into this struct
    // (a value-embed path) or a box rooted in the pointed-to allocation (a path through a pointer embed).
    internal readonly List<(string typeName, string accessorName, string scope)> PromotedFieldAccessors = [];

    internal readonly List<(string typeName, string referenceName, string scope, bool returnsBox)> PromotedFieldReferences = [];

    // Fills the two lists above without generating the whole type, for a defined type over this struct.
    internal void CollectPromotedFieldSurface() => _ = PromotedStructDeclarations;

    private string PromotedStructDeclarations
    {
        get
        {
            PromotedFieldAccessors.Clear();
            PromotedFieldReferences.Clear();

            (string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)[] promotedStructs = StructMembers.Where(item => item.isPromotedStruct).ToArray();

            if (promotedStructs.Length == 0)
                return $"// -- {NonGenericStructName} has no promoted structs";

            StringBuilder result = new();

            // An embed is an INLINE FIELD, never a box. Go copies an embedded struct with the value
            // that carries it — it is a field like any other — so a heap ж<T> box gave the embed
            // REFERENCE semantics that a C# struct assignment then shared: `copy = value` handed both
            // sides one storage and every write through the copy reached the source. That is the
            // defect that made go/types judge a type parameter not identical to itself — subst's
            // `copy := *v` mutated the ORIGIN Var's field type in place, so the second instantiation
            // of a generic type substituted over an already-substituted underlying (see the
            // EmbeddedStructValueCopy behavioral test, and ConversionStrategies-Reference under
            // *An embedded struct is an INLINE field, so a value copy copies it*).
            //
            // The composed field name must use the unescaped member name — a C#-keyword embed
            // (`type base struct{…}`) arrives escaped `@base`, but `ʗ@base` is invalid ('@' only
            // leads an identifier). The standalone member ACCESS sites keep `@base`.
            // A converter-declared embed FIELD (`/*embed*/ public T T;`) is its own storage, declared in Go order by
            // the converter, so the CLR lays it where Go does; only the legacy `partial ref` form is backed here.
            foreach ((string typeName, string memberName, _, _, _) in promotedStructs)
            {
                if (DeclaredEmbedFields.Contains(memberName))
                    continue;

                if (result.Length > 0)
                    result.Append($"\r\n{TypeElemIndent}");

                result.Append($"private {typeName} {CapturedVarMarker}{GetUnsanitizedIdentifier(memberName)};");
            }

            result.Append($"\r\n\r\n{TypeElemIndent}// Promoted Struct Accessors");

            // [UnscopedRef] is what makes the ref accessor legal at all: a struct member returning a
            // ref to its own instance state is CS8170 by default, because the receiver could be a
            // temporary. The attribute states the ref's lifetime is the RECEIVER's — exactly the
            // guarantee Go gives, since the selection IS the enclosing value's storage — and moves the
            // burden to the call site, where C#'s ref-safety rules then reject precisely the cases Go
            // also rejects (taking the address of a non-variable). Same technique the
            // InheritedTypeTemplate uses to forward a defined-type-over-struct's fields.
            //
            // The accessor is a REF, not get/set, for the same reason it always was: in Go the
            // selection is a variable — addressable, and usable as the receiver of a value-receiver
            // method the converter emits `this ref`. A POINTER embed's slot holds a possibly-null
            // ж<T>; reading or ASSIGNING it never dereferences (internal/godebug's
            // `s.setting = lookup(…)` post-construction shape), and a genuine deref still panics
            // downstream on the held ж<T>'s own Value — the promoted field/method accessors descend
            // `<embed>.Value.<member>`.
            // The accessor's scope follows the MEMBER, not the type it is written over. The two are
            // the same string for an ordinary embed — which is why reading it off the type served
            // for so long — but they part company whenever the converter RENAMES the type: a
            // function-local `type MyInt int` is hoisted to `<Func>_MyInt`, whose leading case
            // belongs to the enclosing function, not to the field. The declaration this implements
            // now carries the Go FIELD name and its exportedness (visitStructType), so reading the
            // type could hand back the opposite modifier and C# rejects the pair outright (CS8799 —
            // encoding/json's TestAnonymousFields). Every sibling accessor below already scopes by
            // member name; this one was the outlier.
            foreach ((string typeName, string memberName, _, _, _) in promotedStructs)
            {
                // A declared embed field is already the accessor: `s.T` and `ref s.T` bind to it directly.
                if (DeclaredEmbedFields.Contains(memberName))
                    continue;

                string memberScope = MemberScope(memberName);
                result.Append($"\r\n{TypeElemIndent}[global::System.Diagnostics.CodeAnalysis.UnscopedRef] {memberScope} partial ref {typeName} {memberName} => ref {CapturedVarMarker}{GetUnsanitizedIdentifier(memberName)};");
            }

            result.Append($"\r\n\r\n{TypeElemIndent}// Promoted Struct Field Accessors");

            // Go's shadowing rule: an OWN (declared) field with the same name shadows the embedded
            // member, so promotion must skip it — reflect's makeFuncImpl declares `fn` while
            // embedding makeFuncCtxt, whose `fn` would otherwise emit a duplicate accessor
            // (CS0102) and a duplicate Ꮡfn reference (CS0111).
            // An own field that has the name of the enclosing TYPE or of its type parameter is declared Δ-led (CS0542,
            // CS0102), and shadows by its Go name.
            HashSet<string> declaredMemberNames = new(StructMembers.Select(m => GetSimpleName(m.memberName)));

            declaredMemberNames.UnionWith(ReservedMemberNames.Where(DeclaresRenamedField));

            // Go's depth-aware AMBIGUITY rule for promoted fields: see PromotesField.
            bool promotes(string memberName, string? goName, int depth) => PromotesField(PromotionKey(memberName, goName), depth);

            foreach ((string promotedStructType, string promotedMemberName, _, _, _) in promotedStructs)
            {
                // Rewrite the embed's type PARAMETERS to this instantiation's type ARGUMENTS on the
                // promoted member TYPE (a generic embed's field carries `Point`, out of scope here).
                Dictionary<string, string> typeArgMap = GetEmbedTypeArgumentMap(promotedStructType);

                foreach ((string typeName, string memberName, int depth, string? goName, _) in GetPromotedStructMembers(promotedStructType))
                {
                    // A blank `_` field (padding / embedded unexported marker) is never promoted or
                    // selectable in Go; emitting an accessor for it collides with the enclosing
                    // struct's own `_` field (CS0102).
                    if (GetSimpleName(memberName) == "_")
                        continue;

                    if (declaredMemberNames.Contains(GetSimpleName(memberName)))
                        continue;

                    if (!promotes(memberName, goName, depth) || HiddenByMethod(promotedStructType, memberName, depth))
                        continue;

                    // Scope derives from the MEMBER name (its exportedness), matching the box-field
                    // accessors: a lowercase field TYPE (uintptr Size_) made an EXPORTED promoted
                    // member internal - invisible cross-assembly (reflect via abi, CS1061 x22).
                    // A Δ-led Go name reads from its stamp, as the declared field's own scope does.
                    string typeScope = GetStampedScope(goName, GetSimpleName(memberName));

                    // A promoted-field accessor whose name equals the ENCLOSING type name is CS0542
                    // (a member cannot share its type's name) — debug/gosym's `type Func struct{ *Sym }`
                    // where `Sym` has a field `Func *Func`, so the promoted `Sym.Func` lands as a `Func`
                    // accessor inside `Func` — and one named like a TYPE PARAMETER of the enclosing type is
                    // CS0102: `type Pair[T any] struct{ Text }`, where Text has a field T. Δ-prefix the
                    // accessor NAME, as the converter does at each use (`p.ΔT`, `Ꮡp.of(Pair<nint>.ᏑΔT)`). The
                    // field ACCESS on the right takes the name the embed has it at (NameInEmbed).
                    string accessorName = PromotedName(memberName);
                    string promotedType = SubstituteTypeParameters(typeName, typeArgMap);

                    // A depth-1 member that is a readonly zero-size field of the embed answers the shared slot
                    // (a writable ref to it is CS8160); deeper ones resolve through the intermediate type's own
                    // promoted accessor, which applies this same rule.
                    // So does EVERY member promoted through an embed that is itself one of THIS struct's readonly zero-size
                    // fields (the zero-size layout arc stamps a zero-size embed readonly): a zero-size struct's members are
                    // all zero-size, and a writable ref into a readonly field is CS8162 (XpkgPromotedMethodSet's OuterS5,
                    // promoting deepTok through `struct{ deepTok }`).
                    string promotedTarget = depth == 1 && IsReadOnlyZeroSizeMemberOf(promotedStructType, memberName) || ReadOnlyZeroSizeMembers.Contains(promotedMemberName)
                        ? ZeroSizeSlotRef(promotedType)
                        : $"ref {TwinFields.RefTo(AccessorHop(EmbedHop(promotedStructType, promotedMemberName)), NameInEmbed(promotedStructType, memberName, depth), depth == 1 ? TwinsOf(promotedStructType) : null)}";

                    // A method this struct declares hides the field: `v.Kind` is the method, and a property would bind first in a
                    // method value. The reference below stays, for a type defined over this one, which does not have the method.
                    if (!OwnMethodNames.Contains(FieldKey(memberName)))
                        result.Append($"\r\n{TypeElemIndent}[global::System.Diagnostics.CodeAnalysis.UnscopedRef] {typeScope} ref {promotedType} {accessorName} => {promotedTarget};");

                    PromotedFieldAccessors.Add((promotedType, accessorName, typeScope));
                }
            }

            result.Append($"\r\n\r\n{TypeElemIndent}// Promoted Struct Field Accessor References");

            foreach ((string promotedStructType, string promotedMemberName, _, _, _) in promotedStructs)
            {
                Dictionary<string, string> typeArgMap = GetEmbedTypeArgumentMap(promotedStructType);

                foreach ((string typeName, string memberName, int depth, string? goName, bool crossesPointer) in GetPromotedStructMembers(promotedStructType))
                {
                    // Blank `_` field — unaddressable in Go, and its `Ꮡ_` would collide with the
                    // enclosing struct's own `Ꮡ_` (CS0111). Every uniquified spelling counts; see
                    // IsGoBlankMemberName.
                    if (IsGoBlankMemberName(GetSimpleName(memberName), goName))
                        continue;

                    // Own-field shadowing — see the accessor loop above (CS0111 on Ꮡfn).
                    if (declaredMemberNames.Contains(GetSimpleName(memberName)))
                        continue;

                    // Cross-embed ambiguity — see the depth-aware counting pass above.
                    if (!promotes(memberName, goName, depth) || HiddenByMethod(promotedStructType, memberName, depth))
                        continue;

                    // The Ꮡ-prefixed accessor NAME must use the unescaped member name — a C#-keyword
                    // field is escaped `@base`, but `Ꮡ@base` is invalid ('@' only leads). The member
                    // ACCESS on the right keeps `@base`.
                    // Scope derives from the MEMBER name (its exportedness), matching the box-field
                    // accessors: a lowercase field TYPE (uintptr Size_) made an EXPORTED promoted
                    // member internal - invisible cross-assembly (reflect via abi, CS1061 x22).
                    // A Δ-led Go name reads from its stamp, as the declared field's own scope does.
                    string typeScope = GetStampedScope(goName, GetSimpleName(memberName));
                    // StructName (with type parameters), not NonGenericStructName — a GENERIC
                    // struct's instance param must carry them (Δentry<K, V>, CS0305); the
                    // promoted-struct MEMBER access strips its type arguments (the property is
                    // `node`, not `node<K, V>` — internal/concurrent's entry[K,V]).
                    string promotedFieldType = SubstituteTypeParameters(typeName, typeArgMap);
                    string accessorRef = $"{AddressPrefix}{GetUnsanitizedIdentifier(PromotedName(memberName))}";
                    string embedRef = $"{AddressPrefix}{GetUnsanitizedIdentifier(NameInEmbed(promotedStructType, memberName, depth))}";

                    // A promotion that crosses an EMBEDDED POINTER names storage in ANOTHER
                    // allocation — Go's `f.pfd` for `type File struct{ *file }` IS `f.file.pfd` —
                    // so the hop must be taken BEFORE the field reference is built. A `ref`
                    // accessor that derefs on the right (`instance.@file.Value.pfd`) reaches the
                    // right storage but leaves `of()` rooting the pointer at the OUTER box, and a
                    // ж field reference's identity is (containing allocation, field token): the
                    // same Go address then compares unequal depending on which struct it was
                    // selected through. Emit the pointer-returning shape instead — `of` has an
                    // overload for it, so no call site changes — and let the INNER type's own
                    // accessor build the reference, which composes for a multi-level embed
                    // (fileWithoutReadFrom → *File → *file) because that accessor may itself be
                    // this shape. A value embed's promoted fields live in the enclosing allocation, so
                    // it keeps the plain `ref` form, unless the path to the field crosses an embedded
                    // pointer further down (`Handler{ Session }`, `Session{ *Conn }`, `&h.n`): the value
                    // embed's own accessor is then the pointer-returning shape, and this one forwards it.
                    string? pointerEmbedInnerType = PointerEmbedInnerType(promotedStructType, promotedMemberName, embedRef);

                    string? fieldBox =
                        pointerEmbedInnerType is not null ? $"instance.{promotedMemberName}.of({pointerEmbedInnerType}.{embedRef})" :
                        crossesPointer && !IsPointerHop(promotedStructType) ? $"{promotedStructType}.{embedRef}(ref instance.{promotedMemberName})" :
                        null;

                    // A depth-1 readonly zero-size member answers the shared slot, as the ref property above.
                    // Through a readonly zero-size embed of this struct too, as the accessor above.
                    string promotedRefTarget = depth == 1 && IsReadOnlyZeroSizeMemberOf(promotedStructType, memberName) || ReadOnlyZeroSizeMembers.Contains(promotedMemberName)
                        ? ZeroSizeSlotRef(promotedFieldType)
                        : $"ref {TwinFields.RefTo($"instance.{EmbedHop(promotedStructType, promotedMemberName)}", NameInEmbed(promotedStructType, memberName, depth), depth == 1 ? TwinsOf(promotedStructType) : null)}";

                    result.Append(fieldBox is null
                        ? $"\r\n{TypeElemIndent}{typeScope} static ref {promotedFieldType} {accessorRef}(ref {StructName} instance) => {promotedRefTarget};"
                        : $"\r\n{TypeElemIndent}{typeScope} static {PointerPrefix}<{promotedFieldType}> {accessorRef}(ref {StructName} instance) => {fieldBox};");
                    PromotedFieldReferences.Add((promotedFieldType, accessorRef, typeScope, fieldBox is not null));

                    // Through 1.26.12.1 the reference to a promoted field with the struct's own name was declared without the
                    // rename (debug/gosym's `Func.ᏑFunc`). It is public API of the packages published with it, so it stays.
                    if (typeScope == "public" && GetSimpleName(memberName) == NonGenericStructName)
                    {
                        string published = $"{AddressPrefix}{GetUnsanitizedIdentifier(memberName)}";

                        result.Append(fieldBox is null
                            ? $"\r\n{TypeElemIndent}[{HiddenAttribute}] public static ref {promotedFieldType} {published}(ref {StructName} instance) => ref {accessorRef}(ref instance);"
                            : $"\r\n{TypeElemIndent}[{HiddenAttribute}] public static {PointerPrefix}<{promotedFieldType}> {published}(ref {StructName} instance) => {accessorRef}(ref instance);");
                    }
                }
            }

            return result.ToString();
        }
    }

    // The names no member of this struct can have in C#: its type's own (CS0542) and its type parameters' (CS0102). The
    // converter writes a field with such a Go name Δ-led, declared or promoted (convSelectorExpr.go, fieldCollidesWithTypeParam).
    private HashSet<string> ReservedMemberNames => m_reservedMemberNames ??= [NonGenericStructName, .. ParseTopLevelTypeArguments(StructName)];

    private HashSet<string>? m_reservedMemberNames;

    // The name this struct declares a promoted field at.
    private string PromotedName(string memberName) =>
        ReservedMemberNames.Contains(GetSimpleName(memberName)) ? $"{ShadowVarMarker}{GetUnsanitizedIdentifier(memberName)}" : memberName;

    // The name the direct embed promotedStructType has a field at that it promotes itself (depth past 1): its own accessor,
    // which took the rename where the name is the embed's or one of its type parameters'.
    private string NameInEmbed(string promotedStructType, string memberName, int depth)
    {
        if (depth == 1)
            return memberName;

        string embed = UnboxedEmbedType(promotedStructType);
        string name = GetSimpleName(memberName);

        if (name != GetSimpleName(embed, true) && !EmbedTypeParameters(embed).Contains(name))
            return memberName;

        return $"{ShadowVarMarker}{GetUnsanitizedIdentifier(memberName)}";
    }

    private IEnumerable<string> EmbedTypeParameters(string embed) =>
        ParseTopLevelTypeArguments(embed).Count == 0 ? [] :
        Context.GetStructDeclaration(embed).Item1?.TypeParameterList?.Parameters.Select(parameter => parameter.Identifier.Text) ??
        Context.FindUnderlyingStructSymbol(embed)?.OriginalDefinition.TypeParameters.Select(parameter => parameter.Name) ?? [];

    // Whether this struct declares a field that has one of its reserved names, `type C struct { A; C string }`: the converter
    // declares it `ΔC`. In Go it shadows a `C` promoted from A, whose accessor would be a second `ΔC` (CS0102, the tests of
    // k8s.io/apimachinery/pkg/runtime). A Go field spelled `ΔC` carries a [GoName] stamp and shadows nothing here.
    private bool DeclaresRenamedField(string reservedName)
    {
        string renamed = $"{ShadowVarMarker}{reservedName}";

        return !GoNameMembers.ContainsKey(renamed) && StructMembers.Any(member => GetSimpleName(member.memberName) == renamed);
    }

    // The name promoted fields compete under, the Go one: `ΔT`, a T renamed in its own struct, meets another embed's `T`.
    private static string PromotionKey(string memberName, string? goName) => goName ?? GoName(GetSimpleName(memberName));

    // Go's AMBIGUITY rule for a PROMOTED FIELD, shared by the field accessors (PromotedStructDeclarations) and the
    // one-hop descent of a promoted box-receiver method (PromotedStructReceivers), which names the outer type's
    // promoted accessor reference and so may name it only where this rule emitted it.
    // Go's AMBIGUITY rule is DEPTH-AWARE: a member name is promoted iff there is a
    // UNIQUE occurrence at the SHALLOWEST embedding depth. Same-depth duplicates are
    // ambiguous and drop (bufio's ReadWriter embeds *Reader AND *Writer, both carrying
    // err/buf — CS0102/CS0111), but a shallower occurrence WINS over deeper ones —
    // macho's FatArch embeds FatArchHeader (Cpu/SubCpu at depth 1) AND *File (whose
    // flattened surface carries FileHeader's Cpu/SubCpu at depth 2): the depth-blind
    // count dropped BOTH, orphaning the converter's bare `fa.Cpu` (CS1061 x4).
    private Dictionary<string, (int minDepth, int count)>? m_promotedFieldDepths;

    private bool PromotesField(string promotionKey, int depth)
    {
        if (m_promotedFieldDepths is null)
        {
            m_promotedFieldDepths = new(StringComparer.Ordinal);

            foreach ((string promotedStructType, _, _, _, _) in StructMembers.Where(item => item.isPromotedStruct))
            {
                foreach ((_, string memberName, int memberDepth, string? goName, _) in GetPromotedStructMembers(promotedStructType))
                {
                    string name = PromotionKey(memberName, goName);

                    if (!m_promotedFieldDepths.TryGetValue(name, out (int minDepth, int count) seen) || memberDepth < seen.minDepth)
                        m_promotedFieldDepths[name] = (memberDepth, 1);
                    else if (memberDepth == seen.minDepth)
                        m_promotedFieldDepths[name] = (seen.minDepth, seen.count + 1);
                }
            }
        }

        return m_promotedFieldDepths.TryGetValue(promotionKey, out (int minDepth, int count) entry) && entry.minDepth == depth && entry.count == 1;
    }

    // The Go methods declared on this struct.
    private HashSet<string> OwnMethodNames => m_ownMethodNames ??= DeclaredMethodNames(FullyQualifiedStructType);

    private HashSet<string>? m_ownMethodNames;

    private HashSet<string> DeclaredMethodNames(string typeName)
    {
        (StructDeclarationSyntax? declaration, Compilation? compilation) = Context.GetStructDeclaration(typeName);

        return declaration is null || compilation is null ? [] : TypeGenerator.DeclaredGoMethodNames(compilation.GetSemanticModel(declaration.SyntaxTree), declaration);
    }

    // The fields below an embed that a method of a type above them hides: `type top struct{ over }`, where over has a method
    // Mark and promotes a field Mark. Go selects the method here too, and over has no accessor for the field to go through,
    // so there is none here. The field still counts in PromotesField: a deeper one of its name is hidden as well. Filled by
    // GetPromotedStructMembers.
    private readonly HashSet<(string structTypeName, string memberName, int depth)> m_methodHidden = [];

    private bool HiddenByMethod(string structTypeName, string memberName, int depth) =>
        m_methodHidden.Contains((structTypeName, FieldKey(memberName), depth));

    // Whether PromotedStructDeclarations emits this struct's accessor reference `Ꮡ<memberName>` for a field promoted
    // through the VALUE embed promotedMemberName at memberDepth: the same tests its accessor reference loop applies.
    private bool EmitsPromotedFieldReference(string promotedStructType, string promotedMemberName, string memberName, int memberDepth)
    {
        string simpleName = GetSimpleName(memberName);

        if (simpleName == "_" || StructMembers.Any(member => GetSimpleName(member.memberName) == simpleName))
            return false;

        if (ReservedMemberNames.Contains(simpleName) && DeclaresRenamedField(simpleName))
            return false;

        if (!PromotesField(PromotionKey(memberName, null), memberDepth) || HiddenByMethod(promotedStructType, memberName, memberDepth))
            return false;

        if (PointerEmbedInnerType(promotedStructType, promotedMemberName, $"{AddressPrefix}{GetUnsanitizedIdentifier(NameInEmbed(promotedStructType, memberName, memberDepth))}") is not null)
            return false;

        return !(memberDepth == 1 && IsReadOnlyZeroSizeMemberOf(promotedStructType, memberName) || ReadOnlyZeroSizeMembers.Contains(promotedMemberName));
    }

    // goName is the member's [GoName] stamp where it has one: a Go name that starts with Δ, which the emitted name cannot
    // tell from the converter's own Δ rename, so the promoted accessor's scope reads it (GetStampedScope).
    // This struct's layout-twin fields, by Go name (TwinFields).
    private IReadOnlyDictionary<string, (string door, string storage)> OwnTwins => m_ownTwins ??= TwinsOf(FullyQualifiedStructType);

    private IReadOnlyDictionary<string, (string door, string storage)>? m_ownTwins;

    // A struct's layout-twin fields, by Go name: read from its declaration when this compilation or a referenced
    // source compilation holds it, else from its metadata.
    private IReadOnlyDictionary<string, (string door, string storage)> TwinsOf(string structTypeName)
    {
        (StructDeclarationSyntax? declaration, Compilation? compilation) = Context.GetStructDeclaration(structTypeName);

        if (declaration is not null && compilation is not null)
            return TwinFields.Of(declaration, compilation.GetSemanticModel(declaration.SyntaxTree));

        return Context.Compilation.FindTypeSymbol(structTypeName) is { } symbol ?
            TwinFields.Of(symbol, Context.Compilation) :
            new Dictionary<string, (string door, string storage)>();
    }

    // crossesPointer says that structTypeName's own accessor reference for the member, `Ꮡ<member>`, returns the field's
    // box rather than a ref: below structTypeName, the path to the member crosses an embedded pointer that accessor
    // takes first (PointerEmbedInnerType). The first pointer on the path decides, since every value embed above it
    // forwards the shape it finds.
    private IEnumerable<(string typeName, string memberName, int depth, string? goName, bool crossesPointer)> GetPromotedStructMembers(string structTypeName)
    {
        // Collect the embedded struct's members TRANSITIVELY: a member promoted into the
        // enclosing struct may itself come from a NESTED embedded struct (Go promotes through
        // every embedding level). e.g. stackWorkBuf embeds stackWorkBufHdr embeds workbufhdr,
        // so stackWorkBuf.nobj must promote workbufhdr's nobj — but reading stackWorkBufHdr's
        // DECLARED members alone misses it (nobj is a generated accessor on stackWorkBufHdr,
        // not a declared field). The emitted accessor stays single-hop (`stackWorkBuf.nobj =>
        // ref stackWorkBufHdr.nobj`), resolving through stackWorkBufHdr's own 1-level promotion.
        // EVERY occurrence is collected, duplicates included: Go's promotion rule is
        // DEPTH-AWARE and the caller applies it (promotes(): unique at the shallowest depth).
        // A name-dedupe here would decide the question first, and decide it WRONG — "first
        // (closest) declaration wins" is only half of Go's rule. It holds across DIFFERENT
        // depths; at the SAME depth Go promotes from neither. Deduping silently turned an
        // ambiguity into a win: reflect's `S0` embeds `D1` AND `D2`, both declaring `d`, so
        // the second `d` was dropped here, the caller counted ONE occurrence, and `S1`
        // promoted `d` through `S0` — emitting `instance.S0.d`, which does not exist (CS1061
        // ×2), while `S0`'s own shell correctly emitted no `d` at all.
        //
        // Feeding the counter every occurrence does not re-open the case it was written for
        // (macho's `FatArch`, Cpu at depth 1 and depth 2): minDepth 1 with count 1 still
        // emits the depth-1 accessor and skips the depth-2 one.
        List<(string typeName, string memberName, int depth, string? goName, bool crossesPointer)> collected = [];

        collect(structTypeName, [], 1, s_noTypeArgs, null, [], false);

        return collected;

        // seenTypes is the current PATH, not the set of everything visited: it is COPIED at each
        // recursion, so a type reached by two SIBLING branches is walked on BOTH. That is what the
        // header above requires -- every occurrence collected, the caller applying Go's depth-aware
        // rule -- and a shared set silently performed the dedupe the header forbids, one level up:
        // `twice` embeds viaX and *viaY, both embedding `base`, so with one set `base.B` was collected
        // ONCE and promotes() saw a unique member at min depth. `twice`'s own shell was right (the
        // caller walks each direct embed with a fresh set) while a type EMBEDDING twice emitted
        // `B => ref twice.B`, a hop that does not exist -- CS1061, the `deeper` row of the
        // ReflectFieldMetadata guard, which is red before this line and green after. Go's clause is
        // that an ambiguity at one depth INHIBITS every deeper match; it does not resolve into
        // whichever branch reached the type first (increment E2c).
        //
        // The two METHOD walks below (countPromotedMethods, collectPromotedMethods) thread their set
        // the same way and take the SAME fix. The measurement that says so is worth keeping, because it
        // read the other way first: with a METHOD on `base`, the guard at the unfixed generator reported
        // only the FIELD error, which reads as `the method half is fine` -- and is wrong. Fixing the
        // field walk UNMASKED CS1929 on the same row (`deeper` forwarding to `twice.M`, which twice
        // correctly promotes no more than it promotes B). Errors behind a blocker are invisible until
        // the blocker moves, so a clean second half is only believable once the first half is fixed.
        //
        // Cost: one HashSet copy per embedded field per level. Embedding chains are shallow (the
        // corpus census below found no shape where the two walks even differ), and correctness is not
        // negotiable against it.
        // substitution rewrites the CURRENT struct's type parameters into the TOP embed's (structTypeName's), so every
        // member collected is spelled in the top embed's parameters and the caller's one map (GetEmbedTypeArgumentMap of
        // the top embed) finishes it. At depth 1 it is empty. Descending into an embed composes it: `Pair<K, V>` embeds
        // `Box<V>`, so Box's members, written over Box's `T`, are collected over Pair's `V`, which the caller maps to
        // the instantiation's argument. Without it a depth-2 member kept Box's `T`, out of scope in the outer struct
        // (CS0246 in `ref T Val => ref Pair.Val`; `Named{ Pair[string, []int] }`).
        // pointerEmbed is the first pointer embed crossed below structTypeName, or null while there is none.
        // hidden holds the method names of the types embedded on the path (m_methodHidden). asDefinition says that
        // typeName is what a defined type is defined over, not an embed: its methods are not that type's, and hide nothing.
        void collect(string typeName, HashSet<string> seenTypes, int depth, Dictionary<string, string> substitution, string? pointerEmbed, HashSet<string> hidden, bool asDefinition)
        {
            // Go forbids embedding cycles, but guard anyway so a malformed input can't loop. A cycle
            // repeats a type ON THE PATH, so a path-scoped set still catches it.
            if (!seenTypes.Add(typeName))
                return;

            (StructDeclarationSyntax? structDecl, Compilation? compilation) = Context.GetStructDeclaration(typeName);

            if (structDecl is null)
            {
                // A CROSS-PACKAGE embedded type cannot be resolved by syntax in a real MSBuild
                // build: project references arrive as METADATA references, never CompilationReference,
                // so the referenced-compilations walk finds nothing — `type rtype struct { *abi.Type }`
                // (runtime type.go) promoted NO fields and every `t.TFlag`/`t.Str`/`t.Kind_` was
                // CS1061. Fall back to the semantic model: resolve the embedded type's symbol by
                // metadata name and enumerate its public instance fields (the Go-visible members of
                // a converted struct are plain public fields). Transitive promotion through a
                // metadata type's own embeds is not chased (none of the runtime's cross-package
                // embeds need it); the emitted single-hop accessor resolves through the embedded
                // type's own generated promotion when it exists.
                foreach ((string fieldTypeName, string fieldName, string? fieldGoName, int below, bool behindMethod) in getMetadataStructFields(typeName))
                {
                    collected.Add((SubstituteTypeParameters(fieldTypeName, substitution), fieldName, depth + below, fieldGoName, pointerEmbed is null ? MetadataAccessorReturnsBox(typeName, NameInEmbed(typeName, fieldName, below + 1)) : crosses(fieldName)));

                    if (behindMethod && !asDefinition || hidden.Contains(FieldKey(fieldName)))
                        m_methodHidden.Add((structTypeName, FieldKey(fieldName), depth + below));
                }

                return;
            }

            // A defined type over a struct (`type Swapped Pair`) has that struct's fields, but its declaration,
            // `partial struct Swapped /*Pair*/;`, declares none: the InheritedType template generates them as ref
            // properties forwarding to the struct beneath. Walk the definition in its place, at the SAME depth, since in
            // Go those fields are the defined type's own; NeedsConstruction follows the same definition, and TypeGenerator
            // follows it to generate the forwarders the promoted accessor reaches (`ref Swapped.A`). The definition is
            // written in this type's own parameters, so it is rewritten into the top embed's as an embedded member's type
            // is. Same compilation only: a definition is a bare name relative to its own package. Without this, a struct
            // embedding Swapped promoted nothing (CS1061 on `h.A`), and one embedding both Pair and Swapped promoted
            // Pair's A as unique where Go finds it at one depth twice and promotes neither.
            if (compilation == Context.Compilation && InheritedStructDefinition(structDecl) is { } definition)
            {
                string definedOver = SubstituteTypeParameters(definition, substitution);

                if (!asDefinition)
                    hidden = [.. hidden, .. DeclaredMethodNames(typeName)];

                collect(definedOver, seenTypes, depth, GetEmbedTypeArgumentMap(definedOver), pointerEmbed, hidden, true);

                return;
            }

            Dictionary<string, string> goNames = structDecl.GetGoNameMembers();
            HashSet<string>? hiddenBelow = asDefinition ? hidden : null;

            foreach ((string declaredMemberType, string memberName, _, bool isEmbedded, _) in structDecl.GetStructMembers(compilation!, true))
            {
                string memberType = SubstituteTypeParameters(declaredMemberType, substitution);

                collected.Add((memberType, memberName, depth, goNames.TryGetValue(memberName.TrimStart('@'), out string? memberGoName) ? memberGoName : null, crosses(memberName)));

                if (hidden.Contains(FieldKey(memberName)))
                    m_methodHidden.Add((structTypeName, FieldKey(memberName), depth));

                // An embedded struct field contributes its own members transitively. The
                // converter emits every embed - value or POINTER - as a `partial ref`
                // PROPERTY (the marker the top level keys isPromotedStruct on), so recurse
                // on that flag; a NAMED field whose name merely equals its type's simple
                // name (`RCode RCode` in dnsmessage.Header) is a plain FIELD and must not
                // contribute nested promotions.
                if (isEmbedded)
                {
                    hiddenBelow ??= [.. hidden, .. DeclaredMethodNames(typeName)];
                    collect(memberType, [.. seenTypes], depth + 1, GetEmbedTypeArgumentMap(memberType), pointerEmbed ?? (IsPointerHop(memberType) ? memberType : null), hiddenBelow, false);
                }
            }

            return;

            bool crosses(string memberName) =>
                pointerEmbed is not null && PointerEmbedInnerType(pointerEmbed, memberName, $"{AddressPrefix}{GetUnsanitizedIdentifier(memberName)}") is not null;
        }

        IEnumerable<(string typeName, string fieldName, string? goName, int below, bool behindMethod)> getMetadataStructFields(string typeName)
        {
            // Normalize the source-form type reference to a CLR metadata name: strip the ж<>
            // pointer wrapper, the `global::` prefix and `@` identifier escapes, root it in the
            // `go` namespace, and mark the final containing package class as a NESTED type —
            // `ж<@internal.abi_package.Type>` → `go.internal.abi_package+Type` (a converted
            // package is a static class inside the go namespace; its types are nested members).
            // A generic INSTANTIATION (`lib.Indexer[int]`, value or pointer) has no metadata name of that
            // spelling: the type is `Indexer`1` and its fields are declared over `T`. Bind the spelling as
            // the struct declares it instead, which answers the instantiation itself, whose fields already
            // carry the arguments (`slice<nint> items`), so no substitution is owed on top. Before it a
            // struct embedding one promoted no FIELD at all, while its methods were (ResolveEmbedInstantiation):
            // `pi.Label` over `struct{ *lib.Indexer[int] }` was CS1929.
            INamedTypeSymbol? typeSymbol;

            if (ParseTopLevelTypeArguments(UnboxedEmbedType(typeName)).Count > 0)
            {
                typeSymbol = BindEmbedSpelling(typeName) is { IsGenericType: true } bound && !SymbolEqualityComparer.Default.Equals(bound, bound.OriginalDefinition)
                    ? bound
                    : null;
            }
            else
            {
                string metadataName = GeneratorExecutionContextExtensions.GetUnderlyingTypeName(typeName)
                    .Replace("global::", "").Replace("@", "");

                if (!metadataName.StartsWith("go.", StringComparison.Ordinal))
                    metadataName = $"go.{metadataName}";

                int lastDot = metadataName.LastIndexOf('.');

                if (lastDot < 0)
                    yield break;

                typeSymbol = Context.Compilation.GetTypeByMetadataName($"{metadataName[..lastDot]}+{metadataName[(lastDot + 1)..]}");
            }

            if (typeSymbol is null)
                yield break;

            // Membership is Go's own promotion rule projected through existing metadata
            // (see PromotesFromMetadata): public members always — a genuine cross-package
            // embed sees exactly what Go exports — and unexported ones exactly when the
            // embedding struct belongs to the SAME Go package, which the `-tests`
            // reference model splits across an assembly seam (net's resolvConfTest over
            // *resolverConfig: the internal initOnce/dnsConfig/lastChecked promoted
            // NOTHING under the old public-only filter, and every converter-emitted
            // promoted selection was a missing member). The friend grant
            // (InternalsVisibleTo) is what makes those members legal C# here, and
            // IsSymbolAccessibleWithin is what consults it.
            string? embedGoPackage = GetGoPackageIdentity(typeSymbol.ContainingType);

            // `fieldSymbol`, not `field`: this local function is nested inside the
            // `PromotedStructDeclarations` GET accessor, and C# 14 makes `field` a KEYWORD there
            // (the synthesized-backing-field feature). Under LangVersion 14 the declaration is
            // CS9273 and each use binds to the synthesized backing field instead of the loop
            // variable — CS1061 on `.DeclaredAccessibility`/`.IsStatic`/`.Name`/`.Type`, which
            // is what broke every build on the .NET 10 SDK (issue #34). The sibling
            // `property` loop below is unaffected; `field` is the only contextual keyword the
            // accessor scope introduces.
            foreach (IFieldSymbol fieldSymbol in typeSymbol.GetMembers().OfType<IFieldSymbol>())
            {
                if (fieldSymbol.IsStatic || fieldSymbol.IsImplicitlyDeclared)
                    continue;

                // A layout twin is the Go field it stores, reached through its struct's accessor (TwinFields.Of).
                if (TwinFields.TryGet(fieldSymbol, out ITypeSymbol? twinType, out string twinGoName, out string twinMember))
                {
                    if (char.IsUpper(twinGoName[0]) || PromotesFromMetadata(fieldSymbol, embedGoPackage))
                        yield return (twinType!.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), EscapeCsKeyword(twinMember), null, 0, false);

                    continue;
                }

                if (!PromotesFromMetadata(fieldSymbol, embedGoPackage))
                    continue;

                if (GetSimpleName(fieldSymbol.Name) == "_")
                    continue;

                // A SYMBOL's .Name never carries the `@` a C# keyword needs (unlike syntax
                // Identifier.Text, which GetStructMembers's source-based sibling reads) —
                // escape it before it reaches emitted C# (runtime's white-box AddrRange
                // promoting addrRange.base: CS1519/CS1001/CS1002 in the generated accessor).
                yield return (fieldSymbol.Type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), EscapeCsKeyword(fieldSymbol.Name), GetGoNameStamp(fieldSymbol), 0, false);
            }

            // A REFERENCED assembly's generated wrapper exposes its embedded member and its
            // transitively-promoted fields as public REF-RETURNING PROPERTIES (the embed
            // accessor `public partial ref Type Type` and the promoted accessors) - the
            // fields-only enumeration missed them, so a struct embedding a cross-package
            // wrapper (reflect's structType over abi.StructType over abi.Type) promoted
            // NOTHING from the deeper levels (CS1061 x32 + CS0117 x13). Yield them too;
            // the standard single-hop `X => ref Embed.X` emission handles both shapes.
            // Each says how far below the wrapper Go finds the field, since the caller ranks by depth: kustomize's
            // ConfigMapGeneratorPlugin embeds ObjectMeta, which declares Name, and ConfigMapArgs, which promotes one
            // from its GeneratorArgs. Ranked beside ObjectMeta's, that one tied it and neither was promoted (CS1929).
            foreach (IPropertySymbol property in typeSymbol.GetMembers().OfType<IPropertySymbol>())
            {
                if (property.IsStatic || !property.ReturnsByRef || TwinFields.IsTwinProperty(property) || !PromotesFromMetadata(property, embedGoPackage))
                    continue;

                if (property.IsIndexer || GetSimpleName(property.Name) == "_")
                    continue;

                if (IsUnexportedFieldOf(typeSymbol, property.Name) && (embedGoPackage is null || embedGoPackage != EnclosingGoPackageIdentity))
                    continue;

                yield return (property.Type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), EscapeCsKeyword(property.Name), null, PromotedFieldDepth(typeSymbol, property.Name), false);
            }

            // A promoted field that a method of the type hides (GetForeignHiddenFieldReferences).
            foreach ((string fieldTypeName, string referenceName, string scope, _) in StructDeclarationSyntaxExtensions.GetForeignHiddenFieldReferences(typeSymbol, Context.Compilation))
            {
                string name = referenceName[AddressPrefix.Length..];

                if (scope == "public" || embedGoPackage is not null && embedGoPackage == EnclosingGoPackageIdentity)
                    yield return (fieldTypeName, EscapeCsKeyword(name), null, PromotedFieldDepth(typeSymbol, name), true);
            }
        }
    }

    // The mark on a promoted method's by-value or `this ref` forwarder (golib's GoPromotedAttribute). A method the
    // type declares looks the same otherwise, and reflect's binder reads the mark to raise Go's nil-pointer fault, not
    // panicwrap, when a nil *T calls a promoted value method. The mark says how far below the struct Go reaches the
    // method (Depth): another package's struct that embeds this one ranks the forwarder there. Unsaid, the forwarder
    // read as a method this struct declares, one level up, and outranked a shallower method of the embedding package's
    // own (`struct{ lib.Wrap; M2 }` called M2's X.Decode, three levels down, where Go calls the Decode lib.Wrap promotes
    // from two) or tied nothing it should have tied (CrossDeclaredWinners). The box shim of a method that is a box
    // primary (its body takes the address of the receiver's field) says it too, since it has no by-value or `this ref`
    // forwarder beside it: unsaid, the ranking left the method out, and any deeper one took the name.
    private static string PromotedMark(int depth, MethodInfo method) => $"[global::go.GoPromoted(Depth = {depth})] {CallerFrameMark(method)}";

    // The marks a forwarder of a method that keeps its caller's frame takes on (MethodInfo.KeepsCallerFrame).
    private static string CallerFrameMark(MethodInfo method) => method.KeepsCallerFrame ? $"{NoInliningPartials.AttributeFor(callerFrame: true)} " : "";

    // ---------------------------------------------------------------------------------------------
    // Methods promoted through an embed of the struct's OWN package.
    //
    // Each is a forwarder, an extension method on the struct like a method it declares. They are written into a class
    // of the struct's own, `{pkg}ᴛ{Struct}ᴛpkg`, beside the package class (TemplateFooter), never into the package
    // class: CoreCLR loads no static class with more than 65,521 methods (measured: MethodLimitAnalyzer), and N
    // methods of one base struct embedded by M structs are 2 x N x M forwarders. One package class held 107,835 of
    // them and failed to load (docs/phase4/DESIGN-promoted-forwarder-placement.md). The class is outside the package
    // class, so a forwarder names its struct in full; everything else it names was already spelled in full. A reader
    // of metadata finds the class by its [GoPromotedHost] (GoMethodHosts), and golib's run-time method set reads every
    // static class's extension methods, so these are found like any others.
    // ---------------------------------------------------------------------------------------------

    // The struct as code outside its package class names it.
    private string QualifiedStructName => string.IsNullOrWhiteSpace(PackageNamespace)
        ? $"global::{PackageName}_package.{StructName}"
        : $"global::{PackageNamespace}.{PackageName}_package.{StructName}";

    // The struct as `typeof` names it: a generic struct by its unbound form, `T<,>`.
    private string UnboundQualifiedStructName
    {
        get
        {
            string qualified = QualifiedStructName;
            int typeParams = qualified.LastIndexOf('<');

            return typeParams < 0 ? qualified : $"{qualified[..typeParams]}<{new string(',', qualified[typeParams..].Count(c => c == ','))}>";
        }
    }

    // The name of the class holding the struct's same-package forwarders, formed as XpkgClassName forms its sibling's.
    private string PromotedHostClassName => $"{PackageName}{TempVarMarker}{NonGenericStructName.TrimStart('@')}{TempVarMarker}pkg";

    // How many forwarders PromotedStructReceivers wrote. Its text also holds a note for each method an embed has and
    // the struct does not promote (overridden, shadowed or ambiguous), so the text alone does not say there is one.
    private int m_promotedForwarders;

    // The struct's same-package forwarders, each on its own line, or "" when it promotes none. The walk also collects
    // the cross-package ones into m_xpkg.
    private string PromotedStructReceivers()
    {
        (string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)[] promotedStructs = StructMembers.Where(item => item.isPromotedStruct).ToArray();

        if (promotedStructs.Length == 0)
        {
            // Two embedded interfaces can tie for a method as two structs can (m_ambiguousPromotions).
            CrossDeclaredWinners(promotedStructs, []);

            if (m_ambiguousPromotions.Count > 0 && Context.GetStructDeclaration(FullyQualifiedStructType) is ({ } declaration, { } declaring))
            {
                HashSet<string> declared = [.. declaration.GetExtensionMethods(declaring)?.Select(method => method.Name) ?? [], .. declaration.GetBoxReceiverMethodNames(declaring)];
                m_ambiguousPromotions.RemoveAll(tie => declared.Contains(tie.name));
            }

            return "";
        }

        StringBuilder result = new();

        // A GENERIC enclosing struct's forwarders carry its type parameters (methodTypeParams below), so they
        // repeat its where clauses too: gen's `Array[T Value]` embeds valAny, and `initOp<T>(this ref Array<T>
        // target, …)` with no `where T : Value` names an Array<T> its T does not satisfy (CS0314).
        string structConstraints = Context.Compilation.FindTypeSymbol(FullyQualifiedStructType) is { IsGenericType: true } structSymbol
            ? ImplementGenerator.GetGenericConstraintClause(structSymbol.TypeParameters)
            : "";

        // Get all extension methods for the struct, any directly defined receivers
        // take precedence over promoted struct methods that have the same name
        (StructDeclarationSyntax? structDecl, Compilation? compilation) = Context.GetStructDeclaration(FullyQualifiedStructType);
        IEnumerable<MethodInfo>? structMethods = structDecl is null ? [] : structDecl.GetExtensionMethods(compilation!);
        HashSet<string> structMethodNames = new(structMethods?.Select(method => method.Name) ?? [], StringComparer.Ordinal);

        // A POINTER-receiver method emitted ONLY as its box primary `M(this ж<T> …)` — Go's
        // `func (s *structType) string()` becomes a direct-ж extension when it takes the address
        // of a receiver field — is invisible to IsExtensionMethodForStruct (value-receiver forms
        // only). Without folding those names in, a same-named method promoted from an embed
        // (encoding/gob's structType embeds CommonType, both declaring string()/safeString()) is
        // not suppressed and its promoted box overload duplicates the direct one (CS0111).
        if (structDecl is not null)
            structMethodNames.UnionWith(structDecl.GetBoxReceiverMethodNames(compilation!));

        // A type reached through a POINTER embed anywhere on the path (`*state` → the `ж<state>` hop
        // property) promotes its BOX-receiver primaries (`state.Write(this ж<state>)`) too: GetExtensionMethods
        // harvests only value-receiver forms, so the two method walks below collect them separately, gated on
        // the path's pointer state (pathHasPointer), as the cross-package arm is. At depth 1 the hop
        // `target.<embed>` is already a ж<T> that binds the box receiver (sha3's cshakeState embeds *state —
        // CS1929 without this); deeper, the forwarder binds the embed's own promoted forwarder, which exists
        // because the same rule held one level down. A path of plain VALUE embeds cannot bind a ж-receiver on
        // its hop, so it takes the descent shim (IsValueEmbedBoxRecv) instead: the box-field accessor of the
        // DIRECT embed, at whatever depth the method is declared, since the embed carries the same shim (or the
        // primary itself) by the same rule one level down.
        //
        // ⚠ The gate was once the enclosing struct's DIRECT pointer embeds, keyed by simple type name. That
        // missed two shapes, both measured (TS readiness C17, guarded by TwoLevelPointerEmbedBoxPromotion):
        // a pointer embed TWO levels down — go-winio's win32MessageBytePipe → win32Pipe → *win32File, whose
        // generated net.Conn implementation called Close/SetReadDeadline/SetWriteDeadline on the outer box
        // with no forwarder there (CS1929 x3); and a keyword-escaped direct embed, whose `@file` never
        // matched `file` (os.File, which lacked a promoted `close`). In std the corrected gate adds 28
        // forwarders, the same on every target: those three in os, 26 on net's tcpConnWithoutReadFrom and
        // tcpConnWithoutWriteTo, and archive/zip's fileWriter.FileInfo — each a method Go's method set has.

        // Go's SELECTOR rule for a promoted method, the one promotes() applies to fields above: `x.M` names
        // the M at the SHALLOWEST embedding depth, and only when exactly one M sits at that depth. A name
        // that ties there is promoted from nothing — bufio ReadWriter's Reader.Size vs Writer.Size (Go
        // requires the qualified rw.Reader.Size(); both generated wrappers were CS0111) — and a name another
        // embed declares deeper is SHADOWED, so the embed that holds the shallowest one forwards it alone.
        //
        // Both tables hold, per name, the shallowest depth it is reached at and how many declarations sit
        // there: embedMethodDepths through each direct embed (in promotedStructs order), and
        // promotedMethodDepths through all of them. An embed whose OWN count is above one annihilates the
        // name inside its own subtree: the name is no member of the embed, and the forwarder it would take,
        // `target.<embed>.M()`, does not bind (CS1929, increment E2c).
        //
        // ⚠ The cross-embed half was once a count of the EMBEDS that reach the name, with the depth dropped,
        // and the within-embed half one set of names applied to every embed. Both are measured (TS readiness
        // C29, 533 CS1929 in the TypeScript compiler's ast package; guarded by EmbedDepthMethodPromotion): a
        // name at depth 1 through one embed and depth 2 through another counted two and was promoted from
        // NEITHER, where Go takes the depth-1 method; and a name one embed annihilates two levels down was
        // withheld from a sibling embed that declares it once at depth 1.
        //
        // The forwarder that the converter writes on an embed for another package's unexported method (IsPromotedFromInterface)
        // is no rival of a method of this package's with that name, which Go tells apart by its package:
        // `struct{ outer; below }`, outer with trace's `span` and below with one of its own, has both. The struct has room for
        // one extension method of the name, and it is this package's, the one that C# code calls: the converter records the
        // other's path (GoForeignPromotion).
        List<Dictionary<string, (int depth, int count)>> embedMethodDepths = [];
        Dictionary<string, (int depth, int count)> promotedMethodDepths = new(StringComparer.Ordinal);
        List<List<(string name, int depth, bool elsewhere)>> methodOccurrences = [];

        foreach ((string promotedStructType, _, _, _, _) in promotedStructs)
        {
            List<(string name, int depth, bool elsewhere)> embedMethodOccurrences = [];

            methodOccurrences.Add(embedMethodOccurrences);

            // A path of plain VALUE embeds also promotes the box-receiver (direct-ж) primaries along it,
            // through a descent shim (see IsValueEmbedBoxRecv). They are counted at their own depth like
            // any other method, so the selector rule reads one method set whatever the receiver kind.
            countPromotedMethods(promotedStructType, [], 1, IsPointerHop(promotedStructType), IsPlainValueHop(promotedStructType));

            // seenTypes is the PATH, copied at each recursion -- see collect() in GetPromotedStructMembers for the rule
            // and the measurement (increment E2c). A shared set counts a method reached through two SIBLING
            // embeds once, so Go's same-depth annihilation never fires and an enclosing type promotes what the
            // embed itself does not have.
            void countPromotedMethods(string typeName, HashSet<string> seenTypes, int depth, bool pathHasPointer, bool pathIsPlainValue)
            {
                if (!seenTypes.Add(typeName))
                    return;

                (StructDeclarationSyntax? decl, Compilation? comp) = Context.GetStructDeclaration(typeName);

                if (decl is null)
                {
                    // METADATA embed: count its same-Go-package promoted methods too, so the
                    // cross-embed ambiguity rule reads the same method set the collection pass
                    // below will forward (see GetMetadataPromotedMethods).
                    (List<MethodInfo> metadataValueMethods, List<MethodInfo> metadataBoxMethods) = GetMetadataPromotedMethods(typeName);

                    // A name reached through a CROSS-package path is not counted here: it is minted
                    // only when unique across the whole tree (TreeNameCounts), and a name that is not
                    // minted must not count either, or it would annihilate a same-package promotion
                    // this counter has always answered. The counter reads same-package methods only.
                    foreach (MethodInfo m in metadataValueMethods.Where(m => !m.IsCrossPackage))
                        embedMethodOccurrences.Add((m.Name, depth + m.EntryDepth, m.IsPromotedFromInterface));

                    if (pathHasPointer || pathIsPlainValue)
                    {
                        foreach (MethodInfo m in metadataBoxMethods.Where(m => !m.IsCrossPackage))
                            embedMethodOccurrences.Add((m.Name, depth + m.EntryDepth, m.IsPromotedFromInterface));
                    }

                    return;
                }

                // A Go method set entry of a defined type (`type D Gn[int]`) is an extension method on the type like one
                // it declares, and Go reaches it EntryDepth embeds further down (MethodInfo.EntryDepth): counted at the
                // type's depth, it tied with a method another embed declares at that depth (CS1929 for `struct{ Y; D }`)
                // and outranked a shallower one of another package (`struct{ lib.Direct; D }` called D's, silently).
                foreach (MethodInfo m in decl.GetExtensionMethods(comp!) ?? [])
                    embedMethodOccurrences.Add((m.Name, depth + m.EntryDepth, m.IsPromotedFromInterface));

                // Box-receiver primaries reached through a pointer anywhere on the path promote too (see
                // below) — count them for the same selector rule. A path of plain VALUE embeds likewise
                // promotes its box-receiver primaries, via the descent shim.
                if (pathHasPointer || pathIsPlainValue)
                {
                    foreach (MethodInfo m in decl.GetBoxReceiverExtensionMethods(comp!))
                        embedMethodOccurrences.Add((m.Name, depth + m.EntryDepth, m.IsPromotedFromInterface));
                }

                foreach ((string memberType, _, _, bool isEmbedded, _) in decl.GetStructMembers(comp!, true))
                {
                    if (isEmbedded)
                        countPromotedMethods(memberType, [.. seenTypes], depth + 1, pathHasPointer || IsPointerHop(memberType), pathIsPlainValue && IsPlainValueHop(memberType));
                }
            }
        }

        HashSet<string> ownMethodNames = new(methodOccurrences.SelectMany(static occurrences => occurrences).Where(static o => !o.elsewhere).Select(static o => o.name), StringComparer.Ordinal);

        foreach (List<(string name, int depth, bool elsewhere)> embedMethodOccurrences in methodOccurrences)
        {
            Dictionary<string, (int depth, int count)> embedDepths = new(StringComparer.Ordinal);

            embedMethodDepths.Add(embedDepths);

            foreach (IGrouping<string, (string name, int depth, bool elsewhere)> occurrences in embedMethodOccurrences.Where(o => !o.elsewhere || !ownMethodNames.Contains(o.name)).GroupBy(static o => o.name, StringComparer.Ordinal))
            {
                int minDepth = occurrences.Min(o => o.depth);
                int atMinDepth = occurrences.Count(o => o.depth == minDepth);

                embedDepths[occurrences.Key] = (minDepth, atMinDepth);

                if (!promotedMethodDepths.TryGetValue(occurrences.Key, out (int depth, int count) shallowest) || minDepth < shallowest.depth)
                    promotedMethodDepths[occurrences.Key] = (minDepth, atMinDepth);
                else if (minDepth == shallowest.depth)
                    promotedMethodDepths[occurrences.Key] = (minDepth, shallowest.count + atMinDepth);
            }
        }

        m_crossDeclaredWinners = CrossDeclaredWinners(promotedStructs, promotedMethodDepths);
        m_ambiguousPromotions.RemoveAll(tie => structMethodNames.Contains(tie.name));

        int embedIndex = -1;

        foreach ((string promotedStructType, string promotedMemberName, _, _, _) in promotedStructs)
        {
            embedIndex++;

            // Rewrite the embed's type PARAMETERS to this instantiation's type ARGUMENTS on the
            // promoted method's return + parameter types — a generic embed's method signature may
            // carry `Point` (`pointFromAffine` returns `(Point, error)`), out of scope on the
            // non-generic enclosing struct.
            Dictionary<string, string> typeArgMap = GetEmbedTypeArgumentMap(promotedStructType);

            // Collect the embedded struct's methods TRANSITIVELY — its own plus those promoted into
            // it from a deeper embedding level (Go promotes methods through every level). A 2+-level
            // method (e.g. top.greet from inner, via top→mid→inner) is forwarded through the 1-level
            // accessor `target.<promotedStruct>.greet()`, which exists by the embedded struct's own
            // one-level promotion of that method. Closest declaration of a name wins (Go's rule), whatever
            // order the walk meets them in: promotedMethodNames holds the depth of the declaration kept, and
            // a shallower one REPLACES it in place. The walk is depth-first, so the first one met was once
            // kept, and a deeper method reached through an earlier embed gave the forwarder its signature
            // and its receiver kind (TS readiness C29: a ref-receiver forwarder through an embed that holds
            // the name only as a box shim, CS1929).
            List<MethodInfo> promotedStructMethods = [];
            Dictionary<string, int> promotedMethodNames = new(StringComparer.Ordinal);

            // substitution spells a method declared below the direct embed in the DIRECT embed's type parameters, the
            // FIELD walk's rule (GetPromotedStructMembers' collect): `Pair<K, V>` embeds `Box<V>`, so Box's `Get()`,
            // declared over Box's `T`, is offered over Pair's `V`, and typeArgMap below finishes it into the
            // instantiation's argument. Without it a method two levels down kept Box's `T`, out of scope in the outer
            // struct (CS0246 in `static T Get(this Named target)`; `Named{ Pair[string, []int] }`). The receiver slot
            // (Parameters[0]) is never substituted; the forwarder writes its own.
            void offerPromotedMethod(MethodInfo method, int depth, Dictionary<string, string> substitution)
            {
                if (method.IsPromotedFromInterface && ownMethodNames.Contains(method.Name))
                    return;

                if (substitution.Count > 0)
                {
                    method = method with
                    {
                        ReturnType = SubstituteTypeParameters(method.ReturnType, substitution),
                        Parameters = [.. method.Parameters.Select((param, index) => index == 0 ? param : (SubstituteTypeParameters(param.type, substitution), param.name))]
                    };
                }

                if (promotedMethodNames.TryGetValue(method.Name, out int keptDepth))
                {
                    if (depth >= keptDepth)
                        return;

                    promotedStructMethods[promotedStructMethods.FindIndex(kept => kept.Name == method.Name)] = method;
                }
                else
                {
                    promotedStructMethods.Add(method);
                }

                promotedMethodNames[method.Name] = depth;
            }

            // A value embed is told by its type (no pointer box, see IsPlainValueHop), which is a more robust
            // discriminator than a membership test on embed names (whose `@`-keyword-escaped names, e.g.
            // os.File's `ж<@file>`, mismatch).
            bool directEmbedIsValue = IsPlainValueHop(promotedStructType);

            // The NARROWER unexported-embed form, kept for the return-type accessibility relaxation
            // below only — that relaxation is about a cross-package call the converter emits as a bare
            // `Ꮡt.M()`, which is the unexported-embed case alone (see its own comment).
            bool directEmbedIsUnexportedValue = directEmbedIsValue &&
                GetScope(GetSimpleName(promotedStructType, dropCollisionPrefix: true)) != "public";

            // Methods reached through a CROSS-package path, collected apart from the same-package ones
            // so they never occupy a same-package name slot: the package class's forwarders stay
            // exactly what they were. EmitCrossPackage mints these into the sibling class.
            List<MethodInfo> crossMethods = [];

            // Two structs of other packages below one direct embed can both hold the name: the shallower one gives the
            // forwarder its signature, its receiver kind and the depth it is marked with, whatever order the walk
            // meets them in (offerPromotedMethod's rule).
            void offerCrossMethod(MethodInfo method)
            {
                int known = crossMethods.FindIndex(kept => kept.Name == method.Name);

                if (known < 0)
                    crossMethods.Add(method);
                else if (method.GoDepth < crossMethods[known].GoDepth)
                    crossMethods[known] = method;
            }

            collectPromotedMethods(promotedStructType, promotedMemberName, [], 1, IsPointerHop(promotedStructType), directEmbedIsValue, s_noTypeArgs, promotedStructType);

            // PATH-scoped for the same reason as countPromotedMethods above (increment E2c).
            // pathHasPointer is carried down the same path and stamped on every method harvested
            // along it (MethodInfo.PathHasPointer): whether a POINTER embed lies between the
            // enclosing struct and the type declaring the method.
            void collectPromotedMethods(string typeName, string viaField, HashSet<string> seenTypes, int depth, bool pathHasPointer, bool pathIsPlainValue, Dictionary<string, string> substitution, string rootedName)
            {
                // Go forbids embedding cycles, but guard anyway.
                if (!seenTypes.Add(typeName))
                    return;

                (StructDeclarationSyntax? decl, Compilation? comp) = Context.GetStructDeclaration(typeName);

                if (decl is null)
                {
                    // A METADATA embed's harvest splits: its cross-package methods go to crossMethods,
                    // each with the path's pointer state; its same-package ones take the arm below.
                    // A box primary promotes when a pointer lies on the path (the hop is a ж<T>), or
                    // along value embeds alone by the box-field descent shim, at any depth: the direct embed
                    // has the shim one level down (`layered struct{ cache }` over `cache struct{ sync.RWMutex }`).
                    // By the name in the enclosing struct's terms: `inner[T] struct{ lib.Box[T] }` below
                    // `outer[K, T] struct{ inner[K] }` embeds a lib.Box[K] here.
                    (List<MethodInfo> allValueMethods, List<MethodInfo> allBoxMethods) = GetMetadataPromotedMethods(rootedName);

                    foreach (MethodInfo m in allValueMethods.Where(m => m.IsCrossPackage))
                        offerCrossMethod(m with { PathHasPointer = pathHasPointer, GoDepth = depth + m.EntryDepth });

                    if (pathHasPointer || pathIsPlainValue)
                    {
                        foreach (MethodInfo m in allBoxMethods.Where(m => m.IsCrossPackage))
                            offerCrossMethod(m with { IsBoxRecv = true, IsValueEmbedBoxRecv = pathIsPlainValue, PathHasPointer = pathHasPointer, GoDepth = depth + m.EntryDepth });
                    }
                }

                if (decl is null)
                {
                    // METADATA embed — the `-tests` reference model's same-Go-package shape (net's
                    // resolvConfTest over *resolverConfig, whose init/tryAcquireSema/releaseSema
                    // live in the referenced production assembly). Harvest its promoted methods
                    // from metadata so the standard value/pointer forwarders below are emitted
                    // exactly as a same-assembly embed's would be; a genuine CROSS-package embed
                    // yields nothing here (see GetMetadataPromotedMethods) and keeps the
                    // converter's explicit-hop call emission.
                    (List<MethodInfo> metadataValueMethods, List<MethodInfo> metadataBoxMethods) = GetMetadataPromotedMethods(typeName);

                    foreach (MethodInfo m in metadataValueMethods.Where(m => !m.IsCrossPackage))
                        offerPromotedMethod(m with { PathHasPointer = pathHasPointer }, depth + m.EntryDepth, substitution);

                    if (pathHasPointer || pathIsPlainValue)
                    {
                        foreach (MethodInfo m in metadataBoxMethods.Where(m => !m.IsCrossPackage))
                            offerPromotedMethod(m with { IsBoxRecv = true, IsValueEmbedBoxRecv = pathIsPlainValue, PathHasPointer = pathHasPointer, ViaField = viaField, PromotedDepth = depth }, depth + m.EntryDepth, substitution);
                    }

                    return;
                }

                // An entry is offered at the depth Go reaches it (EntryDepth, as counted above).
                foreach (MethodInfo m in decl.GetExtensionMethods(comp!) ?? [])
                    offerPromotedMethod(m with { PathHasPointer = pathHasPointer }, depth + m.EntryDepth, substitution);

                // BOX-receiver primaries (`this ж<T>`) reached through a pointer anywhere on the path promote
                // unchanged — at depth 1 the hop `target.<embed>` is a ж<T>, so the value/pointer forwarders
                // below (`target.<embed>.M(…)`) bind the box receiver directly, and deeper they bind the
                // embed's own promoted forwarder (see pathHasPointer above). GetExtensionMethods above
                // harvests only value-receiver forms, so collect the box primaries here (sha3's
                // cshakeState←*state.Write, CS1929).
                // A path of plain VALUE embeds also promotes its box-receiver primaries, but through the
                // box-field descent shim (IsValueEmbedBoxRecv) — its hop `target.<embed>` is a value,
                // not a ж<T>, so the plain forwarder body would be CS1929. The shim descends ONE level,
                // into the direct embed's box, and binds what that embed holds under the name: the primary
                // when the embed declares it, else the embed's own shim, which this rule gave it.
                //
                // ⚠ Only the DIRECT embed's primaries were once taken, and a deeper one was invisible to
                // both walks. Two shapes failed, both measured (TS readiness C29, guarded by
                // EmbedDepthMethodPromotion). A method that returns its receiver, declared three value
                // embeds down, had no forwarder on any type above the first, and the pointer adapter of a
                // type whose chain passes a struct with two embeds calls it on the outer box (CS1929; a
                // chain of single embeds is projected by the adapter itself and never needed one). And
                // where the invisible method SHADOWS a ref-receiver method one level further down, the
                // shadowed one was promoted in its place, by ref, through an embed that holds the name
                // only as a box shim (CS1929).
                //
                // ⚠ NOT gated on the embed's EXPORTEDNESS. It was, and that gate was not a Go rule: Go
                // puts a value embed's POINTER-receiver methods in the OUTER type's pointer method set
                // whatever the embed's case, and go2cs reconstructs a Go method set at run time by
                // reading these EMITTED extension methods (GetGoMethodSetCandidates). So an unemitted
                // promotion is an ABSENT Go method — `debug/dwarf`'s `*UintType` (embedding the exported
                // `BasicType`, whose `Basic()` takes a pointer receiver) did not satisfy the lifted
                // anonymous `interface{ Basic() *BasicType }`, and its assertion threw for ten of the
                // package's forty tests.
                if (pathHasPointer || pathIsPlainValue)
                {
                    foreach (MethodInfo m in decl.GetBoxReceiverExtensionMethods(comp!))
                        offerPromotedMethod(m with { IsBoxRecv = true, IsValueEmbedBoxRecv = pathIsPlainValue, PathHasPointer = pathHasPointer, ViaField = viaField, PromotedDepth = depth }, depth + m.EntryDepth, substitution);
                }

                // Recurse into nested embedded struct fields. The converter emits every embed -
                // value or POINTER - as a `partial ref` PROPERTY, the marker the top level keys
                // isPromotedStruct on; GetStructMembers(..., true) surfaces it as the 4th tuple
                // element. A NAMED field whose name merely equals its type's simple name
                // (`RCode RCode` in dnsmessage.Header) is a plain FIELD, not an embed - recursing
                // into it falsely promotes the field type's methods (Message got RCode's String()
                // forwarded as `target.Header.String()`, but Header has no String - CS1929).
                foreach ((string memberType, string memberName, _, bool isEmbedded, _) in decl.GetStructMembers(comp!, true))
                {
                    if (isEmbedded)
                        collectPromotedMethods(memberType, memberName, [.. seenTypes], depth + 1, pathHasPointer || IsPointerHop(memberType), pathIsPlainValue && IsPlainValueHop(memberType), GetEmbedTypeArgumentMap(SubstituteTypeParameters(memberType, substitution)),
                            SubstituteTypeParameters(SubstituteTypeParameters(memberType, substitution), typeArgMap));
                }
            }

            // The cross-package forwarders, into the sibling class.
            foreach (MethodInfo method in crossMethods)
                EmitCrossPackage(method, promotedStructType, promotedMemberName, structMethodNames, structConstraints);

            foreach (MethodInfo method in promotedStructMethods)
            {
                if (structMethodNames.Contains(method.Name))
                {
                    result.Append($"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' method mapped to overridden '{NonGenericStructName}' receiver method");
                    continue;
                }

                if (m_crossDeclaredWinners.TryGetValue(method.Name, out string? crossWinner))
                {
                    result.Append($"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' is SHADOWED by '{GetSimpleName(crossWinner)}.{method.Name}', which that embed holds shallower, from another package (Go takes the shallowest) - not promoted");
                    continue;
                }

                if (m_crossTied.Contains(method.Name))
                {
                    result.Append($"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' promotion is AMBIGUOUS with an embed of another package at the same depth (Go promotes it from neither) - not promoted");
                    continue;
                }

                // An embedded interface's method takes the name where it lies shallower, and ties for it at the same depth:
                // `struct{ C; Decoder }`, C with a Decode, has none in Go. The forwarder was minted all the same, so an
                // assertion, reflect and fmt found C's; beside a shallower interface, reflect called the deeper one.
                // An unexported method of another package's interface ranks among that package's alone.
                if (((method.IsPromotedFromInterface && m_foreignInterfaceMethods.TryGetValue(method.ProjectedGoName, out (int depth, int count) fromInterface)) ||
                     m_interfaceMethods.TryGetValue(method.ProjectedGoName, out fromInterface)) &&
                    promotedMethodDepths.TryGetValue(method.Name, out (int depth, int count) fromStruct) && fromInterface.depth <= fromStruct.depth)
                {
                    result.Append(fromInterface.depth < fromStruct.depth
                        ? $"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' is SHADOWED by an embedded interface's '{method.Name}' at depth {fromInterface.depth} (Go takes the shallowest) - not promoted"
                        : $"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' promotion is AMBIGUOUS with an embedded interface's '{method.Name}' at the same depth (Go promotes it from neither) - not promoted");
                    continue;
                }

                if (promotedMethodDepths.TryGetValue(method.Name, out (int depth, int count) methodDepth) && FieldOutranks(method.Name, methodDepth.depth) is not false)
                {
                    result.Append(m_fieldDepths.TryGetValue(FieldKey(method.Name), out int hidingField) && hidingField <= methodDepth.depth
                        ? $"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' is HIDDEN by a field '{method.Name}' at depth {hidingField} (Go selects the field, or nothing at a tie) - not promoted"
                        : $"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' may be HIDDEN by a field of another package's struct at a depth go2cs-gen cannot read - refused (GO2CS0003)");

                    continue;
                }

                if (embedMethodDepths[embedIndex].TryGetValue(method.Name, out (int depth, int count) reached) &&
                    promotedMethodDepths.TryGetValue(method.Name, out (int depth, int count) shallowest))
                {
                    if (reached.depth > shallowest.depth)
                    {
                        result.Append($"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' is SHADOWED by a shallower '{method.Name}' through another embed (Go takes the shallowest) - not promoted");
                        continue;
                    }

                    if (reached.count > 1)
                    {
                        result.Append($"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' is AMBIGUOUS inside the embed itself (Go promotes it to neither) - not promoted");
                        continue;
                    }

                    if (shallowest.count > 1)
                    {
                        result.Append($"\r\n    // '{GetSimpleName(promotedStructType)}.{method.Name}' promotion is AMBIGUOUS across embeds (Go requires the qualified selector) - not promoted");
                        continue;
                    }
                }

                // Add ref extension method
                string methodScope = Scope ?? "public";

                // Downgrade a public forwarder whose return type is LESS accessible than public
                // (CS0051: a public method cannot expose an internal return type). The name-based
                // GetScope heuristic treats every Go-lowercase-named type as unexported — but golib
                // builtins (@string, error, bool, nint, …) are PUBLIC C# types, so a promoted method
                // returning one (testing.common.Name → @string) was wrongly made internal and thus
                // invisible cross-assembly. For a DIRECT UNEXPORTED VALUE embed — the only promotion
                // the converter reaches cross-package as a bare `Ꮡt.M()` (b8764925a dropped the
                // inaccessible `.of(T.Ꮡ<embed>)` descent there), where an internal forwarder lets a
                // same-named FOREIGN extension win (flag.Name → CS1929) — trust the return type's
                // ACTUAL accessibility so a public-but-lowercase return keeps the forwarder public.
                // Every other promotion keeps the conservative name heuristic (no golden/compile churn).
                //
                // The VALUE-EMBED BOX SHIM takes the accurate test for the same reason, and it is the
                // stronger case: that shim EXISTS to be reachable across assemblies (it performs a
                // descent the caller cannot spell), so emitting it `internal` defeats its own purpose.
                // The name heuristic gets more than lowercase builtins wrong — a TUPLE return reduces
                // under GetSimpleName to its last dotted segment, `error)`, which reads unexported for
                // every multi-return Go method. archive/zip is the reached case: `Open`, promoted from
                // ReadCloser's exported `Reader` embed, returns `(io.fs.File, error)` and was emitted
                // internal, so the test assembly's own ReadCloser→fs.FS adapter could not bind it
                // (CS1929, and the whole package build-blocked behind it).
                //
                // AN EXPORTED METHOD takes the accurate test whatever the embed's kind. Go's rule is that the
                // METHOD NAME decides visibility: an exported method of an exported struct is exported whatever
                // its return type is called. The only demotion C# requires is CS0050, a return type that is not
                // public, and that is the symbols' question and never the spelling's. The reached case is an
                // exported struct that embeds an exported struct BY VALUE, neither of the two rescued kinds
                // above: a package's ExportsOrImports embeds its JSONValue, whose AsString() returns `@string`,
                // and 10 of that package's 12 forwarders were internal (CS1929 at each of the importer's eleven
                // calls). The answer read is ReturnTypeIsGoPublic, which also reads a hand-written Go type that
                // is declared with no modifier as go2cs-gen will declare it: such a `Node` reads private while a
                // generator runs, and `(ж<Node>, error)` ends in a lowercase name. An unexported method's
                // forwarder keeps the rule above.
                //
                // A GENERIC embed's flags describe the DECLARATION's signature, whose type parameters read
                // public, while the forwarder is written over the embed's type ARGUMENTS, held here as text.
                // Each rescue is taken only when each argument's name reads exported, so a forwarder over
                // `Base<hidden>` is not made public over `hidden` (CS0050). That holds for the value-embed rescue
                // too, which a generic value embed reaches (IsPlainValueHop). An argument whose
                // name does not read exported is asked for its declaration (IsPublicTypeArgument), as a return type is.
                bool typeArgumentsPublic = typeArgMap.Values.All(argument => GetScope(GetSimpleName(argument)) == "public" || IsPublicTypeArgument(argument));
                bool exportedMethod = GetStampedScope(method.GoName, GetSimpleName(method.Name)) == "public" && typeArgumentsPublic;

                if (method.ReturnType != "void")
                {
                    bool returnTypeIsPublic = GetScope(GetSimpleName(method.ReturnType)) == "public" ||
                        ((directEmbedIsUnexportedValue || method.IsValueEmbedBoxRecv) && method.ReturnTypeIsPublic && typeArgumentsPublic) ||
                        (exportedMethod && method.ReturnTypeIsGoPublic);

                    if (!returnTypeIsPublic)
                        methodScope = "internal";
                }

                // The PARAMETER-side twin of the return-type downgrade above (W3a's promoted-member-
                // forwarding site, docs/phase4/DESIGN-w3a-wrapper-scaffolding.md's own arc). A VOID-
                // returning promoted method skips the check above entirely, but its own parameters
                // can equally reference an unexported type the forwarder must not expose as public —
                // runtime's white-box `AddrRanges` embeds the unexported `addrRanges`, whose promoted
                // `cloneInto(*addrRanges)` takes an `*addrRanges` argument (CS0051). UNLIKE the
                // return-type check, the semantic answer rescues UNCONDITIONALLY here: this check is
                // new, so there is no legacy internal emission to preserve, and gating the rescue on
                // embed kind demoted Go-public promotions whose rescue flags no path sets — an
                // EXPORTED value embed's box-recv method harvested from METADATA carries neither
                // directEmbedIsUnexportedValue nor IsValueEmbedBoxRecv, so sync.WaitGroup's promoted
                // Add(nint) through an embedding struct went internal and every cross-assembly
                // consumer lost it (CS1929 — PromotedEmbedUser, and net's TCPConn.Read/Write via the
                // same shape's unexported-embed twin). Go's rule is that the METHOD NAME decides
                // visibility; the only legitimate demotion is CS0051 avoidance, which is exactly
                // "semantic says a non-receiver parameter type is not public".
                // method.Parameters[0] is the receiver (Skip(1), matching typedParams below);
                // ParametersArePublic excludes it at both harvest sites (extension-shaped symbols
                // carry it in Parameters[0], instance symbols never did).
                // An exported method's parameters are read as its return type is above (ParametersAreGoPublic).
                if (methodScope == "public")
                {
                    bool parametersArePublic = method.Parameters.Skip(1).All(param => GetScope(GetSimpleName(param.type)) == "public") ||
                        method.ParametersArePublic ||
                        (exportedMethod && method.ParametersAreGoPublic);

                    if (!parametersArePublic)
                        methodScope = "internal";
                }
                // The shim mirrors the SOURCE receiver kind: a by-value method stays by-value
                // so an RVALUE receiver binds (reflect v.Elem().kind() - CS1510 on forced ref).
                string recvMod = method.IsRefRecv ? "ref " : "";

                // Substituted return + parameter types (identity map for a non-generic embed).
                string returnType = SubstituteTypeParameters(method.ReturnType, typeArgMap);
                string typedParams = string.Join(", ", method.Parameters.Skip(1).Select(param => $"{SubstituteTypeParameters(param.type, typeArgMap)} {param.name}"));

                // A GENERIC enclosing struct promotes its embed's methods as GENERIC extension methods
                // carrying the struct's OWN type parameters — `wrapped<T>` embedding `tag<T>` emits
                // `static T show<T>(this wrapped<T> target)`, else the `T` in the receiver/return is an
                // undefined type name (CS0246). A NON-generic enclosing struct (p256Curve, whose embed
                // is a CONCRETE instantiation with the type argument already substituted in) carries
                // none, keeping the plain forwarder.
                int structTypeParamStart = StructName.IndexOf('<');
                string methodTypeParams = structTypeParamStart >= 0 ? StructName[structTypeParamStart..] : "";

                // A box-receiver (direct-ж) method promoted through an UNEXPORTED VALUE embed cannot use
                // the value hop `target.<embed>` (a value, not a ж<T> — CS1929). Emit a single PUBLIC box
                // shim that descends through the embed's box-field accessor exactly as the in-package
                // caller renders it inline: `M(this ж<T> Ꮡtarget) => Ꮡtarget.of(T.Ꮡ<embed>).M(args)`. The
                // `Ꮡ<embed>` accessor is `internal` (matching the unexported embed) but reachable from this
                // shim's own assembly, so a FOREIGN caller reaches the exported promoted method by the
                // plain `t.M(…)` call the converter now emits cross-package. No `this ref T` overload — a
                // box receiver cannot bind on a value. A GENERIC enclosing struct takes the shim too, generic
                // over the struct's own parameters as its other forwarders are: `Store<T>(this ж<LastSuccess<T>>
                // Ꮡtarget, Value<T> valʗp) => Ꮡtarget.of(LastSuccess<T>.ᏑAtomic).Store(valʗp)` names the
                // accessor of the struct's instantiation at T (k8s.io/kube-openapi's LastSuccess[T], which takes
                // Store from its embedded Atomic[T]). It once fell through, and *LastSuccess[T] lacked a method Go
                // gives it: no adapter could forward it, and no type assertion found it.
                // The shim scope is the shared `methodScope` (the STRUCT's exportedness, downgraded for a
                // non-public return type) — an unexported enclosing struct (context's `afterFuncCtx`,
                // reflect's `structTypeUncommon`) has an internal receiver `ж<T>`, so a `public` shim there
                // is CS0051. So the shim is public only for an EXPORTED method on an EXPORTED struct
                // returning void/public — exactly the reachable-cross-package case
                // (testing.T.Errorf/Helper/Logf).
                //
                // ⚠ NOT gated on the METHOD's exportedness, for the same reason the harvest above is not
                // gated on the EMBED's. It was, on the reasoning that "an unexported method is never
                // reachable across packages, so it needs no shim and its in-package callers keep the
                // inline descent" — true of the CALL SITES the converter emits, and false of the METHOD
                // SET. Go puts a value embed's pointer-receiver methods in the outer type's pointer
                // method set whatever their case, and go2cs reconstructs that set at run time by reading
                // these EMITTED extension methods (GetGoMethodSetCandidates), so an unemitted promotion is
                // an ABSENT Go method — invisible to StructurallyImplements, to AdapterBinder, and to
                // every type assert and type switch built on them. `net`'s writev fast path is the
                // measured case: `*TCPConn` promotes the unexported `writeBuffers` from its embedded
                // `conn`, `Buffers.WriteTo` reaches it ONLY through `w.(buffersWriter)` — an unexported
                // SAME-PACKAGE interface, so no `GoImplement` record exists or is needed — and with the
                // promotion unemitted the assertion missed, the per-chunk fallback ran, and
                // `TestBuffers_WriteTo` failed nine verdicts with `write calls = 0; want 1` rather than
                // any compile error. An unexported method's shim is emitted `internal`, which is what
                // keeps it off the public surface while leaving it inside the method set the run-time
                // probe reads (an internal extension method is resolved through NonPublic binding flags,
                // exactly as the converter's own `internal static M(this ж<T> …)` primaries are).
                // Guarded by the UnexportedIfaceDynamicAssert behavioral test.
                if (method.IsValueEmbedBoxRecv)
                {
                    // ONE view of the receiver. A method declared deeper than the direct embed was once
                    // reached through the direct embed's own shim, which descends a level and recurses:
                    // `Ꮡt.of(T.ᏑB).M()` → `Ꮡb.of(B.ᏑC).M()` → `Ꮡc.of(C.ᏑD).M()`, one view minted and kept per
                    // level (TS perf item 1b: six per node in LeftHandSideExpressionBase.AsNode). This struct
                    // already carries the promoted accessor reference for the field that holds the declaring
                    // type (`T.ᏑD`, a ref to `instance.B.D`), and golib resolves that view's Go offset by the
                    // field's NAME, so `Ꮡt.of(T.ᏑD).M()` is the same Go pointer in one step. Named only where
                    // the accessor reference loop above emits it: unshadowed, unambiguous at its depth, and
                    // not a zero-size shared slot.
                    string embedBox = method.PromotedDepth > 1 && method.ViaField is { } deepField && EmitsPromotedFieldReference(promotedStructType, promotedMemberName, deepField, method.PromotedDepth - 1)
                        ? GetUnsanitizedIdentifier(PromotedName(deepField))
                        : GetUnsanitizedIdentifier(promotedMemberName);
                    string shimScope = GetStampedScope(method.GoName, GetSimpleName(method.Name)) == "public" ? methodScope : "internal";
                    string shimReceiver = ReceiverName(method.Parameters);

                    m_promotedForwarders++;
                    result.Append($"\r\n    {GoNameStamp(method)}{PromotedMark(promotedMethodNames[method.Name], method)}{shimScope} static {returnType} {method.Name}{methodTypeParams}(this {PointerPrefix}<{QualifiedStructName}> {AddressPrefix}{shimReceiver}");

                    if (method.Parameters.Length > 1)
                    {
                        result.Append(", ");
                        result.Append(typedParams);
                    }

                    result.Append($"){structConstraints} => {AddressPrefix}{shimReceiver}.of({QualifiedStructName}.{AddressPrefix}{embedBox}).{method.Name}(");
                    result.Append(string.Join(", ", method.Parameters.Skip(1).Select(ArgumentName)));
                    result.Append(");");

                    continue;
                }

                // A value-receiver method binds on the embed's deref'd value (`target.<embed>.Value` —
                // GetSimpleName appends `.Value` for a pointer embed); a BOX-receiver primary (`this ж<T>`)
                // binds on the box hop itself (`target.<embed>`), so drop the `.Value` for it. EmbedHop
                // reduces a GENERIC embed's hop to the bare property name (`nistCurve<…>` → `nistCurve`) —
                // the emitted accessor is not itself generic (a no-op for a non-generic embed's hop).
                string embedAccess = EmbedHop(promotedStructType, promotedMemberName);

                if (method.IsBoxRecv && embedAccess.EndsWith(".Value", StringComparison.Ordinal))
                    embedAccess = embedAccess[..^".Value".Length];
                else if (method.IsRefRecv && promotedMethodNames[method.Name] == 1)
                    embedAccess = PointerReceiverHop(promotedStructType, promotedMemberName);

                // Go's method-set rule for the `this ref` forwarder of a promoted POINTER-receiver
                // method. Through VALUE embeds only, the method is in the enclosing type's pointer set
                // alone, so the forwarder says so with [GoRecv] — exactly what its source carries —
                // and the run-time method set (GetGoMethodSetCandidates) leaves it out of the value
                // set. Unmarked, it once read as a VALUE-receiver method: reflect counted a method Go
                // does not have and an interface assertion Go rejects succeeded. Through a POINTER
                // embed the method IS in the value set, so that forwarder is
                // marked [GoCopyBound] and golib binds it through a copy of the receiver
                // (TypeExtensions.IsCopyBoundReceiver): a by-ref receiver is otherwise read as a
                // pointer-set method, since converted code no longer writes [GoRecv]
                // (docs/PLAN-marker-comment-parity.md, 5.1). The pointer forwarder below is the form
                // every pointer-set consumer binds, in both cases.
                string goRecv = !method.IsRefRecv ? "" : method.PathHasPointer ? "[global::go.GoCopyBound] " : "[global::go.GoRecv] ";
                string receiver = ReceiverName(method.Parameters);

                m_promotedForwarders++;
                result.Append($"\r\n    {GoNameStamp(method)}{PromotedMark(promotedMethodNames[method.Name], method)}{goRecv}{methodScope} static {returnType} {method.Name}{methodTypeParams}(this {recvMod}{QualifiedStructName} {receiver}");

                if (method.Parameters.Length > 1)
                {
                    result.Append(", ");
                    result.Append(typedParams);
                }

                // A POINTER-receiver method promoted through an embed that is one of THIS struct's readonly zero-size
                // fields (the zero-size layout arc stamps a zero-size embed readonly: its one C# byte overlays the
                // neighbour) cannot take its `ref` receiver from the field (CS0192). It takes it from the embed's
                // accessor, which answers the shared per-type zero-size slot: a zero-size value has no bytes, so a
                // write through it changes nothing Go could observe, and Go leaves a zero-size value's address
                // unspecified. json-iterator's `int32Any struct{ baseAny; val int32 }` with methods on *baseAny; the
                // noCopy pattern. A deeper method reaches its own embed's forwarder, which applies this same rule.
                string embedReceiver = EmbedReceiver(method, QualifiedStructName, receiver, promotedMemberName, embedAccess);

                result.Append($"){structConstraints} => {embedReceiver}.{method.Name}(");
                result.Append(string.Join(", ", method.Parameters.Skip(1).Select(ArgumentName)));
                result.Append(");");

                // Add pointer extension method
                result.Append($"\r\n    {GoNameStamp(method)}{CallerFrameMark(method)}{methodScope} static {returnType} {method.Name}{methodTypeParams}(this {PointerPrefix}<{QualifiedStructName}> {AddressPrefix}{receiver}");

                if (method.Parameters.Length > 1)
                {
                    result.Append(", ");
                    result.Append(typedParams);
                }

                result.Append($"){structConstraints}\r\n");
                result.Append("    {\r\n");
                result.Append($"        ref var {receiver} = ref {AddressPrefix}{receiver}.Value;\r\n");
                result.Append($"        {(method.ReturnType == "void" ? "" : "return ")}{receiver}.{method.Name}(");
                result.Append(string.Join(", ", method.Parameters.Skip(1).Select(ArgumentName)));
                result.Append(");\r\n");
                result.Append("    }");
            }
        }

        return result.ToString();
    }

    // The receiver a forwarder calls the promoted method on: the embed's field, or, for a pointer-receiver method of a
    // readonly zero-size embed, the embed's accessor (the rule is stated at PromotedStructReceivers' forwarder). Another
    // package's embed takes the same rule in the sibling class (EmitCrossPackage): the option adapters of
    // google.golang.org/api, `struct{ internaloption.EmbeddableAdapter; useJSON bool }`, were CS0192.
    private string EmbedReceiver(MethodInfo method, string structName, string receiver, string promotedMemberName, string embedAccess) =>
        method.IsRefRecv && ReadOnlyZeroSizeMembers.Contains(promotedMemberName)
            ? $"{structName}.{AddressPrefix}{GetUnsanitizedIdentifier(promotedMemberName)}(ref {receiver})"
            : $"{receiver}.{embedAccess}";

    // EmbedHop renders the `target.<embed>` hop every promoted accessor / forwarder descends
    // through. It is the embed's DECLARED member name — NOT the embed TYPE's simple name, which the
    // two only coincidentally share: the converter Δ-renames an embedded field whose derived name
    // equals the ENCLOSING struct's own name (io_test's `type Buffer struct{ bytes.Buffer }` →
    // member `ΔBuffer`, CS0542), and a hop still spelled `Buffer` then binds the enclosing TYPE
    // instead of the member — CS0120 on every promoted field accessor, CS1061 on every `Ꮡ`
    // reference and forwarder. A POINTER embed keeps the `.Value` deref GetSimpleName appends to
    // its `ж<T>` box form; a GENERIC embed's declared member never carries type arguments (the
    // converter strips them), so StripGenericTypeArguments keeps a generic embed's simple name
    // comparable against the `.Value` suffix this test is really asking about.
    // A hop that opens a property ACCESSOR body: inside one, a bare `field` is C# 14's contextual backing-field
    // keyword, so `=> ref field.name` reads as an auto-property returning by ref (CS8145; cbor embeds a struct
    // named `field`). `@field` names the member.
    private static string AccessorHop(string hop) =>
        hop == "field" || hop.StartsWith("field.", StringComparison.Ordinal) ? $"@{hop}" : hop;

    private static string EmbedHop(string promotedStructType, string memberName) =>
        IsPointerHop(promotedStructType) ? $"{memberName}.Value" : memberName;

    // The hop to a pointer-receiver method the embedded type itself declares. Go passes the embedded pointer to it as it
    // is, nil or not, and a method that never reads its receiver runs (`service{ *Logger }` with no logger set). So a
    // pointer embed binds a null ref there, as ReceiverMethodTemplate's bridge does, and the method's first read of the
    // receiver panics. A method declared further down is reached through a field of the embedded struct, and a value
    // receiver is a copy of it: Go reads the pointer for both, which is EmbedHop's `.Value`.
    private static string PointerReceiverHop(string promotedStructType, string memberName) =>
        IsPointerHop(promotedStructType) ? $"{memberName}.DerefOrNull()" : memberName;

    // Whether an embed is a POINTER embed, read off its declared type: the box form's simple name
    // carries the `.Value` deref. The ONE statement of that test — EmbedHop renders the hop from it
    // and the promoted-method collection folds it down the embed path (MethodInfo.PathHasPointer) —
    // so the hop a forwarder spells and the method set it is placed in cannot disagree.
    //
    // Read off the box itself (UnboxedEmbedType), not off GetSimpleName's `.Value` suffix: for a GENERIC
    // pointer embed that suffix follows the type arguments (`canonMap<T>.Value`), and stripping the
    // arguments cut it away too, so Go 1.26 unique's `*canonMap[T]` read as a VALUE embed and every
    // promotion through it skipped the deref (handle.cs:49,52 and uniqueMap<T>'s accessors).
    private static bool IsPointerHop(string embedTypeName) =>
        !ReferenceEquals(UnboxedEmbedType(embedTypeName), embedTypeName);

    // A plain VALUE embed: not a pointer embed (`ж<…>`). A GENERIC value embed is one too (`Atomic<T>` in
    // k8s.io/kube-openapi's `LastSuccess[T]`): the descent shim goes through the ENCLOSING struct's box-field
    // accessor (`LastSuccess<T>.ᏑAtomic`), which every embed has, generic or not. Read as a '<' test, a generic
    // value embed's pointer-receiver methods were promoted by no walk, and the outer pointer lacked them.
    private static bool IsPlainValueHop(string embedTypeName) =>
        !IsPointerHop(embedTypeName);

    // The embed's type with its pointer box removed -- `global::go.ж<global::go.p.canonMap<T>>` (or the
    // short `ж<canonMap<T>>`) to `global::go.p.canonMap<T>` -- and the SAME string instance for a value
    // embed. Only a box at the top level counts: a value embed whose type ARGUMENT is a box
    // (`nistCurve<ж<Point>>`) is a value embed.
    private static string UnboxedEmbedType(string embedTypeName)
    {
        string bare = embedTypeName.StartsWith("global::", StringComparison.Ordinal) ? embedTypeName["global::".Length..] : embedTypeName;

        if (bare.StartsWith("go.", StringComparison.Ordinal))
            bare = bare["go.".Length..];

        return bare.StartsWith($"{PointerPrefix}<", StringComparison.Ordinal) && bare.EndsWith(">", StringComparison.Ordinal)
            ? bare[(PointerPrefix.Length + 1)..^1]
            : embedTypeName;
    }

    private string? m_enclosingGoPackage;
    private bool m_enclosingGoPackageResolved;

    // The Go package identity of the ENCLOSING struct's containing package class (GetGoPackageIdentity) — the
    // identity that survives the `-tests` reference model's assembly split (net_package and net_internal_test_package
    // both carry [GoPackage("net")] in one namespace; the external-test class carries [GoPackage("net_test")], a
    // DIFFERENT Go package, exactly as Go defines it). Null when the struct or its container cannot be resolved, which
    // every consumer reads as "not the same package" — the conservative, pre-existing behavior.
    private string? EnclosingGoPackageIdentity
    {
        get
        {
            if (m_enclosingGoPackageResolved)
                return m_enclosingGoPackage;

            m_enclosingGoPackageResolved = true;
            m_enclosingGoPackage = GetGoPackageIdentity(Context.Compilation.FindTypeSymbol(FullyQualifiedStructType)?.ContainingType);

            return m_enclosingGoPackage;
        }
    }

    // Reads the Go package identity off a package class symbol (source or metadata), or null when the class carries no
    // [GoPackage("…")] (hand-written classes outside the conversion model). The identity is the package NAME and its
    // import path: the converter's verbatim ImportPath stamp where it wrote one, else the class's namespace, which
    // spells the path wherever no stamp was needed. The name alone is not an identity: Go packages share names freely
    // (k8s.io/api/rbac/v1 and k8s.io/apimachinery/pkg/apis/meta/v1 are both `package v1`, and rbac's Role embeds meta's
    // ObjectMeta), and a cross-package embed read as same-package mints its forwarders without the embed's namespace
    // using, so every one is CS1929. The `-tests` white-box class keeps its production package's name, namespace and
    // stamp, so it stays the same package.
    internal static string? GetGoPackageIdentity(INamedTypeSymbol? packageClass)
    {
        AttributeData? stamp = packageClass?.GetAttributes().FirstOrDefault(attribute => attribute.AttributeClass is
        {
            Name: "GoPackageAttribute",
            ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true }
        });

        if (stamp?.ConstructorArguments.FirstOrDefault().Value is not string name)
            return null;

        string? importPath = stamp.NamedArguments.FirstOrDefault(argument => argument.Key == "ImportPath").Value.Value as string;

        return $"{name}|{importPath ?? packageClass!.ContainingNamespace.ToDisplayString()}";
    }

    // Go's promotion rule for a member read from METADATA, projected through what the compiler
    // already knows: the member must be accessible to THIS compilation — IsSymbolAccessibleWithin
    // folds in the friend grant (InternalsVisibleTo) the `-tests` reference model mints — and it
    // must be either exported (public: what Go promotes across packages) or a member of the SAME
    // Go package as the embedding struct (what Go promotes within one, which the reference model
    // splits across two assemblies). Accessibility alone would over-promote: the friend grant
    // reaches the whole test assembly, external-test (`<pkg>_test`) classes included, where Go
    // itself promotes only exported members.
    private bool PromotesFromMetadata(ISymbol member, string? memberGoPackage)
    {
        if (!Context.Compilation.IsSymbolAccessibleWithin(member, Context.Compilation.Assembly))
            return false;

        return member.DeclaredAccessibility == Accessibility.Public ||
               (memberGoPackage is not null && memberGoPackage == EnclosingGoPackageIdentity);
    }

    // Whether a field of another assembly's struct ranks against this package's members of its name. Go selects by
    // name and depth, and an exported name is one name across packages, so an exported field ranks wherever the walk
    // finds it, behind an unexported embed too: in `struct{ lib.Hold; m1 }`, where Hold embeds lib's unexported hidden
    // and hidden holds `Elem int`, the field two levels down ties m1's Elem() two levels down and Go promotes neither.
    // PromotesFromMetadata's accessibility test is the wrong question here: hidden is internal, so its public Elem is
    // not accessible to this compilation, and the field was neither ranked nor floored (silent). An unexported name
    // is its package's own, so another package's `elem` hides nothing of this package's `elem`; across the -tests
    // seam the package is this Go package, and its unexported names rank.
    private bool RanksFromMetadata(ISymbol member, string? memberGoPackage)
    {
        return member.DeclaredAccessibility == Accessibility.Public ||
               (memberGoPackage is not null && memberGoPackage == EnclosingGoPackageIdentity);
    }

    // METADATA sibling of the syntax method harvests (GetExtensionMethods /
    // GetBoxReceiverExtensionMethods), for an embedded struct whose SOURCE this compilation cannot
    // see. A converted Go method is a static extension on the TYPE's containing package class, so
    // that class's metadata carries the full signatures; receivers split exactly as the syntax
    // side's do — `this T` / `this ref T` value forms versus the direct-ж box primary `this ж<T>`.
    //
    // SAME-GO-PACKAGE ONLY, by [GoPackage] identity: a genuine cross-package embed returns empty
    // and keeps the converter's explicit-hop call emission (convSelectorExpr's metadata-embed arm,
    // "a metadata embed promotes FIELDS only") — minting cross-package forwarders here would be a
    // corpus-wide generated-code change this deliberately is not. What it serves is the `-tests`
    // reference model's white-box shape: net's resolvConfTest embeds *resolverConfig, whose
    // init (box primary) and tryAcquireSema/releaseSema (pointer-receiver ref) live in the referenced
    // production assembly and are reachable through the friend grant, so Go's same-package
    // promotion must survive the assembly seam. Transitive promotion through the metadata type's
    // own embeds is not chased, matching the field scan's documented single-hop stance.
    private (List<MethodInfo> valueMethods, List<MethodInfo> boxMethods) GetMetadataPromotedMethods(string embedTypeName)
    {
        List<MethodInfo> valueMethods = [];
        List<MethodInfo> boxMethods = [];

        // An embedded defined FUNC type is a delegate, which has no struct declaration in any compilation, so its
        // methods are always read here, from its package class's symbols: Go promotes them like any embed's
        // (mongo-driver's decodeAdapter embeds ValueDecoderFunc; go-redis's Client embeds cmdable, whose methods are
        // its whole command set). The type's own package or another's, the receiver split is the same.
        INamedTypeSymbol? embedType = Context.FindUnderlyingStructSymbol(embedTypeName) ?? Context.FindEmbeddedDelegateSymbol(embedTypeName);

        if (embedType?.ContainingType is not INamedTypeSymbol packageClass)
            return (valueMethods, boxMethods);

        string? embedGoPackage = GetGoPackageIdentity(packageClass);

        if (embedGoPackage is null)
            return (valueMethods, boxMethods);

        // An embed of ANOTHER Go package contributes too: Go promotes its exported methods, and
        // the run-time method set is read from emitted extension methods, so an unminted promotion
        // is a method the type does not have (`struct{ time.Time }` had none of Time's methods).
        // Its methods are marked IsCrossPackage, which routes their forwarders to the sibling class.
        bool crossPackage = embedGoPackage != EnclosingGoPackageIdentity;

        // A method may share its name with a package FUNCTION: Go keeps them in different scopes (`LookupHost` and
        // `(*Resolver).LookupHost`). Forwarders were once minted INTO the package class, which the test class imports
        // with `using static`, and a same-named forwarder there shadowed every bare call of the function (net's
        // lookupCustomResolver embeds *Resolver: 54 CS1501 on `LookupHost(host)`), so such methods were skipped. Every
        // forwarder now goes to the struct's own holder class (`{pkg}ᴛ{Struct}ᴛpkg`), which nothing imports
        // `using static`: a bare call still finds the function, and a call through the struct binds the forwarder as an
        // extension. So nothing is skipped, and the method set holds what Go's does
        // (DESIGN-promoted-forwarder-placement §10). PromotedMetadataEmbedTests compiles both calls.

        // The embed's OWN cross-package forwarders live in its public sibling class
        // `{pkg}ᴛ{Struct}ᴛxpkg`, beside its package class in the embed's own assembly. A method
        // found there is a cross-package promotion whatever the embed's own package is, which is
        // how a promotion crosses two packages: Outer{B.Mid{A.Inner}} harvests A's methods from
        // B's sibling class for Mid.
        INamedTypeSymbol? siblingClass = packageClass.ContainingNamespace
            .GetTypeMembers(XpkgClassName(packageClass.Name, embedType.Name)).FirstOrDefault();

        // The lookup above answers with a generic type's DEFINITION; the instantiation the struct embeds is its
        // spelling, bound where the struct declares it.
        INamedTypeSymbol? instantiation = crossPackage && embedType.IsGenericType ? ResolveEmbedInstantiation(embedTypeName, embedType) : null;

        IEnumerable<(IMethodSymbol method, bool fromSibling)> candidateMethods = GoMethodHosts.PackageMethods(packageClass, embedType).Select(m => (m, false))
            .Concat(siblingClass?.GetMembers().OfType<IMethodSymbol>().Select(m => (m, true)) ?? []);

        foreach ((IMethodSymbol method, bool fromSibling) in candidateMethods)
        {
            // IsExtensionMethod keeps package-level FUNCTIONS out: a Go `func f(c resolverConfig)`
            // is an ordinary static whose first parameter merely has the embed's type — only the
            // `this`-marked receiver forms are Go METHODS.
            if (!method.IsStatic || !method.IsExtensionMethod || method.Parameters.Length == 0)
                continue;

            if (!Context.Compilation.IsSymbolAccessibleWithin(method, Context.Compilation.Assembly))
                continue;

            bool isCross = crossPackage || fromSibling;

            // A cross-package promotion carries EXPORTED Go names only, public in C#. Go promotes
            // an unexported method across packages too, but nothing outside its own package can
            // name it, and an interface carrying one is satisfiable only from that package
            // (UnexportedMethodPackageMatches), so it is unobservable here. The Go name is read
            // from its [GoName] stamp where it carries one (Δm is exported), else with the Δ marker and an `@` escape stripped.
            if (isCross && (method.DeclaredAccessibility != Accessibility.Public || !(GetGoNameStamp(method) is { } goName ? GetGoScope(goName) == "public" : IsGoExportedName(method.Name))))
                continue;

            IParameterSymbol receiver = method.Parameters[0];

            bool isBoxReceiver = receiver.Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } boxType &&
                                 SymbolEqualityComparer.Default.Equals(boxType.TypeArguments[0].OriginalDefinition, embedType.OriginalDefinition);

            if (!isBoxReceiver && !SymbolEqualityComparer.Default.Equals(receiver.Type.OriginalDefinition, embedType.OriginalDefinition))
                continue;

            // A cross-package embed that is a generic INSTANTIATION (`lib.Indexer[*Pod]`): the type's methods are
            // declared over its type PARAMETERS (`List<T>(this Indexer<T> r, …)` in its method holder), and the
            // forwarder is minted on a struct that has none, so the method is bound to the instantiation's
            // ARGUMENTS first. Its signature then names `ж<Pod>` where the declaration named `T`, spelled in
            // full, and its visibility is read off the types the forwarder will really name.
            // An instantiation the embed's spelling does not resolve to promotes nothing, as before.
            IMethodSymbol bound = method;

            if (isCross && embedType.IsGenericType)
            {
                ITypeSymbol receiverStruct = isBoxReceiver ? ((INamedTypeSymbol)receiver.Type).TypeArguments[0] : receiver.Type;

                if (instantiation is null || BindToInstantiation(method, receiverStruct, instantiation) is not { } constructed)
                    continue;

                bound = constructed;
            }
            else if (!isCross && embedType is { TypeKind: TypeKind.Delegate, IsGenericType: true })
            {
                // A Go method names its receiver's type parameters itself (`func (p Pipe[E]) Run(v E) E` on
                // `type Pipe[T any]`). Bound to the definition, its signature names the definition's, which the
                // enclosing struct's substitution is keyed by (GetEmbedTypeArgumentMap).
                bound = BindToInstantiation(method, isBoxReceiver ? ((INamedTypeSymbol)receiver.Type).TypeArguments[0] : receiver.Type, embedType.OriginalDefinition) ?? method;
            }

            // IsRefRecv comes from the RECEIVER's ref kind here — the shared symbol-based
            // GetMethodInfo sets it from ReturnsByRef, which serves its interface-member callers
            // but is the wrong question for an extension receiver. A method bound to an
            // instantiation has no type parameters left to declare.
            MethodInfo info = bound.GetMethodInfo() with { IsRefRecv = receiver.RefKind == RefKind.Ref };

            if (isCross && !ReferenceEquals(bound, method))
                info = info with { GenericTypes = "", TypeConstraints = [] };

            // ToParameterInfos drops a `params` variadic modifier; restore it for the same
            // reason the syntax harvest preserves it (a Go variadic promoted without `params`
            // rejects element-form calls — CS1929's shape).
            if (method.Parameters[^1].IsParams && info.Parameters.Length > 0)
                info.Parameters[^1] = ($"params {info.Parameters[^1].type}", info.Parameters[^1].name);

            // ToParameterInfos also drops a parameter's DEFAULT VALUE and its caller-info
            // ATTRIBUTES, and both are load-bearing for exactly the reason `params` is above.
            // A dropped default turns an N-argument call into an (N+1)-argument one, so the
            // promoted forwarder stops binding and every ΔValue-receiver call site fails CS1929
            // -- the forwarder is generated, so the break surfaces in the CONSUMER, pointing away
            // from the embed. A dropped [CallerMemberName] is worse because it is SILENT: the
            // forwarder still compiles and still captures a name, but it captures the FORWARDER's
            // caller correctly only when the attribute rides along; without it the parameter falls
            // back to its default and the captured name is lost with no diagnostic anywhere.
            for (int i = 1; i < info.Parameters.Length && i < method.Parameters.Length; i++)
            {
                IParameterSymbol p = method.Parameters[i];
                string type = info.Parameters[i].type;

                foreach (AttributeData attr in p.GetAttributes())
                {
                    string? attrName = attr.AttributeClass?.ToDisplayString();
                    if (attrName is "System.Runtime.CompilerServices.CallerMemberNameAttribute" or
                                    "System.Runtime.CompilerServices.CallerFilePathAttribute" or
                                    "System.Runtime.CompilerServices.CallerLineNumberAttribute" or
                                    "System.Runtime.CompilerServices.CallerArgumentExpressionAttribute")
                    {
                        type = $"[global::{attrName}] {type}";
                    }
                }

                string name = info.Parameters[i].name;

                if (p.HasExplicitDefaultValue)
                {
                    object? dv = p.ExplicitDefaultValue;
                    string literal = dv switch
                    {
                        null => p.Type.IsValueType ? "default" : "null",
                        // Escaped by hand: Roslyn's SymbolDisplay does not resolve here (the name binds
                        // as a namespace under this file's usings), and the cases a promoted default
                        // can take are few and closed.
                        string sv => "@\"" + sv.Replace("\"", "\"\"") + "\"",
                        char cv => "(char)" + ((int)cv).ToString(System.Globalization.CultureInfo.InvariantCulture),
                        bool bv => bv ? "true" : "false",
                        _ => System.Convert.ToString(dv, System.Globalization.CultureInfo.InvariantCulture) ?? "default"
                    };
                    name = $"{name} = {literal}";
                }

                info.Parameters[i] = (type, name);
            }

            (isBoxReceiver ? boxMethods : valueMethods).Add(info with { IsCrossPackage = isCross, HostNamespace = method.ContainingType?.ContainingNamespace?.ToDisplayString() });
        }

        // ONE Go method, TWO metadata members: a pointer-receiver method's `this ref T` form is
        // compiled beside the pointer twin RecvGenerator emits for it (`M(this ж<T>)`,
        // [GeneratedCode]), and a POINTER embed harvests both lists -- so the count pass saw the name
        // twice at one depth, read it as ANNIHILATED inside the embed, and emitted no forwarder at all.
        // net's linux test build: resolvConfTest's promoted tryAcquireSema/releaseSema were CS1929
        // while init (a box primary with no value form) promoted. A Go type has at most one method per
        // name, so the value form stands for the method and its twin is dropped here, before either
        // pass reads the lists. The syntax harvest never sees a twin (it is generated into the OTHER
        // assembly), which is why only this seam had the fault.
        HashSet<string> valueMethodNames = new(valueMethods.Select(method => method.Name), StringComparer.Ordinal);
        boxMethods.RemoveAll(method => valueMethodNames.Contains(method.Name));

        return (valueMethods, boxMethods);
    }

    // The instantiation a generic embed's spelling names (`global::go.go.embedgenlib.lib_package.Indexer<ж<Pod>>`),
    // bound as a type inside the enclosing struct's own body, where the converter wrote it, so a type argument
    // spelled by its bare name in the struct's package (`Pod`) binds as it does there. Null when the spelling does
    // not bind to an instantiation of the definition the embed was found as.
    private INamedTypeSymbol? ResolveEmbedInstantiation(string embedTypeName, INamedTypeSymbol definition) =>
        BindEmbedSpelling(embedTypeName) is { } named && SymbolEqualityComparer.Default.Equals(named.OriginalDefinition, definition.OriginalDefinition) &&
        !SymbolEqualityComparer.Default.Equals(named, named.OriginalDefinition)
            ? named
            : null;

    // An embed's spelling, pointer box removed, bound as a type inside the enclosing struct's own body. Null when it
    // does not bind there, or binds to an error type.
    private INamedTypeSymbol? BindEmbedSpelling(string embedTypeName) =>
        BindSpelling(embedTypeName) as INamedTypeSymbol;

    // The same for any spelling, a type parameter of the enclosing struct included.
    private ITypeSymbol? BindSpelling(string embedTypeName)
    {
        (StructDeclarationSyntax? root, Compilation? compilation) = Context.GetStructDeclaration(FullyQualifiedStructType);

        if (root is null || compilation is null || !compilation.ContainsSyntaxTree(root.SyntaxTree))
            return null;

        TypeSyntax spelling = SyntaxFactory.ParseTypeName(UnboxedEmbedType(embedTypeName));
        SemanticModel model = compilation.GetSemanticModel(root.SyntaxTree);
        ITypeSymbol? bound = model.GetSpeculativeTypeInfo(root.OpenBraceToken.Span.End, spelling, SpeculativeBindingOption.BindAsTypeOrNamespace).Type;

        return bound is { TypeKind: not TypeKind.Error } ? bound : null;
    }

    // Whether a type argument's DECLARATION is public. A name in lower case is no sign of an unexported type: `@string` and
    // `nint` are public, and so is the witness of another package's element type (`modelsꓸBranchжHasIDΔshape`). Read by the
    // name alone, lazygit's BranchesContext promoted GetItems as internal, and the package that calls it did not find it
    // (CS1929). A type parameter of the enclosing struct is public whatever its name: with `type Typed[object any] struct
    // { Funcs[object] }`, controller-runtime's predicates promoted Create as internal. An argument that does not bind keeps
    // the answer its name gave.
    private bool IsPublicTypeArgument(string typeArgument) =>
        BindSpelling(typeArgument) is { } bound && MethodSyntaxExtensions.IsEffectivelyPublicType(bound, goScope: true);

    // Binds a method of a generic type to one instantiation of it: each of the method's type parameters is the
    // receiver type's argument at some position (a Go method declares no type parameters of its own, so the
    // method holder's `List<T>(this Indexer<T> r)` takes exactly the type's), and it is replaced by the
    // instantiation's argument at that position. Null when the method's shape is not that one; a method with no
    // type parameters binds only when its receiver IS the instantiation (a hand-owned `this Box<int>` extension
    // is no method of `Box<string>`).
    private static IMethodSymbol? BindToInstantiation(IMethodSymbol method, ITypeSymbol receiverStruct, INamedTypeSymbol instantiation)
    {
        if (receiverStruct is not INamedTypeSymbol receiverType || receiverType.TypeArguments.Length != instantiation.TypeArguments.Length)
            return null;

        if (method.TypeParameters.Length == 0)
            return SymbolEqualityComparer.Default.Equals(receiverType, instantiation) ? method : null;

        ITypeSymbol[] arguments = new ITypeSymbol[method.TypeParameters.Length];

        for (int i = 0; i < method.TypeParameters.Length; i++)
        {
            int position = receiverType.TypeArguments.IndexOf(method.TypeParameters[i], 0, SymbolEqualityComparer.Default);

            if (position < 0)
                return null;

            arguments[i] = instantiation.TypeArguments[position];
        }

        return method.Construct(arguments);
    }

    // A recorded parameter carries its DEFAULT in the name slot (see the harvest below), because the
    // declaration emit is `$"{type} {name}"` and a default only has a legal position after the name.
    // The three CALL emits want the bare identifier, so they strip it here rather than each re-deriving
    // the split -- passing `method = ""` as an argument is a syntax error, and it would be produced at
    // three sites independently.
    private static string ArgumentName((string type, string name) parameter) =>
        MethodInfo.ParameterIdentifier(parameter.name);

    // ReceiverName is the name a promotion forwarder gives its receiver: `target`, unless the forwarded
    // method has a parameter of that name (or of its box form, `Ꮡtarget`) -- testify's suite.Suite
    // promotes `ErrorAs(err error, target any, ...)`. Sharing the name was CS0100, and worse than that:
    // inside the forwarder body `target` would bind whichever declaration C# resolved, not reliably the
    // receiver. A colliding name takes the converter's usual Δ prefix until it is free.
    private static string ReceiverName((string type, string name)[] parameters)
    {
        string name = "target";

        while (parameters.Skip(1).Select(ArgumentName).Any(param => param == name || param == $"{AddressPrefix}{name}"))
            name = $"Δ{name}";

        return name;
    }

    // ---------------------------------------------------------------------------------------------
    // Methods promoted through ANOTHER package's embed.
    //
    // Go promotes an embedded struct's exported methods whatever package declares it, and go2cs
    // reads a run-time method set off emitted extension methods, so each such promotion needs a
    // forwarder. They are minted into a SIBLING class, `{pkg}ᴛ{Struct}ᴛxpkg`, never into the
    // package class: there a forwarder named like a package-level var or function is CS0102. They
    // are kept apart from the same-package forwarders' class (`…ᴛpkg`, above) because a reader of
    // metadata tells the two by where they live. The run-time registry reads every static class's
    // extension methods, so the sibling's are found like any others.
    // ---------------------------------------------------------------------------------------------

    // The Go name of an emitted member: the Δ collision marker and an `@` keyword escape stripped.
    // A promoted method's forwarder carries the promoted method's [GoName] stamp, so the enclosing type's method set
    // reports the Go name (ΔFoo) where the marker rule would drop the leading Δ.
    private static string GoNameStamp(MethodInfo method) =>
        method.GoName is { } goName ? $"[global::go.GoName(\"{goName}\")] " : "";

    private static string GoName(string emitted)
    {
        string name = emitted.StartsWith("@", StringComparison.Ordinal) ? emitted[1..] : emitted;
        return name.StartsWith(ShadowVarMarker, StringComparison.Ordinal) ? name[ShadowVarMarker.Length..] : name;
    }

    internal static bool IsGoExportedName(string emitted) => GoName(emitted) is { Length: > 0 } n && char.IsUpper(n[0]);

    // The name of the sibling class holding a struct's cross-package forwarders, from the EMITTED
    // package-class stem (what precedes `_package`, so an internal-test `http` and an
    // external-test `http_test` differ) and the EMITTED struct name, lifted locals included
    // (`sizeTestsᴛ1`). The struct name may hold `ᴛ`; a package stem never does, so the first `ᴛ`
    // is the stem boundary and two structs cannot share a name.
    internal static string XpkgClassName(string packageClassName, string structName)
    {
        string pkg = packageClassName.EndsWith("_package", StringComparison.Ordinal) ? packageClassName[..^"_package".Length] : packageClassName;
        return $"{pkg}{TempVarMarker}{structName.TrimStart('@')}{TempVarMarker}xpkg";
    }

    private readonly StringBuilder m_xpkg = new();

    private Dictionary<string, int>? m_treeNameCounts;

    // G's uniqueness rule (i'): how many times each Go name occurs across the enclosing struct's WHOLE tree --
    // every method at any depth (syntax, and metadata including the embed's sibling-class forwarders), every
    // interface-embed provider ([GoEmbedded] interface fields, AllInterfaces), and every FIELD at any depth.
    private Dictionary<string, int> TreeNameCounts => m_treeNameCounts ??= BuildTreeNameCounts();

    // By name, the direct embed through which Go selects a method of another Go package's struct (CrossDeclaredWinners).
    private Dictionary<string, string> m_crossDeclaredWinners = new(StringComparer.Ordinal);

    // The names an embed of another Go package holds at the shallowest depth beside another occurrence: Go promotes them
    // from neither embed (CrossDeclaredWinners).
    private readonly HashSet<string> m_crossTied = new(StringComparer.Ordinal);

    // The exported method names Go promotes to this struct from no embed, since two of them hold it at the shallowest
    // depth, each with that depth. Such a name is no method of the struct, and it still hides a deeper one where another
    // struct embeds this one. Another assembly sees neither embed's method when both embeds are unexported, so the struct
    // says it, in a [GoAmbiguousPromotion] mark (TemplateFooter; read by GoMethodHosts.AmbiguousPromotions).
    private readonly List<(string name, int depth)> m_ambiguousPromotions = [];

    // By name, the shallowest depth of an embedded interface's method, and how many interfaces hold it there. The methods
    // of an interface the struct embeds sit at depth 1, and one more for each embed further down (CrossDeclaredWinners).
    private Dictionary<string, (int depth, int count)> m_interfaceMethods = new(StringComparer.Ordinal);

    // The unexported ones of another package's interfaces, which are no rivals of this package's methods.
    private readonly Dictionary<string, (int depth, int count)> m_foreignInterfaceMethods = new(StringComparer.Ordinal);

    // By name, the shallowest depth of a FIELD of that name: 0 for the struct's own, 1 for a direct embed's, and one more
    // for each embed further down (FieldsBelow). A field hides every method of its name deeper than it, and ties one at
    // its depth (CrossDeclaredWinners, FieldOutranks).
    private readonly Dictionary<string, int> m_fieldDepths = new(StringComparer.Ordinal);

    // By name, the shallowest depth a field whose depth go2cs-gen cannot read may sit at. Another package's struct
    // shows a field it promotes as an accessor property; where none of the fields below it that this assembly sees has
    // the name, the field lies below an embed this assembly cannot see, at least one level down (MetadataFieldsBelow).
    private readonly Dictionary<string, int> m_fieldFloors = new(StringComparer.Ordinal);

    // The names FieldOutranks could not rank, each reported once (GO2CS0003).
    private readonly HashSet<string> m_unrankedFields = new(StringComparer.Ordinal);

    // The key a field's or a method's name is ranked by: its C# spelling without the keyword escape.
    private static string FieldKey(string name) => name.TrimStart('@');

    private void RecordField(string name, int depth)
    {
        string key = FieldKey(name);

        if (!m_fieldDepths.TryGetValue(key, out int known) || depth < known)
            m_fieldDepths[key] = depth;
    }

    // Whether a field of name hides a method Go reaches at methodDepth, or ties it so that Go selects neither: true where
    // one does, false where none does, and null where a field whose depth go2cs-gen cannot read might, which is reported
    // as GO2CS0003 and the method not promoted. A field at or above the method decides it whatever else holds the name:
    // a deeper occurrence changes nothing, and a shallower one is a field too.
    private bool? FieldOutranks(string name, int methodDepth)
    {
        string key = FieldKey(name);

        if (m_fieldDepths.TryGetValue(key, out int depth) && depth <= methodDepth)
            return true;

        if (!m_fieldFloors.TryGetValue(key, out int floor) || floor > methodDepth)
            return false;

        if (m_unrankedFields.Add(key))
        {
            Context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, Location.None, $"'{NonGenericStructName}'",
                $"Go promotes the method '{name}' to '{NonGenericStructName}' from {methodDepth} level(s) down, and another package's struct below it " +
                $"holds a field '{name}' below an embed this assembly cannot see, at a depth go2cs-gen cannot read; Go selects the shallower, or " +
                $"neither at a tie. Declare '{name}' on '{NonGenericStructName}', calling the one Go selects, or nothing"));
        }

        return null;
    }

    // Every field below an embed, at the depth Go reaches it: the embed's own fields at depth, and each of its embeds'
    // one level further down, through every embed, value or pointer, of this package or another. A defined type over a
    // struct has that struct's fields as its own, at the same depth (PromotedStructDeclarations' collect, which this
    // walk follows). path is the walk's current path, copied at each step, so a type reached by two branches is walked
    // on both; it stops at a cycle and at a fixed depth.
    //
    // Only the struct's own fields and its direct embeds' were ranked: a field two levels down hid nothing, and
    // `struct{ U; in2 }`, with T.Elem() under U and `Elem int` under in2, promoted T.Elem where Go promotes neither.
    private void FieldsBelow(string typeName, int depth, HashSet<string> path, Dictionary<string, string> substitution)
    {
        if (depth > 32 || !path.Add(typeName))
            return;

        (StructDeclarationSyntax? decl, Compilation? comp) = Context.GetStructDeclaration(typeName);

        if (decl is null || comp is null)
        {
            if (Context.FindUnderlyingStructSymbol(typeName) is { } embed)
                MetadataFieldsBelow(embed, depth, new(SymbolEqualityComparer.Default));

            return;
        }

        if (comp == Context.Compilation && InheritedStructDefinition(decl) is { } definition)
        {
            string definedOver = SubstituteTypeParameters(definition, substitution);

            FieldsBelow(definedOver, depth, [.. path], GetEmbedTypeArgumentMap(definedOver));
            return;
        }

        foreach ((string declaredMemberType, string memberName, _, bool isEmbedded, _) in decl.GetStructMembers(comp, true))
        {
            RecordField(memberName, depth);

            if (!isEmbedded)
                continue;

            string memberType = SubstituteTypeParameters(declaredMemberType, substitution);

            FieldsBelow(memberType, depth + 1, [.. path], GetEmbedTypeArgumentMap(memberType));
        }
    }

    // The fields of another assembly's struct and of those below it, at the depth Go reaches each, as far as this
    // assembly sees them; returns every name found, Go-visible here or not. A field is ranked where its name is one
    // this package's names can collide with (RanksFromMetadata: exported, or of this Go package across the -tests
    // seam), whether or not this assembly may access it. An embed is a field with the Go embed mark, or the legacy
    // inline backing field (`ʗ<Embed>`), walked whether or not this package may name it, since an unexported embed's
    // exported fields promote in Go. An accessor property for a name nothing found below
    // holds is a field below an embed this assembly cannot see: its depth is unknown, one level down at the least.
    private HashSet<string> MetadataFieldsBelow(INamedTypeSymbol type, int depth, HashSet<INamedTypeSymbol> path)
    {
        HashSet<string> held = new(StringComparer.Ordinal);

        if (depth > 32 || !path.Add(type))
            return held;

        // A type defined over a struct has that struct's fields as its own, at the same depth (FieldsBelow). Its wrapper shows
        // them, and the ones they promote, as accessor properties alone.
        if (DefinedOver(type) is { } definedOver)
            return MetadataFieldsBelow(definedOver, depth, path);

        string? package = type.ContainingType is INamedTypeSymbol packageClass ? GetGoPackageIdentity(packageClass) : null;
        List<string> accessors = [];

        foreach (ISymbol member in type.GetMembers())
        {
            if (member.IsStatic || member.IsImplicitlyDeclared)
                continue;

            if (member is IPropertySymbol { ReturnsByRef: true, IsIndexer: false } property && !TwinFields.IsTwinProperty(property))
            {
                if (PromotesFromMetadata(property, package))
                    accessors.Add(FieldKey(property.Name));

                continue;
            }

            if (member is not IFieldSymbol fieldSymbol)
                continue;

            bool legacyInline = fieldSymbol.Name.StartsWith("ʗ", StringComparison.Ordinal);
            (string ownName, bool? twinExported) = TwinFields.NameOf(fieldSymbol);
            string name = FieldKey(legacyInline ? fieldSymbol.Name[1..] : ownName);

            held.Add(name);

            if (legacyInline || twinExported == true || RanksFromMetadata(fieldSymbol, package))
                RecordField(name, depth);

            if (!legacyInline && !MemberMarkers.IsGoEmbedded(fieldSymbol))
                continue;

            ITypeSymbol inner = fieldSymbol.Type;

            if (inner is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } box)
                inner = box.TypeArguments[0];

            if (inner is INamedTypeSymbol { TypeKind: TypeKind.Struct } nested)
                held.UnionWith(MetadataFieldsBelow(nested, depth + 1, new(path, SymbolEqualityComparer.Default)));
        }

        foreach (string name in accessors)
        {
            if (held.Contains(name))
                continue;

            if (!m_fieldFloors.TryGetValue(name, out int floor) || depth + 1 < floor)
                m_fieldFloors[name] = depth + 1;
        }

        return held;
    }

    // How many embeds below another assembly's struct Go finds the field its accessor property forwards to: the shallowest
    // field of the name. A defined type has the fields of the struct at the end of its definitions, at that struct's own
    // depth (DefinedOver). A name no field this assembly sees has is one level down at the least, as in
    // MetadataFieldsBelow: a rank too shallow would beat the field Go takes, with no message.
    private static int PromotedFieldDepth(INamedTypeSymbol type, string name)
    {
        string key = FieldKey(name);
        HashSet<INamedTypeSymbol> seen = new(SymbolEqualityComparer.Default);
        List<INamedTypeSymbol> level = [type];

        for (int below = 0; level.Count > 0; below++)
        {
            List<INamedTypeSymbol> next = [];

            foreach (INamedTypeSymbol wrapper in level)
            {
                INamedTypeSymbol holder = wrapper;

                while (DefinedOver(holder) is { } over)
                    holder = over;

                if (!seen.Add(holder))
                    continue;

                foreach (IFieldSymbol field in holder.GetMembers().OfType<IFieldSymbol>())
                {
                    if (field.IsStatic || field.IsImplicitlyDeclared)
                        continue;

                    bool legacyInline = field.Name.StartsWith("ʗ", StringComparison.Ordinal);

                    if (FieldKey(legacyInline ? field.Name[1..] : TwinFields.NameOf(field).name) == key)
                        return below;

                    if (!legacyInline && !MemberMarkers.IsGoEmbedded(field))
                        continue;

                    ITypeSymbol inner = field.Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } box ? box.TypeArguments[0] : field.Type;

                    if (inner is INamedTypeSymbol { TypeKind: TypeKind.Struct } nested)
                        next.Add(nested);
                }
            }

            level = next;
        }

        return 1;
    }

    // Whether an accessor of another assembly's defined type is for a field Go does not export. The wrapper of an exported
    // type shows every field of the struct it is defined over as widely as the field's type allows, so the struct says it.
    private static bool IsUnexportedFieldOf(INamedTypeSymbol type, string name)
    {
        INamedTypeSymbol holder = type;

        while (DefinedOver(holder) is { } over)
            holder = over;

        return !SymbolEqualityComparer.Default.Equals(holder, type) &&
            holder.GetMembers(name).OfType<IFieldSymbol>().Any(field => field.DeclaredAccessibility != Accessibility.Public);
    }

    // The struct another assembly's defined type wraps (`type Over Fields`), which its generated wrapper answers by value
    // (InheritedTypeTemplate's ValueMember), or null for any other type: a converted struct shows a field of its own, a
    // Go field named Value included, as a field or a ref accessor. The wrapper of a type Go does not export (`type hid base`
    // embedded by an exported one) keeps that member internal, which metadata does not show here. Its storage it does show,
    // as every struct's, beside the definition on its [GoType].
    internal static INamedTypeSymbol? DefinedOver(INamedTypeSymbol type) =>
        type.GetMembers().OfType<IPropertySymbol>()
            .Where(property => property is { IsStatic: false, IsIndexer: false, RefKind: RefKind.None, Name: "Value" or NamedWrapperValue })
            .Select(property => property.Type as INamedTypeSymbol)
            .Concat(type.GetMembers("m_value").OfType<IFieldSymbol>()
                .Where(storage => !storage.IsStatic && type.GetAttributes().Any(attribute => attribute.AttributeClass?.Name == "GoTypeAttribute" &&
                    attribute.ConstructorArguments is [{ Value: string { Length: > 0 } }]))
                .Select(storage => storage.Type as INamedTypeSymbol))
            .FirstOrDefault(wrapped => wrapped is { TypeKind: TypeKind.Struct, ContainingType: INamedTypeSymbol packageClass } && GetGoPackageIdentity(packageClass) is not null);

    // The methods Go selects from another Go package's struct, by name with the DIRECT embed they are reached through:
    // that struct itself, or a struct of this package that embeds it at any level (`WN` over `WN struct{ lib.Near }`).
    // Such a method is selected when it is the one occurrence of its name at its depth and none is shallower: no field,
    // no embedded interface's method, no other method of another package, and no same-package one (sameDepths, which
    // ranks a defined type's method set entry at its own depth, MethodInfo.EntryDepth). A foreign method's depth is the
    // depth of the struct that has it plus the depth its forwarder there is marked with.
    //
    // The same-package forwarders were ranked among themselves only, and a cross-package one was minted only when its
    // name occurred once in the whole tree. So in `struct{ lib.Direct; D }`, with D's entry for the Decode D's base
    // promotes, the entry was the only Decode ranked: it took the forwarder, and the interface adapter called it where
    // Go calls Direct's (silent), whether D is defined over a generic instantiation (`type D Gn[int]`) or not. Then the
    // DIRECT embeds alone were ranked, and `struct{ lib.Far; WN }` called Far's Decode, five levels down, where Go calls
    // the one WN has from lib.Near, four down (silent too).
    private Dictionary<string, string> CrossDeclaredWinners((string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)[] promotedStructs, Dictionary<string, (int depth, int count)> sameDepths)
    {
        // By name, the shallowest depth another package's struct holds it at, how many hold it there, and the direct
        // embed the first of them is reached through.
        Dictionary<string, (int depth, int count, string typeName)> foreign = new(StringComparer.Ordinal);

        Dictionary<string, (int depth, int count)> interfaceMethods = m_interfaceMethods = new(StringComparer.Ordinal);

        // By name, the shallowest depth a method that another package's struct has from an interface may sit at: the
        // interface is embedded behind that struct, at a depth its assembly does not say.
        Dictionary<string, int> hiddenFloors = new(StringComparer.Ordinal);

        // Depth 0: the struct's own fields, its embeds' field names among them.
        foreach ((_, string memberName, _, _, _) in StructMembers)
            RecordField(memberName, 0);

        (StructDeclarationSyntax? root, Compilation? rootComp) = Context.GetStructDeclaration(FullyQualifiedStructType);

        if (root is not null && rootComp is not null)
            RankEmbeddedInterfaces(root, rootComp, 1, interfaceMethods);

        foreach ((string typeName, _, _, _, _) in promotedStructs)
        {
            // Depth 1 and below: every field under each direct embed, at the depth Go reaches it.
            FieldsBelow(typeName, 1, [], GetEmbedTypeArgumentMap(typeName));
            ForeignMethodsBelow(typeName, typeName, 1, [], GetEmbedTypeArgumentMap(typeName), foreign, interfaceMethods, hiddenFloors);
        }

        RecordAmbiguousPromotions(sameDepths, foreign, interfaceMethods);

        // Go's selector takes the shallowest occurrence of a name: a method, an embedded interface's method or a field.
        // Another package's method wins where it alone is shallowest, and ties where anything else is as shallow (its
        // own name twice included), and Go then promotes the name from no embed at all. Deeper, the same-package
        // ranking below decides, as before.
        Dictionary<string, string> winners = new(StringComparer.Ordinal);

        foreach (KeyValuePair<string, (int depth, int count, string typeName)> entry in foreign)
        {
            int rival = int.MaxValue;

            if (sameDepths.TryGetValue(entry.Key, out (int depth, int count) same))
                rival = same.depth;

            if (interfaceMethods.TryGetValue(entry.Key, out (int depth, int count) fromInterface))
                rival = Math.Min(rival, fromInterface.depth);

            if (m_fieldDepths.TryGetValue(FieldKey(entry.Key), out int fieldDepth))
                rival = Math.Min(rival, fieldDepth);

            if (rival < entry.Value.depth)
                continue;

            if (rival == entry.Value.depth || entry.Value.count > 1)
            {
                m_crossTied.Add(entry.Key);
                continue;
            }

            // An interface's method behind another package's struct may be the shallower one, or tie: not known here, so
            // the name is minted only where it is the tree's one occurrence (TreeNameCounts).
            if (hiddenFloors.TryGetValue(entry.Key, out int floor) && floor <= entry.Value.depth)
                continue;

            winners[entry.Key] = entry.Value.typeName;
        }

        return winners;
    }

    // Records the names two or more occurrences tie for at the shallowest depth (m_ambiguousPromotions). A field as
    // shallow hides the name too, and another assembly reads the field itself (FieldsBelow).
    private void RecordAmbiguousPromotions(Dictionary<string, (int depth, int count)> sameDepths, Dictionary<string, (int depth, int count, string typeName)> foreign, Dictionary<string, (int depth, int count)> interfaceMethods)
    {
        // Only another package reads the mark: of a struct it can embed, for a name it can call.
        if ((Scope ?? "public") != "public")
            return;

        IEnumerable<(string name, int depth, int count)> occurrences = sameDepths.Select(each => (each.Key, each.Value.depth, each.Value.count))
            .Concat(foreign.Select(each => (each.Key, each.Value.depth, each.Value.count)))
            .Concat(interfaceMethods.Select(each => (each.Key, each.Value.depth, each.Value.count)));

        foreach (IGrouping<string, (string name, int depth, int count)> each in occurrences.GroupBy(occurrence => occurrence.name, StringComparer.Ordinal).OrderBy(group => group.Key, StringComparer.Ordinal))
        {
            int depth = each.Min(occurrence => occurrence.depth);

            if (each.Where(occurrence => occurrence.depth == depth).Sum(occurrence => occurrence.count) < 2 || GetScope(GetSimpleName(each.Key)) != "public")
                continue;

            if (!m_fieldDepths.TryGetValue(FieldKey(each.Key), out int field) || field > depth)
                m_ambiguousPromotions.Add((each.Key, depth));
        }
    }

    // Ranks the methods of each struct of another Go package at or below an embed: typeName at depth, and each embed of
    // a struct of this package one level further down, through every embed, value or pointer, as FieldsBelow walks them.
    // directEmbed is the embed of the enclosing struct the walk started at. Another package's struct is not walked into:
    // its forwarders say what it promotes, and how deep. Neither is a defined type's struct: the converter writes the
    // defined type's method set as entries on it, which the same-package ranking reads.
    private void ForeignMethodsBelow(string directEmbed, string typeName, int depth, HashSet<string> path, Dictionary<string, string> substitution, Dictionary<string, (int depth, int count, string typeName)> foreign, Dictionary<string, (int depth, int count)> interfaceMethods, Dictionary<string, int> hiddenFloors)
    {
        if (depth > 32 || !path.Add(typeName))
            return;

        (StructDeclarationSyntax? decl, Compilation? comp) = Context.GetStructDeclaration(typeName);

        if (decl is not null && comp is not null)
        {
            RankEmbeddedInterfaces(decl, comp, depth + 1, interfaceMethods);

            // A type defined over a struct has no entry for a name that struct's embeds tie for; the converter marks it.
            if (comp.GetSemanticModel(decl.SyntaxTree).GetDeclaredSymbol(decl) is INamedTypeSymbol declared)
            {
                foreach ((string name, int below) in GoMethodHosts.AmbiguousPromotions(declared))
                    record(name, depth + below, 2);
            }

            foreach ((string declaredMemberType, _, _, bool isEmbedded, _) in decl.GetStructMembers(comp, true))
            {
                if (!isEmbedded)
                    continue;

                string memberType = SubstituteTypeParameters(declaredMemberType, substitution);

                ForeignMethodsBelow(directEmbed, memberType, depth + 1, [.. path], GetEmbedTypeArgumentMap(memberType), foreign, interfaceMethods, hiddenFloors);
            }

            return;
        }

        // A defined func type is a delegate: its methods sit in its package's classes as a struct's do.
        if ((Context.FindUnderlyingStructSymbol(typeName) ?? Context.FindEmbeddedDelegateSymbol(typeName)) is not { ContainingType: INamedTypeSymbol packageClass } embed)
            return;

        if (GetGoPackageIdentity(packageClass) is not { } embedPackage || embedPackage == EnclosingGoPackageIdentity)
            return;

        // The methods the struct has, each at the depth Go reaches it below the enclosing one: depth for one it declares,
        // depth + N for one it promotes, whose forwarder says N ([GoPromoted(Depth = N)]) or which is a defined type's
        // entry (the same mark). A forwarder that does not say is not ranked (GoMethodHosts.RankedMethods).
        Dictionary<string, int> held = new(StringComparer.Ordinal);

        foreach ((IMethodSymbol method, int below) in GoMethodHosts.RankedMethods(packageClass, embed))
        {
            // An unexported method is its package's own: Go tells it from one of this package's of the same spelling, and
            // `struct{ in; lib.W }` has both, the seal below in and the one W promotes (RankInterface's rule). W's forwarder is
            // public in C#, so the scope is the Go name's.
            if (!method.IsExtensionMethod || GetStampedScope(method) == "internal")
                continue;

            if (!held.TryGetValue(method.Name, out int known) || depth + below < known)
                held[method.Name] = depth + below;
        }

        foreach (KeyValuePair<string, int> each in held)
            record(each.Key, each.Value, 1);

        // A name two of the struct's own embeds tie for is no method of it, and hides a deeper one: counted twice, so
        // that it never wins. `struct{ lib.Tie; W }`, W over lib.One, has no Decode where lib.Tie's embeds tie for it as
        // deep as One's or shallower.
        // (An unexported name is another package's own: this one's of the same spelling is another method.)
        foreach ((string name, int below) in GoMethodHosts.AmbiguousPromotions(embed))
        {
            if (GetScope(GetSimpleName(name)) == "public")
                record(name, depth + below, 2);
        }

        // A delegate embeds nothing, and its own instance members (Invoke) are .NET's.
        if (embed.TypeKind == TypeKind.Delegate)
            return;

        RankForeignInterfaces(embed, depth + 1, new HashSet<INamedTypeSymbol>(SymbolEqualityComparer.Default), interfaceMethods);

        // A method the struct has from an embedded interface is an instance method of it, which says no depth.
        foreach (string name in ImplementGenerator.PublicInstanceMethodNames(embed) ?? [])
        {
            if (!held.ContainsKey(name) && (!hiddenFloors.TryGetValue(name, out int floor) || depth + 1 < floor))
                hiddenFloors[name] = depth + 1;
        }

        void record(string name, int at, int count)
        {
            if (!foreign.TryGetValue(name, out (int depth, int count, string typeName) kept) || at < kept.depth)
                foreign[name] = (at, count, directEmbed);
            else if (at == kept.depth)
                foreign[name] = (kept.depth, kept.count + count, kept.typeName);
        }
    }

    // Records the methods of the interfaces a struct embeds at depth, each at the shallowest depth met, with how many
    // interfaces have it there. A NAMED field of an interface type provides none (BuildTreeNameCounts' rule).
    private void RankEmbeddedInterfaces(StructDeclarationSyntax decl, Compilation comp, int depth, Dictionary<string, (int depth, int count)> interfaceMethods)
    {
        SemanticModel model = comp.GetSemanticModel(decl.SyntaxTree);

        foreach (VariableDeclaratorSyntax variable in decl.Members.OfType<FieldDeclarationSyntax>().SelectMany(each => each.Declaration.Variables))
        {
            if (model.GetDeclaredSymbol(variable) is not IFieldSymbol { Type: INamedTypeSymbol { TypeKind: TypeKind.Interface } iface } field || !MemberMarkers.IsGoEmbedded(field))
                continue;

            RankInterface(iface, depth, interfaceMethods);
        }
    }

    // The same for another package's struct, and for each struct it embeds, by the embeds its assembly shows: an exported
    // interface it embeds is a field whose depth is known. One it does not show leaves only a floor (hiddenFloors).
    private void RankForeignInterfaces(INamedTypeSymbol type, int depth, HashSet<INamedTypeSymbol> path, Dictionary<string, (int depth, int count)> interfaceMethods)
    {
        if (depth > 32 || !path.Add(type))
            return;

        foreach (IFieldSymbol field in type.GetMembers().OfType<IFieldSymbol>())
        {
            if (field.IsStatic || field.Type is not INamedTypeSymbol fieldType || !MemberMarkers.IsGoEmbedded(field))
                continue;

            if (fieldType.TypeKind == TypeKind.Interface)
            {
                RankInterface(fieldType, depth, interfaceMethods);
                continue;
            }

            if (fieldType is { Name: PointerPrefix, TypeArguments: [INamedTypeSymbol element] })
                fieldType = element;

            RankForeignInterfaces(fieldType, depth + 1, new HashSet<INamedTypeSymbol>(path, SymbolEqualityComparer.Default), interfaceMethods);
        }
    }

    // Records the methods of one interface embedded at depth. Another package's unexported one is no rival of a method of
    // this package's, which Go tells apart by its package: `struct{ Own; lib.A }` has the seal of both. It is one of the
    // converter's forwarder of a deeper `lib.A`'s (m_foreignInterfaceMethods).
    private void RankInterface(INamedTypeSymbol iface, int depth, Dictionary<string, (int depth, int count)> interfaceMethods)
    {
        foreach ((string name, bool elsewhere) in iface.AllInterfaces.Prepend(iface).SelectMany(each => each.GetMembers().OfType<IMethodSymbol>()).Where(method => !method.IsStatic).Select(method => (method.Name, UnexportedElsewhere(method))).Distinct())
        {
            Dictionary<string, (int depth, int count)> ranked = elsewhere ? m_foreignInterfaceMethods : interfaceMethods;

            if (!ranked.TryGetValue(name, out (int depth, int count) known) || depth < known.depth)
                ranked[name] = (depth, 1);
            else if (depth == known.depth)
                ranked[name] = (depth, known.count + 1);
        }
    }

    // Whether an interface's method is unexported in another Go package.
    private bool UnexportedElsewhere(IMethodSymbol method) =>
        GetStampedScope(method) == "internal" && method.ContainingType.ContainingType is INamedTypeSymbol packageClass &&
        GetGoPackageIdentity(packageClass) is { } package && package != EnclosingGoPackageIdentity;

    // Whether the method's name occurs more than once in the struct's tree, and Go selects another package's method of
    // that name through the direct embed promotedStructType (CrossDeclaredWinners).
    private bool SelectsAmongSeveral(MethodInfo method, string promotedStructType) =>
        (!TreeNameCounts.TryGetValue(method.ProjectedGoName, out int occurrences) || occurrences != 1) &&
        m_crossDeclaredWinners.TryGetValue(method.Name, out string? winner) && winner == promotedStructType;

    private Dictionary<string, int> BuildTreeNameCounts()
    {
        Dictionary<string, int> counts = new(StringComparer.Ordinal);
        (StructDeclarationSyntax? root, Compilation? rootComp) = Context.GetStructDeclaration(FullyQualifiedStructType);

        if (root is null || rootComp is null)
            return counts;

        walkSource(root, rootComp, true, []);
        return counts;

        void add(string emitted)
        {
            string name = GoName(emitted);
            counts[name] = counts.TryGetValue(name, out int count) ? count + 1 : 1;
        }

        void addInterface(ITypeSymbol type)
        {
            if (type is not INamedTypeSymbol { TypeKind: TypeKind.Interface } iface)
                return;

            HashSet<string> names = new(StringComparer.Ordinal);

            foreach (INamedTypeSymbol each in iface.AllInterfaces.Prepend(iface))
            {
                foreach (IMethodSymbol member in each.GetMembers().OfType<IMethodSymbol>().Where(m => !m.IsStatic))
                    names.Add(GoNameOf(member));
            }

            foreach (string name in names)
                add(name);
        }

        // A Go embedded field: [GoEmbedded] (hand-written), the converter's `/*embed*/` comment in source, or
        // the [GoMemberRecord] MemberRecordGenerator wrote on a metadata type's assembly.
        static bool isGoEmbedded(ISymbol symbol) => symbol is IFieldSymbol field && MemberMarkers.IsGoEmbedded(field);

        void walkSource(StructDeclarationSyntax decl, Compilation comp, bool isRoot, HashSet<string> seen)
        {
            if (!isRoot)
            {
                HashSet<string> own = new(StringComparer.Ordinal);

                foreach (MethodInfo m in decl.GetExtensionMethods(comp) ?? [])
                    own.Add(m.ProjectedGoName);

                foreach (MethodInfo m in decl.GetBoxReceiverExtensionMethods(comp))
                    own.Add(m.ProjectedGoName);

                foreach (string name in own)
                    add(name);
            }

            SemanticModel model = comp.GetSemanticModel(decl.SyntaxTree);

            foreach (FieldDeclarationSyntax field in decl.Members.OfType<FieldDeclarationSyntax>())
            {
                foreach (VariableDeclaratorSyntax variable in field.Declaration.Variables)
                {
                    // A FIELD is an occurrence of its name: Go lets a shallower field shadow a
                    // deeper promoted method, so a name a field carries is not a unique method.
                    add(variable.Identifier.Text);

                    if (model.GetDeclaredSymbol(variable) is IFieldSymbol fieldSymbol && isGoEmbedded(fieldSymbol))
                        addInterface(fieldSymbol.Type);
                }
            }

            foreach ((string memberType, string memberName, _, bool isEmbedded, _) in decl.GetStructMembers(comp, true))
            {
                add(memberName);

                // Each embed walks with the types above it alone (seen breaks a cycle of pointer embeds). One shared set
                // hid `in`'s lib.Box in `struct{ lib.Box; in }`: Box's methods counted once, and both were minted.
                if (isEmbedded)
                    walk(memberType, [.. seen]);
            }
        }

        void walk(string typeName, HashSet<string> seen)
        {
            if (!seen.Add(typeName))
                return;

            (StructDeclarationSyntax? decl, Compilation? comp) = Context.GetStructDeclaration(typeName);

            if (decl is not null && comp is not null)
            {
                walkSource(decl, comp, false, seen);
                return;
            }

            // An embedded func type's delegate counts its methods as a metadata struct does: it has no fields, and its
            // surface is its receiver's methods. Uncounted, a name it provides was never unique, so another package's
            // func type promoted nothing into the run-time method set.
            INamedTypeSymbol? embed = Context.FindUnderlyingStructSymbol(typeName) ?? Context.FindEmbeddedDelegateSymbol(typeName);

            if (embed is null)
                return;

            foreach (KeyValuePair<string, int> entry in metadataCounts(embed, new(SymbolEqualityComparer.Default)))
                counts[entry.Key] = counts.TryGetValue(entry.Key, out int count) ? count + entry.Value : entry.Value;
        }

        // A METADATA embed's contribution, through its WHOLE subtree (its own embeds, accessible or not: an
        // unexported embed's exported methods promote in Go). Its surface (methods with its receiver, including its
        // own forwarders, which cannot be told from declared methods) mirrors its subtree: a surface name that its
        // subtree provides at most once is ONE provider (a forwarder, or a declaration that shadows); a surface name
        // its subtree provides twice or more is NOT unique (a buggy inherited forwarder or a shadowing declaration:
        // either way the conservative answer is master's MISS).
        Dictionary<string, int> metadataCounts(INamedTypeSymbol embed, HashSet<INamedTypeSymbol> seen)
        {
            Dictionary<string, int> result = new(StringComparer.Ordinal);

            if (!seen.Add(embed) || embed.ContainingType is not INamedTypeSymbol packageClass)
                return result;

            INamedTypeSymbol? sibling = packageClass.ContainingNamespace.GetTypeMembers(XpkgClassName(packageClass.Name, embed.Name)).FirstOrDefault();
            string? embedPackage = GetGoPackageIdentity(packageClass);

            // The surface splits by WHERE it lives. A sibling-class (ᴛxpkg) name is a cross-package forwarder the
            // embed's own compile already proved unique: ONE provider. A package-class name comes from a SAME-package
            // provider (declared, or forwarded from one this compilation may not even see: a foreign assembly's
            // internal methods are never imported); it mirrors same-package providers below, but NOT cross-package
            // ones or interface providers, which master's counter never saw.
            HashSet<string> siblingSurface = new(StringComparer.Ordinal);
            HashSet<string> surface = new(StringComparer.Ordinal);
            Dictionary<string, int> subCross = new(StringComparer.Ordinal);
            Dictionary<string, int> subSame = new(StringComparer.Ordinal);
            Dictionary<string, int> fieldsHere = new(StringComparer.Ordinal);

            static void addTo(Dictionary<string, int> into, string name, int n) => into[name] = into.TryGetValue(name, out int c) ? c + n : n;

            foreach ((IMethodSymbol method, bool inSibling) in GoMethodHosts.PackageMethods(packageClass, embed).Select(m => (m, false))
                         .Concat(sibling?.GetMembers().OfType<IMethodSymbol>().Select(m => (m, true)) ?? []))
            {
                if (!method.IsExtensionMethod || method.Parameters.Length == 0)
                    continue;

                ITypeSymbol receiver = method.Parameters[0].Type;

                if (receiver is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } box)
                    receiver = box.TypeArguments[0];

                if (SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, embed.OriginalDefinition))
                    (inSibling ? siblingSurface : surface).Add(GoNameOf(method));
            }

            foreach (ISymbol member in embed.GetMembers())
            {
                if (member.IsStatic || member.IsImplicitlyDeclared)
                    continue;

                if (member is IFieldSymbol field)
                {
                    // An EMBED, in either stored form: the converter-declared embed field (`/*embed*/ internal loc2
                    // loc2;`, known in metadata by its [GoMemberRecord]) or the legacy inline backing field (`ʗ<Embed>`).
                    // Either is the one embed marker metadata always carries -- an unexported embed (Mid2's `loc2`) has
                    // no accessor property at all -- so recurse through it.
                    bool legacyInline = field.Name.StartsWith("ʗ", StringComparison.Ordinal);

                    if (legacyInline || isGoEmbedded(field) && StructDeclarationSyntaxExtensions.IsPromotingEmbedType(field.Type))
                    {
                        addTo(fieldsHere, legacyInline ? GoName(field.Name[1..]) : GoNameOf(field), 1);

                        ITypeSymbol inline = field.Type;

                        if (inline is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } inlineBox)
                            inline = inlineBox.TypeArguments[0];

                        if (inline is INamedTypeSymbol { TypeKind: TypeKind.Struct } inlineNested)
                        {
                            bool crossBelow = GetGoPackageIdentity(inlineNested.ContainingType) != embedPackage;

                            foreach (KeyValuePair<string, int> entry in metadataCounts(inlineNested, new(seen, SymbolEqualityComparer.Default)))
                                addTo(crossBelow ? subCross : subSame, entry.Key, entry.Value);
                        }

                        continue;
                    }

                    addTo(fieldsHere, GoNameOf(field), 1);

                    if (isGoEmbedded(field) && field.Type is INamedTypeSymbol { TypeKind: TypeKind.Interface } iface)
                    {
                        foreach (string name in iface.AllInterfaces.Prepend(iface).SelectMany(i => i.GetMembers().OfType<IMethodSymbol>())
                                     .Where(m => !m.IsStatic).Select(m => GoNameOf(m)).Distinct(StringComparer.Ordinal))
                            addTo(subCross, name, 1);
                    }
                }


                // An accessor PROPERTY (the embed's own, or a promoted field's) is not counted: the
                // inline `ʗ` field above, or the level that declares the field, already counts it.
            }

            // FIELDS count separately from the method surface: Go forbids a field and a method of one name at one
            // level, so a surface method beside a same-named field is a forwarder of a SHADOWED method (internal/abi
            // PtrType.Elem, a pre-existing same-package over-claim) and must not read as one provider.
            foreach (string name in siblingSurface.Concat(surface).Concat(subCross.Keys).Concat(subSame.Keys).Concat(fieldsHere.Keys).Distinct(StringComparer.Ordinal))
            {
                int cross = subCross.TryGetValue(name, out int c1) ? c1 : 0;
                int same = subSame.TryGetValue(name, out int c2) ? c2 : 0;
                int fields = fieldsHere.TryGetValue(name, out int c3) ? c3 : 0;

                result[name] = fields + (siblingSurface.Contains(name) ? 1 : surface.Contains(name) ? 1 + cross : cross + same);
            }

            return result;
        }
    }

    // Mints one method promoted through another package's embed into the sibling class: the value
    // form and its pointer twin, or the pointer shim alone for a box primary reached through value
    // embeds alone. Mints nothing when a rule below declines.
    private void EmitCrossPackage(MethodInfo method, string promotedStructType, string promotedMemberName, HashSet<string> structMethodNames, string structConstraints)
    {
        // A GENERIC enclosing struct's forwarder declares the struct's type parameters and their constraints again
        // (`Lock<K, V>(this ж<cache<K, V>> …)`). A generic EMBED's methods arrive bound to the instantiation's arguments
        // (GetMetadataPromotedMethods), which are types, or the struct's own parameters (`struct{ lib.Indexer[T] }`).
        int typeParametersStart = StructName.IndexOf('<');
        string typeParameters = typeParametersStart < 0 ? "" : StructName[typeParametersStart..];

        // A method the struct declares itself shadows every promotion of that name (Go's rule).
        if (structMethodNames.Contains(method.Name))
            return;

        // Uniqueness across the struct's WHOLE tree: every method at any depth, every interface
        // embed's methods, every field. Go promotes the shallowest occurrence of a name and drops
        // it when two occur at that depth; a name that occurs once is promoted, unambiguously,
        // whatever the depths are. A name that occurs twice or more is left exactly as it was —
        // not minted, and not counted against the same-package promotions either.
        //
        // A method another package's struct is known to hold shallowest is the exception (CrossDeclaredWinners): it is the
        // one Go selects, however many deeper ones there are.
        if ((!TreeNameCounts.TryGetValue(method.ProjectedGoName, out int occurrences) || occurrences != 1) &&
            !SelectsAmongSeveral(method, promotedStructType))
            return;

        // The tree's count does not see a tie between two unexported embeds of another package's struct, which that struct
        // says itself (CrossDeclaredWinners).
        if (m_crossTied.Contains(method.Name))
            return;

        // The tree's count sees another package's fields only where that package declares them. A field it shows as an
        // accessor alone lies at a depth go2cs-gen cannot read: where that depth could reach the method's, the struct is
        // refused and nothing promoted (FieldOutranks).
        if (FieldOutranks(method.Name, method.GoDepth) is not false)
            return;

        // The forwarder is as visible as the struct, and it is skipped when its signature names
        // a type that is not public: asked of the SYMBOLS, not of the names' casing, because a
        // forwarder narrowed to `internal` on a lowercase-named public type is invisible one
        // assembly on, and a promotion that crosses two packages would vanish there.
        if (!method.ReturnTypeIsPublic || !method.ParametersArePublic)
            return;

        // The first forwarder this struct mints is where its sibling class comes into being. GO2CS0001 checks
        // XpkgClassName's uniqueness premise (see GeneratorDiagnostics.XpkgStemMarker).
        if (m_xpkg.Length == 0 && PackageName.Contains(TempVarMarker))
            Context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.XpkgStemMarker,Location.None, PackageName, XpkgClassName($"{PackageName}_package", NonGenericStructName)));

        // The forwarder calls the promoted method in EXTENSION form, which C# finds only in the classes of the
        // forwarder's own and enclosing namespaces and of the file's usings. A method declared in a NESTED namespace the
        // struct's does not enclose (os/exec's methods in go.os, embedded by `struct{ *exec.ExitError }` from a module
        // package or package main) needs that namespace's using, or every forwarder is CS1929.
        if (method.HostNamespace is { Length: > 0 } hostNamespace && hostNamespace != PackageNamespace && !PackageNamespace.StartsWith(hostNamespace + ".", StringComparison.Ordinal))
            AddUsing($"using global::{hostNamespace};");

        string scope = Scope ?? "public";
        string qualified = $"global::{PackageNamespace}.{PackageName}_package.{StructName}";
        string typedParams = string.Join(", ", method.Parameters.Skip(1).Select(param => $"{param.type} {param.name}"));
        string args = string.Join(", ", method.Parameters.Skip(1).Select(ArgumentName));
        string sep = method.Parameters.Length > 1 ? ", " : "";
        string ret = method.ReturnType == "void" ? "" : "return ";
        string receiver = ReceiverName(method.Parameters);

        if (method.IsValueEmbedBoxRecv)
        {
            // A box primary reached through value embeds alone: the pointer-set shim, descending
            // through the DIRECT embed's box-field accessor exactly as the same-package path emits it.
            // It has no value twin to say its depth, so it carries the mark itself.
            string embedBox = GetUnsanitizedIdentifier(promotedMemberName);
            m_xpkg.Append($"\r\n    {GoNameStamp(method)}{PromotedMark(method.GoDepth, method)}{scope} static {method.ReturnType} {method.Name}{typeParameters}(this {PointerPrefix}<{qualified}> {AddressPrefix}{receiver}{sep}{typedParams}){structConstraints} => {AddressPrefix}{receiver}.of({qualified}.{AddressPrefix}{embedBox}).{method.Name}({args});");
            return;
        }

        string embedAccess = EmbedHop(promotedStructType, promotedMemberName);

        if (method.IsBoxRecv && embedAccess.EndsWith(".Value", StringComparison.Ordinal))
            embedAccess = embedAccess[..^".Value".Length];

        // Go's method-set rule for a POINTER-receiver method, by the embed path (PathHasPointer):
        //   - a pointer hop on the path puts it in the struct's VALUE set. The value form takes
        //     its receiver BY VALUE: the call goes through the embedded pointer, which a copy of
        //     the struct shares, and a by-value receiver binds as a delegate and in an interface
        //     shell with no help;
        //   - value hops only leave it in the POINTER set alone. The value form mirrors its
        //     source's `this ref` and says so with [GoRecv], which keeps it out of the value set.
        // A value-receiver method is forwarded by value either way. So is one that the embed has through a pointer of its own,
        // `[GoCopyBound] this ref J` over `J struct{ *Ptr }`: it is in J's value set, and so in this struct's.
        bool pointerReceiver = !method.IsBoxRecv && (method.IsRefRecv || method.IsGoRecv);
        bool pointerSetOnly = pointerReceiver && method.IsGoRecv && !method.PathHasPointer;

        if (pointerReceiver && method.IsRefRecv && method.GoDepth == 1)
            embedAccess = PointerReceiverHop(promotedStructType, promotedMemberName);

        string recvMod = pointerSetOnly ? "ref " : "";
        string goRecv = pointerSetOnly ? "[global::go.GoRecv] " : "";
        string embedReceiver = EmbedReceiver(method, qualified, receiver, promotedMemberName, embedAccess);

        m_xpkg.Append($"\r\n    {GoNameStamp(method)}{PromotedMark(method.GoDepth, method)}{goRecv}{scope} static {method.ReturnType} {method.Name}{typeParameters}(this {recvMod}{qualified} {receiver}{sep}{typedParams}){structConstraints} => {embedReceiver}.{method.Name}({args});");
        m_xpkg.Append($"\r\n    {GoNameStamp(method)}{CallerFrameMark(method)}{scope} static {method.ReturnType} {method.Name}{typeParameters}(this {PointerPrefix}<{qualified}> {AddressPrefix}{receiver}{sep}{typedParams}){structConstraints}");
        m_xpkg.Append($"\r\n    {{\r\n        ref var {receiver} = ref {AddressPrefix}{receiver}.Value;\r\n        {ret}{embedReceiver}.{method.Name}({args});\r\n    }}");
    }

    public override string TemplateFooter
    {
        get
        {
            string footer = base.TemplateFooter;

            // Rendered here, after the body: one walk collects the forwarders of both classes.
            string promoted = PromotedStructReceivers();

            // A struct that declares every method its embeds would promote, or whose embeds' methods all shadow or tie,
            // forwards nothing: its notes stay in the file, and no class is declared to hold them. An empty public class
            // would be a type of the package's surface that nothing could ever bind (crypto/ecdsa's PrivateKey declares
            // all three of PublicKey's methods).
            if (promoted.Length > 0 && m_promotedForwarders == 0)
            {
                footer += promoted.Replace("\r\n    //", "\r\n//") + "\r\n";
            }
            else if (promoted.Length > 0)
            {
                // The class name rests on the premise XpkgClassName's does (GeneratorDiagnostics.XpkgStemMarker).
                if (PackageName.Contains(TempVarMarker))
                    Context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.XpkgStemMarker, Location.None, PackageName, PromotedHostClassName));

                // Outside the package class a type it declares is out of scope by its bare name. A forwarder spells
                // every type it names in full but one kind: a type that does not exist yet when this generator runs,
                // which a member's type therefore renders bare. Those are go2cs-gen's own output and are declared in
                // the package class: a constraint proxy as a generic embed's type argument, `curve<p224жpoint>`
                // (CS0246 x2 in the GenericEmbedPromotion behavioral test without this). The file's static using
                // puts the package class's types in scope for the class below, as they were for the forwarders
                // when the package class held them.
                AddUsing(string.IsNullOrWhiteSpace(PackageNamespace)
                    ? $"using static global::{PackageName}_package;"
                    : $"using static global::{PackageNamespace}.{PackageName}_package;");

                footer += $$"""

                    [global::go.GoPromotedHost(typeof({{UnboundQualifiedStructName}})), {{GeneratedCodeAttribute}}, {{NonUserCodeAttribute}}, {{HiddenAttribute}}]
                    {{Scope ?? "public"}} static class {{DeclareExtensionHost(PromotedHostClassName)}}
                    {{{promoted}}
                    }

                    """;
            }

            if (m_ambiguousPromotions.Count > 0)
            {
                footer += $$"""

                    partial class {{HostClassName ?? $"{PackageName}_package"}}
                    {
                        {{string.Join("\r\n    ", m_ambiguousPromotions.Select(tie => $"[global::go.GoAmbiguousPromotion({SymbolDisplay.FormatLiteral(tie.name, true)}, {tie.depth})]"))}}
                        partial struct {{StructName}};
                    }

                    """;
            }

            if (m_xpkg.Length == 0)
                return footer;

            return footer + $$"""

                [{{GeneratedCodeAttribute}}, {{NonUserCodeAttribute}}, {{HiddenAttribute}}]
                public static class {{DeclareExtensionHost(XpkgClassName($"{PackageName}_package", NonGenericStructName))}}
                {{{m_xpkg}}
                }

                """;
        }
    }

    // The POINTED-TO type of a pointer embed, or null when the re-rooted form cannot be emitted for
    // it. It is what a promoted field-reference accessor must re-root at: the embed's declared type
    // is the box `ж<Inner>`, so the pointee is its single type ARGUMENT, already fully qualified
    // where the template got it. Detection reuses EmbedHop's own test — the `.Value` deref it appends
    // IS the statement "this hop crosses a pointer" — so the two can never disagree about which
    // embeds are pointers.
    //
    // The plain `ref` form is not only a different pointer IDENTITY: `of()` runs a `ref` accessor at each use
    // (golib ж.cs), so `instance.EI.Value.In` follows a later replacement of the embedded pointer, where Go took the
    // field of the pointee the hop named when the address, method value or deferred call was taken (P3's probe pj,
    // `p := &o.In.S; o.EI = &lib.EI{}; p.Inc()`: Go `1 0`, the plain form `0 1`). The pointer-returning shape
    // takes the hop once.
    //
    // Two cases decline, and both keep the plain `ref` form, which still reaches the right storage while the
    // embedded pointer is not replaced:
    //
    //   - A named pointer TYPE (a generated wrapper rather than `ж<T>`) parses to no type argument,
    //     so there is nothing to name as the inner type.
    //   - A CROSS-PACKAGE embed whose inner type does not declare the accessor in METADATA. The re-rooted form
    //     names the INNER type's own `Ꮡ<member>` accessor, which exists only for the members that type's own
    //     generator saw; a cross-package embed is enumerated from metadata instead (see GetPromotedStructMembers),
    //     and metadata surfaces public fields the inner DECLARATION never had — the reflect bridge's hand-added
    //     `abi.Type.sysType`/`arrayDims`, promoted into `runtime.rtype`, have no generated accessor to name
    //     (CS0117). So a cross-package embed re-roots exactly where the inner type declares a public static
    //     `Ꮡ<member>`; a white-box `-tests` embed's internal accessor, reached through the friend grant, keeps the
    //     plain form.
    private string? PointerEmbedInnerType(string promotedStructType, string memberName, string accessorName)
    {
        if (EmbedHop(promotedStructType, memberName) == memberName)
            return null;

        List<string> typeArguments = ParseTopLevelTypeArguments(promotedStructType);

        if (typeArguments.Count != 1)
            return null;

        (StructDeclarationSyntax? innerDeclaration, _) = Context.GetStructDeclaration(promotedStructType);

        if (innerDeclaration is not null)
            return typeArguments[0];

        INamedTypeSymbol? innerSymbol = Context.FindUnderlyingStructSymbol(typeArguments[0]);

        bool declaresAccessor = innerSymbol is not null && innerSymbol.OriginalDefinition.GetMembers(accessorName)
            .Any(member => member is IMethodSymbol { IsStatic: true, DeclaredAccessibility: Accessibility.Public });

        return declaresAccessor ? typeArguments[0] : null;
    }

    // Whether another assembly's struct declares its accessor reference for a member in the pointer-returning shape, and
    // where this assembly can call it. That struct's own compilation decided the shape; its metadata says which.
    private bool MetadataAccessorReturnsBox(string structTypeName, string memberName) =>
        Context.FindUnderlyingStructSymbol(structTypeName) is { } symbol &&
        symbol.OriginalDefinition.GetMembers($"{AddressPrefix}{GetUnsanitizedIdentifier(memberName)}")
            .Any(member => member is IMethodSymbol { IsStatic: true, ReturnsByRef: false } && Context.Compilation.IsSymbolAccessibleWithin(member, Context.Compilation.Assembly));

    private static readonly Dictionary<string, string> s_noTypeArgs = new(StringComparer.Ordinal);

    // Builds the type-parameter → type-argument substitution for a promoted embed that is a GENERIC
    // INSTANTIATION (`nistCurve<P256PointжnistPoint>`). The embed's field and method signatures are
    // harvested from the generic DECLARATION (`nistCurve<Point>`), so they reference the declaration's
    // type PARAMETER names (`Point`); those must be rewritten to the instantiation's type ARGUMENTS
    // (`P256PointжnistPoint`) before promotion onto the enclosing struct — otherwise a promoted
    // accessor/forwarder references an out-of-scope `Point` (CS0246). Empty for a non-generic embed.
    //
    // A POINTER embed is mapped through its box: the instantiation is the box's ARGUMENT
    // (`ж<canonMap<T>>` -> `canonMap<T>`), whose own arguments are the ones to substitute. Parsed off the
    // box, the single argument was the whole inner type, and unique's `canonMap[T]` field
    // `atomic.Pointer[indirect[T]]` promoted as `Pointer<Δindirect<canonMap<T>>>`.
    private Dictionary<string, string> GetEmbedTypeArgumentMap(string promotedStructType)
    {
        promotedStructType = UnboxedEmbedType(promotedStructType);

        List<string> typeArguments = ParseTopLevelTypeArguments(promotedStructType);

        if (typeArguments.Count == 0)
            return s_noTypeArgs;

        (StructDeclarationSyntax? decl, _) = Context.GetStructDeclaration(promotedStructType);

        // An embedded generic FUNC type (`type second[K, V] struct{ Pipe[V]; key K }`) is a delegate, whose parameter
        // names are read from its symbol: its methods come from there too (GetMetadataPromotedMethods).
        string[]? typeParameters = decl is not null
            ? decl.TypeParameterList?.Parameters.Select(parameter => parameter.Identifier.Text).ToArray()
            : Context.FindEmbeddedDelegateSymbol(promotedStructType)?.TypeParameters.Select(parameter => parameter.Name).ToArray();

        if (typeParameters is null || typeParameters.Length != typeArguments.Count)
            return s_noTypeArgs;

        Dictionary<string, string> map = new(StringComparer.Ordinal);

        for (int i = 0; i < typeArguments.Count; i++)
            map[typeParameters[i]] = typeArguments[i];

        return map;
    }

    // Splits the OUTERMOST `<…>` of a generic type reference into its top-level type arguments,
    // tracking nesting so an inner comma stays with its argument (`Foo<Bar<A, B>, C>` → [`Bar<A, B>`, `C`]).
    private static List<string> ParseTopLevelTypeArguments(string typeName)
    {
        int lt = typeName.IndexOf('<');

        if (lt < 0 || !typeName.EndsWith(">"))
            return [];

        string inner = typeName[(lt + 1)..^1];
        List<string> arguments = [];
        int depth = 0;
        int start = 0;

        for (int i = 0; i < inner.Length; i++)
        {
            switch (inner[i])
            {
                case '<':
                    depth++;
                    break;
                case '>':
                    depth--;
                    break;
                case ',' when depth == 0:
                    arguments.Add(inner[start..i].Trim());
                    start = i + 1;
                    break;
            }
        }

        string last = inner[start..].Trim();

        if (last.Length > 0)
            arguments.Add(last);

        return arguments;
    }

    // Rewrites whole-identifier occurrences of a promoted generic embed's type PARAMETERS to the
    // instantiation's type ARGUMENTS in an emitted type string (`global::System.Func<Point>` →
    // `global::System.Func<P256PointжnistPoint>`). Scans identifier tokens so a substring match
    // never fires (a `Point` map entry leaves `P256PointжnistPoint` untouched); the ж glyph is a
    // Unicode letter, so a marker-bearing argument reads as a single identifier.
    internal static string SubstituteTypeParameters(string typeName, Dictionary<string, string> typeArgumentMap)
    {
        if (typeArgumentMap.Count == 0 || string.IsNullOrEmpty(typeName))
            return typeName;

        StringBuilder result = new(typeName.Length);
        int i = 0;

        while (i < typeName.Length)
        {
            char c = typeName[i];

            if (char.IsLetter(c) || c == '_')
            {
                int start = i++;

                while (i < typeName.Length && (char.IsLetterOrDigit(typeName[i]) || typeName[i] == '_'))
                    i++;

                string identifier = typeName[start..i];
                result.Append(typeArgumentMap.TryGetValue(identifier, out string? replacement) ? replacement : identifier);
            }
            else
            {
                result.Append(c);
                i++;
            }
        }

        return result.ToString();
    }

    /// <summary>
    /// Whether a member name is the C# spelling of a Go BLANK field. Go allows a struct to repeat
    /// `_`, and the converter uniquifies the repeats by appending underscores (`_`, `__`, `___`, …),
    /// so the whole all-underscores family is one Go concept: a field with a name that names nothing
    /// and, per the spec, no address to take. A Go field that is itself spelled `__` is an ordinary one:
    /// the converter stamps it <c>[GoName("__")]</c>, and a stamped name (<paramref name="goName"/>) is not blank.
    /// </summary>
    private static bool IsGoBlankMemberName(string simpleName, string? goName)
    {
        if (simpleName.Length == 0 || goName is not null)
            return false;

        foreach (char c in simpleName)
        {
            if (c != '_')
                return false;
        }

        return true;
    }

    // Whether one of this struct's own members is a Go blank field.
    private bool IsBlankMember(string memberName) =>
        IsGoBlankMemberName(GetSimpleName(memberName), GoNameMembers.TryGetValue(memberName.TrimStart('@'), out string? goName) ? goName : null);

    private string FieldReferences
    {
        get
        {
            if (StructMembers.Count == 0)
                return $"// -- {NonGenericStructName} has no defined fields";

            StringBuilder result = new();
            List<string> tokens = [];

            foreach ((string typeName, string memberName, _, _, _) in StructMembers)
            {
                // A blank `_` field is unaddressable in Go; a second `_` field (own + promoted, or
                // multiple padding fields) would also make duplicate `Ꮡ_` accessors (CS0111).
                //
                // EVERY uniquified spelling counts, not just the first. The converter renames repeated
                // blanks `_`, `__`, `___`, … so a struct with two of them (sync/atomic's Int64 carries
                // `_ noCopy` and `_ align64`) kept emitting `Ꮡ__` for the second — an accessor for a
                // field Go says has no address. That was inert until the zero-size-field layout arc
                // made such a field `readonly` to stop it clobbering the field it overlaps, at which
                // point the writable ref stopped compiling (CS8160). Skipping the whole blank class is
                // what the rule above always meant.
                if (IsBlankMember(memberName))
                    continue;

                if (result.Length > 0)
                    result.Append($"\r\n{TypeElemIndent}");

                // The box-field accessor's accessibility must match the FIELD's, not the field type's:
                // an EXPORTED field (`Fun`) is addressable cross-package, so `ᏑFun` must be `public`
                // even when its type's simple name is lowercase (`array<nuint>` → GetScope would give
                // `internal`, making `other.of(ITab.ᏑFun)` unreachable, CS0117). Derive the scope from
                // the member name (its exportedness), as the field declaration itself does.
                string fieldScope = MemberScope(memberName);

                // A readonly zero-size field answers the shared per-type slot (see ReadOnlyZeroSizeMembers).
                string target = ReadOnlyZeroSizeMembers.Contains(memberName) ? ZeroSizeSlotRef(typeName) : $"ref {TwinFields.RefTo("instance", memberName, OwnTwins)}";
                string accessor = $"{AddressPrefix}{GetUnsanitizedIdentifier(memberName)}";
                result.Append($"{fieldScope} static ref {typeName} {accessor}(ref {StructName} instance) => {target};");

                // The field's ONE accessor token (parity seat #32): `&p.f` reads `p.Ꮡf`, whose view every site in every
                // assembly asks golib's cache for with this same delegate object, so the cache compares by reference.
                // It is the accessor's method group, since golib reads the field's name off the delegate's method.
                tokens.Add($"{fieldScope} static readonly global::go.FieldRefFunc<{StructName}, {typeName}> {accessor}{FieldAccessTokenSuffix} = {accessor};");
            }

            // The tokens live in a nested holder, not on the struct. Native AOT preinitializes them, and it names each
            // preinitialized object by its owning type and then the allocation's instruction number, with no separator.
            // Held on the struct itself, `IfmaMsghdr`'s sixth token (instruction 23) and `IfmaMsghdr2`'s first
            // (instruction 3) took one name, and every darwin Native AOT publish failed. The holder's name ends in a
            // letter, so no owning type runs into a number.
            if (tokens.Count > 0)
            {
                result.Append($"\r\n\r\n{TypeElemIndent}[{HiddenAttribute}]\r\n{TypeElemIndent}public static class {FieldAccessTokenHolder}\r\n{TypeElemIndent}{{");

                foreach (string token in tokens)
                    result.Append($"\r\n{TypeElemIndent}    {token}");

                result.Append($"\r\n{TypeElemIndent}}}");
            }

            return result.ToString();
        }
    }

    private string Constructors
    {
        get
        {
            StringBuilder result = new();

            // Construct from nil: field initializers already ran (C# executes them in every explicitly
            // declared constructor) and C# 11 auto-defaults any field the body leaves unassigned, so
            // PLAIN scalar/reference/slice/map members need no assignment — re-assigning `default!` would
            // NULL an array field's `= new(N)` backing (a `[N]T` field of `S{}` NREd on first index).
            // AppendZeroValueInitializers assigns only what `default` leaves broken: the promoted-embed
            // fields (a value embed by its own NilType ctor, a pointer embed as a nil box) and any plain
            // struct-typed field whose own type needs construction (see AppendZeroValueInitializers).
            result.Append($"public {NonGenericStructName}(NilType _)\r\n");
            result.Append($"{TypeElemIndent}{{\r\n");
            AppendZeroValueInitializers(result);
            result.Append($"{TypeElemIndent}}}\r\n");

            // Parameterless constructor so C# RUNS the struct's field initializers — most importantly an
            // array field's `= new(N)`, which gives a Go `[N]T` field its fixed length (its backing T[]).
            // Without an EXPLICITLY declared parameterless constructor, `new S()` uses the implicit struct
            // constructor, which zeroes every field and SKIPS field initializers — leaving an array field's
            // backing null, so indexing/`len` on it throws NullReferenceException. (C# 11 auto-defaults any
            // field lacking an initializer; a slice/map/etc. field — which has no `= new(N)` initializer —
            // stays its nil zero value, matching Go.) The promoted-embed fields are built here too, so
            // `new S()` — the zero value golib's `@new<T>()`/`heap()` materialize — is fully usable.
            result.Append("\r\n");
            result.Append($"{TypeElemIndent}public {NonGenericStructName}()\r\n");
            result.Append($"{TypeElemIndent}{{\r\n");
            AppendZeroValueInitializers(result);
            result.Append($"{TypeElemIndent}}}\r\n");

            // Generate exported constructor from public fields. When an ALL-fields internal
            // ctor follows (mixed-visibility struct), a same-assembly named-args call matching
            // the public subset is ambiguous between the two all-optional overloads (CS0121,
            // os fileStat) - deprioritize the subset so same-assembly calls bind the full ctor;
            // cross-assembly callers never see the internal one, so resolution there is unaffected.
            if (PublicStructMembers.Count != StructMembers.Count && PublicStructMembers.Count > 0)
                result.Append($"{TypeElemIndent}[global::System.Runtime.CompilerServices.OverloadResolutionPriority(-1)]\r\n");

            GenerateConstructor("public", PublicStructMembers, result);

            // Generate internal constructor with all fields
            if (PublicStructMembers.Count != StructMembers.Count)
            {
                result.Append("\r\n");
                GenerateConstructor("internal", StructMembers, result);
            }

            return result.ToString();
        }
    }

    // Builds the zero value that golib's `@new<T>()`/`heap()` materialize into a FULLY USABLE
    // instance — shared by the NilType and parameterless constructors (the parameterized
    // constructors box/assign their incoming member values instead). Two things need it:
    //   (1) every promoted-embed field — a value embed by its own NilType constructor, a pointer
    //       embed as a nil `ж<T>` box rather than `default`'s raw null, so a deref panics as Go does; and
    //   (2) every plain (non-embed) struct-typed FIELD whose type itself needs construction — its
    //       own promoted embeds or fixed-array (`[N]T`) backing, at any depth. C# implicitly
    //       zeroes such a field to `default(FieldType)`, whose nested box/backing is null, so the
    //       first touch NREs (`@new<pp>()` — pp has a field `fmt`, and `fmt` embeds `fmtFlags`
    //       when the embed was still a box → clearflags). Constructing it via its own NilType constructor
    //       recursively initializes its needy members, so a single-level `new FieldType(nil)` here
    //       fixes every depth. Reference fields (pointers/interfaces/delegates) keep their nil zero
    //       value (correct — a nil `*T` matches Go); a fixed-array FIELD self-initializes via its
    //       own `= new(N)` field initializer (which every explicitly declared constructor runs), so
    //       it needs no assignment; a cross-package/golib field type is left `default` (conservative
    //       — see StructTypeNeedsConstruction).
    private void AppendZeroValueInitializers(StringBuilder result) =>
        AppendZeroValueInitializers(result, StructMembers);

    // golib's nil as the constructors name it. A member named nil, the struct's own or a promoted one, hides that name in them,
    // as the constructor's parameter of the name does: `rec{nil: 3}` built its embed by `new Base(nil)`, a Base{3}.
    private string NilArgument => m_nilArgument ??=
        StructMembers.Any(member => member.memberName == "nil" ||
            member.isPromotedStruct && GetPromotedStructMembers(member.typeName).Any(promoted => promoted.memberName == "nil")) ? "global::go.builtin.nil" : "nil";

    private string? m_nilArgument;

    private void AppendZeroValueInitializers(StringBuilder result, IEnumerable<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)> structMembers)
    {
        foreach ((string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, _) in structMembers)
        {
            if (ReadOnlyZeroSizeMembers.Contains(memberName))
                continue;

            if (isPromotedStruct)
            {
                if (IsDelegateEmbed(typeName))
                    continue;

                result.Append($"{TypeElemIndent}    ");
                // A keyword-named embed composes a legacy backing field from the UNESCAPED member name
                // ('@' is only valid leading an identifier - 'Ꮡʗ@base' is CS1002).
                result.Append($"{EmbedStorage(memberName)} = new {PointerConstructedTypeName(typeName)}({NilArgument});\r\n");
                continue;
            }

            // `v T` of `Box[T]`, or `b Box[S]`: `default` unless the type argument holds an array (golib's GoTypeArgZero).
            if (!IsBlankMember(memberName) && !InitializedTypeParameterMembers.Contains(memberName) && TypeArgMayNeedConstruction(typeName, isReferenceType))
            {
                result.Append($"{TypeElemIndent}    this.{memberName} = global::go.golib.GoTypeArgZero.Of<{typeName}>();\r\n");
                continue;
            }

            if (isReferenceType || !StructTypeNeedsConstruction(typeName))
                continue;

            result.Append($"{TypeElemIndent}    ");
            result.Append($"this.{memberName} = new {typeName}({NilArgument});\r\n");
        }
    }

    private readonly Dictionary<string, bool> m_typeArgCache = new(StringComparer.Ordinal);

    // Reports whether the zero value of a member of type typeName must be built for SOME type argument: the type is one of
    // this struct's type parameters, or a converted struct that holds one of its own by value, at any depth (`Box[T]`,
    // and `Box[S]` in a struct that is not generic). The type argument decides, and only golib can ask it, so the
    // constructors read such a member through golib's GoTypeArgZero. A type whose zero is built whatever the argument is
    // answers false here: StructTypeNeedsConstruction constructs it, and its own constructor fills its type parameters.
    // A bare type parameter reports as a reference type, so it is asked first; any other reference's zero is nil.
    private bool TypeArgMayNeedConstruction(string typeName, bool isReferenceType)
    {
        if (m_typeArgCache.TryGetValue(typeName, out bool cached))
            return cached;

        bool result = TypeArgumentSubstitution.TypeArguments(StructName).Contains(typeName) ||
            !isReferenceType && !StructTypeNeedsConstruction(typeName) && HoldsTypeParameter(Context, typeName, []);

        m_typeArgCache[typeName] = result;
        return result;
    }

    // The walk of NeedsConstruction above, with one question changed: does the struct typeName names hold a type parameter
    // by value? Read from the declaration, or from the symbol of a struct that is metadata here.
    private static bool HoldsTypeParameter(GeneratorExecutionContext context, string typeName, HashSet<string> seen)
    {
        if (!seen.Add(typeName))
            return false;

        (StructDeclarationSyntax? structDecl, Compilation? compilation) = context.GetStructDeclaration(typeName);

        if (structDecl is null)
            return context.Compilation.FindTypeSymbol(typeName) is { TypeKind: TypeKind.Struct } typeSymbol && HoldsTypeParameter(typeSymbol, []);

        if (InheritedStructDefinition(structDecl) is { } definition)
            return HoldsTypeParameter(context, definition, seen);

        string[] typeParameters = TypeArgumentSubstitution.TypeParameters(structDecl);

        // A type parameter's member reports as a reference type (IsReferenceTypeOrUnconstrainedGeneric), so it is asked first.
        return structDecl.GetStructMembers(compilation!, true).Any(member =>
            GetSimpleName(member.memberName) != "_" &&
            (typeParameters.Contains(member.typeName) || !member.isReferenceType && HoldsTypeParameter(context, member.typeName, seen)));
    }

    private static bool HoldsTypeParameter(INamedTypeSymbol structType, HashSet<INamedTypeSymbol> seen)
    {
        INamedTypeSymbol definition = structType.OriginalDefinition;

        // Only a converted struct's constructor builds its members (see NeedsConstruction's symbol walk).
        if (!seen.Add(definition) || !definition.InstanceConstructors.Any(constructor =>
                constructor.DeclaredAccessibility == Accessibility.Public &&
                constructor.Parameters.Length == 1 &&
                constructor.Parameters[0].Type.Name == "NilType"))
            return false;

        return definition.GetMembers().OfType<IFieldSymbol>().Any(field =>
            !field.IsStatic && !field.IsImplicitlyDeclared && GetSimpleName(field.Name) != "_" &&
            (field.Type.TypeKind == TypeKind.TypeParameter || field.Type is INamedTypeSymbol { TypeKind: TypeKind.Struct } nested && HoldsTypeParameter(nested, seen)));
    }

    // The TYPE a pointer member declares (`ж<T>`) is abstract under the B1 per-kind split, so a
    // CONSTRUCTION of it names the standard kind instead (`new StandardBox<T>(nil)`) — the same
    // declared-type/constructed-type pairing the converter's global-address emission uses. Only an
    // OUTER pointer spelling maps (flat or `global::go.`-rooted); a pointer nested inside another
    // type's generic arguments is that type's business, and a non-pointer name passes through.
    private static string PointerConstructedTypeName(string typeName)
    {
        string flat = PointerPrefix + "<";

        if (typeName.StartsWith(flat, StringComparison.Ordinal))
            return BoxConstructPrefix + typeName.Substring(PointerPrefix.Length);

        string rooted = "global::go." + flat;

        if (typeName.StartsWith(rooted, StringComparison.Ordinal))
            return "global::go." + BoxConstructPrefix + typeName.Substring("global::go.".Length + PointerPrefix.Length);

        return typeName;
    }

    private readonly Dictionary<string, bool> m_needsConstructionCache = new(StringComparer.Ordinal);

    // Reports whether a value struct's zero value (`default(T)`) is broken — i.e. it has a
    // promoted embed (constructor-built) or a fixed-array field (`= new(N)` initializer
    // that `default` skips), directly or through a nested value-struct field — so a field of this
    // type must be constructed rather than left `default`. Only CONVERTER-GENERATED structs
    // (resolvable by syntax in this compilation) qualify: a `true` result guarantees the type has
    // the public `T(NilType)` constructor `new T(nil)` needs, and a cross-package/golib type
    // (unresolvable here) returns false so no bare `new T(nil)` is emitted for it — its own package
    // constructs it, and its default (nil slice/map/@string) is correct anyway.
    private bool StructTypeNeedsConstruction(string typeName) =>
        NeedsConstruction(Context, typeName, m_needsConstructionCache);

    // The predicate is STATIC and takes its context and cache explicitly so the ONE definition can
    // also answer for a named fixed-size ARRAY's element (TypeGenerator's Array arm — the wrapper's
    // lazy backing must construct a needy element's zero value exactly as a needy FIELD is
    // constructed here). It stays in this file because it is one rule with one set of reasons, and a
    // second copy beside InheritedTypeTemplate is the shape this repo's array work keeps paying for
    // (the converter's own arrayLengthArgs comment names the same hazard from the other side).
    //
    // The cache is a PARAMETER rather than a static field: a bare type NAME is not unique across
    // compilations (`Pointer` names a different type in half a dozen assemblies), so a process-wide
    // cache keyed on it would answer one assembly's question with another's answer. Each caller owns
    // a cache whose lifetime is one compilation.
    internal static bool NeedsConstruction(GeneratorExecutionContext context, string typeName, Dictionary<string, bool> cache)
    {
        if (cache.TryGetValue(typeName, out bool cached))
            return cached;

        bool result = NeedsConstruction(context, typeName, [], cache);
        cache[typeName] = result;
        return result;
    }

    private static bool NeedsConstruction(GeneratorExecutionContext context, string typeName, HashSet<string> seen, Dictionary<string, bool> cache)
    {
        if (cache.TryGetValue(typeName, out bool cached))
            return cached;

        // Go forbids value-type embedding cycles (infinite size), and reference fields are skipped
        // before recursion, so a cycle cannot actually occur — the guard is purely defensive.
        if (!seen.Add(typeName))
            return false;

        (StructDeclarationSyntax? structDecl, Compilation? compilation) = context.GetStructDeclaration(typeName);

        // A type whose SOURCE this compilation cannot see — the normal shape of a cross-package
        // field in a real MSBuild build, where a <ProjectReference> arrives as compiled METADATA —
        // resolves by SYMBOL instead. Leaving it `default` here is not conservative: if the type
        // carries a fixed array at any depth, `default` gives that array a NULL backing (golib's
        // deliberate zero-value discriminator), so the first pin throws "Handle is not initialized"
        // from GCHandle.AddrOfPinnedObject (math/rand/v2's ChaCha8, whose cross-package
        // chacha8rand.State holds `buf = new(32)`). Go's `new(ChaCha8)` yields 32 real zeroed words.
        if (structDecl is null)
            return context.Compilation.FindTypeSymbol(typeName) is { TypeKind: TypeKind.Struct } typeSymbol &&
                   NeedsConstruction(typeSymbol, seen, cache);

        // A defined type over a struct (`type Counts counts`) is declared `[GoType("counts")] partial
        // struct Counts;`: its members are generated by the InheritedType template, not declared in this
        // syntax, so the walk below would find none. Its zero value is the struct beneath it, which its
        // own `new Counts(nil)` constructs, so the answer is that struct's.
        if (InheritedStructDefinition(structDecl) is { } definition)
            return NeedsConstruction(context, definition, seen, cache);

        foreach ((string memberType, string memberName, bool isReferenceType, bool isProperty, _) in structDecl.GetStructMembers(compilation!, true))
        {
            if (GetSimpleName(memberName) == "_")
                continue;

            // A promoted embed surfaces as a `partial ref` PROPERTY (isProperty). Its inline slot's
            // own `default` is now a usable Go zero value, so this is CONSERVATIVE rather than
            // required: it keeps the constructor route (and therefore the converter's `new(nil)`
            // renderings, which key off the same shape) for every embed, whether or not the embedded
            // type is itself needy. Narrowing it to `NeedsConstruction(memberType, seen)` would be
            // correct and would drop some constructions, but it moves converter EMISSION and is left
            // to a change that owns that footprint.
            if (isProperty)
                return true;

            if (isReferenceType)
                continue;

            // A fixed-size array field (`[N]T` → golib `array<T>`) carries a `= new(N)` initializer
            // that `default(T)` skips, leaving a null backing.
            if (memberType.Contains("go.array<"))
                return true;

            if (NeedsConstruction(context, memberType, seen, cache))
                return true;
        }

        return false;
    }

    // The type NAME a `[GoType("<name>")]` declaration is defined over, or null when the declaration is
    // a plain struct (`[GoType]`, `[GoType("dyn")]`) or is defined over a non-struct shape (slice, map,
    // channel, array, numeric), whose default is already its zero value. TypeGenerator follows the same
    // definitions to forward a multi-level defined type's fields.
    internal static string? InheritedStructDefinition(StructDeclarationSyntax structDecl)
    {
        // The [GoType("…")] argument, or the converted declaration's definition comment.
        string? definition = structDecl.GetGoTypeDefinitionText();

        if (definition is null || definition.Length == 0 || definition == "dyn" || definition.StartsWith("[") ||
            definition.StartsWith("map[") || definition.StartsWith("chan ") || definition.StartsWith("num:"))
            return null;

        return definition;
    }

    // Symbol-based counterpart of the syntax walk above, for a type that reached us as compiled
    // METADATA. Same rule, same three triggers (promoted-embed box, fixed array, needy nested
    // value struct); only the member enumeration differs.
    private static bool NeedsConstruction(INamedTypeSymbol structType, HashSet<string> seen, Dictionary<string, bool> cache)
    {
        // `new T(nil)` is only emittable when the type actually exposes the public NilType
        // constructor the generator gives converter-produced structs — a hand-written golib struct
        // (or any other referenced type) has no such constructor, and its `default` is its correct
        // Go zero value anyway. Metadata is fully compiled, so unlike the source path this can be
        // CHECKED rather than assumed.
        if (!structType.InstanceConstructors.Any(constructor =>
                constructor.DeclaredAccessibility == Accessibility.Public &&
                constructor.Parameters.Length == 1 &&
                constructor.Parameters[0].Type.Name == "NilType"))
            return false;

        foreach (ISymbol member in structType.GetMembers())
        {
            if (member.IsStatic || member.IsImplicitlyDeclared || GetSimpleName(member.Name) == "_")
                continue;

            switch (member)
            {
                // A promoted embed's `partial ref` property — its box is constructor-allocated.
                // IsIndexer excludes a ref-returning INDEXER, which Roslyn also models as an
                // IPropertySymbol but the syntax path never saw (it matches PropertyDeclarationSyntax,
                // not IndexerDeclarationSyntax). Every golib named-slice/array wrapper declares
                // `public ref T this[nint index]`, so without this the walk called EVERY such wrapper
                // needy — `image/color.Palette`, `net.IP`, `go/scanner.ErrorList` — and emitted a
                // pointless `new Palette(nil)` whose body is just `m_value = default!`, i.e. exactly
                // the `default` it replaced.
                case IPropertySymbol { ReturnsByRef: true, IsIndexer: false }:
                    return true;
                // A converter-declared embed FIELD answers as the property form did: every embed keeps the
                // constructor route (see the syntax walk's isProperty arm), whatever its own type needs.
                case IFieldSymbol embedField when MemberMarkers.IsGoEmbedded(embedField) && StructDeclarationSyntaxExtensions.IsPromotingEmbedType(embedField.Type):
                    return true;
                case IFieldSymbol { Type: { IsReferenceType: false } fieldType }:
                {
                    // A fixed-size array field (`[N]T` → golib `array<T>`) carries a `= new(N)`
                    // initializer that `default(T)` skips, leaving a null backing.
                    if (fieldType is INamedTypeSymbol { Name: "array", Arity: 1, ContainingNamespace.Name: "go" })
                        return true;

                    if (fieldType is INamedTypeSymbol { TypeKind: TypeKind.Struct } nestedType &&
                        seen.Add(nestedType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)) &&
                        NeedsConstruction(nestedType, seen, cache))
                        return true;

                    break;
                }
            }
        }

        return false;
    }

    private void GenerateConstructor(string scope, List<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)> structMembers, StringBuilder result)
    {
        if (structMembers.Count == 0)
            return;

        result.Append("\r\n");
        result.Append($"{TypeElemIndent}{scope} {NonGenericStructName}(");
        // A needy VALUE-struct member takes a NULLABLE parameter (`onceError? rerr = default!`) so an
        // OMITTED argument is a genuine `null` sentinel the body can distinguish from a passed value —
        // a non-nullable `onceError` param can only default to the BROKEN `default(onceError)` (null
        // embed box), which the body could not tell apart from a caller-supplied zero. See the body's
        // `?? new T(nil)` reconstruction and IsNeedyValueStructMember.
        result.Append(string.Join(", ", structMembers.Select(item =>
            $"{(IsNeedyValueStructMember(item.typeName, item.isReferenceType, item.isPromotedStruct) ? $"{item.typeName}?" : item.typeName)} {item.memberName} = default!")));
        result.Append(")\r\n");
        result.Append($"{TypeElemIndent}{{\r\n");

        foreach ((string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, _) in structMembers)
        {
            // Go evaluates a composite literal's value for a blank field and never stores it: `T{1, 7, 2}` over
            // `struct{ a int; _ int; b int }` prints `{1 0 2}`. The parameter stays, since the literal passes the value.
            // The field keeps its Go zero, which the call after this loop builds for a type whose `default` is not one.
            // The same for a zero-size field (ReadOnlyZeroSizeMembers): C#'s empty struct has a byte, which is the first
            // one of the field that Go places at the same offset.
            if (IsBlankMember(memberName) || ReadOnlyZeroSizeMembers.Contains(memberName))
                continue;

            result.Append($"{TypeElemIndent}    ");

            // A POINTER embed (its member type is the reference type ж<T>) whose argument is
            // omitted arrives as a raw null; hold a nil BOX (`new ж<T>(nil)`) instead, matching
            // the NilType/parameterless constructors, so a genuine deref of the nil embed panics
            // (Go nil-pointer semantics) rather than NREs, and a nil embed compares equal
            // regardless of which constructor produced it (ж.Equals: nil == nil).
            // A VALUE embed whose argument is omitted (a keyed literal that leaves it out, Go's `embeds{N: 1}`) arrives
            // as `default(T)`, which for an embed holding a fixed-size array at any depth has no array backing: the
            // array read length 0 and its first index panicked. It is built as Go's zero instead, exactly as the
            // NilType and parameterless constructors build it (AppendZeroValueInitializers). The parameter keeps its
            // plain type, since a nullable one would change a public constructor's signature, so the omitted argument
            // is told apart by its bits: a constructed value of such a type holds the array's backing, never all zero
            // (GoOmittedEmbed.IsDefaultValue). An embed whose Go zero is all zero bytes rebuilds to the same bytes.
            string memberValue = isPromotedStruct && IsDelegateEmbed(typeName) ? memberName :
                isPromotedStruct && isReferenceType ? $"{memberName} ?? new {PointerConstructedTypeName(typeName)}({NilArgument})" :
                isPromotedStruct ? $"global::go.golib.GoOmittedEmbed.IsDefaultValue({memberName}) ? new {PointerConstructedTypeName(typeName)}({NilArgument}) : {memberName}" :
                memberName;

            // A fixed-size array member (`[N]T` → golib array<T>) carries a `= new(N)` field
            // initializer that gives the field its Go length; an OMITTED argument arrives as the
            // zero value `default!`, whose backing is null — assigning it unconditionally nulled
            // the initializer's backing, so a composite literal omitting the field (strings'
            // stringFinder{pattern:…, goodSuffixSkip:…}) left its `[256]int` unusable. Keep the
            // initializer for a zero-value argument (Go's zero `[N]T` IS the zeroed backing the
            // initializer produced); a constructed argument assigns as before.
            // A needy VALUE-struct member (a plain field whose OWN zero value is broken — its type
            // carries a promoted-embed box or fixed array at some depth) must be CONSTRUCTED when the
            // argument is omitted: `default(T)` leaves that box null and the first use NREs (io.pipe's
            // `onceError rerr/werr`, whose embedded sync.Mutex box is null → Store/Load `Lock()` NRE on
            // the goroutine, crashing io.Pipe consumers). The parameterless/NilType ctors already build
            // it via AppendZeroValueInitializers; the field-wise ctor is the last gap. The nullable
            // param makes an omitted arg a real `null`, so `?? new T(nil)` reconstructs ONLY when
            // omitted (a caller-supplied value is used as-is — no extra allocation, unchanged reference
            // semantics), exactly mirroring the POINTER-embed `memberValue` handling above.
            // A directional channel field (`<-chan T`/`chan<- T` → channel<T> Cancel = channel<T>.
            // RecvOnly) carries the SAME shape as the fixed-array case one level down: its `=
            // channel<T>.RecvOnly` field initializer already ran before this body, and a nil
            // argument — omitted or explicitly passed, Go has no other spelling for a directional
            // channel's zero value — must leave that stamped nil in place rather than overwrite it
            // with the unstamped `default!` a bare parameter produces. A non-nil argument (a real
            // channel the caller constructed) assigns as before; only the nil case defers to the
            // initializer. See GetChanDirInitializerMembers for why this is scoped to direction
            // stamps alone and never a general field-initializer fallback.
            result.Append(isPromotedStruct ?
                $"{EmbedStorage(memberName)} = {memberValue};" :
                IsFixedArrayMember(typeName, isReferenceType) ?
                    $"if ({memberName}.Source is not null)\r\n{TypeElemIndent}        this.{memberName} = {memberName};" :
                    KeepsStartValue(memberName) ?
                        $"if ({IsGivenArgument(memberName)})\r\n{TypeElemIndent}        this.{memberName} = {memberName};" :
                        IsNeedyValueStructMember(typeName, isReferenceType, isPromotedStruct) ?
                            $"this.{memberName} = {memberName} ?? new {typeName}({NilArgument});" :
                            $"this.{memberName} = {memberName};").Append("\r\n");
        }

        AppendZeroValueInitializers(result, structMembers.Where(item => IsBlankMember(item.memberName)));

        // A MIXED-VISIBILITY struct's PUBLIC subset constructor names only the exported members, so
        // every unexported member is absent from the parameter list AND the body — left at
        // `default(T)`, which is the very state the NilType/parameterless constructors call
        // AppendZeroValueInitializers to avoid. The needy ones (a promoted-embed box, or a field
        // whose own type carries a box/fixed array at some depth) are therefore broken in exactly
        // the instances a cross-package composite literal produces, and only there — which is what
        // made it survive: the same struct built by `@new<T>()`, by the all-fields internal ctor, or
        // from inside its own package is fine, so the defect reads as data-dependent rather than
        // structural. syscall.SockaddrUnix is the measured case: `&SockaddrUnix{Name: path}` left
        // `raw` default, so `raw.Path`'s `[108]int8` backing was zero-length and syscall's own
        // `if n > len(sa.raw.Path)` guard returned EINVAL before bind ever reached the kernel —
        // every AF_UNIX listen/dial on Windows failed with "invalid argument". The omitted members
        // get the same zero-value construction the parameterless ctor gives them; the all-fields
        // internal ctor omits nothing, so this adds nothing there.
        if (structMembers.Count != StructMembers.Count)
        {
            HashSet<string> named = new(structMembers.Select(item => item.memberName), StringComparer.Ordinal);

            AppendZeroValueInitializers(result, StructMembers.Where(item => !named.Contains(item.memberName)));
        }

        result.Append($"{TypeElemIndent}}}");
    }

    // A plain (non-embed) VALUE-struct member whose own zero value is broken — its type needs
    // construction (a promoted-embed box or a fixed-array backing at some depth; see
    // StructTypeNeedsConstruction), so a field-wise-ctor argument left `default` leaves that member
    // unusable. Detected identically to AppendZeroValueInitializers' predicate: not a promoted embed
    // (its box is built by the isPromotedStruct branch), not a reference (a nil pointer/interface IS
    // the correct Go zero), and not a fixed-array member (which self-heals via its own `= new(N)`
    // field initializer). Cross-package/golib types resolve false (no public NilType ctor to call),
    // matching StructTypeNeedsConstruction's conservatism, so no unconstructable `new T(nil)` is emitted.
    // An embedded defined FUNC type is a delegate, and its Go zero is nil, which is a delegate's own default: the
    // zero-value and constructor paths build nothing for it. Built as a promoted struct's box is, it was
    // `new F(nil)`, a delegate creation with no method (CS0149: gomega, ginkgo, mongo-driver, go-redis).
    private bool IsDelegateEmbed(string typeName) => Context.FindEmbeddedDelegateSymbol(typeName) is not null;

    private bool IsNeedyValueStructMember(string typeName, bool isReferenceType, bool isPromotedStruct) =>
        !isPromotedStruct && !isReferenceType &&
        !IsFixedArrayMember(typeName, isReferenceType) &&
        StructTypeNeedsConstruction(typeName);

    // The member's type IS golib's fixed-array struct (`global::go.array<…>` / `go.array<…>`) — a
    // PREFIX match, not Contains: a reference member like `ж<array<T>>` (pointer-to-array field,
    // runtime's inlineUnwinder) or a struct member merely instantiated over an array type has no
    // `Source` T[] discriminator and must keep the plain assignment.
    private static bool IsFixedArrayMember(string typeName, bool isReferenceType)
    {
        if (isReferenceType)
            return false;

        string name = typeName.StartsWith("global::", StringComparison.Ordinal) ? typeName["global::".Length..] : typeName;

        return name.StartsWith("go.array<", StringComparison.Ordinal) || name.StartsWith("array<", StringComparison.Ordinal);
    }

    private static string GetToStringImplementation((string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic) item)
    {
        return item.isReferenceType ? $"{item.memberName}?.ToString() ?? \"<nil>\"" : $"{item.memberName}.ToString()";
    }

    // The members ToString prints: every member but an alignment carrier.
    private List<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)> PrintedMembers =>
        AlignmentCarrierMembers.Count == 0 ? StructMembers : StructMembers.Where(member => !AlignmentCarrierMembers.Contains(member.memberName)).ToList();

    // The members equality and hashing read: the printed ones but the blank fields, since Go's == compares "corresponding
    // non-blank field values". The two read one list, so values that compare equal are one map key.
    private List<(string typeName, string memberName, bool isReferenceType, bool isPromotedStruct, bool isPublic)> ComparedMembers =>
        PrintedMembers.Where(member => !IsBlankMember(member.memberName)).ToList();

    private string CompareFields => ComparedMembers.Count == 0 ? "true /* empty */" :
        HasEqualityOperators || EqualityFallbackMembers is not null ?
            string.Join(" &&\r\n            ", CompareList) :
            "false /* missing equality constraints */";

    // Qualify the left operand with `this.` so a field whose name collides with the `Equals`
    // parameter (`other`) compares the field-to-field, not parameter-to-field. e.g. a struct with
    // a field literally named `other` would otherwise emit `other == other.other` — binding the
    // left `other` to the parameter (CS0019). `this.other == other.other` is unambiguous.
    // A member in EqualityFallbackMembers has no legal == for its type (it depends on an
    // unconstrained type parameter), so it compares via golib's AreEqual — the same routing the
    // converter emits for Go == on any type-parameter operand: EqualityComparer speed on value
    // types but IEEE semantics on floats (EqualityComparer alone reports NaN equal to itself,
    // inverting Go) and typed-null/runtime-type semantics on reference and interface arguments.
    private IEnumerable<string> CompareList => ComparedMembers.Select(member =>
        EqualityFallbackMembers?.Contains(member.memberName) == true ?
            $"global::go.builtin.AreEqual(this.{member.memberName}, other.{member.memberName})" :
            $"this.{member.memberName} == other.{member.memberName}");

    // One go.golib.HashCode.Combine call over the members, eight at most: past eight, nested calls of eight, so every
    // member keeps its static type. golib's typed overloads hash an interface-typed member as Go's map hashes an
    // interface part (unwrapped, an unhashable dynamic value refused), and every other member as itself; the params
    // form cannot tell a slice FIELD from an `any` field holding a slice.
    public string HashCode => StructMembers.Count == 0 ? "base.GetHashCode()" : ComparedMembers.Count == 0 ? "0" :
        ComparedMembers.Count <= 8 ?
            $"""
            global::go.golib.HashCode.Combine(
                        {ParamList})
            """ :
            CombineNested([.. ComparedMembers.Select(member => member.memberName)]);

    private string ParamList => string.Join(",\r\n            ", ComparedMembers.Select(member => member.memberName));

    private static string CombineNested(IReadOnlyList<string> parts) => parts.Count <= 8 ?
        $"global::go.golib.HashCode.Combine({string.Join(", ", parts)})" :
        CombineNested([.. parts.Select((part, index) => (part, index)).GroupBy(item => item.index / 8)
            .Select(group => CombineNested([.. group.Select(item => item.part)]))]);

    // The fields holding a type parameter by value that the converter gave a start value (see GetInitializedTypeParameterMembers):
    // the constraint states an array type, `[T ~[4]byte]`, whose length the type argument alone does not carry.
    public HashSet<string> InitializedTypeParameterMembers = [];

    // Whether an omitted argument leaves the member's field initializer standing.
    private bool KeepsStartValue(string memberName) =>
        ChanDirInitializerMembers.Contains(memberName) || InitializedTypeParameterMembers.Contains(memberName);

    // The test that a constructor's argument for such a member was given. A value over an array holds the array's storage, so its
    // bits are never all zero.
    private string IsGivenArgument(string memberName) => InitializedTypeParameterMembers.Contains(memberName) ?
        $"!global::go.golib.GoOmittedEmbed.IsDefaultValue({memberName})" : $"{memberName} != {NilArgument}";
}
