package handlers

import "net/http"



func StudentHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		w.Write([]byte("This is the student get method"))
	case http.MethodPost:
		w.Write([]byte("This is student post method"))
	case http.MethodPut:
		w.Write([]byte("This is student Put method"))
	case http.MethodPatch:
		w.Write([]byte("This is student patch method"))
	case http.MethodDelete:
		w.Write([]byte("This is student Delete Method"))
	}
}
