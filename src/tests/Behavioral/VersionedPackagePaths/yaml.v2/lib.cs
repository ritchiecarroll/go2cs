namespace go.VersionedPackagePaths.yaml.v2;

partial class yaml_package {

public static nint Version() {
    return 2;
}

partial struct Doc {
    public nint Major;
}

public static Doc Load() {
    return new Doc(Major: 2);
}

} // end yaml_package
