namespace go;

using fmt = fmt_package;
using api = WitnessTypeOwnConstraint.api_package;
using rotate = WitnessTypeOwnConstraint.rotate_package;
using WitnessTypeOwnConstraint;

partial class main_package {

partial interface both :
    api.Handler,
    api.Outputter
{
}

internal static void inPlace() { GoFrame ᒐ = default; try {
    fmt.Println("== in place");
    var text = Ꮡ(new api.Text());
    var h = rotate.Pipe(4)(new api.TextжHandler(text));
    fmt.Println(h.Handle("through the pipe"), text.N);
    fmt.Printf("%T\n"u8, h);

    var (_, same) = h._<ж<rotate.Rotating<api.HandlerOutputter, rotate.Rotating_HΔshapeDyn<api.HandlerOutputter>>>>(ᐧ);
    fmt.Println("one type in both packages", same);

    var (w, _) = rotate.NewRotating<api.Wide, rotate.NewRotating_HΔshapeDyn<api.Wide>, rotate.Rotating_HΔshapeDyn<api.Wide>>(new api.TextжWide(text), 7);
    fmt.Println(w.Handle("wide"), w.Inner().Extra(), text.N);

    var (b, _) = rotate.NewRotating<both, rotate.NewRotating_HΔshapeDyn<both>, rotate.Rotating_HΔshapeDyn<both>>(new api_Textжboth(text), 9);
    fmt.Println(b.Handle("local interface"), text.N);

    var (p, _) = rotate.NewRotating<ж<api.Text>, rotate.NewRotating_HΔshapeDyn<ж<api.Text>>, rotate.Rotating_HΔshapeDyn<ж<api.Text>>>(text, 11);
    fmt.Println(p.Handle("pointer"), p.Inner() == text);

    defer([GoFunc("inPlace.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    api.HandlerOutputter none = default;
    rotate.NewRotating<api.HandlerOutputter, rotate.NewRotating_HΔshapeDyn<api.HandlerOutputter>, rotate.Rotating_HΔshapeDyn<api.HandlerOutputter>>(none, 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
