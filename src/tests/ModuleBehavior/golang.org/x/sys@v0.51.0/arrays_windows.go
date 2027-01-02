package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

func fill(a *[8]byte)        { a[7] = 44; a[0]++ }
func first(a [8]byte) byte   { a[0]++; return a[0] }
func set(p *byte, v byte)    { *p = v }
func name(u []uint16) string { return windows.UTF16ToString(u) }

func guid() {
	g, err := windows.GUIDFromString("{00112233-4455-6677-8899-aabbccddeeff}")
	fmt.Println(g, err, g.Data4)
	h := g
	h.Data4[0] = 1
	fmt.Println(g == h, g.Data4, h.Data4, g.Data4 == h.Data4)
	fill(&g.Data4)
	set(&g.Data4[2], 7)
	p := &g.Data4
	p[3] = 9
	s := g.Data4[4:]
	s[0] = 10
	fmt.Println(g.Data4, *p, s, first(g.Data4), g.Data4[0])
	m := map[windows.GUID]string{g: "g", h: "h"}
	fmt.Println(m[g], m[h], len(m))
	l := windows.GUID{Data1: 1, Data4: [8]byte{1, 2, 3}}
	for i, v := range l.Data4 {
		l.Data4[7-i] = v
	}
	fmt.Println(l, unsafe.Sizeof(l))
}

func processes() {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	fmt.Println(err)
	defer windows.CloseHandle(snapshot)
	var e, self windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snapshot, &e); err == nil; err = windows.Process32Next(snapshot, &e) {
		if e.ProcessID == windows.GetCurrentProcessId() {
			self = e
		}
	}
	fmt.Println(err == windows.ERROR_NO_MORE_FILES, len(name(self.ExeFile[:])) > 4, self.ExeFile != e.ExeFile)
	copyOf := self
	copyOf.ExeFile[0] = 0
	fmt.Println(name(copyOf.ExeFile[:]) == "", name(self.ExeFile[:]) == "")
}

func structs() {
	guid()
	processes()
	var z windows.Timezoneinformation
	_, err := windows.GetTimeZoneInformation(&z)
	y := z
	y.StandardName[0] = 'Q'
	fmt.Println(err, name(z.StandardName[:]) != "", name(y.StandardName[:])[:1], z == y)
	v := windows.RtlGetVersion()
	fmt.Println(v.MajorVersion >= 10, len(v.CsdVersion))
}
