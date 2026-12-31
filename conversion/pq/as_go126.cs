namespace go.github.com.lib;

using errors = errors_package;
using pqerror = go.github.com.lib.pq.pqerror_package;
using slices = slices_package;
using go.github.com.lib.pq;
using ꓸꓸꓸpqerrorꓸCode = variadic<go.github.com.lib.pq.pqerror_package.Code>;

partial class pq_package {

public static ж<Error> As(error err, params ꓸꓸꓸpqerrorꓸCode codesʗp) {
    var codes = codesʗp.slice();

    var (pqErr, ok) = errors.AsType<ж<Error>>(err); if (ok && (len(codes) == 0 || slices.Contains(codes, pqErr.Code))) {
        return pqErr;
    }
    return default;
}

} // end pq_package
