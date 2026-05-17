package handlers // пакет с HTTP handlers

import (
	"net/http" // HTTP сервер и запросы
	"strconv"  // конвертация string -> int

	"encoding/json"         // для JSON ответа
	"media-backend/storage" // доступ к DB
)

// handler для обновления поста
func UpdatePost(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	// получаем id из query параметра URL
	// пример:
	// /update?id=5
	idStr := r.URL.Query().Get("id")

	// Query().Get() всегда возвращает string
	// поэтому конвертируем string -> int
	id, err := strconv.Atoi(idStr)

	// если id не число — ошибка
	// например:
	// ?id=abc
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	// получаем новое значение caption из формы
	// frontend отправляет:
	// caption="new text"
	caption := r.FormValue("caption")

	// выполняем SQL UPDATE запрос
	_, err = storage.DB.Exec(

		// SQL запрос
		// $1 = caption
		// $2 = id
		"UPDATE posts SET caption=$1 WHERE id=$2",

		// подставляем значения
		caption,
		id,
	)

	// если ошибка БД
	if err != nil {
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}

	// отправляем JSON ответ
	json.NewEncoder(w).Encode(map[string]string{

		// сообщение об успехе
		"message": "Post updated",
	})
}
