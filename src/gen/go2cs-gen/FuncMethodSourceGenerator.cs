// FuncMethodSourceGenerator.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Symbols;

namespace go2cs;

/// <summary>
/// Writes the method source of every GENERIC func type with Go methods: <c>type Fn[V any] func(V)</c> is a delegate in C#,
/// which can implement no interface, so the table MethodSource writes on a struct stands in a class of its own beside it.
/// </summary>
/// <remarks>
/// golib cannot reach that class from a value, as it reaches a struct's through the zero value. The escape registry of the
/// package that converts an <c>Fn[int]</c> to an interface names it (<see cref="Registration"/>), whichever package declares
/// <c>Fn</c>. A golib without the registration gets neither.
/// </remarks>
[Generator]
public class FuncMethodSourceGenerator : ISourceGenerator
{
    private const string Registry = "go.golib.GoFuncMethodSources";

    private static readonly SymbolDisplayFormat s_parameters = SymbolDisplayFormat.FullyQualifiedFormat
        .WithGenericsOptions(SymbolDisplayGenericsOptions.IncludeTypeParameters);

    private static readonly SymbolDisplayFormat s_constraints = SymbolDisplayFormat.FullyQualifiedFormat
        .WithGenericsOptions(SymbolDisplayGenericsOptions.IncludeTypeParameters | SymbolDisplayGenericsOptions.IncludeTypeConstraints);

    public void Initialize(GeneratorInitializationContext context) { }

    public void Execute(GeneratorExecutionContext context)
    {
        if (context.Compilation.GetTypeByMetadataName(Registry) is null)
            return;

        HashSet<string> hintNames = new(System.StringComparer.OrdinalIgnoreCase);

        foreach (SyntaxTree tree in context.Compilation.SyntaxTrees)
        {
            foreach (DelegateDeclarationSyntax declaration in tree.GetRoot()
                         .DescendantNodes(node => node is CompilationUnitSyntax or BaseNamespaceDeclarationSyntax or ClassDeclarationSyntax)
                         .OfType<DelegateDeclarationSyntax>().Where(declaration => declaration.TypeParameterList is not null))
            {
                if (context.Compilation.GetSemanticModel(tree).GetDeclaredSymbol(declaration) is not INamedTypeSymbol type || Body(type) is not { } body)
                    continue;

                string ns = type.ContainingNamespace.ToDisplayString();
                string constraints = type.ToDisplayString(s_constraints)[type.ToDisplayString(s_parameters).Length..];
                string scope = type.DeclaredAccessibility == Accessibility.Public ? "public" : "internal";
                string members = string.Join("\r\n", body.TrimEnd('\r', '\n').Split(["\r\n"], System.StringSplitOptions.None).Select(line => line.Length == 0 ? line : $"    {line}"));

                string source = $"    {scope} sealed class {ClassName(type)}<{string.Join(", ", type.TypeParameters.Select(parameter => parameter.ToDisplayString()))}> : {MethodSource.Interface}{constraints}\r\n" +
                                $"    {{\r\n{members}\r\n    }}\r\n";

                context.AddGeneratedSource(GeneratedPartials.HintName(hintNames, ns, type, "MethodSource"), GeneratedPartials.Source(ns, type.ContainingType, [], "", source));
            }
        }
    }

    /// <summary>
    /// The registration of the method source of <paramref name="type"/>, a closed func type (<c>Fn&lt;nint&gt;</c>), or
    /// <c>null</c> when it is not one, has no Go methods, or cannot be named from <paramref name="package"/>.
    /// </summary>
    internal static string? Registration(Compilation compilation, INamedTypeSymbol package, ITypeSymbol type)
    {
        if (type is not INamedTypeSymbol { TypeKind: TypeKind.Delegate, IsGenericType: true, ContainingType: { } declaring } named ||
            EscapeRegistryGenerator.ContainsTypeParameter(named) || compilation.GetTypeByMetadataName(Registry) is null ||
            !EscapeRegistryGenerator.Nameable(compilation, package, named))
        {
            return null;
        }

        // The class another generator writes here is not in the compilation; one of another assembly is.
        bool written = SymbolEqualityComparer.Default.Equals(named.ContainingAssembly, compilation.Assembly)
            ? Body(named.OriginalDefinition) is not null
            : declaring.GetTypeMembers(ClassName(named), named.Arity).Any(source => compilation.IsSymbolAccessibleWithin(source, package));

        if (!written)
            return null;

        string arguments = string.Join(", ", named.TypeArguments.Select(argument => argument.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)));

        return $"global::{Registry}.Register<{named.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}>(" +
               $"new {declaring.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}.{ClassName(named)}<{arguments}>());";
    }

    // The members of the class, or null for a func type that gets none: one with no Go methods, or not a package's own.
    // It has no generated part of its own to read: nothing is promoted into a func type.
    private static string? Body(INamedTypeSymbol type) =>
        type.ContainingType is { ContainingType: null, IsGenericType: false } package && GeneratedPartials.CanReopen(package) ? MethodSource.Body(type, "") : null;

    private static string ClassName(INamedTypeSymbol type) => $"{TempVarMarker}{type.Name}MethodSource";
}
