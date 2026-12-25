# usage: tcmp.pl go base seat : rows keyed by the text before the first " | "; parts split at " | ".
use strict; my ($gf,$bf,$sf)=@ARGV; my (%g,%b,%s,@order);
sub rd { my ($f,$h,$keep)=@_; open my $fh,'<',$f or die "$f: $!"; while(<$fh>){ s/\r?\n$//; next unless / -> /; my ($k,$rest)=split / \| /,$_,2; $h->{$k}=$rest; push @order,$k if $keep; } }
rd($gf,\%g,1); rd($bf,\%b,0); rd($sf,\%s,0);
my %c; my (@reg,@cure,%regop,%cureop,%bothop);
for my $k (@order){ my @gp=split / \| /,$g{$k};
  my $bm=!defined $b{$k}; my $sm=!defined $s{$k};
  if($bm||$sm){ $c{"rows missing: base ".($bm?1:0)." seat ".($sm?1:0)}++; next if $bm && $sm; }
  my @bp=defined $b{$k}?split(/ \| /,$b{$k}):(); my @sp=defined $s{$k}?split(/ \| /,$s{$k}):();
  for my $i (0..$#gp){ my ($op)=$gp[$i]=~/^(\w+)/; my $bo=defined $bp[$i] && $bp[$i] eq $gp[$i]; my $so=defined $sp[$i] && $sp[$i] eq $gp[$i];
    next if $bm||$sm; $c{parts}++;
    if($bo&&$so){$c{"both right"}++} elsif($bo&&!$so){$c{"RIGHT ON BASE, WRONG ON SEAT"}++; $regop{$op}++; push @reg,"$k | go: $gp[$i] | seat: ".($sp[$i]//'')} elsif(!$bo&&$so){$c{"cured"}++; $cureop{$op}++; push @cure,"$k | go: $gp[$i] | base: ".($bp[$i]//'')} else {$c{"wrong on both"}++; $bothop{$op}++; $c{"wrong on both, and different"}++ if ($bp[$i]//'') ne ($sp[$i]//'')} } }
print "$_: $c{$_}\n" for sort keys %c;
print "regressed by op: ".join(' ',map{"$_=$regop{$_}"}sort keys %regop)."\n"; print "cured by op: ".join(' ',map{"$_=$cureop{$_}"}sort keys %cureop)."\n"; print "wrong on both by op: ".join(' ',map{"$_=$bothop{$_}"}sort keys %bothop)."\n";
open my $o,'>',"$sf.regressed" or die; print $o "$_\n" for @reg; close $o; open $o,'>',"$sf.cured" or die; print $o "$_\n" for @cure; close $o;
