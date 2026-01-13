package main

import (
	"net/http"

	"github.com/eazy-storage/internal/handler"
	"github.com/eazy-storage/internal/repository"
	"github.com/eazy-storage/internal/service"
)

func main() {
	repo := repository.NewFileRepository("./storage")
	svc := service.NewMediaService(repo)
	h := handler.NewHandler(svc)

	go svc.StartCleanupWorker()

	http.HandleFunc("/upload", h.Upload)
	http.HandleFunc("/file/", h.GetFile)

	http.ListenAndServe(":8080", nil)
}
