package handlers // пакет HTTP handlers

import (
	"encoding/json"         // для JSON ответа
	"media-backend/storage" // подключение к DB
	"net/http"              // HTTP сервер
	"strconv"               // string -> int
)

// handler удаления поста
func DeletePost(w http.ResponseWriter, r *http.Request) {

	// говорим клиенту:
	// ответ будет в формате JSON
	w.Header().Set("Content-Type", "application/json")

	// получаем id из URL query параметра
	// пример:
	// /delete?id=5
	idStr := r.URL.Query().Get("id")

	// Query().Get() возвращает string
	// конвертируем string -> int
	id, err := strconv.Atoi(idStr)

	// если id не число
	// например:
	// ?id=abc
	if err != nil {

		// отправляем ошибку 400
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	// выполняем SQL DELETE запрос
	_, err = storage.DB.Exec(

		// SQL запрос
		// удаляем пост где id = $1
		"DELETE FROM posts WHERE id=$1",

		// подставляем id вместо $1
		id,
	)

	// если ошибка БД
	if err != nil {

		// отправляем ошибку 500
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}

	// отправляем JSON ответ клиенту
	json.NewEncoder(w).Encode(map[string]string{

		// сообщение об успешном удалении
		"message": "Post deleted",
	})
}
