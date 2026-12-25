# usage: pdiff.pl go.txt cs.txt "NN" : the parts (split at " | ") of unit NN that differ.
my ($g, $c, $u) = @ARGV; my %l;
for my $f ($g, $c) { open my $h, '<', $f or die; while (<$h>) { s/\r?\n$//; $l{$f} = $_ if /^\Q$u\E / } }
my @a = split / \| /, $l{$g}; my @b = split / \| /, $l{$c};
for my $i (0..$#a) { next if $a[$i] eq ($b[$i] // ''); print "  go: ", substr($a[$i], 0, 330), "\n  cs: ", substr($b[$i] // '(none)', 0, 330), "\n"; }
