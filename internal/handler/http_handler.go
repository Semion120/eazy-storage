package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/eazy-storage/internal/domain"
	"github.com/eazy-storage/internal/service"
)

type Handler struct {
	svc *service.MediaService
}

func NewHandler(svc *service.MediaService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	// Парсинг конфига
	var cfg domain.FileConfig
	if err := json.Unmarshal([]byte(r.FormValue("config")), &cfg); err != nil {
		http.Error(w, "Invalid config", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	data, _ := io.ReadAll(file)

	// Вызов сервиса
	resp, err := h.svc.ProcessUpload(data, header.Filename, cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Ответ в JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Извлекаем имя файла из пути (например, /file/uuid_thumb.jpg)
	fileName := filepath.Base(r.URL.Path)
	// ID для поиска метаданных (отсекаем расширение)
	fileID := strings.TrimSuffix(fileName, filepath.Ext(fileName))

	// 2. Ищем метаданные
	meta, err := h.svc.GetMetadata(fileID)
	if err != nil {
		http.Error(w, "File not found or expired", http.StatusNotFound)
		return
	}

	// 3. Проверка приватности
	if !meta.IsPublic {
		// В реальном проекте 2026 года здесь может быть проверка JWT
		token := r.Header.Get("Authorization")
		const AdminToken = "super-secret-token" // Тот же, что в конфиге

		if token != AdminToken {
			w.Header().Set("WWW-Authenticate", `Bearer realm="Restricted"`)
			http.Error(w, "Private file: Authorization required", http.StatusUnauthorized)
			return
		}
	}

	// 4. Отдача файла
	// Путь к физическому файлу в папке storage
	fullPath := filepath.Join("./storage", fileName)
	
	// Проверяем, существует ли сам файл (на случай если JSON есть, а файла нет)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		http.Error(w, "Physical file missing", http.StatusNotFound)
		return
	}

	// ServeFile автоматически проставит Content-Type (image/jpeg и т.д.)
	http.ServeFile(w, r, fullPath)
}

