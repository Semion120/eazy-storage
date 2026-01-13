package domain

import "time"

type SizeConfig struct {
	Label  string `json:"label"`  // Например: "thumbnail", "preview"
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type FileConfig struct {
	Sizes      []SizeConfig `json:"sizes"` // Список нужных размеров
	IsPublic   bool         `json:"is_public"`
	TTLSeconds int          `json:"ttl_seconds"`
}

type UploadResponse struct {
	OriginalID string            `json:"original_id"`
	Links      map[string]string `json:"links"` // "thumbnail": "/file/uuid_thumbnail.jpg"
}

type Metadata struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	Extension    string    `json:"extension"`
	IsPublic     bool      `json:"is_public"`
	ExpiresAt    time.Time `json:"expires_at"`
}