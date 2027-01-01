namespace go.github.com.go_viper.mapstructure.v2.@internal;

using errors = go.errors_package;
using go;
using ꓸꓸꓸerror = variadic<error>;

partial class errors_package {

public static error Join(params ꓸꓸꓸerror errsʗp) {
    var errs = errsʗp;

    return errors.Join(errs.ꓸꓸꓸ);
}

} // end errors_package
