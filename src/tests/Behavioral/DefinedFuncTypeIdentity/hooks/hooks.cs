namespace go.DefinedFuncTypeIdentity;

partial class hooks_package {

public delegate nint Handler(nint _);

public delegate nint Text(@string _);

public static partial nint Apply(Handler h, nint x) { return h(x); }

public static partial nint Raw(Func<nint, nint> f, nint x) { return f(x); }

public static Handler Make(nint k) { return [GoFunc("Make.func1")] (nint x) => x + k; }

} // end hooks_package
