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
/// </summary>
public static class TwinFields
{
    public const string AttributeName = "GoTwinField";

    /// <summary>A twin field's Go name and stored type, read from the declaring compilation's syntax.</summary>
    public static bool TryGet(FieldDeclarationSyntax field, SemanticModel semanticModel, out ITypeSymbol? logicalType, out string goName)
    {
        logicalType = null;
        goName = "";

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

        // A generic struct's twin names the unbound generic (CS0416 refuses a type parameter there): its closed type is
        // the type of the Go-named property declared beside the storage.
        if (IsOpenGeneric(logicalType) && field.Parent is TypeDeclarationSyntax owner)
        {
            string name = goName;

            logicalType = owner.Members.OfType<PropertyDeclarationSyntax>()
                .FirstOrDefault(property => property.Identifier.ValueText == name) is { } property ?
                semanticModel.GetTypeInfo(property.Type).Type :
                null;
        }

        return logicalType is not null && goName.Length > 0;
    }

    /// <summary>A twin field's Go name and stored type, read from metadata (a referenced assembly's struct).</summary>
    public static bool TryGet(IFieldSymbol field, out ITypeSymbol? logicalType, out string goName)
    {
        logicalType = null;
        goName = "";

        AttributeData? attribute = field.GetAttributes()
            .FirstOrDefault(candidate => candidate.AttributeClass?.Name is AttributeName + "Attribute" or AttributeName);

        if (attribute is not { ConstructorArguments.Length: 2 })
            return false;

        logicalType = attribute.ConstructorArguments[0].Value as ITypeSymbol;
        goName = attribute.ConstructorArguments[1].Value as string ?? "";

        // A generic struct's twin names the unbound generic: its closed type is the Go-named property's beside it.
        if (IsOpenGeneric(logicalType))
        {
            logicalType = field.ContainingType.GetMembers(goName).OfType<IPropertySymbol>().FirstOrDefault()?.Type;
        }

        return logicalType is not null && goName.Length > 0;
    }

    /// <summary>
    /// The twin fields a struct declares, by Go name: the door that reinterprets each (<c>global::go.golib.GoTwin.Slice&lt;…&gt;</c>)
    /// and its storage field's name. Read from the declaring compilation's syntax.
    /// </summary>
    public static Dictionary<string, (string door, string storage)> Of(StructDeclarationSyntax structDeclaration, SemanticModel semanticModel)
    {
        Dictionary<string, (string door, string storage)> twins = new(StringComparer.Ordinal);

        foreach (FieldDeclarationSyntax field in structDeclaration.Members.OfType<FieldDeclarationSyntax>())
        {
            if (TryGet(field, semanticModel, out ITypeSymbol? logicalType, out string goName) && Door(logicalType) is { } door)
                twins[goName] = (door, field.Declaration.Variables[0].Identifier.Text);
        }

        return twins;
    }

    /// <summary>The twin fields a struct declares, by Go name, read from its symbol (metadata or source).</summary>
    public static Dictionary<string, (string door, string storage)> Of(INamedTypeSymbol structType)
    {
        Dictionary<string, (string door, string storage)> twins = new(StringComparer.Ordinal);

        foreach (IFieldSymbol field in structType.GetMembers().OfType<IFieldSymbol>())
        {
            if (TryGet(field, out ITypeSymbol? logicalType, out string goName) && Door(logicalType) is { } door)
                twins[goName] = (door, field.Name);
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
            $"{twin.door}(ref {owner}.{twin.storage})" :
            $"{owner}.{memberName}";
    }

    // The GoTwin door for a golib generic struct: `global::go.golib.GoTwin.Slice<global::go.main_package.Message>`.
    private static string? Door(ITypeSymbol? logicalType)
    {
        if (logicalType is not INamedTypeSymbol { IsGenericType: true } named)
            return null;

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

    private static bool IsTwinAttributeName(string name)
    {
        int dot = name.LastIndexOf('.');
        string simple = dot >= 0 ? name.Substring(dot + 1) : name;

        return simple is AttributeName or AttributeName + "Attribute";
    }
}
