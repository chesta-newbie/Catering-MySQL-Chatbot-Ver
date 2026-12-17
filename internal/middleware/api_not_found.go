package middleware

import "net/http"

// APINotFound menuliskan 404 berbentuk JSON untuk rute /api/v1/* yang tidak
// dikenal, menggantikan redirect HTML dari NotFound global aplikasi.
func APINotFound(w http.ResponseWriter, r *http.Request) {
	writeAPIError(w, http.StatusNotFound, "data tidak ditemukan")
}
