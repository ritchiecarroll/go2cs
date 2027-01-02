namespace go.WitnessKeptBody;

using api = go.WitnessKeptBody.api_package;
using go.WitnessKeptBody;

partial class check_package {

public delegate slice<T> ListFunc<T>();

public static partial slice<@string> Names<T, TΔObject>(ListFunc<T> list)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    slice<@string> @out = default;
    foreach (var (_, t) in range(list())) {
        @out = append(@out, TΔObject.GetName(t));
    }
    return @out;
}

} // end check_package
