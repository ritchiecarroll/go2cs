namespace go;

using fmt = fmt_package;
using lib = WitnessTypeOwnConstraint.lib_package;
using models = WitnessTypeOwnConstraint.models_package;
using WitnessTypeOwnConstraint;

partial class main_package {

internal static partial void promotedLists() {
    var branches = lib.NewBranches("main", "fix", "feature");
    branches.Filter = "f";
    branches.At = 1;
    foreach (var (i, bΔ1) in range(branches.Items())) {
        fmt.Println(i, bΔ1.Name);
    }
    var (b, at) = branches.Selected();
    fmt.Println(branches.IsFiltering(), branches.SelectedID(), b.Name, at);
    var (ᴛ1, ᴛ2) = branches.Find([GoFunc("promotedLists.func1")] (ж<models.Branch> bΔ2) => bΔ2.Name == "feature"u8);
    fmt.Println(ᴛ1, ᴛ2);

    var tags = lib.NewTags("v1", "v2");
    var recvʗ1 = tags.Value.View.Value.FilteredList;
    
    var tagsʗ1 = tags;
    var items = [GoWrapper("(*FilteredList[...]).Items-fm", "WitnessTypeOwnConstraint/lib", TypeArguments = "WitnessTypeOwnConstraint/models.Tag")] () => recvʗ1.Items();
    fmt.Println(tags.IsFiltering(), tags.SelectedID(), items());

    var hidden = lib.NewHidden("a", "b");
    fmt.Println(hidden.Count(), hidden.SelectedID(), hidden.IsFiltering(), len(hidden.Items()));

    var texts = new lib.Texts(Box: new lib.Box<@string>(V: "text"));
    var (ᴛ3, ᴛ4) = texts.Box.Get();
    fmt.Println(ᴛ3, ᴛ4);
}

} // end main_package
