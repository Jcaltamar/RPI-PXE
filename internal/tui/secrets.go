package tui

type secretField struct{ value []rune }

func (s *secretField) append(value string) { s.value = append(s.value, []rune(value)...) }
func (s secretField) masked() string {
	if len(s.value) == 0 {
		return ""
	}
	return "******"
}
