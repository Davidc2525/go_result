package result

type VoidErr struct{}

func (*VoidErr) Error() string { return "void" }
