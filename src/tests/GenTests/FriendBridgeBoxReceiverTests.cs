// FriendBridgeBoxReceiverTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A `-tests` white-box friend bridge declares pointer-receiver methods on a PRODUCTION struct whose
/// declaration is metadata-only in the test compilation (sync's export_test.go on `*poolDequeue`).
/// Those direct-ж primaries bind the BOX, so the pointer-interface adapter must forward
/// <c>m_box.M(…)</c>, not <c>m_box.Value.M(…)</c> — and finding them cannot depend on one fixed
/// spelling of the receiver's type, because the bridge qualifies it however its own file needs.
/// The simple name only PREFILTERS: a receiver that resolves to a DIFFERENT type of the same name
/// (the consuming package's own struct, msgp's Reader beside *fwd.Reader) is not the bridge.
/// </summary>
[TestClass]
public class FriendBridgeBoxReceiverTests
{
    // The box type and the production package classes the bridges below name, so every receiver
    // resolves and the symbol check, not the unresolved fallback, decides.
    private const string Declarations =
        """
        namespace go
        {
            public class ж<T> { }
            public class slice<T> { }
            public static partial class sync_package { public partial struct poolChain { } public partial struct poolDequeue { } }
            public static partial class strings_package { public partial struct Replacer { } public partial struct Builder { } }
        }
        namespace go.crypto
        {
            public static partial class tls_package { public partial struct SessionState { } public partial struct ticketKey { } }
        }
        namespace go
        {
            public static partial class ring_package { public partial struct Ring { } }
            public static partial class main_package { public partial struct Ring { } }
        }
        """;

    private static Compilation Compile(string source) =>
        CSharpCompilation.Create("bridge", [CSharpSyntaxTree.ParseText(Declarations), CSharpSyntaxTree.ParseText(source)]);

    private static ITypeSymbol Struct(Compilation compilation, string metadataName) =>
        compilation.GetTypeByMetadataName(metadataName) ?? throw new AssertFailedException($"{metadataName} is not declared");

    [TestMethod]
    public void QualifiedBoxParameterStillMatchesTheProductionReceiver()
    {
        // The shape sync emits once `internal/testenv` pulls `go/build` into the closure and the
        // root namespace is shadowed: the bridge spells the receiver fully qualified.
        Compilation compilation = Compile(
            """
            partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<global::go.sync_package.poolChain> Ꮡc, object val) => true;
                internal static bool Unrelated(this ж<global::go.sync_package.poolDequeue> Ꮡd) => true;
            }
            """);

        HashSet<string> found = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolChain"), compilation);

        Assert.IsTrue(found.Contains("PushHead"), "the qualified ж parameter names poolChain");
        Assert.IsFalse(found.Contains("Unrelated"), "a different receiver type must not match");
    }

    [TestMethod]
    public void AliasedAndBareBoxParametersMatchToo()
    {
        // strings' bridge spells its box through the imported alias; a same-assembly bridge spells
        // it bare. Both are the same receiver.
        Compilation compilation = Compile(
            """
            using Replacer = go.strings_package.Replacer;

            namespace go
            {
                partial class strings_internal_test_package
                {
                    internal static void Reset(this ж<Replacer> Ꮡr) { }
                }

                partial class strings_package
                {
                    internal static void Bare(this ж<Builder> Ꮡb) { }
                }
            }
            """);

        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.strings_package+Replacer"), compilation).Contains("Reset"));
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.strings_package+Builder"), compilation).Contains("Bare"));
    }

    [TestMethod]
    public void ValueAndRefReceiversAreNotBoxReceivers()
    {
        // A `[GoRecv] this ref T` primary has a RecvGenerator ж-twin and forwards through the
        // box's ref-returning `.Value`; only the direct-ж form binds the box itself.
        Compilation compilation = Compile(
            """
            partial class sync_internal_test_package
            {
                internal static bool PopHead(this ref global::go.sync_package.poolChain c) => true;
                internal static bool Copy(this global::go.sync_package.poolChain c) => true;
            }
            """);

        HashSet<string> found = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolChain"), compilation);

        Assert.AreEqual(0, found.Count, "neither a ref nor a value receiver is a direct-ж primary");
    }

    [TestMethod]
    public void RefReceiverScanFindsTheGoRecvForm()
    {
        // crypto/tls's shape: the bridge declares `[GoRecv] unmarshal(this ref SessionState, …)`
        // for a production type whose declaration is metadata-only, and the sealing-marker
        // classification needs that as local-implementation EVIDENCE (the forward binds through
        // the RecvGenerator ж-twin). Box and value receivers belong to the other scans.
        Compilation compilation = Compile(
            """
            partial class tls_internal_test_package
            {
                internal static bool unmarshal(this ref global::go.crypto.tls_package.SessionState s, slice<byte> b) => true;
                internal static void marshal(this ж<global::go.crypto.tls_package.SessionState> Ꮡs) { }
                internal static void copy(this global::go.crypto.tls_package.SessionState s) { }
                internal static bool other(this ref global::go.crypto.tls_package.ticketKey k) => true;
            }
            """);

        HashSet<string> found = StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(Struct(compilation, "go.crypto.tls_package+SessionState"), compilation);

        Assert.IsTrue(found.Contains("unmarshal"), "the qualified ref parameter names SessionState");
        Assert.IsFalse(found.Contains("marshal"), "a direct-ж receiver is the box scan's, not the ref scan's");
        Assert.IsFalse(found.Contains("copy"), "a value receiver is not a ref receiver");
        Assert.IsFalse(found.Contains("other"), "a different receiver type must not match");
    }

    [TestMethod]
    public void ALocalTypeOfTheSameSimpleNameIsNotTheForeignReceiver()
    {
        // fiber's shape: msgp casts the FOREIGN *fwd.Reader to io.Reader while declaring its OWN
        // Reader with a pointer Read. Counting the local Read as the foreign struct's bridge left the
        // adapter forwarding a bare m_box.Read(p), which binds only the local extension (CS1929).
        Compilation compilation = Compile(
            """
            namespace go
            {
                partial class main_package
                {
                    internal static int Len(this ж<Ring> Ꮡr) => 0;
                    internal static int Cap(this ref Ring r) => 0;
                }
            }
            """);

        ITypeSymbol foreign = Struct(compilation, "go.ring_package+Ring");
        ITypeSymbol local = Struct(compilation, "go.main_package+Ring");

        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(foreign, compilation).Count, "the local Ring's box method is not ring.Ring's");
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(foreign, compilation).Count, "the local Ring's ref method is not ring.Ring's");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(local, compilation).Contains("Len"), "control: the same scan finds it for the local Ring");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(local, compilation).Contains("Cap"), "control: the same scan finds it for the local Ring");
    }
}

/// <summary>
/// The same scans over a fixture whose receiver types the bridges BIND: generic definitions, using aliases
/// (file-local and global), the qualified generic lookup, and client-go's same-named local struct. Kept as its
/// own class at the train 38 union, beside the fixture above, so both seats' tests run unchanged.
/// </summary>
[TestClass]
public class FriendBridgeBoxReceiverBindingTests
{
    // The receiver types the bridges below name, declared so the scans can BIND each candidate's receiver: a
    // simple-name match only pre-filters, and the bound type has to be the struct asked about.
    private const string Declarations =
        """
        namespace go
        {
            public class ж<T> { }
            public static partial class sync_package { public partial struct poolChain { } public partial struct poolDequeue { } public partial struct Cache<K, V> { } }
            public static partial class strings_package { public partial struct Replacer { } public partial struct Builder { } }
        }
        namespace go.crypto
        {
            public static partial class tls_package { public partial struct SessionState { } public partial struct ticketKey { } }
        }
        """;

    private static Compilation Compile(params string[] sources) =>
        CSharpCompilation.Create("bridge", [CSharpSyntaxTree.ParseText(Declarations), .. sources.Select(source => CSharpSyntaxTree.ParseText(source))]);

    private static INamedTypeSymbol Struct(Compilation compilation, string metadataName) =>
        compilation.GetTypeByMetadataName(metadataName) ?? throw new AssertFailedException($"no type {metadataName}");

    [TestMethod]
    public void AGenericStructsBridgeMethodsMatchItsDefinition()
    {
        // A bridge method on a GENERIC production struct is generic over the struct's own parameters, and its file
        // spells the receiver with them (`ж<Cache<K, V>>`): the pre-filter compares the name without them, and the
        // bound receiver, an instantiation of the struct's definition, is the struct.
        Compilation compilation = Compile(
            """
            using go;
            using static go.sync_package;

            static partial class sync_internal_test_package
            {
                internal static int Len<K, V>(this ж<Cache<K, V>> Ꮡc) => 0;
                internal static int Peek<K, V>(this ref Cache<K, V> c) => 0;
                internal static int Other(this ж<poolChain> Ꮡc) => 0;
            }
            """);

        INamedTypeSymbol cache = Struct(compilation, "go.sync_package+Cache`2");
        HashSet<string> box = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(cache, compilation);

        Assert.IsTrue(box.Contains("Len"), "the generic receiver ж<Cache<K, V>> names Cache");
        Assert.IsFalse(box.Contains("Other"), "a different receiver type must not match");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(cache, compilation).Contains("Peek"),
            "the generic ref receiver names Cache");
    }

    [TestMethod]
    public void AnAliasOfAnotherNameNamesTheStruct()
    {
        // A file can spell the receiver through a using alias of ANOTHER name. The alias is not the struct's
        // name, so only binding it shows it is the struct.
        Compilation compilation = Compile(
            """
            using go;
            using Chain = global::go.sync_package.poolChain;

            static partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<Chain> Ꮡc, object val) => true;
                internal static bool PopHead(this ref Chain c) => true;
            }
            """);

        INamedTypeSymbol chain = Struct(compilation, "go.sync_package+poolChain");

        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(chain, compilation).Contains("PushHead"),
            "ж<Chain> binds poolChain");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(chain, compilation).Contains("PopHead"),
            "ref Chain binds poolChain");
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolDequeue"), compilation).Count,
            "the alias names poolChain only");
    }

    [TestMethod]
    public void AGlobalUsingAliasInAnotherFileNamesTheStruct()
    {
        // The converter writes a Go alias as a GLOBAL using in the file that declares it, sync's own shape:
        // export_test.go has `type Chain = poolChain`, and another _test.go file declares `func (c *Chain)
        // PushHead(v any) bool`. A global using is compilation-wide, so the alias names the struct in every file.
        Compilation compilation = Compile(
            """
            global using Chain = global::go.sync_package.poolChain;
            """,
            """
            using go;

            static partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<Chain> Ꮡc, object val) => true;
                internal static bool PopHead(this ref Chain c) => true;
            }
            """);

        INamedTypeSymbol chain = Struct(compilation, "go.sync_package+poolChain");

        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(chain, compilation).Contains("PushHead"),
            "ж<Chain> binds poolChain through another file's global using");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(chain, compilation).Contains("PopHead"),
            "ref Chain binds poolChain through another file's global using");
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolDequeue"), compilation).Count,
            "the alias names poolChain only");
    }

    [TestMethod]
    public void AnAliasThatBindsNothingNamesNoStruct()
    {
        // The alias pre-filter admits every alias, so an alias over a type the compilation does not have leaves the
        // receiver UNRESOLVED; the unresolved arm answers only for a receiver spelled with the struct's own name.
        Compilation compilation = Compile(
            """
            global using Gone = global::go.missing_package.Thing;
            """,
            """
            using go;

            static partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<Gone> Ꮡc, object val) => true;
                internal static bool PopHead(this ref Gone c) => true;
            }
            """);

        foreach (string name in new[] { "go.sync_package+poolChain", "go.sync_package+poolDequeue" })
        {
            INamedTypeSymbol type = Struct(compilation, name);

            Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(type, compilation).Count, $"ж<Gone> is not {name}");
            Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(type, compilation).Count, $"ref Gone is not {name}");
        }
    }

    [TestMethod]
    public void AVerbatimReceiverNamesTheStruct()
    {
        // A Go name that is a C# keyword is written verbatim: `ж<@event>`, `ref @lock<T>`. The symbol's Name carries
        // no `@`, so the pre-filter compares the spelled name without it, or the receiver never reaches the binding.
        Compilation compilation = Compile(
            """
            namespace go
            {
                public static partial class sync_package { public partial struct @event { } public partial struct @lock<T> { } }
            }
            """,
            """
            using go;
            using static go.sync_package;

            static partial class sync_internal_test_package
            {
                internal static int Fire(this ж<@event> Ꮡe) => 0;
                internal static int FireQualified(this ж<global::go.sync_package.@event> Ꮡe) => 0;
                internal static int Peek(this ref @event e) => 0;
                internal static int Hold<T>(this ж<@lock<T>> Ꮡl) => 0;
                internal static int Look<T>(this ref @lock<T> l) => 0;
                internal static int Other(this ж<poolChain> Ꮡc) => 0;
            }
            """);

        INamedTypeSymbol @event = Struct(compilation, "go.sync_package+event");
        INamedTypeSymbol @lock = Struct(compilation, "go.sync_package+lock`1");
        HashSet<string> eventBox = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(@event, compilation);
        HashSet<string> lockBox = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(@lock, compilation);

        Assert.IsTrue(eventBox.Contains("Fire"), "ж<@event> names event");
        Assert.IsTrue(eventBox.Contains("FireQualified"), "ж<global::go.sync_package.@event> names event");
        Assert.IsFalse(eventBox.Contains("Other"), "a different receiver type must not match");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(@event, compilation).Contains("Peek"),
            "ref @event names event");
        Assert.IsTrue(lockBox.Contains("Hold"), "ж<@lock<T>> names lock");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(@lock, compilation).Contains("Look"),
            "ref @lock<T> names lock");
    }

    [TestMethod]
    public void AVerbatimAliasNamesTheStruct()
    {
        // The alias arms compare the alias's ValueText, which carries no `@`: a keyword alias spelled `ж<@checked>`
        // names the struct the alias binds, in the file that declares it and through a global using.
        Compilation compilation = Compile(
            """
            global using @fixed = global::go.sync_package.poolDequeue;
            """,
            """
            using go;
            using @checked = global::go.sync_package.poolChain;

            static partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<@checked> Ꮡc, object val) => true;
                internal static bool PopTail(this ref @fixed d) => true;
            }
            """);

        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolChain"), compilation).Contains("PushHead"),
            "ж<@checked> binds poolChain through the file's alias");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolDequeue"), compilation).Contains("PopTail"),
            "ref @fixed binds poolDequeue through another file's global using");
    }

    [TestMethod]
    public void AnUnboundVerbatimReceiverNamesTheStructByName()
    {
        // A receiver the scan cannot bind (here the file has no `using static` of the struct's package; in Go a
        // white-box test file's `func (e *event) Reset()`) is the struct's when it spells the struct's own name. The
        // name is compared without the verbatim `@` the converter writes for a C# keyword, or `ж<@event>` names
        // nothing while a plain `ж<poolChain>` is found.
        Compilation compilation = Compile(
            """
            namespace go
            {
                public static partial class sync_package { public partial struct @event { } public partial struct @lock<T> { } }
            }
            """,
            """
            using go;

            static partial class sync_internal_test_package
            {
                internal static int Fire(this ж<@event> Ꮡe) => 0;
                internal static int Peek(this ref @event e) => 0;
                internal static int Hold<T>(this ж<@lock<T>> Ꮡl) => 0;
                internal static int Reset(this ж<poolChain> Ꮡc) => 0;
            }
            """);

        INamedTypeSymbol @event = Struct(compilation, "go.sync_package+event");
        HashSet<string> eventBox = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(@event, compilation);

        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolChain"), compilation).Contains("Reset"),
            "the control: an unbound plain ж<poolChain> names poolChain");
        Assert.IsTrue(eventBox.Contains("Fire"), "an unbound ж<@event> names event");
        Assert.IsFalse(eventBox.Contains("Reset"), "an unbound receiver of another name does not");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(@event, compilation).Contains("Peek"),
            "an unbound ref @event names event");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+lock`1"), compilation).Contains("Hold"),
            "an unbound ж<@lock<T>> names lock");
    }

    [TestMethod]
    public void AQualifiedGenericLookupMatchesAVerbatimName()
    {
        // NIT 2 of the follow-up's review: a Go name that is a C# keyword is written verbatim, `@event`, in the
        // request as in the declaration, and the symbol's Name carries no `@`.
        Compilation compilation = Compile(
            """
            namespace go.FB.@internal
            {
                public static partial class impl_package { [GoType] public partial struct @event<T> { } }
            }
            namespace go { public class GoTypeAttribute : System.Attribute { } }
            """);

        Assert.IsNotNull(compilation.FindStructDeclaration("go.FB.@internal.impl_package.@event<int>"), "the verbatim name matches");
        Assert.IsNull(compilation.FindStructDeclaration("go.FB.@internal.main_package.@event<int>"), "another package's still misses");
    }

    [TestMethod]
    public void AQualifiedGenericLookupDoesNotReturnAnotherPackagesSameNamedStruct()
    {
        // SF1 of the same-name seat's review: main declares its own Box[T] and converts impl's *Box[int] to an
        // interface. impl's declaration is not in this compilation, so the qualified lookup must miss rather than
        // fall back to main's same-named, same-arity Box<T> by name and arity alone.
        Compilation compilation = Compile(
            """
            namespace go.FB
            {
                public static partial class main_package { [GoType] public partial struct Box<T> { } }
            }
            namespace go { public class GoTypeAttribute : System.Attribute { } }
            """);

        Assert.IsNull(compilation.FindStructDeclaration("go.FB.impl_package.Box<int>"), "impl's Box is not main's Box");
        Assert.IsNull(compilation.FindStructDeclaration("global::go.FB.impl_package.Box<int>"), "nor with global::");
        Assert.IsNotNull(compilation.FindStructDeclaration("go.FB.main_package.Box<int>"), "the control: main's own Box, qualified");
        Assert.IsNotNull(compilation.FindStructDeclaration("Box<int>"), "the control: an unqualified spelling keeps the name + arity match");
    }

    // The shape client-go's tools/events builds: a package converts ANOTHER package's *EventSinkImpl to an
    // interface while declaring its own EventSinkImpl, whose methods share the foreign struct's names. The
    // scans serve the foreign struct, which has no local declaration; taking the local struct's methods as its
    // bridge methods left the adapter forwarding `m_box.Create(event)`, which C# bound to the LOCAL extension
    // (CS1501 x3). Behavioral row ForeignAdapterSameNameStruct.
    private const string SameNameSource =
        """
        namespace go.k8s.io.client_go.kubernetes.typed.core
        {
            public static partial class v1_package { public partial struct EventSinkImpl { } }
        }
        namespace go.k8s.io.client_go.tools
        {
            public static partial class events_package { public partial struct EventSinkImpl { } }

            public static partial class eventsᴛEventSinkImpl
            {
                public static int Create(this ref events_package.EventSinkImpl e, string ctx, int n) => n;
                public static int Keep(this ж<events_package.EventSinkImpl> Ꮡe, string ctx) => 0;
            }
        }
        """;

    [TestMethod]
    public void ASameNamedLocalStructsRefMethodsAreNotTheForeignStructs()
    {
        Compilation compilation = Compile(SameNameSource);
        INamedTypeSymbol foreign = Struct(compilation, "go.k8s.io.client_go.kubernetes.typed.core.v1_package+EventSinkImpl");
        INamedTypeSymbol local = Struct(compilation, "go.k8s.io.client_go.tools.events_package+EventSinkImpl");

        Assert.IsFalse(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(foreign, compilation).Contains("Create"),
            "the local EventSinkImpl's Create is not a bridge method of the foreign EventSinkImpl");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(local, compilation).Contains("Create"),
            "the control: the local struct's own ref method still matches");
    }

    [TestMethod]
    public void ASameNamedLocalStructsBoxMethodsAreNotTheForeignStructs()
    {
        Compilation compilation = Compile(SameNameSource);
        INamedTypeSymbol foreign = Struct(compilation, "go.k8s.io.client_go.kubernetes.typed.core.v1_package+EventSinkImpl");
        INamedTypeSymbol local = Struct(compilation, "go.k8s.io.client_go.tools.events_package+EventSinkImpl");

        Assert.IsFalse(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(foreign, compilation).Contains("Keep"),
            "the local EventSinkImpl's direct-box Keep is not a bridge method of the foreign EventSinkImpl");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(local, compilation).Contains("Keep"),
            "the control: the local struct's own direct-box method still matches");
    }
}
