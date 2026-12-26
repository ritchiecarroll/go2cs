global using Methods = go.AnonInterfaceTransitiveLift.rf_package.Methodsᴛ1;
global using unmarshalInput = go.AnonInterfaceTransitiveLift.rf_package.unmarshalInputᴛ1;

namespace go.AnonInterfaceTransitiveLift;

partial class rf_package {

partial struct FullName /*@string*/;

public partial struct Methodsᴛ1 /*dyn*/ {
    public Func<unmarshalInput, nint> Unmarshal;
}

public partial interface unmarshalInputᴛ1_Resolver /*dyn*/ {
    (nint, error) FindByName(FullName name);
}

public partial struct unmarshalInputᴛ1 /*dyn*/ {
    public unmarshalInputᴛ1_Resolver Resolver;
    public nint Depth;
}

} // end rf_package
