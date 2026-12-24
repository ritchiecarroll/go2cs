// GeneratorExecutionContextExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Symbols;

namespace go2cs;

public static class GeneratorExecutionContextExtensions
{
    public static string GetUnderlyingTypeName(string typeName)
    {
        // If type is a pointer, i.e., ж<T>, then get the underlying type. Match the pointer prefix as
        // `ж<` specifically — a bare `ж` scan mis-fires on the marker glyph EMBEDDED in an identifier
        // (crypto/elliptic's `P256PointжnistPoint` self-referential-constraint proxy), slicing the
        // name into garbage so the struct declaration it names can never resolve (a struct embedding
        // a generic instantiation over such a proxy then promotes nothing — CS1061/CS1929/CS1501).
        // And only at the HEAD of the name (bare, `go.` or `global::go.` qualified): a `ж<` inside a type
        // argument list is the argument's box, not the name's, and unwrapping there sliced
        // `lib_package.Indexer<ж<Pod>>` to `Pod>`, so a struct embedding an instantiation at a pointer
        // type promoted nothing (client-go's `struct{ listers.ResourceIndexer[*v1.Pod] }`).
        string head = typeName.StartsWith("global::", StringComparison.Ordinal) ? typeName["global::".Length..] : typeName;

        if (head.StartsWith("go.", StringComparison.Ordinal))
            head = head["go.".Length..];

        if (head.StartsWith($"{PointerPrefix}<", StringComparison.Ordinal) && head.EndsWith(">"))
            typeName = head[(PointerPrefix.Length + 1)..^1];

        return typeName;
    }

    public static ClassDeclarationSyntax? FindPackageClass(this Compilation compilation)
    {
        return compilation.SyntaxTrees
            .SelectMany(tree => tree.GetRoot()
                .DescendantNodes()
                .OfType<ClassDeclarationSyntax>())
            .FirstOrDefault(classDecl =>
            {
                ISymbol? symbol = compilation
                    .GetSemanticModel(classDecl.SyntaxTree)
                    .GetDeclaredSymbol(classDecl);

                string symbolName = symbol?.ToDisplayString() ?? "";
                return symbolName.EndsWith(PackageSuffix);
            });
    }

    public static StructDeclarationSyntax? FindStructDeclaration(this Compilation compilation, string structTypeName)
    {
        DeclarationIndex index = DeclarationIndex.Of(compilation);

        // Names are compared without `@`: the converter writes `@file`, `@required` and `@scoped`, which a symbol
        // displays bare, while it displays `@fixed` as the converter writes it.
        return index.StructNamed(GetUnderlyingTypeName(structTypeName).Replace("@", ""), name => FindStructDeclaration(index, name));
    }

    private static StructDeclarationSyntax? FindStructDeclaration(DeclarationIndex index, string structTypeName)
    {
        Debug.WriteLine($"Finding struct '{structTypeName}'...");

        // A GENERIC INSTANTIATION request (`Foo<Concrete>`) can never string-match a generic
        // struct DECLARATION, whose display name carries its type PARAMETERS (`Foo<T>`); reduce the
        // request to its base name + arity so a same-named, same-arity generic declaration resolves.
        // Needed to promote a struct that embeds a generic instantiation — crypto/elliptic's
        // p256Curve embeds nistCurve<P256PointжnistPoint>, which must resolve to nistCurve<Point>.
        // A FULLY qualified request (`go.….impl_package.Box<int>`, a symbol's display string) also names
        // the declaration's package, and a same-named, same-arity generic struct of ANOTHER package is
        // not it: main's own `Box[T]` is not impl's `Box[T]`, which a foreign record names and whose
        // declaration this compilation does not hold. A request spelled the way a converted file
        // spells it (unqualified, or through an import alias) keeps the name + arity match. A verbatim name
        // (`@event<int>`) is compared without its `@`, as the symbol's Name carries none.
        string? genericBaseName = null;
        string? genericQualifier = null;
        int genericArity = 0;
        int ltIndex = structTypeName.IndexOf('<');

        if (ltIndex > 0 && structTypeName.EndsWith(">"))
        {
            string baseName = structTypeName[..ltIndex];
            int lastDot = baseName.LastIndexOf('.');
            genericBaseName = (lastDot >= 0 ? baseName[(lastDot + 1)..] : baseName).TrimStart('@');
            genericArity = CountTopLevelTypeArguments(structTypeName);

            if (lastDot > 0 && NormalizeQualifier(baseName[..lastDot]) is var qualifier && (qualifier == "go" || qualifier.StartsWith("go.", StringComparison.Ordinal)))
                genericQualifier = qualifier;
        }

        StructDeclarationSyntax[] matches = index.Structs
            .Where(declared =>
            {
                ISymbol? symbol = declared.Symbol;
                string symbolName = declared.DisplayName;

                if (!symbolName.StartsWith("global::") && structTypeName.StartsWith("global::"))
                    symbolName = "global::" + symbolName;

                if (symbolName == structTypeName)
                    return true;

                string[] parts = symbolName.Split('.');

                if (parts.Length > 1)
                    symbolName = parts[^1];

                if (symbolName == structTypeName)
                    return true;

                // Generic base-name + arity fallback — only reached when the exact/simple-name checks
                // above miss, so it can only turn a previously-unresolved generic instantiation into a
                // match, never change an existing non-null result.
                return genericBaseName is not null &&
                       symbol is INamedTypeSymbol { Arity: > 0 } namedSymbol &&
                       namedSymbol.Arity == genericArity &&
                       namedSymbol.Name == genericBaseName &&
                       (genericQualifier is null || namedSymbol.ContainingSymbol is { } container && NormalizeQualifier(container.ToDisplayString()) == genericQualifier);
            })
            .Select(declared => declared.Declaration)
            .ToArray();

        // A converted Go struct has TWO converter-written parts — the `[GoType]` declaration that
        // carries the members and the definition token, and the condensed accessibility-pinning
        // declaration in package_info.cs's TypeAccessibility section. Callers here read members and
        // the definition token, so the defining part must win; syntax-tree order (i.e. compile-item
        // order) would otherwise decide, and package_info.cs sorts ahead of the package sources in
        // roughly half the corpus. The fallback keeps the previous first-match behavior for a
        // declaration with no [GoType] attribute at all.
        return matches.FirstOrDefault(structDecl => structDecl.IsGoTypeDefinition()) ?? matches.FirstOrDefault();
    }

    // A qualifier compared without `global::` and without verbatim `@`s, so `global::go.@internal.x_package`
    // and `go.internal.x_package` are one.
    private static string NormalizeQualifier(string qualifier)
    {
        if (qualifier.StartsWith("global::", StringComparison.Ordinal))
            qualifier = qualifier["global::".Length..];

        return qualifier.Replace("@", "");
    }

    /// <summary>
    /// Resolves a fully-qualified type name to its <see cref="INamedTypeSymbol"/>, searching the
    /// compilation's own assembly AND every referenced assembly — including METADATA references.
    /// </summary>
    /// <remarks>
    /// The syntax-based <see cref="FindStructDeclaration"/> can only see types whose SOURCE is in
    /// this compilation (or in a <see cref="CompilationReference"/>). A real MSBuild build hands a
    /// <c>&lt;ProjectReference&gt;</c> to the compiler as a <see cref="PortableExecutableReference"/>
    /// — compiled metadata, no syntax trees — so every cross-package type resolved to null there.
    /// Symbol lookup has no such blind spot: metadata and source types resolve identically.
    /// </remarks>
    public static INamedTypeSymbol? FindTypeSymbol(this Compilation compilation, string typeName)
    {
        typeName = GetUnderlyingTypeName(typeName);

        if (typeName.StartsWith("global::", StringComparison.Ordinal))
            typeName = typeName["global::".Length..];

        // Split on the dots that separate NAME segments, ignoring any dot nested inside a type
        // argument list (`Ns.Outer<A.B>.Inner`), and reduce each segment to its metadata form
        // (`array<ulong>` → ``array`1``, verbatim `@internal` → `internal`).
        List<string> segments = [];
        int depth = 0, start = 0;

        for (int i = 0; i <= typeName.Length; i++)
        {
            if (i < typeName.Length)
            {
                switch (typeName[i])
                {
                    case '<':
                        depth++;
                        continue;
                    case '>':
                        depth--;
                        continue;
                    case '.' when depth == 0:
                        break;
                    default:
                        continue;
                }
            }
            else if (depth != 0)
            {
                // Unbalanced angle brackets — not a name this routine can parse.
                return null;
            }

            segments.Add(ToMetadataSegment(typeName[start..i]));
            start = i + 1;
        }

        if (segments.Count == 0)
            return null;

        // A namespace separator and a nested-type separator are both rendered `.` in a display
        // string but differ in metadata (`.` vs `+`), and the name alone cannot say which is which.
        // Try every split, deepest nesting last, so the common all-namespaces form is tried first.
        for (int nested = 0; nested < segments.Count; nested++)
        {
            string candidate = string.Join(".", segments.Take(segments.Count - nested)) +
                               (nested > 0 ? "+" + string.Join("+", segments.Skip(segments.Count - nested)) : "");

            INamedTypeSymbol? symbol = compilation.GetTypeByMetadataName(candidate);

            if (symbol is not null)
                return symbol;
        }

        return null;
    }

    // Reduces one display-name segment to its metadata spelling: drops the verbatim-identifier
    // escape C# display formatting adds to keyword-like names (`@internal`), and replaces a type
    // argument list with the arity suffix metadata uses (`array<ulong>` → ``array`1``).
    private static string ToMetadataSegment(string segment)
    {
        segment = segment.Replace("@", "");

        int ltIndex = segment.IndexOf('<');

        if (ltIndex < 0 || !segment.EndsWith(">", StringComparison.Ordinal))
            return segment;

        return $"{segment[..ltIndex]}`{CountTopLevelTypeArguments(segment)}";
    }

    // Counts the top-level type arguments of a generic type reference's OUTERMOST `<…>`
    // (`Foo<Bar<Baz>, Qux>` → 2), tracking nesting so an inner comma is not counted.
    private static int CountTopLevelTypeArguments(string typeName)
    {
        int lt = typeName.IndexOf('<');

        if (lt < 0 || !typeName.EndsWith(">"))
            return 0;

        string inner = typeName[(lt + 1)..^1];

        if (inner.Trim().Length == 0)
            return 0;

        int depth = 0;
        int count = 1;

        foreach (char c in inner)
        {
            switch (c)
            {
                case '<':
                    depth++;
                    break;
                case '>':
                    depth--;
                    break;
                case ',' when depth == 0:
                    count++;
                    break;
            }
        }

        return count;
    }

    public static StructDeclarationSyntax? GetLocalStructDeclaration(this GeneratorExecutionContext context, string structTypeName)
    {
        return context.Compilation.FindStructDeclaration(structTypeName);
    }

    public static (StructDeclarationSyntax?, Compilation?) GetStructDeclaration(this GeneratorExecutionContext context, string structTypeName)
    {
        // First check current project using existing method
        StructDeclarationSyntax? result = context.GetLocalStructDeclaration(structTypeName);
        
        if (result is not null)
            return (result, context.Compilation);

        structTypeName = GetUnderlyingTypeName(structTypeName);

        string[] parts = structTypeName.Split('.');

        if (parts.Length < 2)
            return (null, null);

        string structPackageName = parts[^2];
        structTypeName = parts[^1];

        // Get all referenced projects' compilations
        IEnumerable<Compilation> referencedAssemblies = context.Compilation.References
            .OfType<CompilationReference>()
            .Select(reference => reference.Compilation);

        foreach (Compilation? compilation in referencedAssemblies)
        {
            ClassDeclarationSyntax? packageClass = compilation.FindPackageClass();

            if (packageClass is null)
                continue;

            string packageName = packageClass.Identifier.Text;

            // Check if the package name matches the struct package name
            if (!string.Equals(packageName, structPackageName, StringComparison.Ordinal))
                continue;

            result = compilation.FindStructDeclaration(structTypeName);

            if (result is not null)
                return (result, compilation);
        }

        return (null, null);
    }

    /// <summary>
    /// Resolves a <c>[GoType("…")]</c> definition string to the STRUCT symbol it names, for the case
    /// <see cref="GetStructDeclaration"/> cannot serve — a struct reached only as compiled metadata.
    /// Returns null when the name resolves to something other than a struct (a named type over an
    /// interface, a delegate, …), which keeps the plain wrapper.
    /// </summary>
    /// <remarks>
    /// The definition arrives in whichever qualification the converter's own file needed: fully
    /// rooted (<c>global::go.index.suffixarray_package.Index</c>) under the <c>-tests</c> white-box
    /// bridge, or package-alias-qualified (<c>time_package.Duration</c>) in ordinary cross-package
    /// emission. The latter is not a CLR name at all — every converted package class lives under the
    /// <c>go</c> namespace — so a failed lookup is retried <c>go.</c>-rooted, the same normalization
    /// <c>StructTypeTemplate</c>'s metadata field scan performs.
    /// </remarks>
    public static INamedTypeSymbol? FindUnderlyingStructSymbol(this GeneratorExecutionContext context, string typeName) =>
        context.FindDefinedTypeSymbol(typeName) is { TypeKind: TypeKind.Struct } symbol ? symbol : null;

    /// <summary>
    /// Resolves an embed's type name to the DELEGATE a defined Go func type converts to, in this compilation or in
    /// metadata; null for any other kind. Such an embed has no struct declaration, so its promoted methods are read
    /// from the symbols of its package class, as a metadata struct's are.
    /// </summary>
    public static INamedTypeSymbol? FindEmbeddedDelegateSymbol(this GeneratorExecutionContext context, string typeName) =>
        context.FindDefinedTypeSymbol(typeName) is { TypeKind: TypeKind.Delegate } symbol ? symbol : null;

    // The lookup FindUnderlyingStructSymbol documents, with no filter on the kind of type found.
    private static INamedTypeSymbol? FindDefinedTypeSymbol(this GeneratorExecutionContext context, string typeName)
    {
        INamedTypeSymbol? symbol = context.Compilation.FindTypeSymbol(typeName);

        if (symbol is null && !GetUnderlyingTypeName(typeName).Replace("global::", "").StartsWith("go.", StringComparison.Ordinal))
            symbol = context.Compilation.FindTypeSymbol($"go.{GetUnderlyingTypeName(typeName).Replace("global::", "")}");

        return symbol;
    }
}
