// builtin.PackageInit.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// builtin.PackageInit.cs - the package initialization of a converted program outside the standard library.
//
// A package outside the standard library initializes from its generated ᴛᴛinit (package_init.cs), in Go's
// order and before main. These members sit in their own file so that no line of builtin.cs moves under the
// documents that cite it.

using System;
using System.Collections.Concurrent;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Threading;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Runs the package-level variable initializers of the converted Go package that declares
    /// <paramref name="packageType"/>, if they have not already run.
    /// </summary>
    /// <param name="packageType">The package's <c>&lt;name&gt;_package</c> class.</param>
    /// <remarks>
    /// A package variable is a C# static field initializer, which the CLR runs at the first read of a static of the
    /// package class; Go runs every one of them when the package initializes, before its <c>init</c> functions and
    /// before <c>main</c>, whether or not anything reads it (<c>var v = flag.Bool(..)</c>, <c>var _ = register(..)</c>).
    /// A package outside the standard library calls this at that point of its initialization. Running the class
    /// constructor is reflection-free with a <c>typeof</c> handle, so it holds under Native AOT.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static void initPackageVars([DynamicallyAccessedMembers(DynamicallyAccessedMemberTypes.NonPublicConstructors)] Type packageType)
    {
        RuntimeHelpers.RunClassConstructor(packageType.TypeHandle);
    }

    // The registered initialization of a converted program's packages (initProgram), until it runs.
    private static Action? s_programInit;

    // Set once a converted program's main package has registered its initialization (initProgram).
    private static volatile bool s_programDriven;

    /// <summary>
    /// Registers the initialization of a converted Go program: package main's <c>ᴛᴛinit</c>, which initializes every
    /// package of the program outside the standard library in Go's order and then package main itself.
    /// </summary>
    /// <param name="init">Package main's <c>ᴛᴛinit</c>.</param>
    /// <remarks>
    /// Called by the first module initializer of package main, before the hooks that force the imported packages'
    /// modules, so that those packages leave their initialization to the program (<see cref="initLibrary"/>). The
    /// program's entry point (<see cref="go.golib.MainThread.Run"/>) runs it on the startup thread just before
    /// <c>main</c>, outside every module and class constructor: a goroutine that an initializer or an <c>init</c>
    /// function starts can then use the package's types and functions, which a running module constructor would block.
    /// <para>
    /// Only a process whose entry assembly is the program's own runs that entry point. Anywhere else (the
    /// converted-test host of a package main, which references the program and has its own <c>Main</c>, or a C# host
    /// that references a converted program) nothing would, so the initialization runs as a library's does
    /// (<see cref="initLibrary"/>), from this module initializer.
    /// </para>
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static void initProgram(Action init)
    {
        if (!isEntryAssembly(init.Method.DeclaringType?.Assembly))
        {
            initLibrary(init);
            return;
        }

        s_programInit = init;
        s_programDriven = true;
    }

    // Reports that assembly is the process's entry assembly, the one whose entry point runs the registered
    // initialization (initProgram). False when there is none (a native host).
    private static bool isEntryAssembly(System.Reflection.Assembly? assembly)
    {
        return assembly is not null && assembly == System.Reflection.Assembly.GetEntryAssembly();
    }

    /// <summary>
    /// Runs the initialization of a package outside the standard library from its own module initializer, unless a
    /// converted Go program has registered its initialization (<see cref="initProgram"/>), which then runs it.
    /// </summary>
    /// <param name="init">The package's <c>ᴛᴛinit</c>.</param>
    /// <remarks>
    /// A library used from C#, or the converted-test host, has no Go <c>main</c> to run it. The test host of a package
    /// outside the standard library runs it just after the module initializers (<see cref="initPackages"/>).
    /// <para>
    /// A Native AOT executable runs every module initializer before its entry point, a package's before those of the
    /// packages that import it, so here no program has registered yet although one will. Run at once, the
    /// initialization would precede the registrations of the modules that follow (the native code of a callback type
    /// is one). The entry assembly says that it holds a Go program, so the initialization waits for the entry point.
    /// </para>
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static void initLibrary(Action init)
    {
        if (s_programDriven)
            return;

        if (s_deferredInits is { } deferred)
            deferred.Enqueue(init);
        else if (awaitsProgram(entryIsGoProgram()))
            s_awaitingInits.Enqueue(init);
        else
            init();
    }

    // The initializations of packages whose module loaded before the program registered its own, in that order.
    private static readonly ConcurrentQueue<Action> s_awaitingInits = new();

    // Set once the program's entry point runs the initializations: a package loaded later runs its own.
    private static volatile bool s_programStarted;

    // Reports that a package's initialization is left to the entry point of the process, which holds a Go program
    // (goProgram) and has not run yet.
    internal static bool awaitsProgram(bool goProgram)
    {
        return goProgram && !s_programStarted;
    }

    // Reports that the entry assembly holds a converted Go program's generated entry point, which runs the
    // initializations (runProgramInit).
    private static bool entryIsGoProgram()
    {
        return System.Reflection.Assembly.GetEntryAssembly()?.IsDefined(typeof(go.golib.GoProgramAttribute), inherit: false) == true;
    }

    // The initializations that initPackages has yet to run, while it loads the modules of its packages.
    private static volatile ConcurrentQueue<Action>? s_deferredInits;

    /// <summary>
    /// Initializes converted Go packages in the given order, the packages they import first, before anything else of
    /// the caller runs: the converted-test host's counterpart of a Go program's entry point.
    /// </summary>
    /// <param name="packageTypes">
    /// Answers the packages' <c>&lt;name&gt;_package</c> classes, in Go's initialization order. It is a function
    /// because compiling a method that names a class of another module already runs that module's initializer: the
    /// one that names them must not be compiled before the initializations are held back here.
    /// </param>
    /// <remarks>
    /// Loading a package's module runs its module initializer, and .NET holds a lock on the module until that
    /// returns: a goroutine that an <c>init</c> function starts, and waits for, would stop at its first call into the
    /// package. So each package outside the standard library leaves its initialization (<see cref="initLibrary"/>)
    /// until every module is loaded, and it runs here, outside all of them. A standard-library package has none to
    /// leave: it initializes as its module loads.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.NoInlining)]
    public static void initPackages(Func<Type[]> packageTypes)
    {
        ConcurrentQueue<Action> deferred = new();

        s_deferredInits = deferred;

        try
        {
            foreach (Type packageType in packageTypes())
                initPackage(packageType);
        }
        finally
        {
            s_deferredInits = null;
        }

        while (deferred.TryDequeue(out Action? init))
            init();
    }

    /// <summary>
    /// Runs the registered initialization of a converted Go program (<see cref="initProgram"/>), once, then those of
    /// the packages that waited for the entry point (<see cref="initLibrary"/>).
    /// </summary>
    /// <remarks>
    /// The program's initialization has already run the ones that waited, in Go's order, and each runs once
    /// (<see cref="initPackageOnce"/>). They run here only when the program registered none.
    /// </remarks>
    internal static void runProgramInit()
    {
        s_programStarted = true;
        Interlocked.Exchange(ref s_programInit, null)?.Invoke();

        while (s_awaitingInits.TryDequeue(out Action? init))
            init();
    }

    private static readonly ConcurrentDictionary<Type, Lazy<bool>> s_packageInits = new();

    /// <summary>
    /// Runs <paramref name="init"/>, the package initialization of <paramref name="packageType"/>, exactly once.
    /// </summary>
    /// <param name="packageType">The package's <c>&lt;name&gt;_package</c> class.</param>
    /// <param name="init">Its imports' initialization, its variables, then its <c>init</c> functions.</param>
    /// <remarks>
    /// A second caller waits for the first to finish rather than skipping it, so a package is never seen half
    /// initialized from another thread. Go has no import cycles, so a package's initialization never re-enters itself.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static void initPackageOnce(Type packageType, Action init)
    {
        bool initialized = s_packageInits.GetOrAdd(packageType, _ => new Lazy<bool>(() => { init(); return true; }, LazyThreadSafetyMode.ExecutionAndPublication)).Value;
        System.Diagnostics.Debug.Assert(initialized);
    }
}
