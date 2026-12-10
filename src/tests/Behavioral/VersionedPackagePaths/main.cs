namespace go;

using fmt = fmt_package;
using closure = VersionedPackagePaths.closure_package;
using codec2 = VersionedPackagePaths.codec.v2.codec_package;
using codec = VersionedPackagePaths.codec.v3.codec_package;
using yaml2 = VersionedPackagePaths.yaml.v2.yaml_package;
using yaml = VersionedPackagePaths.yaml.v3.yaml_package;
using VersionedPackagePaths;
using VersionedPackagePaths.codec.v3;
using VersionedPackagePaths.yaml.v3;

partial class main_package {

internal static void main() {
    fmt.Println("yaml", yaml2.Version(), yaml.Version());
    fmt.Println("codec", codec2.Version(), codec.Version());

    yaml2.Doc d2 = yaml2.Load();
    var d3 = yaml.Load();
    fmt.Println("doc", d2.Major, d3.Major);

    yamlꓸNode n = yaml.Load();
    var cfg = new codecꓸConfig(Major: codec.Version());
    fmt.Println("alias", n.Major, cfg.Major);

    fmt.Println(closure.Report());
}

} // end main_package
