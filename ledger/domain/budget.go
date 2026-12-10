package domain

type Budget struct {
	Category string
	Limit    float64
}

func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return ValidationError{Message: "limit must be greater than zero"}
	}
	if b.Category == "" {
		return ValidationError{Message: "category cannot be empty"}
	}
	return nil
}
