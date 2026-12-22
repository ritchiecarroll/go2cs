namespace go.PackageVarGoroutineForeignStart;

partial class runner_package {

public static partial nint Run(Func<nint> f) {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("Run.func1")] () => {
        cʗ1.ᐸꟷ(f());
    });
    return ᐸꟷ(c);
}

} // end runner_package
