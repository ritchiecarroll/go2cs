// ImplementGenerator.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

//#define DEBUG_GENERATOR

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using System.Text;
using go2cs.Templates.InterfaceImpl;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

#if DEBUG_GENERATOR
using System.Diagnostics;
#endif

namespace go2cs;

[Generator]
public class ImplementGenerator : ISourceGenerator
{
    private const string Namespace = "go";
    private const string AttributeName = "GoImplement";
    private const string FullAttributeName = $"{Namespace}.{AttributeName}Attribute<TStruct, TInterface>";

    // The open-generic form (`GoImplement(typeof(sliceIter<>), typeof(Iter))`), read through the same intake: see GetImplementTypeArguments.
    private const string FullOpenGenericAttributeName = $"{Namespace}.{AttributeName}Attribute";

    // Renders a namespace for a `using` directive: no `global::`, keyword segments escaped
    // (`go.crypto.@internal`, not the invalid `go.crypto.internal`).
    private static readonly SymbolDisplayFormat s_namespaceUsingFormat = new(
        globalNamespaceStyle: SymbolDisplayGlobalNamespaceStyle.Omitted,
        typeQualificationStyle: SymbolDisplayTypeQualificationStyle.NameAndContainingTypesAndNamespaces,
        miscellaneousOptions: SymbolDisplayMiscellaneousOptions.EscapeKeywordIdentifiers);

    public void Initialize(GeneratorInitializationContext context)
    {
    #if DEBUG_GENERATOR
        if (!Debugger.IsAttached)
            Debugger.Launch();
    #endif

        // Register to find "GoImplementAttribute" on assembly attribute declarations
        context.RegisterForSyntaxNotifications(() => new AssemblyAttributeFinder(FullAttributeName, FullOpenGenericAttributeName));
    }

    public void Execute(GeneratorExecutionContext context)
    {
        if (context.SyntaxContextReceiver is not AssemblyAttributeFinder { HasAttributes: true } attributeFinder)
            return;

        // Roslyn hintNames are case-insensitive; Go type names differing only by case are legal
        // and common, so disambiguate like the other generators (a collision throws and suppresses
        // ALL interface implementations for the package).
        HashSet<string> emittedHintNames = new(StringComparer.OrdinalIgnoreCase);

        // Under the M:N twins a pointer adapter is partial: the twin generator adds its forwarders in a second part.
        string adapterPartialKeyword = context.AnalyzerConfigOptions.GlobalOptions.TryGetValue("build_property.GoTwins", out string? twins) &&
                                       string.Equals(twins, "true", StringComparison.OrdinalIgnoreCase) ? "partial " : "";

        // The pointer adapters of each package class that register with golib's AdapterRegistry (EmitAdapterRegistrations).
        Dictionary<(string packageNamespace, string packageName), List<string>> adapterRegistrations = new();

        // A (struct, interface) pair can carry Pointer and Promoted on SEPARATE attribute
        // instances (the converter records the ж-form and the embed-promotion independently);
        // the pointer-adapter emission needs to know the pair is promoted, so pre-index.
        HashSet<string> promotedPairs = new(StringComparer.Ordinal);

        // The interfaces of one simple name that one struct promotes, by struct and simple name. The class of promoted
        // methods is named from the interface's simple name, so a struct that embeds two of one name takes a qualified
        // name for each: grpc's `syscallConn` embeds net.Conn and, through an alias, syscall.Conn (CS0101).
        Dictionary<string, HashSet<string>> promotedSimpleNames = new(StringComparer.Ordinal);

        // Emit ONE value-form implementation per (struct, interface) pair: the converter can
        // record the same pair both plain AND Promoted (archive/tar's lifted anon struct got
        // a promotion record from its interface embed and a plain record from the conversion
        // site) — the second partial re-emitted the comparison operators (CS0111 ×8). The
        // promotedPairs pre-index already folds the Promoted flag into the first emission.
        HashSet<string> emittedValuePairs = new(StringComparer.Ordinal);

        // Emit each explicit interface MEMBER once per struct across its partial-struct impls.
        // A type implementing both an interface AND a super-interface that EMBEDS it (File :
        // io.Closer, mime/multipart's sectionReadCloser) would emit the inherited member's
        // explicit impl (io_package.Closer.Close()) in BOTH the io.Closer partial and the File
        // partial → CS0111/CS8646. The earlier partial's explicit impl already satisfies the
        // member for the whole struct, so later partials skip it. Keyed by (struct, member) and
        // scoped to the partial-struct path — adapter classes (structNameжInterfaceName) are
        // distinct per interface and must keep their full method set, so they do not consult it.
        HashSet<string> emittedPartialMembers = new(StringComparer.Ordinal);

        // The same for the method set entries of the members a promoted interface has.
        HashSet<string> emittedPromotedEntries = new(StringComparer.Ordinal);

        // The classes of promoted methods of each GENERIC struct that hold a method source (EmitPromotedMethodSources).
        Dictionary<INamedTypeSymbol, (string packageNamespace, List<string> hosts)> promotedMethodSources = new(SymbolEqualityComparer.Default);
        Dictionary<INamedTypeSymbol, (string packageNamespace, List<(string interfaceName, string adapterName)> adapters)> pointerAdapterSources = new(SymbolEqualityComparer.Default);

        // The POINTER-form sibling: two records can name one interface, by its own name and by another package's alias of
        // it (`type Tty = tty.Tty`: gocui's colorSchemeTty in lazygit), and a second adapter is the same class (CS0102).
        HashSet<string> emittedPointerPairs = new(StringComparer.Ordinal);

        // A GENERIC struct is recorded once per INSTANTIATION (nistCurve<ж<P224Point>>,
        // nistCurve<ж<P384Point>>, …) but generates ONE generic adapter over the struct's OPEN
        // form (nistCurveжCurve<Point>). All those closed records collapse to the same open
        // (struct, interface) pair here, so emit the class only for the first — a second would
        // redeclare it (CS0102). Keyed by the open definition + interface.
        HashSet<string> emittedGenericPointerAdapters = new(StringComparer.Ordinal);

        // The VALUE-form sibling of the set above, and it exists for a sharper reason than
        // tidiness: a partial declaration can only extend the OPEN generic definition. Emitting
        // the CONSTRUCTED form (`partial struct G<IntPtr>`, from Go's `var dummy I = G[int]{}`)
        // makes C# read `IntPtr` as a type-PARAMETER NAME, which disagrees with the converter's
        // `partial struct G<T>` (CS0264) and then spills every generated member — operators,
        // Equals, the explicit impl — into the containing STATIC package class
        // (CS0715/CS0708/CS0563). Keyed by the open definition + interface, so `G[int]` and
        // `G[G[int]]` collapse to the one partial that serves every instantiation — which is
        // also what Go means: a method on a generic type is declared for all of them.
        HashSet<string> emittedGenericValueImpls = new(StringComparer.Ordinal);

        HashSet<string> emittedInterfaceAdapters = new(StringComparer.Ordinal);

        // The unexported methods of other packages this assembly's types have by promotion, and the accessors that call them.
        ForeignPromotions foreignPromotions = new(context);

        foreach ((AttributeSyntax attributeSyntax, GeneratorSyntaxContext syntaxContext, _, _) in attributeFinder.TargetAttributes)
        {
            (string name, string value)[] arguments = attributeSyntax.GetArgumentValues();

            if (!bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Promoted")).value?.Trim() ?? "false"))
                continue;

            (ITypeSymbol? structType, ITypeSymbol? interfaceType) = attributeSyntax.GetImplementTypeArguments(syntaxContext);

            if (structType is not null && interfaceType is not null)
            {
                promotedPairs.Add($"{structType.ToDisplayString()}|{interfaceType.ToDisplayString()}");

                string simpleNameKey = $"{structType.ToDisplayString()}|{interfaceType.Name}";

                if (!promotedSimpleNames.TryGetValue(simpleNameKey, out HashSet<string>? sameName))
                    promotedSimpleNames[simpleNameKey] = sameName = new HashSet<string>(StringComparer.Ordinal);

                sameName.Add(interfaceType.ToDisplayString());
            }
        }

        // A pointer adapter is named "[<pkg>_]<structSimple>ж<ifaceSimple>". The STRUCT side is
        // package-qualified when foreign, but the INTERFACE side composes from its bare simple
        // name — ambiguous as soon as one struct adapts to two interfaces sharing a simple name.
        // compress/flate does: its own `Reader` and `io.Reader`, both reached from *bufio.Reader
        // and *bytes.Reader in its tests, composed one class TWICE (CS0102 + CS0111 + CS8646).
        // Collect the names more than one interface maps to, so the composition below can qualify
        // just those. COLLISION-CONDITIONAL by design: unconditional qualification would rename
        // 644 adapters across 3,688 construction sites, and the production corpus has no
        // collisions at all. Keep the rule in sync with the converter's adapterNameCollisions.go,
        // which resolves the matching cast-site references from these same records.
        Dictionary<string, HashSet<string>> adapterNameGroups = new(StringComparer.Ordinal);

        // The pointer pairs this compilation records, kept so the composition below can name an
        // adapter OTHER than the one the main loop is generating — see localPointerAdapterNames.
        List<(ITypeSymbol Struct, ITypeSymbol Interface, string PackageClass, bool Production)> pointerPairs = [];

        // THE PASS SEPARATION. How many members of each collision group carry the PRODUCTION facet
        // — the records the converter stamped as it seeded a recompile-model test assembly from the
        // production half's package_info.cs. Counted, not merely flagged, because the rule turns on
        // the count: see KeepsProductionAdapterName. Empty for every production compilation and both
        // reference test models, where no record carries the facet at all.
        Dictionary<string, int> productionFacetCounts = new(StringComparer.Ordinal);

        // THE TWO AXES PAST THE PACKAGE NAME. A group's members are told apart by their package NAMES
        // only, and two packages can share one: github.com/google/s2a-go's root converts the v1 and the
        // v2 common_go_proto's Identity_Uid, each to its own package's isIdentity_IdentityOneof, so both
        // the struct side and the interface side compose common_go_proto_ twice (CS0102). A group with
        // more than one distinct FOREIGN struct, or whose foreign interfaces share a package name, takes
        // the shortest namespace suffix that separates its members on that axis (AdapterAxisDepth). A
        // group the package name already separates keeps it, so every other name is byte-identical.
        // Keep in sync with the converter's adapterAxisDepths (adapterStructSideCollisions.go).
        Dictionary<string, Dictionary<string, List<string>>> pointerStructChains = new(StringComparer.Ordinal);
        Dictionary<string, Dictionary<string, List<string>>> pointerInterfaceChains = new(StringComparer.Ordinal);

        foreach ((AttributeSyntax attributeSyntax, GeneratorSyntaxContext syntaxContext, CompilationUnitSyntax compilationUnit, _) in attributeFinder.TargetAttributes)
        {
            (string name, string value)[] arguments = attributeSyntax.GetArgumentValues();

            if (!bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Pointer")).value?.Trim() ?? "false"))
                continue;

            (ITypeSymbol? structType, ITypeSymbol? interfaceType) = attributeSyntax.GetImplementTypeArguments(syntaxContext);

            if (structType is null || interfaceType is null)
                continue;

            string packageClass = GetFirstClassName(compilationUnit) ?? string.Empty;
            string unqualified = PointerAdapterGroupKey(structType, interfaceType, packageClass, context.Compilation);
            bool production = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Production")).value?.Trim() ?? "false");

            if (!adapterNameGroups.TryGetValue(unqualified, out HashSet<string>? interfaces))
                adapterNameGroups[unqualified] = interfaces = new HashSet<string>(StringComparer.Ordinal);

            interfaces.Add(interfaceType.OriginalDefinition.ToDisplayString());
            pointerPairs.Add((structType, interfaceType, packageClass, production));

            if (!DeclaredByPackage(structType, packageClass, context.Compilation))
                AddAdapterAxisChain(pointerStructChains, unqualified, structType);

            if (AdapterInterfacePrefix(interfaceType, packageClass, context.Compilation).Length > 0)
                AddAdapterAxisChain(pointerInterfaceChains, unqualified, interfaceType);

            if (production)
                productionFacetCounts[unqualified] = productionFacetCounts.TryGetValue(unqualified, out int count) ? count + 1 : 1;
        }

        HashSet<string> collidingAdapterNames = new(adapterNameGroups.Where(entry => entry.Value.Count > 1).Select(entry => entry.Key), StringComparer.Ordinal);
        AdapterAxisDepths pointerAxisDepths = new(AdapterAxisDepth(pointerStructChains), AdapterAxisDepth(pointerInterfaceChains));

        // The VALUE-form twin of the groups above. A value adapter is named
        // "[<pkg>_]<structSimple>ᴠ<ifaceSimple>" and has the same blind spot: k8s.io/client-go's
        // flowcontrol converts clock.RealClock{} to its own Clock AND to the foreign clock.Clock,
        // and both records composed `clock_RealClockᴠClock` (CS0102 + CS0111 + CS8646). The rule is
        // the pointer rule: a colliding group qualifies its FOREIGN interfaces and leaves the LOCAL
        // one bare, so a package with no collision is byte-identical. Every value record is grouped,
        // as the converter groups them: a local struct whose records all take a partial names no
        // adapter, and one that also has a record of an adapter (`GoImplement(typeof(None),
        // typeof(Option<>))`) is named alike on both sides. An interface is counted by its OPEN
        // definition, so the closed records a generic delegate folds into one class (zap's
        // `anyFieldC[T]`) never read as a collision. Keep in sync with the converter's
        // valueAdapterNameCollisionSet in adapterNameCollisions.go.
        Dictionary<string, HashSet<string>> valueAdapterNameGroups = new(StringComparer.Ordinal);
        Dictionary<string, Dictionary<string, List<string>>> valueStructChains = new(StringComparer.Ordinal);
        Dictionary<string, Dictionary<string, List<string>>> valueInterfaceChains = new(StringComparer.Ordinal);

        foreach ((AttributeSyntax attributeSyntax, GeneratorSyntaxContext syntaxContext, CompilationUnitSyntax valueCompilationUnit, _) in attributeFinder.TargetAttributes)
        {
            (string name, string value)[] arguments = attributeSyntax.GetArgumentValues();

            if (bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Pointer")).value?.Trim() ?? "false") ||
                bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("ConstraintProxy")).value?.Trim() ?? "false"))
                continue;

            (ITypeSymbol? structType, ITypeSymbol? interfaceType) = attributeSyntax.GetImplementTypeArguments(syntaxContext);

            if (structType is null || interfaceType is null || interfaceType.TypeKind != TypeKind.Interface)
                continue;

            string groupKey = ValueAdapterGroupKey(structType, interfaceType, context.Compilation);

            if (!valueAdapterNameGroups.TryGetValue(groupKey, out HashSet<string>? interfaces))
                valueAdapterNameGroups[groupKey] = interfaces = new HashSet<string>(StringComparer.Ordinal);

            interfaces.Add(interfaceType.OriginalDefinition.ToDisplayString());

            // The two axes past the package name, as for the pointer groups above. A value adapter's
            // struct side is foreign by ASSEMBLY (ValueAdapterStructPart), so that is what admits it.
            if (!SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, context.Compilation.Assembly))
                AddAdapterAxisChain(valueStructChains, groupKey, structType);

            if (AdapterInterfacePrefix(interfaceType, GetFirstClassName(valueCompilationUnit) ?? string.Empty, context.Compilation).Length > 0)
                AddAdapterAxisChain(valueInterfaceChains, groupKey, interfaceType);
        }

        HashSet<string> collidingValueAdapterNames = new(valueAdapterNameGroups.Where(entry => entry.Value.Count > 1).Select(entry => entry.Key), StringComparer.Ordinal);
        AdapterAxisDepths valueAxisDepths = new(AdapterAxisDepth(valueStructChains), AdapterAxisDepth(valueInterfaceChains));

        // ⚠ THE WRAP TARGETS. A pointer adapter's member is declared with the INTERFACE's own return
        // type and forwards the Go result raw, which is correct until the declared result is itself
        // an interface the Go method does not return — crypto/mlkem's projected
        // `decapsulationKey[encapsulationKey]`, whose `EncapsulationKey() E` binds E to the INTERFACE
        // where the concrete method returns `*EncapsulationKey768`. Go has no return covariance, so
        // the adapter is where the projection is made good and the forwarded result must be wrapped
        // in the RESULT interface's own adapter — which is a DIFFERENT adapter from the one being
        // generated, and therefore the one place this generator must NAME another adapter.
        //
        // ⚠⚠ THE MEMBERSHIP TEST IS "THIS COMPILATION RECORDS THE PAIR", NOT "THE STRUCT IS LOCAL",
        // and the difference is the whole of crypto/mlkem's row. It was the assembly test until
        // 2026-09-20, which is exactly backwards for the WHITE-BOX model that the `-tests` pipeline
        // generates: there the struct is ALWAYS in the PRODUCTION assembly and the interface ALWAYS
        // in the internal-test package, so the one arrangement the corpus needs was the one
        // arrangement excluded. The row read CS0266 ×2 at BUILD, one per key size, while the adapter
        // the wrap wanted to name — `mlkem_EncapsulationKey768жencapsulationKey` — was being minted
        // in that same compilation (mailbox d6d2970a2, ruled at 5347b4aae).
        //
        // `pointerPairs` is collected from THIS compilation's own attributes, so the ruled condition
        // needs no test of its own: membership in that list IS "the pair is recorded here", and the
        // adapter for it is therefore minted by the main loop below.
        //
        // ⚠ THE GENERIC BOUND STAYS. A generic target's adapter name trails its argument list
        // separately where GetSimpleName's `dropGeneric` default would fold it INTO the identifier;
        // that is a different defect with its own owner, and this consumer is not the place to fix it.
        //
        // ⚠⚠ AND LIFTING THE ASSEMBLY BOUND IS NOT A ONE-LINE DELETE, because that bound was what made
        // the NAME right BY CONSTRUCTION. While every pair was local, `GetSimpleName(GetFullTypeName())`
        // was a no-op that happened to equal the main loop's base name. A FOREIGN struct's adapter
        // carries ForeignPackagePrefix, so the value must now be composed through the SAME helper the
        // collision key one line above and the main loop's AdapterName both use — `AdapterStructKey`,
        // which is strip-then-last-segment PLUS the foreign prefix path. Two halves composing one name
        // from two spellings agree until they do not; this file's own collision-key finding (C1,
        // mailbox f89515008 §4) is that lesson, and sharing the helper is how the bound's guarantee
        // survives the bound.
        Dictionary<string, string> localPointerAdapterNames = new(StringComparer.Ordinal);

        foreach ((ITypeSymbol pairStruct, ITypeSymbol pairInterface, string pairPackageClass, bool pairProduction) in pointerPairs)
        {
            if (pairStruct is INamedTypeSymbol { IsGenericType: true })
                continue;

            string pairStructKey = AdapterStructKey(pairStruct, pairPackageClass, context.Compilation);
            string pairUnqualified = PointerAdapterGroupKey(pairStruct, pairInterface, pairPackageClass, context.Compilation);
            string pairInterfaceName = GlobalQualify(pairInterface.GetFullTypeName(true));

            // The wrap target is named by the SAME rule as the class it names, pass separation
            // included — a production member's adapter is reached by the production name whether the
            // reference is a cast site or another adapter's result wrap.
            bool pairTakesPrefix = collidingAdapterNames.Contains(pairUnqualified) &&
                !KeepsProductionAdapterName(pairUnqualified, pairProduction, productionFacetCounts);

            localPointerAdapterNames[$"{GlobalQualify(pairStruct.ToDisplayString())}|{GlobalQualify(pairInterface.ToDisplayString())}"] =
                $"{AdapterAxisStructPart(pairStructKey, pairStruct, pairUnqualified, pointerAxisDepths.Structs)}{PointerPrefix}{(pairTakesPrefix ? AdapterAxisInterfacePrefix(pairInterface, pairPackageClass, context.Compilation, pairUnqualified, pointerAxisDepths.Interfaces) : "")}{GetUnsanitizedIdentifier(GetSimpleName(StripGenericTypeArguments(pairInterfaceName)))}";
        }

        foreach ((AttributeSyntax attributeSyntax, GeneratorSyntaxContext syntaxContext, CompilationUnitSyntax compilationUnit, FileScopedNamespaceDeclarationSyntax? namespaceSyntax) in attributeFinder.TargetAttributes)
        {
            SyntaxTree syntaxTree = attributeSyntax.SyntaxTree;
            SemanticModel semanticModel = context.Compilation.GetSemanticModel(syntaxTree);

            string packageNamespace = GetNamespace(namespaceSyntax) ?? Namespace;
            // The members ForeignInstanceMemberPath cannot rank for this record, each reported once (UnrankedMember).
            HashSet<string> unrankedMembers = new(StringComparer.Ordinal);
            // A record whose file holds no package class has nowhere to place its implementation. An
            // ERROR, not a skip: the record is otherwise valid, and an adapter reached only dynamically
            // (an embed's Promoted record has no cast site to fail) would go missing from a green build.
            string? packageClassName = GetFirstClassName(compilationUnit);

            if (packageClassName is null)
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(), "its file declares no package class to hold the implementation"));
                continue;
            }

            string packageName = packageClassName.EndsWith(PackageSuffix) ? packageClassName[..^PackageSuffix.Length] : packageClassName;

            string[] usingStatements = GetFullyQualifiedUsingStatements(syntaxTree, semanticModel);

            // Extract generic type arguments from "GoImplementAttribute"
            (ITypeSymbol? structType, ITypeSymbol? interfaceType) = attributeSyntax.GetImplementTypeArguments(syntaxContext);
            
            // A malformed record costs exactly its own adapter. Thrown, it made the generator
            // contribute NOTHING, and every other adapter in the compilation went with it (go-cmp's
            // cmpopts: a record for a named empty interface, `GoImplement<S, object>`, CS8785, then
            // an unrelated CS0426 for an adapter never generated). The pre-passes above already
            // skip such a record.
            if (structType is null || interfaceType is null)
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.MalformedRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(), "it must name two resolvable type arguments"));
                continue;
            }

            if (interfaceType.TypeKind != TypeKind.Interface)
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.MalformedRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(), $"its second type argument, '{interfaceType.ToDisplayString()}', is not an interface"));
                continue;
            }

            ITypeSymbol[]? interfaceTypeArguments = attributeSyntax.GetRecordTypeArguments(syntaxContext, "InterfaceTypeArguments");
            ITypeSymbol[]? structTypeArguments = attributeSyntax.GetRecordTypeArguments(syntaxContext, "StructTypeArguments");

            string structName = structType.GetFullTypeName();
            // The fully qualified display string, never GetFullTypeName: its generic arm renders
            // `Name<args>` without the containing class, which resolves only while the adapter's host
            // class declares the interface. crypto/mlkem at Go 1.26 hosts *DecapsulationKey768's adapter
            // in mlkem_package for mlkem_test's decapsulationKey[E] (CS0246 + CS0540 x3 per key).
            // FullyQualifiedFormat roots every name in global:: and escapes keyword identifiers by its own
            // options (`probe_package.@base`), rather than by the default format's.
            string interfaceName = interfaceType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

            // Get the attribute's Promoted / Pointer / ConstraintProxy argument values, if defined
            (string name, string value)[] arguments = attributeSyntax.GetArgumentValues();
            bool promoted = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Promoted")).value?.Trim() ?? "false");
            bool pointer = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Pointer")).value?.Trim() ?? "false");
            bool constraintProxy = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("ConstraintProxy")).value?.Trim() ?? "false");
            bool production = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Production")).value?.Trim() ?? "false");

            // A pair can be recorded more than once, and whichever record arrives first decides the one value partial the
            // pair gets: the member names below are chosen from it. A generic struct's promotion is recorded once, at its
            // DEFINITION (the converter's open typeof record), so a closed value record arriving first read as unpromoted.
            // A non-generic struct meets the same order: a promoted embed reached through a type ALIAS (moby/go-archive's
            // `os.FileInfo`, an alias of fs.FileInfo) is recorded plain AND Promoted, the plain record first. Either way the
            // unpromoted read wrote explicit `iface.Name()` members under `public` (CS0106). The pre-index answers for the
            // pair whatever the record order (a non-generic type's OriginalDefinition is itself).
            if (!promoted && !pointer && structType is INamedTypeSymbol promotedStruct &&
                promotedPairs.Contains($"{promotedStruct.OriginalDefinition.ToDisplayString()}|{interfaceType.ToDisplayString()}"))
            {
                promoted = true;
            }

            // A CLOSED CARRIER record (the converter's closedCarrier.go): ONE instantiation of a generic type
            // satisfies a NON-generic interface because a member the interface requires names the type's own
            // type parameter (`box<point>` against `valuer { point val(); }`, where `val<T>` returns T). The
            // open-definition forms below (`partial struct box<T> : valuer`, the generic `boxжvaluer<T>`)
            // would forward a T where the interface wants `point` (CS0029), so the pair takes an adapter
            // class written for the one instantiation, named from the type's bare name.
            bool closed = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Closed")).value?.Trim() ?? "false") &&
                structType is INamedTypeSymbol { IsGenericType: true };

            // An adapter class written for ONE instantiation, of the type or of the interface, is named from the two
            // without their arguments. The first record of a name keeps it, and
            // the converter numbers each later one (`Ordinal = 2`), which is named with the number after it
            // (`pairᴠvaluerᴛ2`), as the conversion sites spell it. See the converter's assignClosedAdapterOrdinals.
            int ordinal = int.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Ordinal")).value?.Trim() ?? "1");
            string adapterNumber = ordinal > 1 ? $"{TempVarMarker}{ordinal}" : "";

            // A VALUE record for a CONSTRUCTED generic target (`wrap<@string>` implementing
            // `Lesser<wrap<@string>>`) extends the OPEN definition, since a partial declaration can only
            // extend that (see emittedGenericValueImpls), and left the interface CLOSED:
            // `partial struct wrap<E> : Lesser<wrap<@string>>` forwards `this.Less(_)` with a wrap<@string>
            // where Less<E> takes wrap<E> (CS1929), for every generic value type implementing a generic
            // interface at its own instantiation. Re-open the interface over the target's own parameters,
            // `wrap<E> : Lesser<wrap<E>>`, which is what Go means: a method on wrap[E] is declared for every
            // E and cannot specialize. Every closed record of the target then collapses into that one
            // partial by the open key below. The record itself stays closed (an attribute's type arguments
            // cannot be open). Validated member by member against the target's own Go methods, so a closed
            // argument that only COINCIDES with a target argument (`namer[E]` whose Get returns string,
            // implementing Getter[string]) keeps today's closed form.
            //
            // A POINTER record takes the same re-open (`sliceSource[T]` with pointer receivers implementing
            // `Source[T]`, recorded at `*Node` and at `int`). The local generic pointer adapter below is ONE class
            // over the target's open parameters, `sliceSourceжSource<T>`, and the cast sites instantiate it at the
            // record's own arguments; left closed, its interface was `Source<ж<Node>>` while its forwards return
            // `(T, bool)` (CS0029), and each further instantiation minted the same class again under its own
            // closed key (CS0102). Re-opened, every instantiation collapses to `sliceSourceжSource<T> : Source<T>`.
            // A pointer method set holds the pointer-receiver methods too (`this ref sliceSource<T>`). A CLOSED
            // CARRIER keeps its own per-instantiation adapter, and a foreign target keeps today's routes: the converter
            // writes Closed for a generic interface only when this re-open answers null (its closedCarrierReopens).
            if (!closed && !constraintProxy && structType.TypeKind != TypeKind.Interface &&
                structType is INamedTypeSymbol { IsGenericType: true } constructedTarget &&
                interfaceType is INamedTypeSymbol { IsGenericType: true } closedInterface &&
                SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, context.Compilation.Assembly) &&
                ReopenInterfaceOverTarget(constructedTarget, closedInterface, context.Compilation, pointerReceivers: pointer, foreignPromotions) is { } openInterface)
            {
                interfaceType = openInterface;
                interfaceName = interfaceType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
            }

            // A DEFINITION record of a LOCAL generic DELEGATE or STRUCT over a generic interface DEFINITION,
            // `GoImplement(typeof(valueFunc<>), typeof(Value<>))` or `GoImplement(typeof(once<>), typeof(Value<>),
            // Pointer = true)`: the converter writes it for a conversion inside a generic function whose interface takes
            // the type's own type parameters (`valueFunc[T](fn)` or `&once[T]{…}` returned as `Value[T]`;
            // k8s.io/kube-openapi's pkg/cached), and only then. Both arguments arrive as their definitions, so the
            // interface is constructed over the type's parameters: position by position, or as the record's
            // InterfaceArguments names them (`listMerger[T, V]` returned as `Value[V]` is `new[] { 1 }`). That gives
            // `valueFuncᴠValue<T> : Value<T>`, `onceжValue<T> : Value<T>` or `partial struct Result<T> : Value<T>`, the
            // same class or partial the re-open above folds every closed record of the pair into. A shape-witness
            // parameter is a parameter of both definitions: the converter records a witness carrier only for the
            // identity with both sides placing their witnesses alike (client-go tools/cache's
            // typedInformerжTypedInformer<T, TΔObject>), so position by position lands each witness parameter on its own.
            //
            // A FOREIGN definition takes the same construction. The converter writes that record in the CONSUMING package
            // for another package's generic type converted inside a generic function to a generic interface over the
            // type's own parameters (client-go's `ResourceEventHandlerFuncs[T]{…}` passed as `ResourceEventHandler[T]`),
            // and only when every member the interface requires is declared on the definition. The routes below then
            // mint the open adapter in this assembly, forwarding through the foreign package's extension host:
            // `cache_HandlerFuncsᴠHandler<T, TΔObject>` by value, `cache_HandlerFuncsжHandler<T, TΔObject>` by pointer.
            if (structType is INamedTypeSymbol { TypeKind: TypeKind.Delegate or TypeKind.Struct, IsGenericType: true } typeDefinition &&
                SymbolEqualityComparer.Default.Equals(typeDefinition, typeDefinition.OriginalDefinition) &&
                interfaceType is INamedTypeSymbol { IsGenericType: true } interfaceDefinition &&
                SymbolEqualityComparer.Default.Equals(interfaceDefinition, interfaceDefinition.OriginalDefinition) &&
                InterfaceArgumentPositions(arguments, interfaceDefinition.TypeParameters.Length, typeDefinition.TypeParameters.Length) is { } positions)
            {
                interfaceType = interfaceDefinition.Construct(positions.Select(position => (ITypeSymbol)typeDefinition.TypeParameters[position]).ToArray());
                interfaceName = interfaceType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
            }

            // A DEFINITION record whose interface takes something else than the type's bare parameters, `GoImplement(typeof(once<>),
            // typeof(Value<slice<go.golib.GoTypeParameter0>>))`: the converter spells each of the type's parameters by golib's
            // placeholder for its position, which becomes the parameter here, `once<T> : Value<slice<T>>`. From there it is the
            // pair above, and one adapter or partial with every closed record of it.
            if (!constraintProxy && structType is INamedTypeSymbol { TypeKind: TypeKind.Delegate or TypeKind.Struct, IsGenericType: true } placedDefinition &&
                SymbolEqualityComparer.Default.Equals(placedDefinition, placedDefinition.OriginalDefinition) &&
                interfaceType is INamedTypeSymbol { IsGenericType: true } placedInterface &&
                ReplaceTypeParameterPlaceholders(context.Compilation, placedInterface, placedDefinition.TypeParameters) is INamedTypeSymbol overParameters &&
                !SymbolEqualityComparer.Default.Equals(overParameters, placedInterface))
            {
                interfaceType = overParameters;
                interfaceName = interfaceType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
            }

            // A DEFINITION record whose interface takes parameters the type does not, `GoImplement(typeof(gval<>),
            // typeof(localIfaceSecond_setter<,>), Pointer = true, TargetArguments = new[] { 1 })`: the converter writes it
            // for a local generic pointer converted inside a generic function to an interface over more of the function's
            // parameters (a function-local interface binds every one: `&gval[V]{}` as `setter[K, V]`). The type is
            // constructed over the interface's parameters as TargetArguments names them, `gval<V>`, and the pointer
            // adapter below is generic over the INTERFACE's parameters: `gvalжlocalIfaceSecond_setter<K, V>` wrapping
            // `ж<gval<V>>`, which is what the cast site names. A VALUE record takes the value adapter instead, generic the
            // same way (`gvalᴠlocalIfaceSecond_getter<K, V>` holding a `gval<V>` copy): a partial of the type cannot
            // implement an interface over a parameter the type does not have.
            bool holdsConstructedType = false;
            string widerTypeParameters = "";
            string widerConstraintClause = "";

            if (structType is INamedTypeSymbol { IsGenericType: true } narrowerDefinition &&
                (narrowerDefinition.TypeKind == TypeKind.Struct || !pointer && narrowerDefinition.TypeKind == TypeKind.Delegate) &&
                SymbolEqualityComparer.Default.Equals(narrowerDefinition, narrowerDefinition.OriginalDefinition) &&
                SymbolEqualityComparer.Default.Equals(narrowerDefinition.ContainingAssembly, context.Compilation.Assembly) &&
                interfaceType is INamedTypeSymbol { IsGenericType: true } widerDefinition &&
                SymbolEqualityComparer.Default.Equals(widerDefinition, widerDefinition.OriginalDefinition) &&
                TargetArgumentPositions(arguments, widerDefinition.TypeParameters.Length, narrowerDefinition.TypeParameters.Length) is { } targetPositions)
            {
                structType = narrowerDefinition.Construct(targetPositions.Select(position => (ITypeSymbol)widerDefinition.TypeParameters[position]).ToArray());
                holdsConstructedType = true;
                (widerTypeParameters, widerConstraintClause) = TypeParameterList(widerDefinition.TypeParameters);
            }

            // A type with NO type parameters against a generic interface's definition, `GoImplement(typeof(None),
            // typeof(Option<>))`: the converter writes it for `return None{}` in `func find[T any]() Option[T]`. None
            // implements Option<T> for every T, which no partial of None can declare, so it takes the same adapters,
            // generic over the interface's parameters: `NoneᴠOption<T>` by value, `NoneжOption<T>` by pointer. Such an
            // interface argument is a definition in this record alone; any other record of the type closes it.
            if (structType is INamedTypeSymbol { IsGenericType: false, TypeKind: not TypeKind.Interface } &&
                interfaceType is INamedTypeSymbol { IsGenericType: true } openInterfaceDefinition &&
                SymbolEqualityComparer.Default.Equals(openInterfaceDefinition, openInterfaceDefinition.OriginalDefinition))
            {
                holdsConstructedType = true;
                (widerTypeParameters, widerConstraintClause) = TypeParameterList(openInterfaceDefinition.TypeParameters);
            }

            // A record that writes out the arguments of the interface, of the type, or of both (InterfaceTypeArguments,
            // StructTypeArguments; the converter's parameterizedInterfaceAdapter): those that the methods of the two settle, `Get() int` behind
            // `getter[K, int]` and `pair[A, string]` behind `Name() string`, a placeholder for each parameter of the type that stays
            // open, and one past the type's own for each of the interface's. With nothing settled of the type's and
            // nothing open of the interface's it is the pair of the two definitions, `f_wrap<T, K> : keyed<K>`. Otherwise the
            // adapter is generic over the open ones: `oneᴠgetter<K> : getter<K, nint>`, `SomeᴠOption<V, T> : Option<T>` holding
            // a `Some<V>`, `pairᴠnamer<A> : namer` holding a `pair<A, @string>`. An open one of the interface that has the name of a
            // parameter of the type is renamed in the adapter.
            if ((interfaceTypeArguments is not null || structTypeArguments is not null) && structType is INamedTypeSymbol writtenStruct &&
                (structTypeArguments?.Length ?? writtenStruct.TypeParameters.Length) == writtenStruct.TypeParameters.Length &&
                (interfaceTypeArguments is null || interfaceType is INamedTypeSymbol { IsGenericType: true } generic && generic.TypeParameters.Length == interfaceTypeArguments.Length))
            {
                ImmutableArray<ITypeParameterSymbol> structParameters = writtenStruct.TypeParameters;
                List<ITypeParameterSymbol> ownParameters = structParameters.Where((_, i) => structTypeArguments is null || PlaceholderPosition(structTypeArguments[i]) == i).ToList();
                List<ITypeParameterSymbol> openParameters = [];
                List<(string name, string openName)> renamed = [];
                List<ITypeSymbol> placed = [..structParameters];

                for (int i = 0; i < interfaceTypeArguments?.Length; i++)
                {
                    if (PlaceholderPosition(interfaceTypeArguments[i]) != placed.Count)
                        continue;

                    ITypeParameterSymbol openParameter = ((INamedTypeSymbol)interfaceType).TypeParameters[i];
                    openParameters.Add(openParameter);

                    if (ownParameters.All(parameter => parameter.Name != openParameter.Name))
                    {
                        placed.Add(openParameter);
                        continue;
                    }

                    renamed.Add((openParameter.Name, $"{openParameter.Name}{TempVarMarker}{i + 1}"));
                    placed.Add(context.Compilation.CreateErrorTypeSymbol(null, renamed[^1].openName, 0));
                }

                if (interfaceTypeArguments is not null)
                {
                    interfaceType = ((INamedTypeSymbol)interfaceType).OriginalDefinition.Construct(interfaceTypeArguments.Select(argument =>
                        ReplaceTypeParameterPlaceholders(context.Compilation, argument, placed)).ToArray());

                    interfaceName = interfaceType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                }

                if (structTypeArguments is not null)
                {
                    structType = writtenStruct.OriginalDefinition.Construct(structTypeArguments.Select(argument =>
                        ReplaceTypeParameterPlaceholders(context.Compilation, argument, placed)).ToArray());
                }

                if (structTypeArguments is not null || openParameters.Count > 0)
                {
                    holdsConstructedType = true;

                    (string ownList, string ownConstraints) = TypeParameterList(ownParameters);
                    (string openList, string openConstraints) = TypeParameterList(openParameters);

                    foreach ((string name, string openName) in renamed)
                    {
                        openList = System.Text.RegularExpressions.Regex.Replace(openList, $@"\b{name}\b", openName);
                        openConstraints = System.Text.RegularExpressions.Regex.Replace(openConstraints, $@"\b{name}\b", openName);
                    }

                    widerTypeParameters = ownParameters.Count == 0 ? openList : openParameters.Count == 0 ? ownList : $"{ownList[..^1]}, {openList[1..]}";
                    widerConstraintClause = ownConstraints + openConstraints;
                }
            }

            if (structType.TypeKind == TypeKind.Interface)
            {
                // A generic SOURCE interface is spelled from its symbol, fully qualified: GetFullTypeName's generic arm
                // renders `Getter<nint>` with no package class, which resolves nowhere (CS0246 'Getter<>').
                string sourceInterfaceName = structType is INamedTypeSymbol { IsGenericType: true } genericSource
                    ? genericSource.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)
                    : GlobalQualify(structType.GetFullTypeName(true));

                string interfaceAdapterTypeParameters = "";
                string interfaceAdapterConstraintClause = "";

                // A DEFINITION record of a generic SOURCE interface, `GoImplement(typeof(ifc.Getter<>), typeof(Nower<>))`
                // or `(typeof(ifc.Getter<>), typeof(Namer))`: the converter writes it when every instantiation of the source
                // satisfies the target the same way (genericSourceAdapterIsOpen), and only then. The adapter is ONE class
                // over the source's type parameters, the target constructed over them position by position:
                // `ifc_GetterᴠNower<T> : Nower<T>` wrapping `Getter<T>`; each cast site instantiates it.
                if (structType is INamedTypeSymbol { IsGenericType: true } sourceDefinition &&
                    SymbolEqualityComparer.Default.Equals(sourceDefinition, sourceDefinition.OriginalDefinition))
                {
                    INamedTypeSymbol? openTargetDefinition = null;

                    if (interfaceType is INamedTypeSymbol { IsGenericType: true } targetDefinition &&
                        SymbolEqualityComparer.Default.Equals(targetDefinition, targetDefinition.OriginalDefinition))
                    {
                        // The converter writes a definition record only for a target of the source's arity, so a
                        // mismatch is a malformed record: name it here rather than leave the cast site's CS0246.
                        if (targetDefinition.TypeParameters.Length != sourceDefinition.TypeParameters.Length)
                        {
                            context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.MalformedRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(),
                                $"its source '{sourceDefinition.ToDisplayString()}' and target '{targetDefinition.ToDisplayString()}' take different numbers of type parameters"));

                            continue;
                        }

                        openTargetDefinition = targetDefinition;
                        interfaceType = targetDefinition.Construct(sourceDefinition.TypeParameters.Cast<ITypeSymbol>().ToArray());
                        interfaceName = interfaceType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                    }

                    // The adapter wraps Getter<T> and IS a Stringed<T>, so each type parameter carries the source's
                    // constraints and the target's, the latter moved onto the source's parameters: `Stringed<T> where
                    // T : Str` from a `Getter<T>` with none gives `ifc_GetterᴠStringed<T> ... where T : Str`.
                    interfaceAdapterTypeParameters = $"<{string.Join(", ", sourceDefinition.TypeParameters.Select(typeParameter => typeParameter.Name))}>";
                    interfaceAdapterConstraintClause = GetAdapterConstraintClause(context.Compilation, sourceDefinition.TypeParameters, openTargetDefinition);
                }

                List<MethodInfo> interfaceAdapterMethods = ((INamedTypeSymbol)interfaceType).GetAllBaseInterfaces(context.Compilation)
                    .Concat([(INamedTypeSymbol)interfaceType])
                    .SelectMany(iface => iface.GetMembers()
                        .OfType<IMethodSymbol>()
                        .Where(method => method.MethodKind == MethodKind.Ordinary)
                        .Where(method => !method.IsStatic && !IsTwinMember(method))
                        .Select(method => (name: iface.ToDisplayString(), method)))
                    .Select(info => new MethodInfo
                    {
                        Name = $"{GlobalQualify(info.name)}.{EscapeCsKeyword(info.method.Name)}",
                        ReturnType = GlobalQualify(info.method.ReturnType.ToDisplayString()),
                        Parameters = info.method.Parameters.ToParameterInfos(withRefKind: true),
                        GenericTypes = string.Join(", ", info.method.TypeParameters.Select(type => type.ToDisplayString())),
                        TypeConstraints = info.method.TypeParameters.ToDictionary(type => type.Name, type => type.ConstraintTypes.Select(constraint => constraint.ToDisplayString()).ToArray()),
                        IsInaccessibleMarker = GetStampedScope(info.method) == "internal" &&
                            !SymbolEqualityComparer.Default.Equals(info.method.ContainingAssembly, context.Compilation.Assembly),
                        // The forward goes to the wrapped interface's own member.
                        ForwardTargetReachable = AssemblyReachable(structType.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly),
                        ForeignPromotion = foreignPromotions.Find(structType, info.method, packageNamespace, packageClassName)
                    })
                    .Distinct()
                    .ToList();

                bool interfaceAdapterImplementsFormattable = interfaceAdapterMethods.RemoveAll(m => m.Name.StartsWith("global::System.IFormattable.")) > 0;
                // The ᴠ tier is plumbing: internal whatever its sides (AdapterTierScope).
                string adapterScope = AdapterTierScope;

                // Compose the class name from UNESCAPED simple names: a keyword-named side arrives
                // "@"-escaped from its display string, and "@" is only legal at the START of an
                // identifier token — an interior marker (`lockᴠ@lock`) lexes as two tokens. The
                // composed name (always containing the infix) is never a keyword, so no marker is
                // needed. Keep in sync with the converter's valueAdapterTypeRef composition.
                string adapterName = $"{ValueAdapterName(structType, interfaceType, interfaceName, packageClassName, context.Compilation, collidingValueAdapterNames, valueAxisDepths)}{adapterNumber}";

                if (!emittedInterfaceAdapters.Add($"{adapterName}|{interfaceName}"))
                    continue;

                string interfaceAdapterSource = new InterfaceAdapterImplTemplate
                {
                    PackageNamespace = packageNamespace,
                    PackageName = packageName,
                    SourceInterfaceName = sourceInterfaceName,
                    InterfaceName = interfaceName,
                    AdapterName = adapterName,
                    AdapterScope = adapterScope,
                    ImplementsFormattable = interfaceAdapterImplementsFormattable,
                    Methods = interfaceAdapterMethods,
                    TypeParameters = interfaceAdapterTypeParameters,
                    ConstraintClause = interfaceAdapterConstraintClause,
                    UsingStatements = usingStatements
                }
                .Generate();

                context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{structName}-{interfaceName}-iface.g.cs")), interfaceAdapterSource);
                continue;
            }

            // A NAMED FUNC type with methods (flag's `type funcValue func(string) error`
            // implementing Value) arrives as a DELEGATE — it cannot be a partial struct, so
            // it routes to the VALUE adapter below. Anything else non-struct is a converter
            // bug worth failing loudly on — but NOT by throwing, which kills the entire
            // generator run for the package (flag lost all 11 of its adapters, CS0246 ×19).
            if (structType.TypeKind != TypeKind.Struct && structType.TypeKind != TypeKind.Delegate)
                continue;
                
            // A SELF-REFERENTIAL constraint proxy (crypto/elliptic's *P224Point satisfying
            // nistPoint[Point] structurally so nistCurve[*P224Point] can instantiate): emit the
            // proxy class that wraps ж<element> and implements the interface over ITSELF, then move
            // on — none of the normal adapter method-binding below applies.
            //
            // A FOREIGN interface is never proxied here: a second importer would declare a second
            // proxy, and the proxy is part of the instantiated type's identity. The record then binds
            // the interface package's GENERIC proxy to the element's methods instead.
            // A NON-generic interface has no generic proxy to bind anywhere, so a foreign one (fmt.Stringer) is proxied here
            // like a local one, by the concrete non-self proxy (DESIGN-constraint-proxy-nonself 3.1). Its identity is
            // per-consumer, which is sound because the converter admits the non-self route only at generic FUNCTION calls,
            // never in a generic named type's identity (the design's ruling 1). A generic interface the record marks Closed is
            // one of them: a constraint closed over the call's own type arguments (`[T any, M mover[T]]`).
            if (constraintProxy)
            {
                bool closedConstraint = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Closed")).value?.Trim() ?? "false");

                if (closedConstraint || SymbolEqualityComparer.Default.Equals(interfaceType.ContainingAssembly, context.Compilation.Assembly) ||
                    ((INamedTypeSymbol)interfaceType).OriginalDefinition.TypeParameters.Length == 0)
                    EmitConstraintProxy(context, structType, (INamedTypeSymbol)interfaceType, closedConstraint, arguments.FirstOrDefault(arg => arg.name.Equals("ProxyName")).value?.Trim().Trim('"'), packageNamespace, packageName, packageClassName, usingStatements, emittedHintNames, emittedGenericPointerAdapters, foreignPromotions);
                else
                    EmitConstraintProxyBind(context, attributeSyntax, structType, (INamedTypeSymbol)interfaceType, packageNamespace, packageName, packageClassName, usingStatements, emittedHintNames, emittedGenericPointerAdapters, foreignPromotions);

                // The proxy is the pair's adapter too where the interface constrains itself, so an assertion of a bare *S to
                // it (`a.(Keyed[*S])`) finds it as it finds an adapter.
                if (!closedConstraint && SelfConstrained(((INamedTypeSymbol)interfaceType).OriginalDefinition) && structType is INamedTypeSymbol { IsGenericType: false })
                {
                    INamedTypeSymbol selfInterface = ((INamedTypeSymbol)interfaceType).OriginalDefinition;
                    string element = structType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                    string box = $"{PointerPrefix}<{element}>";

                    string proxy = SymbolEqualityComparer.Default.Equals(selfInterface.ContainingAssembly, context.Compilation.Assembly)
                        ? $"{structType.Name}{PointerPrefix}{selfInterface.Name}"
                        : $"{GlobalQualify(selfInterface.ContainingType.ToDisplayString())}.{GenericConstraintProxyName(selfInterface)}<{element}>";

                    if (!adapterRegistrations.TryGetValue((packageNamespace, packageName), out List<string>? adapters))
                        adapterRegistrations[(packageNamespace, packageName)] = adapters = [];

                    adapters.Add($"global::go.AdapterRegistry.Register(typeof({box}), typeof({StripGenericTypeArguments(GlobalQualify(selfInterface.ToDisplayString()))}<{proxy}>), static box => new {proxy}(({box})box));");
                }

                continue;
            }

            // Get all extension methods for the struct, any directly defined receivers
            // take precedence over promoted interface methods that have the same name
            (StructDeclarationSyntax? structDecl, Compilation? compilation) = context.GetStructDeclaration(structType.ToDisplayString());

            // The lookup is by NAME, and a generic instantiation matches by base name and arity alone, so a FOREIGN
            // `atomic.Pointer[int]` found this package's own `Pointer[T]`. The record was then built as the LOCAL
            // type's: an open `Pointerжloader<T>` over the local Pointer (CS0029) where the cast site names
            // `atomic_Pointerжloader` (CS0246). A declaration in THIS compilation must declare the record's own type.
            if (structDecl is not null && ReferenceEquals(compilation, context.Compilation) &&
                compilation.GetSemanticModel(structDecl.SyntaxTree).GetDeclaredSymbol(structDecl) is INamedTypeSymbol declaredStruct &&
                !SymbolEqualityComparer.Default.Equals(declaredStruct.OriginalDefinition, structType.OriginalDefinition))
            {
                structDecl = null;
                compilation = null;
            }

            IEnumerable<MethodInfo>? structMethods = structDecl is null ? [] : structDecl.GetExtensionMethods(compilation!);
            HashSet<string> overrides = new(structMethods?.Select(method => method.Name) ?? [], StringComparer.Ordinal);

            // The struct's own NON-method members — its fields above all. A promoted interface member cannot be
            // declared IMPLICITLY beside a member of the same name (CS0102): go.opentelemetry.io/otel/trace's
            // autoSpan embeds embedded.Span, whose one method is `span()`, and declares its own field `span`. These
            // are different names in Go, where an unexported name is qualified by its package, but one member
            // namespace in C#; the member is implemented EXPLICITLY instead, which is what interface dispatch needs.
            // Empty for nearly every struct, and then the implicit form below is unchanged.
            //
            // The set also takes every field name the struct PROMOTES from its struct embeds: TypeGenerator declares
            // an accessor for each on this struct, and a separate generator's output is invisible here, so reading
            // the declared members alone missed `type promotedSpan struct{ emb.Span; inner }` with `inner` carrying
            // a field `span` (CS0102 beside the accessor). PromotedStructFieldNames applies TypeGenerator's rule.
            HashSet<string> shadowingMemberNames = new(structType.GetMembers()
                .Where(member => member is IFieldSymbol or IPropertySymbol or INamedTypeSymbol && !member.IsImplicitlyDeclared)
                .Select(member => member.Name), StringComparer.Ordinal);

            shadowingMemberNames.UnionWith(PromotedStructFieldNames(context.Compilation, structType, shadowingMemberNames));

            // ...and the struct's OWN name: a member may not share its enclosing type's name (CS0542), and Go's does not
            // conflict at all. go.opentelemetry.io/auto/sdk's `span` embeds noop.Span, whose embedded.Span declares
            // `span()`; so do its `tracer` and `tracerProvider`, the last one level deeper. The promoted member takes
            // the explicit form, which is all interface dispatch needs: the unexported method cannot be called by name
            // from another package, and a same-package call hops through the embedded field.
            shadowingMemberNames.Add(structType.Name);

            // ...and, for each such name, the embedded interface FIELD that carries the method. An explicit member
            // emitted by a partial for ANOTHER interface (one that embeds the promoting interface) forwards there, not
            // to `this.<name>`, which now binds the struct's own field: the records sort by interface spelling, so the
            // promoted partial does not reliably come first. Only a field that says it is embedded counts
            // (MemberMarkers.IsGoEmbedded): `struct{ Both Both; M; E }`, M with the method Who and a field Who below E, answered
            // with the ordinary field's Who, a silent wrong value.
            Dictionary<string, string> shadowedMemberForwards = new(StringComparer.Ordinal);

            if (shadowingMemberNames.Count > 0)
            {
                foreach (IFieldSymbol embedField in structType.GetMembers().OfType<IFieldSymbol>().Where(field => !field.IsStatic && field.Type is INamedTypeSymbol { TypeKind: TypeKind.Interface } && MemberMarkers.IsGoEmbedded(field)))
                {
                    INamedTypeSymbol embedInterface = (INamedTypeSymbol)embedField.Type;

                    foreach (IMethodSymbol embedMethod in embedInterface.GetAllBaseInterfaces(context.Compilation).Concat([embedInterface]).SelectMany(iface => iface.GetMembers().OfType<IMethodSymbol>()))
                    {
                        if (shadowingMemberNames.Contains(embedMethod.Name) && !shadowedMemberForwards.ContainsKey(embedMethod.Name))
                            shadowedMemberForwards[embedMethod.Name] = embedField.Name;
                    }
                }
            }

            // Every method this struct DECLARES in the current compilation, in either receiver form —
            // the value/ref extensions above plus the direct-ж primaries. This is the evidence that the
            // adapter has something real to forward to, and it is what keeps the package-sealing stub
            // below from swallowing a genuine implementation (see IsInaccessibleMarker).
            HashSet<string> localImplNames = new(overrides, StringComparer.Ordinal);

            if (structDecl is not null)
                localImplNames.UnionWith(structDecl.GetBoxReceiverMethodNames(compilation!));

            // A referenced PRODUCTION struct can gain methods from the current compilation's friend
            // bridge — an internal white-box test package declaring `marshal(this ж<T>)` or
            // `unmarshal(this ref T, …)` for a production T reachable through the test
            // model's InternalsVisibleTo grant. The declaration discovery above hands back
            // (null, null) for exactly that shape, so the local-implementation EVIDENCE must come
            // from a compilation-wide scan, in EVERY receiver form the local path counts (the ref
            // form forwards through its RecvGenerator ж-twin, exactly as IsRefRecv does below).
            // Without this the package-sealing stub reads a bridge-implemented member as an
            // inaccessible marker, and the adapter COMPILES while silently answering defaults —
            // crypto/tls's *SessionState is the measured consumer: its test-declared
            // marshal/unmarshal stubbed to `default!`, so TestMarshalUnmarshal saw an empty marshal
            // and reported "failed to unmarshal" with no diagnostic anywhere.
            HashSet<string> bridgeBoxMethods = [];
            HashSet<string> bridgeRefMethods = [];

            if (structDecl is null)
            {
                bridgeBoxMethods = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(structType, syntaxContext.SemanticModel.Compilation);
                bridgeRefMethods = StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(structType, syntaxContext.SemanticModel.Compilation);
                localImplNames.UnionWith(bridgeBoxMethods);
                localImplNames.UnionWith(bridgeRefMethods);
            }

            // The adapter had no notion that a member's IMPLEMENTED name and its FORWARDED name can
            // differ, and spelled the interface's name at both positions — so once the collision pass
            // Δ-renamed a test-file declarator the forward bound nothing on the box (CS1929 ×10 in
            // `flag`, the compiler naming whatever unrelated extension it could see,
            // `bytes_package.String`, as its nearest candidate). `localImplNames` is already the set
            // of methods this struct DECLARES in either receiver form, so the emitted name is a fact
            // in hand rather than a rule to re-derive — see Common.ResolveForwardMemberName.

            // GetAllBaseInterfaces (not AllInterfaces) recovers a base declared in ANOTHER package
            // class, which is still PRIVATE until this generator emits its access modifier and would
            // otherwise bind to an empty error symbol — see Common.GetAllBaseInterfaces.
            List<MethodInfo> methods = ((INamedTypeSymbol)interfaceType).GetAllBaseInterfaces(context.Compilation)
                .Concat([(INamedTypeSymbol)interfaceType]) // Include the original interface
                .SelectMany(iface => iface.GetMembers()
                    .OfType<IMethodSymbol>()
                    .Where(method => method.MethodKind == MethodKind.Ordinary)
                    .Where(method => !method.IsStatic && !IsTwinMember(method))
                    .Select(method => (name: iface.ToDisplayString(), method, foreign: foreignPromotions.Find(structType, method, packageNamespace, packageClassName))))
                .Select(info => new MethodInfo
                {
                    // A keyword method name (gob's `string()`) read from the interface symbol is
                    // UNescaped; escape it so both the explicit-interface signature and the
                    // forwarding call emit `@string` (bare `string` is a parse error, CS1525/0539).
                    // A member the struct SHADOWS with one of its own takes the explicit form (shadowingMemberNames), as does
                    // another package's unexported one that has a record: a public member would answer to its bare name.
                    Name = promoted && !pointer && info.foreign is null && !overrides.Contains(GetSimpleName(EscapeCsKeyword(info.method.Name))) && !shadowingMemberNames.Contains(info.method.Name) ? EscapeCsKeyword(info.method.Name) : $"{GlobalQualify(info.name)}.{EscapeCsKeyword(info.method.Name)}",
                    // The DECLARED name to forward to, when the collision pass renamed it away from
                    // the interface member's own name — see the note above.
                    ForwardName = ResolveForwardMemberName(GetSimpleName(EscapeCsKeyword(info.method.Name)), localImplNames) ??
                        DelegateForwardName(structType, info.method.Name, context.Compilation.Assembly),
                    // The interface method's [GoName] stamp, which the promoted extension below repeats (a Go name starting with Δ).
                    GoName = GetGoNameStamp(info.method),
                    ReturnType = GlobalQualify(info.method.ReturnType.ToDisplayString()),
                    // Carry the parameter REF KIND: an interface member declared with an `in`
                    // param (the hand-finished io stub's Reader.Read(in slice<byte>)) is a
                    // distinct signature - an explicit impl without it is CS0539. Parameter NAMES
                    // are `@`-escaped for the same reason the method name above is — see
                    // ToParameterInfos (sync.Map's `CompareAndSwap(key, old, new any)`).
                    Parameters = info.method.Parameters.ToParameterInfos(withRefKind: true),
                    IsVariadic = info.method.Parameters is [.., { IsParams: true }],
                    GenericTypes = string.Join(", ", info.method.TypeParameters.Select(type => type.ToDisplayString())),
                    TypeConstraints = info.method.TypeParameters.ToDictionary(type => type.Name, type => type.ConstraintTypes.Select(constraint => constraint.ToDisplayString()).ToArray()),
                    // A Go-UNEXPORTED interface method (lowercase name → its C# extension impl is
                    // INTERNAL) declared in a DIFFERENT assembly than the one this adapter is generated
                    // into is a package-sealing MARKER (ast.Expr's exprNode(), parse.Node's tree()/writeTo()):
                    // its extension is invisible here, so forwarding is CS1061. Go bars calling it from
                    // outside its package, so the adapter stubs the (still-required, public) member.
                    //
                    // The assembly comparison alone is a PROXY for "there is nothing to forward to", and
                    // it answers wrongly for the one shape where a Go package spans two assemblies: an
                    // INTERNAL (white-box) test package. `package profile`'s proto_test.go declares
                    // packedInts and its `encode`/`decoder` methods for profile's own unexported
                    // `message` interface — same Go package, different C# assembly, and reachable
                    // because the test model mints an InternalsVisibleTo grant. Stubbing there is worse
                    // than a compile error: the adapter COMPILES and silently does nothing, so
                    // marshal(source) returned an empty buffer with no diagnostic anywhere. Require the
                    // absence of a local implementation as well, which leaves the genuine markers (a
                    // FOREIGN struct never declares the sealing method) stubbed exactly as before.
                    IsInaccessibleMarker = GetStampedScope(info.method) == "internal" &&
                        !SymbolEqualityComparer.Default.Equals(info.method.ContainingAssembly, context.Compilation.Assembly) &&
                        !localImplNames.Contains(GetSimpleName(EscapeCsKeyword(info.method.Name))),
                    ForeignPromotion = info.foreign,
                    NameHasRival = promoted && info.foreign is not null && foreignPromotions.NameHasRival(structType, info.method)
                })
                .Distinct()
                .ToList();

            // The interface may inherit System.IFormattable (the hand-finished io stub's
            // Reader does, for the dyn machinery): its ToString(format, provider) cannot
            // forward through the box or an uncast struct (CS1501/CS0030) — the templates
            // emit a canned explicit impl instead when flagged.
            bool implementsFormattable = methods.RemoveAll(m => m.Name.StartsWith("global::System.IFormattable.")) > 0;

            // An interface member with NO direct struct method may be satisfied by Go method
            // promotion through an embedded POINTER field (`type rtype struct { *abi.Type }`).
            // That promotion is syntax-resolved at Go call sites (the converter emits the hop
            // `t.Type.Value.M()`), so the explicit interface implementation must forward through
            // the same hop — `this.M()` has nothing to bind (CS1929). A SINGLE hop takes every
            // unbound member unconditionally: that member's promotion is what type-checked the
            // cast, so there is nothing to decide. SEVERAL embeds is the case that must be
            // decided per member — see multiEmbedHopPaths below.
            List<(string Name, string TypeName)> embedHops = structDecl?.GetEmbeddedPointerHopNames(compilation!) ?? [];
            string? embedHop = embedHops.Count == 1 ? embedHops[0].Name : null;

            // With SEVERAL embedded pointers no single hop can take every member, so both forms of the
            // single-hop forwarding below stayed silent and every promoted member fell back to the bare
            // `m_box.M(…)` / `this.M(…)` receiver — which binds nothing on the struct and lets overload
            // resolution reach an unrelated same-named extension elsewhere in scope. net/rpc/jsonrpc's `type pipe
            // struct { *io.PipeReader; *io.PipeWriter }` is the shape: Read and Write come only by
            // promotion, and the adapter's `m_box.Read(p)` bound `io_package.Read(ref LimitedReader, …)`
            // (CS1929 — an error naming LimitedReader from a jsonrpc test is the signature). Index the
            // hop path PER MEMBER instead, routing each to the UNIQUE embed declaring it exactly as Go's
            // depth-1 promotion does; a name two embeds declare is promoted from neither (Go rejects the
            // tie), and the struct's own method, already bound above, wins over both.
            Dictionary<string, List<string>> contestedHopPaths = new(StringComparer.Ordinal);
            Dictionary<string, string> multiEmbedHopPaths = embedHops.Count > 1
                ? GetMultiEmbedHopPaths(context, syntaxContext.SemanticModel.Compilation, structType, embedHops, contestedHopPaths)
                : [];

            // Go selects a member through ONE embed, the one holding its shallowest occurrence. A pointer hop took a member
            // wherever the hop's type held it: `struct{ Y; *D }`, with D's entry for the Decode its base promotes two
            // levels down, forwarded to D where Go calls Y's, through the value adapter and the pointer one alike
            // (silent), and `struct{ lib.Direct; *M }` forwarded to the X.Decode M promotes. A member Go selects
            // through ANOTHER embed is left to the arms that serve that embed (hopExcluded), and each per-member hop
            // path of several pointers to the one Go selects; a member the walk cannot rank keeps the hop, as before. A name
            // several pointers hold, at different depths, goes to the selected one: dropped as a tie, it fell to the struct's
            // one value embed, `struct{ *lib.V; own; *lib.BelowV }` to own (CS1929).
            HashSet<string> hopExcluded = new(StringComparer.Ordinal);

            if (embedHops.Count > 0 && structType is INamedTypeSymbol selectionStruct)
            {
                IAssemblySymbol selectionAssembly = syntaxContext.SemanticModel.Compilation.Assembly;

                foreach (MethodInfo method in methods)
                {
                    string name = GetSimpleName(method.Name).TrimStart('@');

                    if (GoSelectedEmbed(selectionStruct, name, selectionAssembly) is not (true, string selected))
                        continue;

                    // The hop paths are keyed by the names the embeds declare.
                    string declaredName = method.ForwardMemberName(name);

                    if (!embedHops.Exists(hop => hop.Name.TrimStart('@') == selected))
                        hopExcluded.Add(name);
                    else if (multiEmbedHopPaths.TryGetValue(declaredName, out string? path) && path.Split('.')[0].TrimStart('@') != selected)
                        multiEmbedHopPaths.Remove(declaredName);
                    else if (contestedHopPaths.TryGetValue(declaredName, out List<string>? contested) &&
                             contested.Find(each => each.Split('.')[0].TrimStart('@') == selected) is { } selectedPath)
                        multiEmbedHopPaths[declaredName] = selectedPath;
                    // The embed promotes the method itself: the paths hold the ones it declares.
                    else if (!multiEmbedHopPaths.ContainsKey(declaredName))
                        multiEmbedHopPaths[declaredName] = $"{embedHops.Find(hop => hop.Name.TrimStart('@') == selected).Name}.Value";
                }

                foreach (string name in hopExcluded)
                    multiEmbedHopPaths.Remove(name);
            }

            // Each member internal to another assembly's interface (IsInaccessibleMarker) is promoted to the struct along
            // one embed path. Record whether this assembly can reach the end of that path (ForwardTargetReachable): a stub
            // stands in only where it cannot. The path is followed through this assembly's own structs, one embed per
            // level, and ends at an embedded INTERFACE field (whose member is public in C# and dispatches to the value Go
            // calls), or at a type from another assembly, reachable only when that assembly grants this one internals access
            // (an internal, white-box test assembly through InternalsVisibleTo). A FOREIGN struct is itself the end of the
            // path. Where a level has several embeds and none is known to provide the member, the answer is null (unknown).
            {
                IAssemblySymbol currentAssembly = syntaxContext.SemanticModel.Compilation.Assembly;
                bool foreignWrapped = structDecl is null && !SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, currentAssembly);

                bool? pathReachable(ITypeSymbol type, StructDeclarationSyntax? decl, Compilation? declCompilation, string member, int depth)
                {
                    if (GetEmbeddedInterfaceFieldMembers(type).Any(field => field.Members.Contains(member.TrimStart('@'))))
                        return true;

                    List<(string Name, INamedTypeSymbol Type)> pointerEmbeds = StructDeclarationSyntaxExtensions.GetPointerEmbeds(type);
                    List<INamedTypeSymbol> embeds = [.. pointerEmbeds.Select(embed => embed.Type)];

                    if (decl is not null)
                    {
                        embeds.AddRange(decl.GetEmbeddedValueHopNames(declCompilation!)
                            .Select(hop => ResolveValueEmbedType(type, hop.Name))
                            .OfType<INamedTypeSymbol>());
                    }

                    INamedTypeSymbol? embed = null;

                    if (depth == 0 && multiEmbedHopPaths.TryGetValue(member, out string? hopPath))
                        embed = pointerEmbeds.FirstOrDefault(pointerEmbed => pointerEmbed.Name == hopPath.Split('.')[0]).Type;
                    else if (embeds.Count == 1)
                        embed = embeds[0];

                    if (embed is null)
                        return null;

                    // Another assembly's struct: the embedded interface field Go selects the member from (lib's `T2 struct{ I }`,
                    // `T3 struct{ *T2 }`) is public and dispatches to the dynamic value, so it stays a forward (loud if it
                    // does not bind, never a stub).
                    if (!SymbolEqualityComparer.Default.Equals(embed.ContainingAssembly, currentAssembly) || depth >= 4)
                        return AssemblyReachable(embed.ContainingAssembly, currentAssembly) || SelectsInterfaceField(embed, member.TrimStart('@'));

                    (StructDeclarationSyntax? embedDecl, Compilation? embedCompilation) = context.GetStructDeclaration(embed.ToDisplayString());

                    return pathReachable(embed, embedDecl, embedCompilation, member, depth + 1);
                }

                methods = methods.Select(method => !method.IsInaccessibleMarker ? method : method with
                {
                    ForwardTargetReachable = foreignWrapped
                        ? AssemblyReachable(structType.ContainingAssembly, currentAssembly)
                        : pathReachable(structType, structDecl, compilation, GetSimpleName(method.Name), 0)
                }).ToList();
            }

            // A member a stub would stand in for, which Go promotes from an interface embedded on the way (`struct{
            // lib.HoldsLocker; lib.HoldsNamer }`): the implementation calls it on the interface's field.
            MethodInfo calledInEmbeddedInterface(MethodInfo method) =>
                ((INamedTypeSymbol)interfaceType).GetAllBaseInterfaces(context.Compilation)
                    .Concat([(INamedTypeSymbol)interfaceType])
                    .SelectMany(iface => iface.GetMembers().OfType<IMethodSymbol>().Where(member => !member.IsStatic && method.Name == $"{GlobalQualify(iface.ToDisplayString())}.{EscapeCsKeyword(member.Name)}"))
                    .FirstOrDefault() is { } member && foreignPromotions.FindInEmbeddedInterface(structType, member) is { } call
                    ? method with { ForeignPromotion = call }
                    : method;

            if (!promoted && !pointer)
                methods = methods.Select(method => method is { IsInaccessibleMarker: true, ForeignPromotion: null, ForwardTargetReachable: false } ? calledInEmbeddedInterface(method) : method).ToList();

            // Hop-target methods that are direct-ж primaries bind on the box FIELD itself
            // (`this.File.Read(p)`) — deref'ing first strands the extension receiver (CS1929).
            HashSet<string> embedHopBoxMethods = embedHops.Count == 1
                ? StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNames(embedHops[0].TypeName, syntaxContext.SemanticModel.Compilation, structType.ContainingType?.Name)
                : [];

            // A FOREIGN hop type (net/http's http2timeTimer embeds *time.Timer) declares its
            // ptr-receiver methods as ж-extensions visible only in METADATA — direct-ж primaries
            // and the public RecvGenerator twins — so the syntax scan above finds none and every
            // promoted forwarder deref'd to the value (`this.Timer.Value.Reset(d)`, CS1929).
            // Resolve the hop element's SYMBOL from the struct and union its metadata box methods:
            // those bind on the embedded box field exactly as a local direct-ж primary does. An
            // INTERNAL one binds too when this assembly is granted the hop's internals: a white-box
            // test adapter over a production type (x/crypto ssh/agent's keyringExtended embeds
            // *keyring, whose List and Lock are internal; CS1929 ×8 when they were deref'd).
            if (embedHops.Count == 1)
            {
                INamedTypeSymbol? hopElement = StructDeclarationSyntaxExtensions.GetPointerEmbeds(structType)
                    .FirstOrDefault(embed => embed.Name == GetUnsanitizedIdentifier(embedHops[0].Name)).Type;

                if (hopElement is not null &&
                    !SymbolEqualityComparer.Default.Equals(hopElement.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly))
                {
                    embedHopBoxMethods.UnionWith(StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodNames(hopElement, syntaxContext.SemanticModel.Compilation.Assembly));
                    embedHopBoxMethods.UnionWith(StructDeclarationSyntaxExtensions.GetForeignPromotedBoxMethodNames(hopElement, syntaxContext.SemanticModel.Compilation.Assembly));
                }
            }

            // A hop-type method may be declared DEEPER - on a VALUE-embedded field of the hop
            // type with a POINTER receiver (net's tcpConnWithoutWriteTo embeds *TCPConn; TCPConn
            // embeds conn by VALUE; Read/Write live on zh<conn>). `this.TCPConn.Value.Read(p)`
            // strands the extension receiver (CS1929 x2); project the field's box through the
            // generated ref accessor instead: `this.TCPConn.of(TCPConn.Rconn).Read(p)`.
            Dictionary<string, string> embedHopDeepPaths = new(StringComparer.Ordinal);
            HashSet<string> embedHopValueMethods = new(StringComparer.Ordinal);

            if (embedHops.Count == 1)
            {
                (StructDeclarationSyntax? hopDecl, Compilation? hopCompilation) = context.GetStructDeclaration(embedHops[0].TypeName);

                if (hopDecl is not null && hopCompilation is not null)
                {
                    ITypeSymbol hopOwner = structType is INamedTypeSymbol { IsGenericType: true } && !closed ? structType.OriginalDefinition : structType;
                    INamedTypeSymbol? hopSymbol = StructDeclarationSyntaxExtensions.GetPointerEmbeds(hopOwner).FirstOrDefault(embed => embed.Name == GetUnsanitizedIdentifier(embedHops[0].Name)).Type;

                    // A generic hop's type arguments can be another package's (`base<go.kinds_package.Num, …>`), so its name is
                    // the symbol's.
                    string hopTypeName = hopSymbol is { IsGenericType: true } ?
                        hopSymbol.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) :
                        $"{packageClassName}.{GetSimpleName(embedHops[0].TypeName)}";

                    embedHopValueMethods.UnionWith(hopDecl.GetExtensionMethods(hopCompilation).Select(method => GetSimpleName(method.Name)));

                    // A pointer-receiver method the hop type declares takes the embedded pointer as it is, nil or not,
                    // through its ж twin; the deref'd value would refuse a nil one before the method ran.
                    embedHopBoxMethods.UnionWith(PointerReceiverMethodNames(hopDecl, hopCompilation));

                    foreach ((string fieldName, string fieldTypeName) in hopDecl.GetEmbeddedValueHopNames(hopCompilation!))
                    {
                        foreach (string deepMethod in StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNames(fieldTypeName, hopCompilation, StructDeclarationSyntaxExtensions.PackageClass(hopDecl)))
                        {
                            if (!embedHopBoxMethods.Contains(deepMethod) && !embedHopDeepPaths.ContainsKey(deepMethod))
                                embedHopDeepPaths[deepMethod] = $".of({hopTypeName}.{AddressPrefix}{GetUnsanitizedIdentifier(fieldName)})";
                        }
                    }

                    // The same through a value embed of ANOTHER package's struct, or through several levels:
                    // `byPointer[T] struct{ *cache[string, T] }`, whose cache[K, V] embeds sync.RWMutex, gives
                    // `this.cache.of(cache<@string, T>.ᏑRWMutex).Lock()`. The path is written from the symbols, which
                    // hold each hop's type arguments in the adapter's own terms.
                    if (hopSymbol is not null)
                        addDeepValueEmbedPaths(hopSymbol, hopDecl, hopCompilation);
                }
            }

            void addDeepValueEmbedPaths(INamedTypeSymbol hopSymbol, StructDeclarationSyntax hopDecl, Compilation hopCompilation)
            {
                IAssemblySymbol currentAssembly = syntaxContext.SemanticModel.Compilation.Assembly;
                HashSet<string> provided = new(embedHopBoxMethods.Concat(embedHopValueMethods).Concat(embedHopDeepPaths.Keys), StringComparer.Ordinal);
                List<(INamedTypeSymbol Type, StructDeclarationSyntax Decl, Compilation Compilation, string Path)> level = [(hopSymbol, hopDecl, hopCompilation, "")];

                // Level by level, so the shallowest declaration of a name is the one kept (Go's rule).
                for (int depth = 0; depth < 4 && level.Count > 0; depth++)
                {
                    List<(INamedTypeSymbol, StructDeclarationSyntax, Compilation, string)> next = [];
                    HashSet<string> levelNames = new(StringComparer.Ordinal);

                    foreach ((INamedTypeSymbol type, StructDeclarationSyntax decl, Compilation declCompilation, string path) in level)
                    {
                        levelNames.UnionWith(GetEmbeddedInterfaceFieldMembers(type).SelectMany(field => field.Members));

                        // A generic value embed too (`struct{ gcache[K, V] }`), which GetEmbeddedValueHopNames leaves out.
                        foreach ((string embedName, TypeSyntax embedTypeSyntax) in decl.EmbedDeclarations(declCompilation))
                        {
                            if (ResolveValueEmbedType(type, embedName) is not { TypeKind: TypeKind.Struct } embedType)
                                continue;

                            string embedTypeName = DeclarationIndex.Of(declCompilation).TypeText(embedTypeSyntax);

                            if (embedTypeName.StartsWith($"{PointerPrefix}<", StringComparison.Ordinal))
                                continue;

                            string embedPath = $"{path}.of({type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)}.{AddressPrefix}{GetUnsanitizedIdentifier(embedName)})";
                            bool foreign = !SymbolEqualityComparer.Default.Equals(embedType.ContainingAssembly, currentAssembly);

                            HashSet<string> boxMethods = foreign
                                ? StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodNames(embedType, currentAssembly)
                                : StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNames(embedTypeName, declCompilation, embedType.ContainingType?.Name);

                            // An extension this file's usings cannot see is reached through the forwarder the hop's own
                            // type has for it, which binds on the hop's box.
                            bool visible = !foreign || HostNamespaceVisible(embedType.ContainingType?.ContainingNamespace?.ToDisplayString() ?? "", packageNamespace);

                            foreach (string boxMethod in boxMethods.Where(name => !provided.Contains(name)))
                            {
                                // Go may select the name through another embed of the hop type, a pointer one this walk does
                                // not enter: `top struct{ *leaf; mid }` over `mid struct{ leaf }` promotes *leaf's method.
                                string first = (path.Length == 0 ? embedName : firstEmbed(path)).TrimStart('@');

                                if (GoSelectedEmbed(hopSymbol, GetUnsanitizedIdentifier(boxMethod), currentAssembly) is (true, var selected) && selected != first)
                                    continue;

                                levelNames.Add(boxMethod);

                                if (visible)
                                    embedHopDeepPaths[boxMethod] = embedPath;
                                else
                                    embedHopBoxMethods.Add(boxMethod);
                            }

                            if (foreign)
                            {
                                levelNames.UnionWith(StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(embedType, currentAssembly).Keys);
                                continue;
                            }

                            (StructDeclarationSyntax? embedDecl, Compilation? embedCompilation) = context.GetStructDeclaration(embedTypeName);

                            if (embedDecl is null || embedCompilation is null)
                                continue;

                            levelNames.UnionWith(embedDecl.GetExtensionMethods(embedCompilation).Select(method => GetSimpleName(method.Name)));
                            next.Add((embedType, embedDecl, embedCompilation, embedPath));
                        }
                    }

                    provided.UnionWith(levelNames);
                    level = next;
                }

                // The first hop's field name in `.of(global::go.p_package.top.Ꮡmid).of(...)`.
                static string firstEmbed(string path)
                {
                    int start = path.IndexOf(AddressPrefix, StringComparison.Ordinal) + AddressPrefix.Length;
                    return path[start..path.IndexOf(')', start)];
                }
            }

            // A pointer embed is not a struct's ONLY promotion source, so "one hop takes every
            // unbound member" holds only while it is the ONLY depth-1 embed. net/http's
            // `type breakableConn struct { net.Conn; *brokenState }` is the counter-example: Read,
            // Close, LocalAddr, RemoteAddr and the three deadline setters promote from the
            // INTERFACE embed, yet the single-hop arm claimed them all and emitted
            // `m_box.Value.brokenState.Value.Read(p)` — CS1929 ×7 naming brokenState from a
            // transport test, which is the several-pointer-embeds signature all over again, one
            // embed KIND further out.
            //
            // Go decides depth-1 promotion PER MEMBER, routing each name to the embed whose method
            // set declares it. So with MIXED embed kinds present, gate the hop on the members it
            // actually provides — box-receiver methods, value-receiver methods, and the deep paths
            // resolved above, plus a FOREIGN hop's metadata forms — and let everything else fall
            // through to the interface-field and value-embed arms below, exactly as it would if
            // there were no pointer embed at all. A member NEITHER arm places still lands on the
            // template's bare `m_box` default: a loud CS1929 naming it, never a silent wrong
            // receiver.
            //
            // With the pointer embed as the SOLE depth-1 embed there is nothing to decide — that
            // member's promotion is what type-checked the cast — so the gate stays null and the
            // unconditional path is byte-identical to what it always emitted.
            HashSet<string>? embedHopMemberNames = null;

            if (embedHops.Count == 1 &&
                ((structDecl?.GetEmbeddedValueHopNames(compilation!).Count ?? 0) > 0 || GetEmbeddedInterfaceFieldMembers(structType).Count > 0))
            {
                embedHopMemberNames = new HashSet<string>(embedHopBoxMethods, StringComparer.Ordinal);

                embedHopMemberNames.UnionWith(embedHopValueMethods);
                embedHopMemberNames.UnionWith(embedHopDeepPaths.Keys);

                INamedTypeSymbol? gateHopElement = StructDeclarationSyntaxExtensions.GetPointerEmbeds(structType)
                    .FirstOrDefault(embed => embed.Name == GetUnsanitizedIdentifier(embedHops[0].Name)).Type;

                if (gateHopElement is not null &&
                    !SymbolEqualityComparer.Default.Equals(gateHopElement.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly))
                {
                    // Read with the current assembly, as the hop's box methods are above: a granted test
                    // assembly's hop type has internal value methods the gate must route to it.
                    embedHopMemberNames.UnionWith(StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(gateHopElement, syntaxContext.SemanticModel.Compilation.Assembly).Keys);
                }
            }

            if (pointer)
            {
                // A POINTER-sourced interface cast (`var s Iface = &t`): the interface value must
                // alias the receiver box (Go's interface holds the *T), so emit the IжAdapter
                // wrapper instead of the value-boxing partial struct — which copies, and cannot
                // bind direct-ж receiver methods from a struct's `this` at all (CS1929).
                // Keyed, like forwardStaticCalls below, by the name each member forwards under (MethodInfo.ForwardMemberName).
                Dictionary<string, string> forwardReceivers = new(StringComparer.Ordinal);
                Dictionary<string, string> forwardStaticCalls = new(StringComparer.Ordinal);
                // Members bound through an embedded INTERFACE field. An unexported member of another
                // assembly's interface is callable on that field (a C# interface member is public), so
                // the template forwards it there instead of writing the inaccessible-marker stub.
                HashSet<string> interfaceFieldForwards = new(StringComparer.Ordinal);

                foreach (MethodInfo structMethod in structMethods ?? [])
                {
                    // A pointer-receiver ref extension has a RecvGenerator ж-twin that binds on the box;
                    // a plain value-receiver method needs the deref'd value (Go copies at the call). That
                    // method is one the struct DECLARES, so a nil box raises Go's (*T).M wrapper text,
                    // "value method pkg.T.M called using nil *T pointer", through golib's ValueMethodRecv,
                    // as the shells built at run time do (KnownIssues.md, a value method through a nil
                    // pointer). A promoted member never reaches this loop and keeps the nil-pointer fault.
                    // The text names the method as Go and the metadata spell it (`event`, not `@event`).
                    forwardReceivers[structMethod.Name] = structMethod.IsRefRecv
                        ? "m_box"
                        : $"{ValueMethodRecvCall(structMethod.Name)}.Value";
                }

                foreach (string boxReceiverName in structDecl?.GetBoxReceiverMethodNames(compilation!) ?? [])
                    forwardReceivers[boxReceiverName] = "m_box"; // direct-ж primary form binds the box itself

                // A referenced production struct can gain pointer-receiver methods from the current
                // test compilation's friend bridge. Those extensions are syntax-local even though the
                // struct declaration is metadata-only — which is exactly when the discovery above
                // hands back (null, null), so the scan (hoisted beside localImplNames, which needs
                // the same evidence for the sealing-marker classification) uses the CURRENT
                // compilation, keyed on the SIMPLE name: the bridge spells its box parameter through
                // whatever qualification its own file needs (`this ж<Replacer>` via an imported
                // alias, but `this ж<global::go.sync_package.poolChain>` once a `go/*` package in
                // the closure shadows the root namespace), never one fixed display form. A bridge
                // pointer-receiver ref extension binds the box through its RecvGenerator ж-twin, exactly as
                // IsRefRecv routes the local form above.
                if (structDecl is null)
                {
                    foreach (string boxReceiverName in bridgeBoxMethods)
                        forwardReceivers[boxReceiverName] = "m_box";

                    foreach (string refReceiverName in bridgeRefMethods)
                        forwardReceivers[refReceiverName] = "m_box";
                }

                // A FOREIGN struct (no local declaration — the pair is recorded locally because
                // the defining package never converts it: os never casts *File to io.Reader, so
                // fmt's Fscan(os.Stdin, …) has no exported adapter to reference — CS1503). Bind
                // forwarding from METADATA: the compiled assembly exposes every converter and
                // sibling-generator form as real symbols, so an extension on ж<T> binds the box
                // and everything else binds the deref'd value (ref extensions bind through the
                // ref-returning .Value).
                bool foreignStruct = structDecl is null && !SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly);

                if (foreignStruct && structType.ContainingType is INamedTypeSymbol packageClass)
                {
                    HashSet<string> boxBound = new(StringComparer.Ordinal);
                    HashSet<string> refBound = new(StringComparer.Ordinal);
                    // The value-receiver methods the foreign struct DECLARES (its receiver is the struct itself,
                    // by value): through a nil box each raises Go's (*T).M wrapper text, as the local arm above. A
                    // method its promoted-method class holds is promoted, and keeps the nil-pointer fault.
                    HashSet<string> valueDeclared = new(StringComparer.Ordinal);
                    INamedTypeSymbol? promotedHost = GoMethodHosts.PromotedHost(structType);

                    foreach (IMethodSymbol method in GoMethodHosts.PackageMethods(packageClass, structType))
                    {
                        if (!method.IsStatic || method.Parameters.Length == 0)
                            continue;

                        // A zh-extension binds cross-assembly only where this compilation can call it.
                        // The RecvGenerator twins of unexported methods are internal, visible to this
                        // METADATA scan but not to a consumer with no grant (elf's zstd_ReaderzhReader
                        // forwarded m_box.Read to zstd's internal twin, CS1929). A white-box TEST
                        // assembly holds production's InternalsVisibleTo grant, and an internal
                        // direct-ж method is the only one its adapter can forward to: mysql's tests
                        // assert `_ driver.Pinger = &mysqlConn{}`, and every member fell to
                        // `m_box.Value.Ping(ctx)` (CS1929 x6). See ForeignExtensionBinds.
                        if (StructDeclarationSyntaxExtensions.ForeignExtensionBinds(method, syntaxContext.SemanticModel.Compilation.Assembly) &&
                            method.Parameters[0].Type is INamedTypeSymbol recvType &&
                            recvType.Name == "ж" &&
                            recvType.TypeArguments.Length == 1 &&
                            IsForeignReceiverOf(recvType.TypeArguments[0], structType))
                        {
                            boxBound.Add(method.Name);
                        }

                        // A pointer-receiver ref extension called STATICALLY needs the ref keyword.
                        if (StructDeclarationSyntaxExtensions.ForeignExtensionBinds(method, syntaxContext.SemanticModel.Compilation.Assembly) &&
                            method.Parameters[0].RefKind == RefKind.Ref &&
                            IsForeignReceiverOf(method.Parameters[0].Type, structType))
                        {
                            refBound.Add(method.Name);
                        }

                        if (StructDeclarationSyntaxExtensions.ForeignExtensionBinds(method, syntaxContext.SemanticModel.Compilation.Assembly) &&
                            method.Parameters[0].RefKind == RefKind.None &&
                            IsForeignReceiverOf(method.Parameters[0].Type, structType) &&
                            !SymbolEqualityComparer.Default.Equals(method.ContainingType, promotedHost))
                        {
                            valueDeclared.Add(method.Name);
                        }
                    }

                    // A foreign package class in ANOTHER namespace segment (zstd_package lives
                    // in go.@internal) is not imported by the generated file, so its extensions
                    // are invisible to extension-method lookup (CS1929, elf's zstd_ReaderzhReader)
                    // — forward via the package-class STATIC call instead.
                    string emittingNamespace = packageNamespace;
                    string foreignNamespace = packageClass.ContainingNamespace?.ToDisplayString() ?? "";
                    bool staticForm = !string.Equals(foreignNamespace, emittingNamespace, StringComparison.Ordinal);

                    foreach (MethodInfo method in methods)
                    {
                        string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                        // A method the FRIEND BRIDGE contributes is not in the referenced assembly's
                        // metadata at all, so the METADATA scan above cannot see it and would fall
                        // this member back to `m_box.Value` — stranding the direct-ж extension
                        // receiver (CS1929). The bridge scan already bound it to the box; keep that.
                        // sync's export_test.go declares PushHead/PopTail on the production
                        // `*poolDequeue`/`*poolChain`, which is exactly this shape — and the ref
                        // form (crypto/tls's `unmarshal(this ref SessionState, …)`) binds
                        // the box through its RecvGenerator ж-twin the same way.
                        if (bridgeBoxMethods.Contains(simpleName) || bridgeRefMethods.Contains(simpleName))
                            continue;

                        // The metadata spell a C# keyword without its `@` (`event`, where the member reads `@event`).
                        string metadataName = GetUnsanitizedIdentifier(simpleName);
                        bool viaBox = boxBound.Contains(metadataName);
                        // A declared value method forwards a box ValueMethodRecv has checked: a nil one raises
                        // Go's wrapper text, where the box twin's own dereference would fault.
                        string box = valueDeclared.Contains(metadataName) ? ValueMethodRecvCall(simpleName) : "m_box";

                        // Only forward through a package-class STATIC when one actually binds this
                        // struct's box/ref. A PROMOTED interface method — debug/buildinfo's *xcoff.Section
                        // → io.ReaderAt, where Section EMBEDS the io.ReaderAt interface so ReadAt is
                        // promoted, not declared — has no such static, so `xcoff_package.ReadAt(m_box,…)`
                        // targets a nonexistent overload (CS1501). Fall to the box VALUE, invoking the
                        // struct's own PUBLIC promoted method (`m_box.Value.ReadAt(…)`).
                        if (staticForm && (viaBox || refBound.Contains(metadataName)))
                        {
                            string recvArg = viaBox ? box : $"ref {box}.Value";
                            forwardStaticCalls[simpleName] = $"{GoMethodHosts.StaticClass(structType, metadataName)}.{simpleName}";
                            forwardReceivers[simpleName] = recvArg;
                        }
                        else
                        {
                            forwardReceivers[simpleName] = viaBox ? box : $"{box}.Value";
                        }
                    }

                    // An interface member the foreign struct PROMOTES through a VALUE-embedded field
                    // (parse's `RangeNode` embeds `BranchNode`; the exported `String` lives on BranchNode,
                    // not RangeNode) has no extension on the struct's OWN package class, so the fallback
                    // `m_box.Value.String()` is CS1929. Forward through the embed's package-class STATIC
                    // (`parse_package.String(ref m_box.Value.BranchNode)`) — the embed's namespace is not
                    // imported here (only `using go;`), so the instance form cannot resolve the extension,
                    // exactly as the staticClass arm above handles the struct's own foreign extensions.
                    Dictionary<string, RefKind> structOwnMethods = StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods((INamedTypeSymbol)structType, syntaxContext.SemanticModel.Compilation.Assembly);

                    foreach ((string embedName, INamedTypeSymbol embedType) in StructDeclarationSyntaxExtensions.GetForeignValueEmbeds((INamedTypeSymbol)structType))
                    {
                        if (embedType.ContainingType is null)
                            continue;

                        Dictionary<string, RefKind> embedMethods = StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(embedType, syntaxContext.SemanticModel.Compilation.Assembly);

                        foreach (MethodInfo method in methods)
                        {
                            string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                            // Only reroute a genuinely PROMOTED member still on the plain m_box.Value
                            // fallback: the struct binds it neither directly (box/ref/value) nor via an
                            // already-resolved hop, and the embed publicly declares it.
                            if (!embedMethods.TryGetValue(simpleName, out RefKind embedRefKind) ||
                                boxBound.Contains(simpleName) ||
                                structOwnMethods.ContainsKey(simpleName) ||
                                !forwardReceivers.TryGetValue(simpleName, out string? currentReceiver) ||
                                currentReceiver != "m_box.Value" ||
                                !ForeignSelectionPasses((INamedTypeSymbol)structType, embedName, embedType, GetUnsanitizedIdentifier(simpleName), syntaxContext.SemanticModel.Compilation.Assembly))
                            {
                                continue;
                            }

                            string receiverPrefix = embedRefKind switch
                            {
                                RefKind.Ref => "ref ",
                                RefKind.In => "in ",
                                _ => ""
                            };

                            forwardStaticCalls[simpleName] = $"{GoMethodHosts.StaticClass(embedType, simpleName)}.{simpleName}";
                            forwardReceivers[simpleName] = $"{receiverPrefix}m_box.Value.{EscapeCsKeyword(embedName)}";
                        }
                    }

                    // An interface member the foreign struct PROMOTES through a POINTER embed —
                    // net/http/internal's FlushAfterChunkWriter embeds *bufio.Writer; bufio.ReadWriter
                    // embeds BOTH *Reader and *Writer (recorded downstream by net/http and httputil):
                    // the member lives on the EMBED's ж-extensions (direct-ж primaries or public
                    // RecvGenerator twins), so the plain m_box.Value fallback binds nothing (CS1061).
                    // Forward through the embedded box FIELD (`m_box.Value.Writer.Write(p)`) — Go
                    // promotes the embed's full pointer method set into *T's. With SEVERAL pointer
                    // embeds each member routes to the UNIQUE embed declaring it (Go's promotion
                    // ambiguity rules reject the rest at depth one). An embed package class outside
                    // this file's extension-lookup reach (not the emitting namespace, the shared root
                    // namespace, or an enclosing segment) forwards via its package-class STATIC with
                    // the box as the receiver argument, mirroring the struct's own foreign arm above.
                    List<(string Name, INamedTypeSymbol Type)> foreignPointerEmbeds = StructDeclarationSyntaxExtensions.GetPointerEmbeds(structType);

                    if (foreignPointerEmbeds.Count > 0)
                    {
                        List<(string Name, INamedTypeSymbol Type, HashSet<string> BoxMethods)> embedBoxMethods = foreignPointerEmbeds
                            .Select(embed => (embed.Name, embed.Type, StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodNames(embed.Type, syntaxContext.SemanticModel.Compilation.Assembly)))
                            .ToList();

                        foreach (MethodInfo method in methods)
                        {
                            string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                            // Only reroute a member still on the plain m_box.Value fallback
                            // (mirrors the value-embed arm's gating above).
                            if (boxBound.Contains(simpleName) ||
                                structOwnMethods.ContainsKey(simpleName) ||
                                !forwardReceivers.TryGetValue(simpleName, out string? pointerEmbedReceiver) ||
                                pointerEmbedReceiver != "m_box.Value")
                            {
                                continue;
                            }

                            List<(string Name, INamedTypeSymbol Type, HashSet<string> BoxMethods)> declaringEmbeds = embedBoxMethods
                                .Where(embed => embed.BoxMethods.Contains(simpleName) &&
                                    ForeignSelectionPasses((INamedTypeSymbol)structType, embed.Name, embed.Type, GetUnsanitizedIdentifier(simpleName), syntaxContext.SemanticModel.Compilation.Assembly))
                                .ToList();

                            if (declaringEmbeds.Count != 1)
                                continue;

                            (string pointerEmbedName, INamedTypeSymbol pointerEmbedType, _) = declaringEmbeds[0];
                            string pointerEmbedNamespace = pointerEmbedType.ContainingType?.ContainingNamespace?.ToDisplayString() ?? "";

                            if (!HostNamespaceVisible(pointerEmbedNamespace, packageNamespace))
                            {
                                forwardStaticCalls[simpleName] = $"{GoMethodHosts.StaticClass(pointerEmbedType, simpleName)}.{simpleName}";
                            }

                            forwardReceivers[simpleName] = $"m_box.Value.{EscapeCsKeyword(pointerEmbedName)}";
                        }
                    }

                    // Any member STILL on the m_box.Value fallback after the arms above binds, when the foreign struct's
                    // cross-package class has one, to the forwarder StructTypeTemplate minted there that takes the box:
                    // `{pkg}ᴛ{S}ᴛxpkg.M(this ж<S>)`. That class holds a ж<S> overload for EVERY promoted method, value-,
                    // ref- and box-receiver alike, and its promoted-member list reads only marked embeds, so the arm
                    // binds whatever Go promotes that no arm above resolved, through the real embed path, and never a
                    // named field. The case it was written for is a method whose own declaration takes a heap BOX
                    // (`M⁔(/*this*/ ж<E>)`, a pointer receiver that escapes), which the value-embed arm cannot route:
                    // apimachinery's TypeMeta.GetObjectKind returns its receiver, and every k8s API type converted to
                    // runtime.Object outside its own package was CS1929 (bytes.Buffer.String is the same shape). By the
                    // same rule it binds a promotion two levels down through value embeds from other packages, and a
                    // member the pointer-embed arm declines because a named *X field and a real *E embed both declare
                    // it (that one already compiled, through the class's value overload). Last, so arms above win.
                    if (GoMethodHosts.CrossPackageForwarderClass((INamedTypeSymbol)structType) is INamedTypeSymbol xpkgClass)
                    {
                        string xpkgName = xpkgClass.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

                        foreach (MethodInfo method in methods)
                        {
                            string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                            if (boxBound.Contains(simpleName) ||
                                structOwnMethods.ContainsKey(simpleName) ||
                                !forwardReceivers.TryGetValue(simpleName, out string? xpkgReceiver) ||
                                xpkgReceiver != "m_box.Value")
                            {
                                continue;
                            }

                            bool boxForwarder = xpkgClass.GetMembers(simpleName).OfType<IMethodSymbol>().Any(forwarder =>
                                forwarder is { IsExtensionMethod: true, Parameters: [{ RefKind: RefKind.None, Type: INamedTypeSymbol { Name: "ж", TypeArguments: [ITypeSymbol boxed] } }, ..] } &&
                                SymbolEqualityComparer.Default.Equals(boxed.OriginalDefinition, structType.OriginalDefinition) &&
                                StructDeclarationSyntaxExtensions.ForeignExtensionBinds(forwarder, syntaxContext.SemanticModel.Compilation.Assembly));

                            if (!boxForwarder)
                                continue;

                            forwardStaticCalls[simpleName] = $"{xpkgName}.{simpleName}";
                            forwardReceivers[simpleName] = "m_box";
                        }
                    }
                }

                // `m_box.Value(...)` on a pointer to a func type calls the func: Value is a property of ж<T>, and C# calls a
                // property whose type is a delegate. The converter marks a method Value where its receiver is the pointer;
                // one declared on the func type itself keeps its name, and is called on the func.
                if (structType.TypeKind == TypeKind.Delegate && !forwardStaticCalls.ContainsKey("Value"))
                    forwardReceivers["Value"] = $"{ValueMethodRecvCall("Value")}.Value";

                // Interface members with NO struct method forward through a single embedded-pointer
                // hop, mirroring the value-form template (Go method promotion through `*abi.Type`).
                if (embedHops.Count == 1)
                {
                    foreach (MethodInfo method in methods)
                    {
                        string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                        // MIXED embed kinds: the hop takes only what it provides (see
                        // embedHopMemberNames); the rest falls to the arms below.
                        if (embedHopMemberNames is not null && !embedHopMemberNames.Contains(simpleName))
                            continue;

                        // Go selects it through another embed (GoSelectedEmbed).
                        if (hopExcluded.Contains(GetSimpleName(method.Name).TrimStart('@')))
                            continue;

                        if (!forwardReceivers.ContainsKey(simpleName))
                        {
                            if (embedHopDeepPaths.TryGetValue(simpleName, out string? deepPath))
                                forwardReceivers[simpleName] = $"m_box.Value.{embedHop}{deepPath}";
                            else
                                forwardReceivers[simpleName] = embedHopBoxMethods.Contains(simpleName) ? $"m_box.Value.{embedHop}" : $"m_box.Value.{embedHop}.Value";
                        }
                    }
                }
                else if (multiEmbedHopPaths.Count > 0)
                {
                    // SEVERAL embedded pointers: only a member the per-embed index resolved forwards
                    // (see GetMultiEmbedHopPaths). One it cannot place stays unbound and falls to the
                    // template's `m_box` default exactly as before — a loud CS1929 naming the member,
                    // never a silent wrong receiver.
                    foreach (MethodInfo method in methods)
                    {
                        string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                        if (!forwardReceivers.ContainsKey(simpleName) && multiEmbedHopPaths.TryGetValue(simpleName, out string? hopPath))
                            forwardReceivers[simpleName] = $"m_box.Value.{hopPath}";
                    }
                }

                // DEPTH-1 promotion through a VALUE embed is resolved first, then the embedded INTERFACE fields below, then
                // deeper value embeds: Go's shallower-embed-wins rule. Within depth 1 the order decides nothing, since Go
                // rejects a member two embeds promote and an ordinary field named as its type (dwarf's `type PtrType struct
                // { CommonType; Type Type }`) is not an embed (GetEmbeddedInterfaceFieldMembers).
                bindThroughValueEmbeds(maxDepth: 1);

                // Interface members may also promote through embedded INTERFACE field(s) —
                // zip's `type nopCloser struct { io.Writer }`: Write lives on the FIELD's
                // interface value (Go promotes its method set), Close on the struct. Forward
                // still-unbound members through the field whose interface declares them:
                // `m_box.Value.Writer.Write(…)`. The converter emits embeds as real fields and marks
                // them, so the symbol sees them. With SEVERAL embedded interface
                // fields (httputil's `dumpConn` embeds io.Writer AND io.Reader, adapted to
                // net.Conn) each member routes to the UNIQUE field declaring it — Go's
                // promotion ambiguity rules reject a member two fields declare unless the
                // struct overrides it, which forwardReceivers already resolved above.
                List<(string FieldName, HashSet<string> Members)> embeddedIfaceFieldMembers = GetEmbeddedInterfaceFieldMembers(structType);

                if (embeddedIfaceFieldMembers.Count > 0)
                {
                    foreach (MethodInfo method in methods)
                    {
                        string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                        if (forwardReceivers.ContainsKey(simpleName))
                            continue;

                        List<(string FieldName, HashSet<string> Members)> declaringFields = embeddedIfaceFieldMembers
                            .Where(field => field.Members.Contains(simpleName.TrimStart('@')))
                            .ToList();

                        if (declaringFields.Count == 1)
                        {
                            forwardReceivers[simpleName] = $"m_box.Value.{EscapeCsKeyword(declaringFields[0].FieldName)}";
                            interfaceFieldForwards.Add(simpleName);
                        }
                    }
                }

                // Interface members may instead promote through embedded VALUE struct(s) whose
                // methods are pointer-receiver extensions — dwarf's `type VoidType struct
                // { CommonType }` with `func (c *CommonType) Common()`, including CHAINED embeds
                // (`UintType → BasicType → CommonType`) — CS1929 ×18. The TypeGenerator heap-boxes
                // each embedded field with a public static ref accessor, so the adapter projects
                // the receiver box hop by hop onto the field's box:
                // `m_box.of(UintType.ᏑBasicType).of(BasicType.ᏑCommonType).Common()`. Direct-ж
                // methods bind on the projected box; everything else binds through its deref'd
                // .Value (ref extensions bind on the ref-returning Value, matching the pointer-hop
                // dichotomy above). Each level follows a SINGLE value embed (Go's promotion
                // ambiguity rules make multi-embed satisfaction rare), bounded to 4 hops.
                //
                // Run in TWO passes (see the depth-1 call sited above the interface-field arm): the
                // depth-1 level comes before that arm, everything deeper
                // stays below it. A member already bound is skipped, so the second pass only picks up
                // what the first two left.
                bindThroughValueEmbeds(maxDepth: 4);

                void bindThroughValueEmbeds(int maxDepth)
                {
                    foreach (MethodInfo method in methods)
                    {
                        string methodName = method.ForwardMemberName(GetSimpleName(method.Name));

                        if (forwardReceivers.ContainsKey(methodName))
                            continue;

                        string receiver = "m_box";
                        StructDeclarationSyntax? currentDecl = structDecl;
                        // The compilation that owns currentDecl's tree, followed down the hops with it.
                        Compilation? currentCompilation = compilation;
                        string currentTypeName = structName;
                        INamedTypeSymbol? currentTypeSymbol = structType as INamedTypeSymbol;

                        // A generic struct's adapter is over the struct's own parameters, `cacheжLocker<K, V>`, or, as a
                        // closed carrier, over one instantiation; the projection names the type the same way.
                        if (currentTypeSymbol is { IsGenericType: true })
                        {
                            if (!closed)
                                currentTypeSymbol = currentTypeSymbol.OriginalDefinition;

                            currentTypeName = currentTypeSymbol.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                        }

                        for (int depth = 0; depth < maxDepth && currentDecl is not null; depth++)
                        {
                            List<(string Name, string TypeName)> valueEmbedHops = currentDecl.GetEmbeddedValueHopNames(currentCompilation!);

                            if (valueEmbedHops.Count != 1)
                                break;

                            (string embedName, string embedTypeName) = valueEmbedHops[0];

                            // Go selects it through another embed (GoSelectedEmbed), a pointer one here: the only value
                            // embed is no reason to take it, whatever that embed holds further down.
                            // `struct{ lib.PFar; *WPN }` went to PFar's Decode where Go calls the shallower one WPN has.
                            if (currentTypeSymbol is not null &&
                                GoSelectedEmbed(currentTypeSymbol, GetSimpleName(method.Name).TrimStart('@'), syntaxContext.SemanticModel.Compilation.Assembly) is (true, string selected) &&
                                selected.TrimStart('@') != embedName.TrimStart('@'))
                            {
                                break;
                            }

                            // Resolve the embedded field's TYPE SYMBOL from the current struct symbol —
                            // the converter emits the embed as a `partial ref {Type} {Name}` property (and
                            // the TypeGenerator a boxed backing field), so the member named `embedName`
                            // carries the embed type. Needed to probe a FOREIGN embed's methods in
                            // METADATA when it has no local syntax declaration (see below).
                            INamedTypeSymbol? embedTypeSymbol = currentTypeSymbol?
                                .GetMembers(GetUnsanitizedIdentifier(embedName))
                                .Select(member => member switch
                                {
                                    IPropertySymbol property => property.Type,
                                    IFieldSymbol field => field.Type,
                                    _ => null
                                })
                                .OfType<INamedTypeSymbol>()
                                .FirstOrDefault();

                            // The projecting class qualifier is a real identifier position — escape a
                            // keyword-named type (`@fixed.Ꮡn`, not the parse-breaking `fixed.Ꮡn`).
                            receiver = $"{receiver}.of({EscapeCsKeyword(currentTypeName)}.{AddressPrefix}{GetUnsanitizedIdentifier(embedName)})";
                            (currentDecl, Compilation? embedCompilation) = context.GetStructDeclaration(embedTypeName);
                            currentCompilation = embedCompilation;
                            // Below a generic struct the declared spelling names that struct's parameters; the symbol has the arguments.
                            currentTypeName = currentTypeSymbol is { IsGenericType: true } && embedTypeSymbol is not null
                                ? embedTypeSymbol.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)
                                : embedTypeName;
                            currentTypeSymbol = embedTypeSymbol;

                            if (StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNames(embedTypeName, syntaxContext.SemanticModel.Compilation, embedTypeSymbol?.ContainingType?.Name).Contains(methodName))
                            {
                                forwardReceivers[methodName] = receiver;
                                break;
                            }

                            // The embed method may be a FOREIGN direct-ж extension visible only in
                            // METADATA — a syntax-tree scan cannot see it (database/sql's driverConn
                            // value-embeds sync.Mutex, whose Lock/Unlock are `this ж<Mutex>` extensions in
                            // the compiled sync assembly). Bind the box hop exactly as a local direct-ж
                            // primary does — `m_box.of(driverConn.ᏑMutex).Lock()`, matching the converter's
                            // own call-site form — instead of the bare `m_box.Lock()` fallback (CS1929).
                            if (embedTypeSymbol is not null &&
                                StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodNames(embedTypeSymbol).Contains(methodName))
                            {
                                // The embed's host classes live in ITS package's namespace, which the
                                // generated file does not import when that namespace is neither this
                                // one nor an ancestor of it (a user type embedding a struct from a
                                // sibling module package: `go` cannot see `go.<module>`'s extensions,
                                // CS1929). Forward through the host's STATIC call there, exactly as the
                                // pointer-embed arm above does.
                                string embedNamespace = embedTypeSymbol.ContainingType?.ContainingNamespace?.ToDisplayString() ?? "";

                                if (!HostNamespaceVisible(embedNamespace, packageNamespace))
                                {
                                    forwardStaticCalls[methodName] = $"{GoMethodHosts.StaticClass(embedTypeSymbol, methodName)}.{methodName}";
                                }

                                forwardReceivers[methodName] = receiver;
                                break;
                            }

                            if (currentDecl is not null && embedCompilation is not null &&
                                currentDecl.GetExtensionMethods(embedCompilation).Any(m => GetSimpleName(m.Name) == methodName))
                            {
                                forwardReceivers[methodName] = $"{receiver}.Value";
                                break;
                            }

                            // The hop type may promote the member from an embedded INTERFACE of its
                            // OWN — net/http's `closeWriteTestConn` value-embeds `rwTestConn`, which
                            // embeds `io.Reader` and `io.Writer`, so Read and Write live on those
                            // FIELDS' interface values. The depth-1 interface arm above looks at the
                            // adapted struct's own fields only, so both members stayed unbound and
                            // fell to the bare `m_box.Read(p)` default (CS1929 ×2). Ask the same
                            // question at every hop level, keeping the arms in the same order the
                            // outer ladder uses — the hop's own methods first, its embedded
                            // interfaces next, a deeper value embed after that — which is Go's
                            // shallower-wins rule applied one level down. A name SEVERAL of the
                            // hop's interface fields declare is promoted from none of them (Go
                            // rejects the tie), so it is left for the loud default.
                            if (currentTypeSymbol is not null)
                            {
                                // A field this assembly cannot reach binds nothing (CS0122): another package's
                                // unexported embed, `Hidden struct{ namer }`. The last arm binds the embed's own member.
                                List<(string FieldName, HashSet<string> Members)> hopIfaceFields = GetEmbeddedInterfaceFieldMembers(currentTypeSymbol)
                                    .Where(field => field.Members.Contains(methodName.TrimStart('@')) && FieldReachable(currentTypeSymbol, field.FieldName, syntaxContext.SemanticModel.Compilation.Assembly))
                                    .ToList();

                                if (hopIfaceFields.Count == 1)
                                {
                                    forwardReceivers[methodName] = $"{receiver}.Value.{EscapeCsKeyword(hopIfaceFields[0].FieldName)}";
                                    interfaceFieldForwards.Add(methodName);
                                    break;
                                }
                            }
                        }
                    }
                }

                // PROMOTED members (an embedded INTERFACE field — sort's `type reverse struct
                // { Interface }`) forward through the interface field itself, mirroring the
                // value-form template's promoted arm (`m_box.Len()` has nothing to bind — CS1929).
                // The Promoted flag may live on the pair's SIBLING attribute instance. The FIELD
                // carries the Go embed name — the Δ-stripped simple name when the interface TYPE
                // was collision-renamed (`m_box.Value.ΔHandler` binds nothing, CS1061 — slogtest).
                bool pairPromoted = promoted || promotedPairs.Contains($"{structType.ToDisplayString()}|{interfaceType.ToDisplayString()}");
                bool genericPromoted = structType is INamedTypeSymbol { IsGenericType: true } && promotedPairs.Contains($"{structType.OriginalDefinition.ToDisplayString()}|{interfaceType.ToDisplayString()}");

                if (pairPromoted || genericPromoted)
                {
                    // A same-name interface promoted from below a struct embed is the struct's `ΔName` member, which the
                    // value form reads too (ResolveEmbedFieldName): x/net's ipv4/ipv6 PacketConn.
                    // One behind a shallower field of its name has no accessor on the struct, and is read at its path.
                    string interfaceFieldName = HiddenEmbedPath(structType, interfaceType) ?? GetDeltaLedGoName(interfaceType) ??
                        (ResolveEmbedFieldName(structType, interfaceType) is { } resolved && PromotesFieldThroughStructEmbeds(structType, interfaceType) ? resolved : null) ??
                        AliasEmbedFieldName(structType, interfaceType) ??
                        // The field of an embedded `Asks[int]` is Asks.
                        GetSimpleName(interfaceType is INamedTypeSymbol { IsGenericType: true } ? EscapeCsKeyword(interfaceType.Name) : interfaceName, dropCollisionPrefix: true);

                    foreach (MethodInfo method in methods)
                    {
                        string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                        // A receiver bound above for a member of another assembly, which this one cannot reach there, would
                        // be a stub. The value form calls the interface field for it, and so does this. A generic struct's
                        // promotion is recorded at its definition, and its other members are bound above or below.
                        if (pairPromoted && !forwardReceivers.ContainsKey(simpleName) || method.IsInaccessibleMarker && method.ForwardTargetReachable != true)
                        {
                            forwardReceivers[simpleName] = $"m_box.Value.{EscapedPath(interfaceFieldName)}";
                            // Bound through an interface field: the field's member is public in C#, so the
                            // inaccessible-marker stub must not pre-empt this forward (see the arms above).
                            interfaceFieldForwards.Add(simpleName);
                        }
                    }
                }

                // LAST, for a member no arm above bound (it would fall to the bare `m_box` default): a member Go promotes
                // through another assembly's exported struct over fields that assembly does not export (`Handle struct{
                // holder }` over `holder struct{ decoderI }`, `Hidden struct{ namer }`). Nothing past that struct binds from
                // here (CS0122), so the forward walks to it and calls the instance member go2cs-gen wrote there, as the
                // converter's own call site does: `m_box.Value.Handle.Decode()`, `m_box.Value.Outer.Handle.Decode()`.
                if (structType is INamedTypeSymbol walkType)
                {
                    foreach (MethodInfo method in methods)
                    {
                        string simpleName = method.ForwardMemberName(GetSimpleName(method.Name));

                        // The converter's record says which one Go calls (ForeignPromotions).
                        if (forwardReceivers.ContainsKey(simpleName) || method.ForeignPromotion is not null)
                            continue;

                        string? foreignPath = ForeignInstanceMemberPath(walkType, GetSimpleName(method.Name).TrimStart('@'), syntaxContext.SemanticModel.Compilation.Assembly, out string? rival);

                        if (foreignPath is not null && rival is not null)
                            ReportUnrankedMember(context, attributeSyntax, walkType, GetSimpleName(method.Name).TrimStart('@'), foreignPath, rival, unrankedMembers);

                        if (foreignPath is not null)
                            forwardReceivers[simpleName] = $"m_box.Value.{foreignPath}";
                        else if (walkType.IsGenericType && EmbeddedInterfacePath(walkType, GetSimpleName(method.Name).TrimStart('@'), syntaxContext.SemanticModel.Compilation.Assembly) is { } interfacePath)
                            forwardReceivers[simpleName] = $"m_box.Value.{interfacePath}";
                    }
                }

                methods = methods.Select(method => method is { IsInaccessibleMarker: true, ForeignPromotion: null } && method.ForwardTargetReachable != true &&
                                                   !interfaceFieldForwards.Contains(method.ForwardMemberName(GetSimpleName(method.Name)))
                    ? calledInEmbeddedInterface(method)
                    : method).ToList();

                // STRUCT scope by name-exportedness OR declared syntax modifier (the TypeGenerator's
                // `public partial` is a SIBLING generator's output - invisible to this one's symbol,
                // the single-pass limitation); INTERFACE scope by symbol:
                // the golib `error` interface is lowercase yet PUBLIC (its symbol comes from
                // METADATA, so DeclaredAccessibility is reliable), and the name heuristic
                // made io/fs's PathErrorжerror internal - unreachable from os (CS0122 x40).
                // Interface side is symbol-OR-name for the same reason: a SAME-assembly interface
                // (CrossPkgLib.Reporter) gets its public modifier from a sibling generator too.
                string adapterScope = AdapterSidePublic(structType, structName) && AdapterSidePublic(interfaceType, interfaceName) ? "public" : "internal";

                // A LOCAL GENERIC struct (crypto/elliptic's nistCurve[Point nistPoint[Point]]) adapts
                // through ONE generic adapter class over its OPEN type parameters —
                // `nistCurveжCurve<Point> : Curve where Point : nistPoint<Point>` wrapping
                // `ж<nistCurve<Point>>` — that the converter instantiates as
                // `new nistCurveжCurve<ж<P224Point>>(box)`. structName is already the OPEN form
                // (GetFullTypeName spells `nistCurve<Point>`, the type-PARAMETER name), so the
                // class NAME drops to the bare simple name (`nistCurve`) and the `<Point>` list
                // plus the struct's own constraint ride SEPARATELY. The per-instantiation records
                // all collapse to the same open pair here — emit the class once (a second is
                // CS0102).
                //
                // A FOREIGN GENERIC struct is HANDLED, and handled DIFFERENTLY: it takes a
                // NON-generic adapter over the CLOSED instantiation the record names, keyed on that
                // instantiation, with the wrapped type fully qualified. The open-generic route is
                // not merely awkward there, it is unrepresentable — measured on the corpus's first
                // foreign-and-generic pair, `internal/sync.HashTrieMap[any, any]` against sync's own
                // `mapInterface` (Go 1.24.13, sync/map_reference_test.go:32):
                //
                //   * NOT a constraint problem. The converted `partial struct HashTrieMap<K, V>`
                //     declares NO constraint at all, so GetGenericConstraintClause would render "".
                //   * The MEMBER TYPING is what blocks it. mapInterface is NON-generic and every
                //     member is typed at the closed arguments (`Load(any) (any, bool)`), while the
                //     struct's own extensions are typed at the parameters (`Load<K, V>(this
                //     ж<HashTrieMap<K, V>>, K key)`). An adapter generic over `<K, V>` would have to
                //     implement `Load(object)` by passing that `object` where `K` is expected —
                //     CS1503 for every member, for every K that is not object.
                //   * Go's own rule is why this is general rather than incidental: a generic
                //     instantiation satisfies a NON-generic interface only when its substituted
                //     signatures match exactly, so when the interface mentions the type arguments
                //     EXACTLY ONE instantiation can ever satisfy it. A per-instantiation adapter is
                //     what the semantics already describe. (When the interface does NOT mention them
                //     — the nistCurve/Curve shape — every instantiation satisfies it, which is the
                //     local branch above and stays generic.)
                //
                // Two DIFFERENT closed instantiations of one foreign generic against one interface
                // compose one name (`sync_HashTrieMapжmapInterface`), and a generic interface makes
                // that reachable from Go. A name derived from the arguments cannot be kept in sync:
                // the converter composes the same name at the cast site and spells them in GO-ALIAS
                // form (`any`) where this generator spells them in C# keyword form (`object`). The
                // record carries a NUMBER instead (adapterNumber, above), and the key below is the
                // CLOSED instantiation rather than the open definition, so each record has its class.
                string adapterBaseName = structName;
                string adapterTypeParameters = "";
                string adapterConstraintClause = "";
                string? foreignClosedStructName = null;
                string? localClosedStructName = null;

                if (structType is INamedTypeSymbol { IsGenericType: true } genericStructType)
                {
                    if (holdsConstructedType)
                    {
                        // An interface over more parameters than the type (TargetArguments, InterfaceTypeArguments): ONE adapter
                        // over them, wrapping the type constructed from them.
                        if (!emittedGenericPointerAdapters.Add($"wider|{genericStructType.ToDisplayString()}|{interfaceName}"))
                            continue;

                        adapterBaseName = genericStructType.Name;
                        localClosedStructName = genericStructType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                        foreignClosedStructName = foreignStruct ? localClosedStructName : null;
                        adapterTypeParameters = widerTypeParameters;
                        adapterConstraintClause = widerConstraintClause;
                    }
                    else if (foreignStruct && SymbolEqualityComparer.Default.Equals(genericStructType, genericStructType.OriginalDefinition))
                    {
                        // A FOREIGN generic's DEFINITION: the converter recorded the open typeof form
                        // (`GoImplement(typeof(Expected<>), typeof(Field), Pointer = true)`) because every
                        // member the interface requires is declared without the definition's type
                        // parameters, so every instantiation satisfies it the same way (the converter's
                        // foreignGenericAdapterIsOpen). One GENERIC adapter over the open parameters,
                        // package-qualified like every foreign adapter (`fieldlib_ExpectedжField<T>`),
                        // and the cast sites instantiate it (`new fieldlib_ExpectedжField<@string>(…)`).
                        // The closed route below gives two instantiations of one such pair a single
                        // un-suffixed name, one class twice (tsc's internal/module, C33).
                        if (!emittedGenericPointerAdapters.Add($"open|{genericStructType.ToDisplayString()}|{interfaceName}"))
                            continue;

                        adapterBaseName = genericStructType.Name;
                        foreignClosedStructName = GlobalQualify(genericStructType.ToDisplayString());
                        adapterTypeParameters = $"<{string.Join(", ", genericStructType.TypeParameters.Select(typeParameter => typeParameter.Name))}>";
                        adapterConstraintClause = GetGenericConstraintClause(genericStructType.TypeParameters);
                    }
                    else if (foreignStruct)
                    {
                        if (!emittedGenericPointerAdapters.Add($"closed|{genericStructType.ToDisplayString()}|{interfaceName}|{ordinal}"))
                            continue;

                        // The adapter identifier is minted from the symbol's BARE name — never from
                        // a display string, which spells a generic `Name<typeArgs>` and would land
                        // the argument list INSIDE the class identifier (CS0692 plus the
                        // CS0708/CS0540/CS0548/CS0050 cascade, 32 errors in one file).
                        adapterBaseName = genericStructType.Name;

                        // The WRAPPED type takes the symbol's own display string, which carries the
                        // namespace and containing types. GetFullTypeName's generic case renders
                        // `Name<typeArgs>` and drops everything left of the name, so GlobalQualify
                        // found no `go.` prefix to qualify and `ж<HashTrieMap<object, object>>`
                        // resolved to nothing (CS0246). Qualified HERE rather than in the shared
                        // helper so every existing caller of GetFullTypeName stays byte-identical.
                        foreignClosedStructName = GlobalQualify(genericStructType.ToDisplayString());
                    }
                    else if (closed)
                    {
                        // A LOCAL generic's CLOSED CARRIER: a non-generic adapter over the one
                        // instantiation, `boxжvaluer` wrapping `ж<box<point>>`. The identifier is the
                        // symbol's bare name, as on the foreign closed route above, and the wrapped type is
                        // spelled in full so the argument list resolves from anywhere in the assembly.
                        if (!emittedGenericPointerAdapters.Add($"closed|{genericStructType.ToDisplayString()}|{interfaceName}|{ordinal}"))
                            continue;

                        adapterBaseName = genericStructType.Name;
                        localClosedStructName = genericStructType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                    }
                    else
                    {
                        if (!emittedGenericPointerAdapters.Add($"{genericStructType.OriginalDefinition.ToDisplayString()}|{interfaceName}"))
                            continue;

                        adapterBaseName = genericStructType.Name;
                        adapterTypeParameters = $"<{string.Join(", ", genericStructType.TypeParameters.Select(typeParameter => typeParameter.Name))}>";
                        adapterConstraintClause = GetGenericConstraintClause(genericStructType.TypeParameters);
                    }
                }
                else if (holdsConstructedType)
                {
                    // A type with no type parameters behind a generic interface: one adapter over the interface's own.
                    if (!emittedGenericPointerAdapters.Add($"wider|{structType.ToDisplayString()}|{interfaceName}"))
                        continue;

                    localClosedStructName = structType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                    adapterTypeParameters = widerTypeParameters;
                    adapterConstraintClause = widerConstraintClause;
                }
                else if (!emittedPointerPairs.Add($"{structType.ToDisplayString()}|{interfaceType.ToDisplayString()}|{ordinal}"))
                {
                    continue;
                }

                // A FOREIGN generic's CLOSED instantiation whose type ARGUMENTS name a type this assembly
                // keeps internal cannot be wrapped by a public adapter: the constructor takes
                // `ж<HandlerFuncs<ж<pod>, ObjectΔshapeDyn<ж<pod>>>>` with `pod` internal to the consumer,
                // which is CS0051 in the generated file. Both SIDES read public (the foreign struct and
                // the foreign interface), so the side rule above cannot see it; the arguments decide.
                // Scoped to the foreign closed route so every other adapter keeps its scope byte for byte.
                if (foreignClosedStructName is not null && adapterTypeParameters.Length == 0 && !TypeArgumentsPublic(structType))
                    adapterScope = "internal";

                // The STRUCT side of a FOREIGN adapter's name: package-qualified, and composed from
                // the bare name on the closed-generic path (where structName still carries the
                // argument list) and from the simple name everywhere else.
                string adapterGroupKey = PointerAdapterGroupKey(structType, interfaceType, packageClassName, context.Compilation);
                string foreignAdapterBaseName = AdapterAxisStructPart($"{ForeignPackagePrefix(structType)}{(foreignClosedStructName is null ? GetSimpleName(structName) : adapterBaseName)}", structType, adapterGroupKey, pointerAxisDepths.Structs);

                // ⚠ THE PROJECTED-RESULT WRAP. A member whose DECLARED result is an interface that
                // the forwarded Go method does not return hands back the receiver box, which is
                // CS0266 inside the generated file — crypto/mlkem's `EncapsulationKey() E` with E
                // bound to the projection. Wrap it in the RESULT interface's own adapter.
                //
                // ⚠ THE TWO SIDES OF THE KEY AGREE BECAUSE THE QUALIFIER DISTRIBUTES OVER THE STRING,
                // which is weaker than what this comment claimed until C1 checked it (mailbox
                // f89515008 §4). The claim was "both sides are composed by the SAME pair of helpers";
                // only the MAP side is. The lookup side is SLICED out of the box's own text —
                // `forwardedReturnType[(boxOpen + 1)..^1]`, the characters between `ж<` and `>`.
                //
                // They match because GlobalQualify is a whole-string regex replace, so it rewrites
                // every root type reference INSIDE the box exactly as it would standing alone. That
                // is a STRING-LEVEL property, not a symbol-level one: were GlobalQualify ever made
                // symbol-aware — a plausible tidy-up — the inner text and the standalone form could
                // differ, the lookup would miss, and the member would fall back to a bare forward.
                //
                // The direction is right either way: every exit from the three gates below is a bare
                // forward, which is CS0266 where a wrap was needed — loud, in the generated file, on
                // the line. A pair the map does not hold (a foreign or generic target) takes that
                // same exit by design.
                Dictionary<string, string> forwardResultWraps = new(StringComparer.Ordinal);

                // ⚠ BOTH forwarding forms are consulted. A direct-ж primary — which is what a Go
                // method needing the real receiver box converts to, and what crypto/mlkem's
                // `EncapsulationKey` is — is invisible to GetExtensionMethods and reaches
                // forwardReceivers through GetBoxReceiverMethodNames, which carries NAMES only. The
                // first cut of this loop read `structMethods` alone, found nothing for the one member
                // it existed for, and left the arm red with every other part of the fix correct.
                // ⚠⚠ THE FOREIGN ARM IS NOT A CONVENIENCE — IT IS THE GATE crypto/mlkem's ROW REACHED.
                // This read `new Dictionary(...)` for a foreign struct until 2026-09-20, so a foreign
                // struct had NO forwarded return types and the wrap below took its first `continue`
                // before the map was ever consulted. The white-box `-tests` model makes the struct
                // foreign ALWAYS, which is why the row read CS0266 ×2 while every local pair wrapped.
                Dictionary<string, string> forwardReturnTypes = structDecl is null
                    ? StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodReturnTypes(structType)
                    : StructDeclarationSyntaxExtensions.GetBoxReceiverMethodReturnTypes(structDecl.Identifier.Text, compilation!, structType.ContainingType?.Name);

                foreach (MethodInfo structMethod in structMethods ?? [])
                    forwardReturnTypes[structMethod.Name] = structMethod.ReturnType;

                foreach (MethodInfo interfaceMethod in methods)
                {
                    // ⚠ THIS KEY IS ESCAPED AND ITS NEIGHBOURS ARE NOT, and the reason it is benign is
                    // that the two misses CANCEL — which is a worse guarantee than it looks and is why
                    // C2 asked for it in writing (mailbox 788a42262 §4, ruled in at 628ba865c).
                    //
                    // `forwardReceivers`, `forwardStaticCalls` and `forwardReturnTypes` are all keyed
                    // by the struct's RAW declared names, and AdapterImplTemplate reads all of them —
                    // this map included — with the UNESCAPED `GetSimpleName(method.Name)`. So for a
                    // keyword-named member (gob's `string()`) this loop composes `@string` where the
                    // template will later ask for `string`. The lookup on the very next line misses
                    // FIRST, the iteration continues, and nothing is ever registered under the escaped
                    // key: no wrap is emitted, and a wrap that is needed and absent is CS0266 in the
                    // generated file rather than a silent wrong answer.
                    //
                    // ⚠ Benign BY CANCELLATION, not by design: fixing either key alone un-cancels it.
                    // Escape the neighbours and this map would register under a key the template never
                    // asks for; unescape this one and it would register correctly — which is the right
                    // direction, and is the one-line change to make if a keyword-named member ever
                    // needs a projected-result wrap. No corpus record does today.
                    string memberName = GetSimpleName(EscapeCsKeyword(interfaceMethod.Name));
                    string forwardMember = interfaceMethod.ForwardMemberName(memberName);

                    if (!forwardReturnTypes.TryGetValue(forwardMember, out string? forwardedReturnType) ||
                        string.Equals(forwardedReturnType, interfaceMethod.ReturnType, StringComparison.Ordinal))
                        continue;

                    int boxOpen = forwardedReturnType.IndexOf('<');

                    // The forwarded result must be a receiver BOX for this to be the projection's
                    // shape at all: `ж<T>`. Anything else that merely differs from the declared
                    // return type is someone else's defect and is left to the compiler.
                    if (boxOpen <= 0 || !forwardedReturnType.EndsWith(">", StringComparison.Ordinal) ||
                        !forwardedReturnType[..boxOpen].EndsWith(PointerPrefix, StringComparison.Ordinal))
                        continue;

                    string boxedType = forwardedReturnType[(boxOpen + 1)..^1];

                    if (localPointerAdapterNames.TryGetValue($"{boxedType}|{interfaceMethod.ReturnType}", out string? resultAdapter))
                        forwardResultWraps[forwardMember] = resultAdapter;
                }
                // The INTERFACE side of the adapter's NAME, the struct side's rule one operand over: a
                // record naming a CLOSED instantiation of a GENERIC interface must not land the
                // argument list inside the class IDENTIFIER. GetFullTypeName spells a generic
                // `Name<typeArgs>` with the arguments rendered from their display strings, so the
                // last-dot scan inside GetSimpleName runs INSIDE the list and yields the argument's
                // own tail segment (`digestжnamed>` for `keyedLike<go.…​.named>`) — not a name any
                // class can carry, and the same shape the seat fixed on the struct side. Dropped
                // BEFORE the qualifier scan, the order splitAdapterStructReference documents.
                //
                // The collision key drops the list too (PointerAdapterGroupKey), as the converter's does.
                string adapterInterfaceName = GetUnsanitizedIdentifier(GetSimpleName(StripGenericTypeArguments(interfaceName)));

                // A marked method the struct declares is called at its body, past its forwarder and the forwarder's pointer overload
                // (MarkedMethodBodies). A value receiver keeps the box check above.
                foreach (KeyValuePair<string, (string Target, MarkedMethodBodies.Receiver Receiver)> body in MarkedMethodBodies.Of(structType, context.Compilation))
                {
                    if (!forwardReceivers.TryGetValue(body.Key, out string? boxReceiver) || forwardStaticCalls.ContainsKey(body.Key))
                        continue;

                    forwardStaticCalls[body.Key] = body.Value.Target;

                    forwardReceivers[body.Key] = body.Value.Receiver switch
                    {
                        MarkedMethodBodies.Receiver.Reference => $"ref m_box.{NilDeferringDerefAccessor}",
                        MarkedMethodBodies.Receiver.Box => "m_box",
                        _ => boxReceiver
                    };
                }

                AdapterImplTemplate adapterTemplate = new()
                {
                    PackageNamespace = packageNamespace,
                    PackageName = packageName,
                    // FULLY-qualified for a foreign struct (no local using guarantees resolution;
                    // mirrors the value adapter's same-named-type shadow rationale). A GENERIC
                    // struct uses its OPEN form (`nistCurve<Point>`) for the wrapped field — the
                    // GoImplement record may carry a CLOSED instantiation (`nistCurve<P224Pointж…>`)
                    // once the proxy makes it constraint-satisfiable, but the adapter class is
                    // generic, so `adapterBaseName + adapterTypeParameters` reconstructs the open form.
                    // A LOCAL name is a bare SYMBOL name — UNescaped, unlike display strings — so a
                    // keyword-named struct must be "@"-escaped here or `ж<fixed>` breaks the parse
                    // (the CS0708 'main_package.' cascade). No-op for every other name.
                    StructName = foreignStruct ? foreignClosedStructName ?? GlobalQualify(structType.GetFullTypeName(true)) : localClosedStructName ?? $"{EscapeCsRefusedTypeName(adapterBaseName)}{adapterTypeParameters}",
                    InterfaceName = interfaceName,
                    // Adapter class name composes with the shared pointer glyph (CatжAnimal) - always
                    // via Symbols.PointerPrefix so a future symbol change follows automatically.
                    // A FOREIGN struct's name is PACKAGE-QUALIFIED (os_FileжReader): two
                    // same-named foreign structs adapting to one interface otherwise compose
                    // a single colliding class (math/big records both bytes.Reader and
                    // strings.Reader against io.ByteScanner - CS0102/CS0111/CS8646). The
                    // package name comes from the containing package class (bytes_package). A
                    // GENERIC struct uses the bare simple name (`nistCurve`) with the `<Point>`
                    // list supplied via TypeParameters, so the args do not bake into the name.
                    // The interface side composes UNESCAPED: a keyword-named interface arrives
                    // "@"-escaped from its display string, and an interior marker (`fixedж@lock`)
                    // lexes as two tokens; the composed name is never a keyword. Keep in sync
                    // with the converter's adapterTypeRef composition.
                    // The interface side takes a package qualifier ONLY when this name is one the
                    // pre-pass found more than one interface composing (see adapterNameGroups) —
                    // flate's own `Reader` vs `io.Reader`, both reached from *bufio.Reader.
                    //
                    // The probe asks with the pre-pass's own key (PointerAdapterGroupKey).
                    //
                    // ⚠ THE PASS SEPARATION reads the record's own `Production` facet here, and the
                    // group key it asks with is this same expression's — so a production member of a
                    // colliding group composes exactly what the production pass already wrote into
                    // the .cs this assembly recompiles. See KeepsProductionAdapterName.
                    AdapterName = $"{(foreignStruct ? foreignAdapterBaseName : adapterBaseName)}{PointerPrefix}{(collidingAdapterNames.Contains(adapterGroupKey) && !KeepsProductionAdapterName(adapterGroupKey, production, productionFacetCounts) ? AdapterAxisInterfacePrefix(interfaceType, packageClassName, context.Compilation, adapterGroupKey, pointerAxisDepths.Interfaces) : "")}{adapterInterfaceName}{adapterNumber}",
                    TypeParameters = adapterTypeParameters,
                    ConstraintClause = adapterConstraintClause,
                    AdapterScope = adapterScope,
                    PartialKeyword = adapterPartialKeyword,
                    Methods = methods,
                    ForwardReceivers = forwardReceivers,
                    ForwardStaticCalls = forwardStaticCalls,
                    InterfaceFieldForwards = interfaceFieldForwards,
                    ForwardResultWraps = forwardResultWraps,
                    ImplementsFormattable = implementsFormattable,
                    UsingStatements = WithEmbedNamespaces(usingStatements, structType, packageNamespace)
                };

                // The package's own C# may add a part to its adapter, as reflect does to rtypeжType. It needs the keyword
                // without the twins too (CS0260).
                if (adapterTemplate.PartialKeyword.Length == 0 && DeclaresPart(context.Compilation, adapterTemplate))
                    adapterTemplate.PartialKeyword = "partial ";

                string adapterSource = adapterTemplate.Generate();

                string? registration = adapterTemplate.Registers ? $"{adapterTemplate.AdapterName}.{TempVarMarker}RegisterAdapter();" : null;

                // A pointer to a GENERIC struct is known to golib by the struct's method set entries. Another package's
                // unexported method, which the struct promotes, has none, so the struct's one adapter class is registered open,
                // and golib closes it over the box's type arguments. The same holds for a method whose body is empty, which has no
                // promotion record: the adapter answers it with a stand-in (IsInaccessibleMarker), and without the registration
                // an assertion of the pointer read false. An interface that is itself generic has no one type.
                if (!foreignStruct && structType is INamedTypeSymbol { TypeParameters: { Length: > 0 } structTypeParameters } &&
                    adapterTypeParameters == $"<{string.Join(", ", structTypeParameters.Select(typeParameter => typeParameter.Name))}>" &&
                    interfaceType is INamedTypeSymbol { IsGenericType: false } namedInterface &&
                    (methods.Any(method => method.IsInaccessibleMarker) || namedInterface.GetAllBaseInterfaces(context.Compilation).Concat([namedInterface])
                        .SelectMany(iface => iface.GetMembers().OfType<IMethodSymbol>())
                        .Any(method => method is { MethodKind: MethodKind.Ordinary, IsStatic: false } && !IsTwinMember(method) &&
                            foreignPromotions.Find(structType, method, packageNamespace, packageClassName) is not null)))
                {
                    string open = $"<{new string(',', structTypeParameters.Length - 1)}>";
                    registration = $"global::go.AdapterRegistry.RegisterOpen(typeof({EscapeCsRefusedTypeName(adapterBaseName)}{open}), typeof({interfaceName}), typeof({adapterTemplate.AdapterName}{open}));";

                    INamedTypeSymbol adapterStruct = ((INamedTypeSymbol)structType).OriginalDefinition;

                    if (!pointerAdapterSources.TryGetValue(adapterStruct, out (string packageNamespace, List<(string interfaceName, string adapterName)> adapters) adapterSources))
                        pointerAdapterSources.Add(adapterStruct, adapterSources = (packageNamespace, []));

                    adapterSources.adapters.Add((interfaceName, adapterTemplate.AdapterName));
                }

                if (registration is not null)
                {
                    if (!adapterRegistrations.TryGetValue((packageNamespace, packageName), out List<string>? adapters))
                        adapterRegistrations[(packageNamespace, packageName)] = adapters = [];

                    adapters.Add(registration);
                }

                context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{structName}-{interfaceName}-ptr.g.cs")), adapterSource);
                continue;
            }

            // A FOREIGN struct (no local declaration to partial - it lives in another
            // assembly) with a value conversion takes the VALUE adapter: a class wrapping a
            // COPY (Go value semantics), forwarding through the foreign package's extension
            // methods via the file's usings (os's Signal interface over syscall.Signal -
            // neither assembly can partial the other, exec_posix CS1503). A local NAMED FUNC
            // type (a DELEGATE - flag's funcValue) takes the same route: a delegate cannot
            // be a partial struct, and its Go methods are package extension methods that
            // bind on the wrapped copy. A CLOSED CARRIER pair (see `closed` above) takes it too:
            // its partial could only extend the OPEN definition, which is the defect the carrier
            // exists for, so it never reaches the open-definition fold below.
            if (structType.TypeKind == TypeKind.Delegate || closed || holdsConstructedType ||
                (structDecl is null && !SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly)))
            {
                // A GENERIC wrapped type is named and spelled from the SYMBOL, never from structName:
                // GetFullTypeName's generic arm renders `Name<args>` with no containing class, which
                // resolves nowhere outside the declaring package class and would land the argument
                // list inside the adapter's identifier.
                INamedTypeSymbol? genericValueTarget = structType is INamedTypeSymbol { IsGenericType: true } genericValueSymbol ? genericValueSymbol : null;

                // A GENERIC DELEGATE's adapter is ONE generic class over the delegate's OPEN definition, so every
                // instantiation shares it: go.uber.org/zap converts `anyFieldC[T]` to `interface{ Any(string, any) Field }`
                // at dozens of type arguments, and a class per closed record composed `anyFieldCᴠAny_c` once for each
                // (CS0102/CS0111/CS8646). A LOCAL one folds every closed record of the pair, as a generic struct's value
                // partial does (emittedGenericValueImpls): the converter marks the one shape that needs a class per
                // instantiation, an interface naming the delegate's type parameter, as a CLOSED CARRIER, which keeps
                // the route below. A FOREIGN one takes the generic class only from the converter's DEFINITION record
                // (`GoImplement(typeof(Handler<>), typeof(handler))`), which it writes when every required member is
                // declared without the type parameters (foreignGenericAdapterIsOpen); a closed foreign record keeps the
                // route below, where Go lets exactly one instantiation satisfy the interface.
                INamedTypeSymbol? openDelegate = null;
                string valueTypeParameters = "";
                string valueConstraintClause = "";

                // A FOREIGN generic STRUCT's DEFINITION record takes the same generic class: the converter writes it for a
                // conversion inside a generic function to a generic interface over the struct's own parameters, which the
                // definition-record arm above constructs (`cache_HandlerFuncsᴠHandler<T, TΔObject> : Handler<T, TΔObject>`).
                // A WIDER record (TargetArguments, see holdsConstructedType) takes ONE class over the interface's
                // parameters, holding the type constructed from them.
                if (holdsConstructedType)
                {
                    if (!emittedGenericValueImpls.Add($"wider|{structType.ToDisplayString()}|{interfaceName}"))
                        continue;

                    valueTypeParameters = widerTypeParameters;
                    valueConstraintClause = widerConstraintClause;
                }
                else if (genericValueTarget is not null && !closed &&
                    (structType.TypeKind == TypeKind.Delegate && SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly) ||
                     SymbolEqualityComparer.Default.Equals(genericValueTarget, genericValueTarget.OriginalDefinition)))
                {
                    openDelegate = genericValueTarget.OriginalDefinition;

                    if (!emittedGenericValueImpls.Add($"delegate|{openDelegate.ToDisplayString()}|{interfaceName}"))
                        continue;

                    valueTypeParameters = $"<{string.Join(", ", openDelegate.TypeParameters.Select(typeParameter => typeParameter.Name))}>";
                    valueConstraintClause = GetGenericConstraintClause(openDelegate.TypeParameters);
                }

                // The ᴠ tier is plumbing: internal whatever its sides (AdapterTierScope). Internal also
                // settles the CS0051 a public adapter met when its ctor took an INTERNAL wrapped type
                // (flag's internal funcValue delegate under the public Value interface).
                string valueAdapterScope = AdapterTierScope;

                // A FOREIGN struct can satisfy the interface by PROMOTION through an embedded
                // interface FIELD instead of by a method of its own. Index those members here — a
                // member the struct itself declares (in either receiver form) always wins, and a
                // name SEVERAL embedded interfaces declare is promoted from none of them, exactly
                // as the pointer adapter's own interface-field arm decides it.
                Dictionary<string, string> valuePromotedFieldForwards = new(StringComparer.Ordinal);

                if (structType is INamedTypeSymbol valueStructType)
                {
                    List<(string FieldName, HashSet<string> Members)> valueIfaceFields = GetEmbeddedInterfaceFieldMembers(valueStructType);

                    if (valueIfaceFields.Count > 0)
                    {
                        HashSet<string> ownValueMembers = new(StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(valueStructType).Keys, StringComparer.Ordinal);

                        ownValueMembers.UnionWith(StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodNames(valueStructType));

                        foreach (MethodInfo valueMethod in methods)
                        {
                            string valueSimpleName = GetSimpleName(valueMethod.Name);

                            if (ownValueMembers.Contains(valueSimpleName))
                                continue;

                            List<(string FieldName, HashSet<string> Members)> valueDeclaringFields = valueIfaceFields
                                .Where(field => field.Members.Contains(valueSimpleName.TrimStart('@')))
                                .ToList();

                            // A field this compilation cannot reach, an unexported embed of another package (internal to
                            // its assembly), is not named: the forward goes to the struct's own public promoted member,
                            // which its own assembly's implementation declares (an empty field; CS0122 otherwise,
                            // github.com/ugorji/go/codec's Decoder{decoderI} as a consumer's interface).
                            if (valueDeclaringFields.Count == 1)
                            {
                                string fieldName = valueDeclaringFields[0].FieldName;
                                Compilation valueCompilation = syntaxContext.SemanticModel.Compilation;
                                bool reachable = valueStructType.GetMembers(fieldName).FirstOrDefault() is not { } valueField ||
                                    valueCompilation.IsSymbolAccessibleWithin(valueField, valueCompilation.Assembly);

                                valuePromotedFieldForwards[valueSimpleName] = reachable ? EscapeCsKeyword(fieldName) : "";
                            }
                        }
                    }
                }

                // A method the wrapped type's holder (or its promoted-method class) declares is called on that class, and
                // one it promotes from ANOTHER package on its cross-package class (see ValueEmbedHolderClasses): the
                // package class holds neither (`var c Coder = exec.ExitError{}`, ExitCode from os.ProcessState).
                Dictionary<string, string> valueMethodClasses = new(StringComparer.Ordinal);
                Dictionary<string, string>? valueForwarderClasses = structType is INamedTypeSymbol { TypeKind: TypeKind.Struct } wrappedStruct
                    ? CrossPackageForwarderMethods(wrappedStruct)
                    : null;

                foreach (MethodInfo valueMethod in methods)
                {
                    string valueSimpleName = GetSimpleName(valueMethod.Name);
                    string valueMemberName = valueMethod.ForwardMemberName(valueSimpleName);

                    if (GoMethodHosts.HostOf(structType, valueMemberName) is INamedTypeSymbol valueMethodHost)
                        valueMethodClasses[valueSimpleName] = valueMethodHost.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
                    else if (valueForwarderClasses is not null && valueForwarderClasses.TryGetValue(valueMemberName.TrimStart('@'), out string? forwarderClass))
                        valueMethodClasses[valueSimpleName] = forwarderClass;
                }

                // A method whose static form takes the struct BY REF: a promoted method reached through a POINTER embed
                // is a VALUE-set method with a `[GoCopyBound] this ref T` forwarder (lib's `Outer{*obj}` promoting
                // `(*obj).IncO`). The wrapped copy is a readonly field, which cannot pass as `ref` (CS1620).
                HashSet<string> valueByRefReceivers = new(StringComparer.Ordinal);
                HashSet<string> valueLocalPromotions = new(StringComparer.Ordinal);

                if (structType is INamedTypeSymbol { TypeKind: TypeKind.Struct } byRefStructType)
                {
                    Dictionary<string, RefKind> receiverKinds = StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(byRefStructType);

                    // The struct a closed carrier holds is of this assembly, so its own methods include the internal ones.
                    if (closed)
                        receiverKinds = StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(byRefStructType, syntaxContext.SemanticModel.Compilation.Assembly);

                    foreach (MethodInfo valueMethod in methods)
                    {
                        string valueSimpleName = GetSimpleName(valueMethod.Name);

                        if (receiverKinds.TryGetValue(valueMethod.ForwardMemberName(valueSimpleName).TrimStart('@'), out RefKind receiverKind) && receiverKind == RefKind.Ref)
                            valueByRefReceivers.Add(valueSimpleName);

                        // A struct of this assembly takes a value adapter behind an interface over parameters it does not have
                        // (holdsConstructedType) or as a closed carrier, and it may promote the method: `type Empty
                        // struct{ None }`, `type outer[T any] struct{ box[T] }`.
                        if ((holdsConstructedType || closed) && structDecl is not null &&
                            !receiverKinds.ContainsKey(valueMethod.ForwardMemberName(valueSimpleName).TrimStart('@')))
                            valueLocalPromotions.Add(valueSimpleName);
                    }
                }

                // A foreign struct's method that no class of its package takes the struct for: one it promotes through
                // embedded STRUCTS from an embedded interface (go.opentelemetry.io/otel/trace's
                // `nonRecordingSpan{noopSpan{embedded.Span}}`, whose `span()` the static form named in the package
                // class, CS1501). The struct implements the interface that declares it, so the call goes through that.
                HashSet<string> valueInterfaceForwards = new(StringComparer.Ordinal);

                if (structType is INamedTypeSymbol { TypeKind: TypeKind.Struct, ContainingType: { } valuePackageClass } foreignStruct &&
                    !SymbolEqualityComparer.Default.Equals(foreignStruct.ContainingAssembly, syntaxContext.SemanticModel.Compilation.Assembly))
                {
                    foreach (MethodInfo valueMethod in methods)
                    {
                        string valueSimpleName = GetSimpleName(valueMethod.Name);

                        if (valueMethodClasses.ContainsKey(valueSimpleName) || valuePromotedFieldForwards.ContainsKey(valueSimpleName))
                            continue;

                        if (GoMethodHosts.PackageMethods(valuePackageClass, foreignStruct, valueMethod.ForwardMemberName(valueSimpleName).TrimStart('@'))
                            .Any(declared => declared.IsStatic && declared.Parameters.Length > 0 &&
                                SymbolEqualityComparer.Default.Equals(declared.Parameters[0].Type.OriginalDefinition, foreignStruct.OriginalDefinition)))
                            continue;

                        if (foreignStruct.AllInterfaces.Any(implemented => $"{GlobalQualify(implemented.ToDisplayString())}.{valueSimpleName}" == valueMethod.Name))
                            valueInterfaceForwards.Add(valueSimpleName);
                    }
                }

                string valueAdapterSource = new ValueAdapterImplTemplate
                {
                    InterfaceForwards = valueInterfaceForwards,
                    PromotedFieldForwards = valuePromotedFieldForwards,
                    MethodClasses = valueMethodClasses,
                    ByRefReceivers = valueByRefReceivers,
                    LocalPromotions = valueLocalPromotions,
                    PackageNamespace = packageNamespace,
                    PackageName = packageName,
                    // FULLY-qualified: the bare name resolves to the LOCAL same-named type
                    // inside this package class (os's ΔSignal interface shadowed syscall's
                    // ΔSignal struct - the adapter field/ctor typed the wrong side).
                    StructName = (openDelegate ?? genericValueTarget)?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) ?? GlobalQualify(structType.GetFullTypeName(true)),
                    InterfaceName = interfaceName,
                    TypeParameters = valueTypeParameters,
                    ConstraintClause = valueConstraintClause,
                    // Composes with Symbols.ValueAdapterInfix - the value sibling of the
                    // PointerPrefix-composed pointer adapters. A FOREIGN struct's name is
                    // PACKAGE-QUALIFIED (syscall_ΔSignalᴠΔSignal), mirroring the pointer arm's
                    // same-simple-name collision guard; a LOCAL delegate stays bare. Both simple
                    // names compose UNESCAPED (an interior "@" marker lexes as two tokens); keep
                    // in sync with the converter's valueAdapterTypeRef composition. A generic interface's argument list
                    // stays out of the identifier (see ValueAdapterName). A colliding group (see
                    // collidingValueAdapterNames) qualifies a FOREIGN interface.
                    AdapterName = $"{ValueAdapterName(structType, interfaceType, interfaceName, packageClassName, context.Compilation, collidingValueAdapterNames, valueAxisDepths)}{adapterNumber}",
                    AdapterScope = valueAdapterScope,
                    ImplementsFormattable = implementsFormattable,
                    Methods = methods,
                    MarkedValueBodies = MarkedMethodBodies.ValueTargets(structType, context.Compilation),
                    UsingStatements = usingStatements
                }
                .Generate();

                // An open delegate's file is named from its DEFINITION, not from whichever closed record arrived first.
                context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{openDelegate?.ToDisplayString() ?? structName}-{interfaceName}-val.g.cs")), valueAdapterSource);
                continue;
            }

            // A GENERIC struct partials at its OPEN definition (see emittedGenericValueImpls) —
            // the declaration name carries the type-PARAMETER names, and every closed record for
            // the same open pair folds into the first. Constraints are deliberately omitted: a
            // partial declaration may leave them off, they merge from the converter's own
            // declaration, and omitting them can never produce CS0265. The name is a DECLARATION,
            // so it takes the type-name escape: C# refuses `partial struct file` (CS9056), `required`
            // (CS9029) and `scoped` (CS9062), contextual keywords the reserved-word escape leaves bare.
            string implStructName = EscapeCsRefusedTypeName(structName);
            string implHintName = structName;
            string implTypeKey = structType.ToDisplayString();
            string implTypeParameters = "";
            string implConstraintClause = "";

            if (structType is INamedTypeSymbol { IsGenericType: true } genericValueStruct)
            {
                string openTypeParameters = $"<{string.Join(", ", genericValueStruct.TypeParameters.Select(typeParameter => typeParameter.Name))}>";
                implStructName = $"{EscapeCsRefusedTypeName(genericValueStruct.Name)}{openTypeParameters}";
                implHintName = $"{genericValueStruct.Name}{openTypeParameters}";
                implTypeKey = genericValueStruct.OriginalDefinition.ToDisplayString();
                implTypeParameters = string.Join(", ", genericValueStruct.TypeParameters.Select(typeParameter => typeParameter.Name));
                implConstraintClause = GetGenericConstraintClause(genericValueStruct.OriginalDefinition.TypeParameters);

                if (!emittedGenericValueImpls.Add($"{implTypeKey}|{interfaceName}"))
                    continue;
            }

            // One value-form impl per pair — a plain + Promoted duplicate would re-emit the
            // comparison operators (CS0111); the promotedPairs pre-index folds the flag in.
            if (!emittedValuePairs.Add($"{implTypeKey}|{interfaceType.ToDisplayString()}"))
                continue;

            // Drop members already emitted in an earlier partial of the SAME struct (a member
            // inherited from an embedded interface shared by two implemented interfaces — see
            // emittedPartialMembers). The earlier partial's impl satisfies it for the whole struct;
            // re-declaring it here is CS0111/CS8646. An empty resulting partial is valid.
            List<MethodInfo> partialMethods = methods
                .Where(method => emittedPartialMembers.Add($"{implTypeKey}|{method.Name}"))
                .ToList();

            // `struct{ lib.M; lib.Sealed }` implements an interface over both, whose partial has seal. The record of the
            // promoted Sealed writes seal's entry all the same: golib finds a pointer's method by it.
            bool promotedInterface = promoted || promotedPairs.Contains($"{structType.ToDisplayString()}|{interfaceType.ToDisplayString()}");

            List<MethodInfo> promotedMethods = promotedInterface
                ? methods.Where(method => emittedPromotedEntries.Add($"{implTypeKey}|{method.Name}")).ToList()
                : [];

            // The struct's one value embed, for the single-embed forwards below: none when it has another the hop list
            // leaves out (a generic instantiation), since Go may promote the member through that one instead.
            (string Name, string TypeName)? soleValueHop = embedHop is null && structDecl is not null &&
                                                           structDecl.GetEmbeddedValueHopNames(compilation!) is [var onlyValueHop] &&
                                                           !structDecl.HasUnlistedValueEmbed(compilation!)
                ? onlyValueHop
                : null;

            // Whether that embed is FOREIGN: spelled with its package qualifier, or spelled through an ALIAS, which names
            // the member after the alias and spells no qualifier (`type IP = impl.Plain; struct{ IP }` emits `IP IP`).
            // Only the embed's symbol shows the second; its package class must be out of this namespace's reach.
            bool soleValueHopForeign = soleValueHop is { } foreignHop && (foreignHop.TypeName.Contains('.') ||
                ResolveValueEmbedType(structType, foreignHop.Name)?.ContainingType is INamedTypeSymbol hopPackageClass &&
                !HostNamespaceVisible(hopPackageClass.ContainingNamespace.ToDisplayString(), packageNamespace));

            // The promoted-method class of a single FOREIGN value embed's type, for the static form below.
            INamedTypeSymbol? valueEmbedPromotedHost = soleValueHop is { } promotedHop && soleValueHopForeign &&
                                                       ResolveValueEmbedType(structType, promotedHop.Name) is INamedTypeSymbol promotedHopType
                ? GoMethodHosts.PromotedHost(promotedHopType)
                : null;

            InterfaceImplTemplate implTemplate = new()
            {
                MarkedValueBodies = MarkedMethodBodies.ValueTargets(structType, context.Compilation),
                PackageNamespace = packageNamespace,
                PackageName = packageName,
                // A bare SYMBOL name arrives UNescaped (unlike display strings) — a keyword-named
                // struct must be "@"-escaped or `partial struct fixed` parses as a fixed-size
                // buffer (the reported CS0708 'main_package.' cascade). No-op otherwise. A
                // generic struct arrives here in its OPEN form.
                StructName = implStructName,
                InterfaceName = interfaceName,
                // The comparison operators this partial emits take BOTH sides as parameters, so
                // their scope may not out-rank either. The template can only see NAMES, and a name
                // is the wrong oracle for a lifted function-local type — `TestInterfaceSet_s_P`
                // reads public off its enclosing Test while the declaration is `internal`, and a
                // public `operator ==(Point, TestInterfaceSet_s_P)` is CS0057. Resolve both sides
                // here, where the SYMBOLS are, and hand the answer down.
                StructIsPublic = AdapterSidePublic(structType, implStructName),
                InterfaceIsPublic = AdapterSidePublic(interfaceType, interfaceName),
                // Same reason, same remedy: the promoted twins address the embed FIELD, and deriving
                // its name from the interface's addresses nothing when a function-local lift renamed
                // the type out from under it.
                EmbedFieldName = ResolveEmbedFieldName(structType, interfaceType) is { } embedFieldName ? EscapedPath(embedFieldName) : null,
                Promoted = promotedInterface,
                PromotedNameQualifier = promotedSimpleNames.TryGetValue($"{structType.ToDisplayString()}|{interfaceType.Name}", out HashSet<string>? sameSimpleName) && sameSimpleName.Count > 1 ?
                    interfaceType.ToDisplayString() : "",
                // No EMBEDDED field of the struct's own holds the interface (an ordinary one promotes nothing): Go promotes it
                // from below a struct embed, and a call through a pointer needs the twins' `ж<S>` forms (PointerFormMethods).
                PromotedThroughStructEmbed = !structType.GetMembers().OfType<IFieldSymbol>()
                    .Any(field => !field.IsStatic && SymbolEqualityComparer.Default.Equals(field.Type, interfaceType) && MemberMarkers.IsGoEmbedded(field)),
                HolderDeclaredMethods = structType is INamedTypeSymbol holderStruct ?
                    new HashSet<string>(GoMethodHosts.MethodHolders(holderStruct).SelectMany(holder => holder.MemberNames)
                        .Concat(methods.Select(method => GetSimpleName(method.Name)).Where(name => SelectsMethodBelow(holderStruct, name.TrimStart('@'), syntaxContext.SemanticModel.Compilation.Assembly))),
                        StringComparer.Ordinal) : [],
                StructTypeParameters = implTypeParameters,
                StructConstraintClause = implConstraintClause,
                Overrides = overrides,
                ShadowedMemberNames = shadowingMemberNames,
                ShadowedMemberForwards = shadowedMemberForwards,
                Methods = partialMethods,
                PromotedMethods = promotedMethods,
                EmbedHop = embedHop,
                EmbedHopBoxMethods = embedHopBoxMethods,
                EmbedHopMemberNames = embedHopMemberNames,
                EmbedHopExcluded = hopExcluded,
                EmbedHopDeepPaths = embedHopDeepPaths,
                // The value form promotes through embedded pointers exactly as the adapter does — a
                // pointer embed's method set is in the STRUCT's method set too, so `var rw ReadWriter =
                // p` (no `&`) records this pair — and it reached the same bare `this.Read(p)` fallback
                // when several embeds left no single hop to name.
                MultiEmbedHopPaths = multiEmbedHopPaths,
                // An interface member with NO direct struct method and a SINGLE VALUE embed
                // must promote through the embedded field (Go's promotion is what type-checked
                // it) - net's `addrPortUDPAddr struct { netip.AddrPort }`: the bare
                // `this.String()` bound an unrelated same-package extension by NAME (CS1929);
                // `this.AddrPort.String()` binds the embed's value-receiver method.
                ValueEmbedHop = soleValueHop?.Name,
                // A member an embedded interface field declares promotes from that field, which is at the value
                // embed's own depth, so the value embed cannot supply it as well (Go would reject the tie).
                ValueEmbedInterfaceFields = soleValueHop is not null
                    ? InterfaceFieldRoutes(structType, partialMethods)
                    : null,
                // A FOREIGN value embed's extensions live in another namespace segment
                // (netip_package sits in go.net; the source file only ALIASES it, which does
                // not import extensions) - call the package-class static directly:
                // `global::go.net.netip_package.String(this.AddrPort)`. The class is read off the
                // embed's SYMBOL: the spelled type name is already `global::go.…` in an internal test
                // and `go.<module ns>.…` in an external one, and prefixing either again names nothing
                // (`global::go.global::go.…` CS7000, `global::go.go.…` CS0234: golang-jwt's tests).
                ValueEmbedHopStaticClass = soleValueHop is { } svh && soleValueHopForeign
                    ? ResolveValueEmbedPackageClass(structType, svh.Name) ??
                      (svh.TypeName.Contains('.') ? "global::go." + svh.TypeName.Substring(0, svh.TypeName.LastIndexOf('.')) : null)
                    : null,
                ValueEmbedHopPromotedClass = valueEmbedPromotedHost?.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat),
                ValueEmbedHopPromotedMethods = valueEmbedPromotedHost is null ? null : new(valueEmbedPromotedHost.MemberNames, StringComparer.Ordinal),
                ValueEmbedHopHolderClasses = soleValueHop is { } holderHop && soleValueHopForeign &&
                                             ResolveValueEmbedType(structType, holderHop.Name) is INamedTypeSymbol holderHopType
                    ? ValueEmbedHolderClasses(holderHopType)
                    : null,
                ValueEmbedHopByRefMethods = soleValueHop is { } byRefHop && soleValueHopForeign &&
                                            ResolveValueEmbedType(structType, byRefHop.Name) is INamedTypeSymbol byRefHopType
                    ? new(StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(byRefHopType)
                        .Where(receiver => receiver.Value == RefKind.Ref).Select(receiver => receiver.Key), StringComparer.Ordinal)
                    : [],
                ForeignInstancePaths = structType is INamedTypeSymbol instanceWalkType
                    ? ForeignInstanceMemberPaths(instanceWalkType, partialMethods, syntaxContext.SemanticModel.Compilation.Assembly,
                        (member, path, rival) => ReportUnrankedMember(context, attributeSyntax, instanceWalkType, member, path, rival, unrankedMembers))
                    : null,
                UsingStatements = WithEmbedNamespaces(usingStatements, structType, packageNamespace)
            };

            string generatedSource = implTemplate.Generate();

            if (implTemplate.PromotedMethodSourceHost is { } sourceHost && structType is INamedTypeSymbol { OriginalDefinition: { } sourceStruct })
            {
                if (!promotedMethodSources.TryGetValue(sourceStruct, out (string packageNamespace, List<string> hosts) sources))
                    promotedMethodSources.Add(sourceStruct, sources = (packageNamespace, []));

                sources.hosts.Add(sourceHost);
            }

            // Add the source code to the compilation. The hint name uses the same OPEN form the
            // declaration does, so a generic struct's one partial does not take its file name
            // from whichever instantiation the record list happened to list first.
            context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{implHintName}-{interfaceName}.g.cs")), generatedSource);
        }

        EmitAdapterRegistrations(context, emittedHintNames, adapterRegistrations);
        EmitPromotedMethodSources(context, emittedHintNames, promotedMethodSources);
        EmitPointerAdapterSources(context, emittedHintNames, pointerAdapterSources);
        foreignPromotions.Emit();
    }

    // golib's IGoPromotedMethodSource on each GENERIC struct that promotes methods from an embedded interface: it asks the
    // class that holds the entries for one of them, closed over the struct's type arguments. MethodSource cannot list them,
    // for they are this generator's output, one class for each record; and one part answers for all, since a struct can
    // implement the interface once. A golib without the interface gets none.
    private static void EmitPromotedMethodSources(GeneratorExecutionContext context, HashSet<string> emittedHintNames, Dictionary<INamedTypeSymbol, (string packageNamespace, List<string> hosts)> promotedMethodSources)
    {
        if (promotedMethodSources.Count == 0 || context.Compilation.GetTypeByMetadataName("go.golib.IGoPromotedMethodSource") is null)
            return;

        foreach (KeyValuePair<INamedTypeSymbol, (string packageNamespace, List<string> hosts)> entry in promotedMethodSources)
        {
            if (!GeneratedPartials.CanReopen(entry.Key))
                continue;

            string typeParameters = string.Join(", ", entry.Key.TypeParameters.Select(typeParameter => typeParameter.Name));
            StringBuilder body = new();

            body.Append("    global::System.Reflection.MethodInfo? global::go.golib.IGoPromotedMethodSource.PromotedGoMethod(global::System.Type host, string name) =>\r\n");

            foreach (string host in entry.Value.hosts)
                body.Append($"        host == typeof({host}) ? {host}.{TempVarMarker}GoMethod<{typeParameters}>(name) :\r\n");

            body.Append("        null;\r\n");

            context.AddGeneratedSource(GeneratedPartials.HintName(emittedHintNames, entry.Value.packageNamespace, entry.Key, "PromotedMethodSource"),
                GeneratedPartials.Source(entry.Value.packageNamespace, entry.Key, [], " : global::go.golib.IGoPromotedMethodSource", body.ToString()));
        }
    }

    // golib's IGoPointerAdapterSource on each GENERIC struct with an adapter registered open: the adapter closed over the
    // struct's own type arguments, which Native AOT then compiles with each instantiation of the struct.
    private static void EmitPointerAdapterSources(GeneratorExecutionContext context, HashSet<string> emittedHintNames, Dictionary<INamedTypeSymbol, (string packageNamespace, List<(string interfaceName, string adapterName)> adapters)> pointerAdapterSources)
    {
        if (pointerAdapterSources.Count == 0 || context.Compilation.GetTypeByMetadataName("go.golib.IGoPointerAdapterSource") is null)
            return;

        foreach (KeyValuePair<INamedTypeSymbol, (string packageNamespace, List<(string interfaceName, string adapterName)> adapters)> entry in pointerAdapterSources)
        {
            if (!GeneratedPartials.CanReopen(entry.Key))
                continue;

            string typeArguments = $"<{string.Join(", ", entry.Key.TypeParameters.Select(typeParameter => typeParameter.Name))}>";
            string structName = $"{EscapeCsRefusedTypeName(entry.Key.Name)}{typeArguments}";
            StringBuilder body = new();

            body.Append("    global::System.Func<object, object>? global::go.golib.IGoPointerAdapterSource.PointerAdapter(global::System.Type interfaceType) =>\r\n");

            foreach ((string interfaceName, string adapterName) in entry.Value.adapters.Distinct())
                body.Append($"        interfaceType == typeof({interfaceName}) ? static box => new {adapterName}{typeArguments}((global::go.ж<{structName}>)box) :\r\n");

            body.Append("        null;\r\n");

            context.AddGeneratedSource(GeneratedPartials.HintName(emittedHintNames, entry.Value.packageNamespace, entry.Key, "PointerAdapterSource"),
                GeneratedPartials.Source(entry.Value.packageNamespace, entry.Key, [], " : global::go.golib.IGoPointerAdapterSource", body.ToString()));
        }
    }

    /// <summary>
    /// Whether the package's own C# declares a type with the adapter's name, which can only be another part of it.
    /// </summary>
    private static bool DeclaresPart(Compilation compilation, AdapterImplTemplate adapter)
    {
        string packageClass = $"{adapter.PackageNamespace.Replace("@", "")}.{adapter.PackageName}{PackageSuffix}";
        int arity = adapter.TypeParameters.Length == 0 ? 0 : adapter.TypeParameters.Split(',').Length;

        return compilation.Assembly.GetTypeByMetadataName(packageClass)?.GetTypeMembers(adapter.AdapterName, arity).Length > 0;
    }

    // The registrations of a package class's pointer adapters (each adapter's own ᴛRegisterAdapter), called from ONE
    // method its module initializer defers to golib's first adapter lookup that misses (DeferredRegistration), where a
    // module initializer per adapter compiled each one at startup.
    /// <summary>
    /// Whether code emitted in <paramref name="emittingNamespace"/> sees the extension methods of a host class
    /// in <paramref name="hostNamespace"/> without a using: the same namespace, the root <c>go</c> namespace, or
    /// an ancestor of the emitting one. A forwarder to a host it cannot see takes the host's static call instead.
    /// </summary>
    private static bool HostNamespaceVisible(string hostNamespace, string emittingNamespace) =>
        hostNamespace == emittingNamespace || hostNamespace == Namespace ||
        emittingNamespace.StartsWith($"{hostNamespace}.", StringComparison.Ordinal);

    private static void EmitAdapterRegistrations(GeneratorExecutionContext context, HashSet<string> emittedHintNames, Dictionary<(string packageNamespace, string packageName), List<string>> adapterRegistrations)
    {
        foreach (KeyValuePair<(string packageNamespace, string packageName), List<string>> package in adapterRegistrations)
        {
            (string packageNamespace, string packageName) = package.Key;

            string registrations = string.Join("", package.Value.Distinct().OrderBy(registration => registration, StringComparer.Ordinal).Select(registration =>
                $"        {registration}\r\n"));

            string source =
                "// <auto-generated/>\r\n#nullable enable\r\n\r\n" +
                $"namespace {packageNamespace};\r\n\r\n" +
                $"public static partial class {packageName}{PackageSuffix}\r\n" +
                "{\r\n" +
                DeferredRegistration.Initializer("Adapters", "Adapters") +
                $"    private static void {TempVarMarker}RegisterAdapters()\r\n" +
                "    {\r\n" +
                registrations +
                "    }\r\n" +
                "}\r\n";

            context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageName}{PackageSuffix}.AdapterRegistry.g.cs")), source);
        }
    }

    // The `this ref` methods a struct declares itself: a pointer receiver, whose ж twin RecvGenerator writes.
    private static IEnumerable<string> PointerReceiverMethodNames(StructDeclarationSyntax decl, Compilation compilation) =>
        decl.GetExtensionMethods(compilation).Where(method => method is { IsRefRecv: true, EntryDepth: 0 }).Select(method => GetSimpleName(method.Name));

    /// <summary>
    /// Indexes, for a struct with SEVERAL embedded POINTER fields, the hop path each promoted method
    /// name forwards through — the embed's ж field itself (<c>PipeReader</c>) for a direct-ж primary,
    /// its deref'd value (<c>Reader.Value</c>) for a value/ref-receiver method. A name TWO embeds
    /// declare has no path here: Go's depth-1 promotion rejects the tie, so nothing is promoted and only a
    /// method the struct declares itself can satisfy the member (jsonrpc's <c>*pipe.Close</c>, over
    /// the <c>Close</c> both <c>*io.PipeReader</c> and <c>*io.PipeWriter</c> declare).
    /// </summary>
    /// <remarks>
    /// The single-embed case does not come here — its one hop takes every unbound member
    /// unconditionally, since that member's promotion is what type-checked the cast, and no per-member
    /// evidence is needed. It is only with several embeds that the receiver must be decided per member,
    /// which is also what the FOREIGN-struct arm does from metadata for a struct declared elsewhere.
    /// Each embed's method set is read from local SYNTAX where its type is declared in this compilation
    /// and from METADATA where it is not — a referenced assembly exposes both the converter's direct-ж
    /// primaries and the public <c>RecvGenerator</c> ж-twins as ordinary symbols, which is the whole
    /// jsonrpc case (<c>*io.PipeReader</c>/<c>*io.PipeWriter</c> live in the compiled io assembly).
    /// A member neither resolution places is left out, so it keeps the caller's existing fallback. A name several embeds
    /// have goes to <paramref name="contested"/> with each embed's path: they may hold it at different depths, which the
    /// caller asks Go's walk about.
    /// </remarks>
    private static Dictionary<string, string> GetMultiEmbedHopPaths(GeneratorExecutionContext context, Compilation compilation, ITypeSymbol structType, List<(string Name, string TypeName)> embedHops, Dictionary<string, List<string>> contested)
    {
        List<(string Name, INamedTypeSymbol Type)> pointerEmbeds = StructDeclarationSyntaxExtensions.GetPointerEmbeds(structType);
        Dictionary<string, string> hopPaths = new(StringComparer.Ordinal);

        foreach ((string hopName, string hopTypeName) in embedHops)
        {
            HashSet<string> boxMethods = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNames(hopTypeName, compilation, structType.ContainingType?.Name);
            HashSet<string> valueMethods = new(StringComparer.Ordinal);

            (StructDeclarationSyntax? hopDecl, Compilation? hopCompilation) = context.GetStructDeclaration(hopTypeName);

            if (hopDecl is not null && hopCompilation is not null)
            {
                valueMethods.UnionWith(hopDecl.GetExtensionMethods(hopCompilation).Select(method => GetSimpleName(method.Name)));
                boxMethods.UnionWith(PointerReceiverMethodNames(hopDecl, hopCompilation));
            }

            INamedTypeSymbol? hopElement = pointerEmbeds.FirstOrDefault(embed => embed.Name == GetUnsanitizedIdentifier(hopName)).Type;

            if (hopElement is not null && !SymbolEqualityComparer.Default.Equals(hopElement.ContainingAssembly, compilation.Assembly))
            {
                boxMethods.UnionWith(StructDeclarationSyntaxExtensions.GetForeignBoxReceiverMethodNames(hopElement));
                boxMethods.UnionWith(StructDeclarationSyntaxExtensions.GetForeignPromotedBoxMethodNames(hopElement));
                valueMethods.UnionWith(StructDeclarationSyntaxExtensions.GetForeignValueReceiverMethods(hopElement).Keys);
            }

            foreach (string methodName in boxMethods.Union(valueMethods))
            {
                string path = boxMethods.Contains(methodName) ? hopName : $"{hopName}.Value";

                // Seen on an EARLIER embed: Go promotes it from neither where both hold it as deep, and the shallower's otherwise.
                if (contested.TryGetValue(methodName, out List<string>? paths))
                {
                    paths.Add(path);
                }
                else if (hopPaths.TryGetValue(methodName, out string? earlier))
                {
                    contested[methodName] = [earlier, path];
                    hopPaths.Remove(methodName);
                }
                else
                {
                    hopPaths[methodName] = path;
                }
            }
        }

        return hopPaths;
    }

    /// <summary>
    /// Gets the disambiguating package prefix ("bytes_") for a FOREIGN struct's local adapter
    /// class name, derived from its containing package class ("bytes_package") — matching the
    /// converter's <c>getSanitizedIdentifier(pkg.Name()) + "_"</c> composition at the cast site.
    /// </summary>
    /// <summary>
    /// Gets the adapter-name key for the STRUCT side: the package-prefixed simple name for a
    /// foreign struct ("bufio_Reader"), the bare simple name for one declared by this package.
    /// Locality is decided by the containing package class, matching the converter's rule that a
    /// LOCAL type reference is written bare in the GoImplement record while a foreign one is
    /// qualified — the two must agree or the collision groups diverge.
    /// </summary>
    /// <remarks>
    /// A generic type-argument list is dropped FIRST and the last path segment taken SECOND, which is
    /// the order <c>splitAdapterStructReference</c> documents on the converter's half
    /// (<c>"bytes_package.Reader&lt;int&gt;"</c> → <c>("bytes_package", "Reader")</c>) and the order
    /// this key must repeat, or the two halves group one struct two ways. Reversed — which is what
    /// <c>GetSimpleName</c> alone does, splitting on the last '.' and dropping generics only when
    /// asked, which it cannot usefully be here because by then the split has run — the last-dot scan
    /// lands INSIDE the argument list and the "simple name" becomes the argument's own tail segment:
    /// <c>nistCurve&lt;P224PointжnistPoint&gt;</c> keyed as <c>P224PointжnistPoint&gt;</c>, and a
    /// nested <c>a.G&lt;b.T&gt;</c> as <c>T&gt;</c>. Composed at the CALL SITE rather than by flipping
    /// <c>GetSimpleName</c>'s internals, for the seat's own reason and one more: that helper
    /// dereferences a <c>ж&lt;T&gt;</c> box form before splitting, and stripping generics inside it
    /// would eat the form instead of an argument list. This key never receives one — a GoImplement's
    /// first type argument is the struct itself, never its box (measured: 0 of 2,752 committed
    /// records spell one) — so the call site is the only safe place for it.
    /// </remarks>
    /// <summary>
    /// Decides whether a colliding pointer adapter KEEPS the unprefixed name its production text
    /// already spells — the pass separation.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Under the recompile test model the production <c>.cs</c> files are compile items of this
    /// assembly, so this generator reads the UNION of both halves' records — but the production text
    /// was rendered in the production pass against the production set alone and cannot be
    /// re-rendered. A test-half record joining a production record's collision group must therefore
    /// not rename the production member. <c>crypto/sha3</c> is the corpus instance: production
    /// records <c>&lt;SHA3, hash.Hash&gt;</c>, the external test half adds
    /// <c>&lt;SHA3, fips140.Hash&gt;</c>, both compose <c>SHA3жHash</c>, and the ordinary rule
    /// prefixes BOTH — so <c>sha3.cs</c>'s four sites name a class never emitted.
    /// </para>
    /// <para>
    /// EXACTLY ONE faceted member is the separable case and the only one this returns true for. TWO
    /// OR MORE is a collision the PRODUCTION pass already saw and already resolved, so the production
    /// text spells the PREFIXED names and the ordinary rule is what reproduces them — exempting one
    /// of them would rename a production site in the opposite direction. ZERO is every production
    /// compilation and both reference test models, where this is inert by construction.
    /// </para>
    /// <para>
    /// ⚠ The caller asks with the SAME group key it tests <c>collidingAdapterNames</c> with, and must:
    /// the two questions are about one group, and composing the key twice from two spellings is the
    /// defect <c>AdapterStructKey</c> exists to prevent. Keep in sync with the converter's
    /// <c>adapterProductionNameKeepers</c> in <c>adapterNameCollisions.go</c>, which resolves the
    /// matching cast-site references by the same rule over the same records.
    /// </para>
    /// </remarks>
    private static bool KeepsProductionAdapterName(string groupKey, bool production, Dictionary<string, int> productionFacetCounts)
    {
        return production && productionFacetCounts.TryGetValue(groupKey, out int facetedMembers) && facetedMembers == 1;
    }

    /// <summary>
    /// Gets the STRUCT part of a value adapter's name: package-qualified when the source type lives
    /// in another assembly, and composed from the UNESCAPED simple name (an interior "@" lexes as
    /// two tokens). A generic struct, delegate or SOURCE interface composes from its bare symbol name,
    /// never from the rendered type, whose generic arm would land the argument list inside the
    /// identifier (`ifc_Getter&lt;nint&gt;ᴠNower` declared a broken class). Keep in sync with the
    /// converter's valueAdapterTypeRef composition and its interface-sourced arm.
    /// </summary>
    private static string ValueAdapterStructPart(ITypeSymbol structType, Compilation compilation)
    {
        string prefix = SymbolEqualityComparer.Default.Equals(structType.ContainingAssembly, compilation.Assembly) ? "" : ForeignPackagePrefix(structType);

        string simpleName = structType is INamedTypeSymbol { IsGenericType: true } genericTarget ?
            genericTarget.Name :
            GetSimpleName(structType.GetFullTypeName());

        return $"{prefix}{GetUnsanitizedIdentifier(simpleName)}";
    }

    /// <summary>
    /// Gets a value adapter's class name. In a group of records composing one name for more than
    /// one interface (<paramref name="collidingNames"/>), a FOREIGN interface takes its package
    /// prefix ("clock_RealClockᴠclock_Clock") and the local one stays bare, as the pointer form's
    /// <see cref="AdapterInterfacePrefix"/> rule does. A CLOSED generic interface's argument list is
    /// dropped BEFORE the last-dot scan, as the pointer form's adapterInterfaceName drops it: the class is
    /// one non-generic class implementing the closed interface (<c>clock_RealᴠNower : Nower&lt;nint&gt;</c>),
    /// or, for an OPEN delegate, a class carrying the delegate's own type parameters
    /// (<c>valueFuncᴠValue&lt;T&gt;</c>). Kept, a dotless argument made the class generic over it and a
    /// dotted one was cut inside the list. Keep in sync with the converter's valueAdapterTypeRef.
    /// </summary>
    private static string ValueAdapterName(ITypeSymbol structType, ITypeSymbol interfaceType, string interfaceName, string packageClassName, Compilation compilation, HashSet<string> collidingNames, AdapterAxisDepths axisDepths)
    {
        string groupKey = ValueAdapterGroupKey(structType, interfaceType, compilation);
        string structPart = AdapterAxisStructPart(ValueAdapterStructPart(structType, compilation), structType, groupKey, axisDepths.Structs);
        string interfacePart = GetUnsanitizedIdentifier(GetSimpleName(StripGenericTypeArguments(interfaceName)));

        if (!collidingNames.Contains(groupKey))
            return $"{structPart}{ValueAdapterInfix}{interfacePart}";

        return $"{structPart}{ValueAdapterInfix}{AdapterAxisInterfacePrefix(interfaceType, packageClassName, compilation, groupKey, axisDepths.Interfaces)}{interfacePart}";
    }

    /// <summary>
    /// Gets the collision-grouping key of a value record: the struct part, the infix and the
    /// interface's simple name from its SYMBOL. Never emitted. It carries no arity: a closed generic
    /// interface's argument list never reaches the name (see <see cref="ValueAdapterName"/>), so
    /// <c>I&lt;nint&gt;</c> and a plain <c>I</c> of another package compose ONE class name and must group;
    /// keyed apart, both stayed bare (CS0102). Two instantiations of one interface count once in a
    /// group and are not qualified: the number their records carry (<c>Ordinal</c>) tells their classes
    /// apart, as in the pointer form. The symbol's name keeps a foreign generic's argument list out of the key (a display
    /// string's last dot falls inside <c>G&lt;global::go.@string&gt;</c>). Keep in sync with the
    /// converter's valueAdapterGroupKey in adapterNameCollisions.go.
    /// </summary>
    private static string ValueAdapterGroupKey(ITypeSymbol structType, ITypeSymbol interfaceType, Compilation compilation) =>
        $"{ValueAdapterStructPart(structType, compilation)}{ValueAdapterInfix}{GetUnsanitizedIdentifier(interfaceType.Name)}";

    /// <summary>
    /// Gets the collision-grouping key of a pointer record: the struct key, the pointer glyph and the
    /// interface's simple name from its SYMBOL. Never emitted. A generic interface's argument list
    /// never reaches the class name, so it stays out of the key as well: a display string's last dot
    /// falls inside <c>Handler&lt;global::go.ж&lt;main_package.pod&gt;&gt;</c>, which reduced every
    /// interface of one struct at a <c>pod</c> argument to one key and prefixed names that never met.
    /// Two instantiations of one interface count once in a group, as in the value form
    /// (<see cref="ValueAdapterGroupKey"/>). Keep in sync with the converter's adapterGroupKey in
    /// adapterNameCollisions.go.
    /// </summary>
    private static string PointerAdapterGroupKey(ITypeSymbol structType, ITypeSymbol interfaceType, string packageClassName, Compilation compilation) =>
        $"{AdapterStructKey(structType, packageClassName, compilation)}{PointerPrefix}{GetUnsanitizedIdentifier(interfaceType.Name)}";

    // Whether the package being compiled declares this type. The class name alone does not say so: a package named
    // `flag` that imports Go's own `flag` compiles into a flag_package beside another flag_package.
    private static bool DeclaredByPackage(ITypeSymbol type, string packageClassName, Compilation compilation) =>
        type.ContainingType?.Name == packageClassName &&
        SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, compilation.Assembly);

    private static string AdapterStructKey(ITypeSymbol structType, string packageClassName, Compilation compilation)
    {
        string simpleName = GetUnsanitizedIdentifier(GetSimpleName(StripGenericTypeArguments(structType.ToDisplayString())));
        string? container = structType.ContainingType?.Name;

        if (container is null || !container.EndsWith(PackageSuffix) || DeclaredByPackage(structType, packageClassName, compilation))
            return simpleName;

        return $"{ForeignPackagePrefix(structType)}{simpleName}";
    }

    /// <summary>
    /// Gets the disambiguating package prefix for the INTERFACE side of a COLLIDING adapter name
    /// ("io_" in "bufio_Readerжio_Reader"). Empty for an interface this package declares: at most
    /// one member of a colliding group can be local, so leaving it bare stays unambiguous and
    /// keeps the Go-like short form for the package's own interface.
    /// </summary>
    private static string AdapterInterfacePrefix(ITypeSymbol interfaceType, string packageClassName, Compilation compilation)
    {
        string? container = interfaceType.ContainingType?.Name;

        if (container is null || !container.EndsWith(PackageSuffix) || DeclaredByPackage(interfaceType, packageClassName, compilation))
            return string.Empty;

        return $"{container.Substring(0, container.Length - PackageSuffix.Length)}_";
    }

    // The receiver a pointer adapter or a constraint proxy passes to a value method its type declares: golib's ValueMethodRecv returns the
    // box, and raises Go's panicwrap text, "value method pkg.T.M called using nil *T pointer", for a nil one. The name
    // is the metadata one, without a C# keyword's `@`, which is how golib finds the method's Go name.
    private static string ValueMethodRecvCall(string methodName, string box = "m_box") =>
        $"global::go.GoReflect.ValueMethodRecv({box}, \"{GetUnsanitizedIdentifier(methodName)}\")";

    /// <summary>
    /// Decides whether a foreign package-class extension's FIRST parameter names the struct under
    /// adaptation — the box form's <c>ж&lt;T&gt;</c> argument, or a pointer-receiver ref extension's
    /// receiver.
    /// </summary>
    /// <remarks>
    /// Plain symbol equality answers NO for a CONSTRUCTED generic: the record names
    /// <c>HashTrieMap&lt;object, object&gt;</c> while the extensions are declared over the OPEN
    /// <c>Load&lt;K, V&gt;(this ж&lt;HashTrieMap&lt;K, V&gt;&gt;, K key)</c>, so nothing bound and
    /// every member fell back to <c>m_box.Value.&lt;name&gt;</c> — which binds nothing either, because
    /// the converter emits a Go pointer-receiver method as a package-class EXTENSION and not as an
    /// instance member of the struct. Comparing ORIGINAL DEFINITIONS binds the right method: the
    /// extension is generic over the struct's own parameters, so it infers them from the closed box
    /// at the call site and needs no explicit argument list. Inert for a non-generic struct, whose
    /// original definition is itself.
    /// </remarks>
    private static bool IsForeignReceiverOf(ITypeSymbol receiverParameterType, ITypeSymbol structType)
    {
        if (SymbolEqualityComparer.Default.Equals(receiverParameterType, structType))
            return true;

        return structType is INamedTypeSymbol { IsGenericType: true } &&
               SymbolEqualityComparer.Default.Equals(receiverParameterType.OriginalDefinition, structType.OriginalDefinition);
    }

    private static string ForeignPackagePrefix(ITypeSymbol structType)
    {
        string? packageClassName = structType.ContainingType?.Name;

        if (packageClassName is null || !packageClassName.EndsWith(PackageSuffix))
            return string.Empty;

        return $"{packageClassName.Substring(0, packageClassName.Length - PackageSuffix.Length)}_";
    }

    /// <summary>
    /// The per-group namespace depth of an adapter name's two sides, for the groups whose members the
    /// package name alone does not separate (see <see cref="AdapterAxisDepth"/>). A group absent from a
    /// map keeps the package-name prefix on that side.
    /// </summary>
    private sealed class AdapterAxisDepths
    {
        public AdapterAxisDepths(Dictionary<string, int> structs, Dictionary<string, int> interfaces)
        {
            Structs = structs;
            Interfaces = interfaces;
        }

        public Dictionary<string, int> Structs { get; }

        public Dictionary<string, int> Interfaces { get; }
    }

    /// <summary>
    /// Gets a type's package qualifier chain, innermost first: the package class without its suffix,
    /// then each enclosing namespace out to the root (<c>pb</c>, <c>v2</c>, <c>proto</c>, …, <c>go</c>).
    /// Empty for a type that no package class contains. Keep in sync with the converter's
    /// adapterQualifierSegments, which reads the same chain from a record's spelling.
    /// </summary>
    private static List<string> AdapterQualifierSegments(ITypeSymbol type)
    {
        List<string> segments = [];
        INamedTypeSymbol? container = type.OriginalDefinition.ContainingType;

        if (container is null || !container.Name.EndsWith(PackageSuffix))
            return segments;

        segments.Add(container.Name.Substring(0, container.Name.Length - PackageSuffix.Length));

        for (INamespaceSymbol? space = container.ContainingNamespace; space is { IsGlobalNamespace: false }; space = space.ContainingNamespace)
            segments.Add(space.Name);

        return segments;
    }

    /// <summary>
    /// Gets the qualifier <paramref name="depth"/> segments deep, outermost first and underscore-joined
    /// with a trailing underscore: depth 1 is the package prefix (<c>pb_</c>), depth 2 adds the
    /// enclosing segment (<c>v2_pb_</c>).
    /// </summary>
    private static string AdapterQualifierSuffix(List<string> segments, int depth)
    {
        StringBuilder suffix = new();

        for (int index = Math.Min(depth, segments.Count) - 1; index >= 0; index--)
            suffix.Append(segments[index]).Append('_');

        return suffix.ToString();
    }

    /// <summary>
    /// Records a FOREIGN member's qualifier chain in its group, keyed by its identity (the chain and its
    /// simple name), so two records of one type count once.
    /// </summary>
    private static void AddAdapterAxisChain(Dictionary<string, Dictionary<string, List<string>>> chains, string groupKey, ITypeSymbol type)
    {
        List<string> segments = AdapterQualifierSegments(type);

        if (segments.Count == 0)
            return;

        if (!chains.TryGetValue(groupKey, out Dictionary<string, List<string>>? members))
            chains[groupKey] = members = new Dictionary<string, List<string>>(StringComparer.Ordinal);

        members[$"{string.Join(".", segments)}|{type.OriginalDefinition.Name}"] = segments;
    }

    /// <summary>
    /// Gets, for each group with more than one distinct foreign member on an axis, the shortest depth
    /// at which every member's qualifier differs, when that is deeper than the package name. One depth
    /// for the whole group, so the members stay alike in shape; a group the package name separates is
    /// left out and keeps its name byte-identical.
    /// </summary>
    private static Dictionary<string, int> AdapterAxisDepth(Dictionary<string, Dictionary<string, List<string>>> chains)
    {
        Dictionary<string, int> depths = new(StringComparer.Ordinal);

        foreach (KeyValuePair<string, Dictionary<string, List<string>>> group in chains)
        {
            if (group.Value.Count < 2)
                continue;

            List<List<string>> members = group.Value.OrderBy(member => member.Key, StringComparer.Ordinal).Select(member => member.Value).ToList();
            int longest = members.Max(member => member.Count);
            int depth = longest;

            for (int candidate = 1; candidate <= longest; candidate++)
            {
                if (members.Select(member => AdapterQualifierSuffix(member, candidate)).Distinct(StringComparer.Ordinal).Count() == members.Count)
                {
                    depth = candidate;
                    break;
                }
            }

            if (depth > 1)
                depths[group.Key] = depth;
        }

        return depths;
    }

    /// <summary>
    /// Gets the struct part of an adapter name with its package prefix extended to the group's depth,
    /// or <paramref name="structPart"/> unchanged when the group needs none.
    /// </summary>
    private static string AdapterAxisStructPart(string structPart, ITypeSymbol structType, string groupKey, Dictionary<string, int> depths)
    {
        if (!depths.TryGetValue(groupKey, out int depth))
            return structPart;

        string packagePrefix = ForeignPackagePrefix(structType);
        List<string> segments = AdapterQualifierSegments(structType);

        if (packagePrefix.Length == 0 || segments.Count == 0 || !structPart.StartsWith(packagePrefix, StringComparison.Ordinal))
            return structPart;

        return $"{AdapterQualifierSuffix(segments, depth)}{structPart.Substring(packagePrefix.Length)}";
    }

    /// <summary>
    /// Gets the interface prefix of a colliding adapter name: <see cref="AdapterInterfacePrefix"/>,
    /// extended to the group's depth when the foreign interfaces share a package name.
    /// </summary>
    private static string AdapterAxisInterfacePrefix(ITypeSymbol interfaceType, string packageClassName, Compilation compilation, string groupKey, Dictionary<string, int> depths)
    {
        string prefix = AdapterInterfacePrefix(interfaceType, packageClassName, compilation);

        if (prefix.Length == 0 || !depths.TryGetValue(groupKey, out int depth))
            return prefix;

        return AdapterQualifierSuffix(AdapterQualifierSegments(interfaceType), depth);
    }

    // The constraint clause of an open interface-to-interface adapter over the source's type parameters: for each
    // parameter, the source's own constraints, then the target definition's for the parameter at the same position,
    // its type parameters replaced by the source's. A constraint both carry is written once; a primary constraint
    // (class, struct, unmanaged, notnull) comes first and new() last, as C# requires.
    internal static string GetAdapterConstraintClause(Compilation compilation, ImmutableArray<ITypeParameterSymbol> sourceParameters, INamedTypeSymbol? targetDefinition)
    {
        if (targetDefinition is null || targetDefinition.TypeParameters.Length != sourceParameters.Length)
            return GetGenericConstraintClause(sourceParameters);

        ITypeSymbol[] sourceArguments = sourceParameters.Cast<ITypeSymbol>().ToArray();
        List<string> clauses = new();

        for (int index = 0; index < sourceParameters.Length; index++)
        {
            ITypeParameterSymbol source = sourceParameters[index];
            ITypeParameterSymbol target = targetDefinition.TypeParameters[index];
            string? primary = PrimaryConstraint(source) ?? PrimaryConstraint(target);
            List<string> constraints = new();

            if (primary is not null)
                constraints.Add(primary);

            foreach (ITypeSymbol constraintType in source.ConstraintTypes)
                AddDistinct(constraints, GlobalQualify(constraintType.ToDisplayString()));

            foreach (ITypeSymbol constraintType in target.ConstraintTypes)
                AddDistinct(constraints, GlobalQualify(SubstituteTypeParameters(compilation, constraintType, targetDefinition.TypeParameters, sourceArguments).ToDisplayString()));

            if (source.HasConstructorConstraint || target.HasConstructorConstraint)
                constraints.Add("new()");

            if (constraints.Count > 0)
                clauses.Add($"where {source.Name} : {string.Join(", ", constraints)}");
        }

        return clauses.Count > 0 ? $" {string.Join(" ", clauses)}" : string.Empty;

        static string? PrimaryConstraint(ITypeParameterSymbol typeParameter) =>
            typeParameter.HasReferenceTypeConstraint ? "class" :
            typeParameter.HasValueTypeConstraint ? "struct" :
            typeParameter.HasUnmanagedTypeConstraint ? "unmanaged" :
            typeParameter.HasNotNullConstraint ? "notnull" : null;

        static void AddDistinct(List<string> constraints, string constraint)
        {
            if (!constraints.Contains(constraint))
                constraints.Add(constraint);
        }
    }

    // Replaces each of `from`'s type parameters in `type` by the type at the same position in `to`, through
    // constructed generics and arrays: `Lesser<T>` over a target's T becomes `Lesser<U>` over the source's U.
    private static ITypeSymbol SubstituteTypeParameters(Compilation compilation, ITypeSymbol type, ImmutableArray<ITypeParameterSymbol> from, ITypeSymbol[] to)
    {
        switch (type)
        {
            case ITypeParameterSymbol typeParameter:
                for (int index = 0; index < from.Length; index++)
                {
                    if (SymbolEqualityComparer.Default.Equals(typeParameter, from[index]))
                        return to[index];
                }

                return typeParameter;

            case INamedTypeSymbol { IsGenericType: true } named:
                return named.OriginalDefinition.Construct(named.TypeArguments.Select(argument => SubstituteTypeParameters(compilation, argument, from, to)).ToArray());

            case IArrayTypeSymbol array:
                return compilation.CreateArrayTypeSymbol(SubstituteTypeParameters(compilation, array.ElementType, from, to), array.Rank);

            default:
                return type;
        }
    }

    // Renders the C# `where T : …` clauses for a GENERIC struct's adapter from the struct's own
    // type parameters. The adapter wraps `ж<nistCurve<Point>>`, so it must repeat every constraint
    // nistCurve itself declares (`where Point : nistPoint<Point>`) or the wrapped field is CS0314.
    // Constraint ORDER follows C#'s required sequence: the class/struct/unmanaged/notnull primary
    // constraint first, then base + interface types, then new() last. Interface constraints (the
    // Go case) are global::-qualified like every other generated type reference.
    internal static string GetGenericConstraintClause(IEnumerable<ITypeParameterSymbol> typeParameters)
    {
        List<string> clauses = new();

        foreach (ITypeParameterSymbol typeParameter in typeParameters)
        {
            List<string> constraints = new();

            if (typeParameter.HasReferenceTypeConstraint)
                constraints.Add("class");
            else if (typeParameter.HasValueTypeConstraint)
                constraints.Add("struct");
            else if (typeParameter.HasUnmanagedTypeConstraint)
                constraints.Add("unmanaged");
            else if (typeParameter.HasNotNullConstraint)
                constraints.Add("notnull");

            foreach (ITypeSymbol constraintType in typeParameter.ConstraintTypes)
                constraints.Add(GlobalQualify(constraintType.ToDisplayString()));

            if (typeParameter.HasConstructorConstraint)
                constraints.Add("new()");

            if (constraints.Count > 0)
                clauses.Add($"where {typeParameter.Name} : {string.Join(", ", constraints)}");
        }

        return clauses.Count > 0 ? $" {string.Join(" ", clauses)}" : string.Empty;
    }

    // Whether a generic interface constrains its one type parameter by itself: `type Keyed[T Keyed[T]] interface{ ... }`.
    private static bool SelfConstrained(INamedTypeSymbol interfaceDef) =>
        interfaceDef.TypeParameters.Length == 1 &&
        interfaceDef.TypeParameters[0].ConstraintTypes.Any(constraint => SymbolEqualityComparer.Default.Equals(constraint.OriginalDefinition, interfaceDef));

    // Emits a SELF-REFERENTIAL constraint proxy for a GoImplement(ConstraintProxy = true) record:
    // `elementжinterface : interface<itself>` wrapping ж<element>, with implicit ж<element>↔proxy
    // conversions and one forwarder per interface method (the body forwards to the box's like-named
    // extension; the implicit conversions marshal every self-typed T argument/result). See
    // ConstraintProxyImplTemplate for the rationale.
    private static void EmitConstraintProxy(GeneratorExecutionContext context, ITypeSymbol elementType, INamedTypeSymbol interfaceType, bool closedInterface, string? recordedName, string packageNamespace, string packageName, string packageClassName, string[] usingStatements, HashSet<string> emittedHintNames, HashSet<string> emittedProxies, ForeignPromotions foreignPromotions)
    {
        // A GENERIC element (`GoImplement(typeof(box<>), typeof(lener), ConstraintProxy = true)`) takes one proxy class
        // generic over the element's own parameters, `boxжlenerᴾ<T>`, which a call names at the element's arguments.
        INamedTypeSymbol? elementDefinition = elementType is INamedTypeSymbol { IsGenericType: true } genericElement ? genericElement.OriginalDefinition : null;
        ImmutableArray<ITypeParameterSymbol> elementParameters = elementDefinition?.TypeParameters ?? ImmutableArray<ITypeParameterSymbol>.Empty;
        string typeParameters = elementDefinition is null ? "" : $"<{string.Join(", ", elementParameters.Select(parameter => parameter.Name))}>";

        // A generic interface closed over a call's own type arguments is implemented as the record closes it, with each
        // placeholder (golib's GoTypeParameter0) read as the element's parameter at that position.
        INamedTypeSymbol interfaceDef = closedInterface
            ? (INamedTypeSymbol)ReplaceTypeParameterPlaceholders(context.Compilation, interfaceType, elementParameters)
            : interfaceType.OriginalDefinition;

        // A NON-self-referential constraint (a non-generic method-set interface, tsc's `O optionParser`) takes the same
        // proxy with NO self parameter: nothing mentions the proxy, so every method forwards as written and nothing is
        // refused (docs/phase4/DESIGN-constraint-proxy-nonself.md). A generic interface keeps the self-referential form
        // (its one type parameter is the self); any other arity is not a constraint proxy.
        bool nonSelf = closedInterface || interfaceDef.TypeParameters.Length == 0;

        if (!nonSelf && interfaceDef.TypeParameters.Length != 1)
            return;

        // One proxy per (element, open-interface) pair — the converter records it at every
        // constrained instantiation site (nistCurve[*P224Point] appears several times).
        if (!emittedProxies.Add($"proxy|{elementType.OriginalDefinition.ToDisplayString()}|{interfaceDef.ToDisplayString()}"))
            return;

        // Proxy name element-simple + ж + interface-simple — MUST match the converter's
        // type-argument rendering at the constrained instantiation. The non-self proxy adds a suffix: the same-package
        // POINTER ADAPTER is already named element + ж + interface, and the two classes coexist for one pair. The record
        // gives the name where two pairs would share it (the converter's proxyNameCollisions.go).
        string proxyName = recordedName ?? $"{elementType.Name}{PointerPrefix}{interfaceDef.Name}{(nonSelf ? NonSelfConstraintProxySuffix : "")}";

        // The boxed pointee, fully qualified so a FOREIGN element resolves (nistec.P224Point used
        // from crypto/elliptic).
        string elementName = elementDefinition is null
            ? GlobalQualify(elementType.GetFullTypeName(true))
            : elementDefinition.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

        string proxyRef = proxyName + typeParameters;

        // The interface closed over the proxy ITSELF: `nistPoint<P224PointжnistPoint>`; a non-self interface as it is.
        string interfaceRef = nonSelf
            ? interfaceDef.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)
            : $"{StripGenericTypeArguments(GlobalQualify(interfaceDef.ToDisplayString()))}<{proxyRef}>";

        ITypeParameterSymbol? selfParameter = nonSelf ? null : interfaceDef.TypeParameters[0];
        ProxyForms forms = new(selfParameter, $"{PointerPrefix}<{elementName}>", proxyRef);
        StringBuilder methods = new();

        // A Go constraint interface may EMBED other interfaces, and Go embedding emits as C#
        // interface inheritance (`interface Constrained<T> : Middle`, `interface Middle : Base`).
        // The proxy must forward EVERY member of its method set, not only the ones the constraint
        // declares directly: a member reached through an embed is still part of the interface the
        // proxy claims to implement, and omitting it leaves the proxy not implementing its own
        // interface (CS0535, one per inherited member). net/http's whole test suite sat behind
        // this — `type TBRun[T any] interface { testing.TB; Run(string, func(T)) bool }` gave
        // proxies for *testing.T and *testing.B that each forwarded only Run and were missing all
        // 18 members of the embedded testing.TB (36 diagnostics).
        //
        // C# explicit interface implementation must name the interface that DECLARES the member —
        // `void Derived.M()` is CS0539 when M comes from Base — so each member is qualified by its
        // own declaring interface, closed over the proxy wherever it names the self parameter
        // (`Bar<T>` embedded in `Foo<T>` forwards as `Bar<proxy>.M`).
        //
        // The constraint's OWN members are emitted FIRST, in declaration order, exactly as before,
        // so every proxy that embeds nothing is byte-identical to what this always produced. The
        // embedded interfaces follow, ordered by their rendered reference so the emission is
        // deterministic regardless of the order AllInterfaces happens to report (it is transitive,
        // so a two-level embed needs no recursion of our own).
        List<(string DeclaringRef, INamedTypeSymbol Interface)> methodSets = [(interfaceRef, interfaceDef)];

        methodSets.AddRange(interfaceDef.AllInterfaces
            .Select(embedded => (DeclaringRef: RenderWithProxy(embedded, selfParameter, proxyRef), Interface: embedded))
            .OrderBy(entry => entry.DeclaringRef, StringComparer.Ordinal));

        foreach ((string declaringRef, INamedTypeSymbol methodSet) in methodSets)
        {
            foreach (IMethodSymbol method in methodSet.GetMembers().OfType<IMethodSymbol>().Where(member => member.MethodKind == MethodKind.Ordinary && !member.IsStatic && !IsTwinMember(member)))
            {
                string methodName = EscapeCsKeyword(method.Name);
                string returnType = RenderWithProxy(method.ReturnType, selfParameter, proxyRef);
                string parameters = string.Join(", ", method.Parameters.Select((parameter, index) => $"{RenderWithProxy(parameter.Type, selfParameter, proxyRef)} {SafeParameterName(parameter.Name, index)}"));
                List<string> refused = UnforwardablePositions(method, forms);

                if (methods.Length > 0)
                    methods.Append("\r\n\r\n        ");

                if (refused.Count > 0)
                {
                    methods.Append($"{returnType} {declaringRef}.{methodName}({parameters}) => {RefusedForwarderBody(proxyRef, interfaceDef, method, refused)};");
                    continue;
                }

                string arguments = string.Join(", ", method.Parameters.Select((parameter, index) => MarshalAcrossProxy(SafeParameterName(parameter.Name, index), parameter.Type, forms, false, true, 0)));

                string call = foreignPromotions.Find(elementType, MemberOverBox(context.Compilation, elementType, interfaceDef, method), packageNamespace, packageClassName)
                    ?.Text("m_box", isBox: true, open: false, arguments) ?? $"{BoxMethodCall(ProxyReceiver(context.Compilation, elementType, method, "m_box"), elementType, method.Name, context.Compilation.Assembly)}({arguments})";

                methods.Append($"{returnType} {declaringRef}.{methodName}({parameters}) => {(method.ReturnsVoid ? call : MarshalAcrossProxy(call, method.ReturnType, forms, true, true, 0))};");
            }
        }

        // Each forwarder calls the boxed element's box extension methods (`m_box.Bytes()`), declared
        // in the element type's PACKAGE class; bring that class's NAMESPACE into scope so a FOREIGN
        // element's extensions resolve. The [GoImplement] attribute sits in package_info.cs, whose
        // usings never cover the element (nistec's P224Point used from crypto/elliptic — without this
        // `m_box.Bytes()`/`.SetBytes()` bind nothing, CS1929/CS1501).
        string[] proxyUsings = usingStatements;

        if (elementType.ContainingNamespace is { IsGlobalNamespace: false } elementNamespace)
            proxyUsings = [.. usingStatements, $"using {elementNamespace.ToDisplayString(s_namespaceUsingFormat)};"];

        string proxySource = new ConstraintProxyImplTemplate
        {
            PackageNamespace = packageNamespace,
            PackageName = packageName,
            ProxyName = proxyName,
            TypeParameters = typeParameters,
            OpenTypeParameters = elementDefinition is null ? "" : $"<{new string(',', elementParameters.Length - 1)}>",
            TypeConstraints = GetGenericConstraintClause(elementParameters),
            InterfaceRef = interfaceRef,
            ElementName = elementName,
            // The interface adapter's own rule (public when both sides are public): a proxy is a TYPE ARGUMENT of whatever
            // signature closes the constraint, and Go 1.24's crypto/internal/fips140 ecdh/ecdsa export `P224() *Curve[*P224Point]`,
            // so an always-internal proxy made every such public method CS0050 (RED 8). crypto/elliptic's unexported curves keep
            // their proxies internal under the same rule.
            AdapterScope = AdapterSidePublic(interfaceDef, interfaceDef.Name) && AdapterSidePublic(elementType, elementType.Name) ? "public" : "internal",
            MethodsImplementation = methods.ToString(),
            UsingStatements = proxyUsings
        }
        .Generate();

        context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{proxyName}-proxy.g.cs")), proxySource);
    }

    // What a constraint proxy's forwarder calls member on: the box, whose extension methods are the element's Go methods,
    // or the interface value the element embeds where Go promotes member from there (`type embI struct{ namer }`), which
    // the box has no method for. The pointer adapter goes to the same field. A value method the element declares takes the
    // box golib's ValueMethodRecv has checked, as in that adapter: a nil one raises the text of Go's (*T).M wrapper.
    private static string ProxyReceiver(Compilation compilation, ITypeSymbol elementType, IMethodSymbol member, string box)
    {
        if (elementType is not INamedTypeSymbol element)
            return box;

        string? path = EmbeddedInterfacePath(element, member.Name, compilation.Assembly);

        // Behind another assembly's struct the field may be out of reach; the member go2cs-gen wrote there is called.
        if (path is null)
        {
            path = ForeignInstanceMemberPath(element, member.Name, compilation.Assembly, out string? rival);

            // Two members that cannot be ranked: the box's own call stays, which does not build.
            if (rival is not null)
                path = null;
        }

        if (path is not null)
            return $"{box}.Value.{path}";

        return GoMethodHosts.DeclaresValueMethod(element, member.Name) ? ValueMethodRecvCall(member.Name, box) : box;
    }

    // The interface of a constraint-proxy record with each of golib's placeholder types (`GoTypeParameter0`, which a typeof
    // argument can name where it cannot name the element's own parameter) replaced by the parameter at its position.
    private static ITypeSymbol ReplaceTypeParameterPlaceholders(Compilation compilation, ITypeSymbol type, IReadOnlyList<ITypeSymbol> parameters)
    {
        switch (type)
        {
            case INamedTypeSymbol { IsGenericType: true } named:
                return named.OriginalDefinition.Construct(named.TypeArguments.Select(argument => ReplaceTypeParameterPlaceholders(compilation, argument, parameters)).ToArray());

            case INamedTypeSymbol named when PlaceholderPosition(named) is var position and >= 0 && position < parameters.Count:
                return parameters[position];

            case IArrayTypeSymbol array:
                return compilation.CreateArrayTypeSymbol(ReplaceTypeParameterPlaceholders(compilation, array.ElementType, parameters), array.Rank);

            default:
                return type;
        }
    }

    // A declaration's type-parameter list, `<K, V>`, and its constraint clauses.
    private static (string list, string constraints) TypeParameterList(IEnumerable<ITypeParameterSymbol> parameters) =>
        ($"<{string.Join(", ", parameters.Select(parameter => parameter.Name))}>", GetGenericConstraintClause(parameters));

    // The N of golib's `GoTypeParameterN`, or -1 for any other type.
    private static int PlaceholderPosition(ITypeSymbol type) => type is INamedTypeSymbol { TypeKind: TypeKind.Struct } named &&
        named.Name.StartsWith(TypeParameterPlaceholder, StringComparison.Ordinal) && named.ContainingNamespace?.ToDisplayString() == $"{Namespace}.golib" &&
        int.TryParse(named.Name[TypeParameterPlaceholder.Length..], out int position) ? position : -1;

    // golib's placeholders are `GoTypeParameter0`, `GoTypeParameter1` and so on. MUST match the converter's proxyTypeParameterPlaceholder.
    private const string TypeParameterPlaceholder = "GoTypeParameter";

    // The generic constraint proxy's name: the interface's simple name behind the pointer marker, `жLesser<E>`. The
    // converter names it so at every instantiation that reaches it, and the binder finds it so.
    internal static string GenericConstraintProxyName(INamedTypeSymbol interfaceDef) => $"{PointerPrefix}{interfaceDef.Name}";

    // The element parameter of a generic constraint proxy. The proxy's signatures render every other type fully
    // qualified, so a package type of the same name cannot be confused with it.
    private const string GenericProxyElement = "E";

    // A generic-proxy SLOT's type is the element's own Go-method shape: the self parameter is the BOX, `ж<E>`, except where
    // it is a type argument whose type parameter is constrained by an interface closed over that parameter. Go 1.26's
    // `GraphNode[N GraphNode[N]] interface { Owner() *Graph[N] }` with `Graph[N GraphNode[N]]` is the shape: the converter
    // names the constraint proxy there in the element's method as well (`*Graph[*GNode]` is `ж<Graph<…жGraphNode<GNode>>>`),
    // and the box would not satisfy the constraint at all: `Graph<ж<E>>` was CS0311 in the interface's own assembly
    // (behavioral SelfRefGenerics).
    private static string RenderSlotType(ITypeSymbol type, ITypeParameterSymbol? selfParameter, string boxRef, string proxyRef)
    {
        if (selfParameter is not null && SymbolEqualityComparer.Default.Equals(type, selfParameter))
            return boxRef;

        if (!ContainsTypeParameter(type, selfParameter))
            return GlobalQualify(type.ToDisplayString());

        switch (type)
        {
            case IArrayTypeSymbol array:
                return $"{RenderSlotType(array.ElementType, selfParameter, boxRef, proxyRef)}[]";
            case INamedTypeSymbol { IsTupleType: true } tuple:
                return $"({string.Join(", ", tuple.TupleElements.Select(element => RenderSlotType(element.Type, selfParameter, boxRef, proxyRef)))})";
            case INamedTypeSymbol named:
                ImmutableArray<ITypeParameterSymbol> parameters = named.ConstructedFrom.TypeParameters;

                IEnumerable<string> arguments = named.TypeArguments.Select((argument, index) =>
                    SymbolEqualityComparer.Default.Equals(argument, selfParameter) && index < parameters.Length && IsSelfConstrained(parameters[index])
                        ? proxyRef
                        : RenderSlotType(argument, selfParameter, boxRef, proxyRef));

                return $"{StripGenericTypeArguments(GlobalQualify(named.ConstructedFrom.ToDisplayString()))}<{string.Join(", ", arguments)}>";
            default:
                return GlobalQualify(type.ToDisplayString());
        }
    }

    // Reports whether an interface carries the operator constraints a Go type term lifts to. The operator base interfaces
    // are written by TypeGenerator from the definition's `operators = …` key, and a generator never sees another's output,
    // so the definition is read where TypeGenerator reads it: the [GoType] argument, else the converted declaration's
    // definition comment. An interface whose operator bases are written in source answers through its static abstract
    // members.
    private static bool CarriesOperatorConstraints(INamedTypeSymbol interfaceDef)
    {
        if (interfaceDef.AllInterfaces.Prepend(interfaceDef).Any(type => type.GetMembers().Any(member => member.IsStatic && member.IsAbstract)))
            return true;

        string? definition = interfaceDef.GetAttributes()
            .FirstOrDefault(attribute => attribute.AttributeClass?.Name is $"{GoTypeAttributeName}Attribute" or GoTypeAttributeName)
            ?.ConstructorArguments.FirstOrDefault().Value as string;

        if (string.IsNullOrWhiteSpace(definition))
        {
            definition = interfaceDef.OriginalDefinition.DeclaringSyntaxReferences
                .Select(reference => reference.GetSyntax())
                .OfType<BaseTypeDeclarationSyntax>()
                .Select(declaration => declaration.GetGoTypeDefinitionText())
                .FirstOrDefault(text => !string.IsNullOrWhiteSpace(text));
        }

        return definition is not null && definition.Split([';'], StringSplitOptions.RemoveEmptyEntries)
            .Any(key => key.Split(['='], 2) is [{ } name, _] && name.Trim().Equals("operators", StringComparison.OrdinalIgnoreCase));
    }

    // Reports whether a type parameter is constrained by a generic interface closed over the parameter itself
    // (`where N : GraphNode<N>`), the constraint only a constraint proxy satisfies for a pointer argument.
    private static bool IsSelfConstrained(ITypeParameterSymbol parameter) =>
        parameter.ConstraintTypes.Any(constraint => constraint is INamedTypeSymbol { IsGenericType: true } named &&
            named.TypeArguments.Any(argument => SymbolEqualityComparer.Default.Equals(argument, parameter)));

    // The method set a constraint proxy forwards, each method paired with the interface that DECLARES it closed over
    // the proxy: the constraint's own members first, in declaration order, then every embedded interface's, ordered
    // by its rendered reference (see EmitConstraintProxy, whose order this repeats).
    // M:N (experimental), stage (c) (2026-11-15): a hidden twin member a package built with interface twins (shape `default`)
    // adds beside a marked member (`Readꞏtwin`). It has a default body, the sync fallback, so an adapter never forwards
    // it: the implementer's own twin may not exist (refused, a by-ref receiver), and `m_box.Readꞏtwin(p)` then binds
    // nothing (CS1929). The twin generator adds a twin forwarder where the implementer has one (its forwarders pass).
    private static bool IsTwinMember(IMethodSymbol method) => method.Name.EndsWith(TwinGenerator.Suffix, StringComparison.Ordinal);

    // A constraint interface's member as the element's own method declares it: a self-referential constraint names the
    // element's box where the interface names its type parameter (`less(T)` over `*Node` is `less(ж<Node>)`).
    // A CLOSED constraint (`MoverOf<nint>`) names no self parameter: its member already states the call's own types.
    private static IMethodSymbol MemberOverBox(Compilation compilation, ITypeSymbol elementType, INamedTypeSymbol interfaceDef, IMethodSymbol member)
    {
        if (!interfaceDef.IsDefinition || interfaceDef.TypeParameters.Length != 1 || compilation.GetTypeByMetadataName($"{Namespace}.{PointerPrefix}`1") is not { } box)
            return member;

        INamedTypeSymbol overBox = interfaceDef.Construct(box.Construct(elementType));

        return overBox.AllInterfaces.Prepend(overBox)
            .SelectMany(methodSet => methodSet.GetMembers(member.Name))
            .OfType<IMethodSymbol>()
            .FirstOrDefault(method => SymbolEqualityComparer.Default.Equals(method.OriginalDefinition, member.OriginalDefinition)) ?? member;
    }

    private static List<(string DeclaringRef, IMethodSymbol Method)> ConstraintMethodSet(INamedTypeSymbol interfaceDef, string interfaceRef, string proxyRef)
    {
        ITypeParameterSymbol selfParameter = interfaceDef.TypeParameters[0];
        List<(string DeclaringRef, INamedTypeSymbol Interface)> methodSets = [(interfaceRef, interfaceDef)];

        methodSets.AddRange(interfaceDef.AllInterfaces
            .Select(embedded => (DeclaringRef: RenderWithProxy(embedded, selfParameter, proxyRef), Interface: embedded))
            .OrderBy(entry => entry.DeclaringRef, StringComparer.Ordinal));

        return methodSets
            .SelectMany(entry => entry.Interface.GetMembers().OfType<IMethodSymbol>()
                .Where(member => member.MethodKind == MethodKind.Ordinary && !member.IsStatic && !IsTwinMember(member))
                .Select(method => (entry.DeclaringRef, method)))
            .ToList();
    }

    /// <summary>
    /// Emits the GENERIC constraint proxy <c>жLesser&lt;E&gt; : Lesser&lt;жLesser&lt;E&gt;&gt;</c> for a
    /// self-referential constraint interface this package declares (ConstraintProxyGenerator finds them).
    /// </summary>
    /// <remarks>
    /// Each forwarder calls a static slot typed with the self parameter rendered as the BOX, <c>ж&lt;E&gt;</c>,
    /// so a binder's lambda calls the element's Go method on exactly the types that method declares. Arguments
    /// and results cross the proxy/box boundary through MarshalAcrossProxy, as in a concrete proxy; a method
    /// whose values share the element's storage has no slot, and its forwarder throws the converter's refusal.
    /// One delegate call per forwarded method is the cost of a proxy that does not know its element.
    /// </remarks>
    internal static void EmitGenericConstraintProxy(GeneratorExecutionContext context, INamedTypeSymbol interfaceDef, HashSet<string> emittedHintNames)
    {
        if (interfaceDef.TypeParameters.Length != 1 || interfaceDef.ContainingType is not { } packageClass || !packageClass.Name.EndsWith(PackageSuffix))
            return;

        // A constraint with a type term beside its methods (`interface{ ~int; String() string }`) lifts to an interface over
        // its implementer that inherits the term's static abstract operators (IAdditionOperators and the rest). A Go pointer
        // can never satisfy a type term, so no pointer argument ever needs this proxy, and a proxy class cannot implement
        // static abstract operators at all (CS0535, behavioral ApproxStringMethodConstraint): emit none. The converter
        // records ConstraintProxy only for method-set constraints, so no binder or record names one.
        if (CarriesOperatorConstraints(interfaceDef))
            return;

        // The same holds where the term is on the interface's own parameter (`type Num[T ~int | ~int64] interface{ Add(T) T }`):
        // its clause asks T for the term's operators and a parameterless constructor, which a proxy class does not have (CS0310,
        // CS0311), and Go gives Num no pointer argument either.
        if (interfaceDef.TypeParameters[0].HasConstructorConstraint)
            return;

        string proxyName = GenericConstraintProxyName(interfaceDef);
        string proxyRef = $"{proxyName}<{GenericProxyElement}>";
        string boxRef = $"{PointerPrefix}<{GenericProxyElement}>";
        string interfaceRef = $"{StripGenericTypeArguments(GlobalQualify(interfaceDef.ToDisplayString()))}<{proxyRef}>";
        ITypeParameterSymbol selfParameter = interfaceDef.TypeParameters[0];
        ProxyForms forms = new(selfParameter, boxRef, proxyRef);

        StringBuilder slots = new();
        StringBuilder methods = new();
        HashSet<string> slotNames = new(StringComparer.Ordinal);

        foreach ((string declaringRef, IMethodSymbol method) in ConstraintMethodSet(interfaceDef, interfaceRef, proxyRef))
        {
            string methodName = EscapeCsKeyword(method.Name);
            string slotName = $"{TempVarMarker}{method.Name}";

            // The receiver, then the method's own parameters: a BCL delegate holds at most sixteen.
            if (method.Parameters.Length + 1 > 16)
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, method.Locations.FirstOrDefault(), $"the generic constraint proxy {proxyRef}", $"'{method.Name}' takes more parameters than a slot delegate can hold"));
                return;
            }

            string returnType = method.ReturnsVoid ? "void" : RenderWithProxy(method.ReturnType, selfParameter, proxyRef);
            string parameters = string.Join(", ", method.Parameters.Select((parameter, index) => $"{RenderWithProxy(parameter.Type, selfParameter, proxyRef)} {SafeParameterName(parameter.Name, index)}"));
            List<string> refused = UnforwardablePositions(method, forms);

            if (methods.Length > 0)
                methods.Append("\r\n\r\n        ");

            // A method the proxy cannot forward has no slot to bind, and its forwarder throws the converter's refusal: the
            // interface's own package compiles, and every value-element instantiation (which needs no proxy) works.
            if (refused.Count > 0)
            {
                methods.Append($"{returnType} {declaringRef}.{methodName}({parameters}) => {RefusedForwarderBody(proxyRef, interfaceDef, method, refused)};");
                continue;
            }

            // An interface embedding another that declares the same method (Go permits identical duplicates) forwards
            // both declarations through one slot.
            if (slotNames.Add(slotName))
            {
                IEnumerable<string> slotTypes = method.Parameters.Select(parameter => RenderSlotType(parameter.Type, selfParameter, boxRef, proxyRef)).Prepend(boxRef);

                string slotType = method.ReturnsVoid
                    ? $"global::System.Action<{string.Join(", ", slotTypes)}>"
                    : $"global::System.Func<{string.Join(", ", slotTypes.Append(RenderSlotType(method.ReturnType, selfParameter, boxRef, proxyRef)))}>";

                string discards = method.Parameters.Length == 0 ? "_" : $"({string.Join(", ", Enumerable.Repeat("_", method.Parameters.Length + 1))})";

                if (slots.Length > 0)
                    slots.Append("\r\n\r\n        ");

                slots.Append($"public static {slotType} {slotName} = static {discards} => throw {TempVarMarker}Unbound(\"{method.Name}\");");
            }

            string arguments = string.Join("", method.Parameters.Select((parameter, index) => $", {MarshalAcrossProxy(SafeParameterName(parameter.Name, index), parameter.Type, forms, false, true, 0)}"));
            string call = $"{slotName}(m_box{arguments})";

            methods.Append($"{returnType} {declaringRef}.{methodName}({parameters}) => {(method.ReturnsVoid ? call : MarshalAcrossProxy(call, method.ReturnType, forms, true, true, 0))};");
        }

        string packageNamespace = packageClass.ContainingNamespace.ToDisplayString(s_namespaceUsingFormat);

        string proxySource = new GenericConstraintProxyImplTemplate
        {
            PackageNamespace = packageNamespace,
            PackageName = packageClass.Name[..^PackageSuffix.Length],
            ProxyName = proxyName,
            InterfaceRef = interfaceRef,
            InterfaceName = interfaceDef.Name,
            // Public with its interface: the proxy is a type argument of whatever exported signature closes the constraint.
            AdapterScope = AdapterSidePublic(interfaceDef, interfaceDef.Name) ? "public" : "internal",
            SlotDeclarations = slots.ToString(),
            MethodsImplementation = methods.ToString()
        }
        .Generate();

        context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClass.Name}.{proxyName}-generic-proxy.g.cs")), proxySource);
    }

    /// <summary>
    /// Binds a FOREIGN interface's generic constraint proxy to one element's Go methods: a module initializer
    /// assigning each slot of <c>lib.жLesser&lt;elem.Node&gt;</c> a lambda that calls the like-named method on the box.
    /// </summary>
    /// <remarks>
    /// The slots are read from the proxy the interface's package published, not re-derived from the interface, so
    /// a binder can only bind what that proxy forwards. A package that published none is refused by name: the
    /// converter names the proxy at the instantiation, which could not compile.
    /// </remarks>
    private static void EmitConstraintProxyBind(GeneratorExecutionContext context, AttributeSyntax attributeSyntax, ITypeSymbol elementType, INamedTypeSymbol interfaceType, string packageNamespace, string packageName, string packageClassName, string[] usingStatements, HashSet<string> emittedHintNames, HashSet<string> emittedProxies, ForeignPromotions foreignPromotions)
    {
        INamedTypeSymbol interfaceDef = interfaceType.OriginalDefinition;

        if (interfaceDef.TypeParameters.Length != 1)
            return;

        // One binding per (element, interface) pair, however many instantiation sites recorded it. Keyed by the CLOSED
        // element: each instantiation of a generic element (`Box<int>`, `Box<string>`) closes its own proxy, whose
        // slots are its own statics.
        if (!emittedProxies.Add($"bind|{elementType.ToDisplayString()}|{interfaceDef.ToDisplayString()}"))
            return;

        string proxyName = GenericConstraintProxyName(interfaceDef);

        if (interfaceDef.ContainingType?.GetTypeMembers(proxyName, 1).FirstOrDefault() is not { } proxy)
        {
            context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(), $"'{interfaceDef.ToDisplayString()}' has no generic constraint proxy {proxyName}<E> in its package to bind '{elementType.ToDisplayString()}' to"));
            return;
        }

        // Fully qualified by the symbol's own format: GetFullTypeName's generic arm drops the containing package class
        // (`Box<int>`, CS0246 from the consumer's namespace).
        string elementName = elementType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
        string proxyRef = $"{StripGenericTypeArguments(GlobalQualify(proxy.ToDisplayString()))}<{elementName}>";
        StringBuilder bindings = new();

        foreach (IFieldSymbol slot in proxy.GetMembers().OfType<IFieldSymbol>().Where(field => field.IsStatic && field.Name.StartsWith(TempVarMarker, StringComparison.Ordinal)))
        {
            if (slot.Type is not INamedTypeSymbol { DelegateInvokeMethod: { } invoke })
                continue;

            string arguments = string.Join(", ", invoke.Parameters.Skip(1).Select((_, index) => $"{TempVarMarker}{index}"));
            string parameters = string.Join(", ", new[] { "recv" }.Concat(invoke.Parameters.Skip(1).Select((_, index) => $"{TempVarMarker}{index}")));

            if (bindings.Length > 0)
                bindings.Append("\r\n        ");

            // The interface's member the slot stands for, one of the interface's own or of one it embeds.
            string memberName = slot.Name[TempVarMarker.Length..];

            IMethodSymbol? member = interfaceDef.AllInterfaces.Prepend(interfaceDef)
                .SelectMany(methodSet => methodSet.GetMembers(memberName))
                .OfType<IMethodSymbol>()
                .FirstOrDefault();

            string receiver = member is null ? "recv" : ProxyReceiver(context.Compilation, elementType, member, "recv");
            string? call = member is null ? null : foreignPromotions.Find(elementType, MemberOverBox(context.Compilation, elementType, interfaceDef, member), packageNamespace, packageClassName)
                ?.Text("recv", isBox: true, open: false, arguments);

            bindings.Append($"{proxyRef}.{slot.Name} = static ({parameters}) => {call ?? $"{BoxMethodCall(receiver, elementType, memberName, context.Compilation.Assembly)}({arguments})"};");
        }

        // Each lambda calls the element's box extension methods, declared in the element's package class: bring that
        // class's namespace into scope, as a concrete proxy does.
        string[] bindUsings = usingStatements;

        if (elementType.ContainingNamespace is { IsGlobalNamespace: false } elementNamespace)
            bindUsings = [.. usingStatements, $"using {elementNamespace.ToDisplayString(s_namespaceUsingFormat)};"];

        // Unique within the package class: two elements of one simple name, from two packages, bind separately.
        string methodName = $"{TempVarMarker}Bind{elementType.Name}{PointerPrefix}{interfaceDef.Name}";

        for (int suffix = 2; !emittedProxies.Add($"bindname|{packageNamespace}.{packageName}|{methodName}"); suffix++)
            methodName = $"{TempVarMarker}Bind{elementType.Name}{PointerPrefix}{interfaceDef.Name}{suffix}";

        string bindSource = new ConstraintProxyBindTemplate
        {
            PackageNamespace = packageNamespace,
            PackageName = packageName,
            MethodName = methodName,
            ProxyRef = proxyRef,
            Bindings = bindings.ToString(),
            UsingStatements = bindUsings
        }
        .Generate();

        context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageName}{PackageSuffix}.{elementType.Name}{PointerPrefix}{interfaceDef.Name}-bind.g.cs")), bindSource);
    }
    /// <summary>
    /// Each member of <paramref name="methods"/> that exactly one embedded interface field of <paramref name="structType"/>
    /// declares, keyed to that field's name; null when there is none. A name two fields declare is promoted from
    /// neither, as in Go, and stays on the path it took before.
    /// </summary>
    private static Dictionary<string, string>? InterfaceFieldRoutes(ITypeSymbol structType, List<MethodInfo> methods)
    {
        List<(string FieldName, HashSet<string> Members)> fields = GetEmbeddedInterfaceFieldMembers(structType);

        if (fields.Count == 0)
            return null;

        Dictionary<string, string> routes = new(StringComparer.Ordinal);

        foreach (MethodInfo method in methods)
        {
            string simpleName = GetSimpleName(method.Name);
            List<string> declaring = fields.Where(field => field.Members.Contains(simpleName.TrimStart('@'))).Select(field => field.FieldName).ToList();

            if (declaring.Count == 1)
                routes[simpleName] = EscapeCsKeyword(declaring[0]);
        }

        return routes.Count > 0 ? routes : null;
    }


    /// <summary>
    /// Gets a struct's DEPTH-1 embedded INTERFACE fields, each paired with every member name its
    /// interface declares — including everything that interface itself embeds.
    /// </summary>
    /// <remarks>
    /// A field counts only when it says it is embedded (<see cref="MemberMarkers.IsGoEmbedded"/>): the converter marks every
    /// embed, under whatever name it gives the field or its type (slogtest's <c>wrapper</c> embeds <c>slog.ΔHandler</c> as
    /// <c>Handler</c>; a function-local <c>T1</c> is lifted as <c>TestCallPanic_T1</c>). The name says nothing. An ordinary
    /// field may be named as its interface type (<c>type Chain struct { Pos; Node Node }</c>, text/template/parse's ChainNode),
    /// it promotes nothing, and taken for an embed it answered for the embedded type's method, a silent wrong value.
    /// Enumeration order follows <c>GetMembers</c>, i.e. declaration order, so the emission it feeds is deterministic.
    /// </remarks>
    private static List<(string FieldName, HashSet<string> Members)> GetEmbeddedInterfaceFieldMembers(ITypeSymbol structType) =>
        structType.GetMembers()
            .OfType<IFieldSymbol>()
            .Where(field => !field.IsStatic && field.Type is INamedTypeSymbol { TypeKind: TypeKind.Interface } && MemberMarkers.IsGoEmbedded(field))
            .Select(field => (field.Name, new HashSet<string>(((INamedTypeSymbol)field.Type).AllInterfaces
                .Concat([(INamedTypeSymbol)field.Type])
                .SelectMany(iface => iface.GetMembers().OfType<IMethodSymbol>())
                .Select(method => method.Name), StringComparer.Ordinal)))
            .ToList();

    /// <summary>
    /// The name of the struct's one Go-embedded field of <paramref name="interfaceType"/> when it is not the interface's
    /// own name: an embed declared through a type ALIAS (protoreflect's <c>type ExtensionDescriptor = FieldDescriptor</c>)
    /// is named after the alias, while its C# type is the interface the alias names. Null otherwise.
    /// </summary>
    /// <remarks>
    /// The embed may sit below struct embeds (<c>type outer struct{ inner }</c> over <c>type inner struct{ ExtensionDescriptor }</c>):
    /// TypeGenerator declares the promoted accessor on the outer struct under the field's own name, so the walk takes
    /// the shallowest depth holding such an embed, as Go's selector does, and answers only when exactly one is there
    /// and no shallower level declares a FIELD of that name. It crosses pointer embeds (cel-go's <c>mutableList{ *baseList }</c>
    /// over <c>baseList{ Adapter }</c>), as the accessors do. Only a field can shadow it: a Go method is an extension
    /// method, never a struct member, and a promoted accessor TypeGenerator declared (visible on a struct read from
    /// metadata) is a property under the very name the walk is looking for.
    /// </remarks>
    private static string? AliasEmbedFieldName(ITypeSymbol structType, ITypeSymbol interfaceType)
    {
        List<ITypeSymbol> level = [structType];
        List<ITypeSymbol> shallower = [];
        HashSet<ITypeSymbol> visited = new(SymbolEqualityComparer.Default);

        while (level.Count > 0)
        {
            List<IFieldSymbol> embeds = level.SelectMany(type => type.GetMembers())
                .OfType<IFieldSymbol>()
                .Where(field => !field.IsStatic && SymbolEqualityComparer.Default.Equals(field.Type, interfaceType) && MemberMarkers.IsGoEmbedded(field))
                .ToList();

            if (embeds.Count > 0)
            {
                return embeds is [var embed] && embed.Name != interfaceType.Name &&
                       !shallower.Any(type => type.GetMembers(embed.Name).OfType<IFieldSymbol>().Any(field => !field.IsStatic)) ? embed.Name : null;
            }

            shallower.AddRange(level);
            level = [.. level.Where(visited.Add).SelectMany(EmbeddedStructsThroughPointers).Where(type => !visited.Contains(type))];
        }

        return null;
    }

    /// <summary>
    /// The path to the embedded field of <paramref name="interfaceType"/> that a shallower field of the same Go name hides, or
    /// <c>null</c> where none does. A hidden field promotes its methods in Go, and has no accessor on the struct.
    /// </summary>
    /// <remarks>
    /// <c>type providerCore struct{ noop.TracerProvider }</c> over <c>type TracerProvider struct{ embedded.TracerProvider }</c>: the
    /// selector <c>p.TracerProvider</c> is noop's struct, and the method of embedded's interface is promoted through both fields,
    /// <c>TracerProvider.ΔTracerProvider</c>. The path starts at the deepest of its fields that the struct does promote, whose
    /// accessor crosses what is above it, and which another assembly may not export. An embed that is ambiguous at its depth
    /// has no path.
    /// </remarks>
    private static string? HiddenEmbedPath(ITypeSymbol structType, ITypeSymbol interfaceType)
    {
        List<(ITypeSymbol type, List<IFieldSymbol> path)> level = [(structType, [])];
        HashSet<ITypeSymbol> visited = new(SymbolEqualityComparer.Default);
        List<Dictionary<string, int>> goNames = [];

        while (level.Count > 0)
        {
            List<(IFieldSymbol field, List<IFieldSymbol> path)> fields = level
                .SelectMany(item => item.type.GetMembers().OfType<IFieldSymbol>().Where(field => !field.IsStatic).Select(field => (field, item.path)))
                .ToList();

            goNames.Add(fields.GroupBy(item => GoFieldName(item.field)).ToDictionary(group => group.Key, group => group.Count()));

            List<(IFieldSymbol field, List<IFieldSymbol> path)> embeds = fields
                .Where(item => SymbolEqualityComparer.Default.Equals(item.field.Type, interfaceType) && MemberMarkers.IsGoEmbedded(item.field))
                .ToList();

            if (embeds.Count > 0)
            {
                if (embeds is not [var embed] || !goNames.Take(goNames.Count - 1).Any(names => names.ContainsKey(GoFieldName(embed.field))))
                    return null;

                return spell([.. embed.path, embed.field]);
            }

            level.ForEach(item => visited.Add(item.type));

            level = fields
                .Where(item => MemberMarkers.IsGoEmbedded(item.field))
                .Select(item => (type: (ITypeSymbol)Unboxed(item.field.Type), path: (List<IFieldSymbol>)[.. item.path, item.field]))
                .Where(item => item.type.TypeKind == TypeKind.Struct && !visited.Contains(item.type))
                .ToList();
        }

        return null;

        string spell(List<IFieldSymbol> path)
        {
            int start = path.Count - 1;

            // The field at depth `start` is promoted where no shallower field, and no other at its depth, has its name.
            while (start > 0 && (goNames[start][GoFieldName(path[start])] > 1 || goNames.Take(start).Any(names => names.ContainsKey(GoFieldName(path[start])))))
                start--;

            return string.Join(".", path.Skip(start).Select((field, index) =>
            {
                string name = index == 0 && start > 0 && IsReservedMemberName(structType, field.Name) ? ShadowVarMarker + field.Name : EscapeCsKeyword(field.Name);

                return start + index < path.Count - 1 && !SymbolEqualityComparer.Default.Equals(Unboxed(field.Type), field.Type) ? $"{name}.Value" : name;
            }));
        }
    }

    private static ITypeSymbol Unboxed(ITypeSymbol type) =>
        type is INamedTypeSymbol { Name: "ж", TypeArguments: [var boxed] } box && box.ContainingNamespace.ToDisplayString() == "go" ? boxed : type;

    // The Go name of a field: the converter declares one named like its struct or a type parameter of it Δ-led (CS0542, CS0102).
    private static string GoFieldName(IFieldSymbol field) =>
        field.Name.StartsWith(ShadowVarMarker, StringComparison.Ordinal) && GetGoNameStamp(field) is null &&
        IsReservedMemberName(field.ContainingType, field.Name[ShadowVarMarker.Length..]) ? field.Name[ShadowVarMarker.Length..] : field.Name;

    private static bool IsReservedMemberName(ITypeSymbol structType, string name) =>
        structType.Name == name || structType is INamedTypeSymbol named && named.TypeParameters.Any(parameter => parameter.Name == name);

    /// <summary>
    /// Resolves the name of the struct FIELD embedding <paramref name="interfaceType"/> when it
    /// differs from the interface's own simple name, or <c>null</c> when the usual derivation holds.
    /// </summary>
    /// <remarks>
    /// Only a FUNCTION-LOCAL lift diverges — the converter renames the TYPE to
    /// <c>&lt;Func&gt;_&lt;name&gt;</c> and stamps the original Go name on it, while the embed field
    /// keeps that original name. The stamp is required to match a field that actually exists AND
    /// whose type is this interface, so an ordinary field can never be mistaken for an embed:
    /// <c>type PtrType struct { CommonType; Type Type }</c> has no stamped lift and resolves to
    /// <c>null</c>, leaving today's behaviour exactly as it was.
    /// </remarks>
    private static string? ResolveEmbedFieldName(ITypeSymbol structType, ITypeSymbol interfaceType)
    {
        // An interface whose Go name starts with Δ is embedded under that name, which its [GoName] stamp carries:
        // dropping the marker as a rename's would address a field the struct does not declare.
        string? localName = GetGoLocalName(interfaceType) ?? GetDeltaLedGoName(interfaceType) ?? SameNameEmbedFieldName(structType, interfaceType);

        if (string.IsNullOrEmpty(localName))
            return HiddenEmbedPath(structType, interfaceType) ?? AliasEmbedFieldName(structType, interfaceType);

        bool declared = structType.GetMembers()
            .OfType<IFieldSymbol>()
            .Any(field => !field.IsStatic && field.Name == localName &&
                          SymbolEqualityComparer.Default.Equals(field.Type, interfaceType));

        if (declared)
            return localName;

        if (HiddenEmbedPath(structType, interfaceType) is { } hiddenPath)
            return hiddenPath;

        // The same-name interface embedded BELOW a struct embed (x/net's ipv4/ipv6 `PacketConn{…; payloadHandler}` over
        // `payloadHandler{net.PacketConn; …}`) is no field of this struct: the field is the embedded struct's, under the
        // interface's own name, and TypeGenerator declares its promoted accessor here as `ΔPacketConn` (CS0542 forbids the
        // bare name). Deriving `PacketConn` named the TYPE: CS0120 on the members, CS1061 on the twins.
        return localName == SameNameEmbedFieldName(structType, interfaceType) && PromotesFieldThroughStructEmbeds(structType, interfaceType) ? localName : null;
    }

    /// <summary>
    /// Reports whether Go's selector <c>s.&lt;interface name&gt;</c> on <paramref name="structType"/> selects an
    /// <paramref name="interfaceType"/> field declared by a struct it embeds, at any depth below its own fields.
    /// </summary>
    /// <remarks>
    /// Go's rule, walked over symbols: the shallowest depth holding a member of that name decides, and it selects only
    /// when exactly one member there carries the name. Embeds are value struct fields that say they are embedded
    /// (MemberMarkers.IsGoEmbedded), under whatever name. A pointer embed is not walked: no case
    /// needs it, and leaving it out can only keep today's derivation, never bind a wrong field. Only a FIELD counts at a
    /// level, as in AliasEmbedFieldName: Go methods are extension methods, and a TypeGenerator promoted accessor on a
    /// struct read from metadata is a property that stands for a DEEPER field, so it must not veto a real one here.
    /// </remarks>
    private static bool PromotesFieldThroughStructEmbeds(ITypeSymbol structType, ITypeSymbol interfaceType)
    {
        string fieldName = interfaceType.Name;
        List<INamedTypeSymbol> level = EmbeddedValueStructs(structType).ToList();
        HashSet<ITypeSymbol> visited = new(SymbolEqualityComparer.Default) { structType };

        while (level.Count > 0)
        {
            List<IFieldSymbol> named = level.SelectMany(type => type.GetMembers(fieldName)).OfType<IFieldSymbol>().Where(field => !field.IsStatic).ToList();

            if (named.Count > 0)
                return named is [IFieldSymbol only] && SymbolEqualityComparer.Default.Equals(only.Type, interfaceType);

            level = level.Where(visited.Add).SelectMany(EmbeddedValueStructs).Where(type => !visited.Contains(type)).ToList();
        }

        return false;
    }

    /// <summary>
    /// The field names <paramref name="structType"/> promotes from its value struct embeds, at any depth: the names
    /// TypeGenerator declares a promoted accessor for on the struct itself.
    /// </summary>
    /// <remarks>
    /// TypeGenerator's rule (StructTypeTemplate.PromotesField): a name promotes when it occurs exactly once at the
    /// shallowest depth holding it, and an ambiguity at one depth inhibits every deeper match. A name the struct
    /// declares itself (<paramref name="ownNames"/>) is decided at depth 0 and never promotes. The walk reads FIELDS
    /// only, as PromotesFieldThroughStructEmbeds does: a promoted accessor on a struct read from metadata stands for a
    /// deeper field, which the walk reaches at its own depth. Each level keeps every occurrence, so a type reached by
    /// two sibling embeds counts twice, as in Go. Unlike the other embed walks, this one crosses POINTER embeds
    /// (`ж&lt;T&gt;`), because TypeGenerator declares promoted accessors through them too (a `span` reached through
    /// `*inner` collided as CS0102). A pointer embed can recur (`type T struct{ *T }`), so, as in Go's own lookup, a
    /// type is expanded only at the first depth it is reached. A defined type (`type F3 mid`) declares no field: its fields,
    /// in Go its own, are those of the struct it is defined over, at the same depth (FieldAccessGenerator.FieldHolder).
    /// Without that step an interface method beside a field of its name below F3 was a second member (CS0102).
    /// </remarks>
    private static IEnumerable<string> PromotedStructFieldNames(Compilation compilation, ITypeSymbol structType, IReadOnlyCollection<string> ownNames)
    {
        HashSet<string> decided = new(ownNames, StringComparer.Ordinal);
        List<string> promoted = [];
        List<INamedTypeSymbol> level = embedsOf(structType);
        HashSet<ITypeSymbol> expanded = new(SymbolEqualityComparer.Default) { structType };

        // The expanded set ends a pointer cycle; the depth cap only guards against a malformed symbol graph.
        for (int depth = 1; level.Count > 0 && depth <= 32; depth++)
        {
            Dictionary<string, int> counts = new(StringComparer.Ordinal);

            foreach (IFieldSymbol field in level.SelectMany(type => type.GetMembers()).OfType<IFieldSymbol>().Where(field => !field.IsStatic && !field.IsImplicitlyDeclared && field.Name != "_"))
                counts[field.Name] = counts.TryGetValue(field.Name, out int count) ? count + 1 : 1;

            foreach (KeyValuePair<string, int> entry in counts)
            {
                if (!decided.Add(entry.Key))
                    continue;

                if (entry.Value == 1)
                    promoted.Add(entry.Key);
            }

            level = level.Where(expanded.Add).SelectMany(embedsOf).ToList();
        }

        return promoted;

        List<INamedTypeSymbol> embedsOf(ITypeSymbol type) =>
            EmbeddedStructsThroughPointers(type).Select(embed => FieldAccessGenerator.FieldHolder(compilation, embed)).ToList();
    }

    // The struct types structType embeds by value or through a pointer box (`ж<T>`). As for an interface field
    // (GetEmbeddedInterfaceFieldMembers) the mark alone decides: an ordinary field named as its struct type
    // (`struct{ Namer; Q Q }`, Q with a field Who) promotes no field, and taken for an embed it made Namer's method Who
    // an explicit member, which `u.Who` as a method value cannot name (CS1113).
    private static IEnumerable<INamedTypeSymbol> EmbeddedStructsThroughPointers(ITypeSymbol structType) =>
        structType.GetMembers()
            .OfType<IFieldSymbol>()
            .Where(field => !field.IsStatic)
            .Select(field => (field, type: field.Type is INamedTypeSymbol { Name: "ж", TypeArguments: [INamedTypeSymbol boxed] } box &&
                                           box.ContainingNamespace.ToDisplayString() == "go" ? boxed : field.Type as INamedTypeSymbol))
            .Where(pair => pair.type is { TypeKind: TypeKind.Struct } && MemberMarkers.IsGoEmbedded(pair.field))
            .Select(pair => pair.type!);

    private static IEnumerable<INamedTypeSymbol> EmbeddedValueStructs(ITypeSymbol structType) =>
        structType.GetMembers()
            .OfType<IFieldSymbol>()
            .Where(field => !field.IsStatic && field.Type is INamedTypeSymbol { TypeKind: TypeKind.Struct } && MemberMarkers.IsGoEmbedded(field))
            .Select(field => (INamedTypeSymbol)field.Type);

    /// <summary>
    /// The Δ-escaped embed field name for a struct named like the interface it embeds, or <c>null</c>.
    /// </summary>
    /// <remarks>
    /// A C# member cannot share its enclosing type's name (CS0542), so the converter declares Go's
    /// <c>type Encoding struct { encoding.Encoding }</c> (and the everyday <c>type Conn struct { net.Conn }</c>)
    /// with the embed field <c>ΔEncoding</c>. Deriving the field from the interface's simple name spelled
    /// <c>Encoding</c>, which inside <c>struct Encoding</c> binds the TYPE (CS0120) and is no member of it
    /// (CS1061). Only the exact collision qualifies: the struct and the interface share a simple name.
    /// </remarks>
    private static string? SameNameEmbedFieldName(ITypeSymbol structType, ITypeSymbol interfaceType) =>
        structType.Name == interfaceType.Name ? ShadowVarMarker + interfaceType.Name : null;

    // The usings of an implementation or pointer adapter, with the namespace of each embed whose methods it may forward
    // to. Those forwards are in EXTENSION form (`this.ExitError.Error()`), which binds only where the namespace of the
    // class declaring the method is in scope: the file's own and enclosing namespaces, and its usings. The usings are
    // the [GoImplement] record's file's (package_info.cs), which never name a NESTED namespace the package's does not
    // enclose, so `struct{ *exec.ExitError }` (os/exec's methods are in go.os) satisfying an interface from a module
    // package or package main was CS1929 on every member (k8s.io/utils exec's ExitErrorWrapper). The constraint proxy
    // imports its element's namespace for the same reason (EmitConstraintProxy).
    private static string[] WithEmbedNamespaces(string[] usingStatements, ITypeSymbol structType, string packageNamespace)
    {
        if (structType is not INamedTypeSymbol namedStruct)
            return usingStatements;

        List<string> usings = [.. usingStatements];

        IEnumerable<INamedTypeSymbol> embeds = StructDeclarationSyntaxExtensions.GetPointerEmbeds(namedStruct).Select(embed => embed.Type)
            .Concat(StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(namedStruct).Select(embed => embed.Type));

        foreach (INamedTypeSymbol embed in embeds)
        {
            if (embed.ContainingNamespace is not { IsGlobalNamespace: false } embedNamespace)
                continue;

            string name = embedNamespace.ToDisplayString();

            if (name == packageNamespace || packageNamespace.StartsWith(name + ".", StringComparison.Ordinal))
                continue;

            string @using = $"using {embedNamespace.ToDisplayString(s_namespaceUsingFormat)};";

            if (!usings.Contains(@using))
                usings.Add(@using);
        }

        return usings.Count == usingStatements.Length ? usingStatements : [.. usings];
    }

    /// <summary>
    /// The fully qualified package class (<c>global::go.….X_package</c>) declaring the type of the
    /// struct's VALUE embed <paramref name="embedName"/>, or <c>null</c> when the embed member does
    /// not resolve to a type nested in a class.
    /// </summary>
    private static string? ResolveValueEmbedPackageClass(ITypeSymbol structType, string embedName) =>
        ResolveValueEmbedType(structType, embedName)?.ContainingType is INamedTypeSymbol packageClass
            ? packageClass.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat)
            : null;

    // The class of each method the embed's type declares in a method holder, by the method's name. A type declares
    // a method once, so its holders (two where a test file adds methods) share no name.
    //
    // And of each method it promotes from ANOTHER package: those forwarders are in its cross-package class,
    // `{pkg}ᴛ{Struct}ᴛxpkg` beside its package class, which carries no host attribute ([GoPromotedHost] marks only the
    // same-package promotions), so it is found by the name StructTypeTemplate mints, as that template finds an
    // embed's own. os/exec's ExitError promotes ExitCode and String from os.ProcessState: without this the call named
    // exec_package, which holds neither (CS1501, `struct{ exec.ExitError }` satisfying an interface). A Go type does
    // not declare a method it promotes, so the class shares no name with the holders. Only a VALUE receiver is
    // taken: the static call passes the embed's value.
    private static Dictionary<string, string>? ValueEmbedHolderClasses(INamedTypeSymbol embedType)
    {
        IReadOnlyList<INamedTypeSymbol> holders = GoMethodHosts.MethodHolders(embedType);

        Dictionary<string, string> classes = new(StringComparer.Ordinal);

        foreach (INamedTypeSymbol holder in holders)
        {
            string holderName = holder.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

            foreach (string member in holder.MemberNames)
            {
                if (!classes.ContainsKey(member))
                    classes[member] = holderName;
            }
        }

        foreach (KeyValuePair<string, string> forwarded in CrossPackageForwarderMethods(embedType) ?? [])
        {
            if (!classes.ContainsKey(forwarded.Key))
                classes[forwarded.Key] = forwarded.Value;
        }

        return classes.Count == 0 ? null : classes;
    }

    // The class of each value-receiver method a struct's cross-package class holds, by the method's name, or null. Only a
    // VALUE receiver whose type IS the struct is taken: the static call passes the struct's value.
    private static Dictionary<string, string>? CrossPackageForwarderMethods(INamedTypeSymbol structType)
    {
        if (GoMethodHosts.CrossPackageForwarderClass(structType) is not INamedTypeSymbol forwarders)
            return null;

        string forwardersName = forwarders.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
        Dictionary<string, string> classes = new(StringComparer.Ordinal);

        foreach (IMethodSymbol method in forwarders.GetMembers().OfType<IMethodSymbol>())
        {
            if (method is { IsExtensionMethod: true, Parameters: [{ RefKind: RefKind.None } receiver, ..] } &&
                SymbolEqualityComparer.Default.Equals(receiver.Type.OriginalDefinition, structType.OriginalDefinition))
            {
                if (!classes.ContainsKey(method.Name))
                    classes[method.Name] = forwardersName;
            }
        }

        return classes.Count == 0 ? null : classes;
    }

    // Whether code compiled into current can reach an internal member of assembly: its own, or one granting it access.
    private static bool AssemblyReachable(IAssemblySymbol? assembly, IAssemblySymbol current) =>
        assembly is not null && (SymbolEqualityComparer.Default.Equals(assembly, current) || assembly.GivesAccessTo(current));

    // Whether code compiled into current can name the instance field fieldName of type: a public field, or one of an
    // assembly current reaches.
    internal static bool FieldReachable(ITypeSymbol type, string fieldName, IAssemblySymbol current) =>
        type.GetMembers(fieldName).OfType<IFieldSymbol>().Any(field => !field.IsStatic &&
            (field.DeclaredAccessibility == Accessibility.Public || AssemblyReachable(field.ContainingAssembly, current)));

    // The names of the public, ordinary instance methods a type declares, or null when it declares none.
    internal static HashSet<string>? PublicInstanceMethodNames(INamedTypeSymbol type)
    {
        HashSet<string> names = new(type.GetMembers().OfType<IMethodSymbol>()
            .Where(method => method is { MethodKind: MethodKind.Ordinary, IsStatic: false, DeclaredAccessibility: Accessibility.Public })
            .Select(method => method.Name), StringComparer.Ordinal);

        return names.Count == 0 ? null : names;
    }

    // The members of methods that ForeignInstanceMemberPath finds a path for, by name with the path, or null when none;
    // reportUnranked hears each member the walk cannot rank, with the two paths it could not rank against each other.
    private static Dictionary<string, string>? ForeignInstanceMemberPaths(INamedTypeSymbol structType, IEnumerable<MethodInfo> methods, IAssemblySymbol current, Action<string, string, string> reportUnranked)
    {
        Dictionary<string, string> paths = new(StringComparer.Ordinal);

        foreach (MethodInfo method in methods)
        {
            string name = GetSimpleName(method.Name).TrimStart('@');

            // The converter's record says which one Go calls (ForeignPromotions).
            if (paths.ContainsKey(name) || method.ForeignPromotion is not null)
                continue;

            string? path = ForeignInstanceMemberPath(structType, name, current, out string? rival);

            if (path is not null && rival is not null)
                reportUnranked(name, path, rival);

            if (path is not null)
                paths[name] = path;
        }

        return paths.Count == 0 ? null : paths;
    }

    // An embed's path (`in`, `in.Value`) with each name that is a C# keyword escaped.
    private static string EscapedPath(string path) =>
        string.Join(".", path.Split('.').Select(EscapeCsKeyword));

    // The embed path from structType to the struct of ANOTHER assembly that holds member as a public instance method --
    // the member go2cs-gen wrote in that assembly for a method Go promotes through fields it does not export -- or null.
    // It walks as Go's promotion does, one depth at a time: a struct of this assembly is walked into (`Wrap struct{
    // Outer }` over `Outer struct{ lib.Handle }`), a foreign one is not (its fields past it may be unexported), every
    // embed of a struct is walked (`struct{ lib.Handle; lib.Hidden }`), and a pointer embed is spelled through its box
    // (`PtrOuter.Handle.Value`), and an embed is read by its resolved type (WalkEmbeds). A depth where the member is
    // declared any other way (a Go method, an embedded interface field) ends the walk with null, since Go's selector
    // names that member there; the other arms handle it. The converter's own call site walks the same way
    // (hiddenInterfaceCutMember).
    //
    // A foreign struct's member sits at least one depth below the struct, behind the fields this assembly cannot see:
    // found at the embeds of walk level i (Go depth i + 1), it is at Go depth i + 2 or deeper. A member of this
    // assembly found at the next level is at Go depth i + 2 exactly, so in a program Go accepts it is the shallower
    // one (`struct{ lib.Handle; L }` with `L struct{ X }` calls X's method): the walk looks one level further before
    // it answers, and gives the member up to the other arms when that level declares it. A member of this assembly
    // two or more levels deeper cannot be ranked against the hidden depth: the walk answers that member's path as
    // rival, and the record reports both as an error rather than guess (UnrankedMember, docs/KnownIssues.md), and so
    // does a second foreign find, at the same level or any deeper one, since neither hidden depth can be read. Go methods that go2cs-gen
    // promotes in this compilation are not visible to this walk (a generator does not see another's output), so a
    // struct of this assembly is read by its declared methods, interface fields and embeds. A Go method set entry of a
    // defined type (`type D Gn[int]`, MethodInfo.EntryDepth) reads as a method of D, but Go reaches it Depth embeds
    // below D: the walk ranks it at that level, as a method declared there, where it ranked it at D's own level and
    // gave up the shallower foreign find to it.
    //
    // The struct can hold the answer itself: a method it declares, or the forwarder that the converter writes, from Go's own
    // selection, for a method it ranks past another package's struct (its GoPromoted mark; unwrittenPromotions.go). The
    // record then calls that one, and there is nothing to rank.
    private static string? ForeignInstanceMemberPath(INamedTypeSymbol structType, string member, IAssemblySymbol current, out string? rival)
    {
        string? path = RankedForeignMemberPath(structType, member, current, out rival);

        if (rival is null || GoMethodEntryDepth(structType, member) is null)
            return path;

        rival = null;

        return null;
    }

    private static string? RankedForeignMemberPath(INamedTypeSymbol structType, string member, IAssemblySymbol current, out string? rival)
    {
        List<(string Path, INamedTypeSymbol Type)> level = [("", structType)];
        HashSet<ISymbol> seen = new(SymbolEqualityComparer.Default) { structType };
        List<(int Level, string Path)> entries = [];
        string? candidate = null;
        int candidateLevel = 0;
        rival = null;

        for (int depth = 0; level.Count > 0 || entries.Exists(entry => entry.Level >= depth); depth++)
        {
            List<string> found = [];
            string? declaredAt = null;
            List<(string, INamedTypeSymbol)> next = [];

            foreach ((string path, INamedTypeSymbol type) in level)
            {
                foreach ((string fieldName, HashSet<string> members) in GetEmbeddedInterfaceFieldMembers(type))
                {
                    if (members.Contains(member))
                        declaredAt ??= path.Length == 0 ? fieldName : $"{path}.{fieldName}";
                }

                foreach ((string name, INamedTypeSymbol embed) in WalkEmbeds(type))
                {
                    string embedPath = path.Length == 0 ? EscapedPath(name) : $"{path}.{EscapedPath(name)}";

                    if (GoMethodEntryDepth(embed, member) is int entryDepth)
                    {
                        if (entryDepth == 0)
                            declaredAt ??= embedPath;
                        else
                            entries.Add((depth + entryDepth, embedPath));
                    }
                    else if (!SymbolEqualityComparer.Default.Equals(embed.ContainingAssembly, current))
                    {
                        if (PublicInstanceMethodNames(embed)?.Contains(member) is true)
                            found.Add(embedPath);
                    }
                    else if (seen.Add(embed))
                        next.Add((embedPath, embed));
                }
            }

            foreach ((int entryLevel, string entryPath) in entries)
            {
                if (entryLevel == depth)
                    declaredAt ??= entryPath;
            }

            if (candidate is not null)
            {
                // The level after a foreign find: a member of this assembly here is the shallower one.
                if (depth == candidateLevel + 1 && declaredAt is not null)
                    return null;

                // Otherwise the member here, or a second foreign one, cannot be ranked against the hidden depth.
                if (declaredAt is not null || found.Count > 0)
                {
                    rival = declaredAt ?? found[0];
                    return candidate;
                }
            }
            else if (declaredAt is not null)
                return null;
            else if (found.Count > 0)
            {
                // Two foreign finds at one level: neither hidden depth can be read, so neither can be ranked.
                if (found is not [string single])
                {
                    rival = found[1];
                    return found[0];
                }

                candidate = single;
                candidateLevel = depth;
            }

            level = next;
        }

        return candidate;
    }

    // Go's selection of member on structType, as the DIRECT embed it goes through. Known is false where the walk
    // cannot rank the member: another assembly's struct holds it by a forwarder that does not say its depth (a member
    // promoted through fields that assembly does not export, ForeignInstanceMemberPath's case), and no other occurrence
    // is shallower than the first level that can be: one below that struct, which does not declare it. Embed is the direct
    // embed's field name, or null where Go selects no method through an embed: the struct declares it, a field of the
    // name is as shallow, or two occurrences tie at the shallowest depth.
    //
    // The walk is Go's, one depth at a time over every embed, value and pointer: a type's method at the type's depth
    // (GoMethodEntryDepth, a defined type's entry and another assembly's promoted forwarder at the depth their mark
    // says), an embedded interface's methods one level below the type that embeds it, and a field at the depth of the
    // type that has it. A type that holds the member is not walked into for it (its entry or forwarder is that
    // promotion), and another assembly's struct is read by its methods alone. Every path is walked, so the same type
    // reached twice at one depth is the tie Go reports; the walk stops at a fixed depth for an embedding cycle.
    internal static (bool Known, string? Embed) GoSelectedEmbed(INamedTypeSymbol structType, string member, IAssemblySymbol current)
    {
        if (GoMethodEntryDepth(structType, member) == 0 || HasGoField(structType, member))
            return (true, null);

        List<(int Depth, string First)> occurrences = [];
        List<(string First, INamedTypeSymbol Type)> level = [];

        // The first depth an occurrence with no depth of its own can lie at.
        int unranked = int.MaxValue;

        foreach ((string fieldName, HashSet<string> members) in GetEmbeddedInterfaceFieldMembers(structType))
        {
            if (members.Contains(member))
                occurrences.Add((1, fieldName));
        }

        foreach ((string path, INamedTypeSymbol embed) in WalkEmbeds(structType))
        {
            if (embed.TypeKind != TypeKind.Interface)
                level.Add((path.EndsWith(".Value", StringComparison.Ordinal) ? path[..^".Value".Length] : path, embed));
        }

        for (int depth = 1; depth <= 32 && (level.Count > 0 || occurrences.Exists(each => each.Depth >= depth)); depth++)
        {
            List<(string, INamedTypeSymbol)> next = [];

            foreach ((string first, INamedTypeSymbol type) in level)
            {
                if (HasGoField(type, member))
                {
                    occurrences.Add((depth, ""));
                    continue;
                }

                if (GoMethodEntryDepth(type, member) is int below)
                {
                    occurrences.Add((depth + below, first));
                    continue;
                }

                if (!SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, current))
                {
                    // Two embeds of the other package's struct tie for the member: that is an occurrence, of no embed.
                    foreach ((string name, int tied) in GoMethodHosts.AmbiguousPromotions(type))
                    {
                        if (name == member)
                            occurrences.Add((depth + tied, ""));
                    }

                    // `struct{ lib.M; lib.A }`, M a struct of lib's that embeds A: M's member lies below M, so A's is the
                    // shallower one. The walk gave up here, and the pointer adapter called M's.
                    if (HoldsUnrankedForwarder(type, member) || PublicInstanceMethodNames(type)?.Contains(member) is true)
                        unranked = Math.Min(unranked, depth + 1);

                    continue;
                }

                foreach ((_, HashSet<string> members) in GetEmbeddedInterfaceFieldMembers(type))
                {
                    if (members.Contains(member))
                        occurrences.Add((depth + 1, first));
                }

                foreach ((_, INamedTypeSymbol embed) in WalkEmbeds(type))
                {
                    if (embed.TypeKind != TypeKind.Interface)
                        next.Add((first, embed));
                }
            }

            if (depth >= unranked)
                return (false, null);

            List<string> here = [.. occurrences.Where(each => each.Depth == depth).Select(each => each.First)];

            if (here.Count > 0)
                return here is [{ Length: > 0 } one] ? (true, one) : (true, null);

            level = next;
        }

        return (unranked == int.MaxValue, null);
    }

    // Whether Go selects structType's member from an interface field, of its own or of a struct below it. Each struct is
    // read as its own assembly reads it: GoSelectedEmbed does not walk into another assembly's structs.
    private static bool SelectsInterfaceField(INamedTypeSymbol structType, string member)
    {
        INamedTypeSymbol? type = structType;

        for (int depth = 0; type is not null && depth < 32; depth++)
        {
            if (GetEmbeddedInterfaceFieldMembers(type).Any(field => field.Members.Contains(member)))
                return true;

            if (GoSelectedEmbed(type, member, type.ContainingAssembly) is not (true, string selected))
                return false;

            type = WalkEmbeds(type).FirstOrDefault(each => each.Path == selected || each.Path == $"{selected}.Value").Type;
        }

        return false;
    }

    // Whether Go selects structType's member through an embed that has it as a method, declared or marked, and not from an
    // interface field alone. The type generator promotes such a method and writes its forms: over `type F lib.Wrap`, which has
    // Speak by the converter's forwarder, `struct{ F }` got a pointer form from there and one from the promoted interface (CS0121).
    private static bool SelectsMethodBelow(INamedTypeSymbol structType, string member, IAssemblySymbol current)
    {
        INamedTypeSymbol? type = structType;

        for (int depth = 0; type is not null && depth < 32; depth++)
        {
            if (GoSelectedEmbed(type, member, current) is not (true, string selected))
                return false;

            type = WalkEmbeds(type).FirstOrDefault(each => each.Path == selected || each.Path == $"{selected}.Value").Type;

            if (type is not null && GoMethodEntryDepth(type, member) is not null)
                return true;
        }

        return false;
    }

    // Whether another assembly's struct, which GoMethodEntryDepth found no depth for, holds member all the same: by a
    // forwarder with no mark, written by a go2cs-gen that did not mark it. Go reaches it at a depth not known here.
    private static bool HoldsUnrankedForwarder(INamedTypeSymbol type, string member)
    {
        if (type.ContainingType is not INamedTypeSymbol packageClass)
            return false;

        IEnumerable<IMethodSymbol> crossPackage = GoMethodHosts.CrossPackageForwarderClass(type)?.GetMembers(member).OfType<IMethodSymbol>() ?? [];

        foreach (IMethodSymbol method in GoMethodHosts.PackageMethods(packageClass, type, member).Concat(crossPackage))
        {
            if (method is not { IsStatic: true, Parameters.Length: > 0 })
                continue;

            ITypeSymbol receiver = method.Parameters[0].Type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments: [var element] } ? element : method.Parameters[0].Type;

            if (SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, type.OriginalDefinition))
                return true;
        }

        return false;
    }

    // The embeds of structType down to the interface field Go selects member from, as C# spells them from a value of it, or
    // null where Go selects a struct's method, or a field on the way is another assembly's own. A generic struct's box has no
    // forwarder of such a member where the struct has several value embeds (`struct{ lib.T; holder; e E }` over
    // `holder struct{ lib.Decoder }`), so its pointer adapter goes to the field.
    private static string? EmbeddedInterfacePath(INamedTypeSymbol structType, string member, IAssemblySymbol current) =>
        EmbeddedInterfacePath(structType, member, current, out _);

    // The same, with the interface the field at the end of the path holds.
    private static string? EmbeddedInterfacePath(INamedTypeSymbol structType, string member, IAssemblySymbol current, out INamedTypeSymbol? held)
    {
        string path = "";
        INamedTypeSymbol type = structType;

        held = null;

        for (int depth = 0; depth < 32; depth++)
        {
            if (GoSelectedEmbed(type, member, current) is not (true, string selected))
                return null;

            if (GetEmbeddedInterfaceFieldMembers(type).Any(field => field.FieldName == selected && field.Members.Contains(member)))
            {
                held = type.GetMembers(selected).OfType<IFieldSymbol>().First(field => !field.IsStatic).Type as INamedTypeSymbol;

                return FieldReachable(type, selected, current) ? $"{path}{EscapeCsKeyword(selected)}" : null;
            }

            (string hop, INamedTypeSymbol embed) = WalkEmbeds(type).FirstOrDefault(each => each.Path == selected || each.Path == $"{selected}.Value");

            if (hop is null || GoMethodEntryDepth(embed, member) is not null || !FieldReachable(type, selected, current))
                return null;

            path += hop == selected ? $"{EscapeCsKeyword(selected)}." : $"{EscapeCsKeyword(selected)}.Value.";
            type = embed;
        }

        return null;
    }

    // The methods Go promotes to structType from the interfaces it embeds, at any depth, each with the path of the field
    // that holds the interface, or of the other assembly's struct that has the method as a member, behind a field that may be
    // that assembly's own. The type may have no forwarder for one, so its generated method set calls it here (MethodSet).
    internal static IEnumerable<(string Path, IMethodSymbol Method)> EmbeddedInterfaceMethods(INamedTypeSymbol structType, IAssemblySymbol current)
    {
        HashSet<string> names = new(StringComparer.Ordinal);
        HashSet<ITypeSymbol> visited = new(SymbolEqualityComparer.Default);
        Queue<INamedTypeSymbol> types = new([structType]);

        while (types.Count > 0)
        {
            INamedTypeSymbol type = types.Dequeue();

            if (!visited.Add(type))
                continue;

            IEnumerable<string> members = GetEmbeddedInterfaceFieldMembers(type).SelectMany(field => field.Members);

            // Behind a field this assembly cannot see: the methods of the Go interfaces that the other assembly's struct meets
            // by a member of its own. A Go interface is nested in its package's class, apart from golib's error.
            if (!SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, current) && PublicInstanceMethodNames(type) is { } own)
            {
                members = members.Concat(type.AllInterfaces.Where(each => each.ContainingType is not null || each.Name == "error")
                    .SelectMany(each => each.GetMembers().OfType<IMethodSymbol>()).Select(method => method.Name).Where(own.Contains));
            }

            foreach (string member in members)
            {
                if (names.Add(member) && EmbeddedInterfaceMethod(structType, member, current) is { } method)
                    yield return method;
            }

            foreach ((_, INamedTypeSymbol embed) in WalkEmbeds(type))
            {
                if (embed.TypeKind == TypeKind.Struct)
                    types.Enqueue(embed);
            }
        }
    }

    private static (string Path, IMethodSymbol Method)? EmbeddedInterfaceMethod(INamedTypeSymbol structType, string member, IAssemblySymbol current)
    {
        string? path = EmbeddedInterfacePath(structType, member, current, out INamedTypeSymbol? holder);

        if (path is null)
        {
            path = ForeignInstanceMemberPath(structType, member, current, out string? rival);
            holder = structType;

            if (path is null || rival is not null)
                return null;

            for (string rest = path; rest.Length > 0 && holder is not null;)
            {
                (string hop, holder) = WalkEmbeds(holder).Select(each => (EscapedPath(each.Path), each.Type))
                    .FirstOrDefault(each => rest == each.Item1 || rest.StartsWith($"{each.Item1}.", StringComparison.Ordinal));

                rest = hop is null || rest.Length == hop.Length ? "" : rest[(hop.Length + 1)..];
            }
        }

        return holder?.AllInterfaces.Where(_ => holder.TypeKind == TypeKind.Interface).Prepend(holder)
            .SelectMany(declaring => declaring.GetMembers(member))
            .OfType<IMethodSymbol>()
            .FirstOrDefault(each => each is { MethodKind: MethodKind.Ordinary, IsStatic: false, DeclaredAccessibility: Accessibility.Public }) is { } method ? (path, method) : null;
    }

    // Whether Go's selection of member on another assembly's struct can go through its embed embedName. The struct's
    // own build ranked its embeds and says how deep the method it selected lies, on the forwarder it wrote for it; the
    // embed's method says how deep it lies below the embed. `type T struct{ lib2.Inner; lib2.U }`, U with a Decode and
    // Inner with one a level further down: T's forwarder says 1, Inner's 1, and U's method 0, so it is U's. Another package
    // took Inner's, the first value embed that has the method, for a *T in an interface. Where the struct has no forwarder,
    // it has the method from an embedded interface, or the embeds this assembly sees decide. embedName can also be the
    // accessor of an embed further down, which the struct promotes as a field (T has one named V for Inner's V), so its
    // own depth counts (EmbedDepth).
    private static bool ForeignSelectionPasses(INamedTypeSymbol structType, string embedName, INamedTypeSymbol embedType, string member, IAssemblySymbol current)
    {
        if (GoMethodEntryDepth(structType, member) is int selectedDepth)
            return GoMethodEntryDepth(embedType, member) is not int below || below + EmbedDepth(structType, embedName, embedType) == selectedDepth;

        if (PublicInstanceMethodNames(structType)?.Contains(member) is true)
            return false;

        return GoSelectedEmbed(structType, member, current) is not (true, string selected) || selected.TrimStart('@') == embedName.TrimStart('@');
    }

    // How many embeds below another assembly's struct its embed embedName, of type embedType, lies: 1 for its own field, and
    // one more for each embed the accessor property of that name is promoted through. The walk reads the fields marked an
    // embed, exported or not, value or pointer; 1 where it finds none.
    private static int EmbedDepth(INamedTypeSymbol structType, string embedName, INamedTypeSymbol embedType)
    {
        List<INamedTypeSymbol> level = [structType];

        for (int depth = 1; depth <= 32 && level.Count > 0; depth++)
        {
            List<INamedTypeSymbol> next = [];

            foreach (IFieldSymbol field in level.SelectMany(type => type.GetMembers().OfType<IFieldSymbol>()))
            {
                if (field.IsStatic || field.Type is not INamedTypeSymbol fieldType || !MemberMarkers.IsGoEmbedded(field))
                    continue;

                if (fieldType is { Name: PointerPrefix, TypeArguments: [INamedTypeSymbol element] })
                    fieldType = element;

                if (field.Name == embedName && SymbolEqualityComparer.Default.Equals(fieldType, embedType))
                    return depth;

                next.Add(fieldType);
            }

            level = next;
        }

        return 1;
    }

    // Whether type has a Go field named name: an instance field of the struct, embedded or not.
    private static bool HasGoField(INamedTypeSymbol type, string name) =>
        type.GetMembers(name).Any(member => member is IFieldSymbol { IsStatic: false, IsImplicitlyDeclared: false });

    // The embeds of a struct the walk reads, each with the path that spells it (a pointer embed through its box,
    // `.Value`): every field marked a Go embed, by its resolved type, so a generic instantiation (`Gn[int]`, the
    // field `Gn` of type `Gn<nint>`) and an alias (`XA = X`, the field `XA` of type `X`) are walked as Go walks them,
    // and the property embeds the name convention finds (GetForeignValueEmbeds, GetPointerEmbeds). The name
    // convention alone misses both shapes, and a member promoted through either went unseen: the walk forwarded the
    // foreign struct's member where Go calls the one below the generic or alias embed.
    internal static List<(string Path, INamedTypeSymbol Type)> WalkEmbeds(INamedTypeSymbol type)
    {
        List<(string, INamedTypeSymbol)> embeds = [];
        HashSet<string> names = new(StringComparer.Ordinal);

        foreach (IFieldSymbol field in type.GetMembers().OfType<IFieldSymbol>())
        {
            if (field.IsStatic || field.Type is not INamedTypeSymbol fieldType || !MemberMarkers.IsGoEmbedded(field))
                continue;

            names.Add(field.Name);

            if (fieldType is { Name: PointerPrefix, TypeArguments: [INamedTypeSymbol element] })
                embeds.Add(($"{field.Name}.Value", element));
            else
                embeds.Add((field.Name, fieldType));
        }

        foreach ((string name, INamedTypeSymbol embed) in StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(type))
        {
            if (names.Add(name))
                embeds.Add((name, embed));
        }

        foreach ((string name, INamedTypeSymbol embed) in StructDeclarationSyntaxExtensions.GetPointerEmbeds(type))
        {
            if (names.Add(name))
                embeds.Add(($"{name}.Value", embed));
        }

        return embeds;
    }

    // Reports, once per member of a record, a member Go promotes both through another assembly's struct, whose hidden
    // depth this assembly cannot see, and through a struct of this assembly two or more levels below it, or through a
    // second struct of another assembly. It names both embeds, as the walk spells them (a pointer embed through its box,
    // `.Value`), so the declaration the message asks for can call the one Go selects.
    private static void ReportUnrankedMember(GeneratorExecutionContext context, AttributeSyntax attributeSyntax, INamedTypeSymbol structType, string member, string foreignPath, string rivalPath, HashSet<string> reported)
    {
        if (!reported.Add(member))
            return;

        context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.UngeneratableRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(),
            $"Go promotes '{member}' to '{structType.Name}' through '{foreignPath}', another package's struct whose fields this assembly cannot see, and " +
            $"through '{rivalPath}', further down or of another package; which one Go calls depends on a depth go2cs-gen cannot read. Declare '{member}' " +
            $"on '{structType.Name}', calling the one Go selects"));
    }

    // Whether type has a Go method named member, and how far below type Go reaches it: 0 for a method the type
    // declares, a static of its package class, method holders or promoted-method class whose receiver is the type or its
    // box; the Depth of its [GoPromoted(Depth = N)] mark for a defined type's Go method set entry and for a method the
    // type promotes, from its own package or another; null for none (GoMethodHosts.RankedMethods).
    //
    // The method may be declared under its marked name: the converter renames a func type's method that shares its name
    // with a member of every delegate (Common.IsDelegateMemberName), and the forwarders that promote it keep that name.
    private static int? GoMethodEntryDepth(INamedTypeSymbol type, string member)
    {
        int? depth = GoMethodEntryDepthOf(type, member);

        if (IsDelegateMemberName(member) && GoMethodEntryDepthOf(type, $"{ShadowVarMarker}{member}") is int marked && !(depth <= marked))
            return marked;

        return depth;
    }

    // The call of elementType's Go method named member on box, a pointer to it, up to its arguments. On a pointer to a func
    // type `box.Value(...)` calls the func: Value is a property of ж<T>, and C# calls a property whose type is a delegate.
    // A method Value that the converter did not mark is one the func type itself declares, and is called on the func.
    private static string BoxMethodCall(string box, ITypeSymbol elementType, string member, IAssemblySymbol current)
    {
        string name = EscapeCsKeyword(DelegateForwardName(elementType, member, current) ?? member);

        return name == "Value" && elementType.TypeKind == TypeKind.Delegate ? $"(~{box}).{name}" : $"{box}.{name}";
    }

    // The marked name a forward to structType's Go method named member must call, where Go selects a func type's method
    // that the converter renamed (Common.IsDelegateMemberName): `h.Invoke(…)` calls the delegate, never the method. Null
    // where the selected method kept its name, or where the walk cannot rank the member.
    internal static string? DelegateForwardName(ITypeSymbol structType, string member, IAssemblySymbol current)
    {
        if (!IsDelegateMemberName(member))
            return null;

        string marked = $"{ShadowVarMarker}{member}";
        INamedTypeSymbol? type = structType as INamedTypeSymbol;

        for (int depth = 0; type is not null && depth <= 32; depth++)
        {
            if (GoMethodEntryDepth(type, member) is int entryDepth)
                return GoMethodEntryDepthOf(type, marked) == entryDepth ? marked : null;

            if (GoSelectedEmbed(type, member, current) is not (true, string selected))
                return null;

            type = WalkEmbeds(type).FirstOrDefault(embed => embed.Path == selected || embed.Path == $"{selected}.Value").Type;
        }

        return null;
    }

    private static int? GoMethodEntryDepthOf(INamedTypeSymbol type, string member)
    {
        if (type.ContainingType is not INamedTypeSymbol packageClass)
            return null;

        int? depth = null;

        foreach ((_, int entryDepth) in GoMethodHosts.RankedMethods(packageClass, type, member))
        {
            if (depth is null || entryDepth < depth)
                depth = entryDepth;
        }

        return depth;
    }

    private static INamedTypeSymbol? ResolveValueEmbedType(ITypeSymbol structType, string embedName) =>
        structType.GetMembers(GetUnsanitizedIdentifier(embedName))
            .Select(member => member switch { IPropertySymbol property => property.Type, IFieldSymbol field => field.Type, _ => null })
            .OfType<INamedTypeSymbol>()
            .FirstOrDefault();

    /// <summary>
    /// Reads a lifted type's ORIGINAL Go name from its <c>[GoLocalName]</c> stamp, or <c>null</c>
    /// when it carries none.
    /// </summary>
    /// <remarks>
    /// The converter stamps a function-local NAMED lift — struct (visitStructType) and interface
    /// (visitInterfaceType) alike — because the hoisted <c>&lt;Func&gt;_&lt;name&gt;</c> identifier
    /// no longer carries the Go name anything downstream needs to ask about. An ANONYMOUS lift has
    /// no Go name and is deliberately unstamped.
    /// </remarks>
    private static string? GetGoLocalName(ITypeSymbol type) =>
        type.GetAttributes()
            .FirstOrDefault(attribute => attribute.AttributeClass?.Name is "GoLocalNameAttribute" or "GoLocalName")
            ?.ConstructorArguments.FirstOrDefault().Value as string;

    private static string SafeParameterName(string name, int index) => string.IsNullOrEmpty(name) ? $"arg{index}" : EscapeCsKeyword(name);

    // The two spellings of the self parameter across a constraint proxy's boundary: the element's Go methods (and a
    // generic proxy's slots) take and return the BOX, the proxy's own signatures the PROXY.
    // Self is null for a NON-self-referential constraint: nothing mentions it, so every type converts as written.
    private sealed record ProxyForms(ITypeParameterSymbol? Self, string BoxRef, string ProxyRef)
    {
        public string Render(ITypeSymbol type, bool asProxy) => asProxy ? RenderWithProxy(type, Self, ProxyRef) : RenderSlotType(type, Self, BoxRef, ProxyRef);

        // A type both spellings name identically, or that C# converts implicitly: the self parameter itself (the
        // proxy declares both conversions), or a tuple of such types (C# converts a tuple element-wise).
        public bool ConvertsImplicitly(ITypeSymbol type) =>
            !ContainsTypeParameter(type, Self) ||
            SymbolEqualityComparer.Default.Equals(type, Self) ||
            Render(type, true) == Render(type, false) ||
            type is INamedTypeSymbol { IsTupleType: true } tuple && tuple.TupleElements.All(element => ConvertsImplicitly(element.Type));
    }

    // Marshals ONE value across a constraint proxy's boundary: `expression`, spelled with the self parameter as the
    // box (toProxy) or as the proxy (!toProxy), becomes the other spelling. Returns null when the value cannot cross.
    //
    // - A type that converts implicitly (ProxyForms.ConvertsImplicitly) passes as written where C# has a target type
    //   (an argument, a result, a lambda's return), and is cast elsewhere.
    // - A DELEGATE is re-wrapped in a lambda over the target's own parameter types, marshalling each argument the
    //   other way and the result this way, to any depth; a nil func stays nil. C# delegate variance needs a reference
    //   conversion and never lifts the proxy's user-defined one through `Action<>`/`Func<>` (net/http's
    //   `TBRun[T any] interface { testing.TB; Run(string, func(T)) bool }` is the shape).
    // - A Go ARRAY (golib's array<T>) is copied element by element, which is exact: Go copies arrays.
    // - A tuple marshals element by element.
    // - Every other shape SHARES the element's storage in Go (a slice, map, channel or pointer of the self parameter,
    //   or a generic type carrying it through a parameter that is not self-constrained): a proxy is a separate object
    //   per box, so a copy would compile and break Go's aliasing. The converter refuses an instantiation that would
    //   reach such a proxy (constraintProxyForwarding.go), and its forwarder throws the same refusal.
    //
    // Lambda parameters and pattern variables carry the temp marker and the nesting depth, which no Go identifier can
    // spell, so they shadow neither the forwarder's parameters nor each other.
    private static string? MarshalAcrossProxy(string expression, ITypeSymbol type, ProxyForms forms, bool toProxy, bool targetTyped, int depth)
    {
        if (forms.ConvertsImplicitly(type))
            return targetTyped || !ContainsTypeParameter(type, forms.Self) || forms.Render(type, true) == forms.Render(type, false)
                ? expression
                : $"(({forms.Render(type, toProxy)})({expression}))";

        switch (type)
        {
            case INamedTypeSymbol { TypeKind: TypeKind.Delegate, DelegateInvokeMethod: { } invoke } when invoke.Parameters.All(parameter => parameter.RefKind == RefKind.None):
            {
                string function = $"{TempVarMarker}f{depth}";
                List<string> lambdaParameters = [];
                List<string> arguments = [];

                for (int index = 0; index < invoke.Parameters.Length; index++)
                {
                    IParameterSymbol parameter = invoke.Parameters[index];
                    string name = $"{TempVarMarker}a{depth}_{index}";

                    if (MarshalAcrossProxy(name, parameter.Type, forms, !toProxy, true, depth + 1) is not { } argument)
                        return null;

                    lambdaParameters.Add($"{forms.Render(parameter.Type, toProxy)} {name}");
                    arguments.Add(argument);
                }

                string call = $"{function}({string.Join(", ", arguments)})";
                string? body = invoke.ReturnsVoid ? call : MarshalAcrossProxy(call, invoke.ReturnType, forms, toProxy, true, depth + 1);

                return body is null ? null : $"({expression} is {{ }} {function} ? new {forms.Render(type, toProxy)}(({string.Join(", ", lambdaParameters)}) => {body}) : null)";
            }
            case INamedTypeSymbol { Name: "array", Arity: 1, ContainingType: null } array when array.ContainingNamespace?.ToDisplayString() == "go":
            {
                ITypeSymbol elementType = array.TypeArguments[0];
                string element = $"{TempVarMarker}e{depth}";

                if (MarshalAcrossProxy(element, elementType, forms, toProxy, true, depth + 1) is not { } converted)
                    return null;

                return $"new {forms.Render(type, toProxy)}(global::System.Linq.Enumerable.ToArray(global::System.Linq.Enumerable.Select<{forms.Render(elementType, !toProxy)}, {forms.Render(elementType, toProxy)}>({expression}, {element} => {converted})))";
            }
            case INamedTypeSymbol { IsTupleType: true } tuple:
            {
                string value = $"{TempVarMarker}t{depth}";
                List<string> elements = [];

                for (int index = 0; index < tuple.TupleElements.Length; index++)
                {
                    if (MarshalAcrossProxy($"{value}.Item{index + 1}", tuple.TupleElements[index].Type, forms, toProxy, false, depth + 1) is not { } element)
                        return null;

                    elements.Add(element);
                }

                return $"({expression} switch {{ var {value} => ({string.Join(", ", elements)}) }})";
            }
            default:
                return null;
        }
    }

    // A forwarder body for a constraint method the proxy cannot forward: the refusal the converter gives every
    // instantiation that would reach it, thrown as a Go panic. `phrases` names each position ("returns slice<N>"), parenthesized after the qualified method.
    private static string RefusedForwarderBody(string proxyName, INamedTypeSymbol interfaceDef, IMethodSymbol method, IEnumerable<string> phrases) =>
        $"throw global::go.builtin.panic(\"go2cs: constraint proxy {proxyName}: {interfaceDef.Name}.{method.Name} ({string.Join(", ", phrases)}), which in Go shares the element's own storage; a proxy is a separate object per pointer and cannot forward it, so go2cs refuses every instantiation of {interfaceDef.Name} over a pointer element\")";

    // The positions of a constraint method that cannot cross the proxy boundary, as "returns T" / "takes T" phrases.
    private static List<string> UnforwardablePositions(IMethodSymbol method, ProxyForms forms)
    {
        List<string> phrases = [];

        foreach (IParameterSymbol parameter in method.Parameters)
        {
            if (MarshalAcrossProxy(parameter.Name, parameter.Type, forms, false, true, 0) is null)
                phrases.Add($"takes {parameter.Type.ToDisplayString(SymbolDisplayFormat.MinimallyQualifiedFormat)}");
        }

        if (!method.ReturnsVoid && MarshalAcrossProxy("result", method.ReturnType, forms, true, true, 0) is null)
            phrases.Add($"returns {method.ReturnType.ToDisplayString(SymbolDisplayFormat.MinimallyQualifiedFormat)}");

        return phrases;
    }

    // Reports whether a type mentions the interface's self-type parameter anywhere in its shape.
    private static bool ContainsTypeParameter(ITypeSymbol type, ITypeParameterSymbol? typeParameter) => type switch
    {
        _ when typeParameter is null => false,
        _ when SymbolEqualityComparer.Default.Equals(type, typeParameter) => true,
        IArrayTypeSymbol array => ContainsTypeParameter(array.ElementType, typeParameter),
        INamedTypeSymbol named => named.TypeArguments.Any(argument => ContainsTypeParameter(argument, typeParameter)),
        _ => false
    };

    // Renders a type for a proxy method signature with the interface's self-type parameter T
    // rewritten to the proxy itself — `T`→proxy, `(T, error)`→`(proxy, error)`, `[]T`→`proxy[]`,
    // `Foo<T>`→`Foo<proxy>`. A type with no T renders exactly as the interface declares it.
    private static string RenderWithProxy(ITypeSymbol type, ITypeParameterSymbol? selfParameter, string proxyName)
    {
        if (selfParameter is not null && SymbolEqualityComparer.Default.Equals(type, selfParameter))
            return proxyName;

        if (!ContainsTypeParameter(type, selfParameter))
            return GlobalQualify(type.ToDisplayString());

        switch (type)
        {
            case IArrayTypeSymbol array:
                return $"{RenderWithProxy(array.ElementType, selfParameter, proxyName)}[]";
            case INamedTypeSymbol { IsTupleType: true } tuple:
                return $"({string.Join(", ", tuple.TupleElements.Select(element => RenderWithProxy(element.Type, selfParameter, proxyName)))})";
            case INamedTypeSymbol named:
                return $"{StripGenericTypeArguments(GlobalQualify(named.ConstructedFrom.ToDisplayString()))}<{string.Join(", ", named.TypeArguments.Select(argument => RenderWithProxy(argument, selfParameter, proxyName)))}>";
            default:
                return GlobalQualify(type.ToDisplayString());
        }
    }

    // THE ᴠ ADAPTER TIER IS INTERNAL (COORD ruling ADAPTER-TIER-INTERNAL, 2026-12-11). An interface-sourced adapter
    // (SourceᴠTarget) and a value adapter (pkg_StructᴠIface) are named only by their bare composed name, inside the
    // package that declares them (the converter's valueAdapterTypeRef), and golib reaches them only through
    // IInterfaceAdapter / IValueAdapter. A metadata census of every published nugetgo module and 208 standard-library
    // assemblies read no adapter type referenced from another assembly (lane H, 2026-12-11, against a control on golib's
    // box that read 381). Public, they were surface nobody could use that the binary-compatibility guard still had to
    // police: twelve left with the named-interface embed coverage and reddened the 1.26.12.1 pack. The POINTER-form
    // adapters (Sж I) keep their side-derived scope: another assembly does bind them (io/fs's PathErrorжerror from os).
    private const string AdapterTierScope = "internal";

    // Shorthand for the shared rule (Common.EffectiveScopeIsPublic) at this generator's adapter and
    // operator scope decisions, where the name is already in hand.
    private static bool AdapterSidePublic(ITypeSymbol type, string name) => EffectiveScopeIsPublic(type, GetSimpleName(name));

    // True when every type argument of a closed generic, at any depth, is reachable from another
    // assembly: a type parameter is the caller's and counts as public, an array is its element, and a
    // named argument takes the shared scope rule and then its own arguments.
    private static bool TypeArgumentsPublic(ITypeSymbol type) => type switch
    {
        INamedTypeSymbol named => named.TypeArguments.All(argument => argument switch
        {
            ITypeParameterSymbol => true,
            IArrayTypeSymbol array => TypeArgumentsPublic(array.ElementType) && (array.ElementType is ITypeParameterSymbol || EffectiveScopeIsPublic(array.ElementType, GetSimpleName(array.ElementType.Name))),
            _ => EffectiveScopeIsPublic(argument, GetSimpleName(argument.Name)) && TypeArgumentsPublic(argument)
        }),
        _ => true
    };

    private static string? GetNamespace(FileScopedNamespaceDeclarationSyntax? namespaceSyntax)
    {
        return namespaceSyntax?.Name.ToString();
    }

    private static string? GetFirstClassName(CompilationUnitSyntax compilationUnit)
    {
        return compilationUnit.DescendantNodes().OfType<ClassDeclarationSyntax>().FirstOrDefault()?.Identifier.Text;
    }

    /// <summary>
    /// Re-opens <paramref name="closedInterface"/> over the OPEN definition of
    /// <paramref name="constructedTarget"/>: every occurrence of the target itself and of each of its type
    /// arguments becomes the open target and its type parameters. Returns null when nothing re-opens, or
    /// when any member of the candidate is not satisfied by a Go method the open target declares (a
    /// package-class extension method over its receiver) or has by a record of another package's unexported method
    /// (<see cref="ForeignPromotions.Records"/>), in which case the closed form is kept. An argument
    /// equal to several of the target's arguments is tried at each of their parameters.
    /// </summary>
    private static INamedTypeSymbol? ReopenInterfaceOverTarget(INamedTypeSymbol constructedTarget, INamedTypeSymbol closedInterface, Compilation compilation, bool pointerReceivers = false, ForeignPromotions? foreignPromotions = null)
    {
        INamedTypeSymbol openTarget = constructedTarget.OriginalDefinition;

        if (SymbolEqualityComparer.Default.Equals(constructedTarget, openTarget) || openTarget.ContainingType is not { } packageClass)
            return null;

        var closedArguments = constructedTarget.TypeArguments;
        var openParameters = openTarget.TypeParameters;

        // An argument can equal SEVERAL of the target's arguments (`pair<long, long>`, whose Next returns V): which
        // parameter it stands for is not decided by the type, so each mapping is tried, first-equal first, and the one
        // the target's own methods validate is taken. Mapped to the first alone, `Source<long>` re-opened to the
        // `Source<K>` no method satisfies and stayed closed, while `pair<long, string>` re-opened to `Source<V>`: one
        // adapter class over both (CS0695), minted twice (CS0102).
        List<(ITypeSymbol Type, int[] Positions)> shared = [];

        for (int i = 0; i < closedArguments.Length; i++)
        {
            if (shared.Any(entry => SymbolEqualityComparer.Default.Equals(entry.Type, closedArguments[i])))
                continue;

            int[] positions = Enumerable.Range(i, closedArguments.Length - i)
                .Where(j => SymbolEqualityComparer.Default.Equals(closedArguments[j], closedArguments[i]))
                .ToArray();

            if (positions.Length > 1)
                shared.Add((closedArguments[i], positions));
        }

        int mappings = shared.Aggregate(1, (count, entry) => count * entry.Positions.Length);
        Dictionary<ITypeSymbol, int> chosen = new(SymbolEqualityComparer.Default);

        ITypeSymbol Reopen(ITypeSymbol type)
        {
            if (SymbolEqualityComparer.Default.Equals(type, constructedTarget))
                return openTarget;

            if (chosen.TryGetValue(type, out int position))
                return openParameters[position];

            for (int i = 0; i < closedArguments.Length; i++)
            {
                if (SymbolEqualityComparer.Default.Equals(type, closedArguments[i]))
                    return openParameters[i];
            }

            return type is INamedTypeSymbol { IsGenericType: true } named
                ? named.OriginalDefinition.Construct(named.TypeArguments.Select(Reopen).ToArray())
                : type;
        }

        for (int mapping = 0; mapping < mappings; mapping++)
        {
            chosen.Clear();

            for (int index = mapping, s = 0; s < shared.Count; s++)
            {
                chosen[shared[s].Type] = shared[s].Positions[index % shared[s].Positions.Length];
                index /= shared[s].Positions.Length;
            }

            INamedTypeSymbol candidate = closedInterface.OriginalDefinition.Construct(closedInterface.TypeArguments.Select(Reopen).ToArray());

            if (SymbolEqualityComparer.Default.Equals(candidate, closedInterface))
                continue;

            IMethodSymbol[] members = [.. candidate.GetAllBaseInterfaces(compilation)
                .Concat([candidate])
                .SelectMany(iface => iface.GetMembers().OfType<IMethodSymbol>())
                .Where(method => method.MethodKind == MethodKind.Ordinary && !method.IsStatic && !IsTwinMember(method))];

            // A recorded method opens the interface only beside one whose signature names a parameter. Where none does (`Hid[U]` with
            // `name() string`), nothing says that an argument is the target's own, and `Holds<nint>` may be a `Hid<nint>` and a
            // `Hid<@string>`: opened, the two are one interface over types that may unify (CS0695).
            ForeignPromotions? records = members.Any(ForeignPromotions.NamesTypeParameter) ? foreignPromotions : null;

            if (members.All(member => DeclaresGoMethod(packageClass, openTarget, member, pointerReceivers) || records?.Records(openTarget, member) == true))
                return candidate;
        }

        return null;
    }

    /// <summary>
    /// Reports whether the open target has a Go method satisfying <paramref name="member"/>: an extension method of
    /// its package class named alike, over the target by value, generic over the target's own parameters in order,
    /// whose remaining signature equals the member's once those parameters are the target's. With
    /// <paramref name="pointerReceivers"/> the POINTER method set is asked: a pointer-receiver method (over the target
    /// by <c>ref</c>, or over its pointer box) qualifies too. A method the target does not declare is looked for
    /// through its embedded fields, as Go's method set is (see <see cref="PromotesGoMethod"/>).
    /// </summary>
    /// <remarks>
    /// Signatures compare without tuple element names: a Go interface method with NAMED results
    /// (<c>Get() (value T, etag string, err error)</c>, k8s.io/kube-openapi's <c>Value[T]</c>) is declared with
    /// them while the method implementing it may not be, and C# converts between the two by identity.
    /// </remarks>
    private static bool DeclaresGoMethod(INamedTypeSymbol packageClass, INamedTypeSymbol openTarget, IMethodSymbol member, bool pointerReceivers = false) =>
        HasGoMethod(packageClass, openTarget, member, pointerReceivers, 0);

    // The embedded-field depth past which a member is not looked for. Go's promotion has no limit; a chain this deep
    // only arises from a cycle through pointer embeds (`type node struct { *node }`).
    private const int MaxPromotionDepth = 8;

    // Whether the method set of receiverType (the open target, or an embedded field's type constructed over its
    // parameters) holds a method satisfying member.
    private static bool HasGoMethod(INamedTypeSymbol packageClass, INamedTypeSymbol receiverType, IMethodSymbol member, bool pointerReceivers, int depth)
    {
        INamedTypeSymbol definition = receiverType.OriginalDefinition;

        // A func type declares a method named like a member of every delegate under its marked name (Common.IsDelegateMemberName).
        IEnumerable<IMethodSymbol> candidates = GoMethodHosts.PackageMethods(packageClass, definition, member.Name);

        if (IsDelegateMemberName(member.Name))
            candidates = candidates.Concat(GoMethodHosts.PackageMethods(packageClass, definition, $"{ShadowVarMarker}{member.Name}"));

        foreach (IMethodSymbol method in candidates)
        {
            if (!method.IsExtensionMethod || method.Parameters.Length != member.Parameters.Length + 1 ||
                method.TypeParameters.Length != definition.TypeParameters.Length ||
                method.Parameters[0].Type is not INamedTypeSymbol receiver)
            {
                continue;
            }

            bool overTarget = SymbolEqualityComparer.Default.Equals(receiver.OriginalDefinition, definition);
            bool byValue = method.Parameters[0].RefKind == RefKind.None && overTarget;
            bool byRef = pointerReceivers && method.Parameters[0].RefKind == RefKind.Ref && overTarget;
            bool byBox = pointerReceivers && method.Parameters[0].RefKind == RefKind.None && IsPointerBoxOf(receiver, definition);

            if (!byValue && !byRef && !byBox)
                continue;

            IMethodSymbol bound = method.TypeParameters.Length == 0 ? method : method.Construct(receiverType.TypeArguments.ToArray());
            ITypeSymbol boundReceiver = byBox && bound.Parameters[0].Type is INamedTypeSymbol { TypeArguments.Length: 1 } box ? box.TypeArguments[0] : bound.Parameters[0].Type;

            if (SymbolEqualityComparer.Default.Equals(boundReceiver, receiverType) && SameSignature(bound, member, 1))
                return true;
        }

        return depth < MaxPromotionDepth && PromotesGoMethod(receiverType, member, pointerReceivers, depth);
    }

    /// <summary>
    /// Reports whether one of <paramref name="receiverType"/>'s embedded fields (<c>/*embed*/ public Atomic&lt;T&gt;
    /// Atomic;</c>) promotes a method satisfying <paramref name="member"/>. The struct generator writes the promoted
    /// methods in this same compilation, where this generator cannot see them, so the embedded type's own method set is
    /// asked instead: an embedded struct's or func type's (its pointer method set when the field is a pointer, or when
    /// <paramref name="pointerReceivers"/> asks for the outer pointer's), and an embedded interface's members.
    /// k8s.io/kube-openapi's <c>LastSuccess[T]</c> takes <c>Store</c> from its embedded <c>Atomic[T]</c>.
    /// </summary>
    private static bool PromotesGoMethod(INamedTypeSymbol receiverType, IMethodSymbol member, bool pointerReceivers, int depth)
    {
        foreach (IFieldSymbol field in receiverType.GetMembers().OfType<IFieldSymbol>())
        {
            if (field.IsStatic || field.Type is not INamedTypeSymbol fieldType || !MemberMarkers.IsGoEmbedded(field))
                continue;

            bool embeddedPointers = pointerReceivers;

            if (fieldType is { Name: "ж", TypeArguments.Length: 1 } && fieldType.TypeArguments[0] is INamedTypeSymbol pointee)
            {
                fieldType = pointee;
                embeddedPointers = true;
            }

            if (fieldType.TypeKind == TypeKind.Interface)
            {
                IEnumerable<IMethodSymbol> methods = fieldType.GetMembers(member.Name)
                    .Concat(fieldType.AllInterfaces.SelectMany(baseInterface => baseInterface.GetMembers(member.Name)))
                    .OfType<IMethodSymbol>();

                if (methods.Any(method => !method.IsStatic && method.Parameters.Length == member.Parameters.Length && SameSignature(method, member, 0)))
                    return true;

                continue;
            }

            if (fieldType.TypeKind is TypeKind.Struct or TypeKind.Delegate && fieldType.OriginalDefinition.ContainingType is { } embeddedPackageClass &&
                HasGoMethod(embeddedPackageClass, fieldType, member, embeddedPointers, depth + 1))
            {
                return true;
            }
        }

        return false;
    }

    // Whether method's result and its parameters from index skip on equal member's, without tuple element names.
    internal static bool SameSignature(IMethodSymbol method, IMethodSymbol member, int skip)
    {
        if (!SymbolEqualityComparer.Default.Equals(WithoutTupleNames(method.ReturnType), WithoutTupleNames(member.ReturnType)))
            return false;

        for (int i = 0; i < member.Parameters.Length; i++)
        {
            if (!SymbolEqualityComparer.Default.Equals(WithoutTupleNames(method.Parameters[i + skip].Type), WithoutTupleNames(member.Parameters[i].Type)) ||
                method.Parameters[i + skip].RefKind != member.Parameters[i].RefKind)
            {
                return false;
            }
        }

        return true;
    }

    // The type with every tuple's element names removed, at any depth of its type arguments: `(T value, string etag)`
    // is `(T, string)`, which C# converts to by identity. A type nested in a generic type is answered as it is.
    internal static ITypeSymbol WithoutTupleNames(ITypeSymbol type)
    {
        if (type is not INamedTypeSymbol { IsGenericType: true } named || named.ContainingType is { IsGenericType: true })
            return type;

        ITypeSymbol[] arguments = named.TypeArguments.Select(WithoutTupleNames).ToArray();

        if (!named.IsTupleType && arguments.SequenceEqual(named.TypeArguments, SymbolEqualityComparer.Default))
            return type;

        return named.OriginalDefinition.Construct(arguments);
    }

    /// <summary>
    /// Gets the positions of a type definition's parameters that a definition record's generic interface is constructed
    /// over, one per interface argument: the record's <c>InterfaceArguments = new[] { 1 }</c> when it names them, else
    /// the definition's parameters in order. Null when they cannot be: a position out of range, a count that does not
    /// match the interface's, or an interface with more parameters than the definition and no positions named.
    /// </summary>
    private static int[]? InterfaceArgumentPositions((string name, string value)[] arguments, int interfaceArity, int definitionArity)
    {
        string? named = arguments.FirstOrDefault(argument => argument.name.Equals("InterfaceArguments")).value;

        if (named is null)
            return interfaceArity == definitionArity ? Enumerable.Range(0, definitionArity).ToArray() : null;

        int[] positions = System.Text.RegularExpressions.Regex.Matches(named, "[0-9]+")
            .Cast<System.Text.RegularExpressions.Match>()
            .Select(match => int.Parse(match.Value, System.Globalization.CultureInfo.InvariantCulture))
            .ToArray();

        return positions.Length == interfaceArity && positions.All(position => position < definitionArity) ? positions : null;
    }

    /// <summary>
    /// Gets the positions of a generic interface definition's parameters that a definition record's type is constructed
    /// over, one per type parameter: the record's <c>TargetArguments = new[] { 1 }</c>. Null when the record names none,
    /// or they cannot be: a count that does not match the type's, a position out of range, or a position named twice.
    /// </summary>
    private static int[]? TargetArgumentPositions((string name, string value)[] arguments, int interfaceArity, int definitionArity)
    {
        string? named = arguments.FirstOrDefault(argument => argument.name.Equals("TargetArguments")).value;

        if (named is null)
            return null;

        int[] positions = System.Text.RegularExpressions.Regex.Matches(named, "[0-9]+")
            .Cast<System.Text.RegularExpressions.Match>()
            .Select(match => int.Parse(match.Value, System.Globalization.CultureInfo.InvariantCulture))
            .ToArray();

        return positions.Length == definitionArity && positions.All(position => position < interfaceArity) &&
            positions.Distinct().Count() == positions.Length ? positions : null;
    }

    // The golib pointer box over the open target, ж<target<T…>>, matched by the box's own (glyph) name.
    private static bool IsPointerBoxOf(INamedTypeSymbol receiver, INamedTypeSymbol openTarget) =>
        receiver is { Name: "\u0436", TypeArguments.Length: 1 } && receiver.TypeArguments[0] is INamedTypeSymbol pointee &&
        SymbolEqualityComparer.Default.Equals(pointee.OriginalDefinition, openTarget);
}
