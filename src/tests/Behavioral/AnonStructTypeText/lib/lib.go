package lib

type Inner struct{ C int }

type Namer interface{ Name() string }
