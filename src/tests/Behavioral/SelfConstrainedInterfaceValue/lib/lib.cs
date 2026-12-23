namespace go.SelfConstrainedInterfaceValue;

partial class lib_package {

partial interface Keyed<T> 
    where T : Keyed<T>{
    T Double();
    @string Key();
}

partial interface Pairing<T, K> 
    /* where T : Pairing[T, K] (not a C# clause: a pointer does not implement Pairing[T, K]) */{
    T With(K _);
    K Get();
}

public static partial T Twice<T>(T x)
    where T : Keyed<T>
{ return x.Double().Double(); }

public static partial T Last<T>(params variadic<Keyed<T>> ksʗp)
    where T : Keyed<T>
{
    var ks = ksʗp.sslice();

    return ks[len(ks) - 1].Double();
}

} // end lib_package
