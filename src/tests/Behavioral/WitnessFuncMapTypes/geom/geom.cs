global using Point = go.WitnessFuncMapTypes.geom_package.Pointᴛ1;
global using Shape = go.WitnessFuncMapTypes.geom_package.Shapeᴛ1;
global using Path = go.slice<go.WitnessFuncMapTypes.geom_package.Pathᴛ1>;
global using mark = go.WitnessFuncMapTypes.geom_package.markᴛ1;
global using Mark = go.WitnessFuncMapTypes.geom_package.markᴛ1;

namespace go.WitnessFuncMapTypes;

partial class geom_package {

public partial struct Pointᴛ1 /*dyn*/ {
    public nint X, Y;
}

public partial interface Shapeᴛ1 /*dyn*/ {
    nint Area();
}

public partial struct Pathᴛ1 /*dyn*/ {
    public nint Step;
}

public partial struct markᴛ1 /*dyn*/ {
    public @string Tag;
}

} // end geom_package
