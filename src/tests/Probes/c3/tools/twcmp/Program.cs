using System; using System.IO; using System.Linq; using System.Collections.Generic; using System.Reflection.Metadata; using System.Reflection.PortableExecutable;
// every method whose name ends in ꞏtwin, with the kind its attributes give it
static SortedDictionary<string,string> Read(string dll) {
  var d = new SortedDictionary<string,string>(StringComparer.Ordinal); using var pe = new PEReader(File.OpenRead(dll)); var r = pe.GetMetadataReader();
  foreach (var h in r.MethodDefinitions) { var m = r.GetMethodDefinition(h); var n = r.GetString(m.Name); if (!n.EndsWith("ꞏtwin")) continue;
    var t = r.GetTypeDefinition(m.GetDeclaringType()); string tn = r.GetString(t.Name); while (!t.GetDeclaringType().IsNil) { t = r.GetTypeDefinition(t.GetDeclaringType()); tn = r.GetString(t.Name) + "." + tn; }
    string kind = "twin"; foreach (var a in m.GetCustomAttributes()) { var c = r.GetCustomAttribute(a).Constructor; if (c.Kind == HandleKind.MemberReference) { var p = r.GetMemberReference((MemberReferenceHandle)c).Parent; if (p.Kind == HandleKind.TypeReference && r.GetString(r.GetTypeReference((TypeReferenceHandle)p).Name) == "GoParkForwarderAttribute") kind = "forwarder"; } }
    bool pub = (m.Attributes & System.Reflection.MethodAttributes.MemberAccessMask) == System.Reflection.MethodAttributes.Public; var sig = r.GetBlobReader(m.Signature); sig.ReadByte(); string key = tn + "::" + n + "/" + sig.ReadCompressedInteger(); d[key] = (d.TryGetValue(key, out var o) ? o + "," : "") + (pub ? "public " : "") + kind; }
  return d; }
// twcmp <packages folder> <version> <linux|win|osx> <folder of built dlls>...   or   twcmp pair <old folder> <new folder>
int awaits = 0, read = 0, fewer = 0, more = 0, asm = 0, same = 0, total = 0;
// every path with /, on Windows too: the filters below read it
IEnumerable<string> Files(string dir, string pattern) => Directory.GetFiles(dir, pattern, SearchOption.AllDirectories).Select(f => f.Replace('\\', '/'));
Dictionary<string,string> Built(IEnumerable<string> dirs, string pattern) => dirs.SelectMany(x => Files(x, pattern)).Where(f => !f.Contains("/ref/") && !f.Contains("/refint/") && !f.Contains("/obj/")).GroupBy(f => Path.GetFileName(f)).ToDictionary(g => g.Key, g => g.OrderByDescending(File.GetLastWriteTimeUtc).First());
var pairs = new List<(string name, string old, string now)>();
if (args[0] == "pair") { var o = Built(new[] { args[1] }, "*.dll"); var n = Built(new[] { args[2] }, "*.dll"); foreach (var k in o.Keys.Intersect(n.Keys).OrderBy(x => x, StringComparer.Ordinal)) if (!k.StartsWith("go.") && k != "golib.dll" && !k.StartsWith("Microsoft.") && !k.StartsWith("System.")) pairs.Add((k, o[k], n[k])); }
else foreach (var (name, file) in Built(args.Skip(3), "go.*.dll").OrderBy(x => x.Key, StringComparer.Ordinal)) { var dir = Path.Combine(args[0], Path.GetFileNameWithoutExtension(name).ToLowerInvariant(), args[1]); if (!Directory.Exists(dir)) { Console.WriteLine("no package for " + name); continue; }
  // a package of one build for every system has its dll in lib, one with a build for each in runtimes/<system>-x64
  var all = Files(dir, name).ToArray(); var old = all.FirstOrDefault(f => f.Contains("/" + args[2] + "-x64/")) ?? all.FirstOrDefault(f => f.Contains("/lib/") && !f.Contains("/runtimes/")); if (old == null) { Console.WriteLine("no dll for " + name); continue; } pairs.Add((name, old, file)); }
foreach (var (name, old, file) in pairs) { asm++; var a = Read(old); var b = Read(file);
  foreach (var k in a.Keys.Union(b.Keys).OrderBy(x => x, StringComparer.Ordinal)) { total++; a.TryGetValue(k, out var x); b.TryGetValue(k, out var y); if (x == y) same++; else Console.WriteLine($"{(x == null ? "NEW " : y == null ? "GONE" : "KIND")} {name} {k}: {x ?? "none"} -> {y ?? "none"}"); }
  var p = Awaits(old); var q = Awaits(file); foreach (var (k, l) in p.OrderBy(x => x.Key, StringComparer.Ordinal)) { read++; int na = l.Count(x => x == "GetAwaiter"); awaits += na; var n = q.TryGetValue(k, out var f) ? f : new List<string>(); int nb = n.Count(x => x == "GetAwaiter"); if (nb < na) fewer++; if (nb > na) more++;
    var lost = new List<string>(); foreach (var g in l.GroupBy(x => x)) for (int i = n.Count(x => x == g.Key); i < g.Count(); i++) lost.Add(g.Key); var won = new List<string>(); foreach (var g in n.GroupBy(x => x)) for (int i = l.Count(x => x == g.Key); i < g.Count(); i++) won.Add(g.Key);
    if (nb != na || lost.Count > 0) Console.WriteLine($"{(nb < na ? "LESS" : "WAIT")} {name} {k}: {na} -> {nb} awaits, lost [{string.Join(" ", lost)}] new [{string.Join(" ", won)}]"); } }
Console.WriteLine($"{read} functions with async code, {awaits} awaits in the old ones, {fewer} functions with fewer, {more} with more"); Console.WriteLine($"{asm} assemblies, {total} twins in either, {same} the same");

// The awaits in one async twin: GetAwaiter calls in its state machine's MoveNext, and the twins and waits by name.
static Dictionary<string,List<string>> Awaits(string dll) {
  var res = new Dictionary<string,List<string>>(StringComparer.Ordinal); using var pe = new PEReader(File.OpenRead(dll)); var r = pe.GetMetadataReader();
  string TN(TypeDefinitionHandle h) { var t = r.GetTypeDefinition(h); string n = r.GetString(t.Name); while (!t.GetDeclaringType().IsNil) { t = r.GetTypeDefinition(t.GetDeclaringType()); n = r.GetString(t.Name) + "." + n; } return n; }
  string Name(EntityHandle h) { switch (h.Kind) { case HandleKind.MethodDefinition: return r.GetString(r.GetMethodDefinition((MethodDefinitionHandle)h).Name); case HandleKind.MemberReference: return r.GetString(r.GetMemberReference((MemberReferenceHandle)h).Name); case HandleKind.MethodSpecification: return Name(r.GetMethodSpecification((MethodSpecificationHandle)h).Method); } return ""; }
  var one = new Dictionary<int,System.Reflection.Emit.OpCode>(); foreach (var f in typeof(System.Reflection.Emit.OpCodes).GetFields()) { var o = (System.Reflection.Emit.OpCode)f.GetValue(null); one[(ushort)o.Value] = o; }
  foreach (var th in r.TypeDefinitions) { var t = r.GetTypeDefinition(th); string n = r.GetString(t.Name); if (!n.Contains(">d") || n[0] != '<') continue; string of = System.Text.RegularExpressions.Regex.Replace(n, "^<+([^<>]*)>.*$", "$1");
    foreach (var mh in t.GetMethods()) { var m = r.GetMethodDefinition(mh); if (r.GetString(m.Name) != "MoveNext" || m.RelativeVirtualAddress == 0) continue;
      var il = pe.GetMethodBody(m.RelativeVirtualAddress).GetILReader(); var l = new List<string>();
      while (il.RemainingBytes > 0) { int c = il.ReadByte(); if (c == 0xFE) c = 0xFE00 | il.ReadByte(); var o = one[c];
        switch (o.OperandType) { case System.Reflection.Emit.OperandType.InlineNone: break; case System.Reflection.Emit.OperandType.ShortInlineBrTarget: case System.Reflection.Emit.OperandType.ShortInlineI: case System.Reflection.Emit.OperandType.ShortInlineVar: il.ReadByte(); break; case System.Reflection.Emit.OperandType.InlineVar: il.ReadInt16(); break; case System.Reflection.Emit.OperandType.InlineI8: case System.Reflection.Emit.OperandType.InlineR: il.ReadInt64(); break; case System.Reflection.Emit.OperandType.InlineSwitch: int k = il.ReadInt32(); il.Offset += 4 * k; break;
          case System.Reflection.Emit.OperandType.InlineMethod: string q = Name(System.Reflection.Metadata.Ecma335.MetadataTokens.EntityHandle(il.ReadInt32())); if (q == "GetAwaiter" || q.Contains('ꞏ') && !q.Contains('<')) l.Add(q); break; default: il.ReadInt32(); break; } }
      string key = System.Text.RegularExpressions.Regex.Replace(TN(t.GetDeclaringType()), "\\.<>c.*$", "") + "::" + of; if (res.TryGetValue(key, out var e)) e.AddRange(l); else res[key] = l; } }
  return res; }
