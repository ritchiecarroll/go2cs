namespace go.github.com.go_viper.mapstructure.v2.@internal;

using errors = go.errors_package;
using go;

partial class errors_package {

public static error New(@string text) {
    return errors.New(text);
}

public static bool As(error err, any target) {
    return errors.As(err, target);
}

} // end errors_package
