// DefinedFloatUntypedBridgeTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text.RegularExpressions;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// An untyped constant that meets a defined FLOAT type: <c>const limit = 1</c> passed to
/// <c>NewLimiter(r Limit, b int)</c> with <c>type Limit float64</c> (golang.org/x/time/rate's tests).
/// </summary>
/// <remarks>
/// <para>
/// A named untyped constant renders as golib's <c>UntypedInt</c> or <c>UntypedFloat</c> wrapper, and
/// each reaches <c>float64</c> only through its own user-defined conversion. C# never chains that with
/// the wrapper's <c>float64</c> conversion, so the call was CS1503 and <c>var l Limit = limit</c> CS0029.
/// The integer wrappers already carried a bridge from both Untyped wrappers; the float wrappers now carry
/// the same pair. The bridges go INTO the wrapper only, and a float wrapper takes no
/// <c>UntypedComplex</c> bridge, since Go rejects a complex constant there.
/// </para>
/// </remarks>
[TestClass]
public class DefinedFloatUntypedBridgeTests
{
    private const string Source =
        """
        namespace go
        {
            public class GoTypeAttribute : System.Attribute
            {
                public GoTypeAttribute() { }
                public GoTypeAttribute(string definition) { }
            }

            partial class demo_package
            {
                [GoType("num:float64")] partial struct Limit;

                [GoType("num:float32")] partial struct ratio;

                [GoType("num:int64")] partial struct Count;

                [GoType("@string")] partial struct label;
            }
        }
        """;

    private static readonly Regex ImplicitOperator = new(@"implicit operator ([@\w.]+)\(([@\w.]+) value\)");

    private static Dictionary<string, string> RunTypeGenerator()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        CSharpCompilation compilation = CSharpCompilation.Create("float-bridge-test",
            [CSharpSyntaxTree.ParseText(Source, new CSharpParseOptions(LanguageVersion.Latest))],
            [
                MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
                MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"))
            ],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator());
        driver = driver.RunGenerators(compilation);

        return driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());
    }

    // Every implicit operator of the wrapper, as (returned type, parameter type)
    private static List<(string to, string from)> ImplicitOperatorsOf(Dictionary<string, string> sources, string wrapper)
    {
        string? key = sources.Keys.FirstOrDefault(hint => hint.Contains($".{wrapper}."));
        Assert.IsNotNull(key, $"the TypeGenerator must generate {wrapper}; got: {string.Join(", ", sources.Keys)}");

        return ImplicitOperator.Matches(sources[key!])
            .Select(match => (match.Groups[1].Value, match.Groups[2].Value))
            .ToList();
    }

    /// <summary>
    /// THE SUBJECT: a float64 and a float32 wrapper bridge from both Untyped wrappers. Red before the fix
    /// on the first assertion (no float wrapper carried either bridge).
    /// </summary>
    [TestMethod]
    public void FloatWrappersBridgeFromUntypedIntAndUntypedFloat()
    {
        Dictionary<string, string> sources = RunTypeGenerator();

        foreach ((string wrapper, string underlying) in new[] { ("Limit", "float64"), ("ratio", "float32") })
        {
            List<(string to, string from)> operators = ImplicitOperatorsOf(sources, wrapper);

            Assert.IsTrue(operators.Contains((wrapper, "UntypedInt")), $"{wrapper} must convert implicitly FROM UntypedInt");
            Assert.IsTrue(operators.Contains((wrapper, "UntypedFloat")), $"{wrapper} must convert implicitly FROM UntypedFloat");

            // INTO the wrapper only, and never from a complex constant
            Assert.IsFalse(operators.Contains(("UntypedInt", wrapper)), $"{wrapper} must not convert implicitly TO UntypedInt");
            Assert.IsFalse(operators.Contains(("UntypedFloat", wrapper)), $"{wrapper} must not convert implicitly TO UntypedFloat");
            Assert.IsFalse(operators.Contains((wrapper, "UntypedComplex")), $"{wrapper} must not convert implicitly from UntypedComplex");

            // the underlying pair is unchanged
            Assert.IsTrue(operators.Contains((wrapper, underlying)), $"{wrapper} keeps its conversion from {underlying}");
            Assert.IsTrue(operators.Contains((underlying, wrapper)), $"{wrapper} keeps its conversion to {underlying}");
        }
    }

    /// <summary>
    /// THE CONTROLS: the integer wrapper keeps the bridges it already had (the near miss that compiled
    /// before), and a non-numeric wrapper gains none.
    /// </summary>
    [TestMethod]
    public void TheIntegerWrapperKeepsItsBridgesAndAStringWrapperGainsNone()
    {
        Dictionary<string, string> sources = RunTypeGenerator();

        List<(string to, string from)> count = ImplicitOperatorsOf(sources, "Count");
        Assert.IsTrue(count.Contains(("Count", "UntypedInt")), "Count keeps its UntypedInt bridge");
        Assert.IsTrue(count.Contains(("Count", "UntypedFloat")), "Count keeps its UntypedFloat bridge");

        List<(string to, string from)> label = ImplicitOperatorsOf(sources, "label");
        Assert.IsTrue(label.Count > 0, "the string wrapper's operators were matched, so the absences below are not a failed match");
        Assert.IsFalse(label.Contains(("label", "UntypedInt")), "label must not convert implicitly from UntypedInt");
        Assert.IsFalse(label.Contains(("label", "UntypedFloat")), "label must not convert implicitly from UntypedFloat");
    }
}
