// InterfaceImplTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using System.Text;
using System.Text.RegularExpressions;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates.InterfaceImpl;

internal class InterfaceImplTemplate : TemplateBase
{
    // Template Parameters
    public required string StructName;
    public required string InterfaceName;

    // The name of the struct FIELD that embeds InterfaceName, when it differs from the interface's
    // simple name; null derives it from the name as before.
    //
    // The embed field is normally named after its interface type, so dropping the Δ collision prefix
    // is enough. A FUNCTION-LOCAL interface lift breaks that: the converter renames the TYPE to
    // `<Func>_<name>` while the field keeps `<name>`, so reflect's
    // `func TestCallPanic() { type T1 interface{…}; type T2 struct { T1 } }` emits field `T1` of type
    // `TestCallPanic_T1` and the derived name addresses nothing — CS1061 on every promoted twin,
    // CS0120 behind it. A name is the wrong oracle for a lifted type, so ImplementGenerator resolves
    // this where the SYMBOLS are and hands the answer down, exactly as it already does for
    // StructIsPublic / InterfaceIsPublic.
    public string? EmbedFieldName;

    // The embed field the promoted/forwarding bodies address: the resolved name when the generator
    // supplied one, else the interface's simple name with its Δ collision prefix and type arguments dropped
    // (Go names an embedded generic interface field without its type arguments).
    // Without its Δ the name can be a C# keyword: a Go type `bool` is `Δbool`, and the field that embeds it is `@bool`.
    private string EmbedField => EmbedFieldName ?? EscapeCsKeyword(GetSimpleName(OpenInterfaceName, dropCollisionPrefix: true));

    // The interface's name without its argument list: the last dot of `Getter<global::go.@string>` is inside the list.
    private string OpenInterfaceName => StripGenericTypeArguments(InterfaceName);

    public required bool Promoted;

    // The interface's full name when the struct promotes ANOTHER interface of the same simple name, which would name
    // the class of promoted methods alike (PromotedTwinsClass); otherwise empty.
    public string PromotedNameQualifier = "";

    // The promoted interface is embedded BELOW a struct embed (`Wrapper{inner}` over `inner{Addrer}`), not as a field of
    // the struct itself. The converter writes a call through a pointer to such a struct as a method call on the box,
    // `w.LocalAddr()`, where a depth-1 embed's is spelled through its field (`(~s).Addrer.LocalAddr()`), so each promoted
    // method also gets its `ж<S>` form below (PointerFormMethods).
    public bool PromotedThroughStructEmbed;

    // The methods the struct's method holders already declare (the converter's own Go method set entries): a method
    // there has its forms already, and a second `ж<S>` form beside the holder's would make every box call ambiguous
    // (CS0121). The names of the methods that an embed on the way has itself are here too: a type defined over a struct
    // with an embedded interface (`type F lib.Wrap`) has them by the converter's forwarders, and the type generator
    // promotes them (ImplementGenerator.SelectsMethodBelow).
    public HashSet<string> HolderDeclaredMethods = [];

    // A GENERIC struct's type-parameter names (`T, U`, no brackets) and its constraint clause. The
    // partial above may omit both (it extends the open definition, which carries them), but a promoted
    // twin is a free extension METHOD over that definition: it must declare the parameters itself, and
    // repeat the constraints the struct's own declaration places on them (CS0246 on `T` without the
    // first, CS0314 under a constrained parameter without the second).
    public string StructTypeParameters = "";
    public string StructConstraintClause = "";

    // The bodies of the struct's own marked methods, which a member calls past the forwarder (MarkedMethodBodies).
    public Dictionary<string, string> MarkedValueBodies = [];

    public required HashSet<string> Overrides;
    public required List<MethodInfo> Methods;

    // The methods a promoted interface's method set entries are written for: Methods, and those another pair's partial has
    // the member of. Null for Methods alone.
    public List<MethodInfo>? PromotedMethods;

    // The struct's own non-method member names (its fields): a promoted member of one of these names is
    // implemented EXPLICITLY, because an implicit member beside the field is CS0102 (otel's autoSpan).
    public HashSet<string> ShadowedMemberNames = [];

    // For each shadowed name, the embedded interface field that carries the method: an explicit member this partial
    // emits for it forwards there, since `this.<name>` binds the struct's own field.
    public Dictionary<string, string> ShadowedMemberForwards = [];

    // Single embedded-pointer hop property (`Type` for rtype's `*abi.Type`): an interface member
    // with no direct struct method forwards through it (`this.Type.Value.M()`), matching the
    // converter's syntax-resolved promotion at Go call sites. Null when no (single) hop exists.
    public string? EmbedHop;

    // Hop-target methods that are direct-ж primaries (extensions on ж<X> with no ref twin) bind
    // the box field itself — `this.File.Read(p)`; deref'ing first strands the receiver (CS1929).
    public HashSet<string> EmbedHopBoxMethods = [];

    // With MIXED depth-1 embed kinds (go-redis's `Client { *baseClient; cmdable; hooks }`) the hop
    // takes only the members it provides — the same gate the pointer adapter applies. A member outside
    // it (Ping, from the func-type embed `cmdable`) promotes from another embed, so it falls through to
    // the arms below exactly as with no pointer embed; through the hop it bound nothing (CS1929). Null
    // when the pointer embed is the only depth-1 embed, which keeps the unconditional hop.
    public HashSet<string>? EmbedHopMemberNames;

    // The members Go selects through another embed than EmbedHop (ImplementGenerator.GoSelectedEmbed): the hop does not
    // take them, and the arms below it do.
    public HashSet<string> EmbedHopExcluded = [];

    // Methods declared on a VALUE-embedded field of the hop type with a POINTER receiver bind a
    // projected field box — `this.TCPConn.of(TCPConn.Ꮡconn).Read(p)` (net CS1929 x2); the map
    // carries the `.of(…)` suffix per method name.
    public Dictionary<string, string>? EmbedHopDeepPaths;

    // With SEVERAL embedded pointers there is no single hop to name, so the receiver is decided per
    // member: each routes to the UNIQUE embed declaring it (`this.PipeReader.Read(p)`), Go's depth-1
    // promotion rule. Empty for one embed or none — that case keeps EmbedHop above.
    public Dictionary<string, string>? MultiEmbedHopPaths;

    // Single VALUE-embedded field (`addrPortUDPAddr struct { netip.AddrPort }`): an interface
    // member with no direct struct method promotes through it (`this.AddrPort.String()`).
    public string? ValueEmbedHop;

    // Beside that single value embed, members an embedded INTERFACE field declares at depth 1, keyed by member to
    // the field: Go promotes such a member from the interface field, not from the value embed, so the forward names
    // the field (`this.Writer.Write()`). ugorji's codec wraps a value failer beside an interface field
    // (`bytesExtWrapper struct { interfaceExtFailer; BytesExt }`); every member through the value embed was CS1929.
    public Dictionary<string, string>? ValueEmbedInterfaceFields;

    // Non-null when the value embed's type is FOREIGN (dotted) - the extension lives in another
    // namespace segment the file only aliases, so the forwarding calls the package-class static
    // directly: `global::go.net.netip_package.String(this.AddrPort)`.
    public string? ValueEmbedHopStaticClass;

    // The foreign value embed's promoted-method class and the names it holds, when its type has one: a method the
    // embed's type promotes from an embedded field of its own package is a member of that class, not of the package
    // class, so its static call names it (GoMethodHosts).
    public string? ValueEmbedHopPromotedClass;
    public HashSet<string>? ValueEmbedHopPromotedMethods;

    // The foreign value embed's method holders, by the name of each method they declare: the converter declares a
    // type's methods in the type's holder, beside the package class, so the static call of one names its holder.
    public Dictionary<string, string>? ValueEmbedHopHolderClasses;

    // The value-set methods of the foreign value embed whose static form takes it BY REF: one it promotes through a pointer
    // embed, `[GoCopyBound] Write(this ref ByPointer)`.
    public HashSet<string> ValueEmbedHopByRefMethods = [];

    // The members Go promotes through another package's exported struct over fields that package does not export, by
    // name, each with its value-embed path to that struct (ImplementGenerator.ForeignInstanceMemberPath): the member is
    // an instance member go2cs-gen wrote in that package, and nothing past the struct binds from here. lib's
    // `Handle struct{ holder }`, holder embedding the unexported interface decoderI: `struct{ lib.Handle }` satisfying
    // lib.Decoder calls `this.Handle.Decode()`, and `struct{ Outer }` over it `this.Outer.Handle.Decode()`.
    public Dictionary<string, string>? ForeignInstancePaths;

    // Both sides' effective accessibility, resolved by the GENERATOR from the SYMBOLS (see
    // ImplementGenerator.AdapterSidePublic / Common.EffectiveScopeIsPublic). The template cannot ask
    // that question itself — it holds only names — and a name is the wrong oracle for a lifted
    // function-local type, which is the very trap the twins below are `internal` to avoid.
    public bool StructIsPublic;
    public bool InterfaceIsPublic;

    // The promoted-method extension twins below are ALWAYS `internal`, and that is a decision,
    // not a default. The twin is reflective cargo only: the registry that builds the Go method
    // set discovers with BindingFlags.NonPublic, and no source-level call ever binds it — a
    // direct call always prefers the MEMBER the partial struct declares. So accessibility here
    // decides declaration form, never discoverability — and `internal` is the one form that can
    // never out-rank its own parameter type.
    //
    // The first cut scoped the twin to the struct via `DeclaredAccessibility == Public ||
    // GetScope(name) == "public"` — the adapterScope shape — and the name half is a trap this
    // repo has already paid for once (StructTypeTemplate's scope-follows-the-MEMBER note): a
    // FUNCTION-LOCAL type hoists to `<Func>_<name>`, whose leading case belongs to the enclosing
    // function. A test's local witness struct (`TestEncoderDecoder_r`, hoisted from `func
    // TestEncoderDecoder`) is declared `internal`, but the heuristic read the `T` and emitted a
    // `public` twin over it — CS0051, in every -tests host whose table-driven suite wraps an
    // embedded interface in a local type (encoding/hex, archive/zip, compress/flate,
    // net/rpc/jsonrpc). The behavioral corpus never produces that combination in a production
    // program, which is why 607 projects and the reflect canary compiled clean around it.

    public override string TemplateBody =>
        $$"""
             partial struct {{StructName}} : {{InterfaceName}}
             {
                 {{MethodsImplementation}}{{Comparisions}}
             }
         """;

    // The twins land in a SIBLING top-level static class, never inside the package class — and
    // that placement is load-bearing (Shape B of the JOB-010 consolidation, io/fs). A static
    // method in the package class participates in BARE-name lookup for every call in that class,
    // and enclosing-class members out-rank `using static` imports: io/fs's dot-imported test
    // calls `Sub(fsys, dir)` bare, `subOnly` embeds `SubFS` whose method is named `Sub`, and the
    // twin `Sub(subOnly, @string)` INTERCEPTED the package function — CS1503 on the call whose
    // argument was a different type, and a silent WRONG BINDING on the call whose argument
    // matched (the twin forwards to the embedded interface's method, skipping whatever the
    // package function does around it — fs.Sub validates the path before dispatching). The
    // compiling half was wronger than the failing half. A sibling class is invisible to bare
    // lookup, and costs the twins nothing: no source-level call ever binds them (the MEMBER
    // wins), and the registry scans every non-nested sealed static class in the assembly.
    public override string TemplateFooter =>
        $$"""

        }{{PromotedTwinsClass}}
        {{PackageFooter ?? ""}}
        """;

    private string PromotedTwinsClass
    {
        get
        {
            string twins = QualifyOwnProxies(PromotedExtensionMethods);

            if (twins.Length == 0)
                return "";

            // Named for the OWNING PACKAGE plus the pair, so two generated files can never collide;
            // generic arity and keyword escapes cannot appear in a class name, so they are stripped —
            // the name only has to be unique and legal, never resolvable back to anything.
            //
            // The package half is what makes "can never collide" true rather than merely intended.
            // This class lands at NAMESPACE scope (see TemplateFooter — a sibling class, deliberately
            // outside the package class), while the pair it is named for is scoped to a package CLASS,
            // and one namespace holds several of those. A `-tests` conversion is where that bites: Go's
            // internal (`package http`) and external (`package http_test`) test variants are DISTINCT
            // packages that may each declare a type of the same name, and they emit correctly into
            // distinct classes — net/http declares `dumpConn` in both `requestwrite_test.go` and
            // `transport_test.go`. Each promotes io.Reader and io.Writer, so the pair name alone
            // produced `dumpConnᴛReaderᴛpromoted` and `dumpConnᴛWriterᴛpromoted` twice in namespace
            // `go.net` — CS0101 ×2, the last wall in front of net/http's test suite. Nothing about the
            // type model is wrong there; only this cargo name was under-qualified.
            //
            // Qualifying UNCONDITIONALLY rather than on a measured collision, which is the opposite of
            // the collision-conditional rule the pointer-ADAPTER names follow: an adapter name appears
            // at thousands of construction sites, so renaming it has real blast radius, whereas no
            // source-level call ever binds a twin (the struct MEMBER always wins) and the method-set
            // registry discovers these by scanning every non-nested static class, never by name. The
            // rename is therefore invisible everywhere except in this declaration.
            //
            // The interface half is the simple name unless the struct promotes two interfaces of that name, net.Conn and
            // syscall.Conn (PromotedNameQualifier): then each half is the interface's full name. Only that case, which
            // could not compile before, so no published class of a public struct changes its name.
            // golib reads the interface half where a struct embeds interfaces of two packages with one unexported method
            // name (IsTwinClassOf), to know whose the twin is.
            string packagePart = PackageName.Replace("@", "");
            string structPart = StructName.Split('<')[0].Replace("@", "");
            string interfacePart = PromotedNameQualifier.Length == 0 ?
                GetSimpleName(OpenInterfaceName).Replace("@", "") :
                new string([.. PromotedNameQualifier.Select(c => char.IsLetterOrDigit(c) ? c : '_')]);

            string className = DeclareExtensionHost($"{packagePart}{TempVarMarker}{structPart}{TempVarMarker}{interfacePart}{TempVarMarker}promoted");

            // The `ж<S>` forms are the one source-level call these twins serve (see PointerFormMethods), from the struct's
            // OWN package and any other, so the class takes the struct's accessibility when it holds one; otherwise it
            // stays `internal`, as above.
            string pointerForms = QualifyOwnProxies(PointerFormMethods);

            string methodSource = QualifyOwnProxies(PromotedMethodSource);

            PromotedMethodSourceHost = methodSource.Length > 0 ? $"global::{PackageNamespace}.{className}" : null;

            if (pointerForms.Length == 0 || !StructIsPublic)
                return $"\r\n\r\ninternal static class {className}\r\n{{{twins}{pointerForms}{methodSource}\r\n}}";

            // A public class is a promoted method host, tier-2 generated plumbing (docs/PublicSurface.md), marked as the
            // type generator marks its own promoted host (StructTypeTemplate): its NAME is hidden from IntelliSense, while
            // the `ж<S>` forms it carries are contract members, the Go method's pointer form, and stay visible. The value
            // twins beside them stay `internal`.
            return $"\r\n\r\n[{GeneratedCodeAttribute}, {NonUserCodeAttribute}, {HiddenAttribute}]\r\npublic static class {className}\r\n{{{twins}{pointerForms}{methodSource}\r\n}}";
        }
    }

    // A constraint proxy of this package, `SжI`, is written in the same pass, so its name has no symbol to qualify it by: the package
    // class of this file finds it as it stands, and the class of promoted methods beside it finds it through the package class.
    private static readonly Regex s_ownProxyName = new($@"(?<![\w.:])\w+{PointerPrefix}\w+", RegexOptions.Compiled);

    private string QualifyOwnProxies(string declarations) =>
        s_ownProxyName.Replace(declarations, match => $"{PackageName}_package.{match.Value}");

    // A PROMOTED interface method is a Go method of the struct, and it is the ONE kind of Go method
    // that never became an extension method — the member above satisfies the C# interface, but
    // go2cs's runtime method set is built from EXTENSION methods alone
    // (TypeExtensions.GetGoMethodSetCandidates), so a promoted method was invisible to every
    // structural question asked about the type.
    //
    // That is not a cosmetic gap. `builtin.Implements<T>` answers a direct assert with C# `is T`,
    // which succeeds for the embedded interface itself; ANY OTHER interface falls to the structural
    // probe, which counted only the directly-declared methods. A type embedding `net.Conn` and
    // adding ReadFrom/WriteTo therefore failed `c.(net.PacketConn)` — Go takes the UDP arm, the
    // conversion took TCP framing (F2). The twin below closes it by making the promoted method an
    // ordinary Go method: the probe finds it, AdapterBinder binds it through the same candidate
    // source, and reflect's NumMethod counts it, which is what Go does too.
    //
    // Emitting a member AND an extension of one name is legal and deliberate: C# prefers the member
    // at every direct call site, so behavior is unchanged there, while the extension exists for the
    // reflection-sourced registry. Accessibility follows the STRUCT, matching the converter's own
    // rule for that type's methods; the registry admits non-public extensions
    // (BindingFlags.NonPublic in ExtensionMethodRegistry), so an unexported type's twin is still
    // discovered by a foreign assembly's assert — which is precisely where F2 bites.
    //
    // Shadowing is Go's rule and is already decided: `Overrides` holds the struct's own declared
    // methods, and a member it declares itself needs no twin (it has one — the converter emitted
    // it). Only the !methodOverriden arm — the one that actually promotes — gets a twin.
    private string PromotedExtensionMethods
    {
        get
        {
            if (!Promoted)
                return "";

            StringBuilder result = new();

            foreach (MethodInfo method in PromotedEntries)
            {
                string simpleMethodName = GetSimpleName(method.Name);
                string receiver = $"recv{TempVarMarker}";

                // The twins live in a SIBLING class (see PromotedTwinsClass), so the struct —
                // nested in the package class — must be named through it.
                string qualifiedStruct = $"{PackageName}_package.{StructName}";

                string typedParameters = method.GetTypedParameters(false, callable: true);
                string parameterList = string.IsNullOrEmpty(typedParameters) ?
                    $"this {qualifiedStruct} {receiver}" :
                    $"this {qualifiedStruct} {receiver}, {typedParameters}";

                string callParameters = method.GetCallParameters(false);
                string embedField = EmbedField;

                result.Append($"\r\n\r\n    // Go method set entry for the promoted '{GetSimpleName(OpenInterfaceName)}.{simpleMethodName}()':\r\n");
                string goNameStamp = method.GoName is { } goName ? $"[global::go.GoName(\"{goName}\")] " : "";
                string twinGenerics = StructAndMethodGenerics(method);
                result.Append($"    {goNameStamp}internal static {method.ReturnType} {EscapeCsKeyword(simpleMethodName)}{twinGenerics}({parameterList}){StructConstraintClause}{method.GetWhereConstraints()} => ");
                result.Append($"{receiver}.{embedField}.{simpleMethodName}{method.GetGenericSignature()}({callParameters});");
            }

            return result.ToString();
        }
    }

    // The methods the entries are written for. One with a record is another package's method. Beside another of that name
    // it gets no entry.
    private IEnumerable<MethodInfo> PromotedEntries =>
        (PromotedMethods ?? Methods).Where(method => !method.NameHasRival && !Overrides.Contains(method.ForwardMemberName(GetSimpleName(method.Name))));

    // The class of promoted methods, fully qualified, when it holds a method source (PromotedMethodSource): set by Generate.
    public string? PromotedMethodSourceHost { get; private set; }

    // The entries of a GENERIC struct, each closed over the type arguments of the instantiation that asks: the same table
    // MethodSource writes for the struct's other methods, in the class that holds the entries. The struct's generated part
    // calls it (ImplementGenerator, IGoPromotedMethodSource), so Native AOT compiles the entries for each instantiation.
    private string PromotedMethodSource
    {
        get
        {
            if (StructTypeParameters.Length == 0)
                return "";

            StringBuilder delegates = new(), arms = new();
            int index = 0;

            foreach (MethodInfo method in PromotedEntries.Where(method => method.GetGenericSignature().Length == 0))
            {
                string typedParameters = method.GetTypedParameters(false, callable: true);
                string name = GetSimpleName(method.Name);

                delegates.Append($"\r\n    private delegate {method.ReturnType} {TempVarMarker}GoMethod{index}<{StructTypeParameters}>({PackageName}_package.{StructName} recv{TempVarMarker}");
                delegates.Append($"{(string.IsNullOrEmpty(typedParameters) ? "" : $", {typedParameters}")}){StructConstraintClause};");
                arms.Append($"\r\n        \"{name.TrimStart('@')}\" => (({TempVarMarker}GoMethod{index}<{StructTypeParameters}>){EscapeCsKeyword(name)}<{StructTypeParameters}>).Method,");
                index++;
            }

            if (index == 0)
                return "";

            return $"\r\n\r\n    // The entries above, closed over the struct's type arguments:{delegates}\r\n\r\n" +
                $"    internal static global::System.Reflection.MethodInfo? {TempVarMarker}GoMethod<{StructTypeParameters}>(string name){StructConstraintClause} => name switch\r\n    {{" +
                $"{arms}\r\n        _ => null\r\n    }};";
        }
    }

    // The type parameters of a method entry: the struct's own, then the method's.
    private string StructAndMethodGenerics(MethodInfo method)
    {
        string methodGenerics = method.GetGenericSignature();

        return StructTypeParameters.Length == 0 ? methodGenerics :
            methodGenerics.Length == 0 ? $"<{StructTypeParameters}>" : $"<{StructTypeParameters}, {methodGenerics.Substring(1)}";
    }

    // A deep-promoted method called through a POINTER: the converter writes `w.LocalAddr()` on the box `ж<Wrapper>`, and
    // nothing bound it (CS1929 from the struct's own package, CS1061 from any other, where the internal twin above is
    // out of sight too). The form calls the member the partial struct declares through the box's value, as golib's
    // value-method `ж<X>` forms do, and it sits in the SAME class as the twin it mirrors because that is how golib's
    // method-set scan knows it for the same Go method (IsValueMethodTwin keys on the declaring type), so *S's method set
    // still holds the method once. A generic struct's form takes the struct's own type parameters, as the twin does.
    private string PointerFormMethods
    {
        get
        {
            if (!Promoted || !PromotedThroughStructEmbed)
                return "";

            StringBuilder result = new();

            foreach (MethodInfo method in Methods)
            {
                string simpleMethodName = GetSimpleName(method.Name);

                if (method.ForeignPromotion is not null || Overrides.Contains(method.ForwardMemberName(simpleMethodName)) || HolderDeclaredMethods.Contains(simpleMethodName))
                    continue;

                string receiver = $"{AddressPrefix}recv";
                string qualifiedStruct = $"{PackageName}_package.{StructName}";
                string typedParameters = method.GetTypedParameters(false, callable: true);
                string parameterList = string.IsNullOrEmpty(typedParameters) ?
                    $"this global::go.ж<{qualifiedStruct}> {receiver}" :
                    $"this global::go.ж<{qualifiedStruct}> {receiver}, {typedParameters}";

                // Public only where every type it names is: the struct's and the interface's own (resolved from the
                // symbols by the generator), and an exported method's.
                string access = StructIsPublic && InterfaceIsPublic && GetScope(simpleMethodName) == "public" ? "public" : "internal";
                string goNameStamp = method.GoName is { } goName ? $"[global::go.GoName(\"{goName}\")] " : "";

                result.Append($"\r\n\r\n    // Go method set entry for the promoted '{GetSimpleName(OpenInterfaceName)}.{simpleMethodName}()', called through a pointer:\r\n");
                result.Append($"    {goNameStamp}{access} static {method.ReturnType} {EscapeCsKeyword(simpleMethodName)}{StructAndMethodGenerics(method)}({parameterList}){StructConstraintClause}{method.GetWhereConstraints()} => ");
                result.Append($"{receiver}.Value.{simpleMethodName}{method.GetGenericSignature()}({method.GetCallParameters(false)});");
            }

            return result.ToString();
        }
    }

    private string MethodsImplementation
    {
        get
        {
            StringBuilder result = new();

            foreach (MethodInfo method in Methods)
            {
                string simpleInterfaceName = GetSimpleName(OpenInterfaceName);
                string simpleMethodName = GetSimpleName(method.Name);

                // Implemented under the interface's name, forwarded under the EMITTED one when the
                // collision pass renamed the implementation — see MethodInfo.ForwardName. `Overrides`
                // is keyed by the DECLARED names, so the resolved name is what decides whether this
                // member has a direct struct method at all; a Go-name miss read a renamed declaration
                // as absent and sent the member down the promotion path instead. Non-null in two cases:
                // the struct itself declares the Δ name, so `methodOverriden` is true and every embed hop
                // below is skipped; or an EMBEDDED func type does (DelegateForwardName), so the hop
                // lookups read the forward name, which is the one the embedded type declares.
                string forwardName = method.ForwardMemberName(simpleMethodName);
                bool methodOverriden = Overrides.Contains(forwardName);

                if (result.Length > 0)
                    result.Append("\r\n\r\n        ");

                if (method.ForeignPromotion is { } promotion)
                {
                    result.Append($"// '{simpleInterfaceName}.{simpleMethodName}()' is unexported in the package that declares it; its method is promoted through '{promotion.Path}':\r\n        ");
                    result.Append($"[{ForwarderAttributes}] {method.ReturnType} {method.GetSignature()} => {promotion.Text("this", isBox: false, open: StructTypeParameters.Length > 0, method.CallParameters)};");
                    continue;
                }

                if (Promoted && !methodOverriden)
                {
                    // The forwarding receiver is the embedded interface FIELD, which carries the
                    // Go embed name — the Δ-stripped simple name when the interface TYPE was
                    // collision-renamed (bare `ΔHandler.Enabled(…)` binds nothing, CS0103 —
                    // slogtest's `wrapper` embeds slog.ΔHandler as field `Handler`).
                    // A member the struct SHADOWS with a field of its own takes the explicit form: the generator
                    // has already qualified its name (shadowingMemberNames), and an explicit member carries no modifier.
                    bool shadowed = ShadowedMemberNames.Contains(simpleMethodName.TrimStart('@'));

                    result.Append($"// '{simpleInterfaceName}.{simpleMethodName}()' {(shadowed ? "explicit" : "implicit")} implementation mapped to promoted interface receiver method{(shadowed ? ", the struct's own member of that name shadows it" : "")}:\r\n        ");
                    result.Append($"[{ForwarderAttributes}] {(shadowed ? "" : "public ")}{method.ReturnType} {method.GetSignature(callable: !shadowed)} => {EmbedField}.{simpleMethodName}{method.GetGenericSignature()}({method.CallParameters});");
                }
                else if (!methodOverriden && method.IsInaccessibleMarker && method.ForwardTargetReachable == false)
                {
                    // A member internal to another assembly's interface, which the struct meets only by promotion
                    // through a type this assembly cannot reach (a package-sealing marker such as a generated gRPC
                    // server's mustEmbedUnimplemented...Server()), has nothing to forward to: the promoted method is
                    // internal there. Stub it, as the pointer and value adapters do. Only then: where the path ends in
                    // this assembly, at an interface field, or in an assembly granting this one access (an internal test
                    // assembly), the forward below binds and a stub would answer a silent zero value. A method the
                    // stub would be wrong for (one with a rival of the same name, or a result) never comes here: the converter
                    // records it (ForeignPromotion, above) or refuses it (GO2CS2016).
                    result.Append($"// '{simpleInterfaceName}.{simpleMethodName}()' is internal to another assembly; a stub stands in for the promoted method:\r\n        ");
                    result.Append($"[{NonUserCodeAttribute}] {method.ReturnType} {method.GetSignature()}{(method.ReturnType == "void" ? " { }" : " => default!;")}");
                }
                else
                {
                    if (Promoted && methodOverriden)
                    {
                        result.Append($"// '{simpleInterfaceName}.{simpleMethodName}()' explicit implementation mapped to direct struct receiver method,\r\n        ");
                        result.Append($"// this overrides promoted interface method '{GetSimpleName(OpenInterfaceName)}.{simpleMethodName}':\r\n        ");
                    }
                    else
                    {
                        result.Append($"// '{simpleInterfaceName}.{simpleMethodName}()' explicit implementation mapped to direct struct receiver method:\r\n        ");
                    }

                    string receiver = "this";

                    if (!methodOverriden && ShadowedMemberForwards.TryGetValue(simpleMethodName.TrimStart('@'), out string? shadowedEmbed))
                    {
                        // The struct's own member of this name (declared, or a field it promotes) takes the C# name; forward
                        // through the embedded interface. In Go the two are different names, an unexported one being package-qualified.
                        receiver = $"this.{shadowedEmbed}";
                    }
                    else if (!methodOverriden && EmbedHop is not null && (EmbedHopMemberNames is null || EmbedHopMemberNames.Contains(forwardName)) && !EmbedHopExcluded.Contains(simpleMethodName.TrimStart('@')))
                    {
                        if (EmbedHopDeepPaths is not null && EmbedHopDeepPaths.TryGetValue(forwardName, out string? deepPath))
                            receiver = $"this.{EmbedHop}{deepPath}";
                        else
                            receiver = EmbedHopBoxMethods.Contains(forwardName) ? $"this.{EmbedHop}" : $"this.{EmbedHop}.Value";
                    }
                    else if (!methodOverriden && MultiEmbedHopPaths is not null && MultiEmbedHopPaths.TryGetValue(forwardName, out string? multiHopPath))
                    {
                        receiver = $"this.{multiHopPath}";
                    }
                    else if (!methodOverriden && ValueEmbedHop is not null && ValueEmbedInterfaceFields is not null &&
                             ValueEmbedInterfaceFields.TryGetValue(simpleMethodName, out string? interfaceField))
                    {
                        receiver = $"this.{interfaceField}";
                    }
                    else if (!methodOverriden && ForeignInstancePaths is not null &&
                             ForeignInstancePaths.TryGetValue(simpleMethodName.TrimStart('@'), out string? foreignInstancePath))
                    {
                        receiver = $"this.{foreignInstancePath}";
                    }
                    else if (!methodOverriden && ValueEmbedHop is not null)
                    {
                        if (ValueEmbedHopStaticClass is not null)
                        {
                            string staticMember = forwardName.TrimStart('@');
                            string staticReceiver = $"{(ValueEmbedHopByRefMethods.Contains(staticMember) ? "ref " : "")}this.{ValueEmbedHop}";
                            string staticArgs = string.IsNullOrEmpty(method.CallParameters) ? staticReceiver : $"{staticReceiver}, {method.CallParameters}";
                            string staticClass = ValueEmbedHopPromotedMethods?.Contains(staticMember) is true ? ValueEmbedHopPromotedClass! :
                                ValueEmbedHopHolderClasses is not null && ValueEmbedHopHolderClasses.TryGetValue(staticMember, out string? holderClass) ? holderClass : ValueEmbedHopStaticClass;
                            result.Append($"[{ForwarderAttributes}] {method.ReturnType} {method.GetSignature()} => {staticClass}.{forwardName}{method.GetGenericSignature()}({staticArgs});");
                            continue;
                        }

                        receiver = $"this.{ValueEmbedHop}";
                    }

                    if (receiver == "this" && MarkedValueBodies.TryGetValue(forwardName, out string? markedBody))
                    {
                        string bodyArguments = string.IsNullOrEmpty(method.CallParameters) ? receiver : $"{receiver}, {method.CallParameters}";
                        result.Append($"[{ForwarderAttributes}] {method.ReturnType} {method.GetSignature()} => {markedBody}({bodyArguments});");
                        continue;
                    }

                    result.Append($"[{ForwarderAttributes}] {method.ReturnType} {method.GetSignature()} => {receiver}.{forwardName}{method.GetGenericSignature()}({method.CallParameters});");
                }
            }

            return result.ToString();
        }
    }

    private string Comparisions
    {
        get
        {
            // Operators can only be public
            return OperatorScope != "public" ? 
                string.Empty : 
                $"""
                
                
                        // Handle comparisons between struct '{StructName}' and interface '{GetSimpleName(OpenInterfaceName)}'
                        public static bool operator ==({StructName} src, {InterfaceName} iface) => iface is {StructName} val && val == src;
                        
                        public static bool operator !=({StructName} src, {InterfaceName} iface) => !(src == iface);
                        
                        public static bool operator ==({InterfaceName} iface, {StructName} src) => iface is {StructName} val && val == src;
                        
                        public static bool operator !=({InterfaceName} iface, {StructName} src) => !(iface == src);
                """;
        }
    }

    // The comparison operators take one of each side as parameters, so the pair's scope may not
    // out-rank either operand: public only when BOTH are, internal otherwise.
    private string OperatorScope => StructIsPublic && InterfaceIsPublic ? "public" : "internal";
}
