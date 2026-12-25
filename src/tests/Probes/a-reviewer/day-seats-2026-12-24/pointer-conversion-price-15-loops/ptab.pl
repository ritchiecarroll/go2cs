# usage: ptab.pl label=file,file ... : the minimum ns of each line over the files of a label, one column a label
use strict; my (@lab, %m, @rows, %seen);
for my $a (@ARGV) { my ($l, $fs) = split /=/, $a, 2; push @lab, $l; for my $f (split /,/, $fs) { open my $fh, '<', $f or next; while (<$fh>) { s/\r?\n$//; if (/^(.*?)\s+([\d.]+) ns/) { my ($r, $v) = ($1, $2); push @rows, $r unless $seen{$r}++; $m{$l}{$r} = $v if !defined $m{$l}{$r} || $v < $m{$l}{$r} } } } }
printf "%-52s %s\n", '', join(' ', map { sprintf '%9s', $_ } @lab);
for my $r (@rows) { printf "%-52s %s\n", substr($r, 0, 52), join(' ', map { defined $m{$_}{$r} ? sprintf('%9.1f', $m{$_}{$r}) : sprintf('%9s', '-') } @lab) }
