# usage: uncmp2.pl go units-file: per unit of a WU run against Go's line: same / differs / DIED (no "alive").
use strict; my ($g, $u) = @ARGV; open my $G, '<', $g or die; my %go; while (<$G>) { s/\r?\n$//; $go{$1 + 0} = $_ if /^(\d+) / } my (%c, @l);
open my $U, '<', $u or die; while (<$U>) { s/\r?\n$//; my ($n, $rc, $rest) = /^(\d+) rc=(\S+) ?(.*)$/ or next; $n += 0; my $alive = $rest =~ /\|\d+ alive\|/;
  my $cl = !$alive ? 'DIED' : index($rest, $go{$n} . '|') == 0 ? 'same' : 'differs'; $c{$cl}++; $rest =~ s/\|\d+ alive\|.*$//; push @l, sprintf("%03d %s rc=%s %s", $n, $cl, $rc, substr($rest, 0, 400)) if $cl ne 'same' }
print join(', ', map { "$_ $c{$_}" } sort keys %c), "\n"; print "$_\n" for @l;
