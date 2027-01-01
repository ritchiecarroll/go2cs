// FieldAccessGenerator.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text;
using go2cs.Templates.StructType;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs;

/// <summary>
/// Emits a field property on <c>ж&lt;T&gt;</c> for every field of each struct type the
/// <c>[GoFieldAccess(...)]</c> records of a compilation list, so a field reached through a pointer reads as Go spells
/// it: <c>p.f</c>, and <c>buf.SubstituteNameOffset = x</c> through a pointer reinterpreted from <c>unsafe.Pointer</c>.
/// </summary>
/// <remarks>
/// <para>
/// Each property is a C# 14 ref-returning extension property with golib's <c>ж&lt;T&gt;.field</c> semantics: the
/// field at its Go offset when the pointer is a <c>NativeBox&lt;T&gt;</c> over native memory, and the struct's own slot
/// otherwise, with no box in between. Its body is specialized (<see cref="Specialized"/>): the managed arm reaches the
/// field directly, <c>ref ʗp.Value.f</c>, with no accessor delegate, which a field access through any pointer (parity
/// seat #31) cannot afford on every read. Being a <c>ref</c>, it serves a read, a write, a compound assignment, a
/// nested field (<c>p.In.X = 7</c>) and a <c>ref</c> argument alike. A field that shadows a promoted method gets none
/// (<see cref="ShadowsPromotedMethod"/>).
/// </para>
/// <para>
/// The converter writes the package's records in its package_info.cs, one assembly-level attribute per struct type
/// (an earlier converter put them on the package class of each FILE, which is still read; see
/// <see cref="RecordedTypes"/>), and the properties go into the USING package's own compilation, in an <c>internal</c> class: an extension block may extend a foreign type, an exported field's
/// <c>Ꮡ</c> accessor is public, and no other assembly sees the class, so two packages extending one type never meet.
/// The exception is a test assembly that references its package's assembly: it sees the package's class through
/// <c>InternalsVisibleTo</c>, so a property that class already declares is not declared again (see
/// <see cref="VisibleProperties"/>).
/// A field is skipped when its name is in <see cref="CollisionNames"/> (a member of <c>ж&lt;T&gt;</c> would bind
/// first, silently), when it is blank, or when it is not accessible here; a field of a FOREIGN type is skipped too
/// when the type carries no <c>Ꮡ</c> accessor for it. A generic struct, named by its open definition, gets a
/// generic extension block with its own type parameters and constraints.
/// </para>
/// <para>
/// An embedded struct gets a property too, its <c>ref</c> accessor's, so a field promoted through value embeds reads
/// as Go spells the path, <c>p.E.f</c>: in source, the embed is the converter's <c>partial ref E E</c> declaration; in
/// metadata, any <c>ref</c> property the type pairs with a <c>Ꮡ</c> accessor (a promoted field's too).
/// </para>
/// <para>
/// A HEADER-SHAPED struct is one exception to <c>ref</c>: an <c>unsafe.Pointer</c> or <c>uintptr</c> field and then one or two
/// <c>int</c> or <c>uint</c> fields, Go's slice and string headers (<see cref="IsHeaderShaped"/>). Its fields get GET/SET properties,
/// and the setter calls <c>ж&lt;T&gt;.OnHeaderStore()</c> after the store. golib's header boxes view a slice or string
/// variable as such a header and must commit each store to the variable, which a <c>ref</c> cannot be intercepted to
/// do: the header's last store is followed by no access of the box at all. A read, a store and a compound assignment
/// bind the property as before; a <c>ref</c> to such a field does not compile, by design, since its stores would bypass
/// the commit.
/// </para>
/// <para>
/// A C STRUCT is the other (<see cref="IsCgoStruct"/>, docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.9): a struct
/// carrying golib's <c>GoCgoStructAttribute</c>, which the converter stamps on a struct cmd/cgo declared for a C struct
/// with a pointer field. The contract is the marker, however it was stamped. Its <c>ж&lt;U&gt;</c> fields get GET/SET
/// properties through <c>ж&lt;T&gt;.cgoPointerField</c>, and its <c>unsafe.Pointer</c> fields through the word doors over
/// <c>ж&lt;T&gt;.cgoWordField</c>: in C memory such a field is a word at its Go offset, where the CLR slot a <c>ref</c>
/// names holds a managed reference. Its other fields keep <c>ref</c>, every field keeps its address property, and a
/// <c>ref</c> to a marked pointer field does not compile, by design.
/// </para>
/// <para>
/// A recorded struct shaped as a SLICE header (<see cref="IsSliceHeaderShaped"/>) is also registered with golib's
/// <c>SliceHeaderViewRegistrations</c>, from a module initializer deferred to the first miss: golib reads a slice through
/// a pointer to such a struct, reached from a field's address or an interface's data word, only for a registered type,
/// so that its view is compiled under Native AOT for those types alone (2026-12-13). One shaped as an INTERFACE header
/// (<see cref="IsInterfaceHeaderShaped"/>) is registered there too, for an interface variable reached the same way (2026-12-22).
/// </para>
/// </remarks>
[Generator]
public class FieldAccessGenerator : ISourceGenerator
{
    private const string AttributeName = "go.GoFieldAccessAttribute";

    private const string ReceiverName = "ʗp";

    private const string ClassName = "go.GoFieldAccess";

    /// <summary>
    /// The names a generated property must never take, read from the converter's <c>fieldAccessCollisions.txt</c>
    /// (embedded): the one list the converter, this generator and the GenTests guard all read.
    /// </summary>
    public static IReadOnlyCollection<string> CollisionNames => s_collisionNames;

    private static readonly HashSet<string> s_collisionNames = LoadCollisionNames();

    /// <summary>
    /// Fully qualified, keeping a nullable reference type's <c>?</c>. The generated file opens <c>#nullable enable</c>,
    /// so a property typed <c>ref global::System.Type</c> over a <c>Type?</c> field is CS8619 at the property (91 in a
    /// Release build of reflect's closure). A type compiled without annotations prints as before.
    /// </summary>
    private static readonly SymbolDisplayFormat s_typeFormat =
        SymbolDisplayFormat.FullyQualifiedFormat.AddMiscellaneousOptions(SymbolDisplayMiscellaneousOptions.IncludeNullableReferenceTypeModifier);

    public void Initialize(GeneratorInitializationContext context)
    {
        context.RegisterForSyntaxNotifications(() => new FieldAccessRecordFinder());
    }

    public void Execute(GeneratorExecutionContext context)
    {
        if (context.SyntaxReceiver is not FieldAccessRecordFinder finder || finder.Candidates.Count == 0 && !finder.AssemblyRecords)
            return;

        List<INamedTypeSymbol> types = RecordedTypes(context.Compilation, finder.Candidates);
        List<(INamedTypeSymbol Wrapper, INamedTypeSymbol Pointee)> wrappers = RecordedPointerWrappers(context.Compilation, finder.Candidates);

        if (types.Count > 0 || wrappers.Count > 0)
            context.AddGeneratedSource("GoFieldAccess.g.cs", Source(context.Compilation, types, wrappers));
    }

    // The struct types the records list, each once, generic ones by their open definition. The converter writes the
    // records on the compilation's assembly, in package_info.cs (parity seat #31). An earlier converter wrote them on
    // the package class of each file, which is partial across the package's files, so its symbol carries every file's
    // records; the committed corpus carries that form until its next regeneration, so both are read.
    internal static List<INamedTypeSymbol> RecordedTypes(Compilation compilation, IEnumerable<ClassDeclarationSyntax> candidates)
    {
        List<INamedTypeSymbol> types = [];
        HashSet<INamedTypeSymbol> seen = new(SymbolEqualityComparer.Default);

        foreach (INamedTypeSymbol type in RecordArguments(compilation, candidates))
        {
            // A defined pointer type is a struct too, and it is recorded as the wrapper of its pointee below, never as a
            // struct of its own: it has no fields, and its `p.f` is the pointee's.
            if (type is { TypeKind: TypeKind.Struct } && PointerWrapperTarget(compilation, type.OriginalDefinition) is null &&
                seen.Add(type.OriginalDefinition))
            {
                types.Add(type.OriginalDefinition);
            }
        }

        return types;
    }

    /// <summary>
    /// The NAMED POINTER types the records list (TS row C18), each with the struct it points to: go2cs-gen's wrapper
    /// struct over the box, <c>type PP *point</c>, whose field selection <c>p.f</c> the converter writes as Go spells it
    /// and records the wrapper for.
    /// </summary>
    internal static List<(INamedTypeSymbol Wrapper, INamedTypeSymbol Pointee)> RecordedPointerWrappers(Compilation compilation, IEnumerable<ClassDeclarationSyntax> candidates)
    {
        List<(INamedTypeSymbol, INamedTypeSymbol)> wrappers = [];
        HashSet<INamedTypeSymbol> seen = new(SymbolEqualityComparer.Default);

        foreach (INamedTypeSymbol type in RecordArguments(compilation, candidates))
        {
            if (type is { TypeKind: TypeKind.Struct } && seen.Add(type.OriginalDefinition) &&
                PointerWrapperTarget(compilation, type.OriginalDefinition) is { } pointee)
            {
                wrappers.Add((type.OriginalDefinition, pointee));
            }
        }

        return wrappers;
    }

    /// <summary>
    /// The struct a named pointer wrapper points to, or null for any other type. A wrapper read from metadata
    /// implements <c>IPointer&lt;T&gt;</c>; one of this compilation is the converter's declaration, whose definition
    /// (<c>ж&lt;point&gt;</c>) is bound where it is declared, since generators never see the members another generator
    /// gives it in the same run.
    /// </summary>
    private static INamedTypeSymbol? PointerWrapperTarget(Compilation compilation, INamedTypeSymbol wrapper)
    {
        if (!wrapper.Locations.Any(location => location.IsInSource))
        {
            return wrapper.AllInterfaces.FirstOrDefault(face => face is { Name: "IPointer", TypeArguments.Length: 1 })?.TypeArguments[0] is
                INamedTypeSymbol { TypeKind: TypeKind.Struct } target ? target : null;
        }

        foreach (BaseTypeDeclarationSyntax declaration in wrapper.DeclaringSyntaxReferences.Select(reference => reference.GetSyntax()).OfType<BaseTypeDeclarationSyntax>())
        {
            if (declaration.GetGoTypeDefinitionText() is not { } definition || !definition.StartsWith($"{PointerPrefix}<", StringComparison.Ordinal))
                continue;

            TypeSyntax pointer = Microsoft.CodeAnalysis.CSharp.SyntaxFactory.ParseTypeName(definition);

            return compilation.GetSemanticModel(declaration.SyntaxTree)
                    .GetSpeculativeTypeInfo(declaration.Span.End - 1, pointer, SpeculativeBindingOption.BindAsTypeOrNamespace).Type is
                INamedTypeSymbol { Name: PointerPrefix, TypeArguments: [INamedTypeSymbol { TypeKind: TypeKind.Struct } target] } ? target : null;
        }

        return null;
    }

    // The types every record names, in record order, duplicates included.
    private static IEnumerable<INamedTypeSymbol> RecordArguments(Compilation compilation, IEnumerable<ClassDeclarationSyntax> candidates)
    {
        HashSet<INamedTypeSymbol> classes = new(SymbolEqualityComparer.Default);
        List<AttributeData> records = [.. compilation.Assembly.GetAttributes()];

        foreach (ClassDeclarationSyntax candidate in candidates)
        {
            if (compilation.GetSemanticModel(candidate.SyntaxTree).GetDeclaredSymbol(candidate) is INamedTypeSymbol packageClass && classes.Add(packageClass))
                records.AddRange(packageClass.GetAttributes());
        }

        foreach (AttributeData attribute in records)
        {
            if (attribute.AttributeClass?.ToDisplayString() != AttributeName)
                continue;

            foreach (TypedConstant argument in attribute.ConstructorArguments)
            {
                IEnumerable<TypedConstant> items = argument.Kind == TypedConstantKind.Array ? argument.Values : [argument];

                foreach (TypedConstant item in items)
                {
                    if (item.Value is INamedTypeSymbol type)
                        yield return type;
                }
            }
        }
    }

    internal static string Source(Compilation compilation, IEnumerable<INamedTypeSymbol> types) =>
        Source(compilation, types, []);

    internal static string Source(Compilation compilation, IEnumerable<INamedTypeSymbol> types, IEnumerable<(INamedTypeSymbol Wrapper, INamedTypeSymbol Pointee)> wrappers)
    {
        StringBuilder source = new();
        source.Append("// <auto-generated/>\r\n#nullable enable\r\n\r\n");
        source.Append("namespace go;\r\n\r\n");
        source.Append("internal static class GoFieldAccess\r\n{");

        bool first = true;
        List<INamedTypeSymbol> visibleClasses = VisibleClasses(compilation);

        foreach (INamedTypeSymbol type in types)
        {
            List<string> properties = Properties(compilation, type, VisibleProperties(visibleClasses, type));

            if (properties.Count == 0)
                continue;

            string typeName = type.ToDisplayString(s_typeFormat);

            source.Append(first ? "\r\n" : "\r\n\r\n");
            source.Append($"    extension{TypeParameterList(type)}(global::go.{PointerPrefix}<{typeName}> {ReceiverName}){Constraints(type)}\r\n    {{");

            foreach (string property in properties)
                source.Append("\r\n        ").Append(property);

            source.Append("\r\n    }");
            first = false;
        }

        // A named pointer wrapper gets the properties its pointee's box gets, each the box's own body over the box the
        // wrapper holds, so `p.f` through `type PP *point` reaches what `p.f` through `*point` reaches (TS row C18).
        // The wrapper's static NilInstance is the one member of its own a property name could meet (the box's are on
        // the collision list).
        foreach ((INamedTypeSymbol wrapper, INamedTypeSymbol pointee) in wrappers)
        {
            HashSet<string> declared = VisibleProperties(visibleClasses, wrapper);
            declared.Add("NilInstance");

            string pointeeName = pointee.ToDisplayString(s_typeFormat);
            List<string> properties = Properties(compilation, pointee, declared, $"((global::go.{PointerPrefix}<{pointeeName}>){ReceiverName})");

            if (properties.Count == 0)
                continue;

            source.Append(first ? "\r\n" : "\r\n\r\n");
            source.Append($"    extension{TypeParameterList(wrapper)}({wrapper.ToDisplayString(s_typeFormat)} {ReceiverName}){Constraints(wrapper)}\r\n    {{");

            foreach (string property in properties)
                source.Append("\r\n        ").Append(property);

            source.Append("\r\n    }");
            first = false;
        }

        source.Append(SliceHeaderRegistration(compilation, types));
        source.Append("\r\n}\r\n");

        return source.ToString();
    }

    // The recorded types shaped as a Go slice or interface header (IsSliceHeaderShaped, IsInterfaceHeaderShaped), registered with golib's
    // SliceHeaderViewRegistrations from a module initializer deferred to the first miss: the number conversion reads a
    // slice through a pointer to such a struct, and golib compiles that view only for the types a compilation registers
    // (under Native AOT it was compiled for every pointee type, 2026-12-13). Empty where there is none, or where golib
    // carries no such registry.
    private static string SliceHeaderRegistration(Compilation compilation, IEnumerable<INamedTypeSymbol> types)
    {
        if (compilation.AssemblyName == "golib" || compilation.GetTypeByMetadataName(SliceHeaderRegistrations) is null)
            return "";

        List<string> names = types
            .Where(type => !type.IsGenericType && (IsSliceHeaderShaped(type) || IsInterfaceHeaderShaped(type)) && compilation.IsSymbolAccessibleWithin(type, compilation.Assembly))
            .Select(type => type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat))
            .Distinct()
            .OrderBy(name => name, StringComparer.Ordinal)
            .ToList();

        if (names.Count == 0)
            return "";

        StringBuilder source = new();
        source.Append("\r\n\r\n");
        source.Append(DeferredRegistration.Initializer("SliceHeaderViews", "SliceHeaderViews"));
        source.Append("    private static void ᴛRegisterSliceHeaderViews()\r\n    {\r\n");

        foreach (string name in names)
            source.Append($"        global::{SliceHeaderRegistrations}.Register<{name}>();\r\n");

        source.Append("    }");

        return source.ToString();
    }

    private const string SliceHeaderRegistrations = "go.golib.SliceHeaderViewRegistrations";

    /// <summary>
    /// Whether <paramref name="type"/> is shaped as a Go slice header, as golib's SliceHeaderBox requires: exactly three
    /// instance fields, in declaration order a pointer word (an <c>unsafe.Pointer</c>, the one class implementing golib's
    /// <c>IUnsafePointer</c>, a <c>uintptr</c>, reflect.SliceHeader's <c>Data</c>, or a pointer to an element) and then two
    /// <c>int</c> fields. A node of a list, whose first field points to the struct itself, is none.
    /// </summary>
    internal static bool IsSliceHeaderShaped(INamedTypeSymbol type)
    {
        IFieldSymbol[] fields = InstanceFields(type).ToArray();

        if (fields.Length != 3)
            return false;

        return (IsPointerWord(fields[0].Type) || IsNumberWord(fields[0].Type) || IsPointer(fields[0].Type) && !SymbolEqualityComparer.Default.Equals(((INamedTypeSymbol)fields[0].Type).TypeArguments[0], type)) &&
               fields.Skip(1).All(field => field.Type.SpecialType is SpecialType.System_IntPtr);
    }

    /// <summary>
    /// Whether <paramref name="type"/> is shaped as a Go interface header, as golib's InterfaceHeaderBox requires: an
    /// <c>unsafe.Pointer</c> or <c>uintptr</c> Type word, or a pointer to an itab or to a type (golib leaves an <c>*abi.Type</c>
    /// out), then an <c>unsafe.Pointer</c> Data word. A blank field is left to golib, which knows whether its array is empty.
    /// </summary>
    internal static bool IsInterfaceHeaderShaped(INamedTypeSymbol type)
    {
        IFieldSymbol[] fields = InstanceFields(type).Where(field => field.Name.Trim('_').Length > 0).ToArray();

        return fields.Length == 2 && IsPointerWord(fields[1].Type) && (IsPointerWord(fields[0].Type) || IsNumberWord(fields[0].Type) || IsTypePointer(fields[0].Type));
    }

    private static bool IsTypePointer(ITypeSymbol type) =>
        IsPointer(type) && ((INamedTypeSymbol)type).TypeArguments[0].ToDisplayString() != "go.@internal.abi_package.Type";

    // A ж<S>.
    private static bool IsPointer(ITypeSymbol type) =>
        type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 };

    private static IEnumerable<IFieldSymbol> InstanceFields(INamedTypeSymbol type) =>
        type.GetMembers().OfType<IFieldSymbol>().Where(field => !field.IsStatic && !field.IsConst && !field.IsImplicitlyDeclared);

    // The unsafe.Pointer class, the one class implementing golib's IUnsafePointer.
    private static bool IsPointerWord(ITypeSymbol type) =>
        type is INamedTypeSymbol { TypeKind: TypeKind.Class } word && word.AllInterfaces.Any(face => face.ToDisplayString() == "go.IUnsafePointer");

    // golib's uintptr, the Data of reflect.SliceHeader and reflect.StringHeader, and the Type word of xsync's iface.
    private static bool IsNumberWord(ITypeSymbol type) =>
        type is INamedTypeSymbol { Name: "uintptr", TypeKind: TypeKind.Struct } word && word.ContainingNamespace.ToDisplayString() == "go";

    // The GoFieldAccess classes of REFERENCED assemblies this compilation can see. Only a grant reaches one, since the
    // class is internal: a test assembly that references its package's assembly, which grants InternalsVisibleTo.
    private static List<INamedTypeSymbol> VisibleClasses(Compilation compilation) =>
        compilation.GetTypesByMetadataName(ClassName)
            .Where(type => !SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, compilation.Assembly) &&
                           compilation.IsSymbolAccessibleWithin(type, compilation.Assembly))
            .ToList();

    /// <summary>
    /// The names of the properties a visible referenced class already declares on <c>ж&lt;T&gt;</c> for this type.
    /// </summary>
    /// <remarks>
    /// Declaring one again would make the two ambiguous, which C# reports as no member at all (CS9286): the runtime
    /// test assembly's <c>s.Δarray</c> on a <c>ж&lt;Δsliceᴛ&gt;</c> that the runtime's own <c>alg.cs</c> records too.
    /// A referenced block is read through the static implementation method each of its properties leaves on the
    /// class, <c>get_&lt;name&gt;(ж&lt;T&gt; ʗp)</c>; a generic block's is generic over the same open type.
    /// </remarks>
    private static HashSet<string> VisibleProperties(List<INamedTypeSymbol> visibleClasses, INamedTypeSymbol type)
    {
        HashSet<string> names = new(StringComparer.Ordinal);

        foreach (INamedTypeSymbol visibleClass in visibleClasses)
        {
            foreach (IMethodSymbol method in visibleClass.GetMembers().OfType<IMethodSymbol>())
            {
                if (method.IsStatic && method.Name.StartsWith("get_", StringComparison.Ordinal) && method.Parameters.Length == 1 &&
                    (method.Parameters[0].Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 } receiver &&
                     receiver.TypeArguments[0] is INamedTypeSymbol target &&
                     SymbolEqualityComparer.Default.Equals(target.OriginalDefinition, type) ||
                     method.Parameters[0].Type is INamedTypeSymbol { TypeKind: TypeKind.Struct } wrapper &&
                     SymbolEqualityComparer.Default.Equals(wrapper.OriginalDefinition, type)))
                {
                    names.Add(method.Name.Substring("get_".Length));
                }
            }
        }

        return names;
    }

    /// <summary>
    /// The struct whose fields a defined type of this compilation has, following a chain of defined types (`type e d`,
    /// `type d s`) down to it, or null when <paramref name="type"/> is not defined over a struct. The definition is the
    /// declaration's own text, bound where it is declared, so a generic one's arguments are its own parameters.
    /// </summary>
    private static INamedTypeSymbol? DefinedStructTarget(Compilation compilation, INamedTypeSymbol type)
    {
        HashSet<INamedTypeSymbol> seen = new(SymbolEqualityComparer.Default);
        INamedTypeSymbol current = type;

        while (seen.Add(current.OriginalDefinition))
        {
            (StructDeclarationSyntax declaration, string definition)? defined = current.DeclaringSyntaxReferences
                .Select(reference => reference.GetSyntax())
                .OfType<StructDeclarationSyntax>()
                .Select(declaration => StructTypeTemplate.InheritedStructDefinition(declaration) is { } text ? (declaration, text) : ((StructDeclarationSyntax, string)?)null)
                .FirstOrDefault(found => found is not null);

            if (defined is not { } found)
                return SymbolEqualityComparer.Default.Equals(current, type) ? null : current;

            TypeSyntax syntax = Microsoft.CodeAnalysis.CSharp.SyntaxFactory.ParseTypeName(found.definition);

            if (compilation.GetSemanticModel(found.declaration.SyntaxTree)
                    .GetSpeculativeTypeInfo(found.declaration.Span.End - 1, syntax, SpeculativeBindingOption.BindAsTypeOrNamespace).Type is not
                INamedTypeSymbol { TypeKind: TypeKind.Struct } next)
            {
                return null;
            }

            current = next;
        }

        return null;
    }

    /// <summary>
    /// The struct that declares the fields of <paramref name="type"/>: itself, or the one at the end of its definitions, be
    /// they of this compilation (DefinedStructTarget), of another assembly (StructTypeTemplate.DefinedOver), or first the one
    /// and then the other.
    /// </summary>
    internal static INamedTypeSymbol FieldHolder(Compilation compilation, INamedTypeSymbol type)
    {
        INamedTypeSymbol holder = DefinedStructTarget(compilation, type) ?? type;

        while (StructTypeTemplate.DefinedOver(holder) is { } over)
            holder = over;

        return holder;
    }

    // receiver is the box expression the bodies read: the extension receiver itself, or a named pointer wrapper's box.
    private static List<string> Properties(Compilation compilation, INamedTypeSymbol type, HashSet<string> declared, string receiver = ReceiverName)
    {
        List<string> properties = [];
        HashSet<string> served = new(StringComparer.Ordinal);
        string typeName = type.ToDisplayString(s_typeFormat);
        bool foreign = !type.Locations.Any(location => location.IsInSource);

        // A defined type of this compilation over a struct (`type d s`, declared `partial struct d /*s*/;`) declares no
        // fields: TypeGenerator gives it, in this same run, a ref forwarder and a static Ꮡ accessor for each field of the
        // struct beneath, which no generator sees. Its fields are read from that struct instead (DefinedStructTarget), and
        // each property is written on the defined type's own box, binding those forwarders.
        INamedTypeSymbol fieldOwner = !foreign && DefinedStructTarget(compilation, type) is { } target ? target : type;
        bool defined = !SymbolEqualityComparer.Default.Equals(fieldOwner, type);
        bool ownerForeign = !fieldOwner.Locations.Any(location => location.IsInSource);
        bool header = IsHeaderShaped(fieldOwner);
        bool cgo = IsCgoStruct(fieldOwner);

        foreach (IFieldSymbol field in fieldOwner.GetMembers().OfType<IFieldSymbol>())
        {
            // A defined type forwards an embedded field as a ref property with no Ꮡ accessor (InheritedTypeTemplate), and a
            // readonly one not at all, so neither has the accessor a property's native arm names.
            if (field.IsStatic || field.IsConst || field.IsImplicitlyDeclared || defined && (field.IsReadOnly || MemberMarkers.IsGoEmbedded(field)))
                continue;

            string name = field.Name;

            // A layout twin is the Go field it stores (TwinFields): its generic struct type, under its C# name (the
            // property beside the storage). Its storage is internal; an exported Go field is reached from anywhere
            // through its value property and Ꮡ accessor.
            bool twin = TwinFields.TryGet(field, out ITypeSymbol? twinType, out string twinName, out string twinMember);

            if (twin)
                name = twinMember;

            bool reachable = compilation.IsSymbolAccessibleWithin(field, compilation.Assembly) || twin && char.IsUpper(twinName[0]);

            if (IsBlank(name, field) || s_collisionNames.Contains(name) || !reachable || ShadowsPromotedMethod(fieldOwner, name))
                continue;

            string accessor = $"{AddressPrefix}{name}";
            ITypeSymbol memberType = twin ? twinType! : field.Type;

            // A foreign type's accessors are visible in its metadata; a type of this package gets its accessors
            // from the TypeGenerator in this same run, for every field its target declaration declares. A foreign field
            // whose type does not resolve is typed from an assembly this compilation does not reference, and no spelling
            // of it compiles here (see TypeName). A twin's Ꮡ accessor is generated from its Go name.
            if (ownerForeign ? ContainsErrorType(memberType) || !fieldOwner.GetMembers(accessor).OfType<IMethodSymbol>().Any(method => method.IsStatic && method.ReturnsByRef)
                             : !twin && !HasGeneratedAccessor(compilation, fieldOwner, field))
            {
                continue;
            }

            served.Add(name);

            string fieldType = TypeName(memberType, type);
            string slot = $"{receiver}.field({typeName}.{accessor})";

            // A twin's value property cannot be taken by reference: its pointer accessor reads through the Ꮡ accessor.
            if (twin)
            {
                if (!declared.Contains(name))
                    properties.Add($"public ref {fieldType} {PropertyName(name)} {{ [{GetterAttributes}] get => ref {slot}; }}");

                AddAddress(properties, receiver, type, typeName, fieldType, accessor, foreign || defined, declared);

                continue;
            }

            // A readonly field (a zero-size layout field) has no writable slot of its own: its accessor answers the
            // shared one, which only the accessor reaches.
            if (!declared.Contains(name))
            {
                // A marked struct that is also header-shaped (an unsafe.Pointer field, then nint fields) would take the cgo
                // property on its pointer field and the header GET/SET on the others. cmd/cgo declares no nint field, so the
                // pair is not reached today.
                string? cgoProperty = cgo && !field.IsReadOnly ? CgoPointerProperty(field, fieldType, name, receiver, $"{typeName}.{accessor}") : null;

                properties.Add(cgoProperty ?? (header
                    ? $"public {fieldType} {PropertyName(name)} {{ [{GetterAttributes}] get => {slot}; [{GetterAttributes}] set {{ {slot} = value; {receiver}.OnHeaderStore(); }} }}"
                    : $"public ref {fieldType} {PropertyName(name)} {{ [{GetterAttributes}] get => ref {(field.IsReadOnly ? slot : Specialized(receiver, typeName, accessor, name))}; }}"));
            }

            // A defined type carries no field-token holder, so its address property names the forwarded accessor.
            AddAddress(properties, receiver, type, typeName, fieldType, accessor, foreign || defined, declared);
        }

        // Embedded structs, by their ref accessors (see the remarks).
        foreach (IPropertySymbol property in type.GetMembers().OfType<IPropertySymbol>())
        {
            if (property.IsStatic || !property.ReturnsByRef || property.IsIndexer || property.IsImplicitlyDeclared || TwinFields.IsTwinProperty(property))
                continue;

            string name = property.Name;

            if (s_collisionNames.Contains(name) || !compilation.IsSymbolAccessibleWithin(property, compilation.Assembly) ||
                ShadowsPromotedMethod(type, name))
            {
                continue;
            }

            string accessor = $"{AddressPrefix}{name}";

            // The struct's promoted member for a field named like the struct itself is `ΔName` (CS0542 forbids the bare
            // one), while its accessor keeps the field's own spelling: x/net's ipv4/ipv6 `PacketConn` declares
            // `ΔPacketConn` beside `ᏑPacketConn`, and the box's `p.ΔPacketConn` found no `ᏑΔPacketConn` to serve it.
            if (name == ShadowVarMarker + type.Name && !type.GetMembers(accessor).Any())
                accessor = $"{AddressPrefix}{type.Name}";

            if (foreign ? ContainsErrorType(property.Type) || !type.GetMembers(accessor).OfType<IMethodSymbol>().Any(method => method.IsStatic && method.ReturnsByRef)
                        : !HasGeneratedAccessor(compilation, type, property))
            {
                continue;
            }

            served.Add(name);

            string propertyType = TypeName(property.Type, type);

            if (!declared.Contains(name))
                properties.Add($"public ref {propertyType} {PropertyName(name)} {{ [{GetterAttributes}] get => ref {Specialized(receiver, typeName, accessor, name)}; }}");

            AddAddress(properties, receiver, type, typeName, propertyType, accessor, foreign, declared);
        }

        // Promoted fields (parity seat #31b), by the hops Go walks (see PromotedFields). A foreign struct's value-embed
        // promotions are among the ref properties above, which serve them through the struct's own promoted members.
        foreach ((IFieldSymbol field, List<EmbedHop> hops) in PromotedFields(compilation, type))
        {
            // A promoted layout twin is the Go field it stores (TwinFields). Its value property cannot be taken by
            // reference, so the property reaches it through the embeds' Ꮡ accessors, `ʗp.of(T.ᏑE).field(E.Ꮡf)`, which
            // serves a managed box and a NativeBox alike. A promotion through a pointer embed is not served (the
            // converter's selection then fails to compile, by name).
            if (TwinFields.TryGet(field, out ITypeSymbol? twinType, out string twinName, out string twinMember))
            {
                // Named by its C# name, and, like any promoted field below, as `ΔName` when named like the struct itself.
                string twinPromoted = twinMember == type.Name ? ShadowVarMarker + twinMember : twinMember;

                if (served.Contains(twinPromoted) || declared.Contains(twinPromoted) || s_collisionNames.Contains(twinMember) || ShadowsPromotedMethod(type, twinMember) ||
                    hops.Any(hop => hop.Pointer || hop.Field.IsReadOnly) ||
                    !char.IsUpper(twinName[0]) && !compilation.IsSymbolAccessibleWithin(field, compilation.Assembly) ||
                    !hops.All(hop => compilation.IsSymbolAccessibleWithin(hop.Field, compilation.Assembly)))
                {
                    continue;
                }

                served.Add(twinPromoted);

                StringBuilder chain = new(receiver);
                string ownerName = typeName;

                foreach (EmbedHop hop in hops)
                {
                    chain.Append($".of({ownerName}.{AddressPrefix}{hop.Field.Name})");
                    ownerName = hop.Type.ToDisplayString(s_typeFormat);
                }

                chain.Append($".field({ownerName}.{AddressPrefix}{twinMember})");
                properties.Add($"public ref {TypeName(twinType!, type)} {PropertyName(twinPromoted)} {{ [{GetterAttributes}] get => ref {chain}; }}");

                continue;
            }

            string name = field.Name;

            // A promoted field named like the struct itself is selected as `ΔName` (convSelectorExpr's typeCollidingFieldName,
            // the spelling of the struct's own promoted member, since CS0542 forbids the bare one): x/net's ipv4/ipv6
            // `p.PacketConn` over `payloadHandler{net.PacketConn}` reads `p.ΔPacketConn` through the box, so the box is
            // given that name. So is one named like a type parameter of the struct (CS0102 there). The hops still read each
            // embedded struct's own field by its own name.
            string promotedName = name == type.Name || type.TypeParameters.Any(parameter => parameter.Name == name) ? ShadowVarMarker + name : name;

            // An unresolved type in a FOREIGN declaration is an assembly this compilation does not reference (seat #45); one
            // in this compilation's source is another generator's same-run type, rooted at the package class (TypeName), as
            // a generic embed's proxy argument substitutes into its field: GenericEmbedPromotion's `curve<p224жpoint>.seed`.
            bool unreachable = !hops[^1].Type.Locations.Any(location => location.IsInSource) && ContainsErrorType(field.OriginalDefinition.Type);

            if (served.Contains(promotedName) || declared.Contains(promotedName) || s_collisionNames.Contains(name) || ShadowsPromotedMethod(type, name) ||
                field.IsReadOnly || hops.Any(hop => hop.Field.IsReadOnly) || unreachable || ReachableHops(compilation, type, hops, field) is not { } reached)
            {
                continue;
            }

            served.Add(promotedName);

            string managed = $"ref {receiver}.Value{string.Concat(reached.Select(hop => $".{PropertyName(hop.Field.Name)}{(hop.Pointer ? ".Value" : "")}"))}.{PropertyName(name)}";
            string? native = hops.Any(hop => hop.Pointer) || reached.Count < hops.Count ? null : NativeHops(compilation, receiver, type, typeName, hops, field);

            properties.Add($"public ref {TypeName(field.Type, type)} {PropertyName(promotedName)} {{ [{GetterAttributes}] get => " +
                (native is null ? managed : $"ref {receiver} is global::go.NativeBox<{typeName}> ? ref {native} : {managed}") + "; }");
        }

        return properties;
    }

    /// <summary>
    /// An embed a promoted field's selection walks: the embedded field, whether it is a pointer embed, and the struct
    /// type it embeds.
    /// </summary>
    private sealed record EmbedHop(IFieldSymbol Field, bool Pointer, INamedTypeSymbol Type);

    /// <summary>
    /// The fields Go promotes into <paramref name="type"/>, each with the embeds its selection walks.
    /// </summary>
    /// <remarks>
    /// Go's rule: a name is promoted from the shallowest embed depth at which it occurs, and only when exactly one field
    /// carries it there; an ambiguity at that depth promotes nothing from any depth, and a name the struct declares
    /// itself is never promoted. The walk reads only members this generator sees (<see cref="GoFields"/>): a promoted
    /// field's property names the hops itself, <c>ʗp.Value.E1.E2.f</c>, because the type generator's own promoted
    /// members are not Go's set (they do not chase a cross-package embed's own embeds). Go rejects an ambiguous
    /// selector, so every promoted selection the converter writes as <c>p.f</c> is one this walk finds, provided each
    /// hop's fields are visible here: the converter keeps the box form through a hand-owned or wrapper hop.
    /// </remarks>
    private static List<(IFieldSymbol Field, List<EmbedHop> Hops)> PromotedFields(Compilation compilation, INamedTypeSymbol type)
    {
        List<(IFieldSymbol, List<EmbedHop>)> promoted = [];
        HashSet<string> settled = new(GoFields(compilation, type).Select(field => field.Name), StringComparer.Ordinal);
        List<(INamedTypeSymbol Owner, List<EmbedHop> Hops)> level = [(type, [])];

        while (level.Count > 0)
        {
            Dictionary<string, List<(IFieldSymbol, List<EmbedHop>)>> atDepth = new(StringComparer.Ordinal);
            List<(INamedTypeSymbol Owner, List<EmbedHop> Hops)> next = [];

            foreach ((INamedTypeSymbol owner, List<EmbedHop> hops) in level)
            {
                foreach (IFieldSymbol embed in GoFields(compilation, owner))
                {
                    if (!MemberMarkers.IsGoEmbedded(embed) || !StructDeclarationSyntaxExtensions.IsPromotingEmbedType(embed.Type))
                        continue;

                    bool pointer = embed.Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 };
                    ITypeSymbol target = pointer ? ((INamedTypeSymbol)embed.Type).TypeArguments[0] : embed.Type;

                    // Go allows a pointer embed of the struct itself, or of one already on the path; its fields were
                    // decided at a shallower depth.
                    if (target is not INamedTypeSymbol embedded || SymbolEqualityComparer.Default.Equals(embedded.OriginalDefinition, type.OriginalDefinition) ||
                        hops.Any(hop => SymbolEqualityComparer.Default.Equals(hop.Type.OriginalDefinition, embedded.OriginalDefinition)))
                    {
                        continue;
                    }

                    List<EmbedHop> path = [.. hops, new EmbedHop(embed, pointer, embedded)];

                    foreach (IFieldSymbol field in GoFields(compilation, embedded))
                    {
                        if (!IsNameable(type, field))
                            continue;

                        if (!atDepth.TryGetValue(field.Name, out List<(IFieldSymbol, List<EmbedHop>)>? occurrences))
                            atDepth[field.Name] = occurrences = [];

                        occurrences.Add((field, path));
                    }

                    next.Add((embedded, path));
                }
            }

            foreach (KeyValuePair<string, List<(IFieldSymbol, List<EmbedHop>)>> name in atDepth)
            {
                if (settled.Add(name.Key) && name.Value.Count == 1)
                    promoted.Add(name.Value[0]);
            }

            level = next;
        }

        return promoted;
    }

    /// <summary>
    /// The embeds a promoted field's property names, up to the first one another package keeps to itself: from there that
    /// package's struct serves the field as its own promoted member (`lib.Top struct{ mid }`: `p.Top.ID`, not
    /// `p.Top.mid.ID`). Null when neither can be named.
    /// </summary>
    private static List<EmbedHop>? ReachableHops(Compilation compilation, INamedTypeSymbol type, List<EmbedHop> hops, IFieldSymbol field)
    {
        int count = hops.TakeWhile(hop => compilation.IsSymbolAccessibleWithin(hop.Field, compilation.Assembly)).Count();

        if (count == hops.Count && compilation.IsSymbolAccessibleWithin(field, compilation.Assembly))
            return hops;

        return (count > 0 ? hops[count - 1].Type : type).GetMembers(field.Name).OfType<IPropertySymbol>()
            .Any(property => property is { IsStatic: false, RefKind: RefKind.Ref } && compilation.IsSymbolAccessibleWithin(property, compilation.Assembly)) ? hops.GetRange(0, count) : null;
    }

    /// <summary>
    /// Whether <paramref name="type"/>'s package can say the field's name. Another package's unexported name is that
    /// package's own: it hides no deeper field of the name and ties none (`struct{ mid; lib.Base }`, with an `id` under mid
    /// and Base's `id`: `p.id` is mid's).
    /// </summary>
    private static bool IsNameable(INamedTypeSymbol type, IFieldSymbol field) =>
        field.DeclaredAccessibility == Accessibility.Public || StructTypeTemplate.IsGoExportedName(field.Name) ||
        TwinFields.TryGet(field, out _, out string twinName, out _) && char.IsUpper(twinName[0]) ||
        SymbolEqualityComparer.Default.Equals(type.ContainingType, field.ContainingType.ContainingType) ||
        StructTypeTemplate.GetGoPackageIdentity(type.ContainingType) == StructTypeTemplate.GetGoPackageIdentity(field.ContainingType.ContainingType);

    /// <summary>
    /// A struct's Go fields as this compilation sees them: a foreign struct's instance fields, and a struct of this
    /// compilation's the fields of the type generator's target declaration (a companion partial's fields are not Go's).
    /// Another package's defined type (`type Def Base`) has the fields of the struct it is defined over, which its
    /// wrapper forwards under their own names. A blank field is never selected or promoted.
    /// </summary>
    private static IEnumerable<IFieldSymbol> GoFields(Compilation compilation, INamedTypeSymbol type)
    {
        bool foreign = !type.Locations.Any(location => location.IsInSource);

        if (foreign && StructTypeTemplate.DefinedOver(type) is { } definition)
            return GoFields(compilation, definition);

        return type.GetMembers().OfType<IFieldSymbol>().Where(field => !field.IsStatic && !field.IsConst && !field.IsImplicitlyDeclared && !IsBlank(field.Name, field) &&
            (foreign || HasGeneratedAccessor(compilation, type, field)));
    }

    /// <summary>
    /// A promoted value-chain field's reference on a NativeBox: each embed's view at its Go offset, then the field at its
    /// own, <c>ʗp.of(T.ᏑE).field(E.Ꮡf)</c>; null when an accessor the chain names is not there to reach.
    /// </summary>
    private static string? NativeHops(Compilation compilation, string receiver, INamedTypeSymbol type, string typeName, List<EmbedHop> hops, IFieldSymbol field)
    {
        StringBuilder chain = new(receiver);
        INamedTypeSymbol owner = type;
        string ownerName = typeName;

        foreach (EmbedHop hop in hops)
        {
            if (!HasAccessor(owner, hop.Field))
                return null;

            chain.Append($".of({ownerName}.{AddressPrefix}{hop.Field.Name})");
            owner = hop.Type;
            ownerName = TypeName(hop.Type, type);
        }

        if (!HasAccessor(owner, field))
            return null;

        return chain.Append($".field({ownerName}.{AddressPrefix}{field.Name})").ToString();

        bool HasAccessor(INamedTypeSymbol declaring, IFieldSymbol member) =>
            declaring.Locations.Any(location => location.IsInSource)
                ? HasGeneratedAccessor(compilation, declaring, member)
                : declaring.GetMembers($"{AddressPrefix}{member.Name}").OfType<IMethodSymbol>().Any(method => method.IsStatic && method.ReturnsByRef);
    }

    /// <summary>
    /// The field's ADDRESS property, <c>ж&lt;F&gt; Ꮡf</c> (parity seat #32): the converter's spelling of Go's
    /// <c>&amp;p.f</c>, the field's view over the struct's one accessor token <c>T.Ꮡf‿</c>.
    /// </summary>
    /// <remarks>
    /// The token is a <c>static readonly FieldRefFunc&lt;T, F&gt;</c> the TypeGenerator emits beside the accessor, in
    /// the struct's own assembly, so every site in every assembly hands golib's view cache one delegate object and its
    /// compare is <c>ReferenceEquals</c> on both runtimes. A foreign assembly built before the token has none in its
    /// metadata; its address property passes the accessor's method group, today's <c>.of(T.Ꮡf)</c> delegate, which the
    /// cache still matches by its method. The property is decided apart from the field's own: a referenced package
    /// built before the token declares <c>f</c> and not <c>Ꮡf</c>. A name on the collision list (<c>Ꮡelem</c>, ж&lt;T&gt;'s
    /// own method) is never declared: an instance member wins over an extension, and the site would bind the member.
    /// </remarks>
    /// <summary>
    /// Whether the type generator gives <paramref name="member"/> of this compilation's <paramref name="type"/> its
    /// <c>Ꮡ</c> accessor in this same run.
    /// </summary>
    /// <remarks>
    /// It reads the members of ONE declaration of a type: the one carrying <c>[GoType]</c>, else (outside a hand-owned
    /// package) the converted one (<see cref="IsConvertedGoTypeDeclaration"/>). A member another partial declares has
    /// none: internal/poll's hand-written <c>fd_mutex_impl.cs</c> adds <c>fdMutex.rgate</c>, which Go's fdMutex does not
    /// have, and a property over its missing accessor would not compile (CS0117).
    /// </remarks>
    private static bool HasGeneratedAccessor(Compilation compilation, INamedTypeSymbol type, ISymbol member)
    {
        List<BaseTypeDeclarationSyntax> declarations = type.DeclaringSyntaxReferences
            .Select(reference => reference.GetSyntax())
            .OfType<BaseTypeDeclarationSyntax>()
            .ToList();

        BaseTypeDeclarationSyntax? target = declarations.FirstOrDefault(declaration => declaration.HasGoTypeAttribute()) ??
            (IsHandOwnedAssembly(compilation) ? null : declarations.FirstOrDefault(declaration => declaration.IsConvertedGoTypeDeclaration()));

        return target is not null && member.DeclaringSyntaxReferences.Any(reference =>
            reference.SyntaxTree == target.SyntaxTree && target.Span.Contains(reference.Span));
    }

    private static void AddAddress(List<string> properties, string receiver, INamedTypeSymbol type, string typeName, string fieldType, string accessor, bool foreign, HashSet<string> declared)
    {
        if (s_collisionNames.Contains(accessor) || declared.Contains(accessor))
            return;

        // The struct's token, in its holder class (StructTypeTemplate's FieldReferences). A foreign struct whose holder
        // carries no token for this field hands the cache the accessor's method group instead.
        string token = $"{FieldAccessTokenHolder}.{accessor}{FieldAccessTokenSuffix}";

        if (foreign && !type.GetTypeMembers(FieldAccessTokenHolder)
                .Any(holder => holder.GetMembers($"{accessor}{FieldAccessTokenSuffix}").OfType<IFieldSymbol>().Any(field => field.IsStatic)))
            token = accessor;

        properties.Add($"public global::go.{PointerPrefix}<{fieldType}> {accessor} {{ [{GetterAttributes}] get => {receiver}.of({typeName}.{token}); }}");
    }

    // The accessors' attributes. A getter is go2cs machinery, not Go code: inlined at Release, and where the JIT keeps
    // its frame (a Debug build, a refused inline) the runtime's frame filter skips it, so a traceback and
    // runtime.Caller see the user's frame either way (design Q4). Two things skip it, each alone sufficient (measured
    // by PointerFieldSelectors' nil read in a Debug build): its class is not a package class, and its [GeneratedCode].
    private static readonly string GetterAttributes =
        $"{GeneratedCodeAttribute}, global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)";

    // The specialized body (design Q1, COORD 2026-10-27): a managed box reaches the field directly, `ref ʗp.Value.f`,
    // with Value's own nil check and no delegate; a NativeBox<T> answers it at its Go offset through the accessor,
    // where a struct whose CLR layout is not Go's holds the wrong bytes in its own slot (ж<T>.field's two arms).
    private static string Specialized(string receiver, string typeName, string accessor, string name) =>
        $"{receiver} is global::go.NativeBox<{typeName}> ? ref {receiver}.field({typeName}.{accessor}) : ref {receiver}.Value.{PropertyName(name)}";

    /// <summary>
    /// Whether a field <paramref name="name"/> of <paramref name="type"/> shadows a method an embedded type promotes,
    /// as the converter's <c>shadowsPromotedMethod</c> reads it from Go's types, or is a promoted one that a method
    /// <paramref name="type"/> declares hides.
    /// </summary>
    /// <remarks>
    /// Go selects the field, the shallower member, but the box carries the promoted method as an extension member, and a
    /// property of the same name beside it makes every <c>p.name</c> ambiguous: abi.ArrayType's field <c>Len</c>
    /// against the <c>Len</c> method its embedded abi.Type promotes. The converter keeps such a site's box form, so the
    /// property would serve nothing. An embed is a Go embedded field (<see cref="MemberMarkers.IsGoEmbedded"/>), a value
    /// or a pointer; its type's methods are extension members of its package class over the value, a ref to it or its
    /// box, and its own embeds promote theirs in turn.
    /// </remarks>
    internal static bool ShadowsPromotedMethod(INamedTypeSymbol type, string name)
    {
        HashSet<INamedTypeSymbol> seen = new(SymbolEqualityComparer.Default);

        return HasMethod(type, name) || Walk(type);

        bool Walk(INamedTypeSymbol owner)
        {
            if (!seen.Add(owner.OriginalDefinition))
                return false;

            foreach (IFieldSymbol field in owner.GetMembers().OfType<IFieldSymbol>())
            {
                if (field.IsStatic || !MemberMarkers.IsGoEmbedded(field) || !StructDeclarationSyntaxExtensions.IsPromotingEmbedType(field.Type))
                    continue;

                ITypeSymbol embedded = field.Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments: [var element] } ? element : field.Type;

                if (embedded is INamedTypeSymbol named && (HasMethod(named, name) || Walk(named)))
                    return true;
            }

            return false;
        }

        static bool HasMethod(INamedTypeSymbol type, string name) =>
            type.ContainingType is { } package && GoMethodHosts.DeclaredMethods(package, type, name).Any(method =>
                method.IsExtensionMethod && method.Parameters.Length > 0 && IsReceiverOf(method.Parameters[0].Type, type));

        static bool IsReceiverOf(ITypeSymbol receiver, INamedTypeSymbol type)
        {
            if (receiver is INamedTypeSymbol { Name: PointerPrefix, TypeArguments: [var element] })
                receiver = element;

            return SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, type.OriginalDefinition);
        }
    }

    /// <summary>
    /// Whether <paramref name="type"/> is shaped as a Go slice or string header: exactly an <c>unsafe.Pointer</c> field
    /// (the one class implementing golib's <c>IUnsafePointer</c>) or a <c>uintptr</c> one (reflect.SliceHeader's
    /// <c>Data</c>), and then one or two <c>int</c> or <c>uint</c> fields, in declaration
    /// order, as golib's SliceHeaderBox and StringHeaderBox require.
    /// </summary>
    internal static bool IsHeaderShaped(INamedTypeSymbol type)
    {
        IFieldSymbol[] fields = type.GetMembers().OfType<IFieldSymbol>()
            .Where(field => !field.IsStatic && !field.IsConst && !field.IsImplicitlyDeclared)
            .ToArray();

        if (fields.Length is not (2 or 3))
            return false;

        if (!IsPointerWord(fields[0].Type) && !IsNumberWord(fields[0].Type))
            return false;

        // Go's int (nint), or a uint (nuint): github.com/zeebo/xxh3's `str{p unsafe.Pointer; l uint}` (C45).
        return fields.Skip(1).All(field => field.Type.SpecialType is SpecialType.System_IntPtr or SpecialType.System_UIntPtr);
    }

    /// <summary>
    /// Whether <paramref name="type"/> carries golib's <c>GoCgoStructAttribute</c>: a struct cmd/cgo declared for a C
    /// struct with a pointer field (docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.9). The contract is the MARKER, however
    /// it was stamped, never the type's name.
    /// </summary>
    internal static bool IsCgoStruct(INamedTypeSymbol type) =>
        type.GetAttributes().Any(attribute => attribute.AttributeClass is { Name: "GoCgoStructAttribute" } marker &&
                                              marker.ContainingNamespace.ToDisplayString() == "go.golib");

    // A marked struct's pointer field: a GET/SET property over the C word at the field's Go offset, null for any other
    // field. A `ж<U>` field reads and writes through ж<T>.cgoPointerField; an unsafe.Pointer field through the word
    // doors over ж<T>.cgoWordField, which refuses a native receiver with no known Go offset. A ref to either does not
    // compile, by design: in C memory the field is a word, not a CLR slot.
    private static string? CgoPointerProperty(IFieldSymbol field, string fieldType, string name, string receiver, string accessor)
    {
        if (field.Type is INamedTypeSymbol { Name: "ж", TypeArguments.Length: 1 } pointer && pointer.ContainingNamespace.ToDisplayString() == "go")
        {
            return $"public {fieldType} {PropertyName(name)} {{ [{GetterAttributes}] get => {receiver}.cgoPointerField({accessor}); " +
                   $"[{GetterAttributes}] set => {receiver}.cgoPointerField({accessor}, value); }}";
        }

        if (field.Type is INamedTypeSymbol { TypeKind: TypeKind.Class } word && word.AllInterfaces.Any(face => face.ToDisplayString() == "go.IUnsafePointer"))
        {
            return $"public {fieldType} {PropertyName(name)} {{ [{GetterAttributes}] get => global::go.unsafe_package.Pointer.LoadWord({receiver}.cgoWordField({accessor})); " +
                   $"[{GetterAttributes}] set => global::go.unsafe_package.Pointer.StoreWord({receiver}.cgoWordField({accessor}), value); }}";
        }

        return null;
    }

    // A reserved word takes its `@`, and so do the two contextual words that mean something inside an extension
    // block's property: `extension` and `field`.
    private static string PropertyName(string name) =>
        name is "extension" or "field" ? $"@{name}" : EscapeCsKeyword(name);

    // Go's blank field and the converter's uniquified repeats of it (`_`, `__`, ...) have no address and no accessor.
    // A field Go itself spells `__` carries a [GoName] stamp and is an ordinary one.
    private static bool IsBlank(string name, IFieldSymbol field) => name.Length > 0 && name.All(c => c == '_') && Common.GetGoNameStamp(field) is null;

    private static string TypeParameterList(INamedTypeSymbol type) =>
        type.TypeParameters.Length == 0 ? "" : $"<{string.Join(", ", type.TypeParameters.Select(parameter => EscapeCsKeyword(parameter.Name)))}>";

    private static string Constraints(INamedTypeSymbol type)
    {
        StringBuilder clauses = new();

        foreach (ITypeParameterSymbol parameter in type.TypeParameters)
        {
            List<string> constraints = [];

            if (parameter.HasUnmanagedTypeConstraint)
                constraints.Add("unmanaged");
            else if (parameter.HasValueTypeConstraint)
                constraints.Add("struct");
            else if (parameter.HasReferenceTypeConstraint)
                constraints.Add("class");
            else if (parameter.HasNotNullConstraint)
                constraints.Add("notnull");

            constraints.AddRange(parameter.ConstraintTypes.Select(constraint => TypeName(constraint, type)));

            if (parameter.HasConstructorConstraint && !parameter.HasValueTypeConstraint)
                constraints.Add("new()");

            if (constraints.Count > 0)
                clauses.Append($" where {EscapeCsKeyword(parameter.Name)} : {string.Join(", ", constraints)}");
        }

        return clauses.ToString();
    }

    /// <summary>
    /// A type as the generated extension class, outside the package class, must spell it.
    /// </summary>
    /// <remarks>
    /// A resolved type is fully qualified. An UNRESOLVED one, at any depth (a type argument, an array element), is a
    /// type another generator emits into the package class in this same run, which this generator cannot see: the
    /// ImplementGenerator's constraint proxy (SelfRefGenerics' `gnodeжGraphNode`). The struct's own declaration names
    /// it bare from inside the package class, so it is rooted at the package class that holds <paramref name="owner"/>.
    /// That holds only for an owner declared in this compilation's SOURCE. A foreign owner's field types come from
    /// metadata, where an unresolved one is a type of an assembly this compilation does not reference (httptest.Server's
    /// TLS, a *tls.Config, in encoding/json's tests): rooted locally it named a type that does not exist (seat #45), and
    /// <see cref="Properties"/> gives such a field no property.
    /// </remarks>
    private static string TypeName(ITypeSymbol type, INamedTypeSymbol owner)
    {
        if (!ContainsErrorType(type))
            return type.ToDisplayString(s_typeFormat);

        switch (type)
        {
            case IArrayTypeSymbol array:
                return $"{TypeName(array.ElementType, owner)}[{new string(',', array.Rank - 1)}]";
            case INamedTypeSymbol { TypeKind: TypeKind.Error } error:
                return $"{PackageClassName(owner)}.{EscapeCsKeyword(error.Name)}{TypeArguments(error, owner)}";
            case INamedTypeSymbol named:
                string container = named.ContainingType is { } containingType
                    ? TypeName(containingType, owner)
                    : named.ContainingNamespace is { IsGlobalNamespace: false } ns
                        ? $"global::{ns.ToDisplayString()}"
                        : "global::";
                return $"{(container == "global::" ? container : container + ".")}{EscapeCsKeyword(named.Name)}{TypeArguments(named, owner)}";
            default:
                return type.ToDisplayString(s_typeFormat);
        }
    }

    private static string TypeArguments(INamedTypeSymbol type, INamedTypeSymbol owner) =>
        type.TypeArguments.Length == 0 ? "" : $"<{string.Join(", ", type.TypeArguments.Select(argument => TypeName(argument, owner)))}>";

    private static bool ContainsErrorType(ITypeSymbol type) => type switch
    {
        IArrayTypeSymbol array => ContainsErrorType(array.ElementType),
        INamedTypeSymbol { TypeKind: TypeKind.Error } => true,
        INamedTypeSymbol named => named.TypeArguments.Any(ContainsErrorType),
        _ => false
    };

    // The outermost type that holds owner, its package class (the converter nests every package type in it).
    private static string PackageClassName(INamedTypeSymbol owner)
    {
        INamedTypeSymbol packageClass = owner;

        while (packageClass.ContainingType is { } containingType)
            packageClass = containingType;

        return packageClass.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
    }

    private static HashSet<string> LoadCollisionNames()
    {
        HashSet<string> names = new(StringComparer.Ordinal);

        using Stream? stream = typeof(FieldAccessGenerator).Assembly.GetManifestResourceStream("go2cs.fieldAccessCollisions.txt");

        if (stream is null)
            throw new InvalidOperationException("go2cs-gen was built without its embedded fieldAccessCollisions.txt");

        using StreamReader reader = new(stream);

        while (reader.ReadLine() is { } line)
        {
            int comment = line.IndexOf('#');
            string name = (comment >= 0 ? line.Substring(0, comment) : line).Trim();

            if (name.Length > 0)
                names.Add(name);
        }

        return names;
    }
}

/// <summary>
/// Collects the class declarations that carry a <c>GoFieldAccess</c> record, and notes whether any assembly-level record
/// exists, by name; the generator confirms the attribute by symbol.
/// </summary>
public sealed class FieldAccessRecordFinder : ISyntaxReceiver
{
    public List<ClassDeclarationSyntax> Candidates { get; } = [];

    /// <summary>Whether an <c>[assembly: GoFieldAccess(…)]</c> record was seen (package_info.cs).</summary>
    public bool AssemblyRecords { get; private set; }

    public void OnVisitSyntaxNode(SyntaxNode syntaxNode)
    {
        if (syntaxNode is AttributeListSyntax { Target.Identifier.ValueText: "assembly" } assemblyList)
        {
            AssemblyRecords |= assemblyList.Attributes.Any(IsRecord);
            return;
        }

        if (syntaxNode is not ClassDeclarationSyntax { AttributeLists.Count: > 0 } declaration)
            return;

        if (declaration.AttributeLists.Any(list => list.Attributes.Any(IsRecord)))
            Candidates.Add(declaration);
    }

    private static bool IsRecord(AttributeSyntax attribute) =>
        (attribute.Name is QualifiedNameSyntax qualified ? qualified.Right.Identifier.ValueText : attribute.Name.ToString()) is "GoFieldAccess" or "GoFieldAccessAttribute";
}
