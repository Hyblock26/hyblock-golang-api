// Package pipeline provides a generic request processing pipeline (Bind → Validate → SetDefaults → Transform)
// and chi middleware to run it and store the result in context.
package pipeline

import (
	"net/http"
)

// Binder fills the request from the HTTP request (e.g. query params). No validation or defaults.
type Binder interface {
	Bind(*http.Request) error
}

// Validator validates the request (e.g. struct tags, business rules).
type Validator interface {
	Validate() error
}

// DefaultSetter applies default values to empty fields.
type DefaultSetter interface {
	SetDefaults()
}

// Transformer converts the request to service params and stores the result on the request.
type Transformer interface {
	Transform() error
}

// PipelineError carries HTTP status and message for pipeline failures (validation, transform).
type PipelineError struct {
	Status  int
	Message string
}

func (e *PipelineError) Error() string {
	return e.Message
}

// ProcessRequest runs the pipeline in order: Bind → Validate → SetDefaults → Transform.
// Only steps implemented by req are called. Returns nil on success.
func ProcessRequest(r *http.Request, req interface{}) error {
	if r == nil || req == nil {
		return &PipelineError{Status: http.StatusBadRequest, Message: "request required"}
	}

	if b, ok := req.(Binder); ok {
		if err := b.Bind(r); err != nil {
			return toPipelineError(err)
		}
	}

	if v, ok := req.(Validator); ok {
		if err := v.Validate(); err != nil {
			return toPipelineError(err)
		}
	}

	if d, ok := req.(DefaultSetter); ok {
		d.SetDefaults()
	}

	if t, ok := req.(Transformer); ok {
		if err := t.Transform(); err != nil {
			return toPipelineError(err)
		}
	}

	return nil
}

func toPipelineError(err error) error {
	if err == nil {
		return nil
	}
	if pe, ok := err.(*PipelineError); ok {
		return pe
	}
	return &PipelineError{Status: http.StatusBadRequest, Message: err.Error()}
}
