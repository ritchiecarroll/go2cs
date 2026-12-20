namespace go.go;

using fmt = fmt_package;

partial class dflib_package {

public delegate (bool, error) ConditionFunc();

partial struct Status /*num:nint*/;

public delegate Status StatusFunc();

public static partial void Poll(@string name, ConditionFunc c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println(name, ok, err);
    close(done);
}

public static partial void Report(StatusFunc f, channel<EmptyStruct> done) {
    fmt.Println("status", f());
    close(done);
}

public static partial void ReportPlain(Func<Status> f, channel<EmptyStruct> done) {
    fmt.Println("status plain", f());
    close(done);
}

} // end dflib_package
