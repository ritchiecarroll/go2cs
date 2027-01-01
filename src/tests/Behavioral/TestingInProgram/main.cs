namespace go;

using flag = flag_package;
using fmt = fmt_package;
using testing = testing_package;

partial class main_package {

internal static bool testingAtInit = testing.Testing();

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panics:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static (bool, error) match(@string pat, @string str) { return (pat == str, default); }

[GoLazy] partial class lazyᴛtable { internal static map<@string, any> table = new map<@string, any>{
    ["AllocsPerRun"] = testing.AllocsPerRun,
    ["Benchmark"] = testing.Benchmark,
    ["CoverMode"] = testing.CoverMode,
    ["Coverage"] = testing.Coverage,
    ["Init"] = testing.Init,
    ["Main"] = testing.ΔMain,
    ["MainStart"] = testing.MainStart,
    ["RegisterCover"] = testing.RegisterCover,
    ["RunBenchmarks"] = testing.RunBenchmarks,
    ["RunExamples"] = testing.RunExamples,
    ["RunTests"] = testing.RunTests,
    ["Short"] = testing.Short,
    ["Testing"] = testing.Testing,
    ["Verbose"] = testing.Verbose,

    ["Cover"] = ((ж<testing.Cover>)nil),
    ["CoverBlock"] = ((ж<testing.CoverBlock>)nil),
    ["InternalExample"] = ((ж<testing.InternalExample>)nil),
    ["InternalFuzzTarget"] = ((ж<testing.InternalFuzzTarget>)nil)
}; }

internal static void main() {
    fmt.Println("testing:", testing.Testing(), testingAtInit);
    fmt.Printf("coverage: %q %v\n"u8, testing.CoverMode(), testing.Coverage());
    fmt.Println("names:", len(table));

    @try("Short", [GoFunc("main.func1")] () => {
        fmt.Println(testing.Short());
    });
    @try("Verbose", [GoFunc("main.func2")] () => {
        fmt.Println(testing.Verbose());
    });
    @try("RunExamples", [GoFunc("main.func3")] () => {
        fmt.Println(testing.RunExamples(match, default));
    });
    fmt.Println("defined:", flag.Lookup("test.v") != nil);

    testing.Init();
    testing.Init();
    @try("Short", [GoFunc("main.func4")] () => {
        fmt.Println(testing.Short());
    });
    flag.VisitAll([GoFunc("main.func5")] (ж<flag.Flag> f) => {
        if (f.Name != "test.parallel"u8) {
            fmt.Printf("  -%s=%s: %s\n"u8, f.Name, f.DefValue, f.Usage);
        }
    });

    flag.CommandLine.Parse(["-test.short", "-test.run=none", "rest"]);
    fmt.Println("parsed:", testing.Short(), testing.Verbose(), flag.Args());
    flag.Set("test.v", "true");
    flag.Set("test.short", "false");
    fmt.Println("set:", testing.Short(), testing.Verbose());

    fmt.Println("examples:", testing.RunExamples(match, default));
    testing.RunBenchmarks(match, [new(Name: "BenchmarkX")]);
    testing.RegisterCover(new testing.Cover(Mode: "set", Blocks: new map<@string, slice<testing.CoverBlock>>{["a.go"] = [new(Line0: 1, Stmts: 2)]}));

    var e = new testing.InternalExample(Name: "ExampleX", Output: "x", Unordered: true);
    var b = new testing.CoverBlock(Line0: 1, Col0: 2, Line1: 3, Col1: 4, Stmts: 5);
    fmt.Println(e.Name, e.Output, e.Unordered, e.F == nil, b);
    fmt.Println(new testing.InternalFuzzTarget(Name: "FuzzX").Name);
}

} // end main_package
