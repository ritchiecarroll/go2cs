// GenericCalls.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.Operations;

namespace go2cs;

/// <summary>
/// The types that generic functions convert to an interface, closed over the type arguments of their calls:
/// <c>decode[T]</c>, whose body hands a <c>*T</c> to json.Unmarshal, converts a <c>*reply</c> where it is called with a reply.
/// </summary>
/// <remarks>
/// A generic function of this compilation is read: what its body converts, and what the generic functions it calls convert,
/// with the type arguments put in. One of another assembly has no body here, so each type argument of a call counts as
/// converted, and with them the containers over its type parameters that its own package recorded (<see cref="Recorded"/>).
/// golib's own generic functions (append, make, heap) hand no value to reflect, and are left out;
/// the one that does is OrTypedNilFunc (EscapeRegistryGenerator.Escaping).
/// </remarks>
internal sealed class GenericCalls(Compilation compilation)
{
    // The record of one generic function that another package can call: [assembly: AssemblyMetadata("go2cs.GenericEscapes", "...")]
    // with the function's documentation id and the ids of the containers over its type parameters that it converts to an
    // interface, a space between them. `func Decode[T any](s string) (map[string][]T, error)` records map[string][]T, so
    // that a package that calls Decode[item] can register map[string][]item.
    internal const string RecordKey = "go2cs.GenericEscapes";

    private readonly Dictionary<IAssemblySymbol, Dictionary<string, string[]>> m_records = new(SymbolEqualityComparer.Default);
    private readonly Dictionary<IMethodSymbol, HashSet<ITypeSymbol>> m_escapes = new(SymbolEqualityComparer.Default);
    private readonly Dictionary<IMethodSymbol, HashSet<IMethodSymbol>> m_inner = new(SymbolEqualityComparer.Default);
    private readonly Dictionary<INamedTypeSymbol, HashSet<IMethodSymbol>> m_outer = new(SymbolEqualityComparer.Default);

    // Records that the body of a generic function converts a type over its type parameters to an interface.
    public void Escapes(IMethodSymbol generic, ITypeSymbol source) => Add(m_escapes, generic, source);

    // Records a call of a generic function (or a reference to one) in the body of a generic function, or in any other body.
    public void Read(INamedTypeSymbol package, IMethodSymbol? generic, IOperation operation)
    {
        IMethodSymbol? called = operation switch
        {
            IInvocationOperation invocation => invocation.TargetMethod,
            IMethodReferenceOperation reference => reference.Method,
            _ => null
        };

        if (called is not { IsGenericMethod: true, ContainingAssembly.Name: not "golib" } || called.TypeArguments.Any(argument => argument.TypeKind == TypeKind.Error))
            return;

        if (!called.TypeArguments.Any(EscapeRegistryGenerator.ContainsTypeParameter))
            Add(m_outer, package, called);
        else if (generic is not null)
            Add(m_inner, generic, called);
    }

    // Every type a call converts, with the package that makes the call.
    public IEnumerable<(INamedTypeSymbol package, ITypeSymbol source)> Closed()
    {
        foreach (KeyValuePair<INamedTypeSymbol, HashSet<IMethodSymbol>> pair in m_outer)
        {
            foreach (ITypeSymbol source in Converted(pair.Value))
                yield return (pair.Key, source);
        }
    }

    // The types that a generic function of this package converts, over its own type parameters.
    public IEnumerable<ITypeSymbol> Converted(IMethodSymbol generic) => Converted([generic]);

    private IEnumerable<ITypeSymbol> Converted(IEnumerable<IMethodSymbol> calls)
    {
        HashSet<IMethodSymbol> read = new(SymbolEqualityComparer.Default);
        Stack<(IMethodSymbol called, int depth)> pending = new(calls.Select(called => (called, 0)));

        while (pending.Count > 0)
        {
            (IMethodSymbol called, int depth) = pending.Pop();

            if (depth > 16 || !read.Add(called))
                continue;

            if (WithBody(called) is not { } body)
            {
                foreach (ITypeSymbol argument in called.TypeArguments)
                    yield return argument;

                foreach (ITypeSymbol container in Recorded(called))
                    yield return container;

                continue;
            }

            IMethodSymbol definition = body.OriginalDefinition;

            if (m_escapes.TryGetValue(definition, out HashSet<ITypeSymbol>? escapes))
            {
                foreach (ITypeSymbol escape in escapes)
                {
                    if (Close(escape, body) is { } source)
                        yield return source;
                }
            }

            if (m_inner.TryGetValue(definition, out HashSet<IMethodSymbol>? inner))
            {
                foreach (IMethodSymbol call in inner)
                {
                    ITypeSymbol?[] arguments = [.. call.TypeArguments.Select(argument => Close(argument, body))];

                    if (arguments.All(argument => argument is not null))
                        pending.Push((call.OriginalDefinition.Construct([.. arguments.OfType<ITypeSymbol>()]), depth + 1));
                }
            }
        }
    }

    // The method whose body a call runs, if this compilation has it: the method itself, or the one its ж<T> twin stands for.
    private static IMethodSymbol? WithBody(IMethodSymbol method)
    {
        if (HasBody(method.OriginalDefinition))
            return method;

        return Written(method.OriginalDefinition) is { } written && HasBody(written) ? written.Construct([.. method.TypeArguments]) : null;
    }

    // The method of Go's source that a generated ж<T> twin stands for: the one beside it whose receiver is the T itself.
    private static IMethodSymbol? Written(IMethodSymbol twin) =>
        twin.Parameters is [{ Type: INamedTypeSymbol { Name: "ж", TypeArguments: [{ } pointee] } }, ..]
            ? twin.ContainingType.GetMembers(twin.Name).OfType<IMethodSymbol>().FirstOrDefault(other =>
                other.Arity == twin.Arity && other.Parameters.Length == twin.Parameters.Length &&
                SymbolEqualityComparer.Default.Equals(pointee.OriginalDefinition, other.Parameters[0].Type.OriginalDefinition))
            : null;

    // Source of this compilation, but no signature that GeneratedSignatures declared.
    private static bool HasBody(IMethodSymbol definition) =>
        definition.DeclaringSyntaxReferences.Any(reference => !GeneratedSignatures.Declared(reference.GetSyntax()));

    // The containers that a call of another assembly's generic function converts, as that function's own package recorded
    // them. A type that this compilation cannot find (one of an assembly it does not reference) is left out.
    private IEnumerable<ITypeSymbol> Recorded(IMethodSymbol called)
    {
        if (Written(called.OriginalDefinition) is { } written)
            called = written.Construct([.. called.TypeArguments]);

        IMethodSymbol definition = called.OriginalDefinition;

        if (definition.ContainingAssembly is not { } assembly || definition.GetDocumentationCommentId() is not { } id)
            return [];

        if (!m_records.TryGetValue(assembly, out Dictionary<string, string[]>? records))
        {
            m_records[assembly] = records = [];

            foreach (AttributeData attribute in assembly.GetAttributes())
            {
                if (attribute.AttributeClass?.Name == "AssemblyMetadataAttribute" && attribute.ConstructorArguments is [{ Value: RecordKey }, { Value: string record }])
                {
                    string[] ids = record.Split(' ');
                    records[ids[0]] = [.. ids.Skip(1)];
                }
            }
        }

        return records.TryGetValue(id, out string[]? containers)
            ? containers.Select(container => DocumentationCommentId.GetFirstSymbolForReferenceId(container, compilation))
                .OfType<ITypeSymbol>().Select(container => Close(container, called)).OfType<ITypeSymbol>()
            : [];
    }

    // The record of a generic function, or null for one that converts no container over its type parameters.
    public static string? Record(IMethodSymbol generic, IEnumerable<ITypeSymbol> containers)
    {
        string[] ids = [.. containers.Select(DocumentationCommentId.CreateReferenceId).Distinct().OrderBy(id => id, System.StringComparer.Ordinal)];

        return ids.Length > 0 && generic.GetDocumentationCommentId() is { } id ? $"{id} {string.Join(" ", ids)}" : null;
    }

    // A type of a generic function's body with the call's type arguments in place of the type parameters, or null for one
    // that still holds a type parameter.
    private static ITypeSymbol? Close(ITypeSymbol type, IMethodSymbol called)
    {
        switch (type)
        {
            case ITypeParameterSymbol parameter:
                return SymbolEqualityComparer.Default.Equals(parameter.DeclaringMethod, called.OriginalDefinition) ? called.TypeArguments[parameter.Ordinal] : null;
            case INamedTypeSymbol named when EscapeRegistryGenerator.ContainsTypeParameter(named):
                ITypeSymbol?[] arguments = [.. named.TypeArguments.Select(argument => Close(argument, called))];

                return named.IsGenericType && arguments.All(argument => argument is not null) && named.ContainingType is not { IsGenericType: true }
                    ? named.OriginalDefinition.Construct([.. arguments.OfType<ITypeSymbol>()])
                    : null;
            default:
                return EscapeRegistryGenerator.ContainsTypeParameter(type) ? null : type;
        }
    }

    private static void Add<TKey, TValue>(Dictionary<TKey, HashSet<TValue>> sets, TKey key, TValue value) where TKey : ISymbol where TValue : ISymbol
    {
        if (!sets.TryGetValue(key, out HashSet<TValue>? set))
            sets[key] = set = new HashSet<TValue>((IEqualityComparer<TValue>)(object)SymbolEqualityComparer.Default);

        set.Add(value);
    }
}
