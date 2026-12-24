namespace go.WitnessTypeOwnConstraint;

using api = go.WitnessTypeOwnConstraint.api_package;
using go.WitnessTypeOwnConstraint;

partial class rotate_package {

public partial interface Rotating_H /*dyn*/ :
    api.Handler,
    api.Outputter
{
}

partial struct Rotating<H, HΔRotating_H>
    where HΔRotating_H : struct, Rotating_HΔshape<H>
{
    internal H handler;
    internal nint n;
}

public partial interface NewRotating_H /*dyn*/ :
    api.Handler,
    api.Outputter
{
}

public static (ж<Rotating<H, HΔRotating_H>>, error) NewRotating<H, HΔNewRotating_H, HΔRotating_H>(H handler, nint n)
    where HΔNewRotating_H : struct, NewRotating_HΔshape<H>
    where HΔRotating_H : struct, Rotating_HΔshape<H>
{
    var r = Ꮡ(new Rotating<H, HΔRotating_H>(handler: handler.ΔCopy(), n: n));
    r.reopen();
    return (r, default);
}

internal static partial error Handle⁔<H, HΔRotating_H>(/*this*/ ref Rotating<H, HΔRotating_H> r, @string s)
    where HΔRotating_H : struct, Rotating_HΔshape<H>
{ return HΔRotating_H.Handle(r.handler, s); }

internal static partial void reopen⁔<H, HΔRotating_H>(/*this*/ ref Rotating<H, HΔRotating_H> r)
    where HΔRotating_H : struct, Rotating_HΔshape<H>
{
    r.n++;
    HΔRotating_H.Output(r.handler, r.n);
}

internal static H Inner⁔<H, HΔRotating_H>(/*this*/ ref Rotating<H, HΔRotating_H> r)
    where HΔRotating_H : struct, Rotating_HΔshape<H>
{ return r.handler.ΔCopy(); }

public delegate api.Handler Wrap(api.Handler _);

public static Wrap Pipe(nint n) {
    return [GoFunc("Pipe.func1")] api.Handler (api.Handler next) => {
        var (h, ok) = next._<api.HandlerOutputter>(ᐧ);

        if (!ok) {
            return next;
        }

        var (r, err) = NewRotating<api.HandlerOutputter, NewRotating_HΔshapeDyn<api.HandlerOutputter>, Rotating_HΔshapeDyn<api.HandlerOutputter>>(h, n);

        if (err != nil) {
            return next;
        }

        return new RotatingжHandler<WitnessTypeOwnConstraint.api_package.HandlerOutputter, Rotating_HΔshapeDyn<WitnessTypeOwnConstraint.api_package.HandlerOutputter>>(r);
    };
}

} // end rotate_package
