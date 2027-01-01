// GoMethodHosts.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using System.Runtime.CompilerServices;
using Microsoft.CodeAnalysis;

namespace go2cs;

/// <summary>
/// Finds, in metadata, the classes that hold a Go type's methods of its own package.
/// </summary>
/// <remarks>
/// <para>
/// A method a Go type declares is an extension method on the type's method holder, a static class beside the package
/// class that the converter declares once and marks <c>[GoMethodHost(typeof(T))]</c>. The methods a <c>_test.go</c>
/// file declares on a type of the package it tests are on a second holder where both files compile into one
/// assembly, so a type has every holder its namespace marks for it. A type without a holder (a hand-owned type whose
/// methods are written in its package class) keeps them in the package class. A method a struct
/// promotes from an embedded field of its own package is an extension method on the struct's promoted-method class,
/// which <c>StructTypeTemplate</c> generates beside the package class and marks <c>[GoPromotedHost(typeof(T))]</c>. A
/// reader that asks which methods a type has asks all three, through
/// <see cref="PackageMethods(INamedTypeSymbol, ITypeSymbol)"/>.
/// </para>
/// <para>
/// Each class is found by its attribute, never by deriving its name from the type's: the name is unique only
/// while no package class stem holds the lifted-name marker, which GO2CS0001 reports and does not refuse.
/// </para>
/// </remarks>
internal static class GoMethodHosts
{
    private const string PromotedHostAttributeName = "GoPromotedHostAttribute";

    /// <summary>
    /// The name of the attribute that marks a type's method holder.
    /// </summary>
    public const string MethodHostAttributeName = "GoMethodHostAttribute";

    // The classes of one namespace that hold methods, each by the type its attribute names.
    private sealed class Hosts
    {
        public readonly Dictionary<ISymbol, INamedTypeSymbol> Promoted = new(SymbolEqualityComparer.Default);
        public readonly Dictionary<ISymbol, List<INamedTypeSymbol>> Declared = new(SymbolEqualityComparer.Default);
    }

    private static readonly ConditionalWeakTable<INamespaceSymbol, Hosts> s_hosts = new();

    /// <summary>
    /// Whether <paramref name="method"/> carries golib's <c>[GoPromoted]</c> mark: a promoted method's forwarder, or a
    /// defined type's Go method set entry.
    /// </summary>
    public static bool IsPromotedMark(IMethodSymbol method) =>
        method.GetAttributes().Any(attribute => attribute.AttributeClass is { Name: "GoPromotedAttribute", ContainingNamespace.Name: "go" });

    /// <summary>
    /// The method names two embeds of <paramref name="type"/> tie for, so Go promotes them to the type from neither, each
    /// with the depth of the tie below the type: the <c>[GoAmbiguousPromotion(name, depth)]</c> marks the TypeGenerator
    /// wrote on it when its assembly was built, or for a type defined over a struct the converter wrote in its package's
    /// package_info.cs. Such a name still hides what lies deeper.
    /// </summary>
    public static IEnumerable<(string Name, int Depth)> AmbiguousPromotions(INamedTypeSymbol type)
    {
        foreach (AttributeData attribute in type.GetAttributes())
        {
            if (attribute.AttributeClass is { Name: "GoAmbiguousPromotionAttribute", ContainingNamespace.Name: "go" } &&
                attribute.ConstructorArguments is [{ Value: string name }, { Value: int depth }])
                yield return (name, depth);
        }
    }

    /// <summary>
    /// Whether <paramref name="method"/> is an unmarked method of a promoted-method class: the box shim the TypeGenerator
    /// writes beside each forwarder. It is a promotion, at the depth its marked twin says, and never a method its
    /// receiver declares.
    /// </summary>
    public static bool IsPromotedHostShim(IMethodSymbol method) =>
        !IsPromotedMark(method) && method.ContainingType is INamedTypeSymbol host &&
        host.GetAttributes().Any(attribute => attribute.AttributeClass?.Name == PromotedHostAttributeName);

    /// <summary>
    /// Gets the methods <paramref name="type"/> declares: those of <paramref name="packageClass"/> followed by
    /// those of each of the type's method holders.
    /// </summary>
    /// <remarks>
    /// The package class comes first and whole: it holds the package's functions and, for a type without a holder,
    /// its methods, and each caller already selects by receiver.
    /// </remarks>
    public static IEnumerable<IMethodSymbol> DeclaredMethods(INamedTypeSymbol packageClass, ITypeSymbol type)
    {
        IEnumerable<IMethodSymbol> methods = packageClass.GetMembers().OfType<IMethodSymbol>();

        return methods.Concat(MethodHolders(type).SelectMany(holder => holder.GetMembers().OfType<IMethodSymbol>()));
    }

    /// <summary>
    /// Gets the methods named <paramref name="name"/> that <paramref name="type"/> declares: those of
    /// <paramref name="packageClass"/> followed by those of each of the type's method holders.
    /// </summary>
    public static IEnumerable<IMethodSymbol> DeclaredMethods(INamedTypeSymbol packageClass, ITypeSymbol type, string name)
    {
        IEnumerable<IMethodSymbol> methods = packageClass.GetMembers(name).OfType<IMethodSymbol>();

        return methods.Concat(MethodHolders(type).SelectMany(holder => holder.GetMembers(name).OfType<IMethodSymbol>()));
    }

    /// <summary>
    /// Whether <paramref name="type"/> itself declares the method <paramref name="name"/> with a value receiver. One it
    /// promotes from an embed is not such a method, nor is one with a pointer receiver.
    /// </summary>
    public static bool DeclaresValueMethod(INamedTypeSymbol type, string name) =>
        type.ContainingType is { } packageClass && DeclaredMethods(packageClass, type, name).Any(method =>
            method is { IsStatic: true, Parameters.Length: > 0 } &&
            method.Parameters[0].RefKind == RefKind.None &&
            SymbolEqualityComparer.Default.Equals(method.Parameters[0].Type.OriginalDefinition, type.OriginalDefinition) &&
            MethodSyntaxExtensions.EntryDepthOf(method) == 0 && !IsPromotedMark(method) && !IsPromotedHostShim(method));

    /// <summary>
    /// Gets the methods <paramref name="type"/> declares (<see cref="DeclaredMethods(INamedTypeSymbol, ITypeSymbol)"/>)
    /// followed by the promoted methods its own class holds, when it has one.
    /// </summary>
    public static IEnumerable<IMethodSymbol> PackageMethods(INamedTypeSymbol packageClass, ITypeSymbol type)
    {
        IEnumerable<IMethodSymbol> methods = DeclaredMethods(packageClass, type);

        return PromotedHost(type) is INamedTypeSymbol host ? methods.Concat(host.GetMembers().OfType<IMethodSymbol>()) : methods;
    }

    /// <summary>
    /// Gets the methods named <paramref name="name"/> that <paramref name="type"/> declares followed by those its
    /// own promoted-method class holds, when it has one.
    /// </summary>
    public static IEnumerable<IMethodSymbol> PackageMethods(INamedTypeSymbol packageClass, ITypeSymbol type, string name)
    {
        IEnumerable<IMethodSymbol> methods = DeclaredMethods(packageClass, type, name);

        return PromotedHost(type) is INamedTypeSymbol host ? methods.Concat(host.GetMembers(name).OfType<IMethodSymbol>()) : methods;
    }

    /// <summary>
    /// Gets the Go methods <paramref name="type"/> has, each with how many embeds below it Go reaches the method: 0 for
    /// one it declares, and the depth its <c>[GoPromoted(Depth = N)]</c> mark says for one it promotes from its own
    /// package or another, or for a defined type's method set entry. With a <paramref name="name"/>, the methods of it.
    /// </summary>
    /// <remarks>
    /// A forwarder that does not say its depth is left out, since it is one level down at least: the unmarked box form
    /// beside each marked forwarder, and every forwarder of an assembly built before the mark. The methods a type
    /// promotes from ANOTHER package are in its cross-package class, which carries no host attribute and is found by
    /// its name (<see cref="CrossPackageForwarderClass"/>).
    /// </remarks>
    public static IEnumerable<(IMethodSymbol Method, int Depth)> RankedMethods(INamedTypeSymbol packageClass, INamedTypeSymbol type, string? name = null)
    {
        INamedTypeSymbol? crossPackage = CrossPackageForwarderClass(type);
        IEnumerable<ISymbol> forwarders = crossPackage is null ? [] : name is null ? crossPackage.GetMembers() : crossPackage.GetMembers(name);
        IEnumerable<IMethodSymbol> methods = name is null ? PackageMethods(packageClass, type) : PackageMethods(packageClass, type, name);

        foreach (IMethodSymbol method in methods.Concat(forwarders.OfType<IMethodSymbol>()))
        {
            if (method is not { IsStatic: true, Parameters.Length: > 0 })
                continue;

            ITypeSymbol receiver = method.Parameters[0].Type;
            bool isBoxForm = false;

            if (receiver is INamedTypeSymbol { Name: "ж", TypeArguments: [ITypeSymbol element] })
            {
                receiver = element;
                isBoxForm = true;
            }

            if (!SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, type.OriginalDefinition))
                continue;

            int depth = MethodSyntaxExtensions.EntryDepthOf(method);

            // The box form the RecvGenerator writes beside a defined type's entry says no depth; it is as deep as the entry.
            // Read as declared by the type itself, it won over another embed's method where Go sees a tie.
            if (depth == 0 && isBoxForm)
            {
                depth = method.ContainingType.GetMembers(method.Name).OfType<IMethodSymbol>()
                    .Where(twin => twin.Parameters.Length > 0 && SymbolEqualityComparer.Default.Equals(twin.Parameters[0].Type.OriginalDefinition, type.OriginalDefinition))
                    .Select(MethodSyntaxExtensions.EntryDepthOf).FirstOrDefault();
            }

            if (depth == 0 && (IsPromotedMark(method) || IsPromotedHostShim(method) || SymbolEqualityComparer.Default.Equals(method.ContainingType, crossPackage)))
                continue;

            yield return (method, depth);
        }
    }

    /// <summary>
    /// Gets the class that holds the forwarders of the methods <paramref name="type"/> promotes from another package,
    /// beside its package class in the type's own namespace, or null when it has none.
    /// </summary>
    public static INamedTypeSymbol? CrossPackageForwarderClass(INamedTypeSymbol type)
    {
        INamedTypeSymbol? packageClass = type.ContainingType;

        while (packageClass?.ContainingType is not null)
            packageClass = packageClass.ContainingType;

        return packageClass?.ContainingNamespace?
            .GetTypeMembers(Templates.StructType.StructTypeTemplate.XpkgClassName(packageClass.Name, type.Name))
            .FirstOrDefault();
    }

    /// <summary>
    /// Gets the classes that hold the methods <paramref name="type"/> declares, in the ordinal order of their
    /// names; none when its package class holds them.
    /// </summary>
    public static IReadOnlyList<INamedTypeSymbol> MethodHolders(ITypeSymbol type) =>
        HostsOf(type) is { } hosts && hosts.Declared.TryGetValue(type.OriginalDefinition, out List<INamedTypeSymbol>? holders) ? holders : [];

    /// <summary>
    /// Gets the class that holds <paramref name="type"/>'s promoted methods of its own package, or null when
    /// it has none.
    /// </summary>
    public static INamedTypeSymbol? PromotedHost(ITypeSymbol type) =>
        HostsOf(type) is { } hosts && hosts.Promoted.TryGetValue(type.OriginalDefinition, out INamedTypeSymbol? host) ? host : null;

    /// <summary>
    /// Gets whether <paramref name="class"/> is a method holder: a class marked <c>[GoMethodHost]</c>.
    /// </summary>
    public static bool IsMethodHost(INamedTypeSymbol? @class) =>
        @class is { IsStatic: true } && @class.GetAttributes().Any(attribute => IsHostAttribute(attribute, MethodHostAttributeName, out _));

    /// <summary>
    /// Gets the package class of the type whose methods <paramref name="class"/> holds, or <paramref name="class"/>
    /// itself when it is no method holder.
    /// </summary>
    public static INamedTypeSymbol PackageClassOf(INamedTypeSymbol @class)
    {
        if (!@class.IsStatic)
            return @class;

        foreach (AttributeData attribute in @class.GetAttributes())
        {
            if (!IsHostAttribute(attribute, MethodHostAttributeName, out INamedTypeSymbol? named))
                continue;

            INamedTypeSymbol? package = named!.ContainingType;

            while (package?.ContainingType is not null)
                package = package.ContainingType;

            return package ?? @class;
        }

        return @class;
    }

    /// <summary>
    /// Gets the fully qualified name of the class a static call of <paramref name="type"/>'s method
    /// <paramref name="name"/> names: its promoted-method class when that class holds the name, else the method
    /// holder that holds it, else its package class. A type that declares a method promotes none of that name and
    /// declares it once, so one class holds every form of it.
    /// </summary>
    public static string StaticClass(ITypeSymbol type, string name) =>
        (HostOf(type, name) ?? type.ContainingType)?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? "";

    /// <summary>
    /// Gets the class beside <paramref name="type"/>'s package class that holds its method
    /// <paramref name="name"/>: its promoted-method class when that class holds the name, else the method holder
    /// that holds it, else null (the package class holds it, or nothing does).
    /// </summary>
    public static INamedTypeSymbol? HostOf(ITypeSymbol type, string name)
    {
        string member = name.TrimStart('@');

        if (PromotedHost(type) is INamedTypeSymbol host && !host.GetMembers(member).IsEmpty)
            return host;

        return MethodHolders(type).FirstOrDefault(holder => !holder.GetMembers(member).IsEmpty);
    }

    /// <summary>
    /// Gets every method holder <paramref name="namespace"/> declares, in the ordinal order of their names.
    /// </summary>
    /// <remarks>
    /// The namespace of a class this compilation declares is its own module's: the holders are those of the
    /// package being compiled, with its test files' where both compile into one assembly.
    /// </remarks>
    public static IEnumerable<INamedTypeSymbol> NamespaceHolders(INamespaceSymbol @namespace) =>
        s_hosts.GetValue(@namespace, ReadHosts).Declared.Values
            .SelectMany(holders => holders)
            .Distinct<INamedTypeSymbol>(SymbolEqualityComparer.Default)
            .OrderBy(holder => holder.Name, System.StringComparer.Ordinal);

    private static Hosts? HostsOf(ITypeSymbol type)
    {
        if (type is not INamedTypeSymbol || type.ContainingType?.ContainingNamespace is not INamespaceSymbol @namespace)
            return null;

        return s_hosts.GetValue(@namespace, ReadHosts);
    }

    // Every method-holding class of one namespace, by the type its attribute names. A type's ContainingNamespace is
    // its own module's, so this reads one assembly's classes and never another's.
    private static Hosts ReadHosts(INamespaceSymbol @namespace)
    {
        Hosts hosts = new();

        foreach (INamedTypeSymbol candidate in @namespace.GetTypeMembers())
        {
            if (!candidate.IsStatic)
                continue;

            foreach (AttributeData attribute in candidate.GetAttributes())
            {
                if (IsHostAttribute(attribute, PromotedHostAttributeName, out INamedTypeSymbol? named))
                    hosts.Promoted[named!.OriginalDefinition] = candidate;
                else if (IsHostAttribute(attribute, MethodHostAttributeName, out named))
                    HoldersOf(named!.OriginalDefinition).Add(candidate);
            }
        }

        // The namespace lists its classes in no stated order; a reader that takes the first holder of a name takes
        // the same one on every run.
        foreach (List<INamedTypeSymbol> holders in hosts.Declared.Values)
            holders.Sort(static (left, right) => string.CompareOrdinal(left.Name, right.Name));

        return hosts;

        List<INamedTypeSymbol> HoldersOf(ISymbol type)
        {
            if (!hosts.Declared.TryGetValue(type, out List<INamedTypeSymbol>? holders))
                hosts.Declared[type] = holders = [];

            return holders;
        }
    }

    private static bool IsHostAttribute(AttributeData attribute, string name, out INamedTypeSymbol? named)
    {
        named = null;

        if (attribute.AttributeClass is not { ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } } attributeClass ||
            attributeClass.Name != name || attribute.ConstructorArguments is not [{ Value: INamedTypeSymbol target }])
        {
            return false;
        }

        named = target;
        return true;
    }
}
