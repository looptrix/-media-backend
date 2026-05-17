package handlers // пакет HTTP handlers

import (
	"encoding/json" // для JSON ответа
	"net/http"      // HTTP сервер

	"media-backend/storage" // подключение DB
)

// структура Post
// описывает как выглядит один пост
type Post struct {

	// ID поста
	ID int `json:"id"`

	// ссылка на файл
	URL string `json:"url"`

	// подпись поста
	Caption string `json:"caption"`

	// дата создания
	CreatedAt string `json:"created_at"`
}

// handler получения всех постов
func GetPosts(w http.ResponseWriter, r *http.Request) {

	// выполняем SQL SELECT запрос
	rows, err := storage.DB.Query(

		// получаем посты из таблицы posts
		// ORDER BY created_at DESC
		// означает:
		// новые посты сверху
		"SELECT id, url, caption, created_at FROM posts ORDER BY created_at DESC",
	)

	// если ошибка БД
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	// обязательно закрываем rows
	// чтобы не было утечки соединений
	defer rows.Close()

	// создаём пустой slice постов
	posts := []Post{}

	// rows.Next()
	// проходит по каждой строке результата SQL
	for rows.Next() {

		// создаём переменную одного поста
		var p Post

		// rows.Scan()
		// копирует данные из SQL строки в struct
		err := rows.Scan(

			// id -> p.ID
			&p.ID,

			// url -> p.URL
			&p.URL,

			// caption -> p.Caption
			&p.Caption,

			// created_at -> p.CreatedAt
			&p.CreatedAt,
		)

		// если ошибка чтения строки
		if err != nil {
			http.Error(w, "Scan error", http.StatusInternalServerError)
			return
		}

		// добавляем пост в slice
		posts = append(posts, p)
	}

	// проверяем ошибки после цикла
	// иногда ошибка может появиться во время итерации
	if err = rows.Err(); err != nil {
		http.Error(w, "Rows error", http.StatusInternalServerError)
		return
	}

	// говорим клиенту:
	// ответ будет JSON
	w.Header().Set("Content-Type", "application/json")

	// превращаем posts в JSON
	// и отправляем клиенту
	json.NewEncoder(w).Encode(posts)
}
