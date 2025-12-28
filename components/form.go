package components

import "github.com/maddalax/htmgo/framework/h"

// formFieldConfig holds configuration for a form field.
type formFieldConfig struct {
	inputType   string
	placeholder string
	value       string
	required    bool
	readonly    bool
	minLength   int
	inputClass  string
	attrs       []h.Ren
}

// FormFieldOption is a function that configures a form field.
type FormFieldOption func(*formFieldConfig)

// WithInputType sets the input type (text, email, password, etc.).
func WithInputType(inputType string) FormFieldOption {
	return func(c *formFieldConfig) {
		c.inputType = inputType
	}
}

// WithPlaceholder sets the placeholder text.
func WithPlaceholder(placeholder string) FormFieldOption {
	return func(c *formFieldConfig) {
		c.placeholder = placeholder
	}
}

// WithValue sets the input value.
func WithValue(value string) FormFieldOption {
	return func(c *formFieldConfig) {
		c.value = value
	}
}

// WithRequired marks the input as required.
func WithRequired() FormFieldOption {
	return func(c *formFieldConfig) {
		c.required = true
	}
}

// WithReadonly marks the input as readonly.
func WithReadonly() FormFieldOption {
	return func(c *formFieldConfig) {
		c.readonly = true
	}
}

// WithMinLength sets the minimum length for the input.
func WithMinLength(length int) FormFieldOption {
	return func(c *formFieldConfig) {
		c.minLength = length
	}
}

// WithInputClass adds additional CSS classes to the input.
func WithInputClass(class string) FormFieldOption {
	return func(c *formFieldConfig) {
		c.inputClass = class
	}
}

// WithInputAttrs adds additional attributes to the input.
func WithInputAttrs(attrs ...h.Ren) FormFieldOption {
	return func(c *formFieldConfig) {
		c.attrs = attrs
	}
}

// TextAreaField creates a textarea form field with label using DaisyUI v5 fieldset pattern.
func TextAreaField(label string, inputName string, opts ...FormFieldOption) *h.Element {
	cfg := &formFieldConfig{
		inputType:   "text",
		placeholder: "",
		value:       "",
		required:    false,
		readonly:    false,
		inputClass:  "",
		attrs:       nil,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// Build textarea class
	textareaClass := "textarea textarea-bordered w-full h-32"
	if cfg.inputClass != "" {
		textareaClass += " " + cfg.inputClass
	}

	// Build textarea children
	textareaChildren := []h.Ren{
		h.Name(inputName),
		h.Class(textareaClass),
	}

	if cfg.placeholder != "" {
		textareaChildren = append(textareaChildren, h.Placeholder(cfg.placeholder))
	}

	if cfg.required {
		textareaChildren = append(textareaChildren, h.Required())
	}

	if cfg.readonly {
		textareaChildren = append(textareaChildren, h.Attribute("readonly", "true"))
	}

	// Add extra attributes
	textareaChildren = append(textareaChildren, cfg.attrs...)

	// For textarea, value is set as text content, not attribute
	textarea := h.TextArea(textareaChildren...)

	return h.FieldSet(
		h.Class("fieldset"),
		h.Tag("legend",
			h.Class("fieldset-legend"),
			h.Text(label),
		),
		h.If(cfg.value != "",
			h.TextArea(append(textareaChildren, h.Text(cfg.value))...),
		),
		h.If(cfg.value == "",
			textarea,
		),
	)
}

// FormField creates a form field with label using DaisyUI v5 fieldset pattern.
func FormField(label string, inputName string, opts ...FormFieldOption) *h.Element {
	cfg := &formFieldConfig{
		inputType:   "text",
		placeholder: "",
		value:       "",
		required:    false,
		readonly:    false,
		inputClass:  "",
		attrs:       nil,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// Build input class
	inputClass := "input w-full"
	if cfg.inputClass != "" {
		inputClass += " " + cfg.inputClass
	}

	// Build input children - htmgo Input takes inputType as first arg
	inputChildren := []h.Ren{
		h.Name(inputName),
		h.Class(inputClass),
	}

	if cfg.placeholder != "" {
		inputChildren = append(inputChildren, h.Placeholder(cfg.placeholder))
	}

	if cfg.value != "" {
		inputChildren = append(inputChildren, h.Value(cfg.value))
	}

	if cfg.required {
		inputChildren = append(inputChildren, h.Required())
	}

	if cfg.readonly {
		inputChildren = append(inputChildren, h.Attribute("readonly", "true"))
	}

	if cfg.minLength > 0 {
		inputChildren = append(inputChildren, h.MinLength(cfg.minLength))
	}

	// Add extra attributes
	inputChildren = append(inputChildren, cfg.attrs...)

	return h.FieldSet(
		h.Class("fieldset"),
		h.Tag("legend",
			h.Class("fieldset-legend"),
			h.Text(label),
		),
		h.Input(cfg.inputType, inputChildren...),
	)
}
