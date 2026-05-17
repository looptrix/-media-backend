package main

import (
	"fmt"
	"media-backend/handlers"
	"media-backend/storage"
	"net/http"
)

func main() {

	// подключение MinIO
	storage.InitMinio()

	// подключение базы
	storage.InitDB()

	// главная страница
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Media Backend API is running")
	})

	// upload endpoint
	http.HandleFunc("/upload", handlers.UploadHandler)

	// posts endpoint
	http.HandleFunc("/posts", handlers.GetPosts)
	http.HandleFunc("/update", handlers.UpdatePost)

	fmt.Println("Server started on :8080")

	http.ListenAndServe(":8080", nil)
}
