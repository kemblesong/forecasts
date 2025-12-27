package components

import "github.com/maddalax/htmgo/framework/h"

// Modal creates a modal dialog.
func Modal(id string, children ...h.Ren) *h.Element {
	return h.Dialog(
		h.Id(id),
		h.Class("modal"),
		h.Fragment(children...),
	)
}

// ModalBox creates the modal content container.
func ModalBox(children ...h.Ren) *h.Element {
	return h.Div(
		h.Class("modal-box"),
		h.Fragment(children...),
	)
}

// ModalTitle creates a modal title.
func ModalTitle(text string) *h.Element {
	return h.H3(
		h.Class("text-lg font-bold"),
		h.Text(text),
	)
}

// ModalAction creates the modal action container.
func ModalAction(children ...h.Ren) *h.Element {
	return h.Div(
		h.Class("modal-action"),
		h.Fragment(children...),
	)
}

// ModalBackdrop creates the modal backdrop (click-to-close).
func ModalBackdrop() *h.Element {
	return h.Form(
		h.Attribute("method", "dialog"),
		h.Class("modal-backdrop"),
		h.Button(h.Text("close")),
	)
}

// ModalCancelButton creates a cancel button that closes the modal.
func ModalCancelButton(text string) *h.Element {
	return h.Form(
		h.Attribute("method", "dialog"),
		h.Button(
			h.Type("submit"),
			h.Class("btn"),
			h.Text(text),
		),
	)
}

// ConfirmModal creates a confirmation modal dialog.
func ConfirmModal(id, title, message string, confirmButton *h.Element) *h.Element {
	return Modal(id,
		ModalBox(
			ModalTitle(title),
			h.P(
				h.Class("py-4"),
				h.Text(message),
			),
			ModalAction(
				ModalCancelButton("Cancel"),
				confirmButton,
			),
		),
		ModalBackdrop(),
	)
}
