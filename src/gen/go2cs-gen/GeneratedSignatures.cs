// GeneratedSignatures.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;

namespace go2cs;

/// <summary>
/// A compilation of converted code with the signatures its own other generators write for it: the constructor TypeGenerator
/// gives a struct, one parameter per field, the <c>Ꮡname</c> reference it gives each field, and the <c>ж&lt;T&gt;</c> twin
/// RecvGenerator gives a method.
/// </summary>
/// <remarks>
/// No generator sees what another wrote, so in the compilation a generator is handed, <c>new reply(1, slice&lt;item&gt;(...))</c>
/// and <c>Ꮡs.put(slice&lt;item&gt;(...))</c> do not bind: the operation tree has no conversion of the argument to the
/// parameter's interface, and the result of <c>Ꮡs.items()</c> has no type. A generator that reads bodies (EscapeRegistryGenerator)
/// reads this compilation instead, and what it answers is spelled into source, so no symbol of it leaves the generator. The
/// signatures stand in the class and file of the declaration they come from, whose usings their types are spelled with, and have
/// no body. They are read from syntax alone.
/// </remarks>
internal static class GeneratedSignatures
{
    public static Compilation DeclareIn(Compilation compilation)
    {
        // The twins source declares itself, which RecvGenerator leaves alone (RecvGenerator.HasDeclaredPointerTwin).
        HashSet<string> declared = [];

        foreach (MethodDeclarationSyntax method in compilation.SyntaxTrees.SelectMany(tree => Methods(tree.GetRoot())))
        {
            if (method.ParameterList.Parameters[0].Type is GenericNameSyntax { Identifier.ValueText: "ж", TypeArgumentList.Arguments: [{ } pointee] })
                declared.Add(Key(method, pointee));
        }

        foreach (SyntaxTree tree in compilation.SyntaxTrees)
        {
            SyntaxNode root = tree.GetRoot();
            SyntaxNode extended = new Declarer(declared).Visit(root);

            if (extended != root)
                compilation = compilation.ReplaceSyntaxTree(tree, tree.WithRootAndOptions(extended, tree.Options));
        }

        return compilation;
    }

    private static IEnumerable<MethodDeclarationSyntax> Methods(SyntaxNode root) =>
        root.DescendantNodes(node => node is CompilationUnitSyntax or BaseNamespaceDeclarationSyntax or ClassDeclarationSyntax)
            .OfType<MethodDeclarationSyntax>().Where(IsExtension);

    private static bool IsExtension(MethodDeclarationSyntax method) =>
        method.ParameterList.Parameters.Count > 0 && method.ParameterList.Parameters[0].Modifiers.Any(SyntaxKind.ThisKeyword);

    private static string Key(MethodDeclarationSyntax method, TypeSyntax pointee) =>
        $"{method.Identifier.ValueText} {pointee} {method.ParameterList.Parameters.Count}";

    private sealed class Declarer(HashSet<string> declared) : CSharpSyntaxRewriter
    {
        public override SyntaxNode? VisitMethodDeclaration(MethodDeclarationSyntax node) => node;

        public override SyntaxNode? VisitClassDeclaration(ClassDeclarationSyntax node)
        {
            MemberDeclarationSyntax[] twins = [.. node.Members.OfType<MethodDeclarationSyntax>().Where(IsExtension).Select(Twin).OfType<MemberDeclarationSyntax>()];
            ClassDeclarationSyntax visited = (ClassDeclarationSyntax)base.VisitClassDeclaration(node)!;

            return twins.Length == 0 ? visited : visited.AddMembers(twins);
        }

        public override SyntaxNode? VisitStructDeclaration(StructDeclarationSyntax node) =>
            node.Modifiers.Any(SyntaxKind.PartialKeyword) ? node.AddMembers([.. StructMembers(node)]) : node;

        private MemberDeclarationSyntax? Twin(MethodDeclarationSyntax method)
        {
            ParameterSyntax receiver = method.ParameterList.Parameters[0];

            if (receiver.Type is null or GenericNameSyntax { Identifier.ValueText: "ж" } || declared.Contains(Key(method, receiver.Type)))
                return null;

            string parameters = string.Join(", ", method.ParameterList.Parameters.Skip(1).Select(parameter => parameter.ToString())
                .Prepend($"this global::go.ж<{receiver.Type}> {receiver.Identifier}"));

            return SyntaxFactory.ParseMemberDeclaration($"internal static {method.ReturnType} {method.Identifier}{method.TypeParameterList}({parameters}) {method.ConstraintClauses} => throw null!;");
        }

        // The constructor, whose parameters stand in the order of the members (GetStructMembers: an embed may be a ref
        // property), and the reference `s.of(T.Ꮡname)` reads.
        private static IEnumerable<MemberDeclarationSyntax> StructMembers(StructDeclarationSyntax type)
        {
            List<(TypeSyntax type, SyntaxToken name)> members = [];

            foreach (MemberDeclarationSyntax member in type.Members.Where(member => !member.Modifiers.Any(SyntaxKind.StaticKeyword) && !member.Modifiers.Any(SyntaxKind.ConstKeyword)))
            {
                if (member is PropertyDeclarationSyntax { Type: RefTypeSyntax embed } property)
                    members.Add((embed.Type, property.Identifier));
                else if (member is FieldDeclarationSyntax field)
                    members.AddRange(field.Declaration.Variables.Select(variable => (field.Declaration.Type, variable.Identifier)));
            }

            if (members.Count == 0)
                yield break;

            if (!type.Members.OfType<ConstructorDeclarationSyntax>().Any(constructor => constructor.ParameterList.Parameters.Count == members.Count))
                yield return SyntaxFactory.ParseMemberDeclaration($"internal {type.Identifier}({string.Join(", ", members.Select(member => $"{member.type} {member.name} = default!"))}) => throw null!;")!;

            foreach ((TypeSyntax memberType, SyntaxToken name) in members)
                yield return SyntaxFactory.ParseMemberDeclaration($"internal static ref {memberType} Ꮡ{name.ValueText}(ref {type.Identifier}{type.TypeParameterList} instance) => throw null!;")!;
        }
    }
}
