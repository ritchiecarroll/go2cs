// MarkedMethodTwinTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// M:N (experimental, opt-in): an interface adapter of a method that keeps its caller's frame calls the method's body
/// (<see cref="MarkedMethodBodies"/>, J619), and the interface's twin slot is forwarded to the method's twin all the same. The
/// twin generator read only a call of the method itself, so a goroutine that waited behind such a method held its thread:
/// <c>http.TimeoutHandler</c> from 2,000 goroutines took thousands. The method is marked when it starts a goroutine and when Go code
/// finds its caller through it; an unmarked one is called through its forwarder and is the control.
/// </summary>
[TestClass]
public class MarkedMethodTwinTests
{
    private const string Mark =
        "[System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod]";

    private const string PackageSource =
        """
        using System;
        using static go.builtin;

        namespace go;

        partial class lib_package {

        internal static channel<nint> ch;

        partial struct finds { internal nint n; }
        partial struct findsValue { internal nint n; }
        partial struct starts { internal nint n; }
        partial struct plain { internal nint n; }
        partial struct plainValue { internal nint n; }

        internal static nint Serve⁔(/*this*/ ref finds h, nint n) { nint got = ᐸꟷ(ch); return h.n + got + n; }
        internal static nint Serve⁔(/*this*/ findsValue h, nint n) { nint got = ᐸꟷ(ch); return h.n + got + n; }
        internal static nint Serve⁔(/*this*/ ж<starts> Ꮡh, nint n) { goǃ(() => { Ꮡh.Value.n++; }); nint got = ᐸꟷ(ch); return got + n; }
        internal static nint Serve⁔(/*this*/ ref plain h, nint n) { nint got = ᐸꟷ(ch); return h.n + got + n; }
        internal static nint Serve⁔(/*this*/ plainValue h, nint n) { nint got = ᐸꟷ(ch); return h.n + got + n; }

        partial interface Handler {
            nint Serve(nint n);
        }

        internal static nint serve(Handler h, nint n) { return h.Serve(n); }

        } // end lib_package
        """;

    private const string PackageInfo =
        $$"""
        using go;

        [assembly: GoImplement<finds, Handler>(Pointer = true)]
        [assembly: GoImplement<findsValue, Handler>]
        [assembly: GoImplement<starts, Handler>(Pointer = true)]
        [assembly: GoImplement<plain, Handler>(Pointer = true)]
        [assembly: GoImplement<plainValue, Handler>]

        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            public partial interface Handler {}
            internal partial struct finds {}
            internal partial struct findsValue {}
            internal partial struct starts {}
            internal partial struct plain {}
            internal partial struct plainValue {}
        }

        [GoMethodHost(typeof(lib_package.finds))] internal static partial class libᴛfinds
        {
            {{Mark}} internal static nint Serve(this ref lib_package.finds h, nint n) => lib_package.Serve⁔(ref h, n);
        }

        [GoMethodHost(typeof(lib_package.findsValue))] internal static partial class libᴛfindsValue
        {
            {{Mark}} internal static nint Serve(this lib_package.findsValue h, nint n) => lib_package.Serve⁔(h, n);
        }

        [GoMethodHost(typeof(lib_package.starts))] internal static partial class libᴛstarts
        {
            {{Mark}} internal static nint Serve(this ж<lib_package.starts> Ꮡh, nint n) => lib_package.Serve⁔(Ꮡh, n);
        }

        [GoMethodHost(typeof(lib_package.plain))] internal static partial class libᴛplain
        {
            internal static nint Serve(this ref lib_package.plain h, nint n) => lib_package.Serve⁔(ref h, n);
        }

        [GoMethodHost(typeof(lib_package.plainValue))] internal static partial class libᴛplainValue
        {
            internal static nint Serve(this lib_package.plainValue h, nint n) => lib_package.Serve⁔(h, n);
        }
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using static go.lib_package;
        global using System;
        global using any = System.Object;
        """;

    [TestMethod]
    [DataRow("finds", true, "lib_package.Serve⁔(ref m_box.DerefOrNull(), n)", "m_box", DisplayName = "its caller is found through it, pointer receiver")]
    [DataRow("findsValue", false, "lib_package.Serve⁔(this, n)", "this", DisplayName = "its caller is found through it, value receiver")]
    [DataRow("starts", true, "lib_package.Serve⁔(m_box, n)", "m_box", DisplayName = "it starts a goroutine")]
    [DataRow("plain", true, "m_box.Serve(n)", "m_box", DisplayName = "the control: unmarked, pointer receiver")]
    [DataRow("plainValue", false, "this.Serve(n)", "this", DisplayName = "the control: unmarked, value receiver")]
    public void TheTwinSlotOfAnAdapterGoesToTheMethodsTwin(string type, bool pointer, string adapterCall, string receiver)
    {
        GeneratedSourceResult[] sources = Generate();

        string adapter = sources.Single(source => source.HintName.Contains($"lib_package.{type}-") && source.HintName.Contains("Handler") &&
            source.HintName.Contains("-ptr") == pointer).SourceText.ToString();

        StringAssert.Contains(adapter, $"Handler.Serve(nint n) => {adapterCall};", "what the adapter calls: this row's form");

        string slots = string.Join("\n", sources.Where(source => source.HintName.Contains("twins")).Select(source => source.SourceText.ToString()));
        string slot = $"Serveꞏtwin(nint n) => global::go.libᴛ{type}.Serveꞏtwin({receiver}, n);";

        Assert.IsTrue(slots.Contains(slot, System.StringComparison.Ordinal),
            $"no slot `{slot}`; the slots are:\n" + string.Join("\n", slots.Split('\n').Where(line => line.Contains("Serveꞏtwin(") && line.Contains("=>"))));
    }

    private static GeneratedSourceResult[] Generate()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("lib",
            [
                CSharpSyntaxTree.ParseText(PackageSource, options, path: "lib.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "lib.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators(), parseOptions: options,
                optionsProvider: new global::GenTests.TwinBoxTests.BuildProperties(new Dictionary<string, string> { ["build_property.GoTwins"] = "true" }))
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        TwinStampTests.AssertStampsHold(output);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return driver.GetRunResult().Results.SelectMany(result => result.GeneratedSources).ToArray();
    }
}
