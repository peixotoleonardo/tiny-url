package validate

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Fields []FieldError `json:"fields"`
}

func (v ValidationError) Error() string {
	return ""
}

func NewValidationError(fields []FieldError) ValidationError {
	return ValidationError{
		Fields: fields,
	}
}

func NewIsRequired(field string) FieldError {
	return FieldError{
		Message: "is requred",
		Field:   field,
	}
}
