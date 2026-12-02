using System.Diagnostics;
using System.Reflection;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

// A Go-source fixture in the shape docs/KnownIssues.md names: two calls of one method in ONE statement, written as a
// method chain over two lines, each call reading its caller's line with runtime.Caller(1).
namespace go
{
    internal static class callerchainline_package
    {
        internal sealed class chain
        {
            internal readonly nint[] Got = new nint[2];
            internal readonly nint[] Want = new nint[2];
            private int m_index;

            [MethodImpl(MethodImplOptions.NoInlining)]
            internal chain On([CallerLineNumber] int line = 0)
            {
                (_, _, nint callerLine, bool ok) = runtime_package.Caller(1);
                Got[m_index] = ok ? callerLine : -1;
                Want[m_index] = line;
                m_index++;
                return this;
            }
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static chain statement()
        {
            chain c = new();

            c.On().
                On();

            return c;
        }
    }
}

namespace GolibTests
{
    // RESIDUAL, docs/KnownIssues.md, "In optimized code, runtime.Caller can report an earlier line of the calling
    // function": "A Release build also gives every call in one statement the position of the statement", so both
    // calls of the chain report the first call's line where Go reports each call's own. The positions a frame can
    // report are fixed when the assembly is compiled, so this holds under every JIT setting, and a Debug build
    // reports Go's lines: the row is Inconclusive there. When it fails at Release, each call's line is now reported:
    // retire that paragraph and turn this row into Go's assertion.
    [TestClass]
    public class CallerChainLineTests
    {
        private static bool JitOptimizerDisabled(Assembly assembly) =>
            assembly.GetCustomAttribute<DebuggableAttribute>()?.IsJITOptimizerDisabled == true;

        [TestMethod]
        public void ResidualTwoCallsInOneStatementReportTheFirstCallsLineInARelease()
        {
            if (JitOptimizerDisabled(typeof(callerchainline_package).Assembly))
                Assert.Inconclusive("a JIT-optimizer-disabled (Debug) build keeps a position for each call; run `dotnet test -c Release` for this row");

            callerchainline_package.chain c = callerchainline_package.statement();

            Assert.AreNotEqual(c.Want[0], c.Want[1], "the fixture's two calls are on two lines");
            Assert.AreEqual(c.Want[0], c.Got[0], "the first call reports its own line");
            Assert.AreEqual(c.Want[0], c.Got[1],
                $"the second call now reports line {c.Got[1]} (its own line is {c.Want[1]}): retire the KnownIssues paragraph on two calls in one statement and flip this row");
        }
    }
}
