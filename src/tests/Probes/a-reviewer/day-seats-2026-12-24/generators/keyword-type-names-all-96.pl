# Writes a Go program with one unit per C# keyword used as a Go type name: a struct, a type defined over it, a chain,
# an embed, a method, conversions both ways.
my @names = qw(file required scoped fixed record value dynamic async await partial where yield get set add remove
  global managed unmanaged notnull when and or not with args field extension nameof on by into join let orderby select
  from group equals ascending descending alias allows object decimal sbyte ushort ulong event operator params readonly
  sealed virtual volatile checked unchecked base this class namespace using lock stackalloc typeof sizeof is as in out ref
  internal protected public private static abstract override extern implicit explicit delegate enum foreach do while
  try catch finally throw new null true false void char short long float double bool byte uint int);
my %goreserved = map { $_ => 1 } qw(select func var type go if else for range return switch case default break continue
  package import chan map struct interface defer goto fallthrough const);
my %gopredeclared = map { $_ => 1 } qw(true false new bool byte uint int float double);
print "// Types named like C# keywords: fields through a defined type, a chain and an embed.\npackage main\n\nimport \"fmt\"\n\n";
print "func show(n int, f func() string) { fmt.Printf(\"%04d %s\\n\", n, f()) }\n\n";
my $n = 0; my @units;
for my $k (@names) {
  next if $goreserved{$k} || $k eq "true" || $k eq "false" || $k eq "new" || $k eq "bool" || $k eq "byte" || $k eq "uint" || $k eq "int";
  $n++; my $u = sprintf("u%04d", $n); my $s = sprintf("%03d", $n);
  print "type $k struct {\n\tA int\n\tB string\n}\n\n";
  print "func (v $k) Sum() int { return v.A + len(v.B) }\n\n";
  print "type D$s $k\ntype C$s D$s\n\ntype E$s struct {\n\t$k\n\tC int\n}\n\ntype P$s struct {\n\t*$k\n\tItems []$k\n}\n\n";
  print "func $u() string {\n\tx := $k\{$n, \"$k\"}\n\td := D$s(x)\n\tc := C$s(d)\n\tc.A++\n\te := E$s\{x, 2}\n\te.B += \"!\"\n\tp := P$s\{&x, []$k\{$k(d), $k(c)}}\n\tp.A += 10\n";
  print "\treturn fmt.Sprint(d.A, d.B, c.A, $k(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf(\"%T %T %T\", x, d, e))\n}\n\n";
  push @units, "\tshow($n, $u)\n";
}
print "func main() {\n", @units, "}\n";
