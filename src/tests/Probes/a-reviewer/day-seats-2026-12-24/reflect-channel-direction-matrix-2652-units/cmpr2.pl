# usage: cmpr.pl go.txt name=file ... [--list CLASSPATTERN max] : pr1's units by class per arm, then the cross table.
# classes: same; REFUSED (Go runs, arm panics); THROUGH (Go panics, arm runs); text (both panic, other words); value (both run, other answer); none
use strict; my $g = shift; my (@names, %arm, $list, $max); while (@ARGV) { my $a = shift; if ($a eq '--list') { $list = shift; $max = shift; next } my ($n, $f) = split /=/, $a, 2; push @names, $n; my %h; if (open my $fh, '<', $f) { while (<$fh>) { s/\r?\n$//; $h{$1} = $2 if /^\d+ (.*?): (.*)$/ } } $arm{$n} = \%h }
my (%G, @order); open my $fh, '<', $g or die; while (<$fh>) { s/\r?\n$//; if (/^\d+ (.*?): (.*)$/) { $G{$1} = $2; push @order, $1 } }
sub cls { my ($go, $v) = @_; return 'none' unless defined $v; return 'same' if $v eq $go; my $gp = ($go =~ /^PANIC/) ? 1 : 0; my $vp = ($v =~ /^PANIC/) ? 1 : 0; return $gp && $vp ? 'text' : $gp ? 'THROUGH' : $vp ? 'REFUSED' : 'value' }
my (%tab, %ex);
for my $l (@order) { my $k = join ' | ', map { cls($G{$l}, $arm{$_}{$l}) } @names; $tab{$k}++; push @{$ex{$k}}, $l }
print join(' | ', @names), "\n"; for my $k (sort { $tab{$b} <=> $tab{$a} } keys %tab) { printf "%5d  %s\n", $tab{$k}, $k }
if (defined $list) { for my $k (sort keys %ex) { next unless $k =~ /$list/; print "== $k (", scalar @{$ex{$k}}, ")\n"; my $i = 0; for my $l (@{$ex{$k}}) { last if $i++ >= $max; print "   $l\n      go: $G{$l}\n", map { "      $_: " . ($arm{$_}{$l} // '-') . "\n" } @names } } }
