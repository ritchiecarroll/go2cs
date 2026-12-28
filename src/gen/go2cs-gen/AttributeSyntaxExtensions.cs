// AttributeSyntaxExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;

namespace go2cs;

public static class AttributeSyntaxExtensions
{
    public static (string name, string value)[] GetArgumentValues(this AttributeSyntax attribute)
    {
        SeparatedSyntaxList<AttributeArgumentSyntax> arguments = attribute.ArgumentList?.Arguments ?? default;

        return arguments.Select(argument => (
            name: argument.NameEquals?.Name.Identifier.Text ?? string.Empty,
            value: argument.Expression.NormalizeWhitespace().ToFullString()
        )).ToArray();
    }

    // The two types of a GoImplement record in either form: the generic form's type arguments (`GoImplement<S, I>`), or the
    // open-generic form's first two typeof arguments (`GoImplement(typeof(S<>), typeof(I))`). An unbound generic in a
    // typeof argument reads as its open DEFINITION, the type every closed instantiation of the pair collapses to.
    public static (ITypeSymbol? typeArg1, ITypeSymbol? typeArg2) GetImplementTypeArguments(this AttributeSyntax attributeSyntax, GeneratorSyntaxContext context)
    {
        (ITypeSymbol? typeArg1, ITypeSymbol? typeArg2) = attributeSyntax.Get2GenericTypeArguments(context);

        if (typeArg1 is not null || typeArg2 is not null)
            return (typeArg1, typeArg2);

        List<TypeSyntax> typeOfTypes = (attributeSyntax.ArgumentList?.Arguments ?? default)
            .Where(argument => argument.NameEquals is null && argument.Expression is TypeOfExpressionSyntax)
            .Select(argument => ((TypeOfExpressionSyntax)argument.Expression).Type)
            .ToList();

        if (typeOfTypes.Count != 2)
            return (null, null);

        static ITypeSymbol? Definition(ITypeSymbol? type) =>
            type is INamedTypeSymbol { IsUnboundGenericType: true } unbound ? unbound.OriginalDefinition : type;

        return (Definition(context.SemanticModel.GetTypeInfo(typeOfTypes[0]).Type), Definition(context.SemanticModel.GetTypeInfo(typeOfTypes[1]).Type));
    }

    // The types of a definition record's `InterfaceTypeArguments = new[] { typeof(nint), … }` or `StructTypeArguments = …`, or null
    // where it writes none.
    public static ITypeSymbol[]? GetRecordTypeArguments(this AttributeSyntax attributeSyntax, GeneratorSyntaxContext context, string property)
    {
        AttributeArgumentSyntax? argument = attributeSyntax.ArgumentList?.Arguments
            .FirstOrDefault(argument => argument.NameEquals?.Name.Identifier.Text == property);

        if (argument is null)
            return null;

        ITypeSymbol?[] written = argument.Expression.DescendantNodes().OfType<TypeOfExpressionSyntax>()
            .Select(typeOf => context.SemanticModel.GetTypeInfo(typeOf.Type).Type)
            .ToArray();

        List<ITypeSymbol> types = [];
        int position = 0;

        while (position < written.Length)
        {
            if (Next() is not { } type)
                return null;

            types.Add(type);
        }

        return types.ToArray();

        // A definition, `typeof(list<>)`, takes the types after it as its arguments: the converter writes a type so whose
        // constraint a placeholder does not meet.
        ITypeSymbol? Next()
        {
            if (position == written.Length || written[position++] is not { } type)
                return null;

            if (type is not INamedTypeSymbol { IsUnboundGenericType: true } unbound)
                return type;

            ITypeSymbol?[] arguments = new ITypeSymbol?[unbound.Arity];

            for (int i = 0; i < arguments.Length; i++)
                arguments[i] = Next();

            return arguments.All(typeArgument => typeArgument is not null) ? unbound.OriginalDefinition.Construct(arguments!) : null;
        }
    }

    public static (ITypeSymbol? typeArg1, ITypeSymbol? typeArg2) Get2GenericTypeArguments(this AttributeSyntax attributeSyntax, GeneratorSyntaxContext context)
    {
        // Check if the attribute type is generic. A namespace-qualified spelling (`go.GoImplement<…>`,
        // `global::go.GoImplement<…>`) is the same attribute — the finder matches its SYMBOL — so its
        // generic name is read from the qualified name's right-hand side.
        GenericNameSyntax? genericName = attributeSyntax.Name switch
        {
            GenericNameSyntax name => name,
            QualifiedNameSyntax { Right: GenericNameSyntax right } => right,
            AliasQualifiedNameSyntax { Name: GenericNameSyntax aliased } => aliased,
            _ => null
        };

        if (genericName is null)
            return (null, null);

        // Get the type arguments
        SeparatedSyntaxList<TypeSyntax> typeArguments = genericName.TypeArgumentList.Arguments;

        if (typeArguments.Count != 2)
            return (null, null);

        // Get semantic information for each type argument
        ITypeSymbol? typeArg1 = context.SemanticModel.GetTypeInfo(typeArguments[0]).Type;
        ITypeSymbol? typeArg2 = context.SemanticModel.GetTypeInfo(typeArguments[1]).Type;

        return (typeArg1, typeArg2);
    }
}
