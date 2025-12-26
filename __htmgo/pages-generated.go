// Package __htmgo THIS FILE IS GENERATED. DO NOT EDIT.
package __htmgo

import "net/http"
import "github.com/go-chi/chi/v5"
import "github.com/maddalax/htmgo/framework/h"
import "github.com/kemblesong/forecasts/pages"

func RegisterPages(router *chi.Mux) {
	router.Get("/", func(writer http.ResponseWriter, request *http.Request) {
		cc := request.Context().Value(h.RequestContextKey).(*h.RequestContext)
		h.HtmlView(writer, pages.Index(cc))
	})
	router.Get("/join", func(writer http.ResponseWriter, request *http.Request) {
		cc := request.Context().Value(h.RequestContextKey).(*h.RequestContext)
		h.HtmlView(writer, pages.Join(cc))
	})
	router.Get("/login", func(writer http.ResponseWriter, request *http.Request) {
		cc := request.Context().Value(h.RequestContextKey).(*h.RequestContext)
		h.HtmlView(writer, pages.Login(cc))
	})
	router.Get("/signup", func(writer http.ResponseWriter, request *http.Request) {
		cc := request.Context().Value(h.RequestContextKey).(*h.RequestContext)
		h.HtmlView(writer, pages.Signup(cc))
	})
}
