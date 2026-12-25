# usage: swgen.pl seed count > main.go -- units of one switch each, most with fallthroughs, whose labels do not exclude one
# another: conditions, calls that record their evaluation, variables, constants of several types under an interface tag;
# with break, continue, goto, return and panic out of the clauses, a labelled switch, a loop, a nested switch, an init
# statement, and a switch that ends a function with a result. Each unit runs x = 0..9 and prints the trace of each.
use strict; my ($seed, $count) = @ARGV; srand($seed);
sub r { int(rand($_[0])) }
sub pick { $_[r(scalar @_)] }
sub shuffled { my @a = @_; for (my $i = $#a; $i > 0; $i--) { my $j = r($i + 1); @a[$i, $j] = @a[$j, $i] } @a }
my ($nmc, %use, $needrec);
sub nm { chr(ord('a') + ($nmc++ % 26)) }
sub cond { my ($v) = @_; my $k = r(11); my $t = r(12);
  return "$v < $k" if $t < 3;
  return "$v > $k" if $t == 3;
  return "c($v < $k, \"" . nm() . "\")" if $t < 7;
  return "$v%2 == " . r(2) if $t == 7;
  return "func() bool { tr += \"" . nm() . "\"; return $v > $k }()" if $t == 8;
  return "anyOf($v, []int{" . join(", ", map { r(10) } 1 .. (1 + r(3))) . "}...)" if $t == 9;
  return "c($v >= $k, \"" . nm() . "\") && c($v < " . ($k + 3) . ", \"" . nm() . "\")" if $t == 10;
  $needrec = 1; return "dv($v, $k) > " . r(4);
}
sub label { my ($kind, $pool) = @_; my $t = r(10);
  if ($kind eq 'var') { my $k = r(10); return "lv($k, \"" . nm() . "\")" if $t < 5; return "k$k" if $t < 8; }
  if ($kind eq 'ifacemix' && $t < 4) { return "av(" . pick('1', '"s"', '2.5', 'nil', 'int64(1)', 'true', '2') . ", \"" . nm() . "\")" }
  if ($kind eq 'strmix' && $t < 5) { return "ls(\"" . pick('a' .. 'e') . "\", \"" . nm() . "\")" }
  return shift @$pool;
}
sub gen_switch { my ($ind, $depth, $ctx, $v) = @_;
  my $kind = pick(qw(none none none none const var var var iface ifacemix str strmix));
  my $n = 2 + r(5); my $ret = $ctx->{ret} && $depth == 0;
  my $defpos = ($ret || r(10) < 6) ? r($n) : -1;
  my ($hdr, $cv) = ('', $v); my @pool;
  if ($kind eq 'none') { if (r(4) == 0) { $hdr = "switch y$depth := $v + 1; {"; $cv = "y$depth" } else { $hdr = "switch {" } }
  elsif ($kind eq 'const' || $kind eq 'var') { my $t = r(4); @pool = shuffled(0 .. 13);
    $hdr = $t == 0 ? "switch tv($v) {" : $t == 1 ? "switch y$depth := $v % 7; y$depth {" : "switch $v {" }
  elsif ($kind =~ /^iface/) { $hdr = "switch pv($v) {"; @pool = shuffled('1', '"s"', '2.5', 'nil', 'int64(1)', 'true', "'r'", 'uint8(1)', '"t"', '2', 'false', '1.5', 'int32(1)', '0') }
  else { $hdr = "switch sv($v) {"; @pool = shuffled(map { "\"$_\"" } 'a' .. 'n') }
  my @out = ("$ind$hdr"); my $ftprob = pick(0, 3, 5, 5, 7);
  for my $i (0 .. $n - 1) {
    my $id = $depth == 0 ? "$i" : chr(ord('A') + $i);
    if ($i == $defpos) { push @out, "${ind}default:" }
    else { my $nl = r(10) < 3 ? 2 : 1; my @ls = map { $kind eq 'none' ? cond($cv) : label($kind, \@pool) } 1 .. $nl;
      push @out, "${ind}case " . join(", ", @ls) . ":" }
    my $b = "$ind\t"; push @out, "${b}tr += \"$id\"";
    my $ft = ($i < $n - 1) && r(10) < $ftprob;
    if (r(10) < 4) { my $m = r(3); my $k = r(10); my @opts = ('ret', 'panic', 'innerfor');
      push @opts, 'break', 'break' unless $ret;
      push @opts, 'cont', 'brkloop', 'contloop' if $ctx->{loop};
      push @opts, 'brksw', 'brksw' if $ctx->{swlabel};
      push @opts, 'goto', 'goto' if $ctx->{goto};
      my $o = pick(@opts);
      if ($o eq 'ret') { push @out, "${b}if x == $k {", "$b\treturn \"r$id\"", "$b}" }
      elsif ($o eq 'panic') { $needrec = 1; push @out, "${b}if x == $k {", "$b\tpanic(\"p\")", "$b}" }
      elsif ($o eq 'innerfor') { push @out, "${b}for j := 0; j < 3; j++ {", "$b\tif j == 1 {", "$b\t\tcontinue", "$b\t}", "$b\tif j == 2 {", "$b\t\tbreak", "$b\t}", "$b\ttr += \"j\"", "$b}" }
      elsif ($o eq 'break') { push @out, "${b}if x%3 == $m {", "$b\tbreak", "$b}" }
      elsif ($o eq 'cont') { push @out, "${b}if x%3 == $m {", "$b\tcontinue", "$b}" }
      elsif ($o eq 'brkloop') { $use{loop} = 1; push @out, "${b}if i == 1 {", "$b\tbreak loop", "$b}" }
      elsif ($o eq 'contloop') { $use{loop} = 1; push @out, "${b}if x%3 == $m {", "$b\tcontinue loop", "$b}" }
      elsif ($o eq 'brksw') { $use{sw} = 1; push @out, "${b}if x%3 == $m {", "$b\tbreak sw", "$b}" }
      elsif ($o eq 'goto') { $use{done} = 1; push @out, "${b}if x%4 == $m {", "$b\tgoto done", "$b}" }
    }
    push @out, gen_switch($b, 1, $ctx, $v) if $depth == 0 && r(10) < 2;
    push @out, "${b}tr += \"+\"" if r(2);
    if ($ft) { push @out, "${b}fallthrough" } elsif ($ret) { push @out, "${b}return \"$id\"" }
  }
  push @out, "$ind}"; return @out;
}
print "// Generated: one switch a unit, with fallthroughs and labels that do not exclude one another.\npackage main\n\nimport \"fmt\"\n\n";
print "var tr string\n\nvar k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 = 0, 1, 2, 3, 4, 5, 6, 7, 8, 9\n\n";
print "func c(b bool, n string) bool { tr += n; return b }\nfunc lv(v int, n string) int { tr += n; return v }\nfunc ls(v string, n string) string { tr += n; return v }\n";
print "func av(v any, n string) any { tr += n; return v }\nfunc tv(v int) int { tr += \"T\"; return v }\nfunc dv(v, k int) int { return 12 / (v - k) }\n";
print "func anyOf(v int, ks ...int) bool {\n\tfor _, k := range ks {\n\t\tif k == v {\n\t\t\treturn true\n\t\t}\n\t}\n\treturn false\n}\n";
print "func pv(x int) any {\n\treturn []any{1, \"s\", 2.5, nil, int64(1), true, 'r', uint8(1), \"t\", 2, false, 1.5}[x%12]\n}\n";
print "func sv(x int) string { return []string{\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\"}[x%7] }\n";
print "func rec(r *string) {\n\tif e := recover(); e != nil {\n\t\ttr += \"!\"\n\t\t*r = \"panic\"\n\t}\n}\n\n";
print "func show(id int, f func() string) { fmt.Printf(\"%04d %s\\n\", id, f()) }\n\n";
my @ids;
for my $u (1 .. $count) { my $id = sprintf("%04d", $u); push @ids, $id; $nmc = 0; %use = (); $needrec = r(10) < 2;
  my %ctx = (ret => r(100) < 15);
  unless ($ctx{ret}) { $ctx{loop} = r(10) < 3; $ctx{swlabel} = r(10) < 4; $ctx{goto} = r(10) < 3 }
  my @sw = gen_switch($ctx{loop} ? "\t\t" : "\t", 0, \%ctx, $ctx{loop} ? 'z' : 'x');
  print "func u$id() string {\n\tout := \"\"\n\tfor x := 0; x < 10; x++ {\n\t\ttr = \"\"\n\t\tr := h$id(x)\n\t\tout += tr + \"=\" + r + \";\"\n\t}\n\treturn out\n}\n\n";
  print "func h$id(x int) (r string) {\n"; print "\tdefer rec(&r)\n" if $needrec;
  if ($ctx{loop}) { print "loop:\n" if $use{loop}; print "\tfor i := 0; i < 3; i++ {\n\t\tz := x + i\n"; print "\tsw:\n" if $use{sw}; print join("\n", @sw), "\n\t\ttr += \",\"\n\t}\n" }
  else { print "sw:\n" if $use{sw}; print join("\n", @sw), "\n" }
  unless ($ctx{ret}) { print "\ttr += \".\"\n"; print "done:\n\ttr += \"#\"\n" if $use{done}; print "\treturn \"v\"\n" }
  print "}\n\n";
}
print "func main() {\n"; print "\tshow(" . ($_ + 0) . ", u$_)\n" for @ids; print "}\n";
