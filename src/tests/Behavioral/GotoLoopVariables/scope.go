package main

import "fmt"

func open(n int) error {
	if n < 0 {
		return fmt.Errorf("negative %d", n)
	}

	return nil
}

// The declaration behind a label is the block's own, so a variable of its name in a block ahead of it is another one
// (gofrs/flock's try).
func labeledDefine(n int) (bool, error) {
	if n != 1 {
		if err := open(n); err != nil {
			return false, err
		}
	}

	retried := false
retry:
	err := open(n - 5)

	if err != nil && !retried {
		retried = true
		n += 10
		goto retry
	}

	return retried, err
}

func labeledVar(n int) (out []string) {
	for i := range 2 {
		s := fmt.Sprint("loop ", i)
		out = append(out, s)
	}

outer:
inner:
	var s string

	if s += "x"; n > 0 {
		n--
		out = append(out, s)

		if n%2 == 0 {
			goto outer
		}

		goto inner
	}

	return append(out, s)
}

func labeledBelow(ns []int) (out []int) {
	for _, n := range ns {
		if v := n * 2; v > 4 {
			out = append(out, v)
		}

	again:
		v := n + 1
		out = append(out, v)

		if n < 3 {
			n += 2
			goto again
		}
	}

	switch len(ns) {
	case 3:
		{
			w := len(out)
			out = append(out, w)
		}

	last:
		w := out[0]

		if w < 100 {
			out[0] = w + 60
			goto last
		}

		out = append(out, w)
	}

	return
}

func labeledSwitch(values ...any) (out []string) {
	for _, value := range values {
		if x, ok := value.(int); ok {
			out = append(out, fmt.Sprint("int first ", x))
		}

	names:
		switch x := value.(type) {
		case int:
			if x > 1 {
				value = x - 1
				goto names
			}

			out = append(out, fmt.Sprint("int ", x))
		case string:
			if x == "" {
				break names
			}

			out = append(out, "string "+x)
		}
	}

	return
}

func labeledScopes() {
	fmt.Println(labeledDefine(-1))
	fmt.Println(labeledDefine(1))
	fmt.Println(labeledDefine(9))
	fmt.Println(labeledVar(3))
	fmt.Println(labeledBelow([]int{1, 2, 3}))
	fmt.Println(labeledSwitch(3, "a", "", nil))

	func() {
		if err := open(-2); err != nil {
			fmt.Println(err)
		}

		tries := 0
	retry:
		err := open(tries - 2)

		if err != nil {
			fmt.Println("retry", err)
			tries++
			goto retry
		}

		fmt.Println("opened", err, tries)
	}()
}
