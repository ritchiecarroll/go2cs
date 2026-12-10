global using Node = go.VersionedPackagePaths.yaml.v3.yaml_package.Doc;

namespace go.VersionedPackagePaths.yaml.v3;

partial class yaml_package {

public static nint Version() {
    return 3;
}

partial struct Doc {
    public nint Major;
}

public static Doc Load() {
    return new Doc(Major: 3);
}

} // end yaml_package
