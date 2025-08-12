package api

import (
	"app/storage"
	"net/http"
)

// The `Server` type in Go contains a field `Manager` of type `storage.Manager`.
// @property Manager - The `Manager` property in the `Server` struct is of type `storage.Manager`. This
// indicates that the `Server` struct has a dependency on a `Manager` object from the `storage`
// package.
type Server struct {
	Manager storage.Manager
}

// The SetupServer function sets up routes and handlers for a server in Go.
func SetupServer() {
	s := &Server{}
	http.HandleFunc("/", s.HelloMessage)
	http.HandleFunc("/shorten", s.PostShorten)
	http.HandleFunc("/{short_code}", s.GetShortCode)
	http.HandleFunc("/stats/{short_code}", s.GetStatsByShortCode)
	http.ListenAndServe(":8080", nil)
}
