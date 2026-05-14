package handlers

import "net/http"

func onlyMethod(w http.ResponseWriter, r *http.Request, want string) bool {
	if r.Method != want {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func onlyGET(w http.ResponseWriter, r *http.Request) bool {
	return onlyMethod(w, r, http.MethodGet)
}

func onlyPOST(w http.ResponseWriter, r *http.Request) bool {
	return onlyMethod(w, r, http.MethodPost)
}
