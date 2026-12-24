// ImplicitConvGenerator.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

//#define DEBUG_GENERATOR

using System;
using System.Collections.Generic;
using System.Linq;
using go2cs.Templates.ImplicitConv;
using go2cs.Templates.StructType;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Symbols;

#if DEBUG_GENERATOR
using System.Diagnostics;
#endif

namespace go2cs;

[Generator]
public class ImplicitConvGenerator : ISourceGenerator
{
    private const string Namespace = "go";
    private const string AttributeName = "GoImplicitConv";
    private const string FullAttributeName = $"{Namespace}.{AttributeName}Attribute<TSource, TTarget>";

    // Fully-qualified, keyword-escaped, special-types display format used to reference a FOREIGN named
    // type unambiguously from a generated file (e.g. `global::go.@internal.abi_package.NameOff`) and to
    // render an underlying basic as its C# keyword (`int`, `ulong`).
    // The glyph the converter joins a package name and a type name with where Go writes `lib.Pitch` and C#
    // needs one identifier (TypeAliasDot in the converter's symbols.go).
    private const string TypeAliasDot = "ꓸ";

    private static readonly SymbolDisplayFormat s_qualifiedFormat = new(
        globalNamespaceStyle: SymbolDisplayGlobalNamespaceStyle.Included,
        typeQualificationStyle: SymbolDisplayTypeQualificationStyle.NameAndContainingTypesAndNamespaces,
        genericsOptions: SymbolDisplayGenericsOptions.IncludeTypeParameters,
        miscellaneousOptions: SymbolDisplayMiscellaneousOptions.UseSpecialTypes | SymbolDisplayMiscellaneousOptions.EscapeKeywordIdentifiers);

    public void Initialize(GeneratorInitializationContext context)
    {
#if DEBUG_GENERATOR
        if (!Debugger.IsAttached)
            Debugger.Launch();
#endif

        // Register to find "GoImplicitConv" on assembly attribute declarations
        context.RegisterForSyntaxNotifications(() => new AssemblyAttributeFinder(FullAttributeName));
    }

    public void Execute(GeneratorExecutionContext context)
    {
        if (context.SyntaxContextReceiver is not AssemblyAttributeFinder { HasAttributes: true } attributeFinder)
            return;

        HashSet<string> emittedHintNames = new(StringComparer.OrdinalIgnoreCase);
        HashSet<string> emittedConversions = new(StringComparer.Ordinal);

        foreach ((AttributeSyntax attributeSyntax, GeneratorSyntaxContext syntaxContext, CompilationUnitSyntax compilationUnit, FileScopedNamespaceDeclarationSyntax? namespaceSyntax) in attributeFinder.TargetAttributes)
        {
            SyntaxTree syntaxTree = attributeSyntax.SyntaxTree;
            SemanticModel semanticModel = context.Compilation.GetSemanticModel(syntaxTree);

            string packageNamespace = GetNamespace(namespaceSyntax) ?? Namespace;
            // A record this generator cannot use costs its own conversion only, never the whole
            // generator's output (a throw contributed nothing). A WARNING: a missing conversion
            // operator cannot pass silently, it fails to compile at the conversion it was for.
            string? packageClassName = GetFirstClassName(compilationUnit);

            if (packageClassName is null)
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.MalformedRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(), "its file declares no package class to hold the conversion"));
                continue;
            }

            string packageName = packageClassName.EndsWith(PackageSuffix) ? packageClassName[..^PackageSuffix.Length] : packageClassName;

            string[] usingStatements = GetFullyQualifiedUsingStatements(syntaxTree, semanticModel);

            // Extract generic type arguments from "GoImplicitConv"
            (ITypeSymbol? sourceType, ITypeSymbol? targetType) = attributeSyntax.Get2GenericTypeArguments(syntaxContext);

            if (sourceType is null || targetType is null)
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.MalformedRecord, attributeSyntax.GetLocation(), attributeSyntax.ToString(), "it must name two resolvable type arguments"));
                continue;
            }

            // Get the attribute's argument values, if defined
            (string name, string value)[] arguments = attributeSyntax.GetArgumentValues();
            bool inverted = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Inverted")).value?.Trim() ?? "false");

            // An operator that would return a box from a value is a converter fault, never a conversion to
            // generate: Go has no implicit value-to-pointer conversion, and the operator would box a COPY (or a
            // fresh value built from the source's fields), so the site would compile and a write through the
            // box would be lost. Read by direction, after Inverted swaps the operator's sides.
            (ITypeSymbol resultType, ITypeSymbol parameterType) = inverted ? (sourceType, targetType) : (targetType, sourceType);

            if (IsBox(resultType) && !IsBox(parameterType))
            {
                context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.ValueToBoxConversion, attributeSyntax.GetLocation(), attributeSyntax.ToString(), parameterType.GetFullTypeName(), resultType.GetFullTypeName()));
                continue;
            }

            if (sourceType.TypeKind != TypeKind.Struct)
                // Source is not a struct (e.g. a defined type over a non-struct underlying). This one
                // conversion can't be generated; skip it rather than aborting ALL of this generator's
                // output for the whole compilation.
                continue;

            // Keyword-escape the type names: a Go defined type named after a C# keyword (`type short
            // int16` in github.com/mattn/go-colorable) is declared `partial struct @short`, so the
            // operator's host, return, and `new` must use `@short` too — the raw symbol name `short`
            // yields `partial struct short`, which parses the operator into the enclosing static class
            // (CS0715/CS0057). The host is a DECLARATION, so a CONTEXTUAL keyword C# refuses as a type
            // name takes the escape too (`type scoped int16` hosts `partial struct @scoped`, not the
            // CS9062 `partial struct scoped`). EscapeCsRefusedTypeName is a no-op for every other name.
            string sourceTypeName = EscapeCsRefusedTypeName(sourceType.GetFullTypeName());
            string targetTypeName = EscapeCsRefusedTypeName(targetType.GetFullTypeName());

            bool indirect = bool.Parse(arguments.FirstOrDefault(arg => arg.name.Equals("Indirect")).value?.Trim() ?? "false");
            string? valueType = arguments.FirstOrDefault(arg => arg.name.Equals("ValueType")).value?.Trim();

            List<(string typeName, string memberName)> structMembers;
            bool foreignStructTarget = false, structCast = false;
            string? genericHost = null;
            List<string> constructionChain = [];

            if (string.IsNullOrWhiteSpace(valueType))
            {
                // A GENERIC struct operand, from a defined type over an instantiation (`type Q pair[int]`,
                // `type C[V any] P[V]`): a closed `pair<bool>` cannot host an operator (`partial struct
                // pair<bool>` is CS0264), so the pair takes the form GenericPairForm finds or is skipped.
                if (IsGenericStruct(sourceType) || IsGenericStruct(targetType))
                {
                    if (GenericPairForm(syntaxContext, (INamedTypeSymbol)sourceType, (INamedTypeSymbol)targetType, context.Compilation.Assembly) is not { } form)
                        continue;

                    (sourceTypeName, targetTypeName, genericHost) = form;
                }

                // A DEFINED type over a struct declares no fields of its own: its members are the struct's at
                // the end of its definitions, read with the type arguments each definition passes on, and it
                // is constructed through each definition (`new t3(new t4(src.A, src.B))`). Built bare, as
                // `new t3()`, the conversion dropped every field value.
                //
                // A FOREIGN type is not looked up: its bare name may be a type of this package as well, whose members
                // and definitions are not its own. bubbletea's `uv.Key(k)`, beside a `Key` of its own, was read as a
                // conversion to that Key (CS0555, CS0557).
                (StructDeclarationSyntax? structDeclaration, string[] memberTypeParameters, string[] memberTypeArguments) =
                    IsForeign(targetType, context.Compilation) ? (null, [], []) : ResolveStructChain(syntaxContext, targetTypeName, null);
                (ITypeSymbol constructedStruct, string constructedTypeName) = inverted ? (sourceType, sourceTypeName) : (targetType, targetTypeName);

                if (!PointerExpr.IsMatch(constructedTypeName) && !IsForeign(constructedStruct, context.Compilation))
                    ResolveStructChain(syntaxContext, constructedTypeName, constructionChain);

                // A struct target declared in a REFERENCED assembly has no declaration in syntax. Go
                // converts between struct types only when their fields are identical in name, type and
                // order, so a LOCAL source's declaration enumerates the same members, in the order the
                // target's constructor takes them: `structs.AssignB(struct{ A int }{3})`, whose lifted
                // source is local (go-cmp's teststructs, CS0030 when this record was skipped).
                if (structDeclaration is null && !inverted && targetType.TypeKind == TypeKind.Struct &&
                    !SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, context.Compilation.Assembly) &&
                    SymbolEqualityComparer.Default.Equals(sourceType.ContainingAssembly, context.Compilation.Assembly))
                {
                    (structDeclaration, memberTypeParameters, memberTypeArguments) = ResolveStructChain(syntaxContext, sourceTypeName, null);
                    foreignStructTarget = structDeclaration is not null;
                }

                // BOTH struct types declared in REFERENCED assemblies, `lib.Pitch(o)` where o is an `other.Pitch`
                // (sqlite-cs wall C): a conversion operator can be declared only in one of its two operand
                // types, and neither can be reopened here, so no operator exists for the pair. The converter
                // writes the conversion as a call, `libꓸPitch(o)`, and this is the function it calls: a static
                // function of the converting package's class, named as Go names the target type and overloaded
                // by the source type, so the operand is evaluated once, as an argument. A pair this assembly
                // cannot copy field by field is read through golib's structcast.
                if (structDeclaration is null && !inverted && !indirect && genericHost is null &&
                    sourceType is INamedTypeSymbol foreignSource && targetType is INamedTypeSymbol { TypeKind: TypeKind.Struct } foreignTarget &&
                    !SymbolEqualityComparer.Default.Equals(sourceType.ContainingAssembly, context.Compilation.Assembly) &&
                    !SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, context.Compilation.Assembly))
                {
                    if (ForeignPairFunction(foreignSource, foreignTarget, context.Compilation) is not { } function)
                        continue;

                    string qualifiedSource = sourceType.ToDisplayString(s_qualifiedFormat);
                    string qualifiedTarget = targetType.ToDisplayString(s_qualifiedFormat);

                    if (!emittedConversions.Add($"{qualifiedSource}->{qualifiedTarget}|function"))
                        continue;

                    string functionSource = new ImplicitConvTemplate
                    {
                        PackageNamespace = packageNamespace,
                        PackageName = packageName,
                        SourceTypeName = sourceTypeName,
                        TargetTypeName = targetTypeName,
                        Inverted = false,
                        Indirect = false,
                        ValueType = null,
                        StructMembers = function.members ?? [],
                        UsingStatements = usingStatements,
                        LHTypeNameOverride = qualifiedTarget,
                        RHTypeNameOverride = qualifiedSource,
                        StructCast = function.members is null,
                        FunctionName = function.name
                    }
                    .Generate();

                    context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{function.name}-{sourceTypeName}.g.cs")), functionSource);
                    continue;
                }

                // A local type written over another package's (`type own dom.PostUser`), directly or through more local
                // ones, has fields this assembly has no declaration of, so the operator reads the operand's storage
                // instead: `own(u)` with u a `dom.User`. The type it is written over directly converts by the operators
                // of the wrapper itself.
                if (structDeclaration is null && !inverted && !indirect && (genericHost is null || IsGenericStruct(sourceType) != IsGenericStruct(targetType)))
                {
                    structCast = targetType.TypeKind == TypeKind.Struct && !IsBox(sourceType) && !IsBox(targetType) &&
                        (EndsOutside(syntaxContext, sourceType, targetType) || EndsOutside(syntaxContext, targetType, sourceType));

                    foreignStructTarget = structCast && !SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, context.Compilation.Assembly);
                }

                if (structDeclaration is null && !structCast)
                    // The target type has no local struct declaration to enumerate members from — e.g. a
                    // golib generic box such as `ж<Type>` produced by an embedded cross-package pointer.
                    // Skip just this one conversion rather than throwing, which would suppress ALL of this
                    // generator's output for the whole compilation.
                    continue;

                structMembers = structDeclaration is null ? [] : structDeclaration
                    .GetStructMembers(context.Compilation, true)
                    .Select(member => (TypeArgumentSubstitution.Substitute(member.typeName, memberTypeParameters, memberTypeArguments), member.memberName))
                    .ToList();

                // An open pair has no closed definitions to read.
                if (foreignStructTarget && !IsGenericStruct(sourceType))
                    constructionChain = ForeignConstructionChain((INamedTypeSymbol)targetType, structMembers, context.Compilation);

                // A foreign target written over another type (`type PostUser Body`) has no constructor that takes the
                // fields, and one of its definitions may be out of this assembly's reach.
                if (foreignStructTarget && constructionChain.Count == 0 && structMembers.Count > 0 && targetType is INamedTypeSymbol builtTarget &&
                    !builtTarget.InstanceConstructors.Any(candidate => candidate.Parameters.Select(parameter => parameter.Name).SequenceEqual(structMembers.Select(member => member.memberName.TrimStart('@')))))
                    structCast = true;
            }
            else
            {
                valueType = valueType![1..^1];
                structMembers = [];
                targetTypeName = EscapeCsRefusedTypeName(targetType.GetFullTypeName(true));
            }

            // Cross-package numeric conversion whose operator constructs a FOREIGN named-numeric type
            // (declared in another assembly). Two ways this arises and both are broken by default:
            //   • foreign SOURCE via a local alias (`GoImplicitConv<nameOff, Δhex>(Inverted = true)`,
            //     where runtime's `nameOff` aliases `internal/abi.NameOff`): the operator is hosted in
            //     `partial struct {sourceTypeName}` — a phantom LOCAL type, since a foreign type can't
            //     be extended here (CS1729) — and constructs the foreign source.
            //   • foreign TARGET via a qualified reference (`GoImplicitConv<Hx, pkg.Off>`): the host is
            //     local, but the body still `new pkg.Off(...)`s a foreign type.
            // In both, casting `src.Value` straight to the foreign named type has no cross-assembly route
            // (`ulong`→`NameOff` ⇒ CS0030). The constructed type is whichever side the operator builds
            // via `new` (the LH type: source when inverted, else target). When it is foreign, construct
            // it through its UNDERLYING basic — `new global::…NameOff((int)src.Value)` — mirroring the
            // converter's through-underlying inline cast; and if the default host (the source type) is
            // itself foreign, relocate the operator into the LOCAL type so it can be declared at all.
            string? hostTypeNameOverride = genericHost, lhTypeNameOverride = null, rhTypeNameOverride = null, convExprOverride = null;

            // A foreign struct target is returned and constructed by its QUALIFIED name: its simple
            // name resolves only inside its own package class, not in this one (CS0246).
            if (foreignStructTarget && genericHost is null)
                lhTypeNameOverride = targetType.ToDisplayString(s_qualifiedFormat);

            // A foreign struct SOURCE converted to a LOCAL struct, `hertz(p)` where p is a `lib.Pitch`: an
            // operator is declared in one of its two operand types and a type of a referenced assembly cannot be
            // reopened here, so the local target hosts it and takes the source by its QUALIFIED name. Hosted in
            // the source's simple name it was declared in a second, empty local type (CS1061 at the member
            // reads, CS0030 at the cast); hosted in the target by the mixed-accessibility arm below, it named
            // the source bare (CS0246). The members are the local target's, read above. A foreign source LESS
            // accessible than the local target has no operator at all (see ForeignSideIsLessAccessible).
            if (!inverted && genericHost is null && string.IsNullOrWhiteSpace(valueType) &&
                !SymbolEqualityComparer.Default.Equals(sourceType.ContainingAssembly, context.Compilation.Assembly) &&
                SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, context.Compilation.Assembly))
            {
                if (ForeignSideIsLessAccessible(sourceType, targetType, context.Compilation.Assembly))
                    continue;

                hostTypeNameOverride = targetTypeName;
                rhTypeNameOverride = sourceType.ToDisplayString(s_qualifiedFormat);
            }

            if (!string.IsNullOrWhiteSpace(valueType))
            {
                ITypeSymbol constructedType = inverted ? sourceType : targetType; // the type built via `new`
                bool constructedIsForeign = !SymbolEqualityComparer.Default.Equals(constructedType.ContainingAssembly, context.Compilation.Assembly);

                if (constructedIsForeign)
                {
                    string? constructedUnderlying = GetUnderlyingBasicName(constructedType);

                    if (constructedUnderlying is not null)
                    {
                        string qualifiedConstructed = constructedType.ToDisplayString(s_qualifiedFormat);

                        lhTypeNameOverride = qualifiedConstructed;
                        convExprOverride = $"new {qualifiedConstructed}(({constructedUnderlying})src.{WrapperValueMember((inverted ? targetType : sourceType).Name)})";

                        // The default host is the SOURCE type's partial struct. If that is itself
                        // foreign it can't be extended here (CS1729 phantom); relocate into the LOCAL
                        // target type and reference the param (RH) type fully-qualified.
                        bool sourceIsForeign = !SymbolEqualityComparer.Default.Equals(sourceType.ContainingAssembly, context.Compilation.Assembly);
                        bool targetIsLocal = SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, context.Compilation.Assembly);

                        if (sourceIsForeign && targetIsLocal)
                        {
                            hostTypeNameOverride = EscapeCsRefusedTypeName(targetType.Name);
                            rhTypeNameOverride = targetType.ToDisplayString(s_qualifiedFormat);
                        }
                    }
                }
            }

            // A MIXED-accessibility local pair (public ΔKind ↔ internal flag — reflect's
            // GoImplicitConv<ΔKind, flag>(Inverted)): C# operators are necessarily public, so
            // hosting in the MORE accessible type makes the less-accessible parameter fail
            // CS0057. Relocate into the LESS accessible side — a public operator inside an
            // internal struct is legal, and both operand types are visible there.
            // Accessibility comes from EffectiveScopeIsPublic: a modifier the converter WROTE wins,
            // and the GO export rule (GetScope on the Δ-stripped name) is the fallback for a bare
            // [GoType] partial, whose public/internal modifier lives on the TypeGenerator's OWN
            // output — invisible to a single-pass sibling generator, which reads Private for it.
            // The written half is what a lifted function-local type needs: `TestExported_BigP`
            // reads public off its enclosing Test while the declaration is `internal`, so the name
            // alone put the operator on the wrong side of the pair.
            if (hostTypeNameOverride is null &&
                EffectiveScopeIsPublic(sourceType, GetSimpleName(sourceType.Name, dropCollisionPrefix: true)) &&
                !EffectiveScopeIsPublic(targetType, GetSimpleName(targetType.Name, dropCollisionPrefix: true)) &&
                SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, context.Compilation.Assembly))
            {
                hostTypeNameOverride = EscapeCsRefusedTypeName(targetType.Name);
            }

            // A mixed-accessibility pair whose LESS accessible side lives in ANOTHER assembly has no
            // legal form at all, so skip it rather than emit an operator that cannot compile. The
            // relocation above is the only remedy for a mixed pair — a C# user-defined conversion
            // operator is necessarily public AND must be declared in one of its two operand types —
            // and a FOREIGN type cannot host anything. Hosting in the local, more accessible side then
            // exposes a type less accessible than the operator: CS0056 when the foreign side is the
            // return type, CS0057 when it is the parameter, so neither direction is expressible.
            // Reachable only under the -tests white-box model, where a package's own `_test.go`
            // declares an EXPORTED defined type over an UNEXPORTED production one — time's
            // export_test.go `type RuleKind int` beside zoneinfo.go's `type ruleKind int`, which
            // become public RuleKind in the test assembly and internal ruleKind in the referenced
            // production assembly. Nothing is lost by skipping: the converter renders such a
            // conversion site as an explicit through-underlying cast (`(RuleKind)(nint)r.kind`),
            // which needs no operator at all.
            if (hostTypeNameOverride is null && ForeignSideIsLessAccessible(sourceType, targetType, context.Compilation.Assembly))
                continue;

            // The operator's body casts `src.Value` to the constructed type; a uintptr-BACKED
            // src wrapper's Value is the golib uintptr STRUCT, and struct→ΔKind chains two user
            // conversions (CS0030 — reflect's flag→ΔKind). Hop through nuint. The backing kind
            // comes from the src side's [GoType("num:uintptr")] tag — the generated Value
            // property is invisible to a single-pass sibling generator.
            //
            // `valueType` is the CONSTRUCTED type's backing primitive, so it is the cast target, not
            // the type to construct — the type to construct is the LH type, exactly as in the
            // template's default body and in the local-pair arm below. (It named the constructed
            // type itself until the converter was corrected to record the primitive; reading it as a
            // type name here would have emitted `new nuint((nuint)(nuint)src.Value)` for reflect's
            // `ΔKind`←`flag`.)
            if (convExprOverride is null && !string.IsNullOrWhiteSpace(valueType))
            {
                ITypeSymbol srcSide = inverted ? targetType : sourceType;
                StructDeclarationSyntax? srcDecl = IsForeign(srcSide, context.Compilation) ? null : GetStructDeclaration(syntaxContext, srcSide.Name);

                string? goTypeTag = srcDecl?.GetGoTypeDefinitionText();

                if (goTypeTag == "num:uintptr")
                {
                    // Rooted as the template roots its operand names: the ValueType arm names the target by its
                    // plain display string, which binds under go.go in a module whose path starts `go.`.
                    string lhName = GlobalQualify(inverted ? sourceTypeName : targetTypeName);
                    convExprOverride = $"new {lhName}(({valueType})(nuint)src.{WrapperValueMember(srcSide.Name)})";
                }
            }

            // A LOCAL numeric pair whose SOURCE underlying does not implicitly convert to the
            // CONSTRUCTED type's underlying — internal/trace's Inverted `timestamp`(uint64) →
            // `Time`(int64): the default `(TargetWrapper)src.Value` cast routes `ulong`→(the
            // wrapper's `long`)→wrapper, but `ulong`→`long` is not an implicit C# conversion, so it
            // is CS0030. Construct through the constructed type's underlying basic with an explicit
            // cast instead: `new ΔTime((long)src.Value)`. Each side's underlying comes from its
            // [GoType("num:X")] tag (the generated Value property is invisible to a single-pass
            // sibling generator, so the implicit-conversion test runs over the corresponding
            // SpecialTypes). Because the default cast compiles IFF that same source→constructed basic
            // conversion is implicit, this fires ONLY on cases that do not currently compile — every
            // already-compiling conversion stays byte-identical. (uintptr-backed pairs are handled by
            // the block above and keep their nuint hop; `int`/`uint` native-width wrappers are left
            // out where the classification is version-sensitive.)
            if (convExprOverride is null && !string.IsNullOrWhiteSpace(valueType))
            {
                ITypeSymbol constructedType = inverted ? sourceType : targetType;
                ITypeSymbol srcSideType = inverted ? targetType : sourceType;

                string? constructedBasic = GetNumBasic(syntaxContext, constructedType);
                string? srcBasic = GetNumBasic(syntaxContext, srcSideType);

                if (constructedBasic is not null && srcBasic is not null)
                {
                    string? constructedKeyword = NumBasicToKeyword(constructedBasic);

                    if (constructedKeyword is not null && NumBasicToKeyword(srcBasic) is not null &&
                        !IsImplicitNumericConversion(srcBasic, constructedBasic))
                    {
                        string lhName = GlobalQualify(inverted ? sourceTypeName : targetTypeName);
                        convExprOverride = $"new {lhName}(({constructedKeyword})src.{WrapperValueMember(srcSideType.Name)})";
                    }
                }
            }

            // The emitted user-defined conversion operator's signature is (sourceTypeName,
            // targetTypeName, inverted) — `direct` vs `indirect` only changes the body. The same
            // pair can be recorded as BOTH a direct and an indirect conversion (e.g. `g` ↔ `ж<g>`),
            // which would emit two identical operators (CS0557). Skip an exact-signature duplicate.
            //
            // A FOREIGN side is told apart by its qualified name, the spelling the operator declares it by: two
            // packages may each declare a `Pitch`, and by simple name the second one's record read as a repeat of
            // the first, so its cast had no operator (CS0030).
            string sourceKey = (inverted ? lhTypeNameOverride : rhTypeNameOverride) ?? sourceTypeName;
            string targetKey = (inverted ? rhTypeNameOverride : lhTypeNameOverride) ?? targetTypeName;

            if (!emittedConversions.Add($"{sourceKey}->{targetKey}|{inverted}"))
                continue;

            // A C type of a cgo package lives in the package's C pseudo-package class, a second class beside the
            // package's own. So an operator hosted in a C type is declared in THAT class: declared in the package
            // class, as every Go type's is, the host was a second, empty type of the same name, and the operator's
            // body did not compile against it (CS1061; cgo Phase 2's exit gate). And a C type named from any other
            // class is named through its class, since its bare name resolves only inside its own.
            if (genericHost is null)
            {
                // The host name is escaped where a contextual keyword names the type (`@required`), so it is compared escaped too.
                bool hostIsTarget = hostTypeNameOverride is not null &&
                    (hostTypeNameOverride == targetType.Name || hostTypeNameOverride == EscapeCsRefusedTypeName(targetType.Name) || hostTypeNameOverride == targetTypeName);
                ITypeSymbol hostType = hostIsTarget ? targetType : sourceType;
                INamedTypeSymbol? hostHolder = hostType.ContainingType;

                if (IsCgoPseudoPackageClass(hostHolder))
                {
                    packageName = hostHolder!.Name[..^PackageSuffix.Length];
                    hostTypeNameOverride = EscapeCsRefusedTypeName(hostType.GetFullTypeName());
                }

                // A name an earlier arm already qualified (a foreign target's display string) is left as it is.
                string CgoName(ITypeSymbol type, string name) =>
                    IsCgoPseudoPackageClass(type.ContainingType) && !SymbolEqualityComparer.Default.Equals(type.ContainingType, hostHolder) && !name.Contains('.')
                        ? $"{type.ContainingType!.Name}.{name}"
                        : name;

                (ITypeSymbol lhType, string lhName) = inverted ? (sourceType, sourceTypeName) : (targetType, targetTypeName);
                (ITypeSymbol rhType, string rhName) = inverted ? (targetType, targetTypeName) : (sourceType, sourceTypeName);
                string lhQualified = CgoName(lhType, lhName), rhQualified = CgoName(rhType, rhName);

                if (lhQualified != lhName && lhTypeNameOverride is null)
                {
                    lhTypeNameOverride = lhQualified;
                    convExprOverride = convExprOverride?.Replace($"new {lhName}(", $"new {lhQualified}(");
                }

                if (rhQualified != rhName && rhTypeNameOverride is null)
                    rhTypeNameOverride = rhQualified;
            }

            string generatedSource = new ImplicitConvTemplate
            {
                PackageNamespace = packageNamespace,
                PackageName = packageName,
                SourceTypeName = sourceTypeName,
                TargetTypeName = targetTypeName,
                Inverted = inverted,
                Indirect = indirect,
                ValueType = valueType,
                StructMembers = structMembers,
                UsingStatements = usingStatements,
                HostTypeNameOverride = hostTypeNameOverride,
                LHTypeNameOverride = lhTypeNameOverride,
                RHTypeNameOverride = rhTypeNameOverride,
                ConvExprOverride = convExprOverride,
                StructCast = structCast,
                ConstructionChain = constructionChain
            }
            .Generate();

            // Add the source code to the compilation
            context.AddGeneratedSource(GetUniqueHintName(emittedHintNames, GetValidFileName($"{packageNamespace}.{packageClassName}.{sourceTypeName}-{targetTypeName}{(inverted ? "-inv" : "")}.g.cs")), generatedSource);
        }
    }

    // A closed instantiation of a generic struct, `pair<bool>` (never golib's box).
    private static bool IsGenericStruct(ITypeSymbol type) =>
        type is INamedTypeSymbol { IsGenericType: true, TypeKind: TypeKind.Struct } && !IsBox(type);

    // The spelling of a closed generic struct in a generated file of the package class: its simple name when it
    // is declared here (the package class's own nested type), else qualified; the type arguments always qualified.
    private static string GenericStructName(INamedTypeSymbol type, IAssemblySymbol thisAssembly) =>
        SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, thisAssembly) ?
            $"{EscapeCsRefusedTypeName(type.Name)}<{string.Join(", ", type.TypeArguments.Select(argument => argument.ToDisplayString(s_qualifiedFormat)))}>" :
            type.ToDisplayString(s_qualifiedFormat);

    // The OPEN spelling of a generic struct declared here: its name over its own type parameters, `C<V>`.
    private static string OpenStructName(INamedTypeSymbol type) =>
        $"{EscapeCsRefusedTypeName(type.Name)}<{string.Join(", ", type.OriginalDefinition.TypeParameters.Select(parameter => parameter.Name))}>";

    // The form of a conversion with a GENERIC struct operand: the source and target spellings and the type that
    // hosts the operator, or null when C# has no operator for the pair (the conversion site then fails to
    // compile, loudly, as it did before generic operands were read).
    //
    // With ONE generic side the other hosts it, closed: `partial struct E { operator pair<bool>(E src) }`. An
    // operator is public, so that host must be no more accessible than the generic side it names (CS0057).
    //
    // With BOTH sides generic, a closed pair has no host at all, but one side is a defined type written over
    // the other's instantiation (`type C[V any] P[V]`, P over pair), so the operator is declared once, OPEN, in
    // that wrapper: `partial struct C<V> { operator pair<V>(C<V> src) }`, which covers every instantiation. The
    // open target is read off the wrapper's definitions with its own parameters passed down, and is bound in the
    // wrapper's declaration to confirm that, closed with the record's arguments, it is the record's other side.
    private static (string source, string target, string host)? GenericPairForm(GeneratorSyntaxContext context, INamedTypeSymbol source, INamedTypeSymbol target, IAssemblySymbol thisAssembly)
    {
        bool sourceGeneric = IsGenericStruct(source), targetGeneric = IsGenericStruct(target);

        bool IsLocal(ITypeSymbol type) => SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, thisAssembly);
        bool IsPublic(ITypeSymbol type) => EffectiveScopeIsPublic(type, GetSimpleName(type.Name, dropCollisionPrefix: true));

        if (sourceGeneric != targetGeneric)
        {
            (INamedTypeSymbol host, INamedTypeSymbol generic) = sourceGeneric ? (target, source) : (source, target);

            if (!IsLocal(host) || IsPublic(host) && !IsPublic(generic))
                return null;

            string hostName = EscapeCsRefusedTypeName(host.GetFullTypeName());
            string genericName = GenericStructName(generic, thisAssembly);

            return sourceGeneric ? (genericName, hostName, hostName) : (hostName, genericName, hostName);
        }

        foreach ((INamedTypeSymbol wrapper, INamedTypeSymbol other) in new[] { (source, target), (target, source) })
        {
            if (!IsLocal(wrapper))
                continue;

            string wrapperOpen = OpenStructName(wrapper);
            List<string> definitions = [];
            ResolveStructChain(context, wrapperOpen, definitions);

            string? otherOpen = definitions.FirstOrDefault(definition => TypeArgumentSubstitution.SimpleName(definition) == other.Name);

            if (otherOpen is null)
                continue;

            string otherClosed = TypeArgumentSubstitution.Substitute(otherOpen,
                wrapper.OriginalDefinition.TypeParameters.Select(parameter => parameter.Name).ToArray(),
                wrapper.TypeArguments.Select(argument => argument.ToDisplayString(s_qualifiedFormat)).ToArray());

            // Bound where the wrapper is declared, inside its package class, where its definition's spellings resolve.
            if (GetStructDeclaration(context, wrapper.Name) is not { } declaration)
                continue;

            ITypeSymbol? bound = context.SemanticModel.Compilation.GetSemanticModel(declaration.SyntaxTree)
                .GetSpeculativeTypeInfo(declaration.SpanStart, SyntaxFactory.ParseTypeName(otherClosed), SpeculativeBindingOption.BindAsTypeOrNamespace).Type;

            if (!SymbolEqualityComparer.Default.Equals(bound, other))
                continue;

            return SymbolEqualityComparer.Default.Equals(wrapper, source) ? (wrapperOpen, otherOpen, wrapperOpen) : (otherOpen, wrapperOpen, wrapperOpen);
        }

        return null;
    }

    // Follows a struct type's DEFINITIONS, each read with the type arguments the previous one passes on, to the
    // struct that declares the fields: for `type E C[bool]`, `type C[V any] P[V]`, `type P[T any] pair[T]` it
    // adds `C<bool>`, `P<bool>`, `pair<bool>` to chain (outermost first) and returns pair's declaration with its
    // parameters and the arguments it is read with. A struct declared with its own fields adds nothing. A
    // definition outside this compilation ends the walk with no declaration.
    private static (StructDeclarationSyntax? declaration, string[] parameters, string[] arguments) ResolveStructChain(GeneratorSyntaxContext context, string typeName, List<string>? chain)
    {
        // A spelling with no type arguments, or golib's box, is looked up as it always was; an instantiation by
        // its generic declaration's name, and a qualified one not at all.
        StructDeclarationSyntax? Lookup(string spelling) =>
            !spelling.Contains('<') || PointerExpr.IsMatch(spelling) ? GetStructDeclaration(context, spelling) :
            TypeArgumentSubstitution.SimpleName(spelling) is { } name ? GetStructDeclaration(context, name) : null;

        string current = typeName;
        StructDeclarationSyntax? declaration = Lookup(current);
        HashSet<string> seen = [current];

        while (declaration is not null && StructTypeTemplate.InheritedStructDefinition(declaration) is { } definition)
        {
            string next = TypeArgumentSubstitution.Substitute(definition, TypeArgumentSubstitution.TypeParameters(declaration), TypeArgumentSubstitution.TypeArguments(current));

            if (!seen.Add(next))
                return (null, [], []);

            chain?.Add(next);
            current = next;
            declaration = Lookup(current);
        }

        return declaration is null ? (null, [], []) : (declaration, TypeArgumentSubstitution.TypeParameters(declaration), TypeArgumentSubstitution.TypeArguments(current));
    }

    // The definitions a struct of a REFERENCED assembly is built through, as ResolveStructChain adds them for one declared
    // here: `type Wheel Mouse` takes a Mouse, not Mouse's fields. They are read off the constructors: a struct with its
    // own fields has one that takes them all, and a defined type one that takes its definition, `value`. Empty for a
    // struct with its own fields, and where this assembly can call neither.
    private static List<string> ForeignConstructionChain(INamedTypeSymbol type, List<(string typeName, string memberName)> members, Compilation compilation)
    {
        string[] names = members.Select(member => member.memberName.TrimStart('@')).ToArray();
        List<string> chain = [];

        while (names.Length != 0 && !type.InstanceConstructors.Any(constructor => constructor.Parameters.Select(parameter => parameter.Name).SequenceEqual(names)))
        {
            ITypeSymbol? definition = type.InstanceConstructors.FirstOrDefault(constructor =>
                constructor.Parameters is [{ Name: "value", Type.TypeKind: TypeKind.Struct }] &&
                compilation.IsSymbolAccessibleWithin(constructor, compilation.Assembly))?.Parameters[0].Type;

            if (definition is not INamedTypeSymbol next)
                return [];

            chain.Add(next.ToDisplayString(s_qualifiedFormat));
            type = next;
        }

        return chain;
    }

    // Whether a type declared here is written over a struct of another assembly, not over `other` directly.
    private static bool EndsOutside(GeneratorSyntaxContext context, ITypeSymbol type, ITypeSymbol other)
    {
        if (!SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, context.SemanticModel.Compilation.Assembly))
            return false;

        List<string> definitions = [];

        if (ResolveStructChain(context, type.Name, definitions).declaration is not null || definitions.Count == 0 || GetStructDeclaration(context, type.Name) is not { } declaration)
            return false;

        // Bound where the type is declared, as GenericPairForm binds its own.
        ITypeSymbol? Bound(string definition) => context.SemanticModel.Compilation.GetSemanticModel(declaration.SyntaxTree)
            .GetSpeculativeTypeInfo(declaration.SpanStart, SyntaxFactory.ParseTypeName(definition), SpeculativeBindingOption.BindAsTypeOrNamespace).Type;

        return Bound(definitions[^1]) is { TypeKind: TypeKind.Struct } && !SymbolEqualityComparer.Default.Equals(Bound(definitions[0]), other);
    }

    // ForeignPairFunction names the conversion function of two struct types declared in referenced assemblies
    // and lists the members it copies, or returns null when this assembly cannot write it. The name is the
    // one the converter calls: the target's package name, the alias dot and the target's type name,
    // `libꓸPitch`, read off the package class that holds the type. The members are the parameters of the
    // target's own constructor, in its order, so the function builds the target the way every conversion
    // operator does. Go converts between struct types only when their fields are identical, so each
    // parameter names a field of the source as well. The members are null where this assembly cannot copy them: a field
    // it cannot read (an unexported field of another package, `internal` there), or a type written over another
    // named type (`type PostUser Body`), whose one field holds the other. A type that is itself out of reach has
    // no function.
    private static (string name, List<(string typeName, string memberName)>? members)? ForeignPairFunction(INamedTypeSymbol sourceType, INamedTypeSymbol targetType, Compilation compilation)
    {
        if (targetType.ContainingType is not { } targetPackage || !targetPackage.Name.EndsWith(PackageSuffix) || sourceType.IsGenericType || targetType.IsGenericType)
            return null;

        if (!compilation.IsSymbolAccessibleWithin(sourceType, compilation.Assembly) || !compilation.IsSymbolAccessibleWithin(targetType, compilation.Assembly))
            return null;

        string name = $"{targetPackage.Name[..^PackageSuffix.Length]}{TypeAliasDot}{targetType.Name}";
        IFieldSymbol[] sourceFields = sourceType.GetMembers().OfType<IFieldSymbol>().Where(field => !field.IsStatic && !field.IsConst && !field.IsImplicitlyDeclared).ToArray();

        if (sourceFields.Any(field => !compilation.IsSymbolAccessibleWithin(field, compilation.Assembly)))
            return (name, null);

        IMethodSymbol? constructor = targetType.InstanceConstructors.FirstOrDefault(candidate =>
            candidate.Parameters.Length == sourceFields.Length &&
            compilation.IsSymbolAccessibleWithin(candidate, compilation.Assembly) &&
            candidate.Parameters.All(parameter => sourceFields.Any(field => field.Name == parameter.Name)));

        // An empty struct is built by its implicit parameterless constructor, which metadata may not list.
        if (constructor is null && sourceFields.Length != 0)
            return (name, null);

        List<(string typeName, string memberName)> members = constructor is null ? [] :
            constructor.Parameters.Select(parameter => (parameter.Type.ToDisplayString(s_qualifiedFormat), EscapeCsKeyword(parameter.Name))).ToList();

        return (name, members);
    }

    // True when exactly one side of the pair is declared in ANOTHER assembly and that foreign side is
    // less accessible than the local side — the only side that could host the operator. The local
    // side goes through EffectiveScopeIsPublic: a modifier the converter WROTE wins, and the GO
    // export rule is the fallback for a bare [GoType] partial, whose modifier lives on the
    // TypeGenerator's own output and is invisible to a single-pass sibling generator (see the
    // relocation block above). The FOREIGN side is read from metadata, where it is already final.
    private static bool ForeignSideIsLessAccessible(ITypeSymbol sourceType, ITypeSymbol targetType, IAssemblySymbol thisAssembly)
    {
        bool sourceIsForeign = !SymbolEqualityComparer.Default.Equals(sourceType.ContainingAssembly, thisAssembly);
        bool targetIsForeign = !SymbolEqualityComparer.Default.Equals(targetType.ContainingAssembly, thisAssembly);

        if (sourceIsForeign == targetIsForeign)
            return false;

        (ITypeSymbol foreignType, ITypeSymbol localType) = sourceIsForeign ? (sourceType, targetType) : (targetType, sourceType);

        return foreignType.DeclaredAccessibility != Accessibility.Public &&
               EffectiveScopeIsPublic(localType, GetSimpleName(localType.Name, dropCollisionPrefix: true));
    }

    private static string? GetNamespace(FileScopedNamespaceDeclarationSyntax? namespaceSyntax)
    {
        return namespaceSyntax?.Name.ToString();
    }

    private static string? GetFirstClassName(CompilationUnitSyntax compilationUnit)
    {
        return compilationUnit.DescendantNodes().OfType<ClassDeclarationSyntax>().FirstOrDefault()?.Identifier.Text;
    }

    // A generated named-numeric struct exposes its underlying basic value through a public `Value`
    // property (see InheritedTypeTemplate). That basic is the through-underlying cast target needed to
    // construct a foreign named-numeric type cross-assembly. Returns null when no such property exists.
    private static string? GetUnderlyingBasicName(ITypeSymbol type)
    {
        IPropertySymbol? valProperty = type.GetMembers(WrapperValueMember(type.Name)).OfType<IPropertySymbol>().FirstOrDefault();
        return valProperty?.Type.ToDisplayString(s_qualifiedFormat);
    }

    // Reads a LOCAL named-numeric struct's [GoType("num:X")] underlying basic ("int64", "uint64", …)
    // from syntax — the generated Value property is invisible to a single-pass sibling generator, so
    // the tag is the only place the underlying is knowable here. Returns null when the type has no
    // local declaration or no numeric GoType tag.
    private static string? GetNumBasic(GeneratorSyntaxContext context, ITypeSymbol type)
    {
        string? tag = IsForeign(type, context.SemanticModel.Compilation) ? null : GetStructDeclaration(context, type.Name)?.GetGoTypeDefinitionText();

        return tag is not null && tag.StartsWith("num:") ? tag["num:".Length..] : null;
    }

    // The C# implicit numeric conversions among the fixed-width integer and float basics — the exact
    // set that decides whether the default `(Wrapper)src.Value` cast compiles. `int`/`uint`/`uintptr`
    // (native-width) are intentionally absent (NumBasicToKeyword returns null for them, so the caller
    // leaves them to the default / uintptr paths). Identity counts as convertible.
    private static bool IsImplicitNumericConversion(string src, string dst)
    {
        if (src == dst)
            return true;

        return src switch
        {
            "int8" => dst is "int16" or "int32" or "rune" or "int64" or "float32" or "float64",
            "int16" => dst is "int32" or "rune" or "int64" or "float32" or "float64",
            "int32" or "rune" => dst is "int64" or "float32" or "float64",
            "int64" => dst is "float32" or "float64",
            "uint8" or "byte" => dst is "int16" or "uint16" or "int32" or "rune" or "uint32" or "int64" or "uint64" or "float32" or "float64",
            "uint16" => dst is "int32" or "rune" or "uint32" or "int64" or "uint64" or "float32" or "float64",
            "uint32" => dst is "int64" or "uint64" or "float32" or "float64",
            "uint64" => dst is "float32" or "float64",
            "float32" => dst is "float64",
            _ => false
        };
    }

    // The C# keyword for a Go numeric basic, used as the explicit through-underlying cast target.
    private static string? NumBasicToKeyword(string basic) => basic switch
    {
        "int8" => "sbyte",
        "int16" => "short",
        "int32" or "rune" => "int",
        "int64" => "long",
        "uint8" or "byte" => "byte",
        "uint16" => "ushort",
        "uint32" => "uint",
        "uint64" => "ulong",
        "float32" => "float",
        "float64" => "double",
        _ => null
    };

    // Whether `type` is declared in a referenced assembly, so that no declaration of this compilation is its own. A
    // box is looked up by the type it holds.
    private static bool IsForeign(ITypeSymbol type, Compilation compilation) =>
        !IsBox(type) && !SymbolEqualityComparer.Default.Equals(type.ContainingAssembly, compilation.Assembly);

    // Whether `type` is golib's box `ж<T>`.
    private static bool IsBox(ITypeSymbol type) =>
        type is INamedTypeSymbol { Name: PointerPrefix, TypeArguments.Length: 1 };

    private static StructDeclarationSyntax? GetStructDeclaration(GeneratorSyntaxContext context, string structName)
    {
        if (PointerExpr.IsMatch(structName))
            structName = structName[(structName.IndexOf('<') + 1)..^1];

        // Match on ValueText (the identifier WITHOUT any `@` escape) against the `@`-stripped name, so a
        // keyword-named struct declared `partial struct @short` is found whether the caller passes the
        // symbol name `short` or the escaped `@short` — otherwise its [GoType("num:…")] tag is missed and
        // the numeric-conversion body falls back to a broken `(@short)src.Value` cast (CS0030).
        //
        // The DEFINING part wins over the condensed accessibility-pinning declaration package_info.cs's
        // TypeAccessibility section contributes for the same type — this lookup exists to read the
        // [GoType] tag and the members, neither of which that part carries (see IsGoTypeDefinition).
        StructDeclarationSyntax[] matches = DeclarationIndex.Of(context.SemanticModel.Compilation).Structs
            .Select(declared => declared.Declaration)
            .Where(structDeclaration => structDeclaration.Identifier.ValueText == structName.TrimStart('@'))
            .ToArray();

        return matches.FirstOrDefault(structDeclaration => structDeclaration.IsGoTypeDefinition()) ?? matches.FirstOrDefault();
    }
}
