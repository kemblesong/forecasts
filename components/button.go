package components

import "github.com/maddalax/htmgo/framework/h"

// buttonConfig holds configuration for a button.
type buttonConfig struct {
	variant string
	size    string
	btnType string
	class   string
	attrs   []h.Ren
}

// ButtonOption is a function that configures a button.
type ButtonOption func(*buttonConfig)

// WithVariant sets the button variant.
func WithVariant(variant string) ButtonOption {
	return func(c *buttonConfig) {
		c.variant = variant
	}
}

// WithSize sets the button size (xs, sm, md, lg, xl).
func WithSize(size string) ButtonOption {
	return func(c *buttonConfig) {
		c.size = size
	}
}

// WithType sets the button type (button, submit, reset).
func WithType(btnType string) ButtonOption {
	return func(c *buttonConfig) {
		c.btnType = btnType
	}
}

// WithClass adds additional CSS classes.
func WithClass(class string) ButtonOption {
	return func(c *buttonConfig) {
		c.class = class
	}
}

// WithAttrs adds additional attributes.
func WithAttrs(attrs ...h.Ren) ButtonOption {
	return func(c *buttonConfig) {
		c.attrs = attrs
	}
}

// Button creates a button with the specified text and options.
func Button(text string, opts ...ButtonOption) *h.Element {
	cfg := &buttonConfig{
		variant: "",
		size:    "",
		btnType: "button",
		class:   "",
		attrs:   nil,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// Build class string
	class := "btn"
	if cfg.variant != "" {
		class += " btn-" + cfg.variant
	}
	if cfg.size != "" {
		class += " btn-" + cfg.size
	}
	if cfg.class != "" {
		class += " " + cfg.class
	}

	// Build element children
	children := []h.Ren{
		h.Type(cfg.btnType),
		h.Class(class),
		h.Text(text),
	}

	// Add extra attributes
	children = append(children, cfg.attrs...)

	return h.Button(children...)
}

// ButtonPrimary creates a primary button.
func ButtonPrimary(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("primary")}, opts...)
	return Button(text, opts...)
}

// ButtonSecondary creates a secondary button.
func ButtonSecondary(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("secondary")}, opts...)
	return Button(text, opts...)
}

// ButtonGhost creates a ghost button.
func ButtonGhost(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("ghost")}, opts...)
	return Button(text, opts...)
}

// ButtonOutline creates an outline button.
func ButtonOutline(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("outline")}, opts...)
	return Button(text, opts...)
}

// ButtonError creates an error button.
func ButtonError(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("error")}, opts...)
	return Button(text, opts...)
}

// ButtonSuccess creates a success button.
func ButtonSuccess(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("success")}, opts...)
	return Button(text, opts...)
}

// ButtonWarning creates a warning button.
func ButtonWarning(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("warning")}, opts...)
	return Button(text, opts...)
}

// ButtonNeutral creates a neutral button.
func ButtonNeutral(text string, opts ...ButtonOption) *h.Element {
	opts = append([]ButtonOption{WithVariant("neutral")}, opts...)
	return Button(text, opts...)
}
