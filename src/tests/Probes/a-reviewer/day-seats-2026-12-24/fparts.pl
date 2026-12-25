# usage: fparts.pl go old new: the func-type program by PART of a line (split at " | "): parts right on old and wrong on new, by aspect and part; and parts wrong on both.
use strict; my ($g, $b, $s) = @ARGV; sub rd { open my $f, '<', $_[0] or die "$_[0]"; my @l = map { s/\r?\n$//r } <$f>; \@l } my ($G, $B, $S) = (rd($g), rd($b), rd($s)); my (%reg, %ex, %both, %cured, $nreg, $nboth, $ncured, $same);
for my $i (0 .. $#$G) { my ($k, $gv) = $G->[$i] =~ /^(.*?): (.*)$/ or next; my ($bv) = ($B->[$i] // '') =~ /^.*?: (.*)$/; my ($sv) = ($S->[$i] // '') =~ /^.*?: (.*)$/; $bv //= '(none)'; $sv //= '(none)';
  my ($as) = $k =~ /, ([^,]+)$/; my @gp = split / \| /, $gv; my @bp = split / \| /, $bv; my @sp = split / \| /, $sv;
  for my $j (0 .. $#gp) { my ($x, $y, $z) = ($gp[$j], $bp[$j] // '(none)', $sp[$j] // '(none)'); my $key = "$as, part " . ($j + 1);
    if ($y eq $x && $z ne $x) { $reg{$key}++; $nreg++; push @{ $ex{$key} }, "$k\n      go:  $x\n      old: $y\n      new: $z\n" if @{ $ex{$key} // [] } < 2 }
    elsif ($y ne $x && $z ne $x) { $both{$key}++; $nboth++ } elsif ($y ne $x) { $cured{$key}++; $ncured++ } else { $same++ } } }
print "parts: right on both $same, cured $ncured, wrong on both $nboth, RIGHT ON OLD AND WRONG ON NEW $nreg\n";
print "-- right on old, wrong on new:\n"; for (sort { $reg{$b} <=> $reg{$a} } keys %reg) { printf "%5d %s\n", $reg{$_}, $_; print substr($_, 0, 700) for @{ $ex{$_} } }
print "-- wrong on both: ", join('; ', map { "$_ $both{$_}" } sort { $both{$b} <=> $both{$a} } keys %both), "\n";
