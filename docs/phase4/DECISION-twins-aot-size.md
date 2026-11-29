# DECISION: a program that does not opt in to M:N pays nothing for the standard library's twins

> **STATUS: SUPERSEDED BY THE OWNER (the dated block below).** Was PROPOSED (G), 2026-11-29, for COORD to dispatch,
> after the owner ruled the T3 AOT size miss "Fix before .5" (relayed by COORD). Measurements are G's (PerfStartup and PerfStringView at the battery tree `ab72932491`, ILC mstat,
> map and scan dgml; data in G's scratch, kept until the fix lands).
>
> **AMENDED 2026-11-29 (G): the owner REVERSED "Fix before .5", relayed by COORD.** His words: "I don't like that
> option, honestly, things are getting complicated from a deployment perspective with two outputs. Let's rewind to the
> 'fix before .5' on AOT size costs. I am not sure this is a good direction. I am thinking disclosure is OK for now."
> The ruling, as COORD relayed it:
> - **No route 3.**
> - **T3 AOT size is scored MISSED, ACCEPTED BY THE OWNER 2026-11-29, and DISCLOSED.** The disclosure is about +6%
>   (about 8 MB) on a non-opt-in default AOT publish, from the stdlib twins that partial trim roots. Startup's +4.4%
>   likely rides on it, and StringView is placement noise.
> - **Row 10 resumes.** Route 1 (S-1 plus go.* trimmable, through PLAN-golib-full-trim stage 5) is the post-.5 fix.
> - **P4 writes the disclosure.**
>
> The analysis below stands as written. It is the record for route 1, and route 3's recommendation is withdrawn.

## 1. What is being fixed

The T3 battery measured a consumer that does not opt in (plain program, stdlib built with twins). Every AOT
executable is +6.16% larger (+7.97 MB; TlsHandshake +9.12%), against a +1% bar. Under partial trim, the default:

- **Root (R-a).** ILC runs `--defaultrooting`, and no go.* assembly is `IsTrimmable`. So every member of every go.*
  assembly in the closure is compiled, twins included: 15k twin state-machine methods (3.5 MB), twin members, and
  the GoTask machinery.
- **Root under full trim (R-b).** The same twins are kept by `GoExtensionHost`'s `DynamicallyAccessedMembers` on each
  package class (2,451 of 2,862 kept twins), +6.12 MB.
- **StringView (+22%)** is the same loop bytes moved to another 64-byte phase. **Startup (+4.4%)** is process wall
  time on a bigger image. Both go wherever the size goes.

## 2. The routes weighed

### Route 1: S-1 (twins in their own class, not an extension host) plus go.* marked `IsTrimmable`

Partial trim would then trim go.* the way full trim does. Size: the default image falls to the full-trim size
(PerfStartup 144.7 -> about 112 MB, before twins), well under the bar. But it changes the DEFAULT publish's semantics
for every program, which is PLAN-golib-full-trim's stage 5. That stage is not reached:

- **Seated:** stages 1-3 and the method-set keep (9.12).
- **Measured Go-equal under a full trim:** the package consumer, the Stringer, genprobe and c32 probes, i9's
  AotReflectGaps and checkdemo.
- **Never run:** the behavioral suite's reflection-heavy projects under a full trim (stage 5's own gate).
- **No full leg:** aot-smoke has only a partial leg. The consumer takes go.lib's `TrimMode=partial`.
- **Not settled:** the census that "exported methods only" (9.12) needs is not done, so its residual stays open.

**What breaks for users who reflect:** anything that reaches go.* members by `System.Reflection` rather than through
Go's `reflect` (`GetMethods` on a package class, a field of a type never boxed, a constructor no registry names). Go's
own reflection is covered by the registry, the method-set keep and the extension-host list, as far as stage 5 has
measured. **Verdict: the right long-term route, and not a .5 fix.** Its gate is days of AOT publishes, and it moves
every user's default.

### Route 2: S-1 plus the twins in a separate `IsTrimmable` assembly per package

**Blocked by the condition I named.** Types in the main assembly DO implement twin interfaces. The hidden twin
interface derives from the Go one, and an implementer forwards the slots whose target can park
(`TwinGenerator.IfaceEmit.cs`, 7a arm S: reflectlite's `rtype`, sync's `MutexжLocker`). Those forwarders are twin code
in the main assembly, and they call into the twin graph. The split would also add one assembly per twinned package, more
more loads at JIT start-up. **Rejected.**

### Route 3: two flavours inside each go.* package; plain by default, twinned when the consumer opts in

Each go.* nupkg carries both builds. The plain build sits where it does today (`lib/<tfm>`, `runtimes/<rid>/lib/<tfm>`).
The twinned build sits in a parallel tree (`twins/lib/<tfm>`, `twins/runtimes/<rid>/lib/<tfm>`). go.lib's
buildTransitive targets swap every go.* compile and runtime asset to the twinned tree when the consumer sets `GoTwins`.

- **Precedent:** this is the RID swap go.lib.targets already performs (its header: one nupkg per package, the
  reference flavour in `lib/`, each RID's assembly in `runtimes/<rid>/`, swapped at compile time).
- **Same identity:** both builds have the same assembly name and version. The twinned surface is a superset, since
  twins are added public members.
- **Non-opt-in program:** the image is byte-for-byte today's plain image, so +0% by construction, on every trim mode.
- **Opted-in program:** exactly the twinned assemblies it gets today, so no M:N regression.
- **Cost:**
  - the pack builds each flavour twice (5 RIDs -> 10 solution builds);
  - every go.* nupkg roughly doubles in size;
  - the swap targets and their guards;
  - release-smoke and aot-smoke legs for both flavours.
- **The owner's "packs ship twinned" ruling:** the .5 packs DO ship the twins, inside the same packages, for every
  consumer that opts in. The plain build is the default. I read that as honouring the ruling's intent, since opting
  in needs no source build, but the owner should confirm it in so many words.

## 3. Recommendation: route 3 for .5, route 1 (stage 5) after

Route 3 is the only route that meets "+1% for a non-opt-in program" by construction. It also leaves the default
publish's semantics and the opted-in M:N path exactly as measured today. Route 1 stays the target: once stage 5's
gate is green and go.* is trimmable, S-1 lets one flavour serve both, and the second flavour can be retired.

**Not in .5:** S-1 itself. Under route 3 a non-opt-in program carries no twins at all. S-1 only helps an opted-in
program that also chooses full trim, so it is a post-.5 nicety for the twin-generator owner.

## 4. The cut

1. **Pack (`push-nuget.ps1` and its merge):** build each RID flavour with `GoStdlibTwins=true` as well, and merge the
   twinned build into `twins/` in the same nupkg. A guard: every go.* nupkg either carries both trees with the same
   file list, or (golib, hand-owned packages with no twins) declares that it has one tree.
2. **go.lib.targets:** when `GoTwins` is true, swap go.* assets to `twins/`, next to the RID swap and composed with it,
   before compile and in the runtime asset list. golib itself has one flavour (it is never twinned).
3. **Source builds stay as they are:** `GoStdlibTwins` remains the in-tree switch; nothing changes for `-recurse` local
   references.
4. **Records:** CONSUMING page text (what opting in now pulls), the twin-ABI freeze note (the first twinned pack ships
   twins for good, per the O3 ruling), and NEWS.

**Owner lane:** the lane that owns `push-nuget.ps1` and release-smoke (COORD assigns), with P4 reviewing the `GoTwins`
contract. The twin generator does not change. **Size:** medium, about 2-3 lane days plus the hosted pack runs.
**Time to green:** about 3-4 days including two pack rehearsals.

## 5. Gates

- **T3 AOT size, re-measured as a PACK consumer.** The in-tree battery cannot see this fix: in-tree,
  `GoStdlibTwins=true` still twins src/core. So the gate is the Performance suite's 18 programs published Native AOT
  against a local feed of the dual-flavour packs, plain consumer, against the plain-only feed. Predicted: 0 bytes on
  all 18.
- **A twin census as a guard:** the plain consumer's map/mstat has no `ꞏtwin` symbol; the opted consumer's has them
  and starts through `RunMainꞏtwin`.
- **M:N:** the mn-platform kit and behavioral-mn with the opted consumer bound to the `twins/` assets from the feed,
  equal to today's in-tree twinned readings; the T4/T5 rows that ran in-tree, re-read once against the pack.
- **aot-smoke:** partial, plain consumer (the gate above) and opted consumer. G asks for a full-trim leg on the same
  consumer too: it costs one more publish, and it is the first piece of route 1's gate.
- **release-smoke** on all five RIDs, both flavours.

**StringView and Startup:** a non-opt-in image is byte-identical to the plain image, so both return to their plain
readings by construction. The battery's twins arm stops being the shape users get. An opted-in program keeps today's
size and placement, which T5 judged and which the owner accepted for opting in.
