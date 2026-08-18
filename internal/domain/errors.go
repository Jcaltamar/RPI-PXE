package domain

import "fmt"

type Error struct{ Kind, Message string }

func NewError(kind, message string) Error { return Error{Kind: kind, Message: message} }
func (e Error) Error() string             { return fmt.Sprintf("%s: %s", e.Kind, e.Message) }
func (e Error) Validate() error {
	if e.Message == "" || !map[string]bool{"validation": true, "conflict": true, "unsupported": true}[e.Kind] {
		return NewError("validation", "invalid error")
	}
	return nil
}
