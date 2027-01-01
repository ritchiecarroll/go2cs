// TypeGenerator.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

//#define DEBUG_GENERATOR

using System;
using System.Collections.Generic;
using System.Linq;
using System.Text.RegularExpressions;
using go2cs.Templates.InheritedType;
using go2cs.Templates.InterfaceType;
using go2cs.Templates.StructType;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

#if DEBUG_GENERATOR
using System.Diagnostics;
#endif

namespace go2cs;

[Generator]
public class TypeGenerator : ISourceGenerator
{
    private const string Namespace = "go";
    private const string AttributeName = "GoType";
    private const string FullAttributeName = $"{Namespace}.{AttributeName}Attribute";
    private const string ValueCloneAttributeName = "GoValueClone";
    private const string ArrayDimsAttributeName = "GoArrayDims";

    public void Initialize(GeneratorInitializationContext context)
    {
    #if DEBUG_GENERATOR
        if (!Debugger.IsAttached)
            Debugger.Launch();
    #endif

        // Register to find the Go type declarations: "GoTypeAttribute" on a type declaration, or a
        // converted Go type the converter no longer marks (see GoTypeDeclarationFinder)
        context.RegisterForSyntaxNotifications(() => new GoTypeDeclarationFinder(FullAttributeName));
    }

    public void Execute(GeneratorExecutionContext context)
    {
        if (context.SyntaxContextReceiver is not GoTypeDeclarationFinder { HasTargets: true } goTypeFinder)
            return;

        // A hand-owned package opts out of the converted-Go-type rule as a whole: inside one, a type
        // is a Go type only by its [GoType] attribute.
        bool handOwned = IsHandOwnedAssembly(context.Compilation);

        HashSet<string> emittedHintNames = new(StringComparer.OrdinalIgnoreCase);

        // Shared by every named fixed-array wrapper this Execute emits (see the Array arm's element
        // factory). Its lifetime is ONE compilation, which is what makes a bare type NAME a safe key:
        // `Pointer` names a different type in half a dozen assemblies, so a longer-lived cache would
        // answer one assembly's question with another's answer.
        Dictionary<string, bool> needsConstructionCache = new(StringComparer.Ordinal);

        // The types found by rule this Execute has generated for (see the byRule gate below).
        HashSet<ISymbol> ruleSelectedTypes = new(SymbolEqualityComparer.Default);

        // Every type this Execute generates for, and every other struct of a package class, registered for trimming in its
        // package class (EmitGoTypeRegistrations).
        Dictionary<(string packageNamespace, string packageName), List<(string typeOf, string members)>> registrations = new();
        HashSet<ISymbol> registeredTypes = new(SymbolEqualityComparer.Default);

        // The needy structs of each package class, whose Go zero factories it registers (EmitGoTypeRegistrations).
        Dictionary<(string packageNamespace, string packageName), List<string>> goZeroFactories = new();
        HashSet<(string packageNamespace, string packageName)> assertHosts = [];

        foreach ((BaseTypeDeclarationSyntax targetSyntax, List<AttributeSyntax> attributes, bool byRule) in goTypeFinder.Targets)
        {
            if (byRule && handOwned)
                continue;

            SyntaxTree syntaxTree = targetSyntax.SyntaxTree;
            SemanticModel semanticModel = context.Compilation.GetSemanticModel(syntaxTree);

            // A type found by rule is generated ONCE, and not at all when another of its declarations
            // carries [GoType] (a hand-written partial's opt-in): that declaration is this generator's
            // target already, and a second pass would emit every member twice.
            if (byRule)
            {
                ISymbol? typeSymbol = semanticModel.GetDeclaredSymbol(targetSyntax);

                if (typeSymbol is null || !ruleSelectedTypes.Add(typeSymbol))
                    continue;

                if (typeSymbol.DeclaringSyntaxReferences.Any(reference => reference.GetSyntax() is BaseTypeDeclarationSyntax declaration && declaration.HasGoTypeAttribute()))
                    continue;
            }

            // What is generated reopens the package class around the type. Anywhere else that declares another type, and
            // this one silently keeps no generated member (GO2CS0023).
            if (!targetSyntax.IsInPackageClass())
            {
                bool losesMembers = LosesMembersOutsidePackageClass(targetSyntax, attributes, semanticModel);

                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.GoTypeOutsidePackageClass, targetSyntax.Identifier.GetLocation(),
                    losesMembers ? DiagnosticSeverity.Error : DiagnosticSeverity.Warning, null, null, targetSyntax.Identifier.Text));

                if (losesMembers)
                    continue;
            }

            string packageNamespace = targetSyntax.GetNamespaceName();
            string packageClassName = targetSyntax.GetParentClassName();
            string packageName = packageClassName.EndsWith(PackageSuffix) ? packageClassName[..^PackageSuffix.Length] : packageClassName;
            string identifier = targetSyntax.Identifier.Text;
            bool hasEqualityOperators = true;

            // Add generic type parameters to the identifier
            if (targetSyntax is TypeDeclarationSyntax { TypeParameterList.Parameters.Count: > 0 } typeDecl)
            {
                IEnumerable<string> typeParamNames = typeDecl.TypeParameterList.Parameters.Select(p => p.Identifier.Text);
                identifier += $"<{string.Join(", ", typeParamNames)}>";
                hasEqualityOperators = typeDecl.AllGenericTypesHaveConstraint(semanticModel, "System.Numerics.IEqualityOperators`3");
            }

            string fullyQualifiedIdentifier = semanticModel.GetDeclaredSymbol(targetSyntax)?.ToDisplayString() ?? $"{packageNamespace}.{packageClassName}.{identifier}";
            
            // Since many types are referenced by assembly attributes outside namespace,
            // "internal" scope is used so types can be referenced instead of "private".
            // An explicit modifier on the converter's partial declaration wins (e.g. an
            // unexported type publicized because it is an exported field's type — CS0051/CS0052).
            // A type whose Go name starts with Δ carries it in a [GoName] stamp, and Go exports it: the name rule would
            // remove the marker as a rename's and read the rest.
            string scope = GetExplicitAccessModifier(targetSyntax) ??
                (semanticModel.GetDeclaredSymbol(targetSyntax) is { } declaredType && GetGoNameStamp(declaredType) is { } goTypeName ? GetGoScope(goTypeName) : GetScope(identifier));

            string[] usingStatements = GetFullyQualifiedUsingStatements(syntaxTree, semanticModel);

            // Fields the converter marked as needing a DEEP copy on a Go by-value struct copy
            // (see GoValueCloneAttribute / StructTypeTemplate.ValueCloneImplementation).
            string[] valueCloneFields = GetValueCloneFields(targetSyntax, semanticModel);

            // A converted Go type found by rule reads as a plain [GoType] (an empty definition), and its
            // generated part re-emits the attribute so reflection sees what it saw when the converter
            // wrote it. No declaration of it carries one (checked above), so this is the only one.
            bool emitGoTypeAttribute = byRule;

            // A directional channel's comment (`/*<-chan T*/`) dispatches as `chan T`, its direction re-emitted
            // beside the attribute (Common.NormalizeChanDefinition); "" for every other definition.
            string chanDir = "";

            (Location location, string typeDefinition)[] definitions = byRule ?
                [(targetSyntax.Identifier.GetLocation(), Common.NormalizeChanDefinition(targetSyntax.GetDefinitionComment(), out chanDir) ?? string.Empty)] :
                attributes.Select(attribute => (attribute.GetLocation(), GetTypeDefinition(attribute))).ToArray();

            foreach ((Location attributeLocation, string typeDefinition) in definitions)
            {

                string generatedSource, typeName;

                switch (targetSyntax)
                {
                    case StructDeclarationSyntax structDeclaration when string.IsNullOrWhiteSpace(typeDefinition) || typeDefinition.Equals("dyn"):
                        StructTypeTemplate structTemplate = new()
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            Scope = scope,
                            Context = context,
                            StructName = identifier,
                            FullyQualifiedStructType = fullyQualifiedIdentifier,
                            StructMembers = structDeclaration.GetStructMembers(context.Compilation, true),
                            ChanDirInitializerMembers = structDeclaration.GetChanDirInitializerMembers(), InitializedTypeParameterMembers = structDeclaration.GetInitializedTypeParameterMembers(),
                            HasInstanceFieldInitializer = structDeclaration.HasInstanceFieldInitializer(),
                            ReadOnlyZeroSizeMembers = structDeclaration.GetReadOnlyExplicitLayoutMembers(),
                            AlignmentCarrierMembers = structDeclaration.GetAlignmentCarrierMembers(),
                            GoNameMembers = structDeclaration.GetGoNameMembers(),
                            InlineLayoutFields = structDeclaration.HasGoInlineLayout() ? structDeclaration.GetInstanceFields() : null,
                            HasEqualityOperators = hasEqualityOperators,
                            HandWrittenEquality = DeclaresOwnEquality(semanticModel.GetDeclaredSymbol(structDeclaration) as INamedTypeSymbol),
                            // A generic struct that failed the whole-struct constraint gate still
                            // gets a real memberwise Equals: each member whose type supports ==
                            // independent of the unconstrained type parameters compares with ==,
                            // and only the rest fall back to golib's AreEqual (never a blanket
                            // `false`, which broke ==-independent structs like unique.Handle<T>).
                            // An INTERFACE-typed member joins that set for every struct, generic or
                            // not, and for the opposite reason: its == compiles and is REFERENCE
                            // identity, where Go compares interface values by dynamic type and
                            // value. See GetInterfaceValueMembers.
                            EqualityFallbackMembers = CombineEqualityFallbacks(
                                hasEqualityOperators ? null : structDeclaration.GetEqualityFallbackMembers(context.Compilation),
                                structDeclaration.GetInterfaceValueMembers(context.Compilation)),
                            ValueCloneFields = valueCloneFields,
                            TypeParameterValueCloneFields = GetTypeParameterFields(valueCloneFields, semanticModel.GetDeclaredSymbol(structDeclaration) as INamedTypeSymbol),
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            UsingStatements = usingStatements
                        };

                        generatedSource = structTemplate.Generate();

                        if (structTemplate.GoZeroFactoryType is { } goZeroFactoryType)
                        {
                            if (!goZeroFactories.TryGetValue((packageNamespace, packageName), out List<string>? factories))
                                goZeroFactories[(packageNamespace, packageName)] = factories = [];

                            factories.Add(goZeroFactoryType);
                        }

                        break;
                    
                    case StructDeclarationSyntax when typeDefinition.StartsWith("[]"): // slice
                        typeName = QualifySourceAliasReferences(typeDefinition[2..].Trim(), syntaxTree, semanticModel, targetSyntax);

                        // m_value stays MUTABLE for a named-slice wrapper: a Go pointer-reinterpret to
                        // the underlying slice — `(*[][]byte)(buf)` with `buf *Buffers`, net
                        // fd_windows.go — projects a ж<slice<T>> VIEW over the wrapper's own field
                        // (`Ꮡbuf.of(Buffers.Ꮡm_value)`), so header writes through the view (poll
                        // FD.Writev's consume reslicing) land on the original (a readonly field would
                        // force a defensive copy and lose them).
                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = scope,
                            TypeName = $"slice<{typeName}>",
                            TargetTypeName = typeName,
                            TypeClass = "Slice",
                            // A Go method named Clone takes ICloneable's member explicit (ISliceTypeTemplate).
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            TwinValue = HasTwinValueStamp(targetSyntax, semanticModel),
                            ReadOnlyValue = false
                        }
                        .Generate();

                        break;

                    case StructDeclarationSyntax when typeDefinition.StartsWith("map["):
                        (string keyTypeName, string valueTypeName) = SplitMapTypes(typeDefinition);
                        keyTypeName = QualifySourceAliasReferences(keyTypeName, syntaxTree, semanticModel, targetSyntax);
                        valueTypeName = QualifySourceAliasReferences(valueTypeName, syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            Scope = scope,
                            ObjectName = identifier,
                            TypeName = $"map<{keyTypeName}, {valueTypeName}>",
                            TargetTypeName = keyTypeName,
                            TargetValueTypeName = valueTypeName,
                            TypeClass = "Map",
                            HoldsMapInHolder = MapValueContainsSelf(semanticModel, targetSyntax, valueTypeName),
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            UsingStatements = usingStatements

                        }
                        .Generate();

                        break;

                    case StructDeclarationSyntax when typeDefinition.StartsWith("chan "):
                        typeName = QualifySourceAliasReferences(typeDefinition[5..].Trim(), syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            GoChanDir = chanDir,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = scope,
                            TypeName = $"channel<{typeName}>",
                            TargetTypeName = typeName,
                            ElementDims = MemberMarkers.DimsOf(targetSyntax),
                            TypeClass = "Channel",
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            TwinValue = HasTwinValueStamp(targetSyntax, semanticModel),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;
                    
                    case StructDeclarationSyntax when typeDefinition.StartsWith("["): // array
                        int sizeStart = typeDefinition.IndexOf('[') + 1;
                        int sizeEnd = typeDefinition.IndexOf(']');
                        string arraySize = typeDefinition[sizeStart..sizeEnd].Trim();
                        typeName = QualifySourceAliasReferences(typeDefinition[(sizeEnd + 1)..].Trim(), syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            ObjectName = identifier,
                            ReadOnlyValue = false,
                            Scope = scope,
                            TypeName = $"array<{typeName}>",
                            TargetTypeName = typeName,
                            TargetTypeSize = arraySize,
                            TypeClass = "Array",
                            ElementZeroFactory = ArrayElementZeroFactory(context, targetSyntax, semanticModel, typeName, needsConstructionCache),
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;

                    // A defined pointer type (`type PT *int`) is a single-field STRUCT over the box, `partial struct PT
                    // /*ж<nint>*/;`, so its storage is the box's own word: `(**int)(&pt)` aliases pt as Go's does, and
                    // its zero value, default(PT), is Go's nil pointer (option A, COORD 2026-12-15).
                    case StructDeclarationSyntax pointerDeclaration when typeDefinition.StartsWith($"{PointerPrefix}<"): // pointer
                        // The pointee may be spelled through the file's alias of its package (log/slog's
                        // `ж<time.Location>`), which this generated part has no using for.
                        typeName = QualifySourceAliasReferences(typeDefinition[2..^1], syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = scope,
                            TypeName = $"{PointerPrefix}<{typeName}>",
                            TargetTypeName = typeName,
                            TypeClass = "Pointer",
                            ConstraintClauses = string.Join(" ", pointerDeclaration.ConstraintClauses.Select(clause => clause.WithoutTrivia().NormalizeWhitespace().ToFullString())),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;

                    case StructDeclarationSyntax when typeDefinition.StartsWith("num:"): // numeric
                        typeName = typeDefinition[4..].Trim();

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = $"{scope} readonly",
                            TypeName = typeName,
                            TargetTypeName = identifier,
                            TypeClass = "Numeric",
                            // A Go method named CompareTo takes IComparable<T>'s member explicit (NumericTypeTemplate).
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;

                    // A defined type over another DEFINED slice type (`type fermat nat`, `type nat []big.Word`;
                    // github.com/remyoudompheng/bigfft) is a slice in Go: it is made, indexed, sliced and
                    // len()'d like its base. Its definition names the base, as the Go source does, and the
                    // base's own wrapper declares no slice surface for it, so follow the chain to the `[]elem`
                    // at its bottom and generate the slice wrapper, plus the conversions to and from the base
                    // that Go's `fermat(n)` and `nat(f)` need. The base may be ANOTHER package's named slice
                    // (x/text's `type entrySort colltab.ContractTrieSet`); its wrapper is plain metadata there,
                    // so len(), indexing and sort.Interface's methods over it did not compile (CS0315, CS0021).
                    case StructDeclarationSyntax when !string.IsNullOrWhiteSpace(typeDefinition) &&
                                                      ResolveSliceElementType(context, typeDefinition, []) is { } sliceElement:
                        typeName = QualifySourceAliasReferences(sliceElement, syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = scope,
                            TypeName = $"slice<{typeName}>",
                            TargetTypeName = typeName,
                            TypeClass = "Slice",
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            NamedBaseTypeName = QualifySourceAliasReferences(typeDefinition, syntaxTree, semanticModel, targetSyntax),
                            TwinValue = HasTwinValueStamp(targetSyntax, semanticModel),
                            // The base is this compilation's source, or another package's metadata (ForeignSliceElementType).
                            NamedBaseIsPublic = (context.GetStructDeclaration(typeDefinition) is (StructDeclarationSyntax baseDeclaration, Compilation baseCompilation) ?
                                    baseCompilation.GetSemanticModel(baseDeclaration.SyntaxTree).GetDeclaredSymbol(baseDeclaration) as ITypeSymbol :
                                    context.FindUnderlyingStructSymbol(typeDefinition)) is { } baseSymbol &&
                                StructDeclarationSyntaxExtensions.IsMemberTypePublic(baseSymbol),
                            ReadOnlyValue = false
                        }
                        .Generate();

                        break;

                    // The MAP twin of the case above: a defined type over another DEFINED map type is a map in
                    // Go, ranged, indexed, assigned, deleted from and len()'d like its base. The base is most
                    // often ANOTHER package's named map (`type Headers otherpkg.Header`; testing/fstest's own
                    // `type shuffledFS MapFS`, net/http's `type headerOnlyResponseWriter Header`), reached as
                    // metadata, where the plain named-base wrapper declared no map surface for it and each of
                    // those forms failed to compile. Follow the chain to the `map[K]V` at its bottom.
                    case StructDeclarationSyntax when !string.IsNullOrWhiteSpace(typeDefinition) &&
                                                      ResolveMapTypes(context, typeDefinition, []) is ({ } mapKey, { } mapValue):
                        string mapKeyType = QualifySourceAliasReferences(mapKey, syntaxTree, semanticModel, targetSyntax);
                        string mapValueType = QualifySourceAliasReferences(mapValue, syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            Scope = scope,
                            ObjectName = identifier,
                            TypeName = $"map<{mapKeyType}, {mapValueType}>",
                            TargetTypeName = mapKeyType,
                            TargetValueTypeName = mapValueType,
                            TypeClass = "Map",
                            HoldsMapInHolder = MapValueContainsSelf(semanticModel, targetSyntax, mapValueType),
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            NamedBaseTypeName = QualifySourceAliasReferences(typeDefinition, syntaxTree, semanticModel, targetSyntax),
                            NamedBaseIsPublic = NamedBaseIsPublic(context, typeDefinition),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;

                    // The CHANNEL twin of the two cases above: a defined type over another DEFINED channel type
                    // (`type Requests Queue`, `type Queue chan Request`) is a channel in Go: it is made, sent to,
                    // received from, ranged and closed like its base, whose direction and element lengths it has too.
                    // The base may be ANOTHER package's defined channel, reached as metadata. The plain named-base
                    // wrapper declared no channel surface for it. Follow the chain to the `chan T` at its bottom.
                    case StructDeclarationSyntax when !string.IsNullOrWhiteSpace(typeDefinition) &&
                                                      ResolveChannelType(context, typeDefinition, []) is { } channelBase:
                        typeName = QualifySourceAliasReferences(channelBase.Element, syntaxTree, semanticModel, targetSyntax);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            GoChanDir = channelBase.Direction,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = scope,
                            TypeName = $"channel<{typeName}>",
                            TargetTypeName = typeName,
                            ElementDims = channelBase.ElementDims,
                            TypeClass = "Channel",
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            NamedBaseTypeName = QualifySourceAliasReferences(typeDefinition, syntaxTree, semanticModel, targetSyntax),
                            NamedBaseIsPublic = NamedBaseIsPublic(context, typeDefinition),
                            TwinValue = HasTwinValueStamp(targetSyntax, semanticModel),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;

                    case StructDeclarationSyntax when !string.IsNullOrWhiteSpace(typeDefinition):
                        // The emitted spelling goes through the same qualification as the composite arms' elements: a
                        // bare production name from another package class ties with System (TestClassSystemNameElementTests).
                        // The raw definition stays the key for every lookup below.
                        typeName = QualifySourceAliasReferences(typeDefinition, syntaxTree, semanticModel, targetSyntax);

                        // A defined type whose underlying is a STRUCT (`type winlibcall libcall`) exposes
                        // the underlying struct's fields in Go (`w.fn`). Resolve the underlying struct
                        // (same-package or a source-referenced package) and forward its members as get/set
                        // properties over a MUTABLE m_value, so `box.Value.fn = x` (a write through a
                        // ж<T>.Value ref) persists. Non-struct underlyings (a named type over an interface or
                        // another named type) resolve to null and keep the plain wrapper (no churn).
                        List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)>? forwardedMembers = null;
                        string? underlyingArrayElem = null;
                        bool convertsFromArray = false;
                        bool mutableValue = false;
                        Dictionary<string, (string door, string storage)>? forwardedTwins = null;
                        HashSet<string> embedMembers = new(StringComparer.Ordinal);
                        List<(string typeName, string accessorName, string scope)> promotedAccessors = [];
                        List<(string typeName, string referenceName, string scope, bool returnsBox)> promotedReferences = [];

                        (StructDeclarationSyntax? underlyingStruct, Compilation? underlyingCompilation) = context.GetStructDeclaration(typeDefinition);

                        // A defined type over an INSTANTIATED generic struct (`type Q pair[int]`, definition
                        // `pair<nint>`) forwards the struct's fields at the instantiation's types: each
                        // member's type, written in the struct's own type parameters, takes the argument the
                        // definition gives that parameter (`ref nint A`, never an unbound `ref T A`). A generic
                        // wrapper (`type P[T any] pair[T]`) passes its own parameters through the same way.
                        string[] typeArguments = TypeArgumentSubstitution.TypeArguments(typeDefinition);

                        List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> Instantiated(
                            List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> members, string[] typeParameters) =>
                            typeParameters.Length == 0 ? members : members
                                .Select(member => (TypeArgumentSubstitution.Substitute(member.typeName, typeParameters, typeArguments), member.memberName, member.isReferenceType, member.isProperty, member.isPublic))
                                .ToList();

                        // A defined type over another DEFINED type (`type Tally Counts`, `type Counts counts`)
                        // resolves by name to the intermediate wrapper's `[GoType("counts")]` declaration,
                        // which declares no members (the InheritedType template generates them), so follow
                        // the definitions down to the struct itself. Same compilation only: a definition
                        // is a bare name relative to its own package.
                        HashSet<string> followedDefinitions = [typeDefinition];

                        // The struct of another assembly the definitions end at (`type D C`, `type C lib.B`), when they do.
                        string? foreignDefinition = null;

                        // The Go methods of the type m_value holds: they are not this type's.
                        HashSet<string>? wrappedMethods = null;
                        ITypeSymbol? wrappedSymbol = null;

                        while (underlyingStruct is not null && underlyingCompilation == context.Compilation &&
                               StructTypeTemplate.InheritedStructDefinition(underlyingStruct) is { } nextDefinition &&
                               followedDefinitions.Add(nextDefinition))
                        {
                            (StructDeclarationSyntax? nextStruct, Compilation? nextCompilation) = context.GetStructDeclaration(nextDefinition);

                            if (wrappedMethods is null)
                            {
                                SemanticModel wrappedModel = context.Compilation.GetSemanticModel(underlyingStruct.SyntaxTree);
                                wrappedMethods = DeclaredGoMethodNames(wrappedModel, underlyingStruct);
                                wrappedSymbol = wrappedModel.GetDeclaredSymbol(underlyingStruct) as ITypeSymbol;
                            }

                            if (nextStruct is null && context.FindUnderlyingStructSymbol(nextDefinition) is null)
                                break;

                            // The next definition is written in THIS wrapper's own type parameters
                            // (`type A[T any] B[T]`), so its arguments are read with this hop's in their place.
                            typeArguments = TypeArgumentSubstitution.TypeArguments(
                                TypeArgumentSubstitution.Substitute(nextDefinition, TypeArgumentSubstitution.TypeParameters(underlyingStruct), typeArguments));

                            (underlyingStruct, underlyingCompilation) = (nextStruct, nextCompilation);

                            if (nextStruct is null)
                                foreignDefinition = nextDefinition;
                        }

                        // Captured for the W3a wrapper-scaffolding fix below — the SAME symbol
                        // GetForeignStructMembers already resolves in the `else if` arm, needed again
                        // once execution is past that arm's own scope. Null under the ordinary
                        // same-compilation path (underlyingStruct is not null then instead).
                        INamedTypeSymbol? foreignUnderlyingSymbol = null;

                        if (underlyingStruct is not null && underlyingCompilation is not null)
                        {
                            List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> members =
                                Instantiated(underlyingStruct.GetStructMembers(underlyingCompilation, false), TypeArgumentSubstitution.TypeParameters(underlyingStruct));

                            // Only forward + go mutable when the underlying actually contributes fields.
                            // An empty result (e.g. a named type over an array-typed named struct whose
                            // members are generated, not declared) keeps the plain readonly wrapper — no ripple.
                            if (members.Count > 0)
                            {
                                forwardedMembers = members;
                                mutableValue = true;

                                // A twin field of the struct m_value holds DIRECTLY is forwarded through its storage
                                // (TwinFields.RefTo), read at the instantiation's types like the members. Over a chain
                                // of definitions, m_value is the next wrapper, whose own forward is a ref already. Same
                                // compilation only: over a struct in a CompilationReference (GenTests, the IDE) the storage
                                // is internal to the other assembly, so the forward reads the by-value property by name,
                                // CS8156 if reached (pinned by GenTests DefinedOverTwinFieldForwardTests).
                                if (followedDefinitions.Count == 1 && underlyingCompilation == context.Compilation)
                                {
                                    string[] structParameters = TypeArgumentSubstitution.TypeParameters(underlyingStruct);

                                    forwardedTwins = TwinFields.Of(underlyingStruct, underlyingCompilation.GetSemanticModel(underlyingStruct.SyntaxTree))
                                        .ToDictionary(
                                            twin => twin.Key,
                                            twin => (structParameters.Length == 0 ? twin.Value.door : TypeArgumentSubstitution.Substitute(twin.Value.door, structParameters, typeArguments), twin.Value.storage),
                                            StringComparer.Ordinal);
                                }
                                // The underlying's EMBEDS and its PROMOTED fields (`type D S`, S embedding T and *U:
                                // `&d.T`, `d.n`, `&d.hits`). The promoted surface is GENERATED by the underlying's own
                                // StructTypeTemplate, so ask that template for it rather than re-deriving Go's rules.
                                // Same compilation only: a referenced compilation's template would resolve its embeds
                                // against this one.
                                foreach ((_, string memberName, _, bool isEmbedded, _) in underlyingStruct.GetStructMembers(underlyingCompilation, true))
                                {
                                    if (isEmbedded)
                                        embedMembers.Add(memberName);
                                }

                                if (embedMembers.Count > 0 && underlyingCompilation == context.Compilation)
                                {
                                    (promotedAccessors, promotedReferences) = PromotedFieldSurface(context, underlyingStruct, packageNamespace, packageName, typeArguments);
                                    wrappedMethods ??= DeclaredGoMethodNames(context.Compilation.GetSemanticModel(underlyingStruct.SyntaxTree), underlyingStruct);
                                }
                            }
                            else
                            {
                                // A defined type over an ARRAY-backed [GoType] wrapper — `type pallocBits
                                // pageBits` where `type pageBits [8]uint64` — is len()'d / indexed directly
                                // in Go, which needs IArray on THIS wrapper (golib `len(IArray)`, CS1503
                                // otherwise; runtime mpallocbits.go). The chain can run more than one hop
                                // deep (pallocBits's OWN [GoType] spells "pageBits", a plain name, not the
                                // array literal — only pageBits's carries that), so the walk is recursive,
                                // not a single read. Detect it from wherever the chain bottoms out at a
                                // `[N]elem` definition (never a `[]` slice) and implement IArray<elem> as
                                // a view over m_value (IArrayViewTypeTemplate).
                                underlyingArrayElem = ResolveArrayElementType(context, typeDefinition, []);

                                if (underlyingArrayElem is not null)
                                {
                                    // The view's ref accessor must ensure the underlying's lazily-
                                    // allocated backing lands on THIS wrapper's own m_value (a
                                    // readonly field would force a defensive copy and lose writes).
                                    mutableValue = true;

                                    // The loop above stopped at the wrapper of the array itself, so every wrapper of
                                    // the chain is generated here and has the conversions the next one goes through.
                                    convertsFromArray = underlyingCompilation == context.Compilation &&
                                        GetGoTypeDefinition(underlyingStruct)?.StartsWith("[") == true;
                                }
                            }
                        }
                        else if (context.FindUnderlyingStructSymbol(foreignDefinition ?? typeDefinition) is { } underlyingSymbol)
                        {
                            // The underlying struct's SOURCE is not in this compilation — the normal
                            // shape in a real MSBuild build, where a <ProjectReference> arrives as
                            // compiled METADATA and the referenced-compilations walk above finds
                            // nothing. Resolve it by SYMBOL instead: a defined type over a FOREIGN
                            // struct exposes that struct's fields in Go exactly as a same-package one
                            // does (`type index Index` in a white-box _test.go reading `x.sa`;
                            // `type P otherpkg.Point` reading `p.X`), so it needs the same forwarding.
                            List<(string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic)> members =
                                Instantiated(StructDeclarationSyntaxExtensions.GetForeignStructMembers(underlyingSymbol, context.Compilation), TypeArgumentSubstitution.TypeParameters(underlyingSymbol));

                            if (members.Count > 0)
                            {
                                forwardedMembers = members;
                                mutableValue = true;

                                // The underlying's embeds, which reflect's field-box table names beside its plain fields. A
                                // promoted accessor is a property like an embed among the members above, and is no field.
                                embedMembers.UnionWith(underlyingSymbol.GetMembers().OfType<IFieldSymbol>()
                                    .Where(field => !field.IsStatic && MemberMarkers.IsGoEmbedded(field))
                                    .Select(field => EscapeCsKeyword(field.Name)));

                                // Metadata already carries the underlying's generated promoted ACCESSORS (they are
                                // among the members above); its field-box REFERENCES are statics, which the member
                                // read skips, so forward them by the signature the underlying declares.
                                string[] foreignTypeParameters = TypeArgumentSubstitution.TypeParameters(underlyingSymbol);

                                promotedReferences = StructDeclarationSyntaxExtensions.GetForeignFieldReferences(underlyingSymbol, context.Compilation)
                                    .Select(reference => (TypeArgumentSubstitution.Substitute(reference.typeName, foreignTypeParameters, typeArguments), reference.referenceName, reference.scope, reference.returnsBox))
                                    .ToList();

                                // A promoted field that a method of the type hides there has its reference alone
                                // (InheritedTypeTemplate.PromotedForwards). The method is not this type's: the field is.
                                promotedAccessors = StructDeclarationSyntaxExtensions.GetForeignHiddenFieldReferences(underlyingSymbol, context.Compilation)
                                    .Select(reference => (TypeArgumentSubstitution.Substitute(reference.typeName, foreignTypeParameters, typeArguments), EscapeCsKeyword(reference.referenceName.Substring(AddressPrefix.Length)), reference.scope))
                                    .ToList();

                                // So is one that a method of the type in the middle hides (`type D C`, C with the method).
                                if (wrappedMethods is null)
                                {
                                    wrappedMethods = new(promotedAccessors.Select(accessor => accessor.accessorName.TrimStart('@')), StringComparer.Ordinal);
                                }
                                else
                                {
                                    bool hidden((string typeName, string memberName, bool isReferenceType, bool isProperty, bool isPublic) member) =>
                                        wrappedMethods.Contains(member.memberName.TrimStart('@')) && promotedReferences.Any(reference => reference.referenceName == $"{AddressPrefix}{GetUnsanitizedIdentifier(member.memberName)}");

                                    promotedAccessors.AddRange(members.Where(hidden).Select(member => (member.typeName, member.memberName, member.isPublic ? "public" : "internal")));
                                    forwardedMembers = members.Where(member => !hidden(member)).ToList();
                                }
                            }
                            else
                            {
                                // The METADATA twin of the array-backed-wrapper walk above (same chain,
                                // same runtime example — a `-tests` wrapper's underlying-of-underlying can
                                // cross the assembly seam at either hop, so the recursive walk tries both
                                // source and metadata resolution at every step regardless of which one
                                // resolved THIS hop).
                                underlyingArrayElem = ResolveArrayElementType(context, typeDefinition, []);

                                if (underlyingArrayElem is not null)
                                {
                                    mutableValue = true;

                                    // The other package's wrapper converts to and from its array, so this one can go through it.
                                    convertsFromArray = ConvertsFromArray(underlyingSymbol);
                                }
                            }

                            foreignUnderlyingSymbol = underlyingSymbol;
                        }

                        // W3a wrapper-scaffolding fix (docs/phase4/DESIGN-w3a-wrapper-scaffolding.md,
                        // ruled 2026-08-30). The wrapper's OWN constructor/.Value/conversion operators
                        // reference the WRAPPED type directly (TypeName), independent of whether the
                        // WRAPPER itself (ObjectName) is public — a public MSpan wrapping an unexported
                        // mspan still needs an internal constructor/`.Value`, exactly the
                        // ForwardedMembers question one level up (see InheritedTypeTemplate.MemberScope).
                        //
                        // Scoped to a TEST-FILE-declared wrapper specifically (checked via the emitted
                        // C# file's own path — every `-tests` emission preserves the "_test" suffix,
                        // `export_test.go` -> `export_test.cs`, with no new stamping mechanism needed).
                        // An UNSCOPED first attempt at this fix downgraded ORDINARY PRODUCTION wrapper
                        // operators too (measured: unsafe_package.ArbitraryType, internal/goarch's
                        // ArchFamilyType both newly failed CS0558) — production conversion is one
                        // coordinated pass where a wrapper and its underlying are emitted together, so
                        // nothing there needs this question asked; only the `-tests` bridge case, where
                        // the wrapper's underlying can come from a separately-converted assembly with
                        // its own accessibility, does.
                        bool isTestFileDeclaration = syntaxTree.FilePath.EndsWith("_test.cs", StringComparison.OrdinalIgnoreCase);

                        // Two sources for the underlying's own symbol, matching the two resolution
                        // arms above: same-compilation source (measured: NOT what fires for runtime's
                        // whitebox-reference wrappers — production is a referenced assembly there, so
                        // underlyingStruct/underlyingCompilation are null) or the foreign/metadata
                        // symbol GetForeignStructMembers already resolved. Either answers the same
                        // question; only one is ever non-null for a given wrapper.
                        ITypeSymbol? underlyingStructSymbol = !isTestFileDeclaration ? null :
                            foreignDefinition is not null ? wrappedSymbol :
                            underlyingStruct is not null && underlyingCompilation is not null
                                ? underlyingCompilation.GetSemanticModel(underlyingStruct.SyntaxTree).GetDeclaredSymbol(underlyingStruct) as ITypeSymbol
                                : foreignUnderlyingSymbol;
                        bool wrappedTypeIsPublic = underlyingStructSymbol is null || StructDeclarationSyntaxExtensions.IsMemberTypePublic(underlyingStructSymbol);

                        generatedSource = new InheritedTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            ObjectName = identifier,
                            Scope = scope,
                            ReadOnlyValue = !mutableValue,
                            TypeName = typeName,
                            TargetTypeName = typeName,
                            TypeClass = NamedUnderlyingTypeClass(typeDefinition),
                            ForwardedStructMembers = forwardedMembers,
                            ForwardedTwins = forwardedTwins is { Count: > 0 } ? forwardedTwins : null,
                            EmbedMembers = embedMembers,
                            // Another package's struct is metadata, where a readonly instance field is one of these.
                            ReadOnlyZeroSizeMembers = underlyingStruct is not null ? underlyingStruct.GetReadOnlyExplicitLayoutMembers() :
                                foreignUnderlyingSymbol is not null ? StructDeclarationSyntaxExtensions.GetReadOnlyInstanceFields(foreignUnderlyingSymbol) : [],
                            PromotedFieldAccessors = promotedAccessors,
                            PromotedFieldReferences = promotedReferences,
                            WrappedGoMethodNames = wrappedMethods ?? new(StringComparer.Ordinal),
                            GoNameMembers = underlyingStruct is not null ? underlyingStruct.GetGoNameMembers() :
                                foreignUnderlyingSymbol is not null ? StructDeclarationSyntaxExtensions.GetGoNameMembers(foreignUnderlyingSymbol) : [],
                            StructEquality = forwardedMembers is { Count: > 0 },
                            UnderlyingArrayElementType = underlyingArrayElem,
                            ConvertsFromUnderlyingArray = convertsFromArray,
                            ValueClone = valueCloneFields.Length > 0,
                            WrappedTypeIsPublic = wrappedTypeIsPublic,
                            // A type defined over a named array (IArrayViewTypeTemplate) reads the Go method set too: until
                            // R7 this kind passed none, so even its claimed Assign stayed public (NamedSliceArrayClaimedMemberTests).
                            GoMethodNames = GoMethodNames(semanticModel, targetSyntax),
                            DeclaredGoMethodNames = DeclaredGoMethodNames(semanticModel, targetSyntax),
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        break;

                    case StructDeclarationSyntax:
                        throw new NotSupportedException($"Unsupported [{AttributeName}] definition \"{typeDefinition}\" on struct \"{identifier}\".");

                    case InterfaceDeclarationSyntax interfaceDeclaration:
                        string[]? operatorConstraints = null;

                        if (!string.IsNullOrWhiteSpace(typeDefinition))
                        {
                            string[] keys = typeDefinition.Split([';'], StringSplitOptions.RemoveEmptyEntries);

                            foreach (string key in keys)
                            {
                                string[] parts = key.Split(["="], StringSplitOptions.RemoveEmptyEntries);

                                if (parts.Length > 1 && parts[0].Trim().Equals("operators", StringComparison.OrdinalIgnoreCase))
                                    operatorConstraints = parts[1].Split([','], StringSplitOptions.RemoveEmptyEntries).Select(part => part.Trim()).ToArray();
                            }
                        }

                        usingStatements = usingStatements.Append("using System.Numerics;").ToArray();

                        // A CONSTRAINT interface (operators=…) exists to carry C# operator constraints, so
                        // it has no Go method set a runtime shell could satisfy — and an interface with no
                        // methods is satisfied by every value nominally already.
                        //
                        // A GENERIC interface takes shells too: an assertion's target is always a CLOSED
                        // instantiation (`x.(Source[int])` is `_<Source<nint>>`), so the binder closes the
                        // shells over the target's own type arguments (AdapterBinder). Without them an
                        // assertion to an instantiated generic interface read false whenever no cast had
                        // recorded the pair (behavioral GenericIfaceAssert). It still takes no assert
                        // overload: `_<T>` has one explicit type argument (see InterfaceTypeTemplate).
                        //
                        // The "dyn" key is NOT read here: an anonymous interface takes exactly the same
                        // shells a named one does. The key once selected a second renderer — the ᴛAs
                        // conversion methods and their Δ wrapper — which is retired now that dyn rides
                        // on the shells, so the ONLY remaining reader of "dyn" is the runtime's
                        // Type.IsDynamicType (struct-to-struct dynamic conversion), and it reads the
                        // [GoType] attribute directly rather than going through here.
                        bool shellEligible = operatorConstraints is null;
                        bool genericInterface = interfaceDeclaration.TypeParameterList is { Parameters.Count: > 0 };

                        MethodInfo[] interfaceMethods = shellEligible ?
                            interfaceDeclaration.GetInterfaceMethods(context) :
                            [];

                        generatedSource = new InterfaceTypeTemplate
                        {
                            PackageNamespace = packageNamespace,
                            EmitGoTypeAttribute = emitGoTypeAttribute,
                            GoTypeDefinition = typeDefinition,
                            PackageName = packageName,
                            Scope = scope,
                            InterfaceName = identifier,
                            OperatorConstraints = operatorConstraints ?? [],
                            Methods = interfaceMethods,
                            // A member declared with a ref-kind modifier cannot be re-declared
                            // faithfully from the recorded parameter types, so an interface carrying
                            // one gets no shell rather than one that fails to implement it (CS0535).
                            EmitShells = shellEligible && interfaceMethods.Length > 0 &&
                                interfaceMethods.All(method => method.IsSignatureRenderable),
                            ShellTypeParameters = genericInterface ?
                                interfaceDeclaration.TypeParameterList!.Parameters.Select(parameter => parameter.Identifier.Text).ToArray() :
                                [],
                            ShellConstraintClauses = genericInterface ? ShellConstraints(interfaceDeclaration, semanticModel) : "",
                            EmitAssertOverload = shellEligible && !genericInterface,
                            UsingStatements = usingStatements
                        }
                        .Generate();

                        // The template reopens <pkg>_package_asserts for each such interface (InterfaceTypeTemplate's
                        // HasAssertOverload); its one hiding attribute is declared once per package, below.
                        if (shellEligible && !genericInterface && scope is "public" or "internal")
                            assertHosts.Add((packageNamespace, packageName));

                        break;

                    default:
                        // A declaration kind this generator does not generate for costs that type only.
                        // It threw, and a throwing generator contributes nothing: every other type in the
                        // compilation lost its generated members with it. An ERROR, not a skip: a type
                        // missing its generated members (constructors, operators, the forwarders golib
                        // reads a method set from) could otherwise leave a green build wrong at run time.
                        context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, attributeLocation,
                            $"[{AttributeName}] on {targetSyntax.GetType().Name} \"{identifier}\"", "the TypeGenerator generates for structs and interfaces only; a defined pointer type is a struct"));
                        continue;
                }

                // Trim: the type's Go methods stay visible to golib's method-set scan while it can be boxed (MethodSetKeep).
                generatedSource = MethodSetKeep.OnToString(generatedSource, semanticModel.GetDeclaredSymbol(targetSyntax) as INamedTypeSymbol);

                // Add the source code to the compilation
                context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{identifier}.g.cs")), generatedSource);

                if (semanticModel.GetDeclaredSymbol(targetSyntax) is { } generatedType && registeredTypes.Add(generatedType))
                {
                    if (!registrations.TryGetValue((packageNamespace, packageName), out List<(string typeOf, string members)>? entries))
                        registrations[(packageNamespace, packageName)] = entries = [];

                    entries.Add((OpenGenericName(identifier), RegistryMembersFor(targetSyntax, typeDefinition)));

                    // A generic value type's Go methods, closed over its own type parameters for golib (MethodSource).
                    if (MethodSource.Source(packageNamespace, generatedType as INamedTypeSymbol, generatedSource) is { } methodSource)
                        context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{identifier}.MethodSource.g.cs")), methodSource);

                    // A value type's exported Go methods as compiled delegates, reached only through reflect's method paths (MethodSet).
                    if (MethodSet.Source(packageNamespace, generatedType as INamedTypeSymbol, context.Compilation, generatedSource) is { } methodSet)
                        context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{identifier}.MethodSet.g.cs")), methodSet);
                }
            }
        }

        // The structs nothing is generated for: a hand-written mirror of a kernel or Windows record, a handle, a key. A
        // pointer to one is golib's ж<T>, which reads the fields of T, and a trimmed Native AOT program had lost those of
        // internal/syscall/unix's SiginfoChild: every os/exec start on Linux ended the program.
        foreach (TypeDeclarationSyntax packageStruct in goTypeFinder.PackageStructs)
        {
            if (context.Compilation.GetSemanticModel(packageStruct.SyntaxTree).GetDeclaredSymbol(packageStruct) is not INamedTypeSymbol structSymbol || !registeredTypes.Add(structSymbol))
                continue;

            string packageClassName = packageStruct.GetParentClassName();
            (string, string) packageKey = (packageStruct.GetNamespaceName(), packageClassName[..^PackageSuffix.Length]);

            if (!registrations.TryGetValue(packageKey, out List<(string typeOf, string members)>? entries))
                registrations[packageKey] = entries = [];

            string typeParameters = structSymbol.TypeParameters.Length == 0 ? "" : $"<{new string(',', structSymbol.TypeParameters.Length - 1)}>";
            entries.Add(($"{packageStruct.Identifier.Text}{typeParameters}", "StructMembers"));
        }

        EmitGoTypeRegistrations(context, emittedHintNames, registrations);
        EmitGoZeroFactories(context, emittedHintNames, goZeroFactories);
        EmitAssertHostAttributes(context, emittedHintNames, assertHosts);
    }

    // GO2CS0023's severity. An interface outside its package class builds and answers every assertion false, a struct that
    // declares fields does not build there, and nothing builds outside a namespace: an error. A struct with no fields, or a
    // type with a definition ("num:nint", "[]nint", "map[...]"), builds there and runs as a plain value, so it is a warning
    // and is generated as before.
    private static bool LosesMembersOutsidePackageClass(BaseTypeDeclarationSyntax declaration, List<AttributeSyntax> attributes, SemanticModel semanticModel)
    {
        if (declaration is InterfaceDeclarationSyntax || declaration.GetNamespaceName().Length == 0)
            return true;

        if (attributes.Any(attribute => !string.IsNullOrWhiteSpace(GetTypeDefinition(attribute))))
            return false;

        return semanticModel.GetDeclaredSymbol(declaration) is INamedTypeSymbol type &&
            type.GetMembers().OfType<IFieldSymbol>().Any(field => !field.IsStatic && !field.IsImplicitlyDeclared);
    }

    // <pkg>_package_asserts is plumbing (docs/PublicSurface.md, tier 2): every interface's template reopens it, and
    // EditorBrowsable is not AllowMultiple, so the attribute that hides its name is declared here, once per package.
    private static void EmitAssertHostAttributes(GeneratorExecutionContext context, HashSet<string> emittedHintNames, HashSet<(string packageNamespace, string packageName)> assertHosts)
    {
        foreach ((string packageNamespace, string packageName) in assertHosts)
        {
            string source =
                $"{AutoGeneratedHeader}\r\n\r\n" +
                $"namespace {packageNamespace};\r\n\r\n" +
                $"[{HiddenAttribute}]\r\n" +
                $"public static partial class {packageName}{PackageSuffix}_asserts\r\n" +
                "{\r\n" +
                "}\r\n";

            context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageName}{PackageSuffix}_asserts.g.cs")), source);
        }
    }

    // The trimming registry (docs/PLAN-golib-full-trim.md, stage 2): ONE empty module initializer per package class,
    // carrying a [DynamicDependency] per Go type this generator generated for and per other struct of the package class,
    // with the members golib reflects over
    // (golib's GoTypeRegistry). Both trimmers keep a kept method's dynamic dependencies, and a module initializer is
    // always kept, so a full trim keeps every Go type's fields, constructors and the rest; nothing runs at load. An
    // attribute on the TYPE does not do this (measured: Native AOT ignores it for golib's flow). It sits inside the
    // package class so `typeof` reaches a private Go type. golib suppresses its reflection warnings on the strength of
    // this list, so GenTests' GoTypeRegistrationTests fails when a generated-for type is missing from it.
    private static void EmitGoTypeRegistrations(GeneratorExecutionContext context, HashSet<string> emittedHintNames, Dictionary<(string packageNamespace, string packageName), List<(string typeOf, string members)>> registrations)
    {
        foreach (KeyValuePair<(string packageNamespace, string packageName), List<(string typeOf, string members)>> registration in registrations)
        {
            (string packageNamespace, string packageName) = registration.Key;

            string dependencies = string.Join("", registration.Value.Select(entry =>
                $"    [global::System.Diagnostics.CodeAnalysis.DynamicDependency(global::go.GoTypeRegistry.{entry.members}, typeof({entry.typeOf}))]\r\n"));

            string source =
                $"{AutoGeneratedHeader}\r\n\r\n" +
                "#nullable enable annotations\r\n\r\n" +
                $"namespace {packageNamespace};\r\n\r\n" +
                $"public static partial class {packageName}{PackageSuffix}\r\n" +
                "{\r\n" +
                "    // Registers this package's Go types for trimming (golib's GoTypeRegistry): nothing executes.\r\n" +
                "    [global::System.Runtime.CompilerServices.ModuleInitializer]\r\n" +
                dependencies +
                $"    internal static void {TempVarMarker}RegisterGoTypes() {{ }}\r\n" +
                "}\r\n";

            context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageName}{PackageSuffix}.GoTypeRegistry.g.cs")), source);
        }
    }

    // The Go zero factories of a package class's needy structs (StructTypeTemplate.GoZeroFactoryType), registered by ONE
    // method its module initializer defers to golib's first constructed zero that finds no factory (DeferredRegistration).
    private static void EmitGoZeroFactories(GeneratorExecutionContext context, HashSet<string> emittedHintNames, Dictionary<(string packageNamespace, string packageName), List<string>> goZeroFactories)
    {
        foreach (KeyValuePair<(string packageNamespace, string packageName), List<string>> package in goZeroFactories)
        {
            (string packageNamespace, string packageName) = package.Key;

            string factories = string.Join("", package.Value.Distinct().OrderBy(name => name, StringComparer.Ordinal).Select(name =>
                $"        global::go.GoZeroFactory<{name}>.Create = static () => new {name}();\r\n"));

            string source =
                $"{AutoGeneratedHeader}\r\n\r\n" +
                "#nullable enable\r\n\r\n" +
                $"namespace {packageNamespace};\r\n\r\n" +
                $"public static partial class {packageName}{PackageSuffix}\r\n" +
                "{\r\n" +
                DeferredRegistration.Initializer("ZeroFactories", "GoZeroFactories") +
                $"    private static void {TempVarMarker}RegisterGoZeroFactories()\r\n" +
                "    {\r\n" +
                factories +
                "    }\r\n" +
                "}\r\n";

            context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageName}{PackageSuffix}.GoZeroFactories.g.cs")), source);
        }
    }

    // `Pair<T>` names its definition as `Pair<>`, `Map<K, V>` as `Map<,>`: typeof of an open generic.
    private static string OpenGenericName(string identifier)
    {
        int open = identifier.IndexOf('<');

        return open < 0 ? identifier : $"{identifier[..open]}<{new string(',', identifier.Count(c => c == ','))}>";
    }

    // Which of golib's GoTypeRegistry member sets a generated-for type is registered with: an interface's methods; a
    // plain struct's fields, constructors and properties (the struct template's case); a wrapper's, which adds its
    // public methods (a nil-equality operator, NilInstance), for every other definition.
    private static string RegistryMembersFor(BaseTypeDeclarationSyntax targetSyntax, string typeDefinition) => targetSyntax switch
    {
        InterfaceDeclarationSyntax => "InterfaceMembers",
        StructDeclarationSyntax when string.IsNullOrWhiteSpace(typeDefinition) || typeDefinition.Equals("dyn") => "StructMembers",
        _ => "WrapperMembers"
    };

    // Reads the field names out of the converter's [GoValueClone("f1", "f2")] stamp — the fields a
    // Go by-value copy of this struct must DEEP-copy (see GoValueCloneAttribute). Matched by syntax
    // name, like every other attribute this generator reads; the converter emits it unqualified.
    //
    // Scanned over EVERY partial declaration of the type, not just the [GoType] one this generator
    // was handed: the converter writes the stamp on the package_info.cs accessibility record so the
    // mainline declaration reads like the Go original, and a hand-owned conversion — which gets no
    // such record — keeps it inline. C# unions a partial type's attributes, so both are the same
    // stamp on the same type.
    // The construction expression for ONE element of a named fixed-size array's lazy backing, or null
    // when `default(element)` is already the element's Go zero value (nearly always — 57 of the 59
    // named array wrappers in the corpus, measured).
    //
    // Two element shapes are not, and each is answered by whichever half of the toolchain HAS the
    // fact — which is the whole reason this is split rather than spelled once:
    //
    //   - a nested UNNAMED array (`type nn [2][3]int`). The inner length reaches C# nowhere: the
    //     GoType descriptor is `[2]array<nint>`, and `array<T>` carries its length in the INSTANCE,
    //     never in the type, so neither this generator nor golib can recover the 3. Only the
    //     converter knows it, and it hands it over as `[GoArrayDims(2, 3)]` — the SAME cargo (and
    //     the same outermost-first meaning) it already stamps on a parameter or field whose array
    //     length would otherwise be lost to the reflection bridge. Dimension 0 is the wrapper's own
    //     length; the element factory is built from the rest.
    //
    //   - a STRUCT whose zero value needs construction (`type semTable [251]struct{ root semaRoot;
    //     pad [40]byte }`), where `default` skips the generated constructor that runs the `pad =
    //     new(40)` initializer. Here the CONVERTER needs no cargo at all, because this generator
    //     already owns the predicate — and owns the half the converter could not supply anyway: a
    //     cross-ASSEMBLY element resolves by metadata symbol rather than syntax, which is what
    //     `bcache.cacheTable`'s `atomic.Pointer<…>` element (declared in sync/atomic) requires.
    //     `new E(nil)` is the same NilType construction a needy struct FIELD already takes, and
    //     StructTypeNeedsConstruction only answers true for a type that actually exposes that
    //     constructor.
    //
    // A NAMED array element needs nothing: its own wrapper allocates its own backing lazily, by
    // exactly the property this expression feeds. That is measured, not assumed — `type no [2]ni`
    // over `type ni [3]int` prints correctly at master while `[2][3]int` does not.
    private static string? ArrayElementZeroFactory(GeneratorExecutionContext context, BaseTypeDeclarationSyntax targetSyntax, SemanticModel semanticModel, string elementTypeName, Dictionary<string, bool> needsConstructionCache)
    {
        // A POINTER element is nil, whatever the type it points at needs, and the question below would be asked of that
        // type: `type nodes [3]*node` over a node with an array field was given `new ж<node>(nil)` (CS0144).
        if (GeneratorExecutionContextExtensions.GetUnderlyingTypeName(elementTypeName) != elementTypeName)
            return null;

        long[] dims = GetGoArrayDims(targetSyntax, semanticModel);

        // dims[0] is this array's own length; anything beyond it describes the ELEMENT.
        if (dims.Length > 1)
            return RenderArrayDimsFactory(dims, 1);

        return ElementNeedsConstruction(context, elementTypeName, needsConstructionCache) ?
            $"new {elementTypeName}(nil)" :
            null;
    }

    // The predicate, asked with the element name in BOTH the spellings it can arrive in.
    //
    // A struct FIELD reaches StructTypeNeedsConstruction already fully rooted, because
    // GetStructMembers produces `global::go.…` names. A `[GoType("[N]E")]` descriptor's element does
    // not: it is package-alias-qualified (`sync.atomic_package.Pointer<cacheEntry<K, V>>`), which is
    // not a CLR name at all — every converted package class lives under the `go` namespace. Asking
    // with that spelling alone made every CROSS-ASSEMBLY element answer false, and answer it
    // SILENTLY: the wrapper simply kept its bare-length backing, which is the exact state this change
    // exists to remove. Measured on `bcache.cacheTable` — the generated backing came back
    // `new array<sync.atomic_package.Pointer<cacheEntry<K, V>>>(1021)` with no factory — and the axis
    // was then isolated on a two-arm probe as CROSS-ASSEMBLY rather than generic, because a
    // cross-package NON-generic needy element declined identically. The corpus's own control says the
    // symbol path is not at fault: `math/rand/v2`'s ChaCha8 constructs its cross-package
    // `chacha8rand.State` field today, and it does so from a rooted name.
    //
    // FindUnderlyingStructSymbol already documents and performs this normalization for the same
    // reason one hop over, so the retry goes through it rather than re-deriving the rooting rule.
    // The EMISSION keeps the descriptor's own spelling either way: that is the name `array<E>` is
    // already written with in the generated file, so it is the name that resolves there.
    private static bool ElementNeedsConstruction(GeneratorExecutionContext context, string elementTypeName, Dictionary<string, bool> cache)
    {
        if (StructTypeTemplate.NeedsConstruction(context, elementTypeName, cache))
            return true;

        string? rooted = context.FindUnderlyingStructSymbol(elementTypeName)
            ?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

        return rooted is not null &&
               !string.Equals(rooted, elementTypeName, StringComparison.Ordinal) &&
               StructTypeTemplate.NeedsConstruction(context, rooted, cache);
    }

    // `new(3)` / `new(3, static () => new(4))` — target-typed against golib's
    // `array<T>(int length[, Func<T> elementFactory])`, the same argument list the converter's
    // arrayLengthArgs renders for the sites IT can spell.
    //
    // A dimension that does not fit an `int` yields NO factory rather than a wrong one. Go's
    // pointer-to-unbounded-array idiom (`*[1<<50 - 1]byte`, runtime/vdso_linux) puts such a length in
    // the type system deliberately, and no such array is allocatable on either runtime — so declining
    // leaves today's behaviour exactly where it is instead of emitting a literal that would not bind.
    private static string? RenderArrayDimsFactory(long[] dims, int index)
    {
        if (index >= dims.Length)
            return null;

        long dimension = dims[index];

        if (dimension < 0 || dimension > int.MaxValue)
            return null;

        string? inner = RenderArrayDimsFactory(dims, index + 1);

        return inner is null ?
            $"new({dimension})" :
            $"new({dimension}, static () => {inner})";
    }

    // Whether the converter stamped a named slice or channel type [GoTwinValue]: its own value closes a struct cycle .NET
    // cannot load, so the wrapper stores it as its layout twin (InheritedTypeTemplate.TwinValue).
    private static bool HasTwinValueStamp(BaseTypeDeclarationSyntax targetSyntax, SemanticModel semanticModel)
    {
        foreach (BaseTypeDeclarationSyntax declaration in GetPartialDeclarations(targetSyntax, semanticModel))
        {
            foreach (AttributeListSyntax attributeList in declaration.AttributeLists)
            {
                foreach (AttributeSyntax attribute in attributeList.Attributes)
                {
                    if (GetSimpleName(attribute.Name.ToString()) is "GoTwinValue" or "GoTwinValueAttribute")
                        return true;
                }
            }
        }

        return false;
    }

    // The array dims cargo on a type declaration, outermost first, or empty when absent: the converter's
    // `/*[2][3]*/` comment before the declaration's modifiers (read by MemberMarkers.DimsOf, the one
    // parser; MemberRecordGenerator re-emits it as [GoArrayDims] on a generated partial for golib), or a
    // hand-written `[GoArrayDims(...)]`. Mirrors GetValueCloneFields' shape: the cargo can sit on any of the
    // type's partial declarations, and the converter writes it on the one carrying [GoType].
    private static long[] GetGoArrayDims(BaseTypeDeclarationSyntax targetSyntax, SemanticModel semanticModel)
    {
        foreach (BaseTypeDeclarationSyntax declaration in GetPartialDeclarations(targetSyntax, semanticModel))
        {
            if (MemberMarkers.DimsOf(declaration) is { } commented)
                return commented;

            foreach (AttributeListSyntax attributeList in declaration.AttributeLists)
            {
                foreach (AttributeSyntax attribute in attributeList.Attributes)
                {
                    string attributeName = GetSimpleName(attribute.Name.ToString());

                    if (attributeName != ArrayDimsAttributeName && attributeName != $"{ArrayDimsAttributeName}Attribute")
                        continue;

                    List<long> dims = [];

                    foreach ((string _, string value) in attribute.GetArgumentValues())
                    {
                        // Any argument that is not a plain integer literal abandons the whole stamp:
                        // a partially read dims list would describe an array shape that does not
                        // exist, which is worse than the length-zero backing this exists to fix.
                        if (!long.TryParse(value.Trim().TrimEnd('L', 'l'), out long dim))
                            return [];

                        dims.Add(dim);
                    }

                    return dims.ToArray();
                }
            }
        }

        return [];
    }

    // A hand-owned partial of a [GoType] struct that declares its OWN `Equals(T)` takes over the
    // struct's equality: the generated memberwise `Equals(T)` and `GetHashCode` step aside (the
    // operators and `Equals(object)` still route through it). The memberwise form sees only the
    // fields of the converted declaration, so it cannot compare state a hand-own keeps beside them
    // -- reflect.Value's datum lives in its [GoReflectCompanion] fields, which left every two Values
    // of one type equal. Opt-in by declaration, so no other struct's equality can move: declaring
    // `Equals(T)` beside the generated one was a duplicate-member error until now.
    private static bool DeclaresOwnEquality(INamedTypeSymbol? structSymbol)
    {
        if (structSymbol is null)
            return false;

        return structSymbol.GetMembers("Equals").OfType<IMethodSymbol>().Any(method =>
            !method.IsImplicitlyDeclared && method.Parameters.Length == 1 &&
            SymbolEqualityComparer.Default.Equals(method.Parameters[0].Type, structSymbol));
    }

    // The type definition a [GoType] attribute carries as its first constructor argument, or empty for a
    // plain [GoType].
    internal static string GetTypeDefinition(AttributeSyntax attribute)
    {
        (string _, string value)[] arguments = attribute.GetArgumentValues();

        if (arguments.Length == 0)
            return string.Empty;

        string value = arguments[0].value;

        return !string.IsNullOrWhiteSpace(value) && value.Length > 2 ? value[1..^1].Trim() : string.Empty;
    }

    // The clone-listed fields of a GENERIC struct whose type is one of its type parameters (`V T` in Box[T]): such a field
    // has no Clone() of its own to call, and is copied through golib's GoValueAssign, which clones exactly the type
    // arguments that own array storage.
    private static HashSet<string> GetTypeParameterFields(string[] valueCloneFields, INamedTypeSymbol? structSymbol)
    {
        HashSet<string> fields = [];

        if (structSymbol is null || structSymbol.TypeParameters.Length == 0)
            return fields;

        foreach (string fieldName in valueCloneFields)
        {
            // The attribute carries the C# spelling (`@base` for Go's `base`); the symbol's name is the bare identifier.
            string memberName = fieldName.StartsWith("@") ? fieldName.Substring(1) : fieldName;

            if (structSymbol.GetMembers(memberName).OfType<IFieldSymbol>().FirstOrDefault() is { Type: ITypeParameterSymbol })
                fields.Add(fieldName);
        }

        return fields;
    }

    private static string[] GetValueCloneFields(BaseTypeDeclarationSyntax targetSyntax, SemanticModel semanticModel)
    {
        foreach (BaseTypeDeclarationSyntax declaration in GetPartialDeclarations(targetSyntax, semanticModel))
        {
            foreach (AttributeListSyntax attributeList in declaration.AttributeLists)
            {
                foreach (AttributeSyntax attribute in attributeList.Attributes)
                {
                    string attributeName = GetSimpleName(attribute.Name.ToString());

                    if (attributeName != ValueCloneAttributeName && attributeName != $"{ValueCloneAttributeName}Attribute")
                        continue;

                    return attribute.GetArgumentValues()
                        .Select(argument => argument.value.Trim())
                        .Where(value => value.Length > 2 && value[0] == '"' && value[value.Length - 1] == '"')
                        .Select(value => value[1..^1])
                        .ToArray();
                }
            }
        }

        return [];
    }

    // Every declaration that makes up the (partial) type, starting with the one the syntax receiver
    // matched. A type whose symbol cannot be resolved yields just that declaration, which is what
    // this generator read before the accessibility record existed to carry attributes.
    private static IEnumerable<BaseTypeDeclarationSyntax> GetPartialDeclarations(BaseTypeDeclarationSyntax targetSyntax, SemanticModel semanticModel)
    {
        yield return targetSyntax;

        if (semanticModel.GetDeclaredSymbol(targetSyntax) is not INamedTypeSymbol typeSymbol)
            yield break;

        foreach (SyntaxReference reference in typeSymbol.DeclaringSyntaxReferences)
        {
            if (reference.GetSyntax() is not BaseTypeDeclarationSyntax declaration)
                continue;

            // Skip the one already yielded. Identity is tree + span: a SyntaxReference materializes
            // its node on demand, so reference equality is not guaranteed to hold against the node
            // the receiver matched.
            if (declaration.SyntaxTree == targetSyntax.SyntaxTree && declaration.Span == targetSyntax.Span)
                continue;

            yield return declaration;
        }
    }

    // The InheritedTypeTemplate's KIND arms key on these TypeClass values, which the kind arms above set
    // themselves. The named-underlying arm passes the underlying's NAME instead, and that name is
    // load-bearing (`type MyBool bool` reaches the "bool" ToString arm), so it passes through, except
    // where a user type merely SHARES a kind's name: mapstructure's tests declare `type MapCopy Map`
    // over a struct named Map, which took the Map template (IDictionary over a struct). Such a name
    // is re-keyed so no kind arm matches it, leaving the plain named-wrapper template it belongs to.
    private static readonly HashSet<string> TemplateKindTypeClasses = ["Array", "Slice", "Map", "Channel", "Pointer", "Numeric"];

    private static string NamedUnderlyingTypeClass(string underlyingName) =>
        TemplateKindTypeClasses.Contains(underlyingName) ? $"named {underlyingName}" : underlyingName;

    internal static (string keyTypeName, string valueTypeName) SplitMapTypes(string typeDefinition)
    {
        string mapTypes = typeDefinition[4..^1];
        int depth = 0;

        for (int i = 0; i < mapTypes.Length; i++)
        {
            char ch = mapTypes[i];

            switch (ch)
            {
                // A directional channel's comment (`/*<-*/channel<T>`) holds a `<` that opens nothing.
                case '/' when string.CompareOrdinal(mapTypes, i, "/*", 0, 2) == 0 && mapTypes.IndexOf("*/", i + 2, System.StringComparison.Ordinal) is var end and > 0:
                    i = end + 1;
                    break;
                case '<':
                case '[':
                case '(':
                    depth++;
                    break;
                case '>':
                case ']':
                case ')':
                    if (depth > 0)
                        depth--;
                    break;
                case ',' when depth == 0:
                    return (mapTypes[..i].Trim(), mapTypes[(i + 1)..].Trim());
            }
        }

        return (mapTypes.Trim(), string.Empty);
    }

    // The MAP twin of ResolveSliceElementType: walks a defined-type-over-defined-type chain to its
    // `map[K]V` bottom and returns K and V, or null once the chain reaches anything else. A hop's SOURCE is
    // read only in this compilation: its definition is a bare name relative to its own package. A hop
    // reached as METADATA, another package's named map, is read from the map surface its own package's
    // pass declared on it instead (ForeignMapTypes). A hop over an INSTANTIATED generic map
    // (`type IDict Dict[string, int]`) reads the generic declaration's definition at the instantiation's
    // types (InstantiateDefinition), never in the declaration's own type parameters, which bind nothing here.
    private static (string keyTypeName, string valueTypeName)? ResolveMapTypes(GeneratorExecutionContext context, string typeName, HashSet<string> seen)
    {
        if (!seen.Add(typeName))
            return null;

        (StructDeclarationSyntax? structDecl, Compilation? structCompilation) = context.GetStructDeclaration(typeName);

        if (structDecl is null)
            return ForeignMapTypes(context, typeName);

        if (structCompilation != context.Compilation || GetGoTypeDefinition(structDecl) is not { } definition)
            return null;

        if (definition.StartsWith("map["))
        {
            (string keyTypeName, string valueTypeName) = SplitMapTypes(definition);
            return (InstantiateDefinition(keyTypeName, structDecl, typeName), InstantiateDefinition(valueTypeName, structDecl, typeName));
        }

        // Another named hop (`type A B`, `type B C`, `type C map[K]V`); anything else ends the walk.
        return definition.StartsWith("[") || definition.StartsWith("chan ") || definition.Contains('(') ?
            null : ResolveMapTypes(context, InstantiateDefinition(definition, structDecl, typeName), seen);
    }

    // The key and value of another package's named map, reached as compiled METADATA. Its own package's
    // TypeGenerator pass gave it the map template, the one template that declares IMap<K, V>, so K and V
    // are read as symbols and written fully qualified: they bind here however the other package spells
    // them. A generic map's K and V are its own type parameters, so they take the arguments typeName gives
    // them. Null (the plain named-base wrapper, as before) for anything else: a type of this compilation, or
    // a type that is not a named map.
    private static (string keyTypeName, string valueTypeName)? ForeignMapTypes(GeneratorExecutionContext context, string typeName)
    {
        if (context.FindUnderlyingStructSymbol(typeName) is not { } symbol ||
            SymbolEqualityComparer.Default.Equals(symbol.ContainingAssembly, context.Compilation.Assembly))
            return null;

        INamedTypeSymbol? map = symbol.Interfaces.FirstOrDefault(face =>
            face is { Name: "IMap", Arity: 2, ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } });

        return map is null ? null :
            (InstantiateDefinition(map.TypeArguments[0].ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), symbol, typeName),
             InstantiateDefinition(map.TypeArguments[1].ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), symbol, typeName));
    }

    // The CHANNEL twin of ResolveMapTypes: walks a defined-type-over-defined-type chain to its `chan T` bottom and
    // returns T with what the bottom declares beside it, its direction (a [GoChanDir] argument list, "" for a
    // two-way channel) and the lengths of an array element; null once the chain reaches anything else. A hop's
    // SOURCE is read only in this compilation, and another package's defined channel from its metadata
    // (ForeignChannelType), as the other two walks do.
    private static (string Element, string Direction, long[]? ElementDims)? ResolveChannelType(GeneratorExecutionContext context, string typeName, HashSet<string> seen)
    {
        if (!seen.Add(typeName))
            return null;

        (StructDeclarationSyntax? structDecl, Compilation? structCompilation) = context.GetStructDeclaration(typeName);

        if (structDecl is null)
            return ForeignChannelType(context, typeName);

        if (structCompilation != context.Compilation || GetGoTypeDefinition(structDecl) is not { } definition)
            return null;

        if (definition.StartsWith("chan "))
        {
            // The direction rides the definition comment, or, for a definition written as an attribute, a [GoChanDir].
            Common.NormalizeChanDefinition(structDecl.GetDefinitionComment(), out string direction);

            if (direction.Length == 0)
            {
                direction = structDecl.AttributeLists.SelectMany(list => list.Attributes)
                    .FirstOrDefault(attribute => GetSimpleName(attribute.Name.ToString()) is "GoChanDir" or "GoChanDirAttribute")
                    ?.ArgumentList?.Arguments.ToString() ?? "";
            }

            return (InstantiateDefinition(definition[5..].Trim(), structDecl, typeName), direction, MemberMarkers.DimsOf(structDecl));
        }

        // Another named hop (`type A B`, `type B C`, `type C chan T`); anything else ends the walk.
        return definition.StartsWith("[") || definition.StartsWith("map[") || definition.Contains('(') ?
            null : ResolveChannelType(context, InstantiateDefinition(definition, structDecl, typeName), seen);
    }

    // The element, direction and element lengths of another package's defined channel, reached as compiled METADATA. Its
    // own package's TypeGenerator pass gave it the channel template, the one template that declares IChannel<T>, and
    // stamped the other two as [GoChanDir] and [GoArrayDims]. Null (the plain named-base wrapper, as before) for
    // anything else: a type of this compilation, or a type that is not a defined channel.
    private static (string Element, string Direction, long[]? ElementDims)? ForeignChannelType(GeneratorExecutionContext context, string typeName)
    {
        if (context.FindUnderlyingStructSymbol(typeName) is not { } symbol ||
            SymbolEqualityComparer.Default.Equals(symbol.ContainingAssembly, context.Compilation.Assembly))
            return null;

        INamedTypeSymbol? channel = symbol.Interfaces.FirstOrDefault(face =>
            face is { Name: "IChannel", Arity: 1, ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } });

        if (channel is null)
            return null;

        object?[] stamped(string attributeName) => symbol.GetAttributes()
            .FirstOrDefault(attribute => attribute.AttributeClass?.Name == attributeName)?.ConstructorArguments
            .SelectMany(argument => argument.Kind == TypedConstantKind.Array ? argument.Values.Select(value => value.Value) : [argument.Value])
            .ToArray() ?? [];

        object?[] dims = stamped("GoArrayDimsAttribute");

        return (InstantiateDefinition(channel.TypeArguments[0].ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), symbol, typeName),
                string.Join(", ", stamped("GoChanDirAttribute").Select(value => $"(GoChanDir){value}")),
                dims.Length == 0 ? null : dims.Select(value => System.Convert.ToInt64(value)).ToArray());
    }

    // A type spelling read from a generic declaration, written in the declaration's own type parameters, at
    // the types the instantiation typeName gives them: `T` of `List<T>` read through `List<nint>` is `nint`.
    // Unchanged for a declaration that is not generic.
    private static string InstantiateDefinition(string definition, StructDeclarationSyntax declaration, string typeName) =>
        TypeArgumentSubstitution.Substitute(definition, TypeArgumentSubstitution.TypeParameters(declaration), TypeArgumentSubstitution.TypeArguments(typeName));

    // The same for a declaration reached as a symbol.
    private static string InstantiateDefinition(string definition, INamedTypeSymbol declaration, string typeName) =>
        TypeArgumentSubstitution.Substitute(definition, TypeArgumentSubstitution.TypeParameters(declaration), TypeArgumentSubstitution.TypeArguments(typeName));

    // Whether a defined type's named base is public, for the conversions to and from it: the base is this
    // compilation's source, or another package's metadata (ForeignMapTypes).
    private static bool NamedBaseIsPublic(GeneratorExecutionContext context, string typeDefinition) =>
        (context.GetStructDeclaration(typeDefinition) is (StructDeclarationSyntax baseDeclaration, Compilation baseCompilation) ?
            baseCompilation.GetSemanticModel(baseDeclaration.SyntaxTree).GetDeclaredSymbol(baseDeclaration) as ITypeSymbol :
            context.FindUnderlyingStructSymbol(typeDefinition)) is { } baseSymbol &&
        StructDeclarationSyntaxExtensions.IsMemberTypePublic(baseSymbol);

    private static string QualifySourceAliasReferences(string typeName, SyntaxTree syntaxTree, SemanticModel semanticModel, SyntaxNode site)
    {
        if (string.IsNullOrWhiteSpace(typeName))
            return typeName;

        string result = typeName;

        foreach (UsingDirectiveSyntax directive in syntaxTree.GetRoot().DescendantNodes().OfType<UsingDirectiveSyntax>())
        {
            if (directive is not { Alias: not null, Name: not null } || !directive.GlobalKeyword.IsKind(Microsoft.CodeAnalysis.CSharp.SyntaxKind.None))
                continue;

            string alias = directive.Alias.Name.Identifier.Text;

            if (result.IndexOf($"{alias}.", StringComparison.Ordinal) < 0)
                continue;

            ISymbol? symbol = semanticModel.GetSymbolInfo(directive.Name).Symbol;
            string target = symbol?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? directive.Name.ToString();

            // Two descriptor conventions coexist: the SOURCE-ALIAS form ("CrossPkgLib.Ticks",
            // the map key/value emitter) that this substitution resolves, and the NAMESPACE-
            // QUALIFIED form ("io.fs_package.FileInfo", the slice/array element and defined-
            // over-selector emitters) that must pass through untouched. They are told apart by
            // the segment AFTER the leading identifier: a real alias maps to a package CLASS,
            // so the next segment is a TYPE name — a "_package"-suffixed next segment means the
            // leading identifier is a namespace segment that merely COLLIDES with a file alias
            // (net/http's fs.go aliases `io` while `[]io.fs_package.FileInfo` roots io/fs), and
            // substituting it mangles the reference (CS0426 ×48). The negative lookahead skips
            // exactly those occurrences.
            result = Regex.Replace(result, $@"(^|[<,\s\(\[]){Regex.Escape(alias)}\.(?![^.<>,\s\(\)\[\]]*{Regex.Escape(PackageSuffix)}\.)", $"$1{target}.");
        }

        return GlobalQualify(QualifyOtherPackageClassNames(result, semanticModel, site));
    }

    // A bare name in a definition comment: not after a `.`, `::` or another name character, and not followed by `.` or `::`.
    private static readonly Regex s_bareTypeNameRegex = new(@"(?<![\p{L}\p{N}_.:@])@?[\p{L}_][\p{L}\p{N}_]*(?![\p{L}\p{N}_]|\s*[.:])", RegexOptions.Compiled);

    // Spells in full each bare name in an element, key, value or pointee that binds to a type of ANOTHER Go package
    // class. The definition comment spells a name as the declaring file sees it, and the generated part reaches it
    // through usings alone: an internal test file's class is not its production class, so a production type arrives
    // through package_test_info.cs's `global using static <pkg>_package`, at the same level as the converted csproj's
    // `global using System;` and `System.Numerics` (and this part's own System.Collections usings) -- a name both
    // declare, shopspring/decimal's `type DecimalSlice []Decimal`, was CS0104 at every mention. A dot import reaches
    // another package's class the same way. A name nested in the declaring class binds by nesting, which no using
    // can tie, so it stays as written, as do builtins and aliases (neither is nested in a package class) and the
    // declaration's own type parameters: the lookup runs at the declaration's first token, where they are not yet in
    // scope, so `Stack<T> /*[]T*/` over a package that declares a type T would otherwise name that type. At the
    // declaration both usings are in scope, so the lookup can answer with both: the package class's type is the one Go
    // means. A generic name is looked up at the number of type arguments it is written with: `List<nint>` over a
    // production `type List[T any]` ties with System.Collections.Generic's. GenTests: TestClassSystemNameElementTests.
    private static string QualifyOtherPackageClassNames(string typeName, SemanticModel semanticModel, SyntaxNode site)
    {
        if (semanticModel.GetDeclaredSymbol(site) is not INamedTypeSymbol { ContainingType: { } declaringClass } declared)
            return typeName;

        return s_bareTypeNameRegex.Replace(typeName, match =>
        {
            if (declared.TypeParameters.Any(parameter => parameter.Name == match.Value.TrimStart('@')))
                return match.Value;

            int arity = TypeArgumentCount(typeName, match.Index + match.Length);

            INamedTypeSymbol[] candidates = semanticModel.LookupNamespacesAndTypes(site.SpanStart, name: match.Value.TrimStart('@'))
                .OfType<INamedTypeSymbol>()
                .Where(type => type.Arity == arity)
                .ToArray();

            if (candidates.Any(type => SymbolEqualityComparer.Default.Equals(type.ContainingType, declaringClass)))
                return match.Value;

            INamedTypeSymbol[] packageTypes = candidates
                .Where(type => type.ContainingType?.Name.EndsWith(PackageSuffix, StringComparison.Ordinal) == true)
                .ToArray();

            return packageTypes.Length == 1 ? packageTypes[0].ToDisplayString(s_fullNameWithoutArguments) : match.Value;
        });
    }

    private static readonly SymbolDisplayFormat s_fullNameWithoutArguments = SymbolDisplayFormat.FullyQualifiedFormat.WithGenericsOptions(SymbolDisplayGenericsOptions.None);

    // The type arguments of the name that ends at end: the top-level commas plus one of a `<…>` that opens there, or 0. A
    // channel's arrow (`chan<- T`) opens none.
    private static int TypeArgumentCount(string typeName, int end)
    {
        bool opensList(int index) => typeName[index] == '<' && (index + 1 == typeName.Length || typeName[index + 1] != '-');

        if (end >= typeName.Length || !opensList(end))
            return 0;

        int count = 1;
        int depth = 0;

        for (int i = end; i < typeName.Length; i++)
        {
            char letter = typeName[i];

            if (letter is '(' or '[' || opensList(i))
                depth++;
            else if (letter is '>' or ')' or ']' && --depth == 0)
                break;
            else if (letter == ',' && depth == 1)
                count++;
        }

        return count;
    }

    // Walks a defined-type-over-defined-type chain to its ARRAY-backed bottom, recursively — Go
    // permits arbitrary depth (`type pallocBits pageBits`, `type pageBits [8]uint64`: pallocBits's
    // OWN [GoType] spells the plain name "pageBits", not an array literal; only pageBits's does,
    // one hop further), so a single GetGoTypeDefinition read only ever sees whichever hop it was
    // pointed at. Each hop tries SOURCE resolution first, then METADATA — the whitebox `-tests`
    // bridge can cross the assembly seam at any point in the chain, independent of where an
    // earlier or later hop resolved. Returns the array's ELEMENT type, or null once the chain
    // bottoms out at something else (a struct with real fields, an interface, a slice, an
    // unresolvable name) before ever reaching a `[N]elem` definition. `seen` guards against a
    // malformed cycle looping forever; Go itself forbids one, same posture as the embed walk above.
    // Each hop's definition is read at the instantiation's types (InstantiateDefinition).
    private static string? ResolveArrayElementType(GeneratorExecutionContext context, string typeName, HashSet<string> seen)
    {
        if (!seen.Add(typeName))
            return null;

        // Another package's array type: its definition is a bare name relative to its own package (`[2]Item`).
        if (ForeignWrapElementType(context, typeName, "IGoArrayStorage") is { } foreignElement)
            return foreignElement;

        INamedTypeSymbol? containingType = null;
        string? definition;
        (StructDeclarationSyntax? structDecl, Compilation? structCompilation) = context.GetStructDeclaration(typeName);

        if (structDecl is not null)
        {
            definition = GetGoTypeDefinition(structDecl);
            containingType = (structCompilation?.GetSemanticModel(structDecl.SyntaxTree).GetDeclaredSymbol(structDecl) as INamedTypeSymbol)?.ContainingType;
        }
        else if (context.FindUnderlyingStructSymbol(typeName) is { } symbol)
        {
            definition = GetGoTypeDefinition(symbol);
            containingType = symbol.ContainingType;
        }
        else
            return null;

        if (definition is null)
            return null;

        if (definition.StartsWith("[") && !definition.StartsWith("[]"))
        {
            int closeBracket = definition.IndexOf(']');
            return closeBracket > 0 && closeBracket < definition.Length - 1 ? Instantiated(definition[(closeBracket + 1)..].Trim()) : null;
        }

        // A BARE name (no `.` at all) is Go's own same-package convention — `type pallocBits
        // pageBits` needs no `runtime_package.` prefix because pageBits lives in the identical
        // package, so its [GoType] spells just "pageBits". Neither GetStructDeclaration nor
        // FindUnderlyingStructSymbol's "go.-rooted" retry reaches that far — the retry only
        // restores a missing `go.` ROOT, not an entirely missing PACKAGE segment — so a bare
        // recursion target is qualified with the CURRENT hop's own containing package before the
        // next lookup, reusing the exact qualified form that already resolves everywhere else.
        // Only the name counts: a type argument (`Arr<lib_package.Point>`) carries its own qualification.
        definition = Instantiated(definition);

        if (!definition.Split('<')[0].Contains('.') && containingType is not null)
            definition = $"{containingType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}.{definition}";

        return ResolveArrayElementType(context, definition, seen);

        string Instantiated(string text) => structDecl is not null ? InstantiateDefinition(text, structDecl, typeName) :
            context.FindUnderlyingStructSymbol(typeName) is { } generic ? InstantiateDefinition(text, generic, typeName) : text;
    }

    // The SLICE twin of ResolveArrayElementType: walks a defined-type-over-defined-type chain to its
    // `[]elem` bottom and returns elem, or null once the chain reaches anything else. A hop's SOURCE is
    // read only in this compilation: its definition is a bare name relative to its own package, and an
    // element spelled in another package's terms would not bind in this one. A hop reached as METADATA
    // (another package's named slice, `type entrySort colltab.ContractTrieSet` in x/text's collate/build)
    // is read from the slice surface its own package's pass declared on it instead (ForeignSliceElementType).
    // Each hop's definition is read at the instantiation's types (`type IList List[int]`), as the map walk's is.
    private static string? ResolveSliceElementType(GeneratorExecutionContext context, string typeName, HashSet<string> seen)
    {
        if (!seen.Add(typeName))
            return null;

        (StructDeclarationSyntax? structDecl, Compilation? structCompilation) = context.GetStructDeclaration(typeName);

        if (structDecl is null)
            return ForeignWrapElementType(context, typeName, "ISliceWrap");

        if (structCompilation != context.Compilation || GetGoTypeDefinition(structDecl) is not { } definition)
            return null;

        if (definition.StartsWith("[]"))
            return InstantiateDefinition(definition[2..].Trim(), structDecl, typeName);

        // Another named hop (`type A B`, `type B C`, `type C []T`); anything else ends the walk.
        return definition.StartsWith("[") || definition.StartsWith("map[") || definition.StartsWith("chan ") || definition.Contains('(') ?
            null : ResolveSliceElementType(context, InstantiateDefinition(definition, structDecl, typeName), seen);
    }

    // The element of another package's named slice or array, reached as compiled METADATA. Its own package's
    // TypeGenerator pass gave it the template of its kind, whose wrap interface (ISliceWrap<Self, E>,
    // IGoArrayStorage<Self, E>) no other kind declares, so E is read as a symbol and written fully qualified: it
    // binds here however the other package spells it. A generic type's E is written in its own type parameters, so it
    // takes the arguments typeName gives them. Null (the plain named-base wrapper, as before) for anything else: a
    // type of this compilation, or a type of another kind.
    private static string? ForeignWrapElementType(GeneratorExecutionContext context, string typeName, string wrapName)
    {
        if (context.FindUnderlyingStructSymbol(typeName) is not { } symbol ||
            SymbolEqualityComparer.Default.Equals(symbol.ContainingAssembly, context.Compilation.Assembly))
            return null;

        INamedTypeSymbol? wrap = symbol.AllInterfaces.FirstOrDefault(face =>
            face.Name == wrapName && face.Arity == 2 && face.ContainingNamespace is { } space && IsGolibNamespace(space) &&
            SymbolEqualityComparer.Default.Equals(face.TypeArguments[0], symbol));

        return wrap is null ? null :
            InstantiateDefinition(wrap.TypeArguments[1].ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), symbol, typeName);

        // `go` holds ISliceWrap and `go.golib` holds IGoArrayStorage.
        static bool IsGolibNamespace(INamespaceSymbol space) =>
            space is { Name: "go", ContainingNamespace.IsGlobalNamespace: true } or
                { Name: "golib", ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } };
    }

    // Whether a wrapper of another package has the conversion from golib's `array<T>`.
    private static bool ConvertsFromArray(INamedTypeSymbol wrapper) =>
        wrapper.GetMembers(WellKnownMemberNames.ImplicitConversionName).OfType<IMethodSymbol>().Any(conversion =>
            conversion.Parameters is [{ Type: INamedTypeSymbol { Name: "array", Arity: 1, ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } } }]);

    // Reads a struct declaration's own [GoType("…")] definition string (first constructor argument,
    // quotes stripped) — used to inspect the UNDERLYING type of a defined-over-defined chain
    // (`type pallocBits pageBits`: pageBits' definition is "[8]uint64"). Null when the struct has no
    // GoType attribute or no argument.
    private static string? GetGoTypeDefinition(StructDeclarationSyntax structDeclaration)
    {
        string? definition = structDeclaration.GetGoTypeDefinitionText();

        return string.IsNullOrWhiteSpace(definition) ? null : definition;
    }

    // METADATA counterpart to the overload above: reads a foreign symbol's own [GoType] attribute
    // via Roslyn's symbol-level AttributeData rather than syntax (a real MSBuild build resolves a
    // cross-assembly underlying-of-underlying — e.g. `-tests` whitebox PallocBits -> pallocBits ->
    // pageBits, where pallocBits itself is only reachable as metadata — by symbol, never syntax).
    // AttributeData.ConstructorArguments already holds the resolved constant, unlike
    // AttributeSyntax's raw quoted token text, so no quote-stripping is needed here.
    //
    // A SOURCE symbol of a converted file carries its definition as a comment after its name (face lift
    // B/C, docs/PLAN-marker-comment-parity.md §5.3), and the [GoType("…")] its generated part re-emits is
    // not visible while this generator runs -- generators never see their own output. So with no attribute
    // argument the symbol's own declarations are read the way the syntax-side reader reads them. Without
    // this, MapValueContainsSelf stopped at a named wrapper with a comment definition and kept a
    // self-containing map inline (behavioral SelfContainingMapHolder: TypeLoadException on ViaNamed).
    private static string? GetGoTypeDefinition(ITypeSymbol typeSymbol)
    {
        string? value = typeSymbol.GetAttributes()
            .FirstOrDefault(attribute => attribute.AttributeClass?.Name is $"{AttributeName}Attribute" or AttributeName)
            ?.ConstructorArguments.FirstOrDefault().Value as string;

        if (string.IsNullOrWhiteSpace(value))
        {
            value = typeSymbol.OriginalDefinition.DeclaringSyntaxReferences
                .Select(reference => reference.GetSyntax())
                .OfType<BaseTypeDeclarationSyntax>()
                .Select(declaration => declaration.GetGoTypeDefinitionText())
                .FirstOrDefault(definition => !string.IsNullOrWhiteSpace(definition));
        }

        return string.IsNullOrWhiteSpace(value) ? null : value;
    }

    // The promoted field surface a same-compilation underlying struct's own StructTypeTemplate generates, for a defined
    // type over it to forward (InheritedTypeTemplate.PromotedForwards), spelled in that defined type's type arguments.
    // The template is built with exactly the inputs its promotion walk reads, and only that walk runs.
    private static (List<(string typeName, string accessorName, string scope)>, List<(string typeName, string referenceName, string scope, bool returnsBox)>) PromotedFieldSurface(
        GeneratorExecutionContext context, StructDeclarationSyntax underlyingStruct, string packageNamespace, string packageName, string[] typeArguments)
    {
        SemanticModel semanticModel = context.Compilation.GetSemanticModel(underlyingStruct.SyntaxTree);
        string structName = underlyingStruct.Identifier.Text;

        if (underlyingStruct.TypeParameterList is { Parameters.Count: > 0 } typeParameterList)
            structName += $"<{string.Join(", ", typeParameterList.Parameters.Select(parameter => parameter.Identifier.Text))}>";

        StructTypeTemplate underlying = new()
        {
            PackageNamespace = packageNamespace,
            PackageName = packageName,
            Context = context,
            StructName = structName,
            FullyQualifiedStructType = semanticModel.GetDeclaredSymbol(underlyingStruct)?.ToDisplayString() ?? structName,
            StructMembers = underlyingStruct.GetStructMembers(context.Compilation, true),
            ReadOnlyZeroSizeMembers = underlyingStruct.GetReadOnlyExplicitLayoutMembers(),
            GoNameMembers = underlyingStruct.GetGoNameMembers(),
            HasEqualityOperators = true
        };

        underlying.CollectPromotedFieldSurface();

        string[] typeParameters = TypeArgumentSubstitution.TypeParameters(underlyingStruct);

        string instantiated(string typeName) =>
            typeParameters.Length == 0 ? typeName : TypeArgumentSubstitution.Substitute(typeName, typeParameters, typeArguments);

        return (
            underlying.PromotedFieldAccessors.Select(accessor => (instantiated(accessor.typeName), accessor.accessorName, accessor.scope)).ToList(),
            underlying.PromotedFieldReferences.Select(reference => (instantiated(reference.typeName), reference.referenceName, reference.scope, reference.returnsBox)).ToList());
    }

    // The member names a wrapper type may not declare publicly: the Go methods declared on it, and its
    // own name. The converter emits each Go method as an extension method in the type's own package
    // class -- `this T` for a value receiver, `[GoRecv] this ref T` for a pointer receiver -- and C#
    // binds an applicable INSTANCE member before it considers extensions, so a public wrapper member of
    // the same name and shape would run in place of the Go method, silently. And a member may not share
    // its enclosing type's name (CS0542: `type Set[T comparable] map[T]struct{}` against the wrapper's
    // Set). The templates read this set to yield those names (InheritedTypeTemplate.GoMethodNames).
    private static HashSet<string> GoMethodNames(SemanticModel semanticModel, BaseTypeDeclarationSyntax declaration)
    {
        HashSet<string> names = DeclaredGoMethodNames(semanticModel, declaration);

        if (semanticModel.GetDeclaredSymbol(declaration) is INamedTypeSymbol { ContainingType: not null } self)
            names.Add(self.Name);

        return names;
    }

    // The Go methods declared on the type, WITHOUT its own name: GoMethodNames less the CS0542 claim. A struct wrapper
    // reads both: a field named like the TYPE is forwarded under the converter's marked spelling
    // (InheritedTypeTemplate.OwnNameForward), where a field named like a Go METHOD is shadowed and dropped.
    // The converter's forwarder of another package's unexported method is none of them ([GoPromotedFrom]): Go tells the
    // two names apart, so it hides no field of this package's (`struct{ outer; below }`, below with a field span).
    internal static HashSet<string> DeclaredGoMethodNames(SemanticModel semanticModel, BaseTypeDeclarationSyntax declaration)
    {
        HashSet<string> names = new(StringComparer.Ordinal);

        if (semanticModel.GetDeclaredSymbol(declaration) is not INamedTypeSymbol { ContainingType: { } packageClass } self)
            return names;

        foreach (IMethodSymbol method in GoMethodHosts.DeclaredMethods(packageClass, self))
        {
            if (method.IsExtensionMethod && method.Parameters.Length > 0 &&
                method.Parameters[0].Type is INamedTypeSymbol receiver &&
                SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, self.OriginalDefinition) &&
                !method.GetAttributes().Any(static attribute => attribute.AttributeClass?.Name == "GoPromotedFromAttribute"))
            {
                names.Add(method.Name);
            }
        }

        return names;
    }

    // Whether a named map's VALUE type contains the map wrapper itself BY VALUE -- the wrappers
    // InheritedTypeTemplate.HoldsMapInHolder must hold their map in a reference holder because .NET
    // cannot load them with it inline. The walk follows exactly the shapes measured to fail (.NET
    // 10.0.12, one type per process): the wrapper itself, a struct's instance fields, the type arguments
    // of golib's `array<T>`, `slice<T>` and `map<K,V>`, and a named [GoType] wrapper's own definition
    // (its fields are generated, so the definition is all this compilation can see of it). It stops at
    // everything else -- a class (`ж<T>`), an interface, a delegate, and golib's `channel<T>`, which is
    // a struct too but whose wrapper was measured to load. Over-approximating is safe (a holder only
    // costs one load per access); missing a shape is the crash, so a generic named wrapper's type
    // arguments are walked as well as its definition.
    private static bool MapValueContainsSelf(SemanticModel semanticModel, BaseTypeDeclarationSyntax declaration, string valueTypeName)
    {
        if (semanticModel.GetDeclaredSymbol(declaration) is not INamedTypeSymbol self)
            return false;

        ITypeSymbol? valueType = ResolveTypeAt(semanticModel, declaration.SpanStart, valueTypeName);

        return valueType is not null &&
               ReachesSelfByValue(semanticModel.Compilation, valueType, self.OriginalDefinition, new HashSet<ITypeSymbol>(SymbolEqualityComparer.Default));
    }

    private static bool ReachesSelfByValue(Compilation compilation, ITypeSymbol type, INamedTypeSymbol self, HashSet<ITypeSymbol> seen)
    {
        // A CLR array, pointer or type parameter holds no Go value inline.
        if (type is not INamedTypeSymbol named)
            return false;

        if (SymbolEqualityComparer.Default.Equals(named.OriginalDefinition, self))
            return true;

        if (named.TypeKind != TypeKind.Struct || !seen.Add(named))
            return false;

        // golib's own types sit directly in namespace `go`; a converted package's types are nested in
        // its `<name>_package` class.
        if (named.ContainingType is null)
        {
            return named.ContainingNamespace?.ToDisplayString() == "go" &&
                   named.Name is "array" or "slice" or "map" &&
                   named.TypeArguments.Any(argument => ReachesSelfByValue(compilation, argument, self, seen));
        }

        if (GetGoTypeDefinition(named) is { } definition && definition != "dyn")
        {
            return DefinitionReachesSelfByValue(compilation, named, definition, self, seen) ||
                   named.TypeArguments.Any(argument => ReachesSelfByValue(compilation, argument, self, seen));
        }

        return named.GetMembers()
            .OfType<IFieldSymbol>()
            .Where(field => !field.IsStatic)
            .Any(field => ReachesSelfByValue(compilation, field.Type, self, seen));
    }

    // A named wrapper's [GoType] definition, read as the Go type it spells: a map's key and value,
    // a slice's or fixed-size array's element, or the single type a defined type is over. A channel
    // stops the walk, as above.
    private static bool DefinitionReachesSelfByValue(Compilation compilation, INamedTypeSymbol wrapper, string definition, INamedTypeSymbol self, HashSet<ITypeSymbol> seen)
    {
        string[] parts;

        if (definition.StartsWith("map["))
        {
            (string keyTypeName, string valueTypeName) = SplitMapTypes(definition);
            parts = [keyTypeName, valueTypeName];
        }
        else if (definition.StartsWith("["))
        {
            int closeBracket = definition.IndexOf(']');
            parts = closeBracket > 0 ? [definition[(closeBracket + 1)..].Trim()] : [];
        }
        else if (definition.StartsWith("chan "))
        {
            return false;
        }
        else
        {
            parts = [definition];
        }

        if (wrapper.OriginalDefinition.DeclaringSyntaxReferences.FirstOrDefault()?.GetSyntax() is not { } site)
            return false;

        SemanticModel model = compilation.GetSemanticModel(site.SyntaxTree);

        return parts.Any(part => ResolveTypeAt(model, site.SpanStart, part) is { } partType &&
                                 ReachesSelfByValue(compilation, partType, self, seen));
    }

    private static ITypeSymbol? ResolveTypeAt(SemanticModel model, int position, string typeName)
    {
        if (string.IsNullOrWhiteSpace(typeName))
            return null;

        ITypeSymbol? type = model.GetSpeculativeTypeInfo(position, Microsoft.CodeAnalysis.CSharp.SyntaxFactory.ParseTypeName(typeName), SpeculativeBindingOption.BindAsTypeOrNamespace).Type;

        return type is null || type.TypeKind == TypeKind.Error ? null : type;
    }

    // Unions the two reasons a member cannot compare with C# `==` into the one set the template
    // consults. `null` is meaningful downstream — with no fallback set AND no whole-struct equality
    // constraint, the template emits a constant-false Equals — so an EMPTY interface-member set must
    // leave a null fallback null rather than turning it into an empty one.
    private static HashSet<string>? CombineEqualityFallbacks(HashSet<string>? fallbackMembers, HashSet<string> interfaceMembers)
    {
        if (interfaceMembers.Count == 0)
            return fallbackMembers;

        if (fallbackMembers is null)
            return interfaceMembers;

        fallbackMembers.UnionWith(interfaceMembers);
        return fallbackMembers;
    }

    // A generic interface's `where` clauses for its shells, which stand in a file of their own: by symbol, since the source text
    // names another package's constraint through that file's alias (`where V : arith.Vec<V, E>`), which the shells' file has not
    // (CS0246). A constraint that does not resolve here, one that another generator writes, keeps the text.
    private static string ShellConstraints(InterfaceDeclarationSyntax declaration, SemanticModel semanticModel)
    {
        ITypeParameterSymbol[] parameters = (semanticModel.GetDeclaredSymbol(declaration) as INamedTypeSymbol)?.TypeParameters.ToArray() ?? [];

        return parameters.SelectMany(parameter => parameter.ConstraintTypes).All(resolves) ?
            ImplementGenerator.GetGenericConstraintClause(parameters).TrimStart() :
            declaration.ConstraintClauses.ToString();

        static bool resolves(ITypeSymbol type) => type switch
        {
            IErrorTypeSymbol => false,
            INamedTypeSymbol named => named.TypeArguments.All(resolves),
            IArrayTypeSymbol array => resolves(array.ElementType),
            _ => true
        };
    }
}
