package http

import "net/http"

func NewRouter(uploadDir string) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/upload", UploadHandle)
	mux.HandleFunc("/file/", GetStaticFile)

	return mux
}
