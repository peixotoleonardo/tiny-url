package server

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Response struct {
	Status int
	Body   any
}

func (res Response) Send(w http.ResponseWriter) {
	w.WriteHeader(res.Status)

	if res.Body != nil {
		fmt.Fprintln(w, res.Body)
	}
}

func (res Response) SendJson(w http.ResponseWriter) {
	w.WriteHeader(res.Status)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	json.NewEncoder(w).Encode(res.Body)
}
