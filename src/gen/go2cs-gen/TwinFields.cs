// TwinFields.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using System;
using System.Collections.Generic;
using System.Linq;

namespace go2cs;

/// <summary>
/// A struct field the converter stores as a LAYOUT TWIN: golib's non-generic GoSliceCell (GoArrayCell, GoMapCell,
/// GoChanCell) standing for the slice&lt;T&gt; (array, map, channel) a field closing a struct cycle .NET cannot load
/// would be. The converter declares it <c>[global::go.golib.GoTwinField(typeof(slice&lt;Message&gt;), "List")] internal
/// global::go.golib.GoSliceCell ᵂList;</c> beside a get/set value property named by the Go field, so every generator
/// reads such a field as the Go field: its Go name and the generic struct type it stores. A site that needs the field
/// by reference goes through GoTwin's door on the storage (<see cref="RefTo"/>), since a property has no reference.
/// The attribute carries the Go name, which reflection reports; the property is named by the field's C# name, which
/// the storage spells behind the marker (<c>ᵂΔKids</c> beside <c>ΔKids</c> for a Go field <c>Kids</c> of a struct
/// <c>Kids</c>, renamed because a member cannot share its type's name). Generated code names the C# name.
/// </summary>
public static class TwinFields
{
    public const string AttributeName = "GoTwinField";

    /// <summary>The marker before a twin's storage name: the converter's TwinFieldMarker.</summary>
    public const string StorageMarker = "ᵂ";

    /// <summary>
    /// The C# name of the property a twin's storage stands behind, unescaped: the storage's name past the marker, or the
    /// Go name for a storage that does not carry it.
    /// </summary>
    public static string MemberNameOf(string storage, string goName) =>
        storage.StartsWith(StorageMarker, StringComparison.Ordinal) && storage.Length > StorageMarker.Length ? storage.Substring(StorageMarker.Length) : goName;

    /// <summary>A twin field's Go name and stored type, read from the declaring compilation's syntax.</summary>
    public static bool TryGet(FieldDeclarationSyntax field, SemanticModel semanticModel, out ITypeSymbol? logicalType, out string goName) =>
        TryGet(field, semanticModel, out logicalType, out goName, out _);

    /// <summary>
    /// A twin field's Go name, stored type and C# member name (<see cref="MemberNameOf"/>), read from the declaring
    /// compilation's syntax.
    /// </summary>
    public static bool TryGet(FieldDeclarationSyntax field, SemanticModel semanticModel, out ITypeSymbol? logicalType, out string goName, out string memberName)
    {
        logicalType = null;
        goName = "";
        memberName = "";

        AttributeSyntax? attribute = field.AttributeLists
            .SelectMany(list => list.Attributes)
            .FirstOrDefault(candidate => IsTwinAttributeName(candidate.Name.ToString()));

        if (attribute?.ArgumentList is not { Arguments.Count: 2 } arguments)
            return false;

        if (arguments.Arguments[0].Expression is not TypeOfExpressionSyntax typeOf ||
            arguments.Arguments[1].Expression is not LiteralExpressionSyntax literal)
            return false;

        logicalType = semanticModel.GetTypeInfo(typeOf.Type).Type;
        goName = literal.Token.ValueText;
        memberName = MemberNameOf(field.Declaration.Variables[0].Identifier.ValueText, goName);

        // A generic struct's twin names the unbound generic (CS0416 refuses a type parameter there): its closed type is
        // the type of the property declared beside the storage.
        if (IsOpenGeneric(logicalType) && field.Parent is TypeDeclarationSyntax owner)
        {
            string name = memberName;

            logicalType = owner.Members.OfType<PropertyDeclarationSyntax>()
                .FirstOrDefault(property => property.Identifier.ValueText == name) is { } property ?
                semanticModel.GetTypeInfo(property.Type is RefTypeSyntax reference ? reference.Type : property.Type).Type :
                null;
        }

        return logicalType is not null && goName.Length > 0;
    }

    /// <summary>A twin field's Go name and stored type, read from metadata (a referenced assembly's struct).</summary>
    public static bool TryGet(IFieldSymbol field, out ITypeSymbol? logicalType, out string goName) =>
        TryGet(field, out logicalType, out goName, out _);

    /// <summary>
    /// A twin field's Go name, stored type and C# member name (<see cref="MemberNameOf"/>), read from metadata (a
    /// referenced assembly's struct).
    /// </summary>
    public static bool TryGet(IFieldSymbol field, out ITypeSymbol? logicalType, out string goName, out string memberName)
    {
        logicalType = null;
        goName = "";
        memberName = "";

        AttributeData? attribute = field.GetAttributes()
            .FirstOrDefault(candidate => candidate.AttributeClass?.Name is AttributeName + "Attribute" or AttributeName);

        if (attribute is not { ConstructorArguments.Length: 2 })
            return false;

        logicalType = attribute.ConstructorArguments[0].Value as ITypeSymbol;
        goName = attribute.ConstructorArguments[1].Value as string ?? "";
        memberName = MemberNameOf(field.Name, goName);

        // A generic struct's twin names the unbound generic: its closed type is the type of the property beside it.
        if (IsOpenGeneric(logicalType))
        {
            logicalType = field.ContainingType.GetMembers(memberName).OfType<IPropertySymbol>().FirstOrDefault()?.Type;
        }

        return logicalType is not null && goName.Length > 0;
    }

    /// <summary>
    /// Whether a property is the Go field of a twin declared beside it. A generic struct kept over a stand-in (GoTwin.Shape) has
    /// a property that returns a reference, which is how an embed's accessor looks, and it is none.
    /// </summary>
    public static bool IsTwinProperty(PropertyDeclarationSyntax property) =>
        property.Parent is TypeDeclarationSyntax owner && owner.Members.OfType<FieldDeclarationSyntax>().Any(field =>
            field.Declaration.Variables[0].Identifier.ValueText == StorageMarker + property.Identifier.ValueText &&
            field.AttributeLists.SelectMany(list => list.Attributes).Any(candidate => IsTwinAttributeName(candidate.Name.ToString())));

    /// <summary>Whether a property is the Go field of a twin declared beside it, read from its symbol.</summary>
    public static bool IsTwinProperty(IPropertySymbol property) =>
        property.ContainingType.GetMembers(StorageMarker + property.Name).OfType<IFieldSymbol>().Any(field => TryGet(field, out _, out _));

    /// <summary>
    /// The twin fields a struct declares, by C# member name (unescaped, <see cref="MemberNameOf"/>): the door that
    /// reinterprets each (<c>global::go.golib.GoTwin.Slice&lt;…&gt;</c>) and its storage field's name. Read from the
    /// declaring compilation's syntax.
    /// </summary>
    public static Dictionary<string, (string door, string storage)> Of(StructDeclarationSyntax structDeclaration, SemanticModel semanticModel)
    {
        Dictionary<string, (string door, string storage)> twins = new(StringComparer.Ordinal);

        foreach (FieldDeclarationSyntax field in structDeclaration.Members.OfType<FieldDeclarationSyntax>())
        {
            if (TryGet(field, semanticModel, out ITypeSymbol? logicalType, out _, out string memberName) && Door(logicalType, semanticModel.GetTypeInfo(field.Declaration.Type).Type) is { } door)
                twins[memberName] = (door, field.Declaration.Variables[0].Identifier.Text);
        }

        return twins;
    }

    /// <summary>
    /// The twin fields a struct declares, by C# member name, read from its symbol (metadata or source). Another assembly's
    /// storage is out of reach, so its door is the struct's own accessor, <c>lib_package.S.ᏑList(ref s)</c>, and its storage "".
    /// </summary>
    public static Dictionary<string, (string door, string storage)> Of(INamedTypeSymbol structType, Compilation compilation)
    {
        Dictionary<string, (string door, string storage)> twins = new(StringComparer.Ordinal);

        foreach (IFieldSymbol field in structType.GetMembers().OfType<IFieldSymbol>())
        {
            if (!TryGet(field, out ITypeSymbol? logicalType, out _, out string memberName) || Door(logicalType, field.Type) is not { } door)
                continue;

            twins[memberName] = compilation.IsSymbolAccessibleWithin(field, compilation.Assembly) ?
                (door, field.Name) :
                ($"{structType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}.{Symbols.AddressPrefix}{memberName}", "");
        }

        return twins;
    }

    /// <summary>
    /// The expression a REFERENCE to <paramref name="memberName"/> of <paramref name="owner"/> is written as: the member
    /// itself, or, for a twin (a value property, which cannot be taken by reference), its storage through GoTwin's door.
    /// </summary>
    public static string RefTo(string owner, string memberName, IReadOnlyDictionary<string, (string door, string storage)>? twins)
    {
        string simpleName = memberName.TrimStart('@');

        return twins is not null && twins.TryGetValue(simpleName, out (string door, string storage) twin) ?
            twin.storage.Length == 0 ? $"{twin.door}(ref {owner})" : $"{twin.door}(ref {owner}.{twin.storage})" :
            $"{owner}.{memberName}";
    }

    /// <summary>
    /// The Go name of a field read from metadata as its struct's accessors spell it, and whether Go exports it: a twin's, whose
    /// storage is internal under another name, or the field's own.
    /// </summary>
    public static (string name, bool? exported) NameOf(IFieldSymbol field) =>
        TryGet(field, out _, out string goName, out string memberName) ? (memberName, char.IsUpper(goName[0])) : (field.Name, null);

    // The GoTwin door for a golib generic struct, `global::go.golib.GoTwin.Slice<global::go.main_package.Message>`, or for a
    // generic struct stored over a stand-in, `global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<Message>>`.
    private static string? Door(ITypeSymbol? logicalType, ITypeSymbol? storageType)
    {
        if (logicalType is not INamedTypeSymbol { IsGenericType: true } named)
            return null;

        if (storageType is INamedTypeSymbol { IsGenericType: true })
            return $"global::go.golib.GoTwin.Shape<{storageType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}, {named.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}>";

        string? door = named.Name switch
        {
            "slice" => "Slice",
            "array" => "Array",
            "map" => "Map",
            "channel" => "Chan",
            _ => null
        };

        if (door is null)
            return null;

        string arguments = string.Join(", ", named.TypeArguments.Select(argument => argument.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)));

        return $"global::go.golib.GoTwin.{door}<{arguments}>";
    }

    // An unbound generic (`typeof(slice<>)`), as source binds it or as metadata decodes it (its own definition).
    private static bool IsOpenGeneric(ITypeSymbol? type) =>
        type is INamedTypeSymbol { IsGenericType: true } named &&
        (named.IsUnboundGenericType || SymbolEqualityComparer.Default.Equals(named, named.OriginalDefinition));

    internal static bool IsTwinAttributeName(string name)
    {
        int dot = name.LastIndexOf('.');
        string simple = dot >= 0 ? name.Substring(dot + 1) : name;

        return simple is AttributeName or AttributeName + "Attribute";
    }
}
