# usage: cutunits.pl "04 08 12" < main.go > out.go : removes the numbered units, the function pc and the slice prs.
my %cut = map { $_ => 1 } split ' ', shift;
local $/; my $s = <STDIN>;
$s =~ s/^\trun\("(\d\d) [^\n]*?\}\)\n/$cut{$1} ? "" : $&/mge;                      # one-line units
$s =~ s/^\trun\("(\d\d) [^\n]*func\(\) \{\n(?:\t\t[^\n]*\n)+\t\}\)\n/$cut{$1} ? "" : $&/mge;   # units over several lines
$s =~ s/^\tpc := func\(p pair\[pt, \[2\]int\]\) pair\[pt, \[2\]int\] \{\n(?:\t\t[^\n]*\n)+\t\}\n//m;
$s =~ s/^\tprs := [^\n]*\n//m;
print $s;
