namespace go.PackageVarGoroutineIndirectStart;

partial class runner_package {

partial struct Task {
    public Func<nint> F;
}

partial interface Job {
    nint Do();
}

internal static partial nint run(Func<nint> f) {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("run.func1")] () => {
        cʗ1.ᐸꟷ(f());
    });
    return ᐸꟷ(c);
}

public static nint RunTask(Task t) { return run(t.F); }

public static nint RunJob(Job j) { return run(j.Do); }

public static nint RunNew<J, JΔJob>()
    where JΔJob : struct, JobΔshape<J>
{
    J j = builtin.GoZero<J>();
    var jʗ1 = j.ΔReceiver();
    return run(() => JΔJob.Do(jʗ1));
}

public static Func<Func<nint>, nint> Starter() { return run; }

} // end runner_package
