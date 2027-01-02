// MarkedMethodBodies.cs - Gbtc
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
using static Microsoft.CodeAnalysis.CSharp.SyntaxFactory;
using static go2cs.Symbols;

namespace go2cs;

/// <summary>
/// Finds the body behind the forwarder of a method that keeps its caller's frame.
/// </summary>
/// <remarks>
/// <para>
/// A Go method's body is a static method of its package class, <c>Write⁔</c>, and its callers reach it through a one-line forwarder,
/// <c>public static … Write(this ref writer w, …) =&gt; pkg_package.Write⁔(ref w, …)</c>. What go2cs-gen writes in front of the
/// method, a pointer overload or an interface adapter, used to call the forwarder, and .NET merged the three into one.
/// </para>
/// <para>
/// A method that Go code finds its caller through carries marks on every one of them that keep .NET from merging any
/// (<see cref="NoInliningPartials"/>), so a call through an interface was four real calls. What go2cs-gen writes calls the body
/// of such a method itself. The Go caller still calls a marked method and the body keeps its own marks, so the frames Go
/// sees are the same: none of the methods left out is a Go frame.
/// </para>
/// <para>
/// A body is internal, so this holds for the types of the package being compiled. Another package's method is called
/// through its forwarder.
/// </para>
/// </remarks>
internal static class MarkedMethodBodies
{
    /// <summary>
    /// How the forwarder takes its receiver, and hands it on.
    /// </summary>
    public enum Receiver
    {
        /// <summary>A copy, a Go value receiver: <c>this T t</c>.</summary>
        Value,

        /// <summary>By reference, a Go pointer receiver: <c>this ref T t</c>.</summary>
        Reference,

        /// <summary>The box itself, a Go pointer receiver whose address the method uses: <c>this ж&lt;T&gt; Ꮡt</c>.</summary>
        Box
    }

    /// <summary>
    /// Gets the call a marked method's forwarder makes, <c>pkg_package.Write⁔(ref w, data)</c>, or null where
    /// <paramref name="method"/> is no such forwarder.
    /// </summary>
    public static InvocationExpressionSyntax? CallOf(MethodDeclarationSyntax method) =>
        method.ExpressionBody?.Expression is InvocationExpressionSyntax { Expression: MemberAccessExpressionSyntax callee } call &&
        callee.Name.Identifier.Text.EndsWith(GeneratedPartials.MethodBodySuffix, StringComparison.Ordinal) &&
        RecvGenerator.HasNoInliningMark(method, null)
            ? call
            : null;

    /// <summary>
    /// Gets the call of the method itself that an interface adapter's call of its body stands for, or null where
    /// <paramref name="call"/> calls no body with a receiver and <paramref name="parameters"/> arguments:
    /// <c>m_box.Write(data)</c> for <c>pkg_package.Write⁔(ref m_box.DerefOrNull(), data)</c> and for
    /// <c>pkg_package.Write⁔(m_box, data)</c>. The call stands in no tree, so it is bound speculatively.
    /// </summary>
    public static InvocationExpressionSyntax? MethodCallOf(InvocationExpressionSyntax call, int parameters)
    {
        if (call.Expression is not MemberAccessExpressionSyntax { Name: IdentifierNameSyntax callee } ||
            !callee.Identifier.ValueText.EndsWith(GeneratedPartials.MethodBodySuffix, StringComparison.Ordinal) ||
            call.ArgumentList.Arguments.Count != parameters + 1)
            return null;

        ExpressionSyntax receiver = call.ArgumentList.Arguments[0].Expression;

        if (receiver is InvocationExpressionSyntax { ArgumentList.Arguments.Count: 0, Expression: MemberAccessExpressionSyntax { Name.Identifier.ValueText: "DerefOrNull" } pointee })
            receiver = pointee.Expression;

        string body = callee.Identifier.ValueText;

        return InvocationExpression(
            MemberAccessExpression(SyntaxKind.SimpleMemberAccessExpression, receiver.WithoutTrivia(),
                IdentifierName(body.Substring(0, body.Length - GeneratedPartials.MethodBodySuffix.Length))),
            ArgumentList(SeparatedList(call.ArgumentList.Arguments.Skip(1))));
    }

    /// <summary>
    /// Gets the bodies of the marked methods <paramref name="type"/> declares in this compilation, each by its method's
    /// name: the target of the call without type arguments, which the receiver always tells, and how it takes the receiver.
    /// </summary>
    public static Dictionary<string, (string Target, Receiver Receiver)> Of(ITypeSymbol type, Compilation compilation)
    {
        Dictionary<string, (string, Receiver)> bodies = new(StringComparer.Ordinal);

        if (!SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, compilation.Assembly))
            return bodies;

        foreach (IMethodSymbol method in GoMethodHosts.MethodHolders(type).SelectMany(holder => holder.GetMembers().OfType<IMethodSymbol>()))
        {
            if (method is not { IsExtensionMethod: true, Parameters.Length: > 0 })
                continue;

            if (method.DeclaringSyntaxReferences.Select(reference => reference.GetSyntax()).OfType<MethodDeclarationSyntax>().Select(CallOf)
                    .FirstOrDefault(call => call is not null) is not { Expression: MemberAccessExpressionSyntax callee })
                continue;

            IParameterSymbol receiver = method.Parameters[0];

            Receiver form = receiver.RefKind == RefKind.Ref ? Receiver.Reference :
                receiver.Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } ? Receiver.Box : Receiver.Value;

            bodies[method.Name] = ($"{callee.Expression}.{callee.Name.Identifier.Text}", form);
        }

        return bodies;
    }

    /// <summary>
    /// Gets the bodies of the marked methods <paramref name="type"/> declares with a value receiver, each by its method's name.
    /// </summary>
    public static Dictionary<string, string> ValueTargets(ITypeSymbol type, Compilation compilation) =>
        Of(type, compilation).Where(body => body.Value.Receiver == Receiver.Value).ToDictionary(body => body.Key, body => body.Value.Target, StringComparer.Ordinal);
}
