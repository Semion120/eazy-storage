package service

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eazy-storage/internal/domain"
	"github.com/eazy-storage/internal/repository"
)

func TestMediaService_RealFiles(t *testing.T) {
	// 1. Настройка временного окружения
	testDir := "./test_run_storage"
	// Очищаем папку перед тестом, если осталась от предыдущего
	os.RemoveAll(testDir)
	
	repo := repository.NewFileRepository(testDir)
	svc := NewMediaService(repo)

	// 2. Подготовка данных (имитируем бинарные данные картинки)
	// Для реального ресайза в тесте можно было бы прочитать реальный .jpg,
	// но для проверки логики сохранения достаточно набора байт.
	dummyFileData := []byte("fake-image-binary-data-2026")
	
	config := domain.FileConfig{
		IsPublic:   true,
		TTLSeconds: 10, // Файлы должны исчезнуть через 10 секунд
		Sizes: []domain.SizeConfig{
			{Label: "thumb", Width: 100, Height: 100},
			{Label: "preview", Width: 500, Height: 500},
		},
	}

	// 3. Выполнение загрузки
	t.Log("Запуск ProcessUpload...")
	resp, err := svc.ProcessUpload(dummyFileData, "vacation.jpg", config)
	if err != nil {
		t.Fatalf("Ошибка при загрузке: %v", err)
	}

	// 4. Проверка структуры ответа
	if len(resp.Links) != 3 { // оригинал + thumb + preview
		t.Errorf("Ожидалось 3 ссылки, получено %d", len(resp.Links))
	}

	// 5. Проверка физического наличия файлов на диске
	for label, link := range resp.Links {
		fileName := filepath.Base(link)
		filePath := filepath.Join(testDir, fileName)
		metaPath := filePath + ".json"

		// Проверка самого медиа-файла
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Errorf("Файл [%s] не найден по пути: %s", label, filePath)
		}

		// Проверка файла метаданных
		if _, err := os.Stat(metaPath); os.IsNotExist(err) {
			t.Errorf("Метаданные для [%s] не найдены по пути: %s", label, metaPath)
		}
		
		t.Logf("Подтверждено: %s сохранен корректно", fileName)
	}

	// 6. Тест автоматического удаления (TTL)
	t.Log("Ожидание срабатывания CleanupWorker (12 секунд)...")
	// Запускаем воркер в фоне
	svc.StartCleanupWorker()
	
	// Ждем чуть больше чем TTL
	time.Sleep(12 * time.Second)

	// Проверяем, что файлы удалены
	entries, _ := os.ReadDir(testDir)
	if len(entries) > 0 {
		t.Errorf("Папка не пуста после TTL. Осталось файлов: %d", len(entries))
	} else {
		t.Log("Успех: Все файлы удалены по времени")
	}

	// Чистим за собой
	os.RemoveAll(testDir)
}
