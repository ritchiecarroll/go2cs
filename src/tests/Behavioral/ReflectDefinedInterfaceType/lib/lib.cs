global using Any = object;
global using Rd2 = go.ReflectDefinedInterfaceType.lib_package.Rd;

namespace go.ReflectDefinedInterfaceType;

partial class lib_package {

partial interface Rd {
    @string Read();
}

partial struct Holder {
    public Any A;
    public Rd2 R;
}

} // end lib_package
