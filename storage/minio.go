package storage

import (
	// для вывода ошибок в терминал
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// создаем глобальное подключение
// Чтобы можно было использовать везде:
// storage.Client
var Client *minio.Client

// функция запуска подключения
func InitMinio() {
	// переменная ошибки
	var err error
	// подключение к MINIO
	Client, err = minio.New("localhost:9000", &minio.Options{
		// логин и пароль
		Creds:  credentials.NewStaticV4("minioadmin", "minioadmin", ""),
		Secure: false,
	})
	// обработка ошибки
	if err != nil {
		log.Fatalln(err)
	}
}
