# lists, per program, writes to a shadow name inside the literal that initialises it
use utf8; binmode(STDIN, ':utf8'); binmode(STDOUT, ':utf8');
my $pid = '???'; my @open;  # [indent, name, startline]
while (<STDIN>) {
  chomp; my $l = $_;
  if ($l =~ /static void p(\d\d\d)\(\)/) { $pid = $1; @open = (); }
  my ($ind) = $l =~ /^(\s*)/; my $n = length($ind);
  @open = grep { !($n <= $_->[0] && $l =~ /^\s*\}/ && $. > $_->[2]) } @open;
  for my $o (@open) {
    my $nm = quotemeta($o->[1]);
    if ($l =~ /^\s*Ꮡ?$nm(\.ValueSlot|\.Value)?\s*[-+*\/%|^&]?=[^=]/ || $l =~ /^\s*\([^=]*\b$nm\b[^=]*\) = \(/) { my $t = $l; $t =~ s/^\s+//; print "$pid $. $o->[1] :: ", substr($t, 0, 90), "\n"; }
  }
  if ($l =~ /^\s*(?:nint|var|\@string|bool|ref var) (\w+Δ\d+) = (?:ref )?(?:heap\()?func\(/) { push @open, [$n, $1, $.]; }
  elsif ($l =~ /^\s*(?:nint|var|\@string|bool) (\w+Δ\d+) = \w+\(\[GoFunc/) { push @open, [$n, $1, $.]; }
}
