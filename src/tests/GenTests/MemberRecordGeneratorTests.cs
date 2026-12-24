// MemberRecordGeneratorTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using System.Text.RegularExpressions;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Face lift F (docs/PLAN-marker-comment-parity.md, 5.6): converted code marks a Go embedded field with a
/// <c>/*embed*/</c> comment, and <see cref="MemberRecordGenerator"/> records it as <c>[GoMemberRecord]</c> on a
/// generated partial of the declaring struct. The fixture is the committed IfaceEmbedReflectAnonymous emission,
/// read from the tree, with its <c>[GoEmbedded] </c> stamps written as the converter now writes them.
/// </summary>
[TestClass]
public class MemberRecordGeneratorTests
{
    private const string Stubs = """
        namespace go;

        public sealed class GoTypeAttribute : System.Attribute { public GoTypeAttribute() { } public GoTypeAttribute(string type) { } }
        public sealed class GoTagAttribute(string tag) : System.Attribute { }
        public sealed class GoEmbeddedAttribute : System.Attribute { }
        public enum GoMemberFact : byte { Embedded = 1, Tag = 2, Dims = 3, Descriptor = 4, KeyDims = 5 }
        [System.AttributeUsage(System.AttributeTargets.Struct | System.AttributeTargets.Class, AllowMultiple = true)]
        public sealed class GoMemberRecordAttribute : System.Attribute
        {
            public GoMemberRecordAttribute(string member, GoMemberFact fact) { }
            public GoMemberRecordAttribute(string member, GoMemberFact fact, string value) { }
            public GoMemberRecordAttribute(string member, GoMemberFact fact, params long[] dims) { }
        }
        [System.AttributeUsage(System.AttributeTargets.Struct | System.AttributeTargets.Class, AllowMultiple = true)]
        public sealed class GoParamDimsAttribute(string method, System.Type[] parameterTypes, int position, params long[] dims) : System.Attribute { }
        public sealed class GoArrayDimsAttribute(params long[] dims) : System.Attribute { }
        [System.AttributeUsage(System.AttributeTargets.Struct | System.AttributeTargets.Class, AllowMultiple = true)]
        public sealed class GoParamSigDimsAttribute(string method, System.Type[] parameterTypes, int position, string signature) : System.Attribute { }
        public sealed class GoMapKeyDimsAttribute(params long[] dims) : System.Attribute { }
        public sealed class array<T> { }
        """;

    private static readonly Lazy<string[]> s_generated = new(() => Run(FixtureSource()));

    private static string FixtureSource()
    {
        for (DirectoryInfo? directory = new(AppContext.BaseDirectory); directory is not null; directory = directory.Parent)
        {
            string candidate = Path.Combine(directory.FullName, "src", "tests", "Behavioral", "IfaceEmbedReflectAnonymous", "main.cs");

            if (File.Exists(candidate))
                return File.ReadAllText(candidate).Replace("[GoEmbedded] ", MemberMarkers.Embed + " ");
        }

        throw new FileNotFoundException("src/tests/Behavioral/IfaceEmbedReflectAnonymous/main.cs not found above " + AppContext.BaseDirectory);
    }

    // The converter's own -comments output for Go comments spelled like the markers, committed beside its
    // source and held to the converter's output by src/go2cs/markerComments_test.go.
    private static string MarkerCommentsFixture()
    {
        for (DirectoryInfo? directory = new(AppContext.BaseDirectory); directory is not null; directory = directory.Parent)
        {
            string candidate = Path.Combine(directory.FullName, "src", "go2cs", "testdata", "markercomments", "main.cs");

            if (File.Exists(candidate))
                return File.ReadAllText(candidate);
        }

        throw new FileNotFoundException("src/go2cs/testdata/markercomments/main.cs not found above " + AppContext.BaseDirectory);
    }

    // Each Tag record's member and value, read back as C# reads the attribute's arguments.
    private static SortedDictionary<string, string> RecordedTags(string[] generated)
    {
        SortedDictionary<string, string> tags = new(StringComparer.Ordinal);

        foreach (AttributeSyntax attribute in generated.SelectMany(source => CSharpSyntaxTree.ParseText(source).GetRoot().DescendantNodes().OfType<AttributeSyntax>()))
        {
            if (attribute.ArgumentList?.Arguments is [{ Expression: LiteralExpressionSyntax member }, { Expression: var fact }, { Expression: LiteralExpressionSyntax value }] && fact.ToString().EndsWith(".Tag", StringComparison.Ordinal))
                tags.Add(member.Token.ValueText, value.Token.ValueText);
        }

        return tags;
    }

    // Each generated attribute of the given name, as "<first argument> <the remaining arguments>", the first read
    // as C# reads a string literal.
    private static string[] Recorded(string[] generated, string attributeName) =>
        generated.SelectMany(source => CSharpSyntaxTree.ParseText(source).GetRoot().DescendantNodes().OfType<AttributeSyntax>())
            .Where(attribute => attribute.Name.ToString() == $"global::go.{attributeName}")
            .Select(attribute => string.Join(" ", attribute.ArgumentList!.Arguments.Select(argument =>
                argument.Expression is LiteralExpressionSyntax literal && literal.IsKind(SyntaxKind.StringLiteralExpression) ? literal.Token.ValueText : argument.Expression.ToString())))
            .OrderBy(text => text, StringComparer.Ordinal).ToArray();

    private static string[] RecordedMembers(string[] generated, string fact) =>
        generated.SelectMany(source => Regex.Matches(source, $@"\[global::go\.GoMemberRecord\(""([^""]+)"", global::go\.GoMemberFact\.{fact}").Select(match => match.Groups[1].Value))
            .OrderBy(member => member, StringComparer.Ordinal).ToArray();

    private static CSharpCompilation Compile(params string[] sources) =>
        CSharpCompilation.Create("test", [.. sources.Select(source => CSharpSyntaxTree.ParseText(source)), CSharpSyntaxTree.ParseText(Stubs)],
            [MetadataReference.CreateFromFile(typeof(object).Assembly.Location)],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

    private static string[] Run(string source)
    {
        GeneratorDriver driver = CSharpGeneratorDriver.Create(new MemberRecordGenerator());
        return driver.RunGenerators(Compile(source)).GetRunResult().GeneratedTrees.Select(tree => tree.ToString()).ToArray();
    }

    private static string Record(string member) => $"[global::go.GoMemberRecord(\"{member}\", global::go.GoMemberFact.Embedded)]";

    private static string PartFor(string structName) =>
        s_generated.Value.Single(source => source.Contains($"partial struct {structName}\r\n"));

    [TestMethod]
    public void EachMarkedFieldIsRecordedOnItsStructInsideThePackageClass()
    {
        foreach ((string type, string member) in new[] { ("w", "error"), ("Pub", "Stringer"), ("X", "error") })
        {
            string part = PartFor(type);
            StringAssert.Contains(part, Record(member));
            Assert.IsTrue(part.IndexOf("partial class main_package", StringComparison.Ordinal) < part.IndexOf($"partial struct {type}", StringComparison.Ordinal), part);
        }
    }

    [TestMethod]
    public void AMarkAfterTheFieldsAttributeListIsRead()
    {
        // `[GoTag(...)]` on the line above, `/*embed*/` before the modifier.
        StringAssert.Contains(PartFor("Tagged"), Record("Stringer"));
        StringAssert.Contains(PartFor("Omitted"), Record("Stringer"));
    }

    [TestMethod]
    public void AFieldNamedForItsTypeWithoutTheMarkIsNotRecorded()
    {
        Assert.IsFalse(s_generated.Value.Any(source => source.Contains("partial struct Named")), "Named's field is named after its type but not embedded");
    }

    [TestMethod]
    public void IsGoEmbeddedReadsTheAttributeTheCommentAndTheRecord()
    {
        const string source = """
            namespace go;

            public partial class lib_package {
                public partial struct Hand { [GoEmbedded] public nint @int; }
                public partial struct Marked {
                    /*embed*/ public nint @int;
                    public nint other;
                }
                [GoMemberRecord("int", GoMemberFact.Embedded)] public partial struct Recorded { public nint @int; }
            }
            """;

        CSharpCompilation library = Compile(source);

        // The record path is the METADATA one: an emitted image carries no syntax, only the attribute.
        using MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = library.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        CSharpCompilation consumer = CSharpCompilation.Create("consumer", [],
            [MetadataReference.CreateFromFile(typeof(object).Assembly.Location), MetadataReference.CreateFromImage(image.ToArray())]);

        IFieldSymbol Field(Compilation compilation, string type, string name) =>
            compilation.GetTypeByMetadataName($"go.lib_package+{type}")!.GetMembers(name).OfType<IFieldSymbol>().Single();

        Assert.IsTrue(MemberMarkers.IsGoEmbedded(Field(library, "Hand", "int")), "the hand-written attribute");
        Assert.IsTrue(MemberMarkers.IsGoEmbedded(Field(library, "Marked", "int")), "the converter's comment, in source");
        Assert.IsFalse(MemberMarkers.IsGoEmbedded(Field(library, "Marked", "other")), "an unmarked field");
        Assert.IsTrue(MemberMarkers.IsGoEmbedded(Field(consumer, "Recorded", "int")), "the generated record, read from metadata");
    }

    [TestMethod]
    public void GoCommentsShapedLikeTheMarkerAreNeverRecorded()
    {
        // Go comments spelled exactly like the marker, in every place the converter carries one: the converter
        // writes each with a space after its `/*`, so only the real embeds (two in `marked`, two in `tagged`, the
        // struct embed Inner a marked field since owner ruling (A)) are recorded, as for the same source without them.
        string converted = MarkerCommentsFixture();
        string[] realEmbeds = ["Inner", "Reader", "Stringer", "int"];

        CollectionAssert.AreEqual(realEmbeds, RecordedMembers(Run(converted), "Embedded"), "the converter's output");

        // The reader's position rule holds on its own: carried as spelled, each lands somewhere the converter
        // never writes a marker (its own line, after a field's `;`), so the records are unchanged.
        string unspelled = converted.Replace("/* embed*/", MemberMarkers.Embed);
        Assert.AreNotEqual(converted, unspelled);
        CollectionAssert.AreEqual(realEmbeds, RecordedMembers(Run(unspelled), "Embedded"), "the Go comments carried as spelled");
    }

    [TestMethod]
    public void EachTagCommentIsRecordedWithGosOwnValue()
    {
        // The converter's own output: every tag of `tagged`, in whichever spelling it took, read back to the
        // string Go's reflect.StructField.Tag reports. A Go comment shaped like a tag (Bare, Quote, the second
        // comment on Spaced) is carried re-spelled and records nothing, nor does Go's empty tag (Empty).
        SortedDictionary<string, string> expected = new(StringComparer.Ordinal)
        {
            ["Closer"] = "x:\"*/\"",
            ["Grouped"] = "json:\"g\"",
            ["Inner"] = "json:\"inner\"",
            ["Mixed"] = "json:\"m\"",
            ["Pair"] = "json:\"g\"",
            ["Plain"] = "json:\"plain\"",
            ["Quoted"] = "a:\"`b`\"",
            ["Separator"] = "u:\"\u2028\"",
            ["Spaced"] = "json:\"s\"",
            ["Stringer"] = "json:\"str\"",
            ["Tabbed"] = "t:\"\t\"",
            ["Wide"] = "json:\"\u00fc\"",
            ["mixed"] = "json:\"m\"",
        };

        CollectionAssert.AreEqual(expected.ToList(), RecordedTags(Run(MarkerCommentsFixture())).ToList());
    }

    [TestMethod]
    public void GoUnquoteDecodesGosEscapesAndRefusesWhatGoRefuses()
    {
        // Go literals as written in Go source, so each backslash below is one of Go's.
        Assert.AreEqual("a\a\b\f\n\r\t\v\\\"", MemberMarkers.GoUnquote(@"""a\a\b\f\n\r\t\v\\\"""""));
        Assert.AreEqual("AA\u00fc\U0001F600", MemberMarkers.GoUnquote(@"""\x41\101\u00fc\U0001F600"""));
        Assert.AreEqual("\u00fc", MemberMarkers.GoUnquote(@"""\xc3\xbc"""), "escaped bytes are UTF-8");
        Assert.AreEqual("*/", MemberMarkers.GoUnquote(@"""*\x2f"""));

        foreach (string refused in new[] { @"""\q""", @"""\x4""", @"""\400""", @"""\ud800""", @"""a""b""", @"""open", "`raw`" })
            Assert.IsNull(MemberMarkers.GoUnquote(refused), refused);
    }

    [TestMethod]
    public void EachDimsCommentIsRecordedWhereGolibReadsIt()
    {
        // The converter's own output: a parameter's dims on the package class, keyed by method name, the typeof of
        // every parameter and the position; a field's on its struct; a type's as the attribute on the type itself.
        // The lambda and the local function keep [GoArrayDims] and record nothing; the generic func is keyed (D2).
        string[] generated = Run(MarkerCommentsFixture());

        string[] parameters = Recorded(generated, "GoParamDims");
        // `put` takes the suffix form (its type keeps a holder in package main): the fixture's main.cs holds its body
        // `put⁔`, keyed in the package class like any function; its forwarder's record rides package_info.cs.
        CollectionAssert.AreEqual(new[] { "fill", "first", "hash", "noted", "put\u2054" }, parameters.Select(record => record.Split(' ')[0]).ToArray(), string.Join("\n", parameters));
        StringAssert.EndsWith(parameters[0], "} 2 4 8");
        Assert.AreEqual("first new global::System.Type[] { typeof(global::go.array<>) } 0 2", parameters[1], "a generic func is keyed by the open definition (D2)");
        StringAssert.EndsWith(parameters[2], "} 0 32");
        StringAssert.EndsWith(parameters[3], "} 0 4");
        StringAssert.EndsWith(parameters[4], "} 1 3");
        StringAssert.Contains(parameters[4], "new global::System.Type[] { typeof(global::go.example.com.main_package.holder), ", "the receiver is keyed by its element type");

        CollectionAssert.AreEqual(new[] { "m global::go.GoMemberFact.Dims 3", "p global::go.GoMemberFact.Dims 3", "q global::go.GoMemberFact.Dims 6", "s global::go.GoMemberFact.Dims 5" },
            Recorded(generated, "GoMemberRecord").Where(record => record.Contains(".Dims ")).ToArray());

        // A map key's dims comment, before the key type argument, through any pointers (section 11).
        CollectionAssert.AreEqual(new[] { "m global::go.GoMemberFact.KeyDims 2", "pm global::go.GoMemberFact.KeyDims 3" },
            Recorded(generated, "GoMemberRecord").Where(record => record.Contains(".KeyDims ")).ToArray());

        CollectionAssert.AreEqual(new[] { "2 3", "3", "4" }, Recorded(generated, "GoArrayDims"));
        StringAssert.Contains(generated.Single(source => source.Contains("GoArrayDims(2, 3)")), "partial struct nn\r\n");
        StringAssert.Contains(generated.Single(source => source.Contains("GoArrayDims(4)")), "partial struct P\r\n");
        StringAssert.Contains(generated.Single(source => source.Contains("GoArrayDims(3)")), "partial struct MKS\r\n");

        // A defined map's key dims comment, before its declaration and ahead of its element's (R-NADIM-ELEM): the
        // attribute on the type, where golib's TypeStampedKeyDims reads it. The Go comment `/*key[11]*/` is carried
        // re-spelled and records nothing.
        CollectionAssert.AreEqual(new[] { "2", "2" }, Recorded(generated, "GoMapKeyDims"), "a defined map's key dims record (MK, MKS)");
        StringAssert.Contains(generated.Single(source => source.Contains("GoMapKeyDims(2)") && source.Contains("partial struct MK\r\n")), "partial struct MK\r\n");
        StringAssert.Contains(generated.Single(source => source.Contains("GoMapKeyDims(2)") && source.Contains("partial struct MKS\r\n")), "GoArrayDims(3)");
    }

    [TestMethod]
    public void ADimsCommentNoRecordCanCarryIsAnErrorNeverASilentLoss()
    {
        // A key that would also match another method of the type (face lift D2: a generic method's open key against a
        // same-named method it covers), and a field of a type no generated partial can reopen.
        const string source = """
            namespace go;

            public partial class lib_package {
                internal static T first<T>(/*[2]*/ array<T> a) => default!;
                internal static byte first(array<byte> a) => 0;
            }

            public struct Sealed { internal /*[3]*/ int p; }
            """;

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new MemberRecordGenerator());
        ImmutableArray<Diagnostic> diagnostics = driver.RunGenerators(Compile(source)).GetRunResult().Diagnostics;

        Assert.AreEqual(2, diagnostics.Count(diagnostic => diagnostic.Id == "GO2CS0003" && diagnostic.Severity == DiagnosticSeverity.Error), string.Join("\n", diagnostics));
        Assert.IsTrue(diagnostics.Any(diagnostic => diagnostic.GetMessage().Contains("first<T>") && diagnostic.GetMessage().Contains("first(go.array<byte>)")), "the collision names both methods");
    }

    [TestMethod]
    public void ParseDimsReadsGosArrayPrefixAndNothingElse()
    {
        CollectionAssert.AreEqual(new long[] { 32 }, MemberMarkers.ParseDims("/*[32]*/"));
        CollectionAssert.AreEqual(new long[] { 4, 8 }, MemberMarkers.ParseDims("/*[4][8]*/"));
        CollectionAssert.AreEqual(new long[] { 46912496118442 }, MemberMarkers.ParseDims("/*[46912496118442]*/"));

        foreach (string refused in new[] { "/*[]*/", "/* [4]*/", "/*[4] */", "/*[a]*/", "/*[4]x*/", "/*[-1]*/", "/*[4][]*/", "/*embed*/" })
            Assert.IsNull(MemberMarkers.ParseDims(refused), refused);
    }

    [TestMethod]
    public void EachSignatureCommentIsRecordedWhereGolibReadsIt()
    {
        // A func-typed parameter's own signature dims (golib's GoSigDims) ride a /*func(...)*/ comment before the
        // parameter's type, recorded on the declaring class keyed as a [GoParamDims] record keys its method, with the
        // position and the text as written. Go comments shaped like it, and texts with other characters, record nothing.
        const string source = """
            namespace go;

            public partial class lib_package {
                internal static array<nint> nested(/*func([2],)([2])*/ System.Func<array<nint>, int, array<nint>> f, /*[2]*/ array<nint> a0) => a0;
                internal static void deeper(/*func(func([3])([4]))*/ System.Action<System.Func<array<int>, array<sbyte>>> g) { }
                internal static void spaced(/* func([2])*/ System.Action<array<nint>> f) { }
                internal static void foreign(/*func(x)*/ System.Action<array<nint>> f) { }
                internal static void plain(System.Action<int> f) { }
            }
            """;

        CSharpCompilation compilation = Compile(source);
        GeneratorDriver driver = CSharpGeneratorDriver.Create(new MemberRecordGenerator()).RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);
        string[] generated = driver.GetRunResult().GeneratedTrees.Select(tree => tree.ToString()).ToArray();

        string[] signatures = Recorded(generated, "GoParamSigDims");
        CollectionAssert.AreEqual(new[] { "deeper", "nested" }, signatures.Select(record => record.Split(' ')[0]).ToArray(), string.Join("\n", signatures));
        StringAssert.EndsWith(signatures[0], "} 0 func(func([3])([4]))");
        StringAssert.EndsWith(signatures[1], "} 0 func([2],)([2])");

        string[] parameters = Recorded(generated, "GoParamDims");
        Assert.AreEqual(1, parameters.Length, string.Join("\n", parameters));
        StringAssert.EndsWith(parameters[0], "} 1 2", "a dims comment beside it is recorded as before");

        // The record is read by GetMethods on the declaring type (GoReflect.ParamSigDimsRecords), so each recorded method
        // is kept for trimming exactly as a [GoParamDims] record's is.
        string keep = string.Join("\n", output.SyntaxTrees.Select(tree => tree.ToString()).Where(text => text.Contains("KeepParamDimsMethods")));
        string[] kept = Regex.Matches(keep, @"DynamicDependency\(""([^""(`]+)").Select(match => match.Groups[1].Value).Distinct().OrderBy(name => name, StringComparer.Ordinal).ToArray();
        CollectionAssert.AreEqual(new[] { "deeper", "nested" }, kept, keep);
    }

    [TestMethod]
    public void EachResultCommentIsRecordedAtPositionMinusOne()
    {
        // A method's own array results state their dims as comments before each result type, a lone result or a tuple
        // element, recorded as one [GoParamSigDims] at position -1 whose text is the results' signature, func()(slots),
        // since a ValueTuple element has no attribute position (COORD ruling 2026-12-06T21:45Z). A func-typed result
        // states its own signature the same way. A method whose results state nothing, a void one included, and a
        // comment spelled any other way record nothing.
        const string source = """
            namespace go;

            public partial class lib_package {
                internal static /*[4]*/ array<int> single() => default!;
                internal static (nint, /*[1]*/ array<uint>, double) tuple() => default;
                internal static /*[2][3]*/ array<array<ushort>> multi(/*[5]*/ array<byte> a) => default!;
                internal static /*func([2])*/ System.Action<array<nint>> retFunc() => default!;
                internal static /*[2]*/ array<nint> both(/*func([2],)([2])*/ System.Func<array<nint>, int, array<nint>> f) => default!;
                internal static void none(/*[2]*/ array<nint> a) { }
                internal static int plain() => 0;
                internal static (int, array<uint>) bare() => default;
                internal static /* [4]*/ array<int> spaced() => default!;
            }
            """;

        CSharpCompilation compilation = Compile(source);
        GeneratorDriver driver = CSharpGeneratorDriver.Create(new MemberRecordGenerator()).RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);
        string[] generated = driver.GetRunResult().GeneratedTrees.Select(tree => tree.ToString()).ToArray();

        string[] results = Recorded(generated, "GoParamSigDims").Where(record => record.Contains("} -1 ")).ToArray();
        CollectionAssert.AreEqual(new[] { "both", "multi", "retFunc", "single", "tuple" }, results.Select(record => record.Split(' ')[0]).ToArray(), string.Join("\n", results));
        StringAssert.EndsWith(results[0], "} -1 func()([2])");
        StringAssert.EndsWith(results[1], "} -1 func()([2][3])");
        StringAssert.EndsWith(results[2], "} -1 func()(func([2]))");
        StringAssert.EndsWith(results[3], "{  } -1 func()([4])", "a method with no parameters keys on an empty type list");
        StringAssert.EndsWith(results[4], "} -1 func()(,[1],)");

        string[] parameterSigs = Recorded(generated, "GoParamSigDims").Where(record => !record.Contains("} -1 ")).ToArray();
        Assert.AreEqual(1, parameterSigs.Length, string.Join("\n", parameterSigs));
        StringAssert.EndsWith(parameterSigs[0], "} 0 func([2],)([2])", "a parameter's signature beside a result's is recorded as before");

        string[] parameters = Recorded(generated, "GoParamDims").Select(record => record.Split(' ')[0]).ToArray();
        CollectionAssert.AreEqual(new[] { "multi", "none" }, parameters, "a parameter's dims beside a result's are recorded as before");

        // golib finds the record by GetMethods on the declaring type, so a method recorded for its results alone is kept
        // for trimming exactly as one recorded for a parameter.
        string keep = string.Join("\n", output.SyntaxTrees.Select(tree => tree.ToString()).Where(text => text.Contains("KeepParamDimsMethods")));
        string[] kept = Regex.Matches(keep, @"DynamicDependency\(""([^""(`]+)").Select(match => match.Groups[1].Value).Distinct().OrderBy(name => name, StringComparer.Ordinal).ToArray();
        CollectionAssert.AreEqual(new[] { "both", "multi", "none", "retFunc", "single", "tuple" }, kept, keep);
    }

    [TestMethod]
    public void ARecordWhoseKeyAnotherGenericReceiverSharesNamesItsReceiver()
    {
        // Two generic types of one package with a pointer method of one name: a key spells both receivers typeof(ж<>), so
        // the record (an array parameter's, the results', a func-typed parameter's) names the type in the box beside its
        // key. An error here stopped go.opentelemetry.io/otel/sdk/metric, whose two bound maps each have a pin. The
        // ж<T> overload that a ref receiver (mix) or a value receiver (value) gets is such a method too, one golib alone
        // would see, and a ref receiver's overload has its own record. A key that is one method's (alone, far with a
        // parameter more, mix's ref form, value's value form) names no receiver.
        const string source = """
            namespace go;

            public sealed class ж<T> { }

            public static partial class lib_package {
                public partial struct one<V> { }
                public partial struct two<V> { }

                internal static ж<V> pin<V>(this ж<one<V>> o, System.Action<ж<V>> f) => default!;
                internal static /*[2]*/ array<ж<V>> pin<V>(this ж<two<V>> t, System.Action<ж<V>> f) => default!;

                internal static void visit<V>(this ж<one<V>> o, /*func([3])*/ System.Action<array<V>> f) { }
                internal static void visit<V>(this ж<two<V>> t, /*func([4])*/ System.Action<array<V>> f) { }

                internal static /*[5]*/ array<V> mix<V>(this ref one<V> o, nint n) => default!;
                internal static /*[6]*/ array<V> mix<V>(this ж<two<V>> t, nint n) => default!;

                internal static /*[5]*/ array<V> value<V>(this one<V> o, nint n) => default!;
                internal static /*[6]*/ array<V> value<V>(this ж<two<V>> t, nint n) => default!;

                internal static /*[7]*/ array<V> far<V>(this ref one<V> o) => default!;
                internal static /*[8]*/ array<V> far<V>(this ж<two<V>> t, nint n) => default!;

                internal static /*[9]*/ array<V> alone<V>(this ж<two<V>> t) => default!;

                internal static V par<V>(this ж<one<V>> o, /*[2]*/ array<V> a) => default!;
                internal static V par<V>(this ж<two<V>> t, /*[3]*/ array<V> a) => default!;

                internal static V parMix<V>(this ref one<V> o, /*[2]*/ array<V> a) => default!;
                internal static V parMix<V>(this ж<two<V>> t, /*[3]*/ array<V> a) => default!;

                internal static V parValue<V>(this one<V> o, /*[2]*/ array<V> a) => default!;
                internal static V parValue<V>(this ж<two<V>> t, /*[3]*/ array<V> a) => default!;

                internal static V parAlone<V>(this ж<two<V>> t, /*[4]*/ array<V> a) => default!;
            }
            """;

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new MemberRecordGenerator()).RunGeneratorsAndUpdateCompilation(Compile(source), out _, out ImmutableArray<Diagnostic> diagnostics);
        Assert.AreEqual(0, diagnostics.Length, string.Join("\n", diagnostics));

        string[] generated = driver.GetRunResult().GeneratedTrees.Select(tree => tree.ToString()).ToArray();

        CollectionAssert.AreEqual(new[]
            {
                "alone ж -1 func()([9])", "far one -1 func()([7])", "far ж -1 func()([7])", "far ж -1 func()([8])",
                "mix one -1 func()([5])", "mix ж -1 func()([5]) of one", "mix ж -1 func()([6]) of two",
                "pin ж -1 func()([2]) of two", "value one -1 func()([5])", "value ж -1 func()([6]) of two",
                "visit ж 1 func([3]) of one", "visit ж 1 func([4]) of two"
            }, keyed("GoParamSigDims"));
        CollectionAssert.AreEqual(new[]
            {
                "par ж 1 2 of one", "par ж 1 3 of two", "parAlone ж 1 4", "parMix one 1 2", "parMix ж 1 2 of one",
                "parMix ж 1 3 of two", "parValue one 1 2", "parValue ж 1 3 of two"
            }, keyed("GoParamDims"));

        // The method, its receiver's type in the key, the position, the fact, and the receiver named beside the key.
        string[] keyed(string attribute) => Recorded(generated, attribute)
            .Select(record => Regex.Replace(record, @"^(\w+) new .*?\{ typeof\(global::go\.(?:lib_package\.)?(\w+)<>\).*? \}(.*?)(?: typeof\(global::go\.lib_package\.(\w+)<>\))?$",
                match => $"{match.Groups[1]} {match.Groups[2]}{match.Groups[3]}{(match.Groups[4].Success ? $" of {match.Groups[4]}" : "")}"))
            .OrderBy(text => text, StringComparer.Ordinal).ToArray();
    }

    [TestMethod]
    public void AFieldsKeyDimsCommentIsReadThroughSlicesArraysChannelsAndPointers()
    {
        // A slice, array or channel field has no key of its own, so the converter writes the key dims of the first map
        // its element chain reaches before that map's key type argument (P1-FIELD-ELEM-MAPKEY-DIMS), and golib hands
        // them down through each Elem(). The record is the field's KeyDims, as a map field's is. A map field keeps its
        // own key (v), and a type that is none of the four hops (other) is not read through.
        const string source = """
            namespace go;

            public sealed class slice<T> { }
            public sealed class map<K, V> { }
            public sealed class channel<T> { }
            public sealed class ж<T> { }

            public partial class lib_package {
                public partial struct holder {
                    internal slice<map</*[2]*/ array<nint>, bool>> f;
                    internal array<map</*[4]*/ array<nint>, bool>> a;
                    internal slice<slice<map</*[5]*/ array<nint>, bool>>> n;
                    internal ж<slice<map</*[6]*/ array<nint>, bool>>> p;
                    internal channel<map</*[7]*/ array<nint>, bool>> c;
                    internal /*[2][3]*/ slice<array<array<map</*[2][5]*/ array<array<nint>>, string>>>> q;
                    internal map<string, slice<map</*[8]*/ array<nint>, bool>>> v;
                    internal System.Collections.Generic.List<map</*[9]*/ array<nint>, bool>> other;
                }
            }
            """;

        string[] generated = Run(source);

        CollectionAssert.AreEqual(new[]
            {
                "a global::go.GoMemberFact.KeyDims 4", "c global::go.GoMemberFact.KeyDims 7", "f global::go.GoMemberFact.KeyDims 2",
                "n global::go.GoMemberFact.KeyDims 5", "p global::go.GoMemberFact.KeyDims 6", "q global::go.GoMemberFact.KeyDims 2 5"
            },
            Recorded(generated, "GoMemberRecord").Where(record => record.Contains(".KeyDims ")).ToArray());
        CollectionAssert.AreEqual(new[] { "q global::go.GoMemberFact.Dims 2 3" },
            Recorded(generated, "GoMemberRecord").Where(record => record.Contains(".Dims ")).ToArray(), "the element dims beside it are recorded as before");
    }

    [TestMethod]
    public void ParseKeyDimsReadsTheKeyOpeningAndNothingElse()
    {
        CollectionAssert.AreEqual(new long[] { 2 }, MemberMarkers.ParseKeyDims("/*key[2]*/"));
        CollectionAssert.AreEqual(new long[] { 4, 8 }, MemberMarkers.ParseKeyDims("/*key[4][8]*/"));

        foreach (string refused in new[] { "/*[2]*/", "/* key[2]*/", "/*key [2]*/", "/*key[]*/", "/*key[a]*/", "/*keys[2]*/", "/*key*/" })
            Assert.IsNull(MemberMarkers.ParseKeyDims(refused), refused);
    }

    // Trim stage 3b (docs/PLAN-golib-full-trim.md, 9.6): golib finds a [GoParamDims] record's method by GetMethods on its
    // declaring type (GoReflect.ParamDimsRecords) and suppresses the trim warning there on the strength of this: every
    // recorded method, and only those, is kept by a DynamicDependency on an empty module initializer of its outermost
    // class: the package class, or the method holder a method stands in (a holder's methods are forwarders in package_info.cs,
    // which the fixture leaves out, so its main.cs has the package class alone). A recorded method with
    // no dependency is exactly the miss that suppression must not survive.
    [TestMethod]
    public void EveryParamDimsRecordedMethodIsKeptForTrimming()
    {
        CSharpCompilation compilation = Compile(MarkerCommentsFixture());
        GeneratorDriver driver = CSharpGeneratorDriver.Create(new MemberRecordGenerator()).RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);
        string[] generated = driver.GetRunResult().GeneratedTrees.Select(tree => tree.ToString()).ToArray();

        string[] recorded = Recorded(generated, "GoParamDims").Select(record => record.Split(' ')[0]).Distinct().OrderBy(name => name, StringComparer.Ordinal).ToArray();
        SyntaxTree[] keepTrees = output.SyntaxTrees.Where(tree => tree.ToString().Contains("KeepParamDimsMethods")).ToArray();

        Assert.AreNotEqual(0, keepTrees.Length, "no generated keep-alive for the recorded methods: " + string.Join(", ", recorded));

        string[] keepClasses = keepTrees.Select(tree => Regex.Match(tree.ToString(), @"partial class (\S+)").Groups[1].Value).OrderBy(name => name, StringComparer.Ordinal).ToArray();

        CollectionAssert.AreEqual(new[] { "main_package" }, keepClasses, "one keep-alive per class that declares a recorded method");

        foreach (SyntaxTree tree in keepTrees)
            StringAssert.Contains(tree.ToString(), "[global::System.Runtime.CompilerServices.ModuleInitializer]", "a module initializer is always kept, so its dependencies are");

        string keep = string.Join("\n", keepTrees.Select(tree => tree.ToString()));
        string[] kept = Regex.Matches(keep, @"DynamicDependency\(""([^""(`]+)").Select(match => match.Groups[1].Value).Distinct().OrderBy(name => name, StringComparer.Ordinal).ToArray();

        CollectionAssert.AreEqual(recorded, kept, $"every recorded method, and only those, is kept:\n{keep}");
        StringAssert.Contains(keep, "\"first``1\"", "a generic func is named with its arity");

        // ILLink (the template-default publish) dies with IL1012 matching a full signature against a method whose
        // parameter is a nested type of another assembly (go.unsafe_package.Pointer; measured 2026-10-09), so every
        // dependency names its method without a parameter list. Go has no overloading: the name alone is near-exact.
        string[] withParameters = Regex.Matches(keep, @"DynamicDependency\(""([^""]*\([^""]*)""").Select(match => match.Groups[1].Value).ToArray();
        Assert.AreEqual(0, withParameters.Length, "a dependency names a parameter list: " + string.Join(", ", withParameters));

        Diagnostic[] errors = keepTrees.SelectMany(tree => output.GetSemanticModel(tree).GetDiagnostics()).Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();
        Assert.AreEqual(0, errors.Length, "the keep-alive binds: " + string.Join("; ", errors.Take(3)));
    }
}
