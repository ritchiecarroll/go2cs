// StructDeclarationSyntaxExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using go2cs.Templates.StructType;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs;

public static class StructDeclarationSyntaxExtensions
{
    /// <summary>
    /// Whether an EMBEDDED field of <paramref name="type"/> promotes members: a converted Go type, or a pointer to
    /// one. An embedded interface (its methods are providers, not promoted members) and an embedded predeclared
    /// type (a C# primitive, golib's own <c>@string</c>, <c>uintptr</c>, <c>complex64</c>…, or the BCL's
    /// <c>System.Numerics.Complex</c>, which is <c>complex128</c>) promote nothing and stay plain marked fields, as they
    /// were before embeds were converter-declared.
    /// </summary>
    public static bool IsPromotingEmbedType(ITypeSymbol? type)
    {
        if (type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments: [var element] })
            type = element;

        // Any defined type the converter wrote (a struct, a defined numeric/slice/map wrapper, a defined func type's
        // delegate) promotes its methods; only an interface and a predeclared type do not. complex128 is the one
        // predeclared type that is neither a C# special type nor golib's: taken for a converted struct, an embedded
        // complex128 was built as `new System.Numerics.Complex(nil)` (CS7036, text/template/parse's numberTest).
        return type is INamedTypeSymbol { TypeKind: not (TypeKind.Interface or TypeKind.Error or TypeKind.TypeParameter), SpecialType: SpecialType.None } named &&
               named.ContainingAssembly?.Name != "golib" &&
               !IsPredeclaredComplex128(named);
    }

    // System.Numerics.Complex, the type go2cs maps Go's predeclared complex128 to (golib's `complex128` alias).
    private static bool IsPredeclaredComplex128(INamedTypeSymbol type) =>
        type is { Name: "Complex", ContainingNamespace: { Name: "Numerics", ContainingNamespace: { Name: "System", ContainingNamespace.IsGlobalNamespace: true } } };

    /// <summary>
    /// Whether <paramref name="member"/> is a converter-declared promoting embed FIELD (not the legacy
    /// <c>partial ref</c> property), the one form whose storage and accessor the generator must not declare.
    /// </summary>
    public static bool IsDeclaredEmbedField(this StructDeclarationSyntax structDeclaration, string memberName) =>
        structDeclaration.Members.OfType<FieldDeclarationSyntax>().Any(declared =>
            MemberMarkers.HasEmbed(declared) && declared.Declaration.Variables.Any(variable => variable.Identifier.Text == memberName));

    public static List<(string typeName, string fieldName, bool isReferenceType)> GetStructFields(
        this StructDeclarationSyntax structDeclaration, 
        GeneratorExecutionContext context)
    {
        // Obtain the SemanticModel from the context
        SemanticModel semanticModel = context.Compilation.GetSemanticModel(structDeclaration.SyntaxTree);

        List<(string typeName, string fieldName, bool isReferenceType)> fields = [];

        foreach (FieldDeclarationSyntax? fieldDeclaration in structDeclaration.Members.OfType<FieldDeclarationSyntax>())
        {
            if (fieldDeclaration.Modifiers.Any(SyntaxKind.StaticKeyword))
                continue;

            TypeInfo typeInfo = semanticModel.GetTypeInfo(fieldDeclaration.Declaration.Type);
            ITypeSymbol? typeSymbol = typeInfo.Type;
            string fullyQualifiedTypeName = typeSymbol?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? "object";

            // Determine if the type is a reference type or an unconstrained generic type
            bool isReferenceType = IsReferenceTypeOrUnconstrainedGeneric(typeSymbol);

            foreach (VariableDeclaratorSyntax variable in fieldDeclaration.Declaration.Variables)
                fields.Add((fullyQualifiedTypeName, variable.Identifier.Text, isReferenceType));
        }

        return fields;
    }

    public static List<(string typeName, string propertyName, bool isReferenceType)> GetStructProperties(
        this StructDeclarationSyntax structDeclaration, 
        GeneratorExecutionContext context)
    {
        SemanticModel semanticModel = context.Compilation.GetSemanticModel(structDeclaration.SyntaxTree);
        List<(string typeName, string propertyName, bool isReferenceType)> properties = [];

        foreach (PropertyDeclarationSyntax? propertyDeclaration in structDeclaration.Members.OfType<PropertyDeclarationSyntax>())
        {
            if (propertyDeclaration.Modifiers.Any(SyntaxKind.StaticKeyword))
                continue;

            TypeSyntax propertyType = propertyDeclaration.Type is RefTypeSyntax refType ? refType.Type : propertyDeclaration.Type;
            TypeInfo typeInfo = semanticModel.GetTypeInfo(propertyType);
            ITypeSymbol? typeSymbol = typeInfo.Type;
            string fullyQualifiedTypeName = typeSymbol?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? "object";

            // Determine if the type is a reference type or an unconstrained generic type
            bool isReferenceType = IsReferenceTypeOrUnconstrainedGeneric(typeSymbol);

            properties.Add((fullyQualifiedTypeName, propertyDeclaration.Identifier.Text, isReferenceType));
        }

        return properties;
    }

    // Gets fields and properties of a struct, maintaining the order in which they are defined
    public static List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> GetStructMembers(
        this StructDeclarationSyntax structDeclaration,
        Compilation compilation,
        bool filterToRefProperties = false)
    {
        SemanticModel semanticModel = compilation.GetSemanticModel(structDeclaration.SyntaxTree);
        List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> members = [];

        // A layout twin's Go field is listed once, as the twin (below). The converter also declares a by-value property
        // under the Go name beside the twin's storage; that property IS the twin, so it is not listed a second time
        // (a defined type over the struct forwarded it twice, CS0102).
        foreach (MemberDeclarationSyntax member in structDeclaration.Members)
        {
            if (member.Modifiers.Any(SyntaxKind.StaticKeyword))
                continue;

            switch (member)
            {
                case PropertyDeclarationSyntax propertyDeclaration:
                    {
                        if (filterToRefProperties && propertyDeclaration.Type.Kind() != SyntaxKind.RefType)
                            continue;

                        if (TwinFields.IsTwinProperty(propertyDeclaration))
                            continue;

                        TypeSyntax propertyType = propertyDeclaration.Type is RefTypeSyntax refType ? refType.Type : propertyDeclaration.Type;
                        TypeInfo typeInfo = semanticModel.GetTypeInfo(propertyType);
                        ITypeSymbol? typeSymbol = typeInfo.Type;
                        string fullyQualifiedTypeName = typeSymbol?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? "object";

                        // Determine if the type is a reference type or an unconstrained generic type
                        bool isReferenceType = IsReferenceTypeOrUnconstrainedGeneric(typeSymbol);

                        members.Add((fullyQualifiedTypeName, propertyDeclaration.Identifier.Text, isReferenceType, true, IsMemberTypePublic(typeSymbol)));

                        break;
                    }
                case FieldDeclarationSyntax fieldDeclaration when TwinFields.TryGet(fieldDeclaration, semanticModel, out ITypeSymbol? twinType, out _, out string twinMember):
                    {
                        // A layout twin is the Go field it stores: its generic struct type, never an embed (TwinFields).
                        // Code generated into the struct reaches it by its C# name, the property beside the storage.
                        members.Add((twinType!.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), Common.EscapeCsKeyword(twinMember), false, false, IsMemberTypePublic(twinType)));

                        break;
                    }
                case FieldDeclarationSyntax fieldDeclaration:
                    {
                        TypeInfo typeInfo = semanticModel.GetTypeInfo(fieldDeclaration.Declaration.Type);
                        ITypeSymbol? typeSymbol = typeInfo.Type;
                        string fullyQualifiedTypeName = typeSymbol?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? "object";

                        // Determine if the type is a reference type or an unconstrained generic type
                        bool isReferenceType = IsReferenceTypeOrUnconstrainedGeneric(typeSymbol);
                        bool isPublic = IsMemberTypePublic(typeSymbol);

                        // A converter-declared EMBED (`/*embed*/ public T T;`, `/*embed*/ public ж<T> T;`) reports as
                        // the promoted struct a `partial ref` embed property reports as: the field IS its storage
                        // and its accessor, so the generator promotes through it and declares neither.
                        bool isEmbed = MemberMarkers.HasEmbed(fieldDeclaration) && IsPromotingEmbedType(typeSymbol);

                        foreach (VariableDeclaratorSyntax variable in fieldDeclaration.Declaration.Variables)
                            members.Add((fullyQualifiedTypeName, variable.Identifier.Text, isReferenceType, isEmbed, isPublic));

                        break;
                    }
            }
        }

        return members;
    }

    // Reports whether a FORWARDED member's own type is effectively public — the same question
    // ImplementGenerator.AdapterSidePublic and ImplicitConvGenerator ask of a type they are about to
    // expose through a generated public member (Common.EffectiveScopeIsPublic), asked here of a
    // struct member a wrapper type forwards. A wrapper's forwarded field/property accessor
    // (InheritedTypeTemplate.ForwardedMembers) must not be emitted `public` over an internal
    // PRODUCTION type (CS0050/CS0053) — e.g. runtime's white-box `MSpan` bridge (`type MSpan =
    // mspan`, exported so tests can use it) forwarding `mspan`'s unexported `gcBits`/`mutex`/
    // `special`/`addrRange` fields, whose OWN types stay internal even though the bridge struct
    // around them is deliberately public.
    //
    // EffectiveScopeIsPublic alone answers only for the type SYMBOL handed to it, which is wrong for
    // a CONSTRUCTED GENERIC: `ж<mspan>`'s own DeclaredAccessibility is golib's `ж<T>` definition
    // (always public) — it says nothing about the TYPE ARGUMENT `mspan` substituted in, which stays
    // internal. A public accessor returning `ж<mspan>` is still CS0053 for exactly that argument, so
    // every type argument is checked too (recursively — a generic can nest, `slice<ж<mspan>>`), the
    // same peeling `typeReferencesUnexportedProductionNamed` (typeAccessibilityOperations.go) does on
    // the converter's own, parallel Go-side version of this question.
    public static bool IsMemberTypePublic(ITypeSymbol? typeSymbol)
    {
        if (typeSymbol is null)
            return false;

        if (!Common.EffectiveScopeIsPublic(typeSymbol, Common.GetSimpleName(typeSymbol.Name, dropCollisionPrefix: true)))
            return false;

        if (typeSymbol is INamedTypeSymbol { IsGenericType: true } named)
        {
            foreach (ITypeSymbol typeArg in named.TypeArguments)
            {
                if (!IsMemberTypePublic(typeArg))
                    return false;
            }
        }

        if (typeSymbol is IArrayTypeSymbol arrayType)
            return IsMemberTypePublic(arrayType.ElementType);

        return true;
    }

    /// <summary>
    /// Gets the names of the struct's instance members (the same set <see cref="GetStructMembers"/>
    /// enumerates with <c>filterToRefProperties</c>) whose type cannot appear in a C# <c>==</c>
    /// comparison — the members the generated <c>Equals</c> must compare via golib's
    /// <c>AreEqual</c> instead. Consulted only for a GENERIC struct
    /// that failed the whole-struct <c>IEqualityOperators</c> gate: the gate disqualified the ENTIRE
    /// struct when ANY type parameter lacked the constraint, emitting a constant-<c>false</c> Equals
    /// that broke every field-independent comparison (unique's <c>Handle&lt;T&gt;</c> holds only a
    /// <c>ж&lt;T&gt;</c>, whose pointer-identity <c>==</c> is valid for every T — yet no two handles
    /// ever compared equal, contradicting the type's documented contract).
    /// </summary>
    public static HashSet<string> GetEqualityFallbackMembers(
        this StructDeclarationSyntax structDeclaration,
        Compilation compilation)
    {
        SemanticModel semanticModel = compilation.GetSemanticModel(structDeclaration.SyntaxTree);
        INamedTypeSymbol? equalityOperators = compilation.GetTypeByMetadataName("System.Numerics.IEqualityOperators`3");
        HashSet<string> fallbackMembers = new(StringComparer.Ordinal);

        foreach (MemberDeclarationSyntax member in structDeclaration.Members)
        {
            if (member.Modifiers.Any(SyntaxKind.StaticKeyword))
                continue;

            switch (member)
            {
                case PropertyDeclarationSyntax propertyDeclaration:
                {
                    // Same membership as GetStructMembers(filterToRefProperties: true): only the
                    // promoted-embed `partial ref` properties participate in the comparison.
                    if (propertyDeclaration.Type is not RefTypeSyntax refType)
                        continue;

                    if (!SupportsEqualityOperator(semanticModel.GetTypeInfo(refType.Type).Type, equalityOperators))
                        fallbackMembers.Add(propertyDeclaration.Identifier.Text);

                    break;
                }
                case FieldDeclarationSyntax fieldDeclaration:
                {
                    if (SupportsEqualityOperator(semanticModel.GetTypeInfo(fieldDeclaration.Declaration.Type).Type, equalityOperators))
                        continue;

                    foreach (VariableDeclaratorSyntax variable in fieldDeclaration.Declaration.Variables)
                        fallbackMembers.Add(variable.Identifier.Text);

                    break;
                }
            }
        }

        return fallbackMembers;
    }

    /// <summary>
    /// Gets the names of the struct's instance members whose type is a Go INTERFACE — <c>any</c>
    /// included — for which C#'s <c>==</c> compiles but means the WRONG THING, so the generated
    /// <c>Equals</c> must compare them through golib's <c>AreEqual</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This is the one member kind where "== compiles" and "== is Go's relation" come apart, and the
    /// sibling <see cref="GetEqualityFallbackMembers"/> deliberately answers the first question only.
    /// C# <c>==</c> on an interface or <c>object</c> operand is REFERENCE identity; Go compares two
    /// interface values by DYNAMIC TYPE and dynamic value, which is what <c>builtin.AreEqual</c>
    /// implements and what the converter already emits for a bare Go <c>==</c> between interface
    /// operands. A struct with an interface-typed field therefore compared equal only to itself —
    /// and because a struct's <c>Equals</c> is also what a map LOOKUP calls, such a struct could
    /// never be found under a key it had itself been stored under.
    /// </para>
    /// <para>
    /// The measured consumer is encoding/json's cycle detector, whose slice arm keys
    /// <c>e.ptrSeen</c> on <c>struct{ ptr any; len int }</c>. The lookup never matched, no cycle was
    /// reported for a self-referential slice, and the encoder recursed until the process died. Its
    /// map arm survived only because that key is the pointer ITSELF rather than a struct around it.
    /// </para>
    /// <para>
    /// Interfaces only. A <c>ж&lt;T&gt;</c>, a named-pointer wrapper and a delegate are reference
    /// types too and each keeps <c>==</c>: pointer identity IS Go's pointer relation, and a Go struct
    /// holding a func is not comparable at all, so no valid Go program observes that member's answer.
    /// </para>
    /// </remarks>
    public static HashSet<string> GetInterfaceValueMembers(
        this StructDeclarationSyntax structDeclaration,
        Compilation compilation)
    {
        SemanticModel semanticModel = compilation.GetSemanticModel(structDeclaration.SyntaxTree);
        HashSet<string> interfaceMembers = new(StringComparer.Ordinal);

        foreach (MemberDeclarationSyntax member in structDeclaration.Members)
        {
            if (member.Modifiers.Any(SyntaxKind.StaticKeyword))
                continue;

            switch (member)
            {
                case PropertyDeclarationSyntax propertyDeclaration:
                {
                    // Same membership as GetStructMembers(filterToRefProperties: true): only the
                    // promoted-embed `partial ref` properties participate in the comparison.
                    if (propertyDeclaration.Type is RefTypeSyntax refType &&
                        IsGoInterfaceValue(semanticModel.GetTypeInfo(refType.Type).Type))
                    {
                        interfaceMembers.Add(propertyDeclaration.Identifier.Text);
                    }

                    break;
                }
                case FieldDeclarationSyntax fieldDeclaration:
                {
                    if (!IsGoInterfaceValue(semanticModel.GetTypeInfo(fieldDeclaration.Declaration.Type).Type))
                        continue;

                    foreach (VariableDeclaratorSyntax variable in fieldDeclaration.Declaration.Variables)
                        interfaceMembers.Add(variable.Identifier.Text);

                    break;
                }
            }
        }

        return interfaceMembers;
    }

    /// <summary>
    /// Gets the names of the struct's fields whose initializer is specifically a directional
    /// channel STAMP — <c>channel&lt;T&gt;.RecvOnly</c> or <c>channel&lt;T&gt;.SendOnly</c>, the
    /// converter's emission for a <c>&lt;-chan T</c>/<c>chan&lt;- T</c> struct field (e.g.
    /// <c>net/http</c>'s <c>Request.Cancel</c>) -- or a cargo-carrying nil,
    /// <c>channel&lt;…&gt;.Nil(ChanCargo.Of(…))</c>, its emission for a channel-of-channels field
    /// whose direction chain a stamp cannot hold. Unlike a VALUE initializer, this is TYPE cargo:
    /// Go's zero value for a directional channel field is the direction-stamped nil, not a bare
    /// unstamped one, and that holds for the field REGARDLESS of whether a caller's argument was
    /// omitted or explicitly nil — there is no Go-expressible way to store a differently-directioned
    /// nil into a <c>&lt;-chan T</c>-typed slot. <see cref="GenerateConstructor"/> consults this to
    /// decide when a field-wise constructor's assignment must be skipped for a nil argument (letting
    /// the field initializer that already ran stand), matching the fixed-array member's own
    /// zero-argument handling — never for a general "any field with an initializer" case, which
    /// would wrongly let a value initializer (a field defaulting to a nonzero constant) override an
    /// explicitly-passed zero.
    /// </summary>
    /// <remarks>
    /// Named-argument default values must be compile-time constants, so this cannot be expressed as
    /// a parameter default (`Cancel = channel&lt;EmptyStruct&gt;.RecvOnly` does not compile) — the
    /// fix lives in the constructor BODY, which is why this returns names for GenerateConstructor to
    /// consult rather than feeding AppendConstructorSignature.
    /// </remarks>
    public static HashSet<string> GetChanDirInitializerMembers(
        this StructDeclarationSyntax structDeclaration)
    {
        HashSet<string> chanDirMembers = new(StringComparer.Ordinal);

        foreach (MemberDeclarationSyntax member in structDeclaration.Members)
        {
            if (member is not FieldDeclarationSyntax { Declaration.Type: GenericNameSyntax { Identifier.Text: "channel" } } fieldDeclaration)
                continue;

            foreach (VariableDeclaratorSyntax variable in fieldDeclaration.Declaration.Variables)
            {
                // A channel-of-channels field's direction chain rides the same way, as a cargo-carrying nil
                // (`= channel<...>.Nil(ChanCargo.Of(...))`): a nil argument must leave it standing too, or
                // `S{x: nil}` prints `chan chan string` where Go prints the field's own type (2026-11-29,
                // ChanDirectionChain's literal rows).
                if (variable.Initializer?.Value is MemberAccessExpressionSyntax { Name.Identifier.Text: "RecvOnly" or "SendOnly" }
                    or InvocationExpressionSyntax { Expression: MemberAccessExpressionSyntax { Name.Identifier.Text: "Nil" } })
                    chanDirMembers.Add(variable.Identifier.Text);
            }
        }

        return chanDirMembers;
    }

    /// <summary>
    /// The fields with an initializer whose type is one of the struct's type parameters, or a struct over one that is lifted
    /// out of this declaration (<c>Queue_item&lt;T&gt;</c>). The converter writes one where the constraint states an array type,
    /// <c>[T ~[4]byte]</c>: the length of the field's zero, which the type argument alone does not carry
    /// (src/go2cs/arrayTypeArgZero.go, arrayCoreZero). An array or a channel has rules of its own.
    /// </summary>
    public static HashSet<string> GetInitializedTypeParameterMembers(this StructDeclarationSyntax structDeclaration)
    {
        string[] typeParameters = TypeArgumentSubstitution.TypeParameters(structDeclaration);

        return new HashSet<string>(structDeclaration.Members
            .OfType<FieldDeclarationSyntax>()
            .Where(field => field.Declaration.Type switch
            {
                IdentifierNameSyntax type => typeParameters.Contains(type.Identifier.Text),
                GenericNameSyntax { Identifier.Text: not ("array" or "channel") } type => type.TypeArgumentList.Arguments
                    .OfType<IdentifierNameSyntax>().Any(argument => typeParameters.Contains(argument.Identifier.Text)),
                _ => false
            })
            .SelectMany(field => field.Declaration.Variables)
            .Where(variable => variable.Initializer is not null)
            .Select(variable => variable.Identifier.Text), StringComparer.Ordinal);
    }

    /// <summary>
    /// The members the converter emitted READONLY under an explicit layout: the Go ZERO-SIZE fields of the
    /// zero-size-field layout arc (src/go2cs/zeroSizeFieldLayout.go). Only that arc emits `readonly` fields
    /// under <c>[StructLayout(LayoutKind.Explicit)]</c>, and the arc is bounded to unmanaged structs, so the
    /// constructor-initialized readonly embed boxes (managed) can never appear here.
    /// </summary>
    // Whether the struct carries [GoInlineLayout]: the converter admitted it to inline arrays
    // (docs/phase4/DESIGN-array-value-storage.md, 7.7.4), so the generator implements golib's IGoManagedLayout for it.
    public static bool HasGoInlineLayout(this StructDeclarationSyntax structDeclaration) =>
        structDeclaration.AttributeLists
            .SelectMany(list => list.Attributes)
            .Any(attribute => attribute.Name.ToString().Split('.').Last() is "GoInlineLayout" or "GoInlineLayoutAttribute");

    // True when an instance field carries an initializer: the struct's constructor runs it and `default` does not, so the
    // struct's Go zero value must be constructed (StructTypeTemplate.NeedsZeroConstruction).
    public static bool HasInstanceFieldInitializer(this StructDeclarationSyntax structDeclaration) =>
        structDeclaration.Members
            .OfType<FieldDeclarationSyntax>()
            .Where(field => !field.Modifiers.Any(SyntaxKind.StaticKeyword) && !field.Modifiers.Any(SyntaxKind.ConstKeyword))
            .Any(field => field.Declaration.Variables.Any(variable => variable.Initializer is not null));

    // The struct's instance fields in declaration order, each as its C# spelling (a keyword keeps its '@') and its
    // metadata name: what a managed-layout table measures and what reflection's FieldInfo.Name reads.
    public static List<(string spelling, string name)> GetInstanceFields(this StructDeclarationSyntax structDeclaration) =>
        structDeclaration.Members
            .OfType<FieldDeclarationSyntax>()
            .Where(field => !field.Modifiers.Any(SyntaxKind.StaticKeyword) && !field.Modifiers.Any(SyntaxKind.ConstKeyword))
            .SelectMany(field => field.Declaration.Variables.Select(variable => (variable.Identifier.Text, variable.Identifier.ValueText)))
            .ToList();

    // The fields the converter stamped [GoName] (a Go name that starts with the Δ rename marker), by unescaped C# name:
    // the field-box table keys a field by the Go name golib's projection reports (Common.GetGoNameStamp).
    public static Dictionary<string, string> GetGoNameMembers(this StructDeclarationSyntax structDeclaration)
    {
        Dictionary<string, string> members = new(StringComparer.Ordinal);

        foreach (FieldDeclarationSyntax field in structDeclaration.Members.OfType<FieldDeclarationSyntax>())
        {
            if (Common.GetGoNameStamp(field.AttributeLists) is not { } goName)
                continue;

            foreach (VariableDeclaratorSyntax variable in field.Declaration.Variables)
                members[variable.Identifier.ValueText] = goName;
        }

        return members;
    }

    // The same, read from a struct's symbol (a struct another assembly declares).
    public static Dictionary<string, string> GetGoNameMembers(ITypeSymbol structSymbol)
    {
        Dictionary<string, string> members = new(StringComparer.Ordinal);

        foreach (IFieldSymbol field in structSymbol.GetMembers().OfType<IFieldSymbol>())
        {
            if (Common.GetGoNameStamp(field) is { } goName)
                members[field.Name] = goName;
        }

        return members;
    }

    // The [GoAlignmentCarrier] fields: each stands for a Go [0]T field and SHARES bytes with the field Go places at the
    // same offset, so equality and hashing skip it (docs/phase4/DESIGN-array-value-storage.md, 7.6.2).
    public static HashSet<string> GetAlignmentCarrierMembers(this StructDeclarationSyntax structDeclaration) =>
        new(structDeclaration.Members
            .OfType<FieldDeclarationSyntax>()
            .Where(field => field.AttributeLists.SelectMany(list => list.Attributes)
                .Any(attribute => attribute.Name.ToString().Split('.').Last() is "GoAlignmentCarrier" or "GoAlignmentCarrierAttribute"))
            .SelectMany(field => field.Declaration.Variables.Select(variable => variable.Identifier.Text)), StringComparer.Ordinal);

    public static HashSet<string> GetReadOnlyExplicitLayoutMembers(
        this StructDeclarationSyntax structDeclaration)
    {
        HashSet<string> members = new(StringComparer.Ordinal);

        bool explicitLayout = structDeclaration.AttributeLists
            .SelectMany(list => list.Attributes)
            .Any(attribute => attribute.Name.ToString() is "StructLayout" or "StructLayoutAttribute" or "System.Runtime.InteropServices.StructLayout" &&
                              attribute.ArgumentList?.Arguments.FirstOrDefault()?.ToString().EndsWith("Explicit", StringComparison.Ordinal) == true);

        if (!explicitLayout)
            return members;

        foreach (MemberDeclarationSyntax member in structDeclaration.Members)
        {
            if (member is not FieldDeclarationSyntax fieldDeclaration || !fieldDeclaration.Modifiers.Any(SyntaxKind.ReadOnlyKeyword))
                continue;

            foreach (VariableDeclaratorSyntax variable in fieldDeclaration.Declaration.Variables)
                members.Add(variable.Identifier.Text);
        }

        return members;
    }

    // The metadata twin of GetReadOnlyExplicitLayoutMembers: a readonly INSTANCE field of a converted struct can only be a
    // zero-size one that shares its offset. By C# name, escaped as GetForeignStructMembers gives it.
    public static HashSet<string> GetReadOnlyInstanceFields(INamedTypeSymbol structType) =>
        new(structType.GetMembers().OfType<IFieldSymbol>()
            .Where(field => field.IsReadOnly && !field.IsStatic)
            .Select(field => Common.EscapeCsKeyword(field.Name)), StringComparer.Ordinal);

    // A Go interface value: a C# interface, or `object` — which is how `any` is spelled.
    private static bool IsGoInterfaceValue(ITypeSymbol? type)
    {
        return type is not null && (type.TypeKind == TypeKind.Interface || type.SpecialType == SpecialType.System_Object);
    }

    // Reports whether `left == right` COMPILES for operands of this type — the per-member question
    // the fallback set is built from. Deliberately about compilability, not semantics: wherever ==
    // is legal it is emitted, matching what a NON-generic struct's memberwise compare has always
    // done for the same member type. The one member kind where compilability and SEMANTICS diverge
    // is handled separately — see GetInterfaceValueMembers.
    private static bool SupportsEqualityOperator(ITypeSymbol? type, INamedTypeSymbol? equalityOperators)
    {
        if (type is null)
            return false;

        // A type parameter supports == only through a constraint carrying the static abstract
        // operator (IEqualityOperators<T, T, bool>). ANY one qualifying constraint suffices for
        // C# operator resolution — unlike the whole-struct gate, which requires EVERY constraint
        // of every parameter to qualify. Checked before IsReferenceType: a class-constrained
        // parameter is a "reference type" whose reference-== is farther from Go semantics than
        // AreEqual's typed dispatch.
        if (type is ITypeParameterSymbol typeParameter)
        {
            return equalityOperators is not null &&
                   typeParameter.ConstraintTypes.Any(constraint => TypeDeclarationSyntaxExtensions.ImplementsInterface(constraint, equalityOperators));
        }

        // Reference types (classes incl. ж<T> and unsafe.Pointer, interfaces, arrays, delegates):
        // == always compiles — user-defined where declared, reference equality otherwise.
        if (type.IsReferenceType)
            return true;

        // Enums, native pointers and function pointers compare with built-in ==.
        if (type.TypeKind is TypeKind.Enum or TypeKind.Pointer or TypeKind.FunctionPointer)
            return true;

        if (type is not INamedTypeSymbol namedType)
            return false;

        // Built-in value types (bool, char, the numerics, nint/nuint, decimal, DateTime, …).
        if (namedType.SpecialType != SpecialType.None)
            return true;

        // A [GoType] struct ALWAYS receives a same-type operator == (StructTypeTemplate and
        // InheritedTypeTemplate both emit it unconditionally). The attribute — not the operator —
        // must be the test for a struct of THIS compilation: its generated operator does not exist
        // yet while this generator is running, so a member scan cannot see it.
        if (namedType.OriginalDefinition.GetAttributes().Any(attribute =>
                attribute.AttributeClass is { Name: "GoTypeAttribute", ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } }) ||
            namedType.OriginalDefinition.IsConvertedGoTypeSymbol())
        {
            return true;
        }

        // Any other value type (golib's slice/map/array/@string/…, arriving as metadata) qualifies
        // only by actually declaring a same-type operator ==.
        return namedType.GetMembers("op_Equality").OfType<IMethodSymbol>().Any(op =>
            op.Parameters.Length == 2 &&
            SymbolEqualityComparer.Default.Equals(op.Parameters[0].Type.OriginalDefinition, namedType.OriginalDefinition) &&
            SymbolEqualityComparer.Default.Equals(op.Parameters[1].Type.OriginalDefinition, namedType.OriginalDefinition));
    }

    /// <summary>
    /// METADATA counterpart to <see cref="GetStructMembers"/>: the members of a struct whose SOURCE
    /// this compilation cannot see, read from its type SYMBOL. Same tuple shape, so a caller can use
    /// either resolution interchangeably.
    /// </summary>
    /// <remarks>
    /// A real MSBuild build hands a <c>&lt;ProjectReference&gt;</c> to the compiler as compiled
    /// metadata, so the syntax walk resolves NOTHING cross-assembly — which is why a defined type over
    /// a foreign struct (<c>type index Index</c> in a white-box <c>_test.go</c>, or a plain
    /// <c>type P otherpkg.Point</c>) forwarded no members and every field selection on it was CS1061.
    /// Membership mirrors <c>StructTypeTemplate.getMetadataStructFields</c>: instance FIELDS plus the
    /// REF-RETURNING properties a referenced assembly's generated wrapper exposes for its embedded and
    /// promoted members. Visibility is decided by <see cref="Compilation.IsSymbolAccessibleWithin"/>
    /// rather than a public-only test, which is exactly Go's own rule projected into C#: an exported
    /// field is public and always forwards, while an unexported one is internal and forwards only where
    /// C# can reach it — i.e. the friend (<c>InternalsVisibleTo</c>) test assembly, which is precisely
    /// the same-Go-package case where Go permits the selection.
    /// </remarks>
    public static List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> GetForeignStructMembers(
        INamedTypeSymbol structType,
        Compilation compilation)
    {
        List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> members = [];

        foreach (ISymbol member in structType.GetMembers())
        {
            if (member.IsStatic || member.IsImplicitlyDeclared || Common.GetSimpleName(member.Name) == "_")
                continue;

            // A layout twin is the Go field it stores (TwinFields): its storage is internal, and its C# name is reached
            // through the declaring assembly's extension property, public when the Go field is exported.
            if (member is IFieldSymbol twinField && TwinFields.TryGet(twinField, out ITypeSymbol? twinType, out string twinName, out string twinMember))
            {
                if (char.IsUpper(twinName[0]) || compilation.IsSymbolAccessibleWithin(member, compilation.Assembly))
                    members.Add((twinType!.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), Common.EscapeCsKeyword(twinMember), false, false, IsMemberTypePublic(twinType)));

                continue;
            }

            if (!compilation.IsSymbolAccessibleWithin(member, compilation.Assembly))
                continue;

            ITypeSymbol? memberType = member switch
            {
                IFieldSymbol field => field.Type,
                // Only a REF-RETURNING, non-indexer property is a converted struct's member surface
                // (the embed accessor and its promoted field accessors); a by-value property is
                // generator scaffolding (`Value` on a wrapper) and must not be forwarded.
                IPropertySymbol { ReturnsByRef: true, IsIndexer: false } property when !TwinFields.IsTwinProperty(property) => property.Type,
                _ => null
            };

            if (memberType is null)
                continue;

            members.Add((
                memberType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat),
                // GetStructMembers's SOURCE-based sibling reads syntax Identifier.Text, which already
                // carries the converter's own `@`-escape when the Go field name is a C# keyword
                // (pageCache's `base` field declares as `@base`). A SYMBOL's .Name never does — escape
                // it here so a forwarded keyword-named field (runtime's white-box PageCache/AddrRange
                // wrappers over pageCache.base/addrRange.base) emits `@base`, not a bare `base` that
                // parses as the base-access keyword (CS1519/CS1001/CS1002 in the generated forwarder).
                Common.EscapeCsKeyword(member.Name),
                IsReferenceTypeOrUnconstrainedGeneric(memberType),
                // An embed: the legacy `partial ref` property, or a converter-declared embed FIELD, which metadata
                // knows by the [GoMemberRecord] this generator wrote on its type (MemberMarkers.IsGoEmbedded).
                member is IPropertySymbol || member is IFieldSymbol embedField && MemberMarkers.IsGoEmbedded(embedField) && IsPromotingEmbedType(embedField.Type),
                IsMemberTypePublic(memberType)));
        }

        return members;
    }

    /// <summary>
    /// The field-box references (<c>Ꮡfield(ref S instance)</c> statics) a FOREIGN struct's generated part declares, read
    /// from metadata: its own fields', its embeds' and its PROMOTED fields', each with the shape it was generated with —
    /// a ref into the struct, or a <c>ж&lt;T&gt;</c> box rooted in the allocation a pointer embed points to. A defined
    /// type over the struct forwards them (<c>InheritedTypeTemplate.PromotedForwards</c>), since a Go <c>&amp;d.f</c>
    /// lowers to one, and <see cref="GetForeignStructMembers"/> reads instance members only.
    /// </summary>
    public static List<(string typeName, string referenceName, string scope, bool returnsBox)> GetForeignFieldReferences(
        INamedTypeSymbol structType,
        Compilation compilation)
    {
        List<(string typeName, string referenceName, string scope, bool returnsBox)> references = [];

        foreach (IMethodSymbol method in structType.GetMembers().OfType<IMethodSymbol>())
        {
            if (!method.IsStatic || method.MethodKind != MethodKind.Ordinary || !method.Name.StartsWith(AddressPrefix, StringComparison.Ordinal) ||
                method.Parameters.Length != 1 || method.Parameters[0].RefKind != RefKind.Ref || method.IsGenericMethod ||
                !SymbolEqualityComparer.Default.Equals(method.Parameters[0].Type.OriginalDefinition, structType.OriginalDefinition) ||
                !compilation.IsSymbolAccessibleWithin(method, compilation.Assembly))
            {
                continue;
            }

            string scope = method.DeclaredAccessibility == Accessibility.Public ? "public" : "internal";

            if (method.ReturnsByRef)
            {
                references.Add((method.ReturnType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), method.Name, scope, false));
            }
            else if (method.ReturnType is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } box)
            {
                references.Add((box.TypeArguments[0].ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), method.Name, scope, true));
            }
        }

        return references;
    }

    /// <summary>
    /// Those of <see cref="GetForeignFieldReferences"/> that have no accessor beside them: a promoted field that a method of
    /// <paramref name="structType"/> hides. A type defined over it does not have the method, and reaches the field through
    /// the reference.
    /// </summary>
    public static IEnumerable<(string typeName, string referenceName, string scope, bool returnsBox)> GetForeignHiddenFieldReferences(
        INamedTypeSymbol structType,
        Compilation compilation) =>
        GetForeignFieldReferences(structType, compilation).Where(reference =>
        {
            string name = reference.referenceName.Substring(AddressPrefix.Length);

            // A field named like the type has its accessor under the marked name.
            return structType.GetMembers(name).IsEmpty && name != structType.Name && structType.GetMembers($"{ShadowVarMarker}{name}").IsEmpty;
        });

    // Determine if type is a reference type or unconstrained generic type parameter
    private static bool IsReferenceTypeOrUnconstrainedGeneric(ITypeSymbol? typeSymbol)
    {
        if (typeSymbol is null)
            return true; // Default to true for safety if type is unknown

        // If it's already a reference type, return true
        if (typeSymbol.IsReferenceType)
            return true;

        // Check if it's a type parameter (generic) and has no constraints or only has reference type constraint
        return typeSymbol is ITypeParameterSymbol { HasValueTypeConstraint: false };
    }

    public static IEnumerable<MethodInfo> GetExtensionMethods(
        this StructDeclarationSyntax structDeclaration,
        Compilation compilation)
    {
        string structName = structDeclaration.Identifier.Text;

        // A GENERIC struct's receiver renders WITH its type parameters (`this ref nistCurve<Point>
        // curve`), which the bare identifier `nistCurve` never equals — so a generic struct's methods
        // matched NONE and a generic embed promoted no methods (crypto/elliptic's p256Curve embedding
        // nistCurve<Point>). Append the type-parameter list (matching the converter's `<T, …>` render)
        // so the receiver comparison in IsExtensionMethodForStruct succeeds.
        if (structDeclaration.TypeParameterList is { Parameters.Count: > 0 } typeParameterList)
            structName += $"<{string.Join(", ", typeParameterList.Parameters.Select(parameter => parameter.Identifier.Text))}>";

        structName = WithoutWhitespace(structName);
        string? packageClass = PackageClass(structDeclaration);

        // Get all extension method declarations in the compilation
        DeclarationIndex index = DeclarationIndex.Of(compilation);
        IEnumerable<MethodDeclarationSyntax> extensions = index.StaticMethods
            .Where(method => method.IsExtensionMethodForStruct(structName, packageClass, index) || RenamedReceiverParameters(method, structDeclaration, isBox: false) is not null);

        return extensions.Select(method => GetReceiverMethodInfo(method, structDeclaration, compilation, isBox: false));
    }

    /// <summary>
    /// Box-receiver counterpart to <see cref="GetExtensionMethods"/>: the struct's direct-ж primary
    /// methods (<c>static M(this ж&lt;T&gt; …)</c>), as full <see cref="MethodInfo"/>. Such a method
    /// promotes through a POINTER embed unchanged — the converter emits the embed hop
    /// <c>target.&lt;embed&gt;</c> as a <c>ж&lt;T&gt;</c>, so <c>target.&lt;embed&gt;.M()</c> binds the
    /// box receiver directly (no box hop). <see cref="IsExtensionMethodForStruct"/> matches only
    /// value-receiver forms, so these need a separate harvest — sha3's <c>cshakeState</c> embeds
    /// <c>*state</c>, whose <c>Write</c> is <c>this ж&lt;state&gt;</c>; without this it had no promoted
    /// forwarder (CS1929). Callers must gate to POINTER embeds: a VALUE embed's <c>target.&lt;embed&gt;</c>
    /// is a value that cannot bind a ж-receiver (that shape needs the box-hop form).
    /// </summary>
    public static IEnumerable<MethodInfo> GetBoxReceiverExtensionMethods(
        this StructDeclarationSyntax structDeclaration,
        Compilation compilation)
    {
        string boxType = WithoutWhitespace($"{PointerPrefix}<{DeclaredTypeText(structDeclaration)}>");
        string? packageClass = PackageClass(structDeclaration);
        DeclarationIndex index = DeclarationIndex.Of(compilation);

        return index.StaticMethods
            .Where(method =>
            {
                ParameterSyntax? firstParam = method.ParameterList.Parameters.FirstOrDefault();

                return firstParam is not null &&
                       firstParam.Modifiers.Any(m => m.IsKind(SyntaxKind.ThisKeyword)) &&
                       ReceiverIs(firstParam, boxType, packageClass, index) ||
                       RenamedReceiverParameters(method, structDeclaration, isBox: true) is not null;
            })
            .Select(method => GetReceiverMethodInfo(method, structDeclaration, compilation, isBox: true));
    }

    // Go lets each method name its receiver's type parameters itself: `func (p plain[E]) Alt(v E) E` is a method of
    // `type plain[T any] struct`. The names a method gives them, in the type's order, or null where its receiver is not
    // the generic type of this name.
    private static string[]? ReceiverParameterNames(MethodDeclarationSyntax method, string typeName, int arity, bool isBox, string? packageClass)
    {
        if (method.TypeParameterList is not { } own || method.ParameterList.Parameters.FirstOrDefault() is not { } receiver || !receiver.Modifiers.Any(SyntaxKind.ThisKeyword))
            return null;

        TypeSyntax? type = receiver.Type;

        if (isBox)
            type = type is GenericNameSyntax { Arity: 1 } box && box.Identifier.Text == PointerPrefix ? box.TypeArgumentList.Arguments[0] : null;

        if (type is QualifiedNameSyntax { Left: IdentifierNameSyntax qualifier } qualified && qualifier.Identifier.Text == packageClass)
            type = qualified.Right;

        if (type is not GenericNameSyntax generic || generic.Identifier.Text != typeName || generic.Arity != arity)
            return null;

        string[] names = generic.TypeArgumentList.Arguments.Select(argument => (argument as IdentifierNameSyntax)?.Identifier.Text ?? "").ToArray();

        return names.All(name => own.Parameters.Any(parameter => parameter.Identifier.Text == name)) ? names : null;
    }

    // The same where the names differ from the struct's own, else null.
    private static string[]? RenamedReceiverParameters(MethodDeclarationSyntax method, StructDeclarationSyntax structDeclaration, bool isBox)
    {
        if (structDeclaration.TypeParameterList is not { Parameters.Count: > 0 } declared)
            return null;

        string[]? names = ReceiverParameterNames(method, structDeclaration.Identifier.Text, declared.Parameters.Count, isBox, PackageClass(structDeclaration));

        return names is null || names.SequenceEqual(declared.Parameters.Select(parameter => parameter.Identifier.Text)) ? null : names;
    }

    // A method of the struct in the struct's own type parameter names, which a promotion through an embed substitutes.
    private static MethodInfo GetReceiverMethodInfo(MethodDeclarationSyntax method, StructDeclarationSyntax structDeclaration, Compilation compilation, bool isBox)
    {
        MethodInfo info = method.GetMethodInfo(compilation);

        if (RenamedReceiverParameters(method, structDeclaration, isBox) is not { } names)
            return info;

        Dictionary<string, string> declaredNames = new(StringComparer.Ordinal);

        for (int i = 0; i < names.Length; i++)
            declaredNames[names[i]] = structDeclaration.TypeParameterList!.Parameters[i].Identifier.Text;

        return info with
        {
            ReturnType = rename(info.ReturnType),
            Parameters = info.Parameters.Select(parameter => (rename(parameter.type), parameter.name)).ToArray(),
            GenericTypes = rename(info.GenericTypes),
            TypeConstraints = info.TypeConstraints.ToDictionary(constraint => rename(constraint.Key), constraint => constraint.Value.Select(rename).ToArray())
        };

        string rename(string typeText) => StructTypeTemplate.SubstituteTypeParameters(typeText, declaredNames);
    }

    // A struct's type as its own methods spell it in a receiver: the name with its type PARAMETERS
    // (`canonMap<T>`). The box receivers above were matched against the bare name (`ж<canonMap>`),
    // which no GENERIC struct's method ever spells, so Go 1.26 unique's `*canonMap[T]` promoted none of
    // its box-receiver methods (Load, LoadOrStore) into uniqueMap[T] -- CS1929 at unique/handle.cs:49,52.
    private static string DeclaredTypeText(StructDeclarationSyntax structDeclaration) =>
        structDeclaration.Identifier.Text + (structDeclaration.TypeParameterList?.ToString() ?? "");

    // Whether a receiver has the type written typeText (without whitespace) in packageClass. In a method holder the converter writes a type's
    // package class in front of a name that means something else there: a child namespace (`this ref store_package.store s`,
    // a type named like its package, which has a subpackage), or a type of another class. Read as another type, the struct
    // had no methods of its own: an interface it embeds answered for the methods it overrides, and a struct it embeds
    // promoted them beside its own (CS0121). Another class's type of the same name stays another type: a test assembly
    // holds both `gob_package.Point` and `gob_test_package.Point`.
    // A method declared through an alias of the type (`type alias = over`, `this alias o`) is the type's as well.
    private static bool ReceiverIs(ParameterSyntax receiver, string typeText, string? packageClass, DeclarationIndex index)
    {
        string text = receiver.Type?.ToString() ?? "";

        if (text != typeText && receiver.Type is not null)
            text = index.TypeText(receiver.Type);

        if (packageClass is not null && text != typeText)
            text = WithoutClass(text, packageClass);

        return text == typeText || text.Contains(' ') && WithoutWhitespace(text) == typeText;
    }

    // `store_package.store` and `ж<store_package.store>` without the class, but not the `sync_package.` of
    // `global::go.sync_package.Pool` or of `x_sync_package.Pool`.
    private static string WithoutClass(string typeText, string packageClass)
    {
        int start = typeText.IndexOf($"{packageClass}.", StringComparison.Ordinal);

        return start == 0 || start > 0 && typeText[start - 1] is '<' or ' ' ? typeText.Remove(start, packageClass.Length + 1) : typeText;
    }

    // The package class a struct is declared in.
    internal static string? PackageClass(StructDeclarationSyntax structDeclaration) =>
        (structDeclaration.Parent as ClassDeclarationSyntax)?.Identifier.Text;

    // Type text compared with its whitespace removed, so `Map<K,V>` and `Map<K, V>` are one spelling.
    private static string WithoutWhitespace(string typeText) =>
        string.Concat(typeText.Where(character => !char.IsWhiteSpace(character)));

    /// <summary>
    /// Gets the embedded-POINTER hop properties on the struct — the `public partial ref
    /// ж&lt;X&gt; F { get; }` members the converter emits for a Go embedded pointer field
    /// (`type rtype struct { *abi.Type }`) — as (property name, embedded type name) pairs.
    /// Method promotion through such an embed is syntax-resolved at Go call sites (the converter
    /// emits the hop `t.F.Value.M()`), so an interface member with no direct struct method must
    /// forward through the hop the same way. The embedded type name lets the caller split the
    /// hop receiver per method: direct-ж primaries bind the box field itself (`this.F.M()`).
    /// </summary>
    public static List<(string Name, string TypeName)> GetEmbeddedPointerHopNames(this StructDeclarationSyntax structDeclaration, Compilation compilation)
    {
        List<(string, string)> hops = [];
        DeclarationIndex index = DeclarationIndex.Of(compilation);

        foreach ((string name, TypeSyntax type) in structDeclaration.EmbedDeclarations(compilation))
        {
            string typeText = index.TypeText(type);

            if (typeText.StartsWith("ж<") && typeText.EndsWith(">"))
                hops.Add((name, typeText.Substring(2, typeText.Length - 3)));
        }

        return hops;
    }

    /// <summary>
    /// The struct's PROMOTING embeds as declared, in either form: a legacy <c>partial ref</c> embed property, or a
    /// converter-declared <c>/*embed*/</c> field whose type promotes (<see cref="IsPromotingEmbedType"/>; the same
    /// mark on an interface or predeclared embed promotes nothing and is not one). The field's type is read from
    /// <paramref name="compilation"/>, which must be the compilation that owns the declaration's syntax tree.
    /// </summary>
    public static IEnumerable<(string Name, TypeSyntax Type)> EmbedDeclarations(this StructDeclarationSyntax structDeclaration, Compilation compilation)
    {
        SemanticModel? semanticModel = null;

        foreach (MemberDeclarationSyntax member in structDeclaration.Members)
        {
            switch (member)
            {
                case PropertyDeclarationSyntax property when property.Modifiers.Any(modifier => modifier.IsKind(SyntaxKind.PartialKeyword)):
                    yield return (property.Identifier.Text, property.Type is RefTypeSyntax refType ? refType.Type : property.Type);
                    break;
                case FieldDeclarationSyntax field when MemberMarkers.HasEmbed(field):
                    semanticModel ??= compilation.GetSemanticModel(structDeclaration.SyntaxTree);

                    if (!IsPromotingEmbedType(semanticModel.GetTypeInfo(field.Declaration.Type).Type))
                        break;

                    foreach (VariableDeclaratorSyntax variable in field.Declaration.Variables)
                        yield return (variable.Identifier.Text, field.Declaration.Type);

                    break;
            }
        }
    }

    /// <summary>
    /// Gets the (field name, embedded type name) pairs for embedded VALUE struct fields — the
    /// converter emits an embed as a <c>partial ref</c> property whose name matches its type's
    /// simple name (<c>public partial ref CommonType CommonType {{ get; }}</c>). The TypeGenerator
    /// heap-boxes the field and emits a public static ref accessor (<c>Ꮡ{Embed}</c>), so a
    /// pointer-interface adapter can project the receiver box onto the embedded field's box.
    /// </summary>
    public static List<(string Name, string TypeName)> GetEmbeddedValueHopNames(this StructDeclarationSyntax structDeclaration, Compilation compilation)
    {
        List<(string, string)> hops = [];
        DeclarationIndex index = DeclarationIndex.Of(compilation);

        foreach ((string name, TypeSyntax type) in structDeclaration.EmbedDeclarations(compilation))
        {
            string typeText = index.TypeText(type);

            if (typeText.StartsWith("ж<") || typeText.Contains('<'))
                continue;

            // The embed has the name its type is written with, which for an alias is the alias's.
            string simpleTypeName = type.ToString();
            int lastDot = simpleTypeName.LastIndexOf('.');

            if (lastDot >= 0)
                simpleTypeName = simpleTypeName.Substring(lastDot + 1);

            if (simpleTypeName == name || ShadowVarMarker + simpleTypeName == name)
                hops.Add((name, typeText));
        }

        return hops;
    }

    /// <summary>
    /// Whether the struct declares a promoting VALUE embed that <see cref="GetEmbeddedValueHopNames"/> leaves out: a
    /// generic instantiation (<c>Gn&lt;nint&gt; Gn</c>), whose spelled type it cannot resolve. A struct with one listed
    /// hop beside such an embed has two value embeds, so a forward that assumes the listed one is the only one is
    /// wrong: Go may promote the member through the other (<c>struct{ lib.Handle; Gn[int] }</c> calls X's
    /// <c>Decode</c> through <c>Gn[int]</c>'s embedded X).
    /// </summary>
    public static bool HasUnlistedValueEmbed(this StructDeclarationSyntax structDeclaration, Compilation compilation)
    {
        HashSet<string> listed = new(structDeclaration.GetEmbeddedValueHopNames(compilation).Select(hop => hop.Name), StringComparer.Ordinal);

        return structDeclaration.EmbedDeclarations(compilation).Any(embed => !embed.Type.ToString().StartsWith("ж<") && !listed.Contains(embed.Name));
    }

    private static bool IsExtensionMethodForStruct(this MethodDeclarationSyntax method, string structName, string? packageClass, DeclarationIndex index)
    {
        ParameterSyntax? firstParam = method.ParameterList.Parameters.FirstOrDefault();

        if (firstParam is null || !firstParam.Modifiers.Any(m => m.IsKind(SyntaxKind.ThisKeyword)))
            return false;

        // `ref`, `in` and `ref readonly` are modifiers of the parameter, not of its type.
        return ReceiverIs(firstParam, structName, packageClass, index);
    }

    /// <summary>
    /// Gets the names of extension methods whose receiver is the struct's box <c>ж&lt;T&gt;</c> —
    /// the direct-ж primary form (emitted by the converter when a method needs the real receiver
    /// box, e.g. it takes the address of a receiver field). These bind on the box itself, so a
    /// pointer-interface adapter forwards to <c>m_box.M(...)</c> directly.
    /// </summary>
    public static HashSet<string> GetBoxReceiverMethodNames(
        this StructDeclarationSyntax structDeclaration,
        Compilation compilation)
    {
        return GetBoxReceiverMethodNames(DeclaredTypeText(structDeclaration), compilation, PackageClass(structDeclaration));
    }

    /// <summary>
    /// Type-name form of <see cref="GetBoxReceiverMethodNames(StructDeclarationSyntax, Compilation)"/>
    /// for types with no local declaration in hand — e.g. the TARGET of an embedded-pointer hop
    /// (os's `fileWithoutWriteTo` embeds `*File`; File's `Read` is a direct-ж primary, so the hop
    /// must bind `this.File.Read(p)`, not the deref'd value — CS1929). Only converter-emitted
    /// primaries are visible in this compilation's syntax trees (sibling-generator ж-twins are
    /// not), which is exactly the discrimination needed. <paramref name="packageClass"/> is the package class whose code
    /// writes <paramref name="typeName"/>, through which a receiver may name the type as well.
    /// </summary>
    public static HashSet<string> GetBoxReceiverMethodNames(string typeName, Compilation compilation, string? packageClass)
    {
        string boxType = WithoutWhitespace($"ж<{typeName}>");
        GenericNameSyntax? genericType = SyntaxFactory.ParseTypeName(typeName) as GenericNameSyntax;
        DeclarationIndex index = DeclarationIndex.Of(compilation);

        return new HashSet<string>(index.StaticMethods
            .Where(method =>
            {
                ParameterSyntax? firstParam = method.ParameterList.Parameters.FirstOrDefault();

                return firstParam is not null &&
                       firstParam.Modifiers.Any(m => m.IsKind(SyntaxKind.ThisKeyword)) &&
                       ReceiverIs(firstParam, boxType, packageClass, index) ||
                       genericType is not null && ReceiverParameterNames(method, genericType.Identifier.Text, genericType.Arity, isBox: true, packageClass) is not null;
            })
            .Select(method => method.Identifier.Text), StringComparer.Ordinal);
    }

    /// <summary>
    /// RETURN TYPES of the direct-ж primaries <see cref="GetBoxReceiverMethodNames(string, Compilation, string)"/>
    /// names, keyed by method name.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The name-only form above is everything the forwarding RECEIVER needs, and it was everything
    /// anyone needed until a member's DECLARED result turned out to be an interface the forwarded Go
    /// method does not return (crypto/mlkem's projected constraint — see
    /// <c>AdapterImplTemplate.ForwardResultWraps</c>). Deciding that requires the forwarded method's
    /// return type, and a direct-ж primary is invisible to <c>GetExtensionMethods</c>, so there was
    /// nowhere to read it from.
    /// </para>
    /// <para>
    /// ⚠ The spelling is <c>GlobalQualify(ToDisplayString())</c> — the SAME pair of helpers
    /// <c>GetReturnType</c> applies to a <c>MethodInfo</c>'s return type and that the interface side
    /// composes with. That is deliberate and load-bearing: the caller compares the two strings, and a
    /// comparison between two spellings of one type is the defect class this generator has already
    /// paid for on its adapter names.
    /// </para>
    /// </remarks>
    public static Dictionary<string, string> GetBoxReceiverMethodReturnTypes(string typeName, Compilation compilation, string? packageClass)
    {
        string boxType = WithoutWhitespace($"ж<{typeName}>");
        Dictionary<string, string> returnTypes = new(StringComparer.Ordinal);
        DeclarationIndex index = DeclarationIndex.Of(compilation);

        foreach (MethodDeclarationSyntax method in index.StaticMethods)
        {
            ParameterSyntax? firstParam = method.ParameterList.Parameters.FirstOrDefault();

            if (firstParam is null || !firstParam.Modifiers.Any(modifier => modifier.IsKind(SyntaxKind.ThisKeyword)) ||
                !ReceiverIs(firstParam, boxType, packageClass, index))
                continue;

            ITypeSymbol? returnSymbol = compilation.GetSemanticModel(method.SyntaxTree).GetTypeInfo(method.ReturnType).Type;

            if (returnSymbol is not null)
                returnTypes[method.Identifier.Text] = GlobalQualify(returnSymbol.ToDisplayString());
        }

        return returnTypes;
    }

    /// <summary>
    /// The SYMBOL-side twin of <see cref="GetBoxReceiverMethodReturnTypes"/>, for a struct this
    /// compilation does not declare.
    /// </summary>
    /// <remarks>
    /// <para>
    /// ⚠⚠ WITHOUT THIS, A FOREIGN STRUCT HAS NO FORWARDED RETURN TYPES AT ALL and the projected-result
    /// wrap is never even considered: both of its sources are gated on the struct's DECLARATION —
    /// <c>GetExtensionMethods</c> takes a <c>StructDeclarationSyntax</c> and the syntax scan above
    /// takes its identifier — and a foreign struct has neither. The wrap loop takes its first
    /// <c>continue</c> on the lookup and the member forwards bare.
    /// </para>
    /// <para>
    /// ⚠ THAT, NOT THE WRAP MAP'S BOUND, IS WHAT crypto/mlkem's CS0266 ×2 ACTUALLY REACHED. R reported
    /// the map's assembly bound as the cause (mailbox <c>d6d2970a2</c> §2) from an elimination over
    /// the map's own filters, and the elimination was sound about the map and silent about whether the
    /// lookup ran at all — it did not. Measured, one compilation, both before and after that bound was
    /// lifted: the LOCAL projected pair wraps and the FOREIGN one stays bare, which no change to the
    /// map can explain. The bound still had to be lifted — a foreign pair the map does not hold cannot
    /// be named once the lookup does run — so the two changes are consecutive gates, not alternatives.
    /// </para>
    /// <para>
    /// Bounded to the struct's OWN package class, which is where the converter emits a Go
    /// pointer-receiver method's box extension, and matched on the box by the same
    /// <c>named.Name == PointerPrefix</c> test the member scan below already uses rather than a second
    /// spelling of it. The return type takes the same <c>GlobalQualify(ToDisplayString())</c> pair as
    /// its syntax twin, because the caller compares the two strings.
    /// </para>
    /// </remarks>
    public static Dictionary<string, string> GetForeignBoxReceiverMethodReturnTypes(ITypeSymbol structType)
    {
        Dictionary<string, string> returnTypes = new(StringComparer.Ordinal);

        if (structType.ContainingType is not INamedTypeSymbol packageClass)
            return returnTypes;

        foreach (IMethodSymbol method in GoMethodHosts.PackageMethods(packageClass, structType))
        {
            if (!method.IsExtensionMethod || method.Parameters.Length == 0)
                continue;

            if (method.Parameters[0].Type is not INamedTypeSymbol { TypeArguments.Length: 1 } box || box.Name != PointerPrefix)
                continue;

            if (!SymbolEqualityComparer.Default.Equals(box.TypeArguments[0], structType))
                continue;

            returnTypes[method.Name] = GlobalQualify(method.ReturnType.ToDisplayString());
        }

        return returnTypes;
    }

    /// <summary>
    /// SIMPLE-NAME form of <see cref="GetBoxReceiverMethodNames(string, Compilation, string)"/>, for a struct
    /// whose declaration is METADATA-ONLY here yet which gains direct-ж primaries from THIS
    /// compilation — the `-tests` white-box friend bridge, whose internal <c>_test.go</c> methods on a
    /// referenced PRODUCTION receiver emit into the test assembly. The exact-text match cannot serve
    /// it: the bridge spells the box parameter through whatever qualification its own file needs
    /// (<c>this ж&lt;Replacer&gt;</c> via an imported alias, but <c>this
    /// ж&lt;global::go.sync_package.poolChain&gt;</c> once a <c>go/*</c> package in the closure
    /// shadows the root namespace), so the receiver is matched on the LAST dotted segment of the ж
    /// type argument instead. The simple name is only the PREFILTER: a candidate whose receiver
    /// resolves to a different type is refused (see <see cref="IsReceiverOf"/>), because a struct with
    /// no local declaration is exactly a FOREIGN one, and the consuming package may declare a type of
    /// the same simple name with its own methods (msgp's <c>Reader.Read</c> beside <c>*fwd.Reader</c>).
    /// </summary>
    public static HashSet<string> GetBoxReceiverMethodNamesBySimpleName(ITypeSymbol structType, Compilation compilation)
    {
        string simpleTypeName = structType.Name;
        HashSet<string> globalAliases = GlobalUsingAliasNames(compilation);

        return new HashSet<string>(DeclarationIndex.Of(compilation).StaticMethods
            .Where(method =>
            {
                ParameterSyntax? firstParam = method.ParameterList.Parameters.FirstOrDefault();

                if (firstParam is null || !firstParam.Modifiers.Any(m => m.IsKind(SyntaxKind.ThisKeyword)))
                    return false;

                string paramType = firstParam.Type?.ToString() ?? "";

                if (!paramType.StartsWith($"{PointerPrefix}<", StringComparison.Ordinal) || !paramType.EndsWith(">", StringComparison.Ordinal))
                    return false;

                string argument = paramType.Substring(PointerPrefix.Length + 1, paramType.Length - PointerPrefix.Length - 2);

                if (!ReceiverSpellingMayName(argument, simpleTypeName, method.SyntaxTree, globalAliases))
                    return false;

                ITypeSymbol? box = compilation.GetSemanticModel(method.SyntaxTree).GetTypeInfo(firstParam.Type!).Type;

                return IsReceiverOf(box is INamedTypeSymbol { TypeArguments.Length: 1 } pointer ? pointer.TypeArguments[0] : null, structType, argument);
            })
            .Select(method => method.Identifier.Text), StringComparer.Ordinal);
    }

    /// <summary>
    /// Ref-receiver counterpart to <see cref="GetBoxReceiverMethodNamesBySimpleName"/>: gets the
    /// names of pointer-receiver ref extension methods (<c>static M(this ref T, …)</c>)
    /// declared anywhere in the CURRENT compilation whose receiver's simple type name matches
    /// <paramref name="simpleTypeName"/>.
    /// </summary>
    /// <remarks>
    /// Needed for the same friend-bridge shape as the box scan, in the other receiver form: an
    /// internal white-box test package declares a ref-receiver method for a PRODUCTION type
    /// (crypto/tls's <c>unmarshal(this ref SessionState, …)</c>), whose declaration discovery hands
    /// back no syntax because the struct itself lives in the referenced assembly. The method still
    /// binds on the receiver box through its RecvGenerator ж-twin — generator output this generator
    /// cannot observe, so the SOURCE form is the evidence, exactly the assumption
    /// <c>MethodInfo.IsRefRecv</c> already encodes for a locally-declared struct. Matching is by the
    /// receiver's SIMPLE name for the same reason the box scan's is: the bridge spells the type
    /// through whatever qualification its own file needs. As there, the simple name only pre-filters and the
    /// bound receiver type must be <paramref name="structType"/> itself.
    /// </remarks>
    public static HashSet<string> GetRefReceiverMethodNamesBySimpleName(ITypeSymbol structType, Compilation compilation)
    {
        string simpleTypeName = structType.Name;
        HashSet<string> globalAliases = GlobalUsingAliasNames(compilation);

        return new HashSet<string>(DeclarationIndex.Of(compilation).StaticMethods
            .Where(method =>
            {
                ParameterSyntax? firstParam = method.ParameterList.Parameters.FirstOrDefault();

                if (firstParam is null ||
                    !firstParam.Modifiers.Any(m => m.IsKind(SyntaxKind.ThisKeyword)) ||
                    !firstParam.Modifiers.Any(m => m.IsKind(SyntaxKind.RefKeyword)))
                    return false;

                string paramType = firstParam.Type?.ToString() ?? "";

                if (paramType.Length == 0 || !ReceiverSpellingMayName(paramType, simpleTypeName, method.SyntaxTree, globalAliases))
                    return false;

                return IsReceiverOf(compilation.GetSemanticModel(method.SyntaxTree).GetTypeInfo(firstParam.Type!).Type, structType, paramType);
            })
            .Select(method => method.Identifier.Text), StringComparer.Ordinal);
    }

    /// <summary>
    /// Whether a simple-name receiver candidate is really <paramref name="structType"/>. A receiver
    /// that resolves to ANOTHER type — the consuming package's own same-named struct — is refused:
    /// counting its methods made the foreign adapter forward a bare <c>m_box.M()</c>, which binds only
    /// that local extension (CS1929: fiber via msgp's <c>Reader</c>, gorm's <c>DB</c>, go-mssqldb's
    /// <c>Conn</c>). An unresolved receiver is the struct's only when it spells the struct's own name: an alias that
    /// binds nothing (<c>using Gone = …missing…</c>) names no struct, though the pre-filter admits every alias. The name is
    /// compared without the verbatim <c>@</c> of a Go name that is a C# keyword (<c>ж&lt;@event&gt;</c>).
    /// </summary>
    private static bool IsReceiverOf(ITypeSymbol? receiver, ITypeSymbol structType, string spelled)
    {
        if (receiver is null || receiver.TypeKind == TypeKind.Error)
            return Common.GetSimpleName(spelled, dropGeneric: true).TrimStart('@') == structType.Name;

        return SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, structType.OriginalDefinition);
    }

    // The receiver as the method's file spells it may name the struct: its simple name without type arguments
    // (`Cache<K, V>` for a generic struct), or a using alias in scope there: one the file declares (`using Chain =
    // …poolChain;` with `this ж<Chain>`), or a GLOBAL using alias any file of the compilation declares, which is how
    // the converter writes a Go alias (sync's export_test.go `type Chain = poolChain`, with `func (c *Chain)
    // PushHead` in another test file). Only a pre-filter: the bound receiver decides (IsReceiverOf).
    private static bool ReceiverSpellingMayName(string spelled, string simpleTypeName, SyntaxTree tree, HashSet<string> globalAliases)
    {
        // A Go name that is a C# keyword is spelled verbatim (`ж<@event>`, an alias `@checked`); Symbol.Name and an alias's
        // ValueText carry no `@`, so compare without it.
        string name = Common.GetSimpleName(spelled, dropGeneric: true).TrimStart('@');

        if (name == simpleTypeName || globalAliases.Contains(name))
            return true;

        return tree.GetRoot()
            .DescendantNodes(node => node is CompilationUnitSyntax or BaseNamespaceDeclarationSyntax)
            .OfType<UsingDirectiveSyntax>()
            .Any(directive => directive.Alias?.Name.Identifier.ValueText == name);
    }

    // The names of every global using alias the compilation declares: a global using is compilation-wide.
    private static HashSet<string> GlobalUsingAliasNames(Compilation compilation) =>
        new(compilation.SyntaxTrees
            .SelectMany(tree => tree.GetRoot() is CompilationUnitSyntax unit ? unit.Usings : default)
            .Where(directive => directive.GlobalKeyword.IsKind(SyntaxKind.GlobalKeyword) && directive.Alias is not null)
            .Select(directive => directive.Alias!.Name.Identifier.ValueText), StringComparer.Ordinal);

    /// <summary>
    /// METADATA counterpart to <see cref="GetBoxReceiverMethodNames(string, Compilation, string)"/>: gets the
    /// names of PUBLIC direct-ж extension methods (<c>static M(this ж&lt;T&gt;)</c>) declared on a
    /// FOREIGN type's containing package class, visible only through compiled metadata — a syntax-tree
    /// scan of the current compilation cannot see them. Needed to forward an interface member promoted
    /// through a VALUE-embedded foreign field: database/sql's <c>driverConn</c> value-embeds
    /// <c>sync.Mutex</c>, whose <c>Lock</c>/<c>Unlock</c> are <c>this ж&lt;Mutex&gt;</c> extensions in
    /// the compiled sync assembly, so the box hop must bind <c>m_box.of(driverConn.ᏑMutex).Lock()</c>
    /// exactly as a local direct-ж primary would. Mirrors the foreignStruct arm's boxBound scan: a
    /// ж-extension binds cross-assembly when <see cref="ForeignExtensionBinds"/> says the code compiled
    /// into <paramref name="current"/> can call it (unexported RecvGenerator twins are internal).
    /// </summary>
    public static HashSet<string> GetForeignBoxReceiverMethodNames(INamedTypeSymbol embedType, IAssemblySymbol? current = null)
    {
        HashSet<string> boxMethods = new(StringComparer.Ordinal);

        if (embedType.ContainingType is not INamedTypeSymbol packageClass)
            return boxMethods;

        foreach (IMethodSymbol method in GoMethodHosts.PackageMethods(packageClass, embedType))
        {
            if (!method.IsStatic ||
                !ForeignExtensionBinds(method, current) ||
                method.Parameters.Length == 0)
                continue;

            if (method.Parameters[0].Type is INamedTypeSymbol recvType &&
                recvType.Name == "ж" &&
                recvType.TypeArguments.Length == 1 &&
                (SymbolEqualityComparer.Default.Equals(recvType.TypeArguments[0], embedType) || IsOpenGenericReceiverOf(method, recvType.TypeArguments[0], embedType)))
            {
                boxMethods.Add(method.Name);
            }
        }

        return boxMethods;
    }

    /// <summary>
    /// The names a FOREIGN struct promotes from a third package that its cross-package class forwards from a box:
    /// authentication/v1's <c>TokenReview</c> embeds meta/v1's <c>TypeMeta</c>, whose <c>GetObjectKind</c> returns its
    /// receiver, so <c>v1ᴛTokenReviewᴛxpkg</c> holds it for <c>ж&lt;TokenReview&gt;</c> alone. A struct here that embeds
    /// <c>*TokenReview</c> binds it on the embedded pointer; on the value it was CS1929 (controller-runtime's
    /// <c>unversionedTokenReview</c>).
    /// </summary>
    public static HashSet<string> GetForeignPromotedBoxMethodNames(INamedTypeSymbol embedType, IAssemblySymbol? current = null) =>
        new(GoMethodHosts.CrossPackageForwarderClass(embedType)?.GetMembers().OfType<IMethodSymbol>()
            .Where(method => method is { IsExtensionMethod: true, Parameters: [{ RefKind: RefKind.None, Type: INamedTypeSymbol { Name: "ж", TypeArguments: [ITypeSymbol boxed] } }, ..] } &&
                             SymbolEqualityComparer.Default.Equals(boxed.OriginalDefinition, embedType.OriginalDefinition) &&
                             ForeignExtensionBinds(method, current))
            .Select(method => method.Name) ?? [], StringComparer.Ordinal);

    /// <summary>
    /// Whether <paramref name="receiver"/> is a generic type's receiver written over the METHOD's own type parameters,
    /// for an instantiation of that type: atomic.Pointer's methods are <c>Load&lt;T&gt;(this ж&lt;Pointer&lt;T&gt;&gt;)</c>,
    /// and an embed of <c>*atomic.Pointer[int]</c> is <c>Pointer&lt;nint&gt;</c>, which exact equality never matches. Missed,
    /// a hop over such an embed provided no members, and beside a value embed every member left the hop and bound
    /// nothing (CS7036 on sync.Map's Load, the nearest candidate).
    /// </summary>
    private static bool IsOpenGenericReceiverOf(IMethodSymbol method, ITypeSymbol receiver, INamedTypeSymbol type) =>
        method.IsGenericMethod &&
        receiver is INamedTypeSymbol { IsGenericType: true } generic &&
        generic.TypeArguments.All(argument => argument is ITypeParameterSymbol { TypeParameterKind: TypeParameterKind.Method }) &&
        SymbolEqualityComparer.Default.Equals(generic.OriginalDefinition, type.OriginalDefinition);

    /// <summary>
    /// Whether a FOREIGN package's extension method binds from code compiled into <paramref name="current"/>:
    /// a public one always, an internal one only where its assembly grants <paramref name="current"/> access.
    /// That grant is the white-box test model's InternalsVisibleTo, and it is what lets a test assembly's
    /// pointer adapter forward to production's internal direct-ж method (go-sql-driver/mysql's
    /// <c>Ping(this ж&lt;mysqlConn&gt;)</c>; every method of an unexported Go type is internal). A consumer with
    /// no grant (elf reading zstd's reader) sees only the public forms, exactly as before. With no
    /// <paramref name="current"/> the answer is the public rule alone, which is what the LOCAL-struct embed
    /// scans keep asking: a test-declared struct embedding a production type binds the embed's internal
    /// method through the promoted forwarder TypeGenerator writes on it (<c>m_box.n()</c>, guarded by
    /// WhiteboxPromotedMarkerTests). The callers that pass the current assembly read a FOREIGN type, which has
    /// no such forwarder in this assembly: ImplementGenerator's foreign-struct pointer arm, and its two reads
    /// of a pointer embed's foreign hop type, the single-hop box-method scan and the mixed-embed member gate
    /// (WhiteboxPointerEmbedHopTests).
    /// </summary>
    public static bool ForeignExtensionBinds(IMethodSymbol method, IAssemblySymbol? current) =>
        method.DeclaredAccessibility == Accessibility.Public ||
        (current is not null &&
         method.DeclaredAccessibility is Accessibility.Internal or Accessibility.ProtectedOrInternal &&
         method.ContainingAssembly is { } declaring &&
         (SymbolEqualityComparer.Default.Equals(declaring, current) || declaring.GivesAccessTo(current)));

    /// <summary>
    /// Gets the (member name, embedded type) pairs for a FOREIGN struct's VALUE-embedded struct fields,
    /// read from METADATA (the struct has no syntax declaration here). An embed is a member named like its
    /// type's simple name — the Go-embed convention the syntax-based <see cref="GetEmbeddedValueHopNames"/>
    /// matches — or, in a struct named like the type it embeds, that name marked <c>Δ</c> (klog's
    /// <c>buffer.Buffer</c> embeds <c>bytes.Buffer</c> as <c>ΔBuffer</c>). A partial ref PROPERTY member is an
    /// embed by that shape; a FIELD member must also be a Go embed (<see cref="MemberMarkers.IsGoEmbedded"/>,
    /// the <c>/*embed*/</c> mark or its metadata record), since a NAMED field <c>Buffer bytes.Buffer</c> is
    /// spelled the same and promotes nothing.
    /// Used to forward an interface member the foreign struct PROMOTES through the embed (parse's
    /// <c>RangeNode</c> embeds <c>BranchNode</c>, whose <c>String</c> is promoted, not declared).
    /// </summary>
    public static List<(string Name, INamedTypeSymbol Type)> GetForeignValueEmbeds(INamedTypeSymbol structType)
    {
        List<(string, INamedTypeSymbol)> embeds = [];

        foreach (ISymbol member in structType.GetMembers())
        {
            if (member.IsStatic)
                continue;

            INamedTypeSymbol? memberType = member switch
            {
                IPropertySymbol property => property.Type as INamedTypeSymbol,
                IFieldSymbol field => field.Type as INamedTypeSymbol,
                _ => null
            };

            // Embed convention: member NAME equals its type's simple name; a NON-generic struct (a
            // generic member type would be a container field, not an embed). A struct named like the type it
            // embeds cannot carry a member of its own name, so the converter marks it (klog's internal
            // buffer.Buffer embeds bytes.Buffer as ΔBuffer); GetPointerEmbeds admits the same spelling. A
            // FIELD spelled so is an embed only when marked one: `type Buffer struct { Buffer bytes.Buffer; Inner }`
            // emits the NAMED field as ΔBuffer too, and forwarding Inner's promoted Write to it is a silent wrong
            // write (P3's nf2; Go prints `inner 3 named 0`). FieldAccessGenerator gates its embeds the same way.
            if (memberType is not null && !memberType.IsGenericType &&
                (member.Name == memberType.Name || member.Name == ShadowVarMarker + memberType.Name && structType.Name == memberType.Name) &&
                (member is not IFieldSymbol fieldMember || MemberMarkers.IsGoEmbedded(fieldMember)))
                embeds.Add((member.Name, memberType));
        }

        return embeds;
    }

    /// <summary>
    /// Gets the (member name, element type) pairs for a struct's embedded-POINTER fields read from its
    /// type SYMBOL — a Go embedded pointer field (<c>*bufio.Writer</c>) emits a <c>ж&lt;X&gt;</c> member
    /// named after X's simple name (<c>partial ref ж&lt;Writer&gt; Writer</c>), so the embed convention is
    /// the pointer sibling of <see cref="GetForeignValueEmbeds"/>. Works for FOREIGN structs (metadata
    /// members) and for resolving a LOCAL struct's FOREIGN hop element, where the syntax-based
    /// <see cref="GetEmbeddedPointerHopNames"/> knows only the member's type TEXT. A Δ-collision-renamed
    /// element keeps its markerless member name, mirroring the embedded-interface-field detection; a struct
    /// named like the type it embeds carries the Δ-marked MEMBER instead (<c>ΔConn</c>). A FIELD
    /// member must also be a Go embed (<see cref="MemberMarkers.IsGoEmbedded"/>, the <c>/*embed*/</c> mark or its
    /// metadata record): a NAMED field <c>Writer *bufio.Writer</c> is spelled the same and promotes nothing.
    /// </summary>
    public static List<(string Name, INamedTypeSymbol Type)> GetPointerEmbeds(ITypeSymbol structType)
    {
        List<(string, INamedTypeSymbol)> embeds = [];

        foreach (ISymbol member in structType.GetMembers())
        {
            if (member.IsStatic)
                continue;

            INamedTypeSymbol? memberType = member switch
            {
                IPropertySymbol property => property.Type as INamedTypeSymbol,
                IFieldSymbol field => field.Type as INamedTypeSymbol,
                _ => null
            };

            if (memberType is { TypeArguments.Length: 1 } named && named.Name == PointerPrefix &&
                named.TypeArguments[0] is INamedTypeSymbol elementType &&
                (member.Name == elementType.Name || ShadowVarMarker + member.Name == elementType.Name && Common.GetGoNameStamp(elementType) is null ||
                 // A struct named like the type it embeds cannot carry a member of its own name, so the converter
                 // marks the MEMBER (sqlx's Conn embeds *sql.Conn as ΔConn), exactly as GetForeignValueEmbeds admits
                 // for a value embed. Unresolved, the hop element's box methods and namespace were both lost: every
                 // forwarder deref'd to `.Value` or found no using, and bound a local same-named extension (CS1929).
                 member.Name == ShadowVarMarker + elementType.Name && structType.Name == elementType.Name ||
                 // An embed spelled through an ALIAS is named after the alias (`type IB = impl.Box[int];
                 // struct{ *IB }` emits `ж<IB> IB`), and the symbol resolves IB to Box<nint>, so the names no
                 // longer agree. The member's declared type still spells the alias (SpellsPointerTo).
                 SpellsPointerTo(member)) &&
                // A FIELD spelled so is an embed only when marked one: the foreign pointer arm took a named
                // `Writer *inner.Writer` for the only pointer embed declaring Write and forwarded a promoted Write
                // to it (Go: `inner 3 named 0`). GetForeignValueEmbeds and FieldAccessGenerator gate the same way.
                (member is not IFieldSymbol fieldMember || MemberMarkers.IsGoEmbedded(fieldMember)))
            {
                embeds.Add((member.Name, elementType));
            }
        }

        return embeds;
    }

    /// <summary>
    /// Reports whether <paramref name="member"/>'s declared type, as written in source, is <c>ж&lt;N&gt;</c> with
    /// <c>N</c>'s simple name equal to the member's name: Go names an embedded field after its type as SPELLED,
    /// which an alias changes and the resolved symbol does not show. A metadata member has no syntax and answers
    /// false.
    /// </summary>
    private static bool SpellsPointerTo(ISymbol member)
    {
        foreach (SyntaxReference reference in member.DeclaringSyntaxReferences)
        {
            TypeSyntax? type = reference.GetSyntax() switch
            {
                VariableDeclaratorSyntax { Parent: VariableDeclarationSyntax declaration } => declaration.Type,
                PropertyDeclarationSyntax property => property.Type,
                _ => null
            };

            if (type is RefTypeSyntax refType)
                type = refType.Type;

            if (type is QualifiedNameSyntax qualified)
                type = qualified.Right;

            if (type is GenericNameSyntax { Identifier.Text: PointerPrefix, TypeArgumentList.Arguments: [TypeSyntax element] })
            {
                SimpleNameSyntax? elementName = element switch
                {
                    QualifiedNameSyntax qualifiedElement => qualifiedElement.Right,
                    AliasQualifiedNameSyntax aliasQualified => aliasQualified.Name,
                    SimpleNameSyntax simple => simple,
                    _ => null
                };

                // An alias ANOTHER package declares is a `global using` named with the package's qualifier, `midꓸIP`
                // for `mid.IP`, and Go names the field after the last part, `IP`.
                string? spelled = elementName?.Identifier.ValueText;

                if (spelled is not null && spelled.Substring(spelled.LastIndexOf(TypeAliasDot, StringComparison.Ordinal) + 1) == member.Name)
                    return true;
            }
        }

        return false;
    }

    /// <summary>
    /// METADATA scan of a FOREIGN type's containing package class for its PUBLIC VALUE/REF-receiver
    /// extension methods (<c>static M(this {ref|in} T)</c>) — the sibling of
    /// <see cref="GetForeignBoxReceiverMethodNames"/> for the non-box receiver forms. Maps each method
    /// name to its receiver <see cref="RefKind"/> so a promoted-embed forward can spell the static call's
    /// receiver argument (<c>ref</c>/<c>in</c>/value). Only an extension <see cref="ForeignExtensionBinds"/>
    /// admits for <paramref name="current"/> binds cross-assembly.
    /// </summary>
    public static Dictionary<string, RefKind> GetForeignValueReceiverMethods(INamedTypeSymbol type, IAssemblySymbol? current = null)
    {
        Dictionary<string, RefKind> methods = new(StringComparer.Ordinal);

        if (type.ContainingType is not INamedTypeSymbol packageClass)
            return methods;

        foreach (IMethodSymbol method in GoMethodHosts.PackageMethods(packageClass, type))
        {
            if (!method.IsStatic ||
                !ForeignExtensionBinds(method, current) ||
                method.Parameters.Length == 0)
                continue;

            // The receiver is the type ITSELF (value/ref/in) — NOT the ж<T> box form, which
            // GetForeignBoxReceiverMethodNames covers and which binds on a box hop, not m_box.Value.<embed>.
            if (ReceiverIsType(method, type) &&
                !methods.ContainsKey(method.Name))
            {
                methods[method.Name] = method.Parameters[0].RefKind;
            }
        }

        return methods;
    }

    // A method's receiver is the type itself. For a closed instantiation of a generic struct
    // (`lib.ViaPtr<nint>`) the extension is declared over the OPEN receiver, `Name<T>(this ref ViaPtr<T>)`,
    // and binds by inference: it counts when its receiver is the same definition over the method's own type
    // parameters, in order.
    private static bool ReceiverIsType(IMethodSymbol method, INamedTypeSymbol type)
    {
        ITypeSymbol receiver = method.Parameters[0].Type;

        if (SymbolEqualityComparer.Default.Equals(receiver, type))
            return true;

        return type.IsGenericType &&
               receiver is INamedTypeSymbol { IsGenericType: true } openReceiver &&
               SymbolEqualityComparer.Default.Equals(openReceiver.OriginalDefinition, type.OriginalDefinition) &&
               openReceiver.TypeArguments.Length == method.TypeParameters.Length &&
               openReceiver.TypeArguments.Zip(method.TypeParameters, (argument, parameter) => SymbolEqualityComparer.Default.Equals(argument, parameter)).All(same => same);
    }
}
