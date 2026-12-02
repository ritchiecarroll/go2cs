using System;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// builtin.initPackageOnce runs a package's initialization (the ᴛᴛinit go2cs writes for a package outside the standard
// library) once per process. A second caller that arrives while the first is still running waits for it to finish,
// rather than returning at once and reading the package half initialized: Go's package initialization completes
// before any code of an importing package runs.
[TestClass]
public class InitPackageOnceTests
{
    private static class WaitedPackage { }

    private static class RepeatedPackage { }

    [TestMethod]
    public void ASecondCallerWaitsForTheFirstToFinish()
    {
        using ManualResetEventSlim started = new();
        using ManualResetEventSlim release = new();
        int runs = 0;
        bool finished = false;

        void Init()
        {
            Interlocked.Increment(ref runs);
            started.Set();
            release.Wait();
            Volatile.Write(ref finished, true);
        }

        Thread first = new(() => builtin.initPackageOnce(typeof(WaitedPackage), Init));
        first.Start();
        Assert.IsTrue(started.Wait(TimeSpan.FromSeconds(30)), "the first caller's initialization never started");

        bool sawFinished = false;
        using ManualResetEventSlim secondReturned = new();

        Thread second = new(() =>
        {
            builtin.initPackageOnce(typeof(WaitedPackage), Init);
            sawFinished = Volatile.Read(ref finished);
            secondReturned.Set();
        });

        second.Start();

        Assert.IsFalse(secondReturned.Wait(TimeSpan.FromMilliseconds(300)), "the second caller returned while the first was still initializing");

        release.Set();
        Assert.IsTrue(first.Join(TimeSpan.FromSeconds(30)) && second.Join(TimeSpan.FromSeconds(30)), "a caller did not finish");

        Assert.IsTrue(sawFinished, "the second caller returned before the initialization had finished");
        Assert.AreEqual(1, runs, "the initialization ran more than once");
    }

    [TestMethod]
    public void ALaterCallDoesNotRunTheInitializationAgain()
    {
        int runs = 0;

        builtin.initPackageOnce(typeof(RepeatedPackage), () => runs++);
        builtin.initPackageOnce(typeof(RepeatedPackage), () => runs++);

        Assert.AreEqual(1, runs);
    }
}
