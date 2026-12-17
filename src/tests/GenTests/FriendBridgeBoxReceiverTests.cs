// FriendBridgeBoxReceiverTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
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
/// </summary>
[TestClass]
public class FriendBridgeBoxReceiverTests
{
    // The receiver types the bridges below name, declared so the scans can BIND each candidate's receiver: a
    // simple-name match only pre-filters, and the bound type has to be the struct asked about.
    private const string Declarations =
        """
        namespace go
        {
            public class ж<T> { }
            public static partial class sync_package { public partial struct poolChain { } public partial struct poolDequeue { } }
            public static partial class strings_package { public partial struct Replacer { } public partial struct Builder { } }
        }
        namespace go.crypto
        {
            public static partial class tls_package { public partial struct SessionState { } public partial struct ticketKey { } }
        }
        """;

    private static Compilation Compile(string source) =>
        CSharpCompilation.Create("bridge", [CSharpSyntaxTree.ParseText(Declarations), CSharpSyntaxTree.ParseText(source)]);

    private static INamedTypeSymbol Struct(Compilation compilation, string metadataName) =>
        compilation.GetTypeByMetadataName(metadataName) ?? throw new AssertFailedException($"no type {metadataName}");

    [TestMethod]
    public void QualifiedBoxParameterStillMatchesTheProductionReceiver()
    {
        // The shape sync emits once `internal/testenv` pulls `go/build` into the closure and the
        // root namespace is shadowed: the bridge spells the receiver fully qualified.
        Compilation compilation = Compile(
            """
            using go;

            static partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<global::go.sync_package.poolChain> Ꮡc, any val) => true;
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
            using go;
            using static go.strings_package;
            using Replacer = global::go.strings_package.Replacer;

            static partial class strings_internal_test_package
            {
                internal static void Reset(this ж<Replacer> Ꮡr) { }
                internal static void Bare(this ж<Builder> Ꮡb) { }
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
            static partial class sync_internal_test_package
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
            using go;

            static partial class tls_internal_test_package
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
