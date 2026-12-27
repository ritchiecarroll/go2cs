// DeclarationIndex.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Linq;
using System.Runtime.CompilerServices;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs;

/// <summary>
/// The declarations of one compilation's syntax trees, collected once.
/// </summary>
/// <remarks>
/// The generators ask by NAME for a struct's declaration or its extension methods, several times for every struct
/// they fill in, and each question used to walk every node of every tree. That made the work the number of structs
/// times the size of the package. The lists here hold the declarations in the order that walk met them, so a caller
/// that takes the first match still takes the same one.
/// <para>
/// An IDE keeps the compiler running and makes a new compilation for every edit. A <see cref="Compilation"/> is
/// immutable, so its index never goes stale, and the table compares its keys by reference, so a new compilation gets
/// a new index. The table holds a key weakly, and an index that refers back to its own compilation does not keep it
/// alive, so both are collected as soon as the compiler lets the compilation go.
/// </para>
/// </remarks>
internal sealed class DeclarationIndex
{
    private static readonly ConditionalWeakTable<Compilation, DeclarationIndex> s_indexes = new();

    private readonly Compilation m_compilation;
    private readonly Lazy<IReadOnlyList<DeclaredStruct>> m_structs;
    private readonly Lazy<IReadOnlyList<MethodDeclarationSyntax>> m_staticMethods;
    private readonly Lazy<IReadOnlyDictionary<string, string>> m_aliasedTypes;
    private readonly ConcurrentDictionary<string, StructDeclarationSyntax?> m_structsByName = new(StringComparer.Ordinal);

    private DeclarationIndex(Compilation compilation)
    {
        m_compilation = compilation;
        m_structs = new Lazy<IReadOnlyList<DeclaredStruct>>(CollectStructs);
        m_staticMethods = new Lazy<IReadOnlyList<MethodDeclarationSyntax>>(CollectStaticMethods);
        m_aliasedTypes = new Lazy<IReadOnlyDictionary<string, string>>(CollectAliasedTypes);
    }

    /// <summary>
    /// Gets the index of <paramref name="compilation"/>, made on first use.
    /// </summary>
    public static DeclarationIndex Of(Compilation compilation) =>
        s_indexes.GetValue(compilation, static key => new DeclarationIndex(key));

    /// <summary>
    /// Gets every struct declaration part, in tree order.
    /// </summary>
    public IReadOnlyList<DeclaredStruct> Structs => m_structs.Value;

    /// <summary>
    /// Gets every static method declaration that takes a parameter, the ones that can be extension methods, in tree order.
    /// </summary>
    public IReadOnlyList<MethodDeclarationSyntax> StaticMethods => m_staticMethods.Value;

    /// <summary>
    /// Gets the answer <paramref name="find"/> gives for <paramref name="structTypeName"/>, asked once per name.
    /// </summary>
    public StructDeclarationSyntax? StructNamed(string structTypeName, Func<string, StructDeclarationSyntax?> find) =>
        m_structsByName.GetOrAdd(structTypeName, find);

    /// <summary>
    /// Gets <paramref name="type"/> as it is written, but an alias of a type this compilation declares, alone or in a box, as that
    /// type's own name: <c>over</c> for <c>alias</c> (<c>type alias = over</c>), <c>ж&lt;box&lt;nint&gt;&gt;</c> for <c>ж&lt;intBox&gt;</c>.
    /// </summary>
    /// <remarks>
    /// Declarations and methods are looked up by the name they are written with. An embed written through an alias found neither,
    /// so it seemed to have no methods: Go's method lost to the one of an interface the type embeds, or of a deeper embed.
    /// </remarks>
    public string TypeText(TypeSyntax type)
    {
        TypeSyntax named = type is GenericNameSyntax { Identifier.Text: PointerPrefix, TypeArgumentList.Arguments: [{ } pointee] } ? pointee : type;

        if (named is not IdentifierNameSyntax identifier || !m_aliasedTypes.Value.TryGetValue(identifier.Identifier.Text, out string? name))
            return type.ToString();

        return ReferenceEquals(named, type) ? name : $"{PointerPrefix}<{name}>";
    }

    // The converter writes a package's aliases as global usings of its assembly.
    private IReadOnlyDictionary<string, string> CollectAliasedTypes()
    {
        Dictionary<string, string> types = new(StringComparer.Ordinal);

        foreach (SyntaxTree tree in m_compilation.SyntaxTrees)
        {
            if (tree.GetRoot() is not CompilationUnitSyntax unit)
                continue;

            foreach (UsingDirectiveSyntax directive in unit.Usings.Where(directive => directive.GlobalKeyword.IsKind(SyntaxKind.GlobalKeyword) && directive.Alias is not null))
            {
                if (m_compilation.GetSemanticModel(tree).GetDeclaredSymbol(directive) is not IAliasSymbol { Target: INamedTypeSymbol { ContainingType: not null } target } ||
                    !SymbolEqualityComparer.Default.Equals(target.ContainingAssembly, m_compilation.Assembly))
                {
                    continue;
                }

                string arguments = string.Join(", ", target.TypeArguments.Select(argument => argument.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)));
                types[directive.Alias!.Name.Identifier.Text] = EscapeCsKeyword(target.Name) + (arguments.Length > 0 ? $"<{arguments}>" : "");
            }
        }

        return types;
    }

    private IReadOnlyList<DeclaredStruct> CollectStructs()
    {
        List<DeclaredStruct> structs = [];

        foreach (SyntaxTree tree in m_compilation.SyntaxTrees)
        {
            SemanticModel? model = null;

            foreach (StructDeclarationSyntax declaration in tree.GetRoot().DescendantNodes().OfType<StructDeclarationSyntax>())
            {
                model ??= m_compilation.GetSemanticModel(tree);
                structs.Add(new DeclaredStruct(declaration, model.GetDeclaredSymbol(declaration)));
            }
        }

        return structs;
    }

    private IReadOnlyList<MethodDeclarationSyntax> CollectStaticMethods() =>
        [.. m_compilation.SyntaxTrees
            .SelectMany(tree => tree.GetRoot()
                .DescendantNodes()
                .OfType<MethodDeclarationSyntax>())
            .Where(method =>
                method.Modifiers.Any(modifier => modifier.IsKind(SyntaxKind.StaticKeyword)) &&
                method.ParameterList.Parameters.Count > 0)];

    /// <summary>
    /// One part of a struct's declaration, its symbol, and the name the symbol displays, without the <c>@</c> of a keyword.
    /// </summary>
    internal readonly struct DeclaredStruct(StructDeclarationSyntax declaration, ISymbol? symbol)
    {
        public StructDeclarationSyntax Declaration { get; } = declaration;

        public ISymbol? Symbol { get; } = symbol;

        public string DisplayName { get; } = symbol?.ToDisplayString().Replace("@", "") ?? "";
    }
}
