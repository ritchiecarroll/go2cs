//******************************************************************************************************
//  TwinPairDesignationTests.cs - Gbtc
//
//  The pair spill's argument copy (COORD's ruling of 2026-12-04 on the i9 delegate-copy seat's go/importer red): a VALUE
//  call through a func value in a twin body is spilled ahead as one statement, `var ᴛtwinN = test ? await twin(ARGS) :
//  plain(ARGS);`, and ARGS is written into both arms. An argument that DECLARES a variable (a pattern designation such as
//  `x is {} v`, or `out var v`) was then declared twice in one statement: CS0128, and CS0165 behind it. The twin arm's
//  copy now renames each such designation, and its uses inside that argument list, to a fresh `ꞏd<N>` name; the plain arm
//  and the void path (`if (test) await twin(ARGS); else plain(ARGS);`, where each arm is its own scope) are unchanged.
//******************************************************************************************************

using System;
using Microsoft.CodeAnalysis;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static GenTests.TwinBoxTests;

namespace GenTests;

[TestClass]
public class TwinPairDesignationTests
{
    // Hand-written, not a converter emission: the converter's nil-safe delegate copy and its short-circuit receiver copy
    // both put a designation inside an argument, and these are the two shapes, through a field callee (read once into a
    // temp) and a parameter callee (hoisted pair test).
    private const string Shapes = """
            public partial struct holder { public Func<Action?, nint> run; }

            public static nint copyThroughField(ж<holder> Ꮡh, Action? a)
            {
                ref var h = ref Ꮡh.DerefOrNull();
                nint x = h.run((a is {} fnᴛ1 ? new Action(fnᴛ1) : null));
                return x;
            }

            public static nint copyThroughParam(Func<object?, nint> f, object? p)
            {
                nint x = f((p is var recvʗ1 && recvʗ1 is not null) ? recvʗ1 : null);
                return x;
            }

        """;

    // The converter-emitted arm: go2cs at master 826f66143c for the program
    //     func run(ch chan int, f func(bool) int, p *node) int { v := <-ch; x := f(p != nil && apply(p.Val)); return v + x }
    // (a method value in a short-circuit argument, lowered with the receiver copy `p is var recvʗ1`). Built with twins at
    // master it is CS0128/CS0165 on recvʗ1 — the i9 probe of 2026-12-04 — and go run prints 41. Verbatim: apply twins, so
    // its twin is awaited INSIDE the argument, in both arms, and the stamp counts it twice (TwinPairStampTests).
    private const string Emitted = """
            partial struct node {
                internal nint kind;
            }

            internal static nint Val(this node n) { return n.kind; }

            internal static bool apply(Func<nint> f) { return f() > 0; }

            internal static nint run(channel<nint> ch, Func<bool, nint> f, ж<node> Ꮡp) {
                ref var p = ref Ꮡp.DerefOrNull();

                nint v = ᐸꟷ(ch);
                nint x = f(Ꮡp != nil && (p is var recvʗ1 && apply(() => recvʗ1.Val())));
                return v + x;
            }

        """;

    // The scope guard: the spill is a local declaration, so what it declares is in scope for the rest of the block; a
    // variable read after the statement cannot be renamed on one path, and the call stays plain.
    private const string ReadAfter = """
            internal static bool tryGet(nint k, out nint v) { v = k; return k > 0; }

            internal static void use(nint v) { }

            public static nint keepPlain(Func<bool, nint> f, nint k)
            {
                nint r = f(tryGet(k, out var v));
                use(v);
                return r;
            }

        """;

    // The controls: the same calls in statement position (the void path), and a value call whose argument declares nothing.
    private const string Controls = """
            public partial struct sink { public Action<Action?> put; }

            public static void copyVoid(ж<sink> Ꮡs, Action? a)
            {
                ref var s = ref Ꮡs.DerefOrNull();
                s.put((a is {} fnᴛ1 ? new Action(fnᴛ1) : null));
            }

            public partial struct plainHolder { public Func<nint, nint> run; }

            public static nint plainValue(ж<plainHolder> Ꮡh, nint v)
            {
                ref var h = ref Ꮡh.DerefOrNull();
                nint x = h.run(v + 1);
                return x;
            }

        """;

    [TestMethod]
    public void AValueCallWhoseArgumentDeclaresAVariableCompiles()
    {
        (string twins, Diagnostic[] errors) = RunWith(null, null, Shapes);

        Assert.AreEqual(0, errors.Length, Errors(errors));
        StringAssert.Contains(twins, "copyThroughFieldꞏtwin", "a field callee's caller is twinned");
        StringAssert.Contains(twins, "copyThroughParamꞏtwin", "a parameter callee's caller is twinned");
    }

    [TestMethod]
    public void TheTwinArmNamesItsOwnDesignationWhereTheArgumentReadsIt()
    {
        (string twins, Diagnostic[] errors) = RunWith(null, null, Shapes);

        Assert.AreEqual(0, errors.Length, Errors(errors));

        // Each arm is split at its plain callee (the field's read-once temp, or the parameter itself), since the arguments
        // carry a conditional of their own.
        foreach ((string function, string name, string plainCallee) in new[] { ("copyThroughFieldꞏtwin", "fnᴛ1", " : ᴛfv"), ("copyThroughParamꞏtwin", "recvʗ1", " : f(") })
        {
            string spill = Spill(twins, function);
            int question = spill.IndexOf("? await", StringComparison.Ordinal), colon = spill.LastIndexOf(plainCallee, StringComparison.Ordinal);
            Assert.IsTrue(question >= 0 && colon > question, "the spill has a twin arm and a plain arm: " + spill);
            string twin = spill[question..colon], plain = spill[colon..];

            // The plain arm is the argument as written: the designation and every use under the original name.
            StringAssert.Contains(plain, name, "the plain arm keeps " + name + ": " + spill);
            Assert.IsFalse(plain.Contains(name + "ꞏd", StringComparison.Ordinal), "the plain arm is not renamed: " + spill);

            // The twin arm declares a fresh name and reads that same name, never the plain arm's.
            int renamed = twin.IndexOf(name + "ꞏd", StringComparison.Ordinal);
            Assert.IsTrue(renamed >= 0, "the twin arm renames " + name + ": " + spill);
            int end = renamed + name.Length + 2;
            while (end < twin.Length && char.IsDigit(twin[end]))
                end++;
            string fresh = twin[renamed..end];
            Assert.IsTrue(twin.Split(fresh).Length - 1 >= 2, "the twin arm declares " + fresh + " and reads it: " + spill);
            Assert.AreEqual(twin.Split(name).Length - 1, twin.Split(fresh).Length - 1, "every " + name + " in the twin arm is " + fresh + ": " + spill);
        }
    }

    [TestMethod]
    public void TheConverterEmittedReceiverCopyCompiles()
    {
        (string twins, Diagnostic[] errors) = RunWith(null, null, Emitted);

        Assert.AreEqual(0, errors.Length, Errors(errors));
        string spill = Spill(twins, "runꞏtwin");
        StringAssert.Contains(spill, "recvʗ1ꞏd", "the twin arm renames the receiver copy: " + spill);
        StringAssert.Contains(spill[spill.LastIndexOf(" : ", StringComparison.Ordinal)..], "p is var recvʗ1 &&", "the plain arm is as emitted: " + spill);
    }

    [TestMethod]
    public void AVariableReadAfterTheStatementKeepsTheCallPlain()
    {
        (string twins, Diagnostic[] errors) = RunWith(null, null, ReadAfter);

        Assert.AreEqual(0, errors.Length, Errors(errors));
        int start = twins.IndexOf("keepPlainꞏtwin", StringComparison.Ordinal);
        Assert.IsTrue(start >= 0, "keepPlain is twinned: " + twins);
        string body = twins[start..];
        body = body[..Math.Min(body.Length, body.IndexOf("\n    }", StringComparison.Ordinal) is var end and > 0 ? end : body.Length)];
        StringAssert.Contains(body, "nint r = f(tryGet(k, out var v));", "the call stays plain, as written: " + body);
        Assert.IsFalse(body.Contains("var ᴛtwin", StringComparison.Ordinal), "nothing is spilled: " + body);
        Assert.IsFalse(body.Contains("ꞏd", StringComparison.Ordinal), "nothing is renamed: " + body);

        // The twins report counts it and names it, so a corpus census can say how many calls the guard kept plain.
        StringAssert.Contains(twins, "// pair-guard-plain=1\r\n", "the report counts the call the guard kept plain");
        StringAssert.Contains(twins, "|keepPlain|f\r\n", "the report names it");
    }

    [TestMethod]
    public void TheVoidPathAndAPlainValueCallAreUnchanged()
    {
        (string twins, Diagnostic[] errors) = RunWith(null, null, Controls);

        Assert.AreEqual(0, errors.Length, Errors(errors));
        Assert.IsFalse(twins.Contains("ꞏd", StringComparison.Ordinal), "no rename where none is needed: " + twins);
        Assert.IsFalse(twins.Contains("pair-guard-plain", StringComparison.Ordinal), "no guard line in a report with nothing kept plain");
        StringAssert.Contains(twins, "if (", "the void path keeps its if/else form");
        StringAssert.Contains(Spill(twins, "plainValueꞏtwin"), ".Twin)(v + 1) : ᴛfv", "a plain argument is written as it was, in both arms");
    }

    // The spilled pair statement of one twin: `var ᴛtwinN = ... ;`.
    private static string Spill(string twins, string function)
    {
        int start = twins.IndexOf(function, StringComparison.Ordinal);
        Assert.IsTrue(start >= 0, function + " is emitted: " + twins);
        int spill = twins.IndexOf("var ᴛtwin", start, StringComparison.Ordinal);
        Assert.IsTrue(spill >= 0, function + " spills its value call: " + twins[start..]);
        return twins[spill..twins.IndexOf(';', twins.IndexOf("? await", spill, StringComparison.Ordinal))];
    }
}
