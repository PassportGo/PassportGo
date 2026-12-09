package store

func defaultProvider(p string) string {
	if p == "" {
		return "local"
	}
	return p
}
