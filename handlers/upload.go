package handlers

import (
	"context"       // для работы с MinIO
	"encoding/json" // для отправки JSON ответа
	"media-backend/storage"
	"net/http"
	"path/filepath"

	"github.com/google/uuid"       // для генирации уникальных ID файлов
	"github.com/minio/minio-go/v7" // SDK для MinIO (S3-хранилище)
)

// HTTP handler для загрузки файла
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// проверяем что метод запроса POST
	if r.Method != "POST" {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	// (файлы до 10MB)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	// получаем файл из формы с ключом "image"
	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Error reading file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := filepath.Ext(handler.Filename)
	fileName := uuid.New().String() + ext
	// загружаем файл в MinIO
	_, err = storage.Client.PutObject(
		context.Background(),
		"photos",
		fileName,
		file,
		handler.Size,
		minio.PutObjectOptions{
			ContentType: handler.Header.Get("Content-Type"),
		},
	)
	// если ошибка загрузки в MinIO
	if err != nil {
		http.Error(w, "Upload failed", http.StatusInternalServerError)
		return
	}
	// получаем caption (подпись) из формы
	caption := r.FormValue("caption")
	// формируем публичный URL до файла
	url := "http://localhost:9000/photos/" + fileName
	// сохраняем запись в базе данных
	_, err = storage.DB.Exec(
		"INSERT INTO posts (url, caption) VALUES ($1, $2)",
		url,
		caption,
	)

	// если ошибка при записи в БД
	if err != nil {
		http.Error(w, "DB insert failed", http.StatusInternalServerError)
		return
	}

	// устанавливаем заголовок ответа JSON
	w.Header().Set("Content-Type", "application/json")

	// отправляем JSON клиенту
	json.NewEncoder(w).Encode(map[string]string{
		"url":     url,
		"caption": caption,
	})
}
