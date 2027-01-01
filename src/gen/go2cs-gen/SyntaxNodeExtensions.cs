// SyntaxNodeExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Symbols;

namespace go2cs;

public static class SyntaxNodeExtensions
{
    public static string GetNamespaceName(this SyntaxNode syntaxNode)
    {
        BaseNamespaceDeclarationSyntax[] namespaceDeclarations = syntaxNode.Ancestors()
            .OfType<BaseNamespaceDeclarationSyntax>()
            .ToArray();

        if (!namespaceDeclarations.Any())
            return string.Empty;

        // Build the full namespace by joining nested namespaces
        string namespaceName = string.Join(".", namespaceDeclarations
            .Select(ns => ns.Name.ToString())
            .Reverse());

        return namespaceName;
    }

    public static string GetParentClassName(this SyntaxNode syntaxNode)
    {
        ClassDeclarationSyntax? classDeclaration = syntaxNode.Ancestors()
            .OfType<ClassDeclarationSyntax>()
            .FirstOrDefault();

        return classDeclaration?.Identifier.Text ?? string.Empty;
    }

    /// <summary>
    /// Tells whether the declaration stands directly in a <c>*_package</c> class, and that class directly in a namespace:
    /// the one place the generators reopen for it.
    /// </summary>
    public static bool IsInPackageClass(this BaseTypeDeclarationSyntax declaration) =>
        declaration.Parent is ClassDeclarationSyntax { Parent: BaseNamespaceDeclarationSyntax } packageClass &&
        packageClass.Identifier.Text.EndsWith(PackageSuffix, StringComparison.Ordinal);

    /// <summary>
    /// Tells whether the class is a Go package's: partial, named <c>*_package</c>, in the namespace <c>go</c> or below it, as the
    /// converter writes each one. A class of the user's own that has such a name by chance is not (issue J569).
    /// </summary>
    public static bool IsPackageClass(this ClassDeclarationSyntax declaration) =>
        declaration.Identifier.Text.EndsWith(PackageSuffix, StringComparison.Ordinal) &&
        declaration.Modifiers.Any(SyntaxKind.PartialKeyword) && IsGoNamespace(declaration.GetNamespaceName());

    /// <summary>
    /// Tells whether a namespace is <c>go</c> or lies below it, where golib and every converted package stand.
    /// </summary>
    public static bool IsGoNamespace(string namespaceName) =>
        namespaceName == "go" || namespaceName.StartsWith("go.", StringComparison.Ordinal);
}
