//******************************************************************************************************
//  TwinPairStampTests.cs - Gbtc
//
//  The [GoTwinOf] stamp of a pair call whose argument awaits (COORD's ruling of 2026-12-04, with the pair-spill
//  designation fix): a call through a func value in a twin body writes its arguments into BOTH arms, the value path as
//  `var ᴛtwinN = test ? await twin(ARGS) : plain(ARGS);` and the void path as `if (test) await twin(ARGS); else
//  plain(ARGS);`. An awaited call left in place in ARGS is then in the IL twice, and the compiler numbers it twice: in
//  the twin arm, then the pair's own await, then the plain arm. The stamp noted it once, while the argument list was
//  visited, so every later await state read the wrong line or fell off the stamp ("await #N: missing from the stamp").
//  The stamp now notes the pair's await and then the argument sites again, in the order first noted.
//******************************************************************************************************

using System;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static GenTests.TwinBoxTests;

namespace GenTests;

[TestClass]
public class TwinPairStampTests
{
    // apply calls through its func value, so it twins and its call in an argument is awaited there, in place; the
    // receive ahead of each pair call makes the caller a twin with an await of its own before the pair.
    private const string Shapes = """
            internal static bool apply(Func<nint> f) { return f() > 0; }

            internal static nint one() => 1;

            internal static nint two() => 2;

            internal static nint valueOne(channel<nint> ch, Func<bool, nint> f) {
                nint v = ᐸꟷ(ch);
                nint x = f(apply(one));
                return v + x;
            }

            internal static nint valueTwo(channel<nint> ch, Func<bool, bool, nint> f) {
                nint v = ᐸꟷ(ch);
                nint x = f(apply(one), apply(two));
                return v + x;
            }

            internal static nint voidOne(channel<nint> ch, Action<bool> f) {
                nint v = ᐸꟷ(ch);
                f(apply(one));
                return v;
            }

            internal static nint voidTwo(channel<nint> ch, Action<bool, bool> f) {
                nint v = ᐸꟷ(ch);
                f(apply(one), apply(two));
                return v;
            }

        """;

    // RunWith holds every stamp to the compiler (TwinStampTests' oracle: each await state's line, and the count): RED at
    // master 826f66143c, where each of these twins' last await state is missing from its stamp.
    [TestMethod]
    public void EveryAwaitInAPairCallsArgumentsIsStampedOnBothPaths()
    {
        (string twins, Diagnostic[] errors) = RunWith(null, null, Shapes);

        Assert.AreEqual(0, errors.Length, Errors(errors));

        foreach (string twin in new[] { "valueOneꞏtwin", "valueTwoꞏtwin", "voidOneꞏtwin", "voidTwoꞏtwin" })
            StringAssert.Contains(twins, twin, twin + " is emitted");

        // The awaits stay in the arguments, in both arms: what the stamp must count twice.
        StringAssert.Contains(twins, "await apply", "apply's twin is awaited in the argument");
    }

    // The order, which lines cannot show (a statement's awaits share its line): the name of the call the compiler awaits
    // at each state, beside the stamp's call entry for that state ((ordinal << 16) | total among the statement's calls of
    // one Go name). The pair's own await is the delegate's Invoke, one of one; each apply is one of the arguments' count.
    [TestMethod]
    public void TheStampFollowsTheCompilersAwaitOrder()
    {
        (_, Diagnostic[] errors) = RunWith(null, null, Shapes);

        Assert.AreEqual(0, errors.Length, Errors(errors));

        foreach ((string twin, int arguments) in new[] { ("valueOneꞏtwin", 1), ("valueTwoꞏtwin", 2), ("voidOneꞏtwin", 1), ("voidTwoꞏtwin", 2) })
        {
            (string Callee, int Site, int Call)[] order = global::go2cs.Tests.TwinStampTests.AwaitOrder(LastOutput!, twin);
            string shown = twin + ": " + string.Join(", ", order.Select(state => state.Callee + " " + (state.Call >> 16) + "/" + (state.Call & 0xFFFF)));

            // State 0 is the receive; then the twin arm's arguments, the pair's await, and the plain arm's arguments.
            string[] expected = [.. Enumerable.Repeat("applyꞏtwin", arguments), "Invoke", .. Enumerable.Repeat("applyꞏtwin", arguments)];
            CollectionAssert.AreEqual(expected, order.Skip(1).Select(state => state.Callee).ToArray(), shown);

            for (int state = 1; state < order.Length; state++)
            {
                int position = state <= arguments ? state : state - arguments - 1;
                int call = order[state].Callee == "Invoke" ? (1 << 16) | 1 : (position << 16) | arguments;
                Assert.AreEqual(call, order[state].Call, "await #" + state + " of " + shown);
            }
        }
    }
}
