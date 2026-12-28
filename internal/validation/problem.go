package validation

import "fmt"

// Problem describes a request validation failure with its HTTP status.
type Problem struct {
	Status  int
	Code    string
	Message string
}

func (p *Problem) Error() string {
	if p == nil {
		return ""
	}
	return fmt.Sprintf("%s: %s", p.Code, p.Message)
}

// BadRequest represents a structurally invalid request field (HTTP 400).
func BadRequest(code, message string) *Problem {
	return &Problem{Status: 400, Code: code, Message: message}
}

// Unprocessable represents content that failed semantic validation (HTTP 422).
func Unprocessable(code, message string) *Problem {
	return &Problem{Status: 422, Code: code, Message: message}
}
