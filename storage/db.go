package storage // пакет для работы с хранилищем (DB, MinIO и т.д.)

import (
	"database/sql" // стандартная библиотека Go для SQL
	"log"          // логирование ошибок и сообщений

	// импорт PostgreSQL драйвера
	// "_" означает:
	// импортировать только ради side effects
	_ "github.com/lib/pq"
)

// глобальная переменная DB
// через неё весь проект работает с PostgreSQL
var DB *sql.DB

// функция инициализации подключения к БД
func InitDB() {

	// переменная для ошибок
	var err error

	// открываем подключение к PostgreSQL
	DB, err = sql.Open(

		// драйвер PostgreSQL
		"postgres",

		// connection string
		// параметры подключения к БД
		"host=localhost port=5432 user=postgres password=1234 dbname=postgres sslmode=disable",
	)

	// если ошибка подключения
	if err != nil {

		// log.Fatal:
		// печатает ошибку
		// и завершает приложение
		log.Fatal(err)
	}

	// Ping проверяет:
	// реально ли БД доступна
	err = DB.Ping()

	// если БД недоступна
	if err != nil {
		log.Fatal(err)
	}

	// успешное подключение
	log.Println("DB connected")
}
