// ForeignPromotions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using System.Text;
using System.Text.RegularExpressions;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs;

/// <summary>
/// The unexported methods of other packages that this assembly's types have by promotion, from the converter's
/// <c>[assembly: GoForeignPromotion(…)]</c> records.
/// </summary>
/// <remarks>
/// <para>
/// <c>type retryOption struct { grpc.EmptyCallOption; max int }</c> implements grpc's <c>CallOption</c> through the
/// unexported <c>before</c> and <c>after</c> it promotes. Both are <c>internal</c> to grpc's assembly, and this compiler
/// does not import another assembly's internal members, so nothing here can find them: the record names each one, and the
/// embedded fields that lead to the type whose method it is.
/// </para>
/// <para>
/// An implementation of such a member calls the method on the embedded value itself, through an accessor declared in one
/// class for the package (<see cref="Emit"/>). The accessor names the class that holds the method by its metadata name,
/// since a static class cannot be a parameter's type, and .NET binds it when the call is compiled, under Native AOT too.
/// A method that is not there, in a library built from another conversion than the one this package compiled against, is
/// an error that names it.
/// </para>
/// </remarks>
internal sealed class ForeignPromotions(GeneratorExecutionContext context)
{
    private const string RootNamespace = "go";

    // The class of the accessors, nested in the package class.
    private const string AccessorClass = $"promoted{TempVarMarker}";

    private readonly ILookup<ISymbol, Record> m_records = context.Compilation.Assembly.GetAttributes()
        .Select(ReadRecord)
        .OfType<Record>()
        .ToLookup(record => record.Type, SymbolEqualityComparer.Default);

    // The accessors the implementations written so far call, for each package class: a declaration for each signature, since
    // two interfaces can name one method's parameters differently.
    private readonly SortedDictionary<(string Namespace, string PackageClass), SortedDictionary<string, string>> m_accessors = [];

    internal sealed record Record(ISymbol Type, string Method, string[] Path, bool PointerReceiver, bool Forwarded, string[]? Signature, SyntaxReference? Source)
    {
        // A forwarder for a method with a pointer receiver has no form over the value, and every forwarder has one over
        // the box.
        public bool TakesBox => PointerReceiver || Forwarded;
    }

    // One embedded field on the way to the method: the type it is read from, its name there, its type without the pointer,
    // and whether it holds a pointer.
    internal sealed record Hop(ITypeSymbol Owner, string Field, ITypeSymbol Type, bool Pointer);

    /// <summary>
    /// The implementation of one interface member with such a method.
    /// </summary>
    public sealed class Call
    {
        private readonly Record m_record;
        private readonly Hop[] m_hops;
        private readonly Hop[] m_openHops;
        private readonly string? m_accessor;
        private readonly string? m_interface;
        private readonly string? m_openInterface;
        private readonly string m_method;
        private readonly INamedTypeSymbol[] m_bases = [];
        private readonly INamedTypeSymbol[] m_openBases = [];

        // The method of an embedded interface: its member is public in C#, and the call dispatches to the method of the
        // value the field holds, as Go's does.
        internal Call(Record record, Hop[] hops, Hop[] openHops, INamedTypeSymbol declarer, INamedTypeSymbol openDeclarer)
            : this(record, hops, openHops, (string?)null)
        {
            m_interface = GlobalQualify(declarer.ToDisplayString());
            m_openInterface = GlobalQualify(openDeclarer.ToDisplayString());
        }

        // The method of a struct that the declaring type is defined over: the value is converted to each of them in turn.
        internal Call(Record record, Hop[] hops, Hop[] openHops, INamedTypeSymbol[] bases, INamedTypeSymbol[] openBases)
            : this(record, hops, openHops, (string?)null)
        {
            m_bases = bases;
            m_openBases = openBases;
        }

        internal Call(Record record, Hop[] hops, Hop[] openHops, string? accessor)
        {
            m_method = EscapeCsKeyword(record.Method);
            m_record = record;
            m_hops = hops;
            m_openHops = openHops;
            m_accessor = accessor;
        }

        /// <summary>
        /// Gets the embedded fields that lead to the method, joined by dots.
        /// </summary>
        public string Path => string.Join(".", m_record.Path);

        /// <summary>
        /// Gets the call.
        /// </summary>
        /// <param name="value">The implementing value as an expression, or its box.</param>
        /// <param name="isBox">Whether <paramref name="value"/> is the box, <c>ж&lt;T&gt;</c>.</param>
        /// <param name="open">Whether the implementation is written over a generic type's own parameters.</param>
        /// <param name="arguments">The arguments, as the member's signature names them.</param>
        public string Text(string value, bool isBox, bool open, string arguments)
        {
            string receiver = Receiver(open ? m_openHops : m_hops, m_record, value, isBox);

            foreach (INamedTypeSymbol definition in open ? m_openBases : m_bases)
                receiver = $"(({GlobalQualify(definition.ToDisplayString())}){receiver})";

            // The interface is named, since the field's own can have two methods of this name, each of its own package.
            if (m_interface is not null)
                return $"(({(open ? m_openInterface : m_interface)}){receiver}).{m_method}({arguments})";

            if (m_accessor is null)
                return $"{receiver}.{m_method}({arguments})";

            return $"{m_accessor}({receiver}{(arguments.Length > 0 ? $", {arguments}" : "")})";
        }
    }

    private static Record? ReadRecord(AttributeData attribute)
    {
        if (attribute.AttributeClass is not { Name: "GoForeignPromotionAttribute", ContainingNamespace: { Name: RootNamespace, ContainingNamespace.IsGlobalNamespace: true } } ||
            attribute.ConstructorArguments is not [{ Value: INamedTypeSymbol type }, { Value: string method }, { Value: string path }])
        {
            return null;
        }

        bool Has(string name) => attribute.NamedArguments.Any(argument => argument.Key == name && argument.Value.Value is true);

        string[]? signature = attribute.NamedArguments.FirstOrDefault(argument => argument.Key == "Signature").Value is { Kind: TypedConstantKind.Array, IsNull: false } types
            ? [.. types.Values.Select(value => value.Value as string ?? "")]
            : null;

        return new Record(type.OriginalDefinition, method, path.Split(['.'], StringSplitOptions.RemoveEmptyEntries), Has("PointerReceiver"), Has("Forwarded"), signature, attribute.ApplicationSyntaxReference);
    }

    /// <summary>
    /// Gets the call that implements <paramref name="member"/> for <paramref name="type"/>, or null when it is no such
    /// method.
    /// </summary>
    /// <param name="type">The implementing type.</param>
    /// <param name="member">The interface member, as the interface the type implements has it.</param>
    /// <param name="packageNamespace">The namespace of the package class the implementation is written into.</param>
    /// <param name="packageClass">The package class the implementation is written into.</param>
    public Call? Find(ITypeSymbol type, IMethodSymbol member, string packageNamespace, string packageClass)
    {
        // One of the other package's interfaces converted to another (`lib.CallOnly(a)`) needs no record: the value's own
        // interface has the method.
        if (type is INamedTypeSymbol { TypeKind: TypeKind.Interface } converted)
        {
            if (GetStampedScope(member) != "internal" || SymbolEqualityComparer.Default.Equals(member.ContainingAssembly, context.Compilation.Assembly) ||
                InterfaceMember(converted, member) is not { } held || InterfaceMember(converted.OriginalDefinition, member) is not { } openHeld)
            {
                return null;
            }

            return new Call(new Record(converted.OriginalDefinition, member.Name, [], false, false, null, null), [], [], held, openHeld);
        }

        foreach (Record record in m_records[type.OriginalDefinition])
        {
            if (record.Method != member.Name)
                continue;

            if (Hops(type, record.Path) is not { } hops || Hops(type.OriginalDefinition, record.Path) is not { } openHops || (hops.Length > 0 ? hops[^1].Type : type) is not INamedTypeSymbol declarer)
            {
                // Without the fields the member would be a stub that answers a zero value.
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, record.Source is { } source ? source.SyntaxTree.GetLocation(source.Span) : null,
                    record.Source?.GetSyntax().ToString() ?? record.Method, $"'{type.ToDisplayString()}' has no embedded field path '{string.Join(".", record.Path)}'"));

                continue;
            }

            // An embedded interface has the method, itself or from an interface it embeds.
            if (declarer.TypeKind == TypeKind.Interface)
            {
                if (InterfaceMember(declarer, member) is { } held && InterfaceMember((INamedTypeSymbol)openHops[^1].Type, member) is { } openHeld)
                    return new Call(record, hops, openHops, held, openHeld);

                continue;
            }

            // A type of this package that is defined over another's struct (`type D lib.T`) converts to it, one definition at a time.
            if (record.Forwarded && DefinedOver(declarer, member) is { } bases && DefinedOver((openHops.Length > 0 ? (INamedTypeSymbol)openHops[^1].Type : declarer.OriginalDefinition), member) is { } openBases)
                return new Call(record with { Forwarded = false }, hops, openHops, bases, openBases);

            // Another package's struct that has the method from an interface below an embed this assembly cannot name
            // implements that interface.
            if (record.Forwarded && NameableInterfaceMember(declarer, member) is { } implemented &&
                NameableInterfaceMember(openHops.Length > 0 ? (INamedTypeSymbol)openHops[^1].Type : declarer.OriginalDefinition, member) is { } openImplemented)
            {
                return new Call(record with { Forwarded = false }, hops, openHops, implemented, openImplemented);
            }

            // Where this assembly cannot name the interface either, the struct's own public method implements it.
            if (record.Forwarded && ImplementsPublicly(declarer, member))
                return new Call(record with { Forwarded = false }, hops, openHops, (string?)null);

            // An interface can hold two unexported methods of one name, each of its own package: a method implements the
            // member its own package declares.
            if (SymbolEqualityComparer.Default.Equals(PackageOf(declarer), PackageOf(member.ContainingType)))
            {
                // A method of this package's, recorded beside another package's of the same name, is called by its name.
                bool local = SymbolEqualityComparer.Default.Equals(declarer.ContainingAssembly, context.Compilation.Assembly);

                return new Call(record, hops, openHops, local ? null : Accessor(declarer, member, record, packageNamespace, packageClass));
            }
        }

        return null;
    }

    /// <summary>
    /// Whether <paramref name="openType"/>, a generic type over its own parameters, has a record for a method with the signature of
    /// <paramref name="member"/>, an interface member over the same parameters.
    /// </summary>
    /// <remarks>
    /// This assembly does not see the method, so its recorded signature is compared by the names of its types.
    /// </remarks>
    public bool Records(INamedTypeSymbol openType, IMethodSymbol member)
    {
        ITypeSymbol[] wanted = [member.ReturnType, .. member.Parameters.Select(parameter => parameter.Type)];

        foreach (Record record in m_records[openType.OriginalDefinition])
        {
            if (record.Method != member.Name || Hops(openType, record.Path) is not { } hops || (hops.Length > 0 ? hops[^1].Type : openType) is not INamedTypeSymbol declarer)
                continue;

            // The public member of a struct that has the method from an interface it embeds.
            if (declarer.GetMembers(member.Name).OfType<IMethodSymbol>().Any(method => !method.IsStatic && method.Parameters.Length == member.Parameters.Length && ImplementGenerator.SameSignature(method, member, 0)))
                return true;

            if (record.Signature is null)
            {
                if (!NamesTypeParameter(member))
                    return true;

                continue;
            }

            Dictionary<string, string> arguments = [];

            for (int i = 0; i < declarer.TypeArguments.Length; i++)
                arguments[declarer.OriginalDefinition.TypeParameters[i].Name] = SimpleNames(declarer.TypeArguments[i].ToDisplayString());

            if (record.Signature.Select(type => Regex.Replace(SimpleNames(type), @"\w+", match => arguments.TryGetValue(match.Value, out string? argument) ? argument : match.Value))
                .SequenceEqual(wanted.Select(type => SimpleNames(ImplementGenerator.WithoutTupleNames(type).ToDisplayString()))))
            {
                return true;
            }
        }

        return false;

        static string SimpleNames(string type) => Regex.Replace(type, @"global::|(?:@?\w+\.)+(?=@?\w)|[@\s]", "");
    }

    /// <summary>
    /// Whether the signature of <paramref name="member"/> names a type parameter.
    /// </summary>
    public static bool NamesTypeParameter(IMethodSymbol member)
    {
        return names(member.ReturnType) || member.Parameters.Any(parameter => names(parameter.Type));

        static bool names(ITypeSymbol type) => type is ITypeParameterSymbol || type is INamedTypeSymbol named && named.TypeArguments.Any(names);
    }

    /// <summary>
    /// Gets the call that implements <paramref name="member"/> for <paramref name="type"/>, a struct with no record for it,
    /// where Go selects the method from an interface embedded in the struct or below it, or null when it does not, or this
    /// assembly cannot tell.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <c>type w struct { lib.HoldsLocker; lib.HoldsNamer }</c> is lib's <c>Gate</c> by the <c>lock</c> of one embedded
    /// interface and the <c>Name</c> of another. The converter records the unexported methods of a struct only: one of an
    /// interface is public in C#, so the implementation can call it on the field, and has to find the field.
    /// </para>
    /// <para>
    /// The walk is Go's, one depth at a time, and ends at the first depth that has the method. A method of that name another
    /// package's struct declares is not visible here, but it has a record, or was refused, so it is never passed over. The one
    /// exception is an empty method of the only embed (<see cref="HoldsOneForeignEmbed"/>): there a method without a result
    /// is called on the field only where each struct of its package that the walk met implements it publicly, which
    /// go2cs-gen writes for an embedded interface's method alone. A struct that implements it otherwise is called itself:
    /// its own assembly knows the method.
    /// </para>
    /// </remarks>
    /// <param name="type">The implementing type.</param>
    /// <param name="member">The interface member, as the interface the type implements has it.</param>
    public Call? FindInEmbeddedInterface(ITypeSymbol type, IMethodSymbol member)
    {
        if (type is not INamedTypeSymbol { TypeKind: TypeKind.Struct } structType)
            return null;

        List<(string[] Path, INamedTypeSymbol Type)> level = [([], structType)];
        bool mayHaveNoRecord = member.ReturnsVoid && HoldsOneForeignEmbed(structType);

        for (int depth = 0; depth < 32 && level.Count > 0; depth++)
        {
            List<string[]?> found = [];
            List<(string[], INamedTypeSymbol)> next = [];

            foreach ((string[] path, INamedTypeSymbol holder) in level)
            {
                INamedTypeSymbol fields = holder;

                // A type defined over a struct has the struct's fields, and none of its methods but the promoted ones.
                for (int i = 0; i < 32 && (UnderlyingStruct(fields) ?? ForeignUnderlyingStruct(fields)) is { } underlying; i++)
                    fields = underlying;

                if (mayHaveNoRecord && SymbolEqualityComparer.Default.Equals(PackageOf(holder), PackageOf(member.ContainingType)) && !ImplementsPublicly(holder, member))
                    return level.Count == 1 && NameableInterfaceMember(holder, member) is not null ? CallAt(path) : null;

                foreach ((string spelled, INamedTypeSymbol embed) in ImplementGenerator.WalkEmbeds(fields))
                {
                    string name = spelled.EndsWith(".Value", StringComparison.Ordinal) ? spelled[..^".Value".Length] : spelled;

                    // The accessor of a field further down, which the struct promotes: the field itself is met there.
                    if (!fields.GetMembers(name).OfType<IFieldSymbol>().Any(field => !field.IsStatic))
                        continue;

                    bool reachable = ImplementGenerator.FieldReachable(fields, name, context.Compilation.Assembly);
                    string[] below = [.. path, name];

                    if (embed.TypeKind == TypeKind.Interface)
                    {
                        if (InterfaceMember(embed, member) is not null)
                            found.Add(reachable ? below : null);
                    }
                    else if (reachable)
                    {
                        next.Add((below, embed));
                    }
                    else
                    {
                        // What lies below a field this assembly cannot name is not known here.
                        return null;
                    }
                }
            }

            if (found.Count > 0)
                return found is [{ } selected] ? CallAt(selected) : null;

            level = next;
        }

        return null;

        // The call of the method on what path leads to: the interface that has it, or a struct that implements it.
        Call? CallAt(string[] path)
        {
            if (Hops(type, path) is not [.., { Type: INamedTypeSymbol closed }] hops || Hops(type.OriginalDefinition, path) is not [.., { Type: INamedTypeSymbol open }] openHops)
                return null;

            INamedTypeSymbol? held = closed.TypeKind == TypeKind.Interface ? InterfaceMember(closed, member) : NameableInterfaceMember(closed, member);
            INamedTypeSymbol? openHeld = open.TypeKind == TypeKind.Interface ? InterfaceMember(open, member) : NameableInterfaceMember(open, member);

            return held is null || openHeld is null ? null : new Call(new Record(type.OriginalDefinition, member.Name, path, false, false, null, null), hops, openHops, held, openHeld);
        }
    }

    // Whether the converter writes no record for an empty method that type promotes from another package's struct: type is
    // that package's, or a struct whose one embed is, and is not generic (the converter's adapterFindsOneEmbed).
    private bool HoldsOneForeignEmbed(INamedTypeSymbol type)
    {
        IAssemblySymbol assembly = context.Compilation.Assembly;

        if (!SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, assembly))
            return true;

        return UnderlyingStruct(type) is null &&
               ImplementGenerator.WalkEmbeds(type) is [(_, { IsGenericType: false } embed)] &&
               !SymbolEqualityComparer.Default.Equals(embed.ContainingAssembly, assembly);
    }

    // The struct another package's type is defined over, or null: its wrapper converts to it (InheritedType), and its
    // [GoType] names it.
    private static INamedTypeSymbol? ForeignUnderlyingStruct(INamedTypeSymbol type)
    {
        if (type.DeclaringSyntaxReferences.Length > 0 || !type.GetAttributes().Any(attribute => attribute is { AttributeClass.Name: "GoTypeAttribute", ConstructorArguments: [{ Value: string { Length: > 0 } }] }))
            return null;

        return type.GetMembers(WellKnownMemberNames.ImplicitConversionName)
            .OfType<IMethodSymbol>()
            .Where(conversion => SymbolEqualityComparer.Default.Equals(conversion.Parameters[0].Type, type))
            .Select(conversion => conversion.ReturnType)
            .OfType<INamedTypeSymbol>()
            .FirstOrDefault(target => target.TypeKind == TypeKind.Struct && PackageOf(target) is not null);
    }

    /// <summary>
    /// Whether <paramref name="type"/>, or anything it embeds, can supply another method of <paramref name="member"/>'s bare
    /// name: one this package declares, or one of an interface of a package other than the member's. golib reads a type's
    /// methods by that name, so the type's entry for the member is written only when no other can answer to it.
    /// </summary>
    /// <remarks>
    /// Every field is followed, embedded or not: an entry left out costs an assertion to an interface that has no record,
    /// and one too many calls the wrong method.
    /// </remarks>
    public bool NameHasRival(ITypeSymbol type, IMethodSymbol member)
    {
        HashSet<ISymbol> receivers = new(context.Compilation.GetSymbolsWithName(name => name == member.Name || name == $"{ShadowVarMarker}{member.Name}", SymbolFilter.Member)
            .OfType<IMethodSymbol>()
            .Where(method => method is { IsExtensionMethod: true, Parameters.Length: > 0 } && !ForwardsFromPackageOf(method, member))
            .Select(method => Pointee(method.Parameters[0].Type).OriginalDefinition), SymbolEqualityComparer.Default);

        HashSet<ISymbol> seen = new(SymbolEqualityComparer.Default);
        Stack<ITypeSymbol> pending = new([type]);

        while (pending.Count > 0)
        {
            ITypeSymbol current = Pointee(pending.Pop());

            if (!seen.Add(current.OriginalDefinition))
                continue;

            if (receivers.Contains(current.OriginalDefinition))
                return true;

            if (current is not INamedTypeSymbol { IsTupleType: false } named)
                continue;

            if (named.TypeKind == TypeKind.Interface)
            {
                if (named.GetAllBaseInterfaces(context.Compilation).Concat([named]).OfType<INamedTypeSymbol>().Any(iface =>
                        !SymbolEqualityComparer.Default.Equals(PackageOf(iface), PackageOf(member.ContainingType)) &&
                        iface.GetMembers(member.Name).OfType<IMethodSymbol>().Any(method => !method.IsStatic)))
                {
                    return true;
                }

                continue;
            }

            if (UnderlyingStruct(named) is { } underlying)
                pending.Push(underlying);

            foreach (ISymbol held in named.GetMembers())
            {
                if (held is IFieldSymbol { IsStatic: false } field)
                    pending.Push(field.Type);
                else if (held is IPropertySymbol { IsStatic: false, RefKind: not RefKind.None } property)
                    pending.Push(property.Type);
            }
        }

        return false;
    }

    // Whether method is the converter's forwarder of a method that an interface of member's own package declares: the
    // interface the forwarder names, or one that it embeds.
    private static bool ForwardsFromPackageOf(IMethodSymbol method, IMethodSymbol member) =>
        method.GetAttributes().FirstOrDefault(attribute => attribute.AttributeClass?.Name == "GoPromotedFromAttribute") is { ConstructorArguments: [{ Value: INamedTypeSymbol from }] } &&
        from.AllInterfaces.Prepend(from).Any(iface => SymbolEqualityComparer.Default.Equals(PackageOf(iface), PackageOf(member.ContainingType)) && iface.GetMembers(member.Name).Length > 0);

    // The type a pointer points to, and any other type itself.
    private static ITypeSymbol Pointee(ITypeSymbol type) =>
        type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } pointer ? pointer.TypeArguments[0] : type;

    // The interface, held or one it embeds, that declares member's method: the method of that name of member's package.
    private INamedTypeSymbol? InterfaceMember(INamedTypeSymbol held, IMethodSymbol member) =>
        held.GetAllBaseInterfaces(context.Compilation).Concat([held]).OfType<INamedTypeSymbol>().FirstOrDefault(iface =>
            SymbolEqualityComparer.Default.Equals(PackageOf(iface), PackageOf(member.ContainingType)) &&
            iface.GetMembers(member.Name).OfType<IMethodSymbol>().Any(method => !method.IsStatic));

    // The same of the interfaces this assembly can name.
    private INamedTypeSymbol? NameableInterfaceMember(INamedTypeSymbol held, IMethodSymbol member) =>
        held.AllInterfaces.FirstOrDefault(iface =>
            SymbolEqualityComparer.Default.Equals(PackageOf(iface), PackageOf(member.ContainingType)) &&
            iface.GetMembers(member.Name).OfType<IMethodSymbol>().Any(method => !method.IsStatic) &&
            context.Compilation.IsSymbolAccessibleWithin(iface, context.Compilation.Assembly));

    // The structs that type, one of this package's, is defined over, down to the one that has the method as a public member; null where
    // there is none, or this assembly cannot name one.
    private INamedTypeSymbol[]? DefinedOver(INamedTypeSymbol type, IMethodSymbol member)
    {
        List<INamedTypeSymbol> bases = [];

        for (int i = 0; i < 32 && (UnderlyingStruct(type) ?? ForeignUnderlyingStruct(type)) is { } underlying && context.Compilation.IsSymbolAccessibleWithin(underlying, context.Compilation.Assembly); i++)
        {
            bases.Add(type = underlying);

            if (ImplementsPublicly(type, member))
                return [.. bases];
        }

        return null;
    }

    // Whether type has a public method of member's name that implements an interface of member's own package.
    private static bool ImplementsPublicly(INamedTypeSymbol type, IMethodSymbol member) =>
        type.AllInterfaces.Where(iface => SymbolEqualityComparer.Default.Equals(PackageOf(iface), PackageOf(member.ContainingType)))
            .SelectMany(iface => iface.GetMembers(member.Name).OfType<IMethodSymbol>())
            .Any(method => type.FindImplementationForInterfaceMember(method) is IMethodSymbol { DeclaredAccessibility: Accessibility.Public } own && own.Name == member.Name);

    // The embedded fields path names, from type to the type that declares the method; null when one is not found.
    private Hop[]? Hops(ITypeSymbol type, string[] path)
    {
        Hop[] hops = new Hop[path.Length];

        for (int i = 0; i < path.Length; i++)
        {
            if (FieldOf(type, path[i], []) is not { } field)
                return null;

            bool pointer = field.Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 };
            ITypeSymbol next = pointer ? ((INamedTypeSymbol)field.Type).TypeArguments[0] : field.Type;

            hops[i] = new Hop(type, field.Name, next, pointer);
            type = next;
        }

        return hops;
    }

    // A field of type by the name the converter gives it there. A type defined over a struct (`type renamed own`) forwards
    // the struct's fields through properties: another package's are in its metadata, and this one's are generated beside
    // this generator's own output, so they are read from the struct. The forward of a field named like the defined type
    // carries the marker, and one the struct itself had to mark keeps the struct's name.
    private (string Name, ITypeSymbol Type)? FieldOf(ITypeSymbol type, string name, HashSet<ISymbol> seen)
    {
        if (!seen.Add(type))
            return null;

        foreach (ISymbol member in type.GetMembers(name))
        {
            if (member is IFieldSymbol { IsStatic: false } field)
                return (name, field.Type);

            if (member is IPropertySymbol { IsStatic: false, RefKind: not RefKind.None } property)
                return (name, property.Type);
        }

        if (type is not INamedTypeSymbol named || UnderlyingStruct(named) is not { } underlying)
            return null;

        if (FieldOf(underlying, name, seen) is { } forwarded)
            return forwarded;

        string bare = name.TrimStart(ShadowVarMarker[0]);

        if (bare == name)
            return FieldOf(underlying, $"{ShadowVarMarker}{name}", [type]);

        return FieldOf(underlying, bare, [type]) is { } own ? (name, own.Type) : null;
    }

    // The struct a type of this package is defined over, as its declaration spells it, or null.
    private INamedTypeSymbol? UnderlyingStruct(INamedTypeSymbol type)
    {
        foreach (SyntaxReference reference in type.OriginalDefinition.DeclaringSyntaxReferences)
        {
            if (reference.GetSyntax() is not StructDeclarationSyntax declaration || declaration.GetGoTypeDefinitionText() is not { Length: > 0 } definition || definition == "dyn")
                continue;

            // The definition is spelled as the declaration's own file reads it.
            SemanticModel model = context.Compilation.GetSemanticModel(declaration.SyntaxTree);
            TypeSyntax spelled = SyntaxFactory.ParseTypeName(definition);

            ITypeSymbol? Bind(TypeSyntax name) =>
                model.GetSpeculativeTypeInfo(declaration.SpanStart, name, SpeculativeBindingOption.BindAsTypeOrNamespace).Type is { TypeKind: not TypeKind.Error } bound ? bound : null;

            if ((Bind(spelled) as INamedTypeSymbol ?? context.FindUnderlyingStructSymbol(definition)) is not { TypeKind: TypeKind.Struct } underlying)
                return null;

            if (!underlying.IsGenericType)
                return underlying;

            // `type pair[T any] cell[T]`: each argument the definition names is one of the type's own parameters, or a type
            // to look up.
            if (spelled.DescendantNodesAndSelf().OfType<GenericNameSyntax>().LastOrDefault(name => name.TypeArgumentList.Arguments.Count == underlying.Arity) is not { } generic)
                return null;

            ITypeSymbol[] arguments = new ITypeSymbol[underlying.Arity];

            for (int i = 0; i < arguments.Length; i++)
            {
                TypeSyntax argument = generic.TypeArgumentList.Arguments[i];
                int parameter = type.TypeParameters.Select(typeParameter => typeParameter.Name).ToList().IndexOf(argument.ToString());

                if (parameter >= 0)
                    arguments[i] = type.TypeArguments[parameter];
                else if (Bind(argument) is { } bound)
                    arguments[i] = bound;
                else
                    return null;
            }

            return underlying.OriginalDefinition.Construct(arguments);
        }

        return null;
    }

    // The value of the record's method as an expression, from value, an implementing value or its box: each embedded
    // field's own storage on the way, and the box of the last one for a method that takes one.
    private static string Receiver(Hop[] hops, Record record, string value, bool isBox)
    {
        if (hops.Length == 0 && isBox && !record.TakesBox)
            return $"global::go.GoReflect.ValueMethodRecv({value}, \"{record.Method}\").Value";

        foreach (Hop hop in hops)
        {
            // An embedded pointer is the box from here on. An embedded value stays one with its enclosing box, which a
            // pointer receiver needs and a value receiver does not.
            if (hop.Pointer || !record.TakesBox || !isBox)
            {
                value = $"{value}{(isBox ? ".Value" : "")}.{EscapeCsKeyword(hop.Field)}";
                isBox = hop.Pointer;
            }
            else
            {
                value = $"{value}.of({GlobalQualify(hop.Owner.ToDisplayString())}.{AddressPrefix}{hop.Field})";
            }
        }

        if (record.TakesBox && !isBox)
            return $"global::go.builtin.{AddressPrefix}({value})";

        return isBox && !record.TakesBox ? $"{value}.Value" : value;
    }

    // Declares the accessor of the method that implements member and is declared by declarer, and returns its name. A
    // generic type's methods are generic methods of a class that is not, and the accessor is declared as they are.
    private string Accessor(INamedTypeSymbol declarer, IMethodSymbol member, Record record, string packageNamespace, string packageClass)
    {
        INamedTypeSymbol definition = declarer.OriginalDefinition;
        IReadOnlyList<INamedTypeSymbol> holders = GoMethodHosts.MethodHolders(definition);
        INamedTypeSymbol host = (record.Forwarded ? GoMethodHosts.PromotedHost(definition) : null) ?? holders.FirstOrDefault() ?? definition.ContainingType;
        string name = EscapeCsKeyword(member.Name);
        string typeName = GlobalQualify(definition.ToDisplayString());
        string typeParameters = definition.TypeParameters.Length == 0 ? "" : $"<{string.Join(", ", definition.TypeParameters.Select(parameter => parameter.Name))}>";
        string receiverType = record.TakesBox ? $"{PointerPrefix}<{typeName}>" : typeName;
        (string type, string name)[] parameters = [.. member.Parameters.ToParameterInfos(withRefKind: true).Select(parameter => (parameter.type, parameter.name))];

        string returnType = GlobalQualify(member.ReturnType.ToDisplayString());

        // A generic type's method is found by the signature it declares, over the type's own parameters. The call infers them from the
        // receiver.
        if (record.Signature is { } signatureTypes && signatureTypes.Length == parameters.Length + 1)
        {
            returnType = GlobalQualify(signatureTypes[0]);
            parameters = [.. parameters.Select((parameter, index) => (GlobalQualify(signatureTypes[index + 1]), parameter.name))];
        }

        string declared = string.Concat(parameters.Select(parameter => $", {parameter.type} {parameter.name}"));
        string passed = string.Concat(member.Parameters.Select(parameter => $", {CallRefKind(parameter.RefKind)}{EscapeCsKeyword(parameter.Name)}"));
        string constraints = ImplementGenerator.GetGenericConstraintClause(definition.TypeParameters);
        string assembly = host.ContainingAssembly.Identity.Name;

        string declaration =
            $"        [global::System.Runtime.CompilerServices.UnsafeAccessor(global::System.Runtime.CompilerServices.UnsafeAccessorKind.StaticMethod, Name = \"{member.Name}\")]\r\n" +
            $"        private static extern {returnType} {member.Name}{TempVarMarker}{typeParameters}([global::System.Runtime.CompilerServices.UnsafeAccessorType(\"{MetadataName(host)}, {assembly}\")] object? {TempVarMarker}host, {receiverType} {TempVarMarker}recv{declared}){constraints};\r\n\r\n" +
            $"        [{ForwarderAttributes}]\r\n" +
            $"        internal static {returnType} {name}{typeParameters}({receiverType} {TempVarMarker}recv{declared}){constraints}\r\n        {{\r\n" +
            $"            try {{ {(member.ReturnsVoid ? "" : "return ")}{member.Name}{TempVarMarker}{typeParameters}(null, {TempVarMarker}recv{passed}); }}\r\n" +
            $"            catch (global::System.Exception {TempVarMarker}cause) when ({TempVarMarker}cause is global::System.MissingMethodException or global::System.TypeLoadException) {{ throw missing{TempVarMarker}(\"{typeName.Replace("global::go.", "").Replace(PackageSuffix, "")}.{member.Name}\", \"{assembly}\", {TempVarMarker}cause); }}\r\n" +
            "        }";

        if (!m_accessors.TryGetValue((packageNamespace, packageClass), out SortedDictionary<string, string>? accessors))
            m_accessors[(packageNamespace, packageClass)] = accessors = new SortedDictionary<string, string>(StringComparer.Ordinal);

        string signature = $"{name}({receiverType}{string.Concat(parameters.Select(parameter => $", {parameter.type}"))})";

        if (!accessors.ContainsKey(signature))
            accessors[signature] = declaration;

        return $"{AccessorClass}.{name}";
    }

    /// <summary>
    /// Writes the accessors that the calls handed out so far name, in one class nested in each package class.
    /// </summary>
    public void Emit()
    {
        foreach (KeyValuePair<(string Namespace, string PackageClass), SortedDictionary<string, string>> package in m_accessors)
        {
            StringBuilder source = new();

            source.Append("// <auto-generated/>\r\n#nullable enable\r\n\r\n");
            source.Append($"namespace {package.Key.Namespace};\r\n\r\n");
            source.Append($"public static partial class {package.Key.PackageClass}\r\n{{\r\n");
            source.Append("    // The unexported methods of other packages that types meet interfaces with in this one. Go lets the package that\r\n");
            source.Append("    // declares an interface call them; each is internal to its own assembly here.\r\n");
            source.Append($"    [{GeneratedCodeAttribute}, {HiddenAttribute}]\r\n    private static class {AccessorClass}\r\n    {{\r\n");
            source.Append(string.Join("\r\n\r\n", package.Value.Values));
            source.Append($"\r\n\r\n        private static global::System.MissingMethodException missing{TempVarMarker}(string method, string assembly, global::System.Exception cause) =>\r\n");
            source.Append("            new($\"go2cs: Go's method {method}, which is unexported and which a type of this package meets an interface with, could not be called in assembly '{assembly}': {cause.Message} The two packages must come from matching conversions.\", cause);");
            source.Append("\r\n    }\r\n}\r\n");

            context.AddGeneratedSource(GetValidFileName($"{package.Key.Namespace}.{package.Key.PackageClass}.promoted.g.cs"), source.ToString());
        }
    }

    // The converted name a runtime type lookup reads. Go's packages nest no class a method sits in.
    private static string MetadataName(INamedTypeSymbol type) =>
        type.ContainingNamespace is { IsGlobalNamespace: false } ns
            ? $"{ns.ToDisplayString(new SymbolDisplayFormat(typeQualificationStyle: SymbolDisplayTypeQualificationStyle.NameAndContainingTypesAndNamespaces))}.{type.MetadataName}"
            : type.MetadataName;

    private static string CallRefKind(RefKind refKind) => refKind switch
    {
        RefKind.Ref => "ref ",
        RefKind.Out => "out ",
        RefKind.In or RefKind.RefReadOnlyParameter => "in ",
        _ => ""
    };

    private static INamedTypeSymbol? PackageOf(INamedTypeSymbol type)
    {
        INamedTypeSymbol? package = type.ContainingType;

        while (package?.ContainingType is not null)
            package = package.ContainingType;

        return package;
    }
}
