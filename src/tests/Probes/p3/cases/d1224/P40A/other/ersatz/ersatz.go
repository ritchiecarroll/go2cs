package ersatz

type Return interface{}

type Ret = any

type Mark interface{}

type Num2 = int64

type Text string

type Pick interface{ Pick() string }

type Rows = []Return

func Of(v int) Return { return -v }

func All(vs ...Return) Rows { return append(Rows{"other"}, vs...) }

func Show(m Mark) string { return "mark" }
