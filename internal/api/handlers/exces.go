package handlers

import "net/http"




func ExcesHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		w.Write([]byte("This is the exces get method"))
	case http.MethodPost:
		w.Write([]byte("This is exces post method"))
	case http.MethodPut:
		w.Write([]byte("This is exces Put method"))

	case http.MethodPatch:
		w.Write([]byte("This is exces patch method"))

	case http.MethodDelete:
		w.Write([]byte("This is exces Delete Method"))

	}
}