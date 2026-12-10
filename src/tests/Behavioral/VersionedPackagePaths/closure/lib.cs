namespace go.VersionedPackagePaths;

using fmt = fmt_package;
using Δcodec = go.VersionedPackagePaths.codec.v3.codec_package;
using holder = go.VersionedPackagePaths.holder_package;
using Δyaml = go.VersionedPackagePaths.yaml.v3.yaml_package;
using go.VersionedPackagePaths;
using go.VersionedPackagePaths.codec.v3;
using go.VersionedPackagePaths.yaml.v3;

partial class closure_package {

public static @string Report() {
    var (y2, c2) = holder.Majors();
    var d = holder.Doc();

    return fmt.Sprintf("closure yaml %d %d codec %d %d doc %d"u8, y2, Δyaml.Version(), c2, Δcodec.Version(), d.Major);
}

} // end closure_package
