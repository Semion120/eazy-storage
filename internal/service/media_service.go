package service

import (
	"bytes"
	"image"
	_ "image/gif" // Регистрация форматов для image.Decode
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"

	"github.com/eazy-storage/internal/domain"
	"github.com/eazy-storage/internal/repository"
)

type MediaService struct {
	repo *repository.FileRepository
}

func NewMediaService(repo *repository.FileRepository) *MediaService {
	return &MediaService{repo: repo}
}

func (s *MediaService) ProcessUpload(fileData []byte, fileName string, cfg domain.FileConfig) (domain.UploadResponse, error) {
	baseID := uuid.New().String()
	ext := filepath.Ext(fileName)
	if ext == "" {
		ext = ".jpg"
	}

	response := domain.UploadResponse{
		OriginalID: baseID,
		Links:      make(map[string]string),
	}

	// 1. Сохраняем оригинал
	originalName := baseID + "_original" + ext
	s.repo.SaveFile(originalName, fileData)
	response.Links["original"] = "/file/" + originalName

	// 2. Если это изображение, делаем ресайзы
	if isSupportedImage(ext) {
		img, _, err := image.Decode(bytes.NewReader(fileData))
		if err == nil {
			for _, size := range cfg.Sizes {
				resizedImg := imaging.Resize(img, size.Width, size.Height, imaging.Lanczos)
				
				buf := new(bytes.Buffer)
				if ext == ".png" {
					imaging.Encode(buf, resizedImg, imaging.PNG)
				} else {
					imaging.Encode(buf, resizedImg, imaging.JPEG)
				}

				versionName := baseID + "_" + size.Label + ext
				s.repo.SaveFile(versionName, buf.Bytes())
				response.Links[size.Label] = "/file/" + versionName
			}
		}
	}

	// 3. Сохраняем метаданные для каждой версии (для работы TTL)
	expiresAt := time.Time{}
	if cfg.TTLSeconds > 0 {
		expiresAt = time.Now().Add(time.Duration(cfg.TTLSeconds) * time.Second)
	}

	for label, link := range response.Links {
		fName := filepath.Base(link)
		meta := domain.Metadata{
			ID:           fName[:len(fName)-len(filepath.Ext(fName))],
			Extension:    ext,
			IsPublic:     cfg.IsPublic,
			ExpiresAt:    expiresAt,
			OriginalName: label + "_" + fileName,
		}
		s.repo.SaveMetadata(meta)
	}

	return response, nil
}

func isSupportedImage(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	}
	return false
}

func (s *MediaService) StartCleanupWorker() {
	log.Println("Cleanup worker started...")
	ticker := time.NewTicker(56 * time.Hour)
	
	// Используем горутину, чтобы не блокировать основной поток
	go func() {
		for range ticker.C {
			files, err := os.ReadDir(s.repo.StorageDir)
			if err != nil {
				continue
			}

			for _, f := range files {
				if filepath.Ext(f.Name()) == ".json" {
					id := f.Name()[:len(f.Name())-len(".json")]
					
					meta, err := s.repo.GetMetadata(id)
					if err != nil {
						continue
					}

					if !meta.ExpiresAt.IsZero() && time.Now().After(meta.ExpiresAt) {
						s.repo.Delete(id, meta.Extension)
						log.Printf("File %s expired and was deleted", id)
					}
				}
			}
		}
	}()
}

func (s *MediaService) GetMetadata(id string) (*domain.Metadata, error) {
	return s.repo.GetMetadata(id)
}
