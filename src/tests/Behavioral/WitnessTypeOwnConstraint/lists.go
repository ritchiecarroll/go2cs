package main

import (
	"fmt"

	"WitnessTypeOwnConstraint/lib"
	"WitnessTypeOwnConstraint/models"
)

// promotedLists calls, from a third package, what lib's structs promote from a generic type over models' types.
func promotedLists() {
	branches := lib.NewBranches("main", "fix", "feature")
	branches.Filter = "f"
	branches.At = 1
	for i, b := range branches.Items() {
		fmt.Println(i, b.Name)
	}
	b, at := branches.Selected()
	fmt.Println(branches.IsFiltering(), branches.SelectedID(), b.Name, at)
	fmt.Println(branches.Find(func(b *models.Branch) bool { return b.Name == "feature" }))

	tags := lib.NewTags("v1", "v2")
	items := tags.Items
	fmt.Println(tags.IsFiltering(), tags.SelectedID(), items())

	hidden := lib.NewHidden("a", "b")
	fmt.Println(hidden.Count(), hidden.SelectedID(), hidden.IsFiltering(), len(hidden.Items()))

	texts := lib.Texts{Box: lib.Box[string]{V: "text"}}
	fmt.Println(texts.Get())
}
