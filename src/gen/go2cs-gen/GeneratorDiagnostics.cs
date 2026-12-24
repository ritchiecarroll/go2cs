// GeneratorDiagnostics.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.CodeAnalysis;
using static go2cs.Symbols;

namespace go2cs;

/// <summary>
/// The go2cs-gen diagnostic REGISTRY: every <see cref="DiagnosticDescriptor"/> the generators and the analyzer
/// report is declared here and nowhere else, so one file lists every GO2CS0xxx code the C# build can raise.
/// </summary>
/// <remarks>
/// <para>
/// Codes are ranged by side: GO2CS0xxx is go2cs-gen's (a diagnostic in the C# build); GO2CS1xxx and GO2CS2xxx are
/// the converter's, declared in src/go2cs/diagnosticOutput.go; GO2CS3xxx is the build's, raised by go2cs's MSBuild
/// targets and declared in src/core/golib/buildTransitive/go.lib.targets. Every code has one row in docs/DiagnosticCodes.md,
/// and the repoguard test TestGo2csDiagnosticCodeRegistry fails by name on a code used but not registered here,
/// a code registered twice, a code outside 0001-0999, or a code without its documentation row.
/// </para>
/// <para>
/// A generator reports a record or declaration it cannot use in place of THROWING: a source generator that
/// throws contributes nothing, so every other record in the compilation went with the bad one. One record
/// costs its own output only. The severity is decided by what a skipped record can leave behind. A WARNING
/// where the omission can only fail later and loudly (a missing conversion operator does not compile at its
/// use site), or where nothing was owed (a record for an empty interface). An ERROR where the build could
/// otherwise go green with members missing at run time (a type's generated members, an adapter reached only
/// dynamically): the error keeps the build red, at the record, without erasing everything else.
/// </para>
/// <para>
/// RS2008 asks for analyzer release-tracking files; go2cs-gen ships with the converter and keeps none.
/// </para>
/// </remarks>
internal static class GeneratorDiagnostics
{
#pragma warning disable RS2008
    // The premise the uniqueness of StructTypeTemplate's two forwarder class names rests on (XpkgClassName,
    // PromotedHostClassName), checked where it could fail: a package stem holding `ᴛ` makes the stem boundary
    // ambiguous (stem `aᴛb` + struct `c` and stem `a` + struct `bᴛc` name one class), and the collision would
    // otherwise surface as a bare CS0101 on a generated class with nothing pointing here. No Go package in the
    // corpus has such a stem.
    public static readonly DiagnosticDescriptor XpkgStemMarker = new(
        id: "GO2CS0001",
        title: "Package class stem contains the lifted-name marker",
        messageFormat: "Package class stem '{0}' contains '" + TempVarMarker + "': the forwarder class '{1}' may collide with another struct's (CS0101)",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    public static readonly DiagnosticDescriptor MalformedRecord = new(
        id: "GO2CS0002",
        title: "Unusable go2cs-gen record",
        messageFormat: "Skipped {0}: {1}; nothing is generated for it",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    public static readonly DiagnosticDescriptor UngeneratableRecord = new(
        id: "GO2CS0003",
        title: "go2cs-gen record cannot be generated",
        messageFormat: "{0} cannot be generated: {1}",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // StringLiteralBindingAnalyzer's one rule: a C# string literal in converted code that binds where Go's
    // string would not (the A1-A3 shapes in that analyzer's remarks).
    public static readonly DiagnosticDescriptor StringLiteralBindsWrongType = new(
        id: "GO2CS0004",
        title: "A C# string literal binds a type Go's string is not",
        messageFormat: "The C# string literal {0} binds {1}; converted code must pass a Go string (go.@string) here",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // LiteralInterceptorGenerator's refusal: a bare C# string literal reaches an object slot of a call the generator
    // cannot intercept, so the callee would see System.String. The converter emits a bare literal in an any slot only
    // where the call is interceptable; this names any other, with the reason.
    public static readonly DiagnosticDescriptor LiteralNotIntercepted = new(
        id: "GO2CS0005",
        title: "A C# string literal in an any slot cannot be intercepted",
        messageFormat: "The C# string literal {0} reaches the any slot of '{1}', and the call cannot be intercepted: {2}",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // LiteralInterceptorGenerator's binding guard: Go has one callee per call, but a C# method group can hold another
    // member whose parameter captures a bare literal (it prefers go.@string to object), so the call would no longer
    // reach the Go function's any slot.
    public static readonly DiagnosticDescriptor LiteralOverloadDrift = new(
        id: "GO2CS0006",
        title: "An overload captures a C# string literal meant for an any slot",
        messageFormat: "The C# string literal {0} binds '{1}', while '{2}' takes it in an any slot; an overload beside the converted callee has captured the call",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // GO2CS0007, StackAppendBufferAnalyzer: golib's stack-append overload, append(in stackAppend<T>, ...), sets the
    // buffer's used flag through the reference `in` passes. That is the caller's own flag only when the argument IS a
    // plain local of the calling method or lambda that no lambda captures; any other argument (a field, a new object,
    // a captured or foreach local) would set a copy's flag and let a second empty append take the buffer again.
    public static readonly DiagnosticDescriptor StackAppendBufferNotALocal = new(
        id: "GO2CS0007",
        title: "A stack-append buffer must be a plain local of the calling method or lambda",
        messageFormat: "The stack-append buffer argument '{0}' is {1}; it must be a plain local declared in the calling method or lambda and captured by no lambda, so that the used flag the call sets is that frame's",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // ImplicitConvGenerator's refusal of a record whose operator would return a box from a value, read after Inverted:
    // <T, ж<T>>, <T, ж<U>>, or <ж<T>, T>(Inverted = true). Go has no implicit conversion from a value to a pointer,
    // so such a record means the converter put a value where Go passes a pointer. The operator it used to generate
    // boxed a COPY: the site compiled, and a write through the box never reached the original (runtime's runqput
    // stored a copy of the caller's g in runnext).
    public static readonly DiagnosticDescriptor ValueToBoxConversion = new(
        id: "GO2CS0008",
        title: "An implicit conversion record returns a box from a value",
        messageFormat: "{0} converts the value '{1}' to the box '{2}': Go never converts a value to a pointer implicitly, so the converter placed a value where Go passes a pointer; no operator is generated, because it would box a copy",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // LazyHolderGenerator writes a lazy var's accessor from its [GoLazy] holder, so the holder must say unambiguously
    // which field is the var: exactly one static field, named for the holder (lazyᴛX holds X). Anything else would leave
    // the var without its accessor, and a use site would fail far from the cause, or an unused var would vanish silently.
    public static readonly DiagnosticDescriptor MalformedLazyHolder = new(
        id: "GO2CS0009",
        title: "A [GoLazy] holder does not hold exactly one static field named for it",
        messageFormat: "The [GoLazy] holder '{0}' must hold exactly one static field named '{1}' (or its box, 'Ꮡ{1}'): {2}; no accessor is generated for it",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // BoundedGoroutineInterceptorGenerator starts a recorded go statement on the bounded stack reservation by
    // intercepting the goǃ call at the record's position. A record that lands on no such call, or on one the generator
    // cannot forward to the GoStack-marked rung, is stale or wrong: skipping it would start a goroutine the converter
    // proved bounded on the default reservation, and a stale record moved onto another statement would start an unproved
    // goroutine on the small one, whose overflow cannot be caught. So the build fails at the record instead.
    public static readonly DiagnosticDescriptor BoundedGoroutineRecordMismatch = new(
        id: "GO2CS0010",
        title: "A [GoBoundedGoroutine] record does not land on a call of an unmarked goǃ rung",
        messageFormat: "The [GoBoundedGoroutine] record {0}:{1}:{2} {3}; re-convert the package so its records match its source",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // RefusalDowngradedAnalyzer reports each [GoRefusalDowngraded] record the converter wrote under -warn: the package
    // converted although it holds a refused site, which panics with the refusal text when reached. A warning, in every
    // build, so a project that is never converted again still shows that it carries a known-broken path.
    public static readonly DiagnosticDescriptor RefusalDowngraded = new(
        id: "GO2CS0011",
        title: "The assembly was converted with a converter refusal downgraded to a warning (-warn)",
        messageFormat: "Converted with -warn {0}: the refused site {1} panics when reached: {2}",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true,
        customTags: [WellKnownDiagnosticTags.CompilationEnd]);

    // GO2CS0012, MethodLimitAnalyzer: CoreCLR's method-table builder refuses a type that needs more than 65,525 slots
    // (MAX_SLOT_INDEX, methodtablebuilder.h; 65,521 methods on a static class, measured) or declares more than
    // 65,524 methods (measured), and the refusal is a TypeLoadException at the first use of the type, in a program
    // that built clean. A package class holds every function and method of its Go package, so the generator's own
    // additions can cross the limit where the Go package does not: one package class held 107,835 promoted-method
    // forwarders before each struct's went to a class of its own (StructTypeTemplate). The build fails at the type
    // instead.
    public static readonly DiagnosticDescriptor TooManyMethods = new(
        id: "GO2CS0012",
        title: "A type declares more methods than the runtime loads",
        messageFormat: "The type '{0}' declares {1} methods; the runtime can load at most {2} on it, so the first use of this type would throw TypeLoadException",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // GO2CS0013, MethodHolderNameAnalyzer: the methods of a Go type are extension methods of a class of their own,
    // marked [GoMethodHost], beside the package class. A method body reads its package's names by their simple names,
    // and in that class they arrive through `using static`, which C# reads after the class's own members, after the
    // types of the enclosing namespace, and merged with go.builtin's members. So a simple name the package declares can
    // bind a method of the holder, a builtin or a namespace type instead, and the file's alias of the package can bind a
    // local of the same name: some of those compile and run the other member (measured: a call of a package function
    // ran the holder's method of that name). The converter qualifies such a name by rule; the build fails where one
    // is not qualified, in converted and hand-written holders alike.
    public static readonly DiagnosticDescriptor HolderNameBindsElsewhere = new(
        id: "GO2CS0013",
        title: "A name in a method-holder class binds another member than the package's",
        messageFormat: "'{0}' binds {1} in the method-holder class '{2}', and the package class '{3}' declares '{4}': write '{3}.{4}' for the package's member, or {5}",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // GO2CS0014, TwinGenerator (M:N, experimental: the N3 design's must-fix 3, DESIGN-mn-func-values.md 10.4): under the propagating
    // caller rule a function that calls through a func value is twinned, so its call can await a pair's twin. A function
    // the generator REFUSES a twin (a by-ref or ref-like parameter, unsafe, an iterator, ...) keeps calling the plain
    // delegate, so a func value that can park blocks its carrier there. Reported once per function, not per call.
    public static readonly DiagnosticDescriptor RefusedFuncValueCaller = new(
        id: "GO2CS0014",
        title: "A function refused a twin calls through a func value",
        messageFormat: "'{0}' calls through a func value but gets no twin ({1}): a func value that can park runs plain here and blocks a scheduler thread",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    // GO2CS0015, TwinGenerator (M:N, experimental: the LOUD fallback: the A3 decision of 2026-11-12; severity by the owner,
    // docs/phase4/FREEZE-mn-surface.md 2026-11-13): a go statement the generator does not launch as a twin, where its goroutine could
    // park, keeps its plain launch on a thread. A WARNING by default; WarningsAsErrors (or an .editorconfig severity) on
    // this code is the opt-in that makes it an error. Reported once per go statement, naming the reason.
    public static readonly DiagnosticDescriptor PlainGoLaunch = new(
        id: "GO2CS0015",
        title: "A go statement launches its goroutine plain",
        messageFormat: "A go statement in '{0}' launches its goroutine plain ({1}): a goroutine that parks there blocks a thread",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    // GO2CS0016, GoFrameRuleGenerator (M:N item 8; DATA-mn-spike-2.md 9.8 and 10.6): GoFrame is a plain struct, so the
    // compiler no longer refuses a frame that escapes, and a copied frame runs its deferred calls twice or loses them.
    // Reported from a SOURCE GENERATOR, so it runs where analyzers are switched off, and NotConfigurable, so no severity
    // setting, NoWarn or pragma turns it off.
    public static readonly DiagnosticDescriptor GoFrameEscapes = new(
        id: "GO2CS0016",
        title: "A GoFrame is copied, stored or captured",
        messageFormat: "{0}: a GoFrame may only be a local initialised to default, a ref parameter or ref argument, or the receiver of its own members, since a copy runs the frame's deferred calls twice or loses them",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true,
        customTags: WellKnownDiagnosticTags.NotConfigurable);

    // GO2CS0017, TwinGenerator (M:N, 7a: DESIGN-mn-twin-set.md sections 8 and 12.1): in an assembly built with twins,
    // every public member of its converted code is twinned, forwarded, or excluded by E1. Any other member would ship
    // without a twin, and adding one later changes the surface, so the build stops and names it with the reason.
    public static readonly DiagnosticDescriptor TwinSetGap = new(
        id: "GO2CS0017",
        title: "A public member of a package built with twins has no twin",
        messageFormat: "'{0}' is public in a package built with twins but gets neither a twin nor a forwarder ({1})",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // GO2CS0018, TwinGenerator (M:N, 7a: DESIGN-mn-twin-set.md O2): a package built with twins ships the whole twin set,
    // built one way. A switch that selects part of the set, or a measurement arm's control, is refused in such a build.
    public static readonly DiagnosticDescriptor PartialTwinSet = new(
        id: "GO2CS0018",
        title: "A partial twin set is selected in a package built with twins",
        messageFormat: "'{0}' changes the twin set; a package built with twins ships the whole set, built one way. Remove '{0}', or set GoTwinsArm=true to allow it in a build that you do not ship.",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // GO2CS0019, TwinGenerator (M:N, N1: DESIGN-mn-nopark.md 3.1 and 4.7): an entry of GoTwinsWeak,
    // GoTwinsCut or go2cs-gen's stdlib table that does nothing in this build, on one of four arms: it names no member, it
    // names no such call site, or it is dead (a cut whose callee no longer parks, a weak member whose own twin cannot
    // park). A warning; the stdlib table's GenTests row reads it as an error, so the table cannot rot.
    public static readonly DiagnosticDescriptor StaleParkEntry = new(
        id: "GO2CS0019",
        title: "A weak-member or cut-site entry does nothing",
        messageFormat: "'{0}' ({1}) does nothing: {2}",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    // GO2CS0020, TwinGenerator (the func-value fix: a design decision of 2026-11-21,
    // commit b8de4a762c): in a package built with twins, a call through a func value whose
    // shape the pair test cannot reach (a call's result, a conditional access, a parenthesized or converted value, a
    // signature with no twin delegate type, else the expression's syntax kind) runs the
    // plain delegate, so a stored function that parks holds its carrier there, with nothing else to say so. A WARNING
    // by default, as GO2CS0014 and GO2CS0015; WarningsAsErrors makes it an error. Reported once per function, naming the
    // first such shape and how many calls there are.
    public static readonly DiagnosticDescriptor UncoveredFuncValueCall = new(
        id: "GO2CS0020",
        title: "A call through a func value cannot be tested for a twin",
        messageFormat: "'{0}' calls a func value the twin generator cannot test for a pair ({1}; {2} such call(s)): if the stored function parks, the call blocks a scheduler thread",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    // GO2CS0021, TwinGenerator (M:N, row 7 piece 1: DATA-mn-row7-hosts.md, decision (B)): a twin is written into
    // its host reopened as `partial`, so a member that PARKS in a host that is not partial gets no twin, and every twin
    // that calls it holds its carrier for the call. The hosts with parkers were made partial; this names any that is not.
    public static readonly DiagnosticDescriptor ParkingHostNotPartial = new(
        id: "GO2CS0021",
        title: "A member that parks sits in a host that is not partial",
        messageFormat: "'{0}' parks but gets no twin: its host '{1}' is not partial; declare '{1}' partial",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);

    // GO2CS0022, InternalPackageAnalyzer: Go lets only code at or below an internal or vendored package's root import
    // it, and .NET has no such rule, so the converted package stays public and is marked ([GoInternalRoot]) instead.
    // Hand-written C# that names one of its types from outside the root is warned on, once per file and package, at
    // the first naming use. The ruled wording says what the package is owed: no compatibility promise, and a warning
    // that may become an error at a release whose notes say so.
    public static readonly DiagnosticDescriptor InternalPackageUse = new(
        id: "GO2CS0022",
        title: "Hand-written C# names a type of a Go internal or vendored package from outside its root",
        messageFormat: "'{0}' is in Go package '{1}', which only Go code under {2} may import. Go internal and vendored packages are not covered by any compatibility promise; this warning may become an error.",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Warning,
        isEnabledByDefault: true);

    // GO2CS0023, TypeGenerator: a hand-written [GoType] declaration outside a *_package class. The generator completes a
    // type by reopening <name>_package in its namespace, which for a declaration anywhere else is another type, so the
    // declared one kept no generated member: an interface got no run-time shells and every assertion to it answered false.
    // An ERROR, by the rule above: the build would go green with members missing at run time. A struct with no fields and a
    // type with a definition run there as plain values, so for those it is reported as a WARNING
    // (TypeGenerator.LosesMembersOutsidePackageClass). Converted code always declares its types in the package class, so this
    // names hand-written code only.
    public static readonly DiagnosticDescriptor GoTypeOutsidePackageClass = new(
        id: "GO2CS0023",
        title: "A [GoType] declaration stands outside a *_package class",
        messageFormat: "'{0}' is marked [GoType] but does not stand directly in a class whose name ends in '_package', itself directly in a namespace, so what go2cs-gen writes for it goes to another type (a type assertion to such an interface reads false); move it into such a class, for example my_package",
        category: "go2cs-gen",
        defaultSeverity: DiagnosticSeverity.Error,
        isEnabledByDefault: true);
#pragma warning restore RS2008
}
