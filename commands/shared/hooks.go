package shared

var (
	IsSubcommand    = func(name string) bool { return false }
	SubcommandNames = func() []string { return nil }
)
