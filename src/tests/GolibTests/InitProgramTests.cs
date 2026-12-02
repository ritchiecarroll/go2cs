using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// builtin.initProgram registers package main's ᴛᴛinit for the program's entry point (MainThread.Run) to run before main.
// Only a process whose entry assembly is the program's own has that entry point. The converted-test host of a package
// main references the program and has its own Main, and so does a C# host of a converted program; a registration there
// would never run, and every imported package would skip its own initialization (initLibrary) because a program
// registered. So outside the program's entry assembly, initProgram runs the initialization at once, as a library's
// module initializer does. This test assembly is not the entry assembly (the test host is), which is that case.
[TestClass]
public class InitProgramTests
{
    [TestMethod]
    public void OutsideTheEntryAssemblyTheProgramInitializationRunsAtOnce()
    {
        int runs = 0;

        builtin.initProgram(() => runs++);

        Assert.AreEqual(1, runs, "initProgram registered an initialization that nothing in this process would run");
    }

    [TestMethod]
    public void OutsideTheEntryAssemblyALibraryStillRunsItsOwnInitialization()
    {
        int programRuns = 0;
        int libraryRuns = 0;

        builtin.initProgram(() => programRuns++);
        builtin.initLibrary(() => libraryRuns++);

        Assert.AreEqual(1, programRuns, "the program initialization did not run");
        Assert.AreEqual(1, libraryRuns, "a library left its initialization to a program that no entry point runs");
    }
}
