namespace go.PackageVarGoroutineForeignStart;

partial class runner_package {

public static partial nint Run(Func<nint> f) {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("Run.func1")] () => {
        var evalᴛ1 = f();
        cʗ1.ᐸꟷ(evalᴛ1);
    });
    return ᐸꟷ(c);
}

} // end runner_package
