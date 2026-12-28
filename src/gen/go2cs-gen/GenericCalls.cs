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
/// converted. golib's own generic functions (append, make, heap) hand no value to reflect, and are left out;
/// the one that does is OrTypedNilFunc (EscapeRegistryGenerator.Escaping).
/// </remarks>
internal sealed class GenericCalls
{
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
            HashSet<IMethodSymbol> read = new(SymbolEqualityComparer.Default);
            Stack<(IMethodSymbol called, int depth)> pending = new(pair.Value.Select(called => (called, 0)));

            while (pending.Count > 0)
            {
                (IMethodSymbol called, int depth) = pending.Pop();

                if (depth > 16 || !read.Add(called))
                    continue;

                if (!HasBody(called))
                {
                    foreach (ITypeSymbol argument in called.TypeArguments)
                        yield return (pair.Key, argument);

                    continue;
                }

                IMethodSymbol definition = called.OriginalDefinition;

                if (m_escapes.TryGetValue(definition, out HashSet<ITypeSymbol>? escapes))
                {
                    foreach (ITypeSymbol escape in escapes)
                    {
                        if (Close(escape, called) is { } source)
                            yield return (pair.Key, source);
                    }
                }

                if (m_inner.TryGetValue(definition, out HashSet<IMethodSymbol>? inner))
                {
                    foreach (IMethodSymbol call in inner)
                    {
                        ITypeSymbol?[] arguments = [.. call.TypeArguments.Select(argument => Close(argument, called))];

                        if (arguments.All(argument => argument is not null))
                            pending.Push((call.OriginalDefinition.Construct([.. arguments.OfType<ITypeSymbol>()]), depth + 1));
                    }
                }
            }
        }
    }

    // Source of this compilation, but no signature that GeneratedSignatures declared.
    private static bool HasBody(IMethodSymbol method) =>
        method.OriginalDefinition.DeclaringSyntaxReferences.Any(reference => !GeneratedSignatures.Declared(reference.GetSyntax()));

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
