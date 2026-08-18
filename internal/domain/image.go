package domain

type ImageFacts struct {
	ID               ID
	Architecture, OS string
	Deployable       bool
}

func (i ImageFacts) Validate() error {
	if _, err := NewID(string(i.ID)); err != nil || i.Architecture == "" || i.OS == "" {
		return NewError("validation", "invalid image facts")
	}
	return nil
}
