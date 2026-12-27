package mux

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

const errorJson = `{"message":"Internal server error"}`

type RestServeMux struct {
	mux *http.ServeMux
}

func NewRestServeMux(mux *http.ServeMux) *RestServeMux {
	return &RestServeMux{mux}
}

func (m *RestServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	AddCorsHeaders(w)
	m.mux.ServeHTTP(w, r)
}

func AddCorsHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "OPTIONS, GET, POST, PATCH")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Accept-Encoding, Content-Type, Content-Length")
}

func (m *RestServeMux) HandleFunc(pattern string, handler func(*http.Request) (response any, code int)) {
	decoratedHandler := func(w http.ResponseWriter, r *http.Request) {
		body, code := handler(r)

		w.WriteHeader(code)
		if err := json.MarshalWrite(w, body); err == nil {
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Length", strconv.Itoa(len(errorJson)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, err := fmt.Fprintln(w, errorJson)
		if err != nil {
			log.Println("Error writing error response:", err)
		}
	}

	m.mux.HandleFunc(pattern, decoratedHandler)
}
