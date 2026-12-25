# gen.py SEED DIR: a module of random packages, files, sockets, FIFOs and links; each package's test lists the whole module's regular files
import os,random,socket,sys,hashlib,shutil
seed,out=int(sys.argv[1]),sys.argv[2]; r=random.Random(seed); shutil.rmtree(out,ignore_errors=True); os.makedirs(out); os.chdir(out)
w=lambda p,s:(os.makedirs(os.path.dirname(p) or '.',exist_ok=True),open(p,'w').write(s))
w('go.mod','module example.com/rm%d\n\ngo 1.26\n'%seed)
dirs=['p%d'%i for i in range(r.randint(2,4))]; dirs+=[r.choice(dirs)+'/sub%d'%i for i in range(r.randint(0,2))]
allDirs=list(dirs)
for d in dirs:
    for x in range(r.randint(0,3)): allDirs.append(d+'/'+r.choice(['testdata','data','bin','obj','.hid','vendor_x'])+('/n%d'%x if r.random()<.5 else ''))
files={}
for d in allDirs+['.']:
    for x in range(r.randint(0,4)):
        p=os.path.normpath('%s/f%d.%s'%(d,x,r.choice(['txt','json','sock','dat','']))) ; s='%d'%r.getrandbits(40)*r.randint(0,30); w(p,s); files[p]=s
kinds={}
regular=list(files)
for x in range(r.randint(3,8)):
    d=r.choice(allDirs+['.']); os.makedirs(d,exist_ok=True); p=os.path.normpath('%s/s%d'%(d,x)); k=r.choice(['sock','fifo','broken','loop','filelink','dirlink'])
    if k!='sock' and k!='fifo' and '/testdata' in p: continue
    if k=='sock': c=os.getcwd(); os.chdir(d); q=socket.socket(socket.AF_UNIX); q.bind('s%d'%x); q.close(); os.chdir(c)
    elif k=='fifo': os.mkfifo(p)
    elif k=='broken': os.symlink('nowhere%d'%x,p)
    elif k=='loop': os.symlink('s%d'%x,p)
    elif k=='filelink' and regular: os.symlink(os.path.relpath(r.choice(regular),d),p)
    elif k=='dirlink': os.symlink(os.path.relpath(allDirs[0],d),p)
    kinds[p]=k
for i,d in enumerate(dirs):
    w(d+'/a.go','package %s\n\nfunc N() int { return %d }\n'%(d.split('/')[-1],i))
    up='../'*(d.count('/')+1)
    w(d+'/a_test.go','''package %s

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

var want = map[string]string{
%s}

func TestFiles(t *testing.T) {
	for name, sum := range want {
		b, err := os.ReadFile(filepath.Join("%s", name))
		if err != nil {
			t.Error(err)
		} else if got := fmt.Sprintf("%%x", sha256.Sum256(b)); got != sum {
			t.Errorf("%%s: %%s, want %%s", name, got, sum)
		}
	}
	n := 0
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return err
	})
	if n < 2 {
		t.Errorf("%%d regular files", n)
	}
	if N() != %d {
		t.Error(N())
	}
}
'''%(d.split('/')[-1],''.join('\t%s: "%s",\n'%('"'+f+'"',hashlib.sha256(s.encode()).hexdigest()) for f,s in sorted(files.items()) if '/bin' not in f and '/obj' not in f),up,i))
print(seed,len(dirs),'packages',len(files),'files',sorted(kinds.items()))
