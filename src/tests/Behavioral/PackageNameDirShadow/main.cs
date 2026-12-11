namespace go;

using fmt = fmt_package;
using unet = pkgdirshadow.unet.net_package;
using ustrings = pkgdirshadow.ustrings.strings_package;
using Δnet = net_package;

partial class main_package {

internal static void main() {
    var ip = unet.Loopback();
    fmt.Println(unet.Describe(ip));
    fmt.Println(len(ip), ip.To4() != nil);
    fmt.Println(ustrings.Shout("name", "differs", "from", "directory"));
}

} // end main_package
