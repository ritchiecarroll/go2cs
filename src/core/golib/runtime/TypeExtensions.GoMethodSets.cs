// TypeExtensions.GoMethodSets.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable UnusedMember.Global
// ReSharper disable InconsistentNaming

using System;
using System.Buffers;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Text;
using static go2cs.Symbols;

#pragma warning disable IL2075
#pragma warning disable IL2067
#pragma warning disable IL2055
#pragma warning disable IL2060
#pragma warning disable IL2080
#pragma warning disable IL2070
#pragma warning disable IL2026

namespace go.golib;

// ---------------------------------------------------------------------------------------------
// GO METHOD SETS — Go's duck typing, decided at run time.
//
// WHAT LIVES HERE
//   The answer to "does this VALUE satisfy this interface?" when nothing declared that it does:
//   Go's value-vs-pointer receiver rule, the structural (name AND signature) satisfaction probe
//   built on it, and the interface-side and struct-side name projections it needs.
//
// WHY IT EXISTS
//   Go interfaces are satisfied STRUCTURALLY — a type implements an interface by having the
//   methods, never by saying so. C# interfaces are nominal, so a converted type can only declare
//   the interfaces the converter could SEE. Anything it could not — an anonymous interface in a
//   type assertion (`x.(interface{ Temporary() bool })`), an interface declared in a package that
//   does not import the type's package — has to be decided here, at the moment of the assert.
//
//   Live consumers: `AdapterBinder` (the duck-typing shell binder), `GoReflect.GoImplements` (so
//   reflection and direct asserts can never disagree about a method set), the `GoReflect` method-
//   TABLE surface (reflect.Type.NumMethod/Method(i)/MethodByName and Value.Method(i) — the same
//   non-disagreement rule, applied to the method set's SIZE and ORDER), and `builtin`'s per-
//   interface assert cache.
//
// THE COUNT AND THE ENUMERATION ARE ONE LIST, NOT TWO DERIVATIONS
//   GetGoMethodSetEntries builds the ordered, deduplicated, exported-only table ONCE, and
//   GoMethodSetCount is its `.Count`. That is deliberate and was learned the expensive way: the
//   count shipped one increment ahead of the enumeration, and `reflect.Type.NumMethod` answering
//   16 while `Type.Method(i)` still read the absent uncommon() tables turned a silent under-count
//   into a loud `panic: reflect: Method index out of range` in every consumer that WALKS a method
//   set (math/rand and math/rand/v2's TestRegress). A size and an order derived separately are
//   free to disagree; one list cannot.
//
// THE RULE THIS FILE EXISTS TO GET RIGHT
//   In Go, the method set of `*T` contains T's value-receiver AND pointer-receiver methods; the
//   method set of `T` contains only the value-receiver ones. GetGoMethodSetCandidates is the ONE
//   place that rule is applied at run time, and both the probe and the shell binder resolve
//   through it deliberately — if they each applied it themselves they would be free to disagree,
//   and a value-sourced shell that picked up a pointer-receiver method would make an assertion Go
//   REJECTS succeed.
//
//   A pointer receiver reaches this file in TWO emitted shapes — the RecvGenerator's `ж<X>`
//   overload and the original `[GoRecv] this ref X` extension — and the byref strip that
//   normalizes receiver types erases the second one's pointer-ness. That is why the filter also
//   asks the `[GoRecv]` marker directly.
//
// COUNTEREXAMPLES — WHAT A CHEAPER TEST GETS WRONG
//   Both are the reason StructurallyImplements is shaped the way it is, and neither is
//   hypothetical:
//     * Matching by NAME alone conflates methods whose signatures differ. `Unwrap() error` and
//       `Unwrap() []error` are different Go methods; a value implementing one satisfied the
//       interface for the other, and the generated adapter then failed to bind a delegate
//       (NotImplementedException at the call, far from the bad match).
//     * Asking GetExtensionMethodNames about a pointer value admits EVERY type's pointer-receiver
//       methods, because that lookup collapses a closed `ж<X>` to the open `ж<>` definition. That
//       collapse is correct for the registry's precedence-ranked single dispatch and wrong for a
//       membership test — same data, different question.
//   A method of a generic type is compared by full signature too: the candidate source closes it
//   over the value's type arguments (CloseGoMethod), so no candidate carries a type parameter. It
//   was once matched by name alone, which let the probe count `Pair[string, int]` a fmt.Stringer
//   while the shell binder, holding the open method, could not bind it.
//
// THE CANDIDATE'S EMITTED NAME IS NOT ALWAYS THE GO METHOD NAME
//   A Go method set is a GO-level fact reconstructed here from EMITTED C#, and the emitted name can
//   carry the converter's collision-avoidance marker instead of the Go name. A `-tests` variant
//   Δ-renames a test-file method declarator whose bare name would hijack a same-named dot-imported
//   function at every unqualified call site (io's `func (c *writeStringChecker) WriteString` against
//   the dot-imported `io.WriteString`, B9 in the converter's name-collision analysis) — so the
//   candidate carrying the Go method `WriteString` is emitted `ΔWriteString`, while the interface
//   member it must satisfy keeps the bare name. Comparing the emitted names answered MISS, and the
//   miss is SILENT: `io.MultiWriter`'s `w.(StringWriter)` fell through to `Write`, which returns the
//   same (n, err), so only Go's own assertion that WriteString was CALLED could see it.
//
//   GoMethodNameMatches projects a candidate's leading marker away, the same way GoReflect's type
//   naming and struct-field projection recover a Go name from an emitted one. It runs as a SECOND
//   pass, after an exact-name pass finds nothing, so a Δ-renamed candidate can never displace a
//   plainly-named one; both this file's probe and AdapterBinder's shell binder resolve through it,
//   for the same reason they share GetGoMethodSetCandidates.
//
// THE BindingFlags ARE LOAD-BEARING, NOT DECORATION
//   GetInterfaceMethods passes `BindingFlags.Public | BindingFlags.Instance` explicitly, and the
//   base-interface loop MUST pass the same. Reflection's DEFAULT flags include STATICS, and
//   golib's hand-written core interfaces expose static duck-typing helpers (`error.As<T>`,
//   `fmt.Stringer.As<T>`) that are not part of any Go method set. Collect those and the probe
//   demands a static `As` from the value's Go method set — which no Go type can ever satisfy — so
//   every interface that EMBEDS such a base answers FALSE for everything. Measured when it
//   happened: an anonymous `interface{ error; Temporary() bool }` (net.Error's shape) asserted
//   against a `*tempErr` that plainly has both methods answered MISS.
//
// CACHES ARE CLEARED FROM THE SIBLING FILE
//   s_interfaceMethodNames, s_goMethodSetCandidates, s_goMethodSetEntries and
//   s_goInterfaceMethodEntries are emptied by `ClearTypeCaches` in
//   TypeExtensions.ExtensionMethodRegistry.cs on every assembly load, because their contents are
//   derived from the extension-method scan and a late-loading package assembly changes the answer.
//   s_goMethodSources is NOT cleared, and correctly so — a type's generated method source is
//   fixed when the type is loaded. A new cache here belongs on that clear list only if the scan feeds it.
// ---------------------------------------------------------------------------------------------
/// <summary>
/// One method of a Go method set: the projected GO method name, and the emitted receiver method
/// that carries it (its first parameter is the receiver).
/// </summary>
/// <param name="GoName">The Go method name.</param>
/// <param name="Emitted">The emitted method; still open when <see cref="RefusedOf"/> is set.</param>
internal readonly record struct GoMethodSetEntry(string GoName, MethodInfo Emitted)
{
    /// <summary>
    /// The type whose method this is when no route could close it over the type's arguments
    /// (<see cref="golib.TypeExtensions.IsRefusedGoMethod"/>); <c>null</c> for every other method.
    /// </summary>
    public Type? RefusedOf { get; init; }

    /// <summary>The method to read or bind. A refused one is refused here, by name: its name counts, its use does not work.</summary>
    public MethodInfo Method => RefusedOf is null ? Emitted : throw golib.TypeExtensions.CannotCloseGoMethod(Emitted, RefusedOf);
}

public static partial class TypeExtensions
{
    private static readonly ConcurrentDictionary<Type, ImmutableHashSet<string>> s_interfaceMethodNames = [];
    private static readonly ConcurrentDictionary<(Type element, bool isPointer), List<MethodInfo>> s_goMethodSetCandidates = [];
    private static readonly ConcurrentDictionary<Assembly, bool> s_handOwnedPackages = [];
    private static readonly ConcurrentDictionary<(Type element, bool isPointer), GoMethodSetEntry[]> s_goMethodSetEntries = [];
    private static readonly ConcurrentDictionary<Type, GoMethodSetEntry[]> s_goInterfaceMethodEntries = [];
    private static readonly ConcurrentDictionary<Type, object?> s_goMethodSources = [];

    /// <summary>
    /// Determines, by Go DUCK-TYPING (structural) rules, whether the method set of
    /// <paramref name="valueType"/> satisfies every method of <paramref name="interfaceType"/> —
    /// matching each interface method by NAME <em>and</em> full SIGNATURE (parameter and return types).
    /// </summary>
    /// <param name="valueType">
    /// Concrete runtime type of the value being asserted. A pointer value is the box <c>ж&lt;X&gt;</c>.
    /// </param>
    /// <param name="interfaceType">Anonymous or named interface the value is asserted against.</param>
    /// <returns>
    /// <c>true</c> if <paramref name="valueType"/> structurally implements <paramref name="interfaceType"/>;
    /// otherwise, <c>false</c>.
    /// </returns>
    /// <remarks>
    /// This is the runtime gate for duck-typed type assertions (<c>x.(interface{ … })</c>). It replaces a
    /// prior NAME-ONLY test that had two defects:
    /// <list type="number">
    /// <item>It conflated same-named methods whose signatures differ — <c>Unwrap() error</c> versus
    /// <c>Unwrap() []error</c> — so a value implementing one matched the interface for the other and the
    /// generated duck-typed adapter then failed to bind a delegate (a <see cref="NotImplementedException"/>).</item>
    /// <item>For a pointer value <c>ж&lt;X&gt;</c> it admitted the pointer-receiver methods of <em>every</em>
    /// type, because <see cref="GetExtensionMethodNames"/> collapses a closed <c>ж&lt;X&gt;</c> to the open
    /// <c>ж&lt;&gt;</c> generic definition (correct for MinBy-precedence single dispatch, wrong for a
    /// name-set membership test).</item>
    /// </list>
    /// Both are corrected here: candidates are restricted to the extension methods whose receiver actually
    /// belongs to <paramref name="valueType"/>'s Go method set (a pointer box <c>ж&lt;X&gt;</c> exposes the
    /// value- and pointer-receiver methods of <c>X</c>; a plain value <c>X</c> exposes only its
    /// value-receiver methods), and each candidate is compared by full signature. A generic type's method
    /// is compared the same way, closed over the value's type arguments by the candidate source.
    /// </remarks>
    public static bool StructurallyImplements(this Type valueType, Type interfaceType)
    {
        MethodInfo[] interfaceMethods = [.. interfaceType.GetInterfaceMethods()];

        // All types implement an empty interface.
        if (interfaceMethods.Length == 0)
            return true;

        // Resolve the value's Go method-set receiver element: a pointer box ж<X> exposes BOTH the value-
        // and pointer-receiver methods of X; a plain value X exposes only its value-receiver methods.
        ResolveReceiverElement(valueType, out Type valueElement, out bool valueIsPointer);

        // Collect the extension methods whose receiver belongs to this value's method set.
        List<MethodInfo> candidates = GetGoMethodSetCandidates(valueElement, valueIsPointer);

        // Every interface method must be satisfied by a candidate with the same name AND signature.
        // The EXACT emitted name is a full first pass; only when it satisfies nothing does the Go-name
        // projection run, so a Δ-renamed candidate can never displace a plainly-named one.
        MethodInfo? refused = null;

        foreach (MethodInfo interfaceMethod in interfaceMethods)
        {
            // A method of another package that the value has through an embedded struct has no candidate (TypeExtensions.EmbeddedMethods.cs).
            if (!Satisfies(interfaceMethod, candidates, false, ref refused) && !Satisfies(interfaceMethod, candidates, true, ref refused) &&
                FindEmbeddedMethod(valueElement, valueIsPointer, interfaceMethod) is null)
            {
                return false;
            }
        }

        // Every other method is there, so the answer hangs on one this program cannot read: never a silent false.
        return refused is null ? true : throw CannotCloseGoMethod(refused, valueElement);
    }

    /// <summary>
    /// Determines, by Go's rules, whether the method set of <paramref name="type"/>, itself an interface, holds every method of
    /// <paramref name="interfaceType"/>: the same Go name, signature and, for an unexported method, package. Only reflection
    /// asks this, since a value's dynamic type is never an interface.
    /// </summary>
    internal static bool InterfaceImplements(this Type type, Type interfaceType)
    {
        MethodInfo[] methods = [.. type.GetInterfaceMethods()];

        return interfaceType.GetInterfaceMethods().All(wanted => methods.Any(method => IsSameInterfaceMethod(wanted, method)));
    }

    private static bool IsSameInterfaceMethod(MethodInfo wanted, MethodInfo method)
    {
        string goName = GoNameAttribute.GoNameOf(wanted);

        if (goName != GoNameAttribute.GoNameOf(method) || !SignaturesMatch(wanted, method, receivers: 0) || !GoReflect.SignatureRecordsAgree(wanted, method))
            return false;

        return goName.Length == 0 || char.IsUpper(goName[0]) || PackageOf(wanted) == PackageOf(method);

        static string PackageOf(MethodInfo interfaceMethod) => GoReflect.GoPackageClassPath(interfaceMethod.DeclaringType?.DeclaringType);
    }

    // Determines whether any candidate satisfies one interface method, comparing names either exactly
    // or against the candidate's Go-name projection (see GoMethodNameMatches). A refused candidate
    // (IsRefusedGoMethod) has the name but no signature to compare: it answers yes and is handed back in
    // `refused`, unless a readable candidate answers.
    private static bool Satisfies(MethodInfo interfaceMethod, List<MethodInfo> candidates, bool projectGoName, ref MethodInfo? refused)
    {
        MethodInfo? unreadable = null;

        foreach (MethodInfo candidate in candidates)
        {
            if (!GoMethodNameMatches(candidate, projectGoName ? GoNameAttribute.GoNameOf(interfaceMethod) : interfaceMethod.Name, projectGoName))
                continue;

            if (IsRefusedGoMethod(candidate))
            {
                unreadable ??= candidate;
                continue;
            }

            if (!UnexportedMethodPackageMatches(interfaceMethod, candidate))
                continue;

            if (SignaturesMatch(interfaceMethod, candidate))
                return true;
        }

        if (unreadable is null)
            return false;

        refused ??= unreadable;
        return true;
    }

    // Go's UNEXPORTED-method rule: two same-named unexported methods from DIFFERENT packages are
    // DIFFERENT methods, so an interface carrying one (go/ast's `Expr { exprNode() }` marker
    // pattern) is satisfiable only by a method declared in the INTERFACE's own package. A
    // name+signature probe cannot see that — reflectlite's TestImplements measured
    // `*reflectlite_test.notAnExpr` "implementing" ast.Expr through its own private exprNode —
    // and a false positive in an implements relation is read by every caller as permission.
    //
    // The package identities are the managed nesting's: the interface method's declaring
    // interface sits in its `<pkg>_package` class, and a candidate extension method's declaring
    // type IS its package class (GoReflect.GoPackageClassPath; a `-tests` whitebox bridge class
    // carries the production package's [GoPackage] stamp, so an internal-test method rightly
    // counts as the production package's). An exported method carries no constraint; a
    // hand-written golib interface has no Go package identity and keeps the pure structural
    // answer. The stated residual: a PROMOTED method's candidate is the generator's wrapper in
    // the EMBEDDING package, so a cross-package embed satisfying a foreign marker interface
    // answers false. The converter records the pair at the struct's declaration where it can name the
    // interface (sealedThroughEmbed.go), and the assertion then never asks here; docs/KnownIssues.md
    // lists what is left.
    //
    // A SAME-package promoted method's wrapper is in the struct's promoted-method class from 1.26.11.1
    // (`<pkg>ᴛ<Struct>ᴛpkg`, marked [GoPromotedHost(typeof(Struct))]) and no longer in the package class.
    // Its package is the STRUCT's: Go puts a promoted method in the embedding type's method set, and
    // net's `w.(buffersWriter)` over a `*TCPConn` that promotes `writeBuffers` from its embedded `conn`
    // must hold (behavioral UnexportedIfaceDynamicAssert took the per-chunk fallback while this method
    // read the forwarder's own class). The class is found by its attribute, never by its name.
    //
    // A method a type DECLARES is in the type's method holder (`<pkg>ᴛ<Type>`, marked [GoMethodHost(typeof(Type))])
    // and no longer in the package class. Its package is the type's, read through the attribute in the same way:
    // go/ast's `*BadExpr` satisfies `Expr` through the `exprNode` its own holder declares.
    //
    // A method a struct promotes from an embedded INTERFACE field is a twin in a class of its own, one per struct and
    // interface (`<pkg>ᴛ<Struct>ᴛ<Iface>ᴛpromoted`), which carries neither attribute and is no package class. Its
    // package is the package of the interface method it forwards to, read from the interface the twin's receiver
    // implements: `nv{worker}` satisfies `namer{ name() }` through the `name` it promotes from `worker` (behavioral
    // EmbeddedIfaceSecondAssert read false while this method read the twin's own class, which has no Go package).
    //
    // A forwarder the CONVERTER writes for a method a struct reaches only through an interface embedded below a struct
    // embed, where a shallower embed supplies the interface's other methods, sits in the struct's method holder. For an
    // unexported method of another package it carries [GoPromotedFrom(typeof(Iface))], and its package is that
    // interface's: `partial{ ownOther; wrap }` satisfies ifacelib's `tagger` through the `tag` wrap's Hidden supplies.
    // The interface named can be the one the struct embeds, where the one that declares the method has no exported name:
    // the package is that of the interface that declares it.
    private static bool UnexportedMethodPackageMatches(MethodInfo interfaceMethod, MethodInfo candidate)
    {
        string goName = GoNameAttribute.GoNameOf(interfaceMethod);

        if (goName.Length == 0 || char.IsUpper(goName[0]))
            return true;

        string interfacePackage = GoReflect.GoPackageClassPath(interfaceMethod.DeclaringType?.DeclaringType);

        if (interfacePackage.Length == 0)
            return true;

        return string.Equals(interfacePackage, GoReflect.GoPackageClassPath(MethodPackageClass(candidate)), StringComparison.Ordinal);
    }

    // The package class a candidate extension method is declared in: its own class, or for a method in its receiver
    // type's method holder, or a forwarder in a struct's promoted-method class, the class that type is nested in. A
    // class that is none of these and carries no Go package may hold an embedded interface's promoted twins; a twin's
    // package is the package of the interface method it forwards to (PromotedInterfaceMethodPackage), and a method
    // that is no twin keeps the class itself, which matches no Go package.
    private static Type? MethodPackageClass(MethodInfo candidate)
    {
        if (candidate.DeclaringType is not { } declaring)
            return null;

        if (s_promotedFromPackages.GetOrAdd(candidate, static method =>
                method.GetCustomAttributes(typeof(GoPromotedFromAttribute), inherit: false) is [GoPromotedFromAttribute from]
                    ? DeclaringInterface(from.Interface, method.Name).DeclaringType
                    : null) is { } promotedFrom)
        {
            return promotedFrom;
        }

        (Type? package, bool mayHoldTwins) = s_promotedHostPackages.GetOrAdd(declaring, static type =>
        {
            Type? found = type.GetCustomAttributes(typeof(GoPromotedHostAttribute), inherit: false) is [GoPromotedHostAttribute host]
                ? host.Struct.DeclaringType
                : GoMethodHostAttribute.PackageClassOf(type);

            // A class that is its own package class and carries no Go package may hold an embedded interface's twins.
            return (found, ReferenceEquals(found, type) && !type.IsDefined(typeof(GoPackageAttribute), inherit: false));
        });

        if (!mayHoldTwins)
            return package;

        return s_promotedTwinPackages.GetOrAdd(candidate, static method => PromotedInterfaceMethodPackage(method)) ?? package;
    }

    // The interface that declares the method name: iface, or one it embeds; iface where none declares it.
    private static Type DeclaringInterface(Type iface, string name)
    {
        const BindingFlags Declared = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.DeclaredOnly;

        foreach (Type candidate in (Type[])[iface, .. iface.GetInterfaces()])
        {
            foreach (MethodInfo method in candidate.GetMethods(Declared))
            {
                if (string.Equals(method.Name, name, StringComparison.Ordinal))
                    return candidate;
            }
        }

        return iface;
    }

    private static readonly ConcurrentDictionary<Type, (Type? Package, bool MayHoldTwins)> s_promotedHostPackages = [];

    private static readonly ConcurrentDictionary<MethodInfo, Type?> s_promotedTwinPackages = [];

    private static readonly ConcurrentDictionary<MethodInfo, Type?> s_promotedFromPackages = [];

    // The package of the Go interface method a promoted twin forwards to: the package class of an interface the twin's
    // receiver struct implements that declares a method of the twin's name and signature. A twin exists because its
    // struct implements the embedded interface, so that interface is among the struct's; an interface the embedded one
    // embeds declares its own methods, and Go names those by their own package. Null when the receiver implements no
    // Go interface that declares the method, as for a cross-package forwarder (`<pkg>ᴛ<Struct>ᴛxpkg`) whose struct
    // implements none; reading such a forwarder's receiver instead would name the EMBEDDING package, which is not the
    // promoted method's in Go.
    private static Type? PromotedInterfaceMethodPackage(MethodInfo method)
    {
        if (!method.IsDefined(typeof(ExtensionAttribute), inherit: false) || method.GetParameters() is not [{ } receiver, ..])
            return null;

        Type receiverType = receiver.ParameterType.IsByRef ? receiver.ParameterType.GetElementType()! : receiver.ParameterType;
        ResolveReceiverElement(receiverType, out Type element, out _);

        List<Type> packages = DeclaringPackages(element.GetInterfaces(), method);

        if (packages.Count < 2)
            return packages.Count == 0 ? null : packages[0];

        // `struct{ a.T; b.I }` implements a's exported interface with an m by a.T, and b.I by the I it embeds: the twin is of b.
        List<Type> embedded = EmbeddedInterfaces(element);
        packages = DeclaringPackages(embedded.SelectMany(WithBases), method);

        if (packages.Count < 2)
            return packages.Count == 0 ? null : packages[0];

        // Interfaces of two packages are embedded: the twin's class has the name of its own.
        packages = DeclaringPackages(embedded.Where(iface => IsTwinClassOf(iface, method.DeclaringType!.Name)).SelectMany(WithBases), method);

        return packages.Count == 1 ? packages[0] : null;
    }

    private static IEnumerable<Type> WithBases(Type iface) => iface.GetInterfaces().Prepend(iface);

    // The package classes of those interfaces that declare a method of the twin's name and signature, each once.
    private static List<Type> DeclaringPackages(IEnumerable<Type> interfaces, MethodInfo method)
    {
        const BindingFlags Declared = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.DeclaredOnly;

        List<Type> packages = [];

        foreach (Type iface in interfaces)
        {
            if (iface.DeclaringType is not { } packageClass || packages.Contains(packageClass) || !packageClass.IsDefined(typeof(GoPackageAttribute), inherit: false))
                continue;

            foreach (MethodInfo interfaceMethod in iface.GetMethods(Declared))
            {
                if (string.Equals(interfaceMethod.Name, method.Name, StringComparison.Ordinal) && SignaturesMatch(interfaceMethod, method))
                {
                    packages.Add(packageClass);
                    break;
                }
            }
        }

        return packages;
    }

    // The interfaces that a struct embeds, itself or through the structs it embeds.
    private static List<Type> EmbeddedInterfaces(Type element)
    {
        List<Type> interfaces = [], structs = [element];

        for (int i = 0; i < structs.Count; i++)
        {
            foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(structs[i]))
            {
                if (!field.Embedded)
                    continue;

                ResolveReceiverElement(field.Type, out Type type, out _);

                if (type.IsInterface)
                    interfaces.Add(type);
                else if (!structs.Contains(type) && GoReflect.KindOf(type) == GoReflect.Struct)
                    structs.Add(type);
            }
        }

        return interfaces;
    }

    // go2cs-gen names a twin's class `<pkg>ᴛ<Struct>ᴛ<Iface>ᴛpromoted`, with the interface's full name where the struct has two of one name.
    private static bool IsTwinClassOf(Type iface, string className)
    {
        string simple = iface.Name.Split('`')[0], full = (iface.IsGenericType ? iface.GetGenericTypeDefinition() : iface).FullName!.Split('`')[0];

        return className.EndsWith($"{TempVarMarker}{simple}{TempVarMarker}promoted", StringComparison.Ordinal) ||
               className.EndsWith($"{TempVarMarker}{new string([.. full.Select(c => char.IsLetterOrDigit(c) ? c : '_')])}{TempVarMarker}promoted", StringComparison.Ordinal);
    }

    /// <summary>
    /// Matches an emitted extension method's name against the Go method name
    /// <paramref name="goMethodName"/> an interface asks for.
    /// </summary>
    /// <param name="candidate">Candidate receiver method from a Go method set.</param>
    /// <param name="goMethodName">Go method name the interface member carries.</param>
    /// <param name="projectGoName">
    /// <c>false</c> to compare the emitted name as-is; <c>true</c> to compare the candidate's Go-name
    /// PROJECTION — its emitted name with a leading collision-avoidance marker removed.
    /// </param>
    /// <returns><c>true</c> when the candidate carries that Go method; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// The projection exists because a `-tests` variant Δ-renames a test-file method declarator whose
    /// bare emitted name would hijack a same-named dot-imported function (see this file's header), and
    /// a Go method set must be read in GO names. Callers run it as a SECOND pass so the exact name
    /// always wins; the marker strip mirrors <c>GoReflect</c>'s type-name and struct-field projections.
    /// </remarks>
    internal static bool GoMethodNameMatches(MethodInfo candidate, string goMethodName, bool projectGoName)
    {
        string name = candidate.Name;

        if (!projectGoName)
            return string.Equals(name, goMethodName, StringComparison.Ordinal);

        return name.Length > ShadowVarMarker.Length &&
               name.StartsWith(ShadowVarMarker, StringComparison.Ordinal) &&
               string.Equals(GoNameAttribute.GoNameOf(candidate, name), goMethodName, StringComparison.Ordinal);
    }

    /// <summary>
    /// Determines whether <paramref name="method"/> takes its receiver <c>this ref X</c> and is marked
    /// <see cref="GoCopyBoundAttribute"/> — a method of <c>X</c>'s VALUE method set whose emitted receiver
    /// is by reference, which every run-time binder must therefore call on a COPY.
    /// </summary>
    /// <param name="method">Receiver-first static method from a Go method set.</param>
    /// <param name="receiverType">
    /// The receiver type Go sees: the by-ref's element type when the method is copy-bound; the
    /// declared parameter type, unchanged, otherwise.
    /// </param>
    /// <returns><c>true</c> when the receiver must be bound through a copy; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// The shape is the generated forwarder of a POINTER-receiver method promoted through an embedded
    /// POINTER: Go puts that method in the outer type's value set (the embedded pointer is what the
    /// method mutates through), while the forwarder mirrors its source's <c>this ref</c>. A by-ref
    /// receiver fits no delegate and no <c>Func&lt;&gt;</c> type argument, so reflect's method table,
    /// method values and the interface shells all refused it. Copying is exactly Go's semantics for a
    /// value receiver, and nothing is lost by it: the forwarder reaches its target through the
    /// embedded pointer, which the copy shares. The generator marks that forwarder
    /// <see cref="GoCopyBoundAttribute"/>; every OTHER by-ref receiver is a pointer-set method, bound
    /// through its <c>ж&lt;X&gt;</c> twin and never through a copy, whether or not it carries
    /// <c>[GoRecv]</c> (converted code no longer writes it; hand-written files keep it). Inside a
    /// <see cref="GoHandOwnedPackageAttribute"/> package a method is a pointer receiver only by
    /// <c>[GoRecv]</c>, so there an unmarked by-ref receiver is copy-bound too, and RecvGenerator mints
    /// it no twin.
    /// </remarks>
    internal static bool IsCopyBoundReceiver(MethodInfo method, out Type receiverType)
    {
        ParameterInfo[] parameters = method.GetParameters();

        if (parameters.Length == 0)
        {
            receiverType = typeof(void);
            return false;
        }

        receiverType = parameters[0].ParameterType;

        if (!receiverType.IsByRef)
            return false;

        if (method.GetCustomAttribute<GoCopyBoundAttribute>() is null &&
            !(IsHandOwnedPackage(method) && method.GetCustomAttribute<GoRecvAttribute>() is null))
            return false;

        receiverType = receiverType.GetElementType()!;
        return true;
    }

    /// <summary>
    /// Determines whether <paramref name="method"/>, whose first parameter is <paramref name="receiver"/>,
    /// is a POINTER-receiver method that a by-reference receiver alone does not show once the byref is
    /// stripped: a by-ref receiver not marked <see cref="GoCopyBoundAttribute"/> (outside a
    /// <see cref="GoHandOwnedPackageAttribute"/> package), or any method still marked
    /// <see cref="GoRecvAttribute"/>.
    /// </summary>
    /// <param name="method">Receiver-first static method from a Go method set.</param>
    /// <param name="receiver">The method's first parameter type, byref included.</param>
    /// <returns><c>true</c> when the method belongs to the pointer method set only.</returns>
    internal static bool IsPointerSetByRefReceiver(MethodInfo method, Type receiver)
    {
        PointerSetTestProbeForTest?.Invoke(method);

        return method.GetCustomAttribute<GoRecvAttribute>() is not null ||
            receiver.IsByRef && method.GetCustomAttribute<GoCopyBoundAttribute>() is null && !IsHandOwnedPackage(method);
    }

    // TEST SEAM, GolibTests only: called with each method IsPointerSetByRefReceiver tests, so a test can count the
    // custom-attribute reads a method-set question costs. Null in every program. Never wire product code to it.
    internal static Action<MethodInfo>? PointerSetTestProbeForTest;

    // Whether the method's assembly opts out with [assembly: GoHandOwnedPackage]: there a method is a
    // pointer receiver only by [GoRecv], as it was before converted code stopped writing it.
    private static bool IsHandOwnedPackage(MethodInfo method) =>
        s_handOwnedPackages.GetOrAdd(method.Module.Assembly, static assembly => assembly.IsDefined(typeof(GoHandOwnedPackageAttribute), false));

    /// <summary>
    /// Test hook: overrides <see cref="RuntimeFeature.IsDynamicCodeSupported"/> for <see cref="CloseGoMethod"/> and the
    /// variadic trampolines (GoReflect.VariadicRegistry.cs), so the refusal a Native AOT program takes can be reached under
    /// the JIT. <c>null</c> reads the runtime's own answer.
    /// </summary>
    internal static bool? DynamicCodeSupportedOverride { get; set; }

    internal static bool IsDynamicCodeSupported => DynamicCodeSupportedOverride ?? RuntimeFeature.IsDynamicCodeSupported;

    // Closes the OPEN Go method `open` of a generic type over the type arguments of `valueElement`, a constructed
    // instance of the same definition (G's design, 2026-10-19). Three routes, in order:
    //   1. The type's generated method source (IGoMethodSource, go2cs-gen, and IGoPromotedMethodSource for a method
    //      promoted from an embedded interface): a method compiled code closed over the type's own parameters, which is
    //      the only route Native AOT can always answer.
    //   2. With dynamic code: unify the receiver with the value's element type and MakeGenericMethod. A Go method
    //      cannot declare type parameters of its own, so every type parameter of the emitted method appears in its
    //      receiver, and the unification determines all of them.
    //   3. Otherwise null: the caller keeps the OPEN method in the list, which is the mark of a refused one
    //      (IsRefusedGoMethod). Its NAME answers, and whoever would read its signature or bind it refuses BY NAME, as a
    //      Go panic (CannotCloseGoMethod): fmt.Println of a struct that embeds a sync.Mutex asks for no Lock.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotGuardedJustification)]
    private static MethodInfo? CloseGoMethod(MethodInfo open, Type receiverElement, bool pointerReceiver, Type valueElement)
    {
        object? source = GoMethodSource(valueElement);

        if ((source as IGoMethodSource)?.GoMethod(open.Name, pointerReceiver) is { IsGenericMethod: true } closed &&
            closed.GetGenericMethodDefinition() == open)
        {
            return closed;
        }

        if (open.DeclaringType is { } host && (source as IGoPromotedMethodSource)?.PromotedGoMethod(host, open.Name) is { IsGenericMethod: true } promoted &&
            promoted.GetGenericMethodDefinition() == open)
        {
            return promoted;
        }

        if (IsDynamicCodeSupported && UnifyReceiver(open, receiverElement, valueElement) is { } typeArguments)
        {
            try
            {
                return open.MakeGenericMethod(typeArguments);
            }
            catch (ArgumentException)
            {
                // A constraint the arguments do not satisfy: refused below, like any other method that cannot close.
            }
        }

        return null;
    }

    /// <summary>
    /// Whether <paramref name="candidate"/>, a method of a candidate list, is one no route could close over its type's
    /// arguments (<c>CloseGoMethod</c>): only such a method is still open there. Ask once the name has matched, before
    /// reading a signature or binding.
    /// </summary>
    internal static bool IsRefusedGoMethod(MethodInfo candidate) => candidate.ContainsGenericParameters;

    /// <summary>The refusal of a method of <paramref name="valueElement"/> no route could close, as a Go panic.</summary>
    internal static PanicException CannotCloseGoMethod(MethodInfo open, Type valueElement) =>
        builtin.panic($"go2cs: cannot close method {ProjectGoMethodName(open)} of {GoReflect.GoTypeName(valueElement)} over its type arguments: " +
            "the type has no generated method source (IGoMethodSource) and this runtime cannot generate code");

    private static bool ReceiverCarriesEveryTypeParameter(MethodInfo open, Type receiverElement)
    {
        foreach (Type parameter in open.GetGenericArguments())
        {
            if (!Mentions(receiverElement, parameter))
                return false;
        }

        return true;

        static bool Mentions(Type type, Type parameter)
        {
            if (type == parameter)
                return true;

            if (type.HasElementType)
                return Mentions(type.GetElementType()!, parameter);

            if (!type.IsGenericType)
                return false;

            foreach (Type argument in type.GetGenericArguments())
            {
                if (Mentions(argument, parameter))
                    return true;
            }

            return false;
        }
    }

    // The generated method source of a constructed generic value type, reached through its zero value (as
    // GoReflect.FieldAliasBox reaches IGoFieldBoxSource), or null when the type carries none. A func type is a delegate and
    // carries none itself: its source is registered (GoFuncMethodSources).
    private static object? GoMethodSource(Type valueElement) =>
        typeof(Delegate).IsAssignableFrom(valueElement) ? global::go.golib.GoFuncMethodSources.Find(valueElement) :
        s_goMethodSources.GetOrAdd(valueElement, static type => GoTypeOps.Uninitialized(type) is { } zero and (IGoMethodSource or IGoPromotedMethodSource) ? zero : null);

    // The emitted method's type arguments, read off the receiver: its element is the generic definition over the
    // method's own type parameters (`Pair<K, V>`), and the value's element is the same definition constructed
    // (`Pair<@string, nint>`). Null when any position does not unify.
    private static Type[]? UnifyReceiver(MethodInfo open, Type receiverElement, Type valueElement)
    {
        if (!receiverElement.IsGenericType || !valueElement.IsGenericType)
            return null;

        Type[] formal = receiverElement.GetGenericArguments();
        Type[] actual = valueElement.GetGenericArguments();
        Type[] typeArguments = new Type[open.GetGenericArguments().Length];

        if (formal.Length != actual.Length)
            return null;

        for (int i = 0; i < formal.Length; i++)
        {
            if (formal[i].IsGenericMethodParameter)
            {
                ref Type bound = ref typeArguments[formal[i].GenericParameterPosition];

                if (bound is not null && bound != actual[i])
                    return null;

                bound = actual[i];
            }
            else if (formal[i] != actual[i])
            {
                return null;
            }
        }

        return typeArguments.Any(static argument => argument is null) ? null : typeArguments;
    }

    /// <summary>
    /// Collects the extension methods whose receiver belongs to the Go METHOD SET of element type
    /// <paramref name="valueElement"/>, viewed as a pointer (<c>*X</c>) or as a value (<c>X</c>).
    /// </summary>
    /// <param name="valueElement">Go element type, i.e. the pointee of a receiver box or the value's own type.</param>
    /// <param name="valueIsPointer"><c>true</c> for the <c>*X</c> method set (value AND pointer receivers); <c>false</c> for <c>X</c>'s (value receivers only).</param>
    /// <returns>Candidate receiver methods, in no particular order.</returns>
    /// <remarks>
    /// This is the ONE place Go's value-vs-pointer receiver rule is applied at run time. Both the
    /// structural probe (<see cref="StructurallyImplements"/>) and the duck-typing shell binder
    /// (<see cref="AdapterBinder"/>) resolve through it, so a shell can never bind a method the probe
    /// would not have counted — the two would otherwise be free to disagree about a method set, and a
    /// value-sourced shell that picked up a pointer-receiver method would make an assertion Go REJECTS
    /// succeed. Deliberately keyed on the element + pointer-ness rather than on the concrete value type
    /// so no caller has to construct a <c>ж&lt;X&gt;</c> <see cref="Type"/> just to ask the question.
    /// </remarks>
    internal static List<MethodInfo> GetGoMethodSetCandidates(Type valueElement, bool valueIsPointer)
    {
        return s_goMethodSetCandidates.GetOrAdd((valueElement, valueIsPointer), static key => CollectGoMethodSetCandidates(key.element, key.isPointer, null));
    }

    /// <summary>
    /// The candidates of <see cref="GetGoMethodSetCandidates"/>, uncached, read from <paramref name="source"/>, or, when
    /// it is <c>null</c>, from the hosts of the homes <paramref name="valueElement"/> can match: a receiver element
    /// matches only if it is the element, shares its generic definition, or is assignable from it
    /// (ReceiverElementMatches), and <see cref="ExtensionHomesOf"/> holds the home of every such receiver.
    /// </summary>
    internal static List<MethodInfo> CollectGoMethodSetCandidates(Type valueElement, bool valueIsPointer, IReadOnlyList<(MethodInfo, Type)>? source)
    {
        IReadOnlyList<(MethodInfo method, Type receiver)> allExtensionMethods = source ?? GetExtensionMethodsFor(valueElement);
        List<MethodInfo> candidates = [];

        foreach ((MethodInfo method, Type receiver) in allExtensionMethods)
        {
            Type receiverType = receiver.IsByRef ? receiver.GetElementType()! : receiver;
            ResolveReceiverElement(receiverType, out Type receiverElement, out bool receiverIsPointer);

            // The receiver match first: it is a type comparison, and the pointer-receiver rule below reads custom
            // attributes, which cost far more (under Native AOT each read decodes reflection metadata). Both are
            // pure filters, so their order changes only how many methods pay the attribute reads: those of the
            // asked type, not every method of every scanned package.
            if (!ReceiverElementMatches(receiverElement, valueElement))
                continue;

            // An M:N twin (`Mꞏtwin`) is never a Go method, so it is never a candidate: reflect's NumMethod / Method(i),
            // fmt's method checks and the interface probe and binder all read this list (IsTwinMember).
            if (IsTwinMember(method))
                continue;

            // Pointer-receiver methods are NOT part of a plain value's method set (Go semantics).
            // A pointer receiver appears in TWO emitted shapes: the RecvGenerator's ж<X> overload
            // (receiverIsPointer above) and the original `this ref X` extension — the byref strip on
            // the line above erases the latter's pointer-ness, so ask the receiver itself
            // (IsPointerSetByRefReceiver). A `this ref X` receiver marked [GoCopyBound] is the third
            // shape, and it IS a value-set method: the forwarder of a pointer-receiver method
            // promoted through an embedded POINTER (bufio.ReadWriter's ReadString, through *Reader).
            // It stays in the set here and is bound through a COPY of the receiver (see
            // IsCopyBoundReceiver).
            if (!valueIsPointer && (receiverIsPointer || IsPointerSetByRefReceiver(method, receiver)))
                continue;

            // A VALUE method's ж<X> twin (go2cs-gen's `M(this ж<X> Ꮡv)`, which copies *v and calls `M(this X)`) is
            // the same Go method as its original, already a candidate of the *X set, and never a pointer receiver:
            // Go has one method per name. Only the original is a candidate, so the table, the probe and the binder
            // see one shape of it, and reflect's call through a nil *X raises Go's panicwrap as it did before the
            // twin existed.
            if (receiverIsPointer && !receiver.IsByRef && IsValueMethodTwin(method, receiverElement))
                continue;

            // A method of a Go GENERIC type is emitted as a generic extension method, and the scan
            // finds its OPEN definition (`String<K, V>(this Pair<K, V>)`). Every consumer of this
            // list binds what it is handed, and an open method binds nothing: reflect's CreateDelegate
            // threw, and the shell tiers missed. So it is closed HERE, once, over the value's own
            // type arguments (CloseGoMethod). One that cannot be closed stays open, as refused (IsRefusedGoMethod).
            if (method.ContainsGenericParameters)
            {
                // golib's own generic extension methods (`slice<T>(this in slice<T>)`) are plumbing,
                // never a Go method: golib is not a converted package.
                if (method.DeclaringType?.Assembly == typeof(TypeExtensions).Assembly)
                    continue;

                // A pointer-receiver method's `this ref X` original is closed through its ж<X> twin,
                // which is a candidate of its own. A copy-bound one is a VALUE-set method with no
                // twin, so it is closed itself.
                if (receiver.IsByRef && !IsCopyBoundReceiver(method, out _))
                    continue;

                // A Go method declares no type parameters of its own, so each of the emitted method's comes from
                // its receiver. One the receiver does not carry (the type-assertion forms `_<T>(this X)`) makes
                // the method something other than a Go method.
                if (!ReceiverCarriesEveryTypeParameter(method, receiverElement))
                    continue;

                candidates.Add(CloseGoMethod(method, receiverElement, receiverIsPointer, valueElement) ?? method);
                continue;
            }

            candidates.Add(method);
        }

        // A RUNTIME-MINTED struct carries its promoted methods as its OWN declared statics, not
        // as extension methods, so the scan above cannot see them: nothing writes an extension
        // method for a type that did not exist when the process started. GoStructSynthesis emits
        // them receiver-first (argument 0 is the struct), which is the same shape an extension
        // method has, so they drop into the candidate list unchanged.
        //
        // They belong HERE, in the candidate source, and not in the entries table alone. Both
        // GetGoMethodSetEntries and StructurallyImplements read this list — that is what the ONE
        // SOURCE RULE means — and a promotion added downstream in the table gave
        // reflect.Type.MethodByName the right answer while an interface assertion on the same
        // type still answered MISS. Measured, on TestStructOfEmbeddedIfaceMethodCall.
        if (valueElement.IsValueType && valueElement.IsDynamicType())
        {
            foreach (MethodInfo declared in valueElement.GetMethods(BindingFlags.Public | BindingFlags.Static | BindingFlags.DeclaredOnly))
            {
                ParameterInfo[] parameters = declared.GetParameters();

                if (parameters.Length > 0 && parameters[0].ParameterType == valueElement)
                    candidates.Add(declared);
            }
        }

        return candidates;
    }

    /// <summary>
    /// The EXPORTED methods in the Go method set of element type <paramref name="valueElement"/>,
    /// viewed as a pointer (<c>*X</c>, value- and pointer-receiver methods) or as a value (<c>X</c>,
    /// value-receiver only), in GO'S ORDER — sorted by method name — which is the order
    /// <c>reflect.Type.Method(i)</c> indexes.
    /// </summary>
    /// <param name="valueElement">Go element type, i.e. the pointee of a receiver box or the value's own type.</param>
    /// <param name="valueIsPointer"><c>true</c> for the <c>*X</c> method set; <c>false</c> for <c>X</c>'s.</param>
    /// <returns>The method table, ordered by Go method name.</returns>
    /// <remarks>
    /// Built over <see cref="GetGoMethodSetCandidates"/> — the SAME candidate source the structural
    /// probe and the shell binder resolve through — so a NumMethod gate, a Method(i) walk and the
    /// assert behind them can never disagree about a method set (encoding/json's <c>indirect()</c>
    /// only ATTEMPTS its Unmarshaler assert when <c>NumMethod() &gt; 0</c>; a count from any other
    /// source could answer 0 for a set the assert would bind, silently skipping every custom
    /// UnmarshalJSON). Candidates are DEDUPLICATED by projected Go name, because one Go
    /// pointer-receiver method reaches the registry in two emitted shapes (the RecvGenerator's
    /// <c>ж&lt;X&gt;</c> overload and the original <c>[GoRecv]</c> <c>this ref X</c> extension);
    /// the shape kept is the one a delegate can bind — a by-ref receiver cannot appear in a
    /// <c>Func&lt;&gt;</c>, and the generated <c>ж&lt;X&gt;</c> overload always exists beside it.
    /// Exported-ness is judged on the projected Go name (first rune uppercase), after the same
    /// leading collision-marker strip <see cref="GoMethodNameMatches"/> applies when matching.
    /// Ordering is ORDINAL on that projected name, which is Go's own method-table order (verified
    /// against <c>go run</c>: a promoted embedded method sorts in place, it is not appended).
    /// </remarks>
    internal static GoMethodSetEntry[] GetGoMethodSetEntries(Type valueElement, bool valueIsPointer)
    {
        return s_goMethodSetEntries.GetOrAdd((valueElement, valueIsPointer), static key =>
        {
            // A DEFINED POINTER type (`type PT *T`) has no methods in Go, nor does *PT: a method on it is an invalid
            // receiver, and it does not inherit T's. The extensions go2cs-gen writes for it (its deref alias DerefOrNull,
            // PointerTypeTemplate.DerefAlias) are not Go methods, so reflect, the assert and NumMethod see none.
            if (GoReflect.IsDefinedPointerType(key.element))
                return [];

            Dictionary<string, MethodInfo> byGoName = [];

            foreach (MethodInfo candidate in GetGoMethodSetCandidates(key.element, key.isPointer))
            {
                if (IsUniversalReceiver(candidate, key.element))
                    continue;

                string name = ProjectGoMethodName(candidate);

                if (Rune.DecodeFromUtf16(name, out Rune first, out _) != OperationStatus.Done || !Rune.IsUpper(first))
                    continue;

                if (!byGoName.TryGetValue(name, out MethodInfo? kept) || PrefersBindableShape(candidate, kept))
                    byGoName[name] = candidate;
            }

            return [.. byGoName.Select(pair => new GoMethodSetEntry(pair.Key, pair.Value) { RefusedOf = IsRefusedGoMethod(pair.Value) ? key.element : null })
                               .OrderBy(static entry => entry.GoName, StringComparer.Ordinal)];
        });
    }

    /// <summary>
    /// The methods of the INTERFACE type <paramref name="interfaceType"/> in Go's order (sorted by
    /// name) — <c>reflect.Type.Method(i)</c>'s table for an interface, which unlike a concrete
    /// type's includes the unexported methods (Go's interface contract).
    /// </summary>
    /// <param name="interfaceType">Interface type to tabulate.</param>
    /// <returns>The interface's method table, ordered by Go method name.</returns>
    internal static GoMethodSetEntry[] GetGoInterfaceMethodEntries(Type interfaceType)
    {
        return s_goInterfaceMethodEntries.GetOrAdd(interfaceType, static t =>
        {
            Dictionary<string, MethodInfo> byGoName = [];

            foreach (MethodInfo method in t.GetInterfaceMethods())
                byGoName[ProjectGoMethodName(method)] = method;

            return [.. byGoName.Select(static pair => new GoMethodSetEntry(pair.Key, pair.Value))
                               .OrderBy(static entry => entry.GoName, StringComparer.Ordinal)];
        });
    }

    /// <summary>
    /// Counts the EXPORTED methods in the Go method set of <paramref name="valueElement"/> — the
    /// answer <c>reflect.Type.NumMethod</c> gives for a concrete type. It is the SIZE of the table
    /// <see cref="GetGoMethodSetEntries"/> enumerates, never a second derivation (see this file's
    /// header: a count and an order derived separately are free to disagree).
    /// </summary>
    /// <param name="valueElement">Go element type, i.e. the pointee of a receiver box or the value's own type.</param>
    /// <param name="valueIsPointer"><c>true</c> to count the <c>*X</c> method set; <c>false</c> for <c>X</c>'s.</param>
    /// <returns>Number of exported methods in the method set.</returns>
    internal static int GoMethodSetCount(Type valueElement, bool valueIsPointer)
    {
        return GetGoMethodSetEntries(valueElement, valueIsPointer).Length;
    }

    // Projects an emitted receiver-method name to its GO method name — the leading collision-avoidance
    // marker stripped (see GoMethodNameMatches, which applies the same strip when matching).
    // A method the Go source names with a leading Δ carries that name in a [GoName] stamp instead.
    internal static string ProjectGoMethodName(MethodInfo method)
    {
        string emittedName = method.Name;

        return emittedName.Length > ShadowVarMarker.Length && emittedName.StartsWith(ShadowVarMarker, StringComparison.Ordinal)
            ? GoNameAttribute.GoNameOf(method, emittedName)
            : emittedName;
    }

    /// <summary>
    /// Whether <paramref name="method"/> is an M:N twin: a member that returns <see cref="GoTask"/> or
    /// <see cref="GoTask{T}"/>. A twin is never part of a Go method set as reflect, fmt or the interface checks see it
    /// (design decision, 2026-11-22, on a default-mode regression, 374fa1961b: RootedUsingCapture counted sync's hand-written
    /// <c>Lockꞏtwin</c> in <c>(*Mutex).NumMethod</c>).
    /// </summary>
    /// <remarks>
    /// Decided by the return TYPE, not by the name's <c>ꞏ</c>: no Go type converts to <see cref="GoTask"/>, so no
    /// converted Go method returns one, and every twin does, whoever wrote it. go2cs-gen's twins carry a stamp as well
    /// (<see cref="GoTwinOfAttribute"/> on a state machine, <see cref="GoParkForwarderAttribute"/> on a forwarder), but
    /// a hand-written twin carries neither (sync's <c>Lockꞏtwin</c>, time's <c>Sleepꞏtwin</c>), and the type read costs
    /// no custom-attribute decode under Native AOT.
    /// </remarks>
    internal static bool IsTwinMember(MethodInfo method)
    {
        Type result = method.ReturnType;
        return result == typeof(GoTask) || result.IsGenericType && result.GetGenericTypeDefinition() == typeof(GoTask<>);
    }

    // Whether `M(this ж<X>, …)` is the ж<X> twin of a VALUE method: its own class also declares `M(this X, …)` with the
    // same remaining parameters. Go forbids a value and a pointer method of one name on X, so such a pair is one Go
    // method in two shapes. A pointer method's twin pairs with a `this ref X` original instead and is not matched. A
    // generic pair is matched by the receiver's generic definition and the parameter count, as each method declares its
    // own type parameters.
    private static bool IsValueMethodTwin(MethodInfo method, Type receiverElement)
    {
        if (method.DeclaringType is not { } declaringType)
            return false;

        ParameterInfo[] parameters = method.GetParameters();

        foreach (MemberInfo member in declaringType.GetMember(method.Name, MemberTypes.Method, BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.Static))
        {
            if (member is not MethodInfo sibling || sibling == method || sibling.IsGenericMethodDefinition != method.IsGenericMethodDefinition)
                continue;

            ParameterInfo[] siblingParameters = sibling.GetParameters();

            if (siblingParameters.Length != parameters.Length || siblingParameters[0].ParameterType is not { IsByRef: false } siblingReceiver)
                continue;

            if (method.IsGenericMethodDefinition)
            {
                if (siblingReceiver.IsGenericType && receiverElement.IsGenericType &&
                    siblingReceiver.GetGenericTypeDefinition() == receiverElement.GetGenericTypeDefinition())
                    return true;

                continue;
            }

            if (siblingReceiver == receiverElement && siblingParameters.Skip(1).Select(static p => p.ParameterType).SequenceEqual(parameters.Skip(1).Select(static p => p.ParameterType)))
                return true;
        }

        return false;
    }

    // Of two emitted shapes of the SAME Go method, prefer the one a delegate can bind: a `this ref X`
    // receiver cannot be a Func<> parameter, while the RecvGenerator's ж<X> overload beside it can.
    private static bool PrefersBindableShape(MethodInfo candidate, MethodInfo kept)
    {
        return !candidate.GetParameters()[0].ParameterType.IsByRef && kept.GetParameters()[0].ParameterType.IsByRef;
    }

    // An extension method on `this object` is golib PLUMBING, never a Go method of a Go type: no Go
    // declaration can have `any` as its receiver. GetGoMethodSetCandidates admits them anyway, because
    // its assignability safety net (for promotion and base relationships) is satisfied by EVERY type
    // when the receiver is object — so `TypeExtensions.TryCastAsInteger(this object, out ulong)` was
    // reaching every type's method table, and reaching it NONDETERMINISTICALLY, since the candidate
    // scan is redone whenever a late assembly load clears the caches: the same binary reported
    // NumMethod 4 or 6 for the same type depending only on which assemblies had loaded by the first
    // read. That is filtered HERE rather than in the shared candidate source, whose admission rule the
    // duck-typing assert and the shell binder also resolve through — a Go METHOD SET is a stricter
    // question than "could this extension method dispatch on this value?".
    private static bool IsUniversalReceiver(MethodInfo candidate, Type valueElement)
    {
        if (valueElement == typeof(object))
            return false;

        Type receiver = candidate.GetParameters()[0].ParameterType;

        return (receiver.IsByRef ? receiver.GetElementType()! : receiver) == typeof(object);
    }

    // Splits a receiver type into its concrete element type and whether it is a pointer box ж<X>.
    // Fix W (B1 §3.1): the box test walks the base chain, so both the DECLARED receiver-parameter
    // feed (always exactly ж<X> — walk depth 0, unchanged) and a RUNTIME value-type feed (a
    // per-kind subclass under the split) answer the same isPointer — the :321 pointer-receiver
    // exclusion depends on it. @unsafe.Pointer is exempt and keeps its non-pointer route: it has
    // no method set, and reclassifying it would change which (empty) candidate arm it takes.
    internal static void ResolveReceiverElement(Type type, out Type element, out bool isPointer)
    {
        if (!typeof(IUnsafePointer).IsAssignableFrom(type) && GoReflect.TryBoxPointee(type, out Type? pointee))
        {
            element = pointee;
            isPointer = true;
        }
        else
        {
            element = type;
            isPointer = false;
        }
    }

    // Determines whether an extension method's receiver element belongs to the asserted value's method set.
    private static bool ReceiverElementMatches(Type receiverElement, Type valueElement)
    {
        if (receiverElement == valueElement)
            return true;

        // An open-generic receiver (a method on a Go generic type, receiver e.g. List<T>) matches a
        // constructed value of the same generic definition (List<int>).
        if (receiverElement.ContainsGenericParameters && receiverElement.IsGenericType &&
            valueElement.IsGenericType &&
            receiverElement.GetGenericTypeDefinition() == valueElement.GetGenericTypeDefinition())
            return true;

        // Safety net for promotion/embedding and base relationships — mirrors the assignability rule the
        // legacy value-type extension lookup used.
        return receiverElement.IsAssignableFrom(valueElement);
    }

    // Compares a duck-typed interface method against a candidate extension method by full signature.
    // The candidate's first parameter is the extension receiver; the interface method has none, and neither has a candidate
    // that is an interface's method too (receivers 0).
    private static bool SignaturesMatch(MethodInfo interfaceMethod, MethodInfo candidate, int receivers = 1)
    {
        if (!TypesEquivalent(interfaceMethod.ReturnType, candidate.ReturnType))
            return false;

        ParameterInfo[] interfaceParameters = interfaceMethod.GetParameters();
        ParameterInfo[] candidateParameters = candidate.GetParameters();

        if (interfaceParameters.Length != candidateParameters.Length - receivers)
            return false;

        for (int i = 0; i < interfaceParameters.Length; i++)
        {
            if (!TypesEquivalent(interfaceParameters[i].ParameterType, candidateParameters[i + receivers].ParameterType))
                return false;
        }

        return true;
    }

    // Type identity for signature comparison, disregarding by-ref decoration (ref/in/out parameters).
    private static bool TypesEquivalent(Type left, Type right)
    {
        if (left.IsByRef)
            left = left.GetElementType()!;

        if (right.IsByRef)
            right = right.GetElementType()!;

        return left == right;
    }

    /// <summary>
    /// Returns all method names defined in an interface type, including those inherited from other interfaces.
    /// </summary>
    /// <param name="interfaceType">The interface type to examine. Must be an interface.</param>
    /// <returns>A collection of method names defined in the interface and its base interfaces.</returns>
    /// <exception cref="ArgumentException">Thrown when the provided type is not an interface.</exception>
    public static ImmutableHashSet<string> GetInterfaceMethodNames(this Type interfaceType)
    {
        return s_interfaceMethodNames.GetOrAdd(interfaceType, _ => [..interfaceType.GetInterfaceMethods().Select(info => info.Name)]);
    }

    /// <summary>
    /// Returns detailed information about methods defined in an interface type, including those inherited from other interfaces.
    /// </summary>
    /// <param name="interfaceType">The interface type to examine. Must be an interface.</param>
    /// <returns>A collection of MethodInfo objects for methods defined in the interface and its base interfaces.</returns>
    /// <exception cref="ArgumentException">Thrown when the provided type is not an interface.</exception>
    /// <exception cref="PanicException">
    /// A method of the interface is not there: trimming removed it. An interface without methods is one that every type
    /// implements, so an assertion to it would answer true for a value that has none of them. The generated shell attribute
    /// lists the names (<see cref="GoInterfaceShellAttribute.MethodNames"/>). An interface that has none is empty in Go, a
    /// constraint, or no converted interface.
    /// </exception>
    public static IEnumerable<MethodInfo> GetInterfaceMethods(this Type interfaceType)
    {
        IEnumerable<MethodInfo> methods = interfaceType == MethodsWithheldForTest ? [] : ReportedInterfaceMethods(interfaceType);

        if (AdapterBinder.ShellSpec(interfaceType) is { } spec)
        {
            foreach (string name in spec.MethodNames)
            {
                if (!methods.Any(method => method.Name == name))
                {
                    throw builtin.panic($"go2cs: cannot read method {name} of interface {interfaceType}: it was removed by trimming. " +
                        "Publish with TrimMode=partial, or keep the assembly that declares the interface whole (TrimmerRootAssembly)");
                }
            }
        }

        return methods;
    }

    /// <summary>
    /// TEST SEAM: an interface whose methods are reported as absent, the way a trimmed one's are. Null in every program;
    /// GolibTests sets it for the length of one arm (the assembly runs serially).
    /// </summary>
    internal static Type? MethodsWithheldForTest;

    private static IEnumerable<MethodInfo> ReportedInterfaceMethods(Type interfaceType)
    {
        // Verify the type is an interface
        if (!interfaceType.IsInterface)
            throw new ArgumentException($"The type '{interfaceType.FullName}' is not an interface.", nameof(interfaceType));

        // Get all methods directly defined on this interface. An M:N twin member (the opt-in `GoTwinsIface=default`
        // shape writes `Mꞏtwin` onto the interface itself) is never a Go method (IsTwinMember): the probe would demand
        // it of every dynamic value, and reflect would count it.
        MethodInfo[] methods = interfaceType.GetMethods(BindingFlags.Public | BindingFlags.Instance);

        if (methods.Any(IsTwinMember))
            methods = [.. methods.Where(method => !IsTwinMember(method))];

        // Get all base interfaces
        Type[] baseInterfaces = interfaceType.GetInterfaces();

        // If there are no base interfaces, return just the direct methods
        if (baseInterfaces.Length == 0)
            return methods;

        // Otherwise, combine the direct methods with inherited methods
        HashSet<MethodInfo> allMethods = [..methods];

        // Add methods from all base interfaces. The explicit BindingFlags MUST match the direct-member
        // call above, and the reason is that reflection's DEFAULT flags include STATICS: golib's
        // hand-written core interfaces expose static duck-typing conversion helpers (`error.As<T>`,
        // `fmt.Stringer.As<T>`), which are not part of any Go method set. Collect those and
        // StructurallyImplements demands a static `As` from the dynamic value's Go METHOD SET — which
        // no Go type can ever satisfy — so every interface that EMBEDS such a base probes FALSE.
        // Measured when that happened: an anonymous `interface{ error; Temporary() bool }` (net.Error's
        // shape) asserted against a *tempErr that plainly has both methods answered MISS.
        foreach (Type baseInterface in baseInterfaces)
        {
            MethodInfo[] baseMethods = baseInterface.GetMethods(BindingFlags.Public | BindingFlags.Instance);

            foreach (MethodInfo method in baseMethods)
            {
                if (!IsTwinMember(method))
                    allMethods.Add(method);
            }
        }

        return allMethods;
    }

    /// <summary>
    /// Gets the names of all fields in a struct type. Nothing here calls it: it stays for assemblies compiled against an
    /// earlier go.lib.
    /// </summary>
    /// <param name="valueType">Struct type to search.</param>
    /// <returns>Names of all fields in the struct type.</returns>
    /// <exception cref="ArgumentException">Thrown when the provided type is not a value type.</exception>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static ImmutableHashSet<string> GetStructFieldNames(this Type valueType)
    {
        if (!valueType.IsValueType)
            throw new ArgumentException($"Type '{valueType.FullName}' is not a value type.", nameof(valueType));

        FieldInfo[] fields = valueType.GetFields(BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.Instance | BindingFlags.DeclaredOnly);

        return [..fields.Select(field => field.Name)];
    }

    /// <summary>
    /// Names the first method of <paramref name="interfaceType"/> that a value of <paramref name="valueType"/>
    /// does not carry, in Go's method order: <c>itabInit</c>'s <c>missingMethod</c>, the name a failed
    /// <c>x.(I)</c> reports ("... is not I: missing method M").
    /// </summary>
    /// <param name="valueType">Dynamic type of the value, a pointer box <c>ж&lt;X&gt;</c> for a pointer.</param>
    /// <param name="interfaceType">Interface type asserted to.</param>
    /// <returns>The Go name of the first missing method, or empty when <paramref name="valueType"/> carries every one.</returns>
    /// <remarks>
    /// The decision is <see cref="StructurallyImplements"/>'s, method by method: a method counts as carried only
    /// when a candidate in the value's Go method set has its name AND signature (and, for an unexported one, its
    /// package). Go sorts an interface's methods exported first, then by name, and names the first one its walk
    /// fails to find, so every unsatisfied method is collected and the least in that order is returned.
    /// </remarks>
    public static string FirstMissingMethod(this Type valueType, Type interfaceType)
    {
        ResolveReceiverElement(valueType, out Type valueElement, out bool valueIsPointer);

        List<MethodInfo> candidates = GetGoMethodSetCandidates(valueElement, valueIsPointer);
        string first = "";
        MethodInfo? refused = null; // a refused method is there by name, so it is not the missing one

        foreach (MethodInfo interfaceMethod in interfaceType.GetInterfaceMethods())
        {
            if (Satisfies(interfaceMethod, candidates, false, ref refused) || Satisfies(interfaceMethod, candidates, true, ref refused))
                continue;

            string name = ProjectGoMethodName(interfaceMethod);

            if (first.Length == 0 || CompareGoMethodOrder(name, first) < 0)
                first = name;
        }

        return first;
    }

    // cmd/compile's Sym.Less for method names: exported before unexported, then by name.
    private static int CompareGoMethodOrder(string left, string right)
    {
        bool leftExported = char.IsUpper(left[0]);
        bool rightExported = char.IsUpper(right[0]);

        return leftExported != rightExported ? (leftExported ? -1 : 1) : string.CompareOrdinal(left, right);
    }
}
