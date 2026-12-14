package plan

// args returns the arguments for "reg add".
func (r Registry) args() []string {
	return []string{"add", r.Key, "/v", r.Name, "/t", r.Type, "/d", r.Value, "/f"}
}
