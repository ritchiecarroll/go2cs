package a

// UserAgent reads a string constant declared in a later file.
var UserAgent = "a/" + Version

func Agent() string { return UserAgent }
