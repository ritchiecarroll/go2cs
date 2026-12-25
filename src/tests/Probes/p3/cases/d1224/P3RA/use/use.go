package use

type Encoder interface{ Encode(string) string }

type held struct{ e Encoder }

func (h held) Encode(s string) string { return "held " + h.e.Encode(s) }

func Hold(e Encoder) Encoder { return held{e} }
