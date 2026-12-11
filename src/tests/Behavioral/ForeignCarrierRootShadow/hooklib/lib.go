package hooklib

// Hook is a defined type over the empty interface, so it converts to an alias and its
// descriptor rides a carrier type, Hookᴅ, beside it.
type Hook interface{}

// Default returns the Hook a Config starts with.
func Default() Hook {
	return "default"
}
