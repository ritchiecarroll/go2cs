// ValueEmbedBesideInterfaceFieldTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A struct with ONE value embed beside an embedded INTERFACE field, converted by value to an interface whose members
/// the two embeds supply between them (<c>type writeWrapper struct { convertFailer; Writer }</c> to
/// <c>interface{ Writer; Converter }</c>). Go promotes Write from the Writer field and Convert from convertFailer. The
/// value implementation forwarded EVERY member through the value embed (<c>this.convertFailer.Write()</c>, CS1929):
/// gin's ugorji/go/codec v1.3.1 (<c>bytesExtWrapper</c>, <c>interfaceExtWrapper</c>) and the behavioral row
/// ValueAndInterfaceEmbedUnion. Each member now forwards through the embed that supplies it.
/// </summary>
[TestClass]
public class ValueEmbedBesideInterfaceFieldTests
{
    private const string Attributes =
        """
        namespace go
        {
            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
            }

            public class ж<T> { }
        }
        """;

    // `local` keeps the value embed in this package; `foreign` takes it from another package, whose methods the
    // implementation calls as package-class statics. `own` declares Write itself, which wins over both embeds. `named` has
    // an ORDINARY field named as its interface type beside the value embed that supplies the member; `below` embeds it, and
    // `two` has a second value embed.
    private const string Source =
        """
        using go;

        [assembly: GoImplement<go.main_package.local, go.main_package.Both>]
        [assembly: GoImplement<go.main_package.foreign, go.main_package.Both>]
        [assembly: GoImplement<go.main_package.own, go.main_package.Both>]
        [assembly: GoImplement<go.main_package.named, go.main_package.Converter>]
        [assembly: GoImplement<go.main_package.named, go.main_package.Converter>(Pointer = true)]
        [assembly: GoImplement<go.main_package.below, go.main_package.Converter>(Pointer = true)]
        [assembly: GoImplement<go.main_package.two, go.main_package.Converter>(Pointer = true)]
        [assembly: GoImplement<go.main_package.beside, go.main_package.Writer>(Promoted = true)]
        [assembly: GoImplement<go.main_package.besidePointer, go.main_package.Writer>(Promoted = true)]
        [assembly: GoImplement<go.main_package.over, go.main_package.Writer>(Promoted = true)]
        [assembly: GoImplement<go.main_package.above, go.main_package.Converter>]

        namespace go.other
        {
            public static partial class lib_package
            {
                public partial struct convertFailer { }

                public static string Convert(this convertFailer _) => "convert unsupported";
            }
        }

        namespace go
        {
            public static partial class main_package
            {
                public partial interface Writer { string Write(); }

                public partial interface Converter { string Convert(); }

                public partial interface Both : Writer, Converter { }

                public partial struct convertFailer { }

                public static string Convert(this convertFailer _) => "convert unsupported";

                public partial struct local
                {
                    /*embed*/ internal convertFailer convertFailer;
                    /*embed*/ public Writer Writer;
                }

                public partial struct foreign
                {
                    /*embed*/ internal go.other.lib_package.convertFailer convertFailer;
                    /*embed*/ public Writer Writer;
                }

                public partial struct own
                {
                    /*embed*/ internal convertFailer convertFailer;
                    /*embed*/ public Writer Writer;
                }

                public static string Write(this own _) => "own";

                public partial struct named
                {
                    /*embed*/ internal convertFailer convertFailer;
                    public Converter Converter;
                }

                public partial struct below
                {
                    /*embed*/ internal named named;
                }

                public partial struct two
                {
                    /*embed*/ internal convertFailer convertFailer;
                    /*embed*/ internal own own;
                    public Converter Converter;
                }

                public partial struct holder { public string Write; }

                public partial struct beside
                {
                    /*embed*/ public Writer Writer;
                    internal holder holder;
                }

                public partial struct besidePointer
                {
                    /*embed*/ public Writer Writer;
                    internal ж<holder> holder;
                }

                public partial struct converted { public string Convert; }

                public partial struct level { /*embed*/ internal converted converted; }

                public partial struct above
                {
                    public Converter held;
                    /*embed*/ internal convertFailer convertFailer;
                    /*embed*/ internal level level;
                }

                public partial struct over
                {
                    /*embed*/ public Writer Writer;
                    /*embed*/ internal holder holder;
                }
            }
        }
        """;

    private static Dictionary<string, string> RunImplementGenerator()
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        CSharpCompilation compilation = CSharpCompilation.Create(
            "value-embed-beside-interface",
            [CSharpSyntaxTree.ParseText(Attributes, parseOptions), CSharpSyntaxTree.ParseText(Source, parseOptions)],
            [MetadataReference.CreateFromFile(typeof(object).Assembly.Location), MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"))],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriverRunResult result = CSharpGeneratorDriver.Create(new ImplementGenerator()).RunGenerators(compilation).GetRunResult();

        foreach (GeneratorRunResult each in result.Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        return result.Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());
    }

    private static string PointerImplementation(Dictionary<string, string> sources, string structName) =>
        sources.Single(entry => entry.Key.Contains($"_package.{structName}-") && entry.Key.EndsWith("-ptr.g.cs")).Value;

    private static string ValueImplementation(Dictionary<string, string> sources, string structName)
    {
        List<string> matches = sources
            .Where(entry => entry.Key.Contains($"_package.{structName}-") && !entry.Key.EndsWith("-ptr.g.cs"))
            .Select(entry => entry.Value)
            .ToList();

        Assert.AreEqual(1, matches.Count, $"one value implementation for {structName} — saw {matches.Count} of: {string.Join(" | ", sources.Keys)}");
        return matches[0];
    }

    [TestMethod]
    public void EachMemberForwardsThroughTheEmbedThatSuppliesIt()
    {
        string implementation = ValueImplementation(RunImplementGenerator(), "local");

        StringAssert.Contains(implementation, "Writer.Write() => this.Writer.Write();", "Write comes from the interface field");
        StringAssert.Contains(implementation, "Converter.Convert() => this.convertFailer.Convert();", "Convert comes from the value embed");
        Assert.IsFalse(implementation.Contains("this.convertFailer.Write("), "the value embed supplies no Write: " + implementation);
    }

    // A foreign value embed's members are package-class static calls; the interface field's member is still an
    // instance call on the field, never a static call on the embed's package class.
    [TestMethod]
    public void AForeignValueEmbedKeepsItsStaticCallAndTheInterfaceFieldItsInstanceCall()
    {
        string implementation = ValueImplementation(RunImplementGenerator(), "foreign");

        StringAssert.Contains(implementation, "Writer.Write() => this.Writer.Write();");
        StringAssert.Contains(implementation, "Converter.Convert() => global::go.other.lib_package.Convert(this.convertFailer);");
        Assert.IsFalse(implementation.Contains("lib_package.Write("), "the foreign package class holds no Write: " + implementation);
    }

    [TestMethod]
    public void TheStructsOwnMethodWinsOverTheInterfaceField()
    {
        string implementation = ValueImplementation(RunImplementGenerator(), "own");

        StringAssert.Contains(implementation, "Writer.Write() => this.Write();", "the struct's own Write is at depth 0");
        StringAssert.Contains(implementation, "Converter.Convert() => this.convertFailer.Convert();");
    }

    // Go: `type named struct { convertFailer; Converter Converter }` promotes Convert from convertFailer alone.
    [TestMethod]
    public void AnOrdinaryFieldNamedAsItsInterfaceTypeSuppliesNothing()
    {
        string implementation = ValueImplementation(RunImplementGenerator(), "named");

        StringAssert.Contains(implementation, "Converter.Convert() => this.convertFailer.Convert();");
        Assert.IsFalse(implementation.Contains("this.Converter."), "the field is not embedded: " + implementation);
    }

    // By pointer the adapter asks for the interface fields after its first pass over the value embeds, and once more at
    // each level below: neither may take the ordinary field. `two` calls the Convert that TypeGenerator promotes.
    [TestMethod]
    [DataRow("named", "m_box.of(named.ᏑconvertFailer).Value.Convert();")]
    [DataRow("below", "m_box.of(below.Ꮡnamed).of(named.ᏑconvertFailer).Value.Convert();")]
    [DataRow("two", "m_box.Convert();")]
    public void AnOrdinaryFieldNamedAsItsInterfaceTypeSuppliesNothingByPointer(string structName, string call) =>
        StringAssert.Contains(PointerImplementation(RunImplementGenerator(), structName), $"Converter.Convert() => {call}");

    // Go: `type above struct { held Converter; convertFailer; level }`, with a FIELD Convert two levels down through level,
    // has convertFailer's Convert. The field takes the C# name, and the explicit member went to `held`, whose interface has
    // the method: a silent wrong answer. With two value embeds the member calls the Convert that TypeGenerator promotes.
    [TestMethod]
    public void AnOrdinaryInterfaceFieldSuppliesNoShadowedMethod()
    {
        string implementation = ValueImplementation(RunImplementGenerator(), "above");

        StringAssert.Contains(implementation, "Converter.Convert() => this.Convert();");
        Assert.IsFalse(implementation.Contains("this.held."), "the field is not embedded: " + implementation);
    }

    // Go: `type beside struct { Writer; holder holder }`, holder with a FIELD Write, has the method Write of its interface
    // embed, and the method value `b.Write` needs a public member for it. `over` embeds holder. It is no Go program: Go
    // rejects `o.Write` as an ambiguous selector, method and field at one depth. It stays as a guard of the generator: an
    // embedded holder does promote its field, which takes the C# name, and the interface member is explicit. Go has that
    // shape where the names are unexported ones of two packages (behavioral row NamedStructField, Beside).
    [TestMethod]
    [DataRow("beside", true)]
    [DataRow("besidePointer", true)]
    [DataRow("over", false)]
    public void AnOrdinaryFieldNamedAsItsStructTypeShadowsNoPromotedMethod(string structName, bool isPublic)
    {
        string implementation = ValueImplementation(RunImplementGenerator(), structName);

        Assert.AreEqual(isPublic, implementation.Contains("'Writer.Write()' implicit implementation"), implementation);
        Assert.AreEqual(!isPublic, implementation.Contains("'Writer.Write()' explicit implementation"), implementation);
    }

    // A forwarding member is a frame Go does not have (Go reaches the method through the itab's wrapper, which its
    // tracebacks and runtime.Callers elide), so it carries StackTraceHidden, the mark golib's frame walk skips: a
    // runtime.Caller beyond a VALUE receiver's interface member named this forwarder one frame too low (behavioral
    // CallerViaInterface; P4's class A seat).
    [TestMethod]
    public void ForwardingMembersAreHiddenFromTheFrameWalk()
    {
        Dictionary<string, string> sources = RunImplementGenerator();

        foreach (string structName in new[] { "local", "foreign", "own" })
        {
            List<string> forwarders = ValueImplementation(sources, structName)
                .Split('\n')
                .Where(line => line.Contains("() => this.") || line.Contains("() => global::go.other."))
                .ToList();

            Assert.AreEqual(2, forwarders.Count, $"{structName}: two forwarding members");

            foreach (string forwarder in forwarders)
                StringAssert.Contains(forwarder, "global::System.Diagnostics.DebuggerNonUserCode, global::System.Diagnostics.StackTraceHidden]", $"{structName}: {forwarder.Trim()}");
        }
    }
}
