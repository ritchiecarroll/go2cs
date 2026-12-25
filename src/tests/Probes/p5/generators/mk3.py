import sys
d=sys.argv[1]
new='''  def swp(s,d):
    t=R.choice(['T','T','S1','S1','A','AS']); ps=s.paths(t);
    if not ps: return s.stmt0(d)
    P=lambda: R.choice(ps)
    p,q,r=P(),P(),P(); n,nt=s.anyv(); k=R.randint(0,13); s.c+=1; c=s.c; ty=TY[t]
    if k<=1: s.w('%s, %s = %s, %s'%(p,q,q,p)); s.mutate(p,t)
    elif k==2: s.w('%s, %s, %s = %s, %s, %s'%(p,q,r,q,r,p)); s.mutate(q,t)
    elif k==3:
      o=R.choice(s.paths('S1')); s.w('ret, %s = %s, ret'%(o,o)); s.mutate(o,'S1'); s.w('show("sw%d", ret)'%c); s.mutate('ret','S1'); s.w('show("sx%d", %s)'%(c,o))
    elif k==4: s.w('sa%d, sb%d := %s, %s'%(c,c,p,q)); s.mutate(p,t); s.w('sa%d, sb%d = sb%d, sa%d'%(c,c,c,c)); s.mutate('sa%d'%c,t); s.w('show("sa%d", sa%d); show("sb%d", sb%d)'%(c,c,c,c))
    elif k==5:
      o=R.choice(s.paths('S1')); u=R.choice(s.paths('S1')); a=['%s'%o,'%s.X'%o]; b=[u,R.choice(s.paths('T'))]
      if R.random()<.5: a.reverse(); b.reverse()
      s.w('%s, %s = %s, %s'%(*a,*b)); s.mutate(u,'S1')
    elif k==6: s.w('mm%d := map[int]%s{1: %s}; var ok%d bool; %s, ok%d = mm%d[1]; _ = ok%d'%(c,ty,p,c,q,c,c,c)); s.mutate(q,t); s.w('show("mm%d", mm%d)'%(c,c)); s.w('mm%d[1], %s = %s, mm%d[1]'%(c,q,r,c)); s.mutate(q,t); s.mutate(r,t); s.w('show("mn%d", mm%d)'%(c,c))
    elif k==7: s.w('ss%d := []%s{%s, %s, %s}; ss%d[0], ss%d[2] = ss%d[2], ss%d[0]'%(c,ty,p,q,r,c,c,c,c)); s.mutate('ss%d[0]'%c,t); s.w('%s, ss%d[1] = ss%d[1], %s'%(p,c,c,p)); s.mutate('ss%d[1]'%c,t); s.mutate(p,t); s.w('show("ss%d", ss%d)'%(c,c))
    elif k==8: s.w('func() { %s, %s = %s, %s }()'%(p,q,q,p)); s.mutate(q,t)
    elif k==9: s.w('%s, %s = func() (a, b %s) { a, b = %s, %s; a, b = b, a; return }()'%(p,q,ty,p,q)); s.mutate(p,t)
    elif k==10: s.w('ra%d := [2]%s{%s, %s}; for _, %s = range ra%d {'%(c,ty,p,q,r,c)); s.ind+=1; s.mutate(r,t); s.ind-=1; s.w('}'); s.w('show("ra%d", ra%d)'%(c,c))
    elif k==11: s.w('ca%d := make(chan %s, 1); ca%d <- %s'%(c,ty,c,p)); s.mutate(p,t); s.w('%s = <-ca%d'%(q,c)); s.mutate(q,t)
    elif k==12: s.w('ia%d := any(%s); %s, _ = ia%d.(%s)'%(c,p,q,c,ty)); s.mutate(q,t); s.w('show("ia%d", ia%d)'%(c,c))
    elif k==13: s.w('pa%d, pb%d := &%s, &%s; *pa%d, *pb%d = *pb%d, *pa%d'%(c,c,p,q,c,c,c,c)); s.mutate(p,t); s.w('show("pb%d", *pb%d)'%(c,c))
  def stmt(s,d=0):
    if R.random()<.55: s.swp(d)
    else: s.stmt0(d)
  def stmt0(s,d=0):
'''
for a,b in (('ggen.py','ggen3.py'),('ggen2.py','ggen4.py')):
    t=open(f'{d}/{a}').read(); assert t.count('  def stmt(s,d=0):\n')==1
    open(f'{d}/{b}','w').write(t.replace('  def stmt(s,d=0):\n',new))
