using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.testing_runtime;

namespace GolibTests;

/// <summary>
/// A detached <c>testing.T</c> -- <c>new(testing.T)</c>, never handed to a test -- behaves as Go's zero T,
/// measured on go1.24.13 inside <c>go test</c>: Helper, Log, Name and Cleanup do nothing; Error and Fail
/// set Failed; FailNow and Fatal set Failed and runtime.Goexit the calling goroutine; Skip and SkipNow
/// set Skipped and Goexit. testify's assert tests pass such a T to every assertion (191 constructions),
/// and every one of them threw "testing.T is not attached to a running test" before. A zero B and F
/// behave the same way in Go, so they keep the same state.
/// </summary>
[TestClass]
public class DetachedTestingValueTests
{
    [TestMethod]
    public void ADetachedTRecordsFailureWithoutAThrow()
    {
        testing_package.T t = default;

        t.Helper();
        t.Log("ignored");
        t.Cleanup(() => { });
        Assert.AreEqual("", t.Name().ToString());
        Assert.IsFalse(t.Failed());

        t.Error("x");
        Assert.IsTrue(t.Failed());
        Assert.IsFalse(t.Skipped());
    }

    [TestMethod]
    public void ADetachedTFailNowAndFatalGoexit()
    {
        testing_package.T failNow = default;
        Assert.ThrowsException<GoexitException>(() => failNow.FailNow());
        Assert.IsTrue(failNow.Failed());

        testing_package.T fatal = default;
        Assert.ThrowsException<GoexitException>(() => fatal.Fatal("x"));
        Assert.IsTrue(fatal.Failed());
    }

    [TestMethod]
    public void ADetachedTSkipGoexitsAndReportsSkipped()
    {
        testing_package.T t = default;
        Assert.ThrowsException<GoexitException>(() => t.SkipNow());
        Assert.IsTrue(t.Skipped());
        Assert.IsFalse(t.Failed());
    }

    [TestMethod]
    public void AZeroBAndFKeepTheSameState()
    {
        testing_package.B b = default;
        b.Error("x");
        Assert.IsTrue(b.Failed());
        Assert.ThrowsException<GoexitException>(() => b.FailNow());

        testing_package.F f = default;
        f.Error("x");
        Assert.IsTrue(f.Failed());
        Assert.ThrowsException<GoexitException>(() => f.SkipNow());
        Assert.IsTrue(f.Skipped());
    }

    // Go's T holds the test's name and more, so the T of a test and the T of its subtest are never deeply equal: testify's
    // suite asserts it (TestRunSuite/TestSubtest). Here the state is behind a class DeepEqual does not look into, and the
    // two compared equal until T.Identity. Two detached Ts stay equal, as two zero Ts are in Go.
    [TestMethod]
    public void TheTsOfTwoTestsAreNotDeeplyEqual()
    {
        bool same = false, subtest = true;
        TestRegistry registry = new("identityguard", []);
        registry.Add("TestOuter", t =>
        {
            same = reflect_package.DeepEqual(t, t);
            t.Value.Run("inner", inner => subtest = reflect_package.DeepEqual(t, inner));
        }, "identity_guard_test.go", 1);

        new TestRunner(registry, TestOptions.Parse([]), new TestReporter("identityguard", json: false), ".", System.IO.Path.GetTempPath()).RunAll();

        Assert.IsTrue(same, "one test's T equals itself");
        Assert.IsFalse(subtest, "a subtest's T is its own");
        Assert.IsTrue(reflect_package.DeepEqual(new StandardBox<testing_package.T>(new testing_package.T()), new StandardBox<testing_package.T>(new testing_package.T())), "two zero Ts");
    }
}
