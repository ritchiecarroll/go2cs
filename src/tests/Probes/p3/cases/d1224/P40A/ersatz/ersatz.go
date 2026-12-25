package ersatz

type Return interface{}

type Ret interface{}

type Mark struct{ M int }

type Num2 = int

type Text = string

type Pick interface{ Pick() string }

type Rows = []Return

func Of(v int) Return { return v }

func All(vs ...Return) Rows { return vs }

func Show(m Mark) int { return m.M }
