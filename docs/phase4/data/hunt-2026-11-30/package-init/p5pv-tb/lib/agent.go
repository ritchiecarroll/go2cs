package lib

// UserAgent reads a string constant declared in a later file.
var UserAgent = "lib/" + Version

func Agent() string { return UserAgent }
