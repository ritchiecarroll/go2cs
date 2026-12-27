using System.IO;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.testing_runtime;
using reflect = go.reflect_package;

namespace GolibTests;

// reflect.DeepEqual of two running tests. Go's testing.T holds funcs, and two funcs are equal to DeepEqual only when both are
// nil, so a subtest's *T never equals its parent's. testify's suites ask that (TestRunSuite's
// `suite.NotEqual(subTestT, suiteT)`), and the answer here was equal: the host's T had no field that differs to reflect.
// A test runs only under the host, so no behavioral program can ask this.
[TestClass]
public class RunningTestsDifferTests
{
    private static bool s_parentAndSub, s_same, s_values, s_detached;

    private static void Parent(ж<testing_package.T> t)
    {
        t.Run("sub", sub =>
        {
            s_parentAndSub = reflect.DeepEqual(t, sub);
            s_same = reflect.DeepEqual(t, t);
            s_values = reflect.DeepEqual(t.Value, t.Value);
        });

        s_detached = reflect.DeepEqual(new StandardBox<testing_package.T>(new testing_package.T()), new StandardBox<testing_package.T>(new testing_package.T()));
    }

    [TestMethod]
    public void ASubtestDoesNotDeepEqualItsParent()
    {
        (s_parentAndSub, s_same, s_values, s_detached) = (true, false, true, false);

        TestReporter reporter = new("guard", json: false);
        TestRegistry registry = new("guard", []);
        registry.Add("TestParent", Parent, "guard.go", 1);
        new TestRunner(registry, new TestOptions(), reporter, ".", Path.GetTempPath()).RunAll();

        // Go 1.26.12 prints: false true false, and true for two zero values.
        Assert.IsFalse(s_parentAndSub, "a subtest's T equals its parent's");
        Assert.IsTrue(s_same, "a T does not equal itself");
        Assert.IsFalse(s_values, "a running T, by value, equals itself");
        Assert.IsTrue(s_detached, "two zero Ts are not equal");
    }
}
