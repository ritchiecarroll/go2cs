// HAND-WRITTEN PROBE (DESIGN-shape-witness-scout section 11.4): the per-call cost of a witness call through the pair
// placement section 9 emits against the same call through the Dyn witness, at T = *z.Cfg.
using System.Diagnostics;
using System.Runtime.CompilerServices;
using go;
using go.WitnessCrossModule;
using x = go.WitnessCrossModule.x_package;
using z = go.WitnessCrossModule.z_package;

static class Program
{
    // The pair, spelled as the converter spells one (x's localжObjectΔshape).
    private readonly struct CfgжObjectΔshape : x.ObjectΔshape<ж<z.Cfg>>
    {
        public static ж<@string> GetName(ж<z.Cfg> self) => self.GetName();
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static long Loop<TΔ>(ж<z.Cfg> p, int n) where TΔ : struct, x.ObjectΔshape<ж<z.Cfg>>
    {
        long sum = 0;

        for (int i = 0; i < n; i++)
            sum += TΔ.GetName(p).Value.Length;

        return sum;
    }

    private static double NsPerCall<TΔ>(ж<z.Cfg> p, int n) where TΔ : struct, x.ObjectΔshape<ж<z.Cfg>>
    {
        Stopwatch watch = Stopwatch.StartNew();
        long sum = Loop<TΔ>(p, n);
        watch.Stop();

        if (sum != (long)n * 4)
            throw new InvalidOperationException($"sum {sum}");

        return watch.Elapsed.TotalNanoseconds / n;
    }

    private static void Main()
    {
        ref var name = ref heap<@string>(out var Ꮡname);
        name = "name"u8;
        ж<z.Cfg> p = Ꮡ(new z.Cfg(Name: Ꮡname));
        const int n = 100_000_000;

        // Warm both past tiering, then measure three alternating rounds.
        for (int w = 0; w < 3; w++)
        {
            NsPerCall<CfgжObjectΔshape>(p, n / 10);
            NsPerCall<x.ObjectΔshapeDyn<ж<z.Cfg>>>(p, n / 10);
        }

        for (int round = 1; round <= 3; round++)
            Console.WriteLine($"round {round}: pair {NsPerCall<CfgжObjectΔshape>(p, n):F2} ns/call, dyn {NsPerCall<x.ObjectΔshapeDyn<ж<z.Cfg>>>(p, n):F2} ns/call");
    }
}
