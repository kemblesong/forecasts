// Package __htmgo THIS FILE IS GENERATED. DO NOT EDIT.
package __htmgo

import "github.com/go-chi/chi/v5"
import "github.com/maddalax/htmgo/framework/h"
import "net/http"
import "github.com/kemblesong/forecasts/partials/auth"

func RegisterPartials(router *chi.Mux) {

	router.Handle("/github.com/kemblesong/forecasts/partials/auth.SubmitJoin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cc := r.Context().Value(h.RequestContextKey).(*h.RequestContext)
		partial := auth.SubmitJoin(cc)
		if partial == nil {
			w.WriteHeader(404)
			return
		}
		h.PartialView(w, partial)
	}))

	router.Handle("/github.com/kemblesong/forecasts/partials/auth.SubmitLogin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cc := r.Context().Value(h.RequestContextKey).(*h.RequestContext)
		partial := auth.SubmitLogin(cc)
		if partial == nil {
			w.WriteHeader(404)
			return
		}
		h.PartialView(w, partial)
	}))

	router.Handle("/github.com/kemblesong/forecasts/partials/auth.SubmitSignup", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cc := r.Context().Value(h.RequestContextKey).(*h.RequestContext)
		partial := auth.SubmitSignup(cc)
		if partial == nil {
			w.WriteHeader(404)
			return
		}
		h.PartialView(w, partial)
	}))
}
