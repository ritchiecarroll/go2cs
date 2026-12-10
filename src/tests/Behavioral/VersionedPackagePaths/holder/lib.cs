namespace go.VersionedPackagePaths;

using Δcodec = go.VersionedPackagePaths.codec.v2.codec_package;
using Δyaml = go.VersionedPackagePaths.yaml.v2.yaml_package;
using go.VersionedPackagePaths.codec.v2;
using go.VersionedPackagePaths.yaml.v2;

partial class holder_package {

public static (nint, nint) Majors() {
    return (Δyaml.Version(), Δcodec.Version());
}

public static Δyaml.Doc Doc() {
    return Δyaml.Load();
}

} // end holder_package
