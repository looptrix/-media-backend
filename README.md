# Media Backend Project

## 📌 Описание проекта

Это backend приложение для загрузки и управления медиа-файлами.

Пользователь может:
- загружать файлы (изображения)
- получать список постов
- обновлять подписи (caption)
- удалять посты

---

## ⚙️ Технологии

- Go (Golang)
- PostgreSQL
- MinIO (S3 storage)
- REST API
- JSON
- SQL

---

## 📁 Структура проекта

media-backend/
├── main.go
├── handlers/
│   ├── upload.go
│   ├── posts.go
│   ├── update.go
│   └── delete.go
├── storage/
│   ├── db.go
│   └── minio.go

---

## 🚀 Функционал

### 📤 Upload
- загрузка файла через multipart/form-data
- сохранение файла в MinIO
- запись URL в PostgreSQL

### 📥 Get posts
- получение всех постов
- сортировка по дате

### ✏️ Update
- изменение caption по id

### 🗑 Delete
- удаление поста по id

---

## 🔗 API

- POST /upload
- GET /posts
- POST /update?id={id}
- DELETE /delete?id={id}

---

## 📌 Итог

Проект реализует полный CRUD backend с хранением файлов и базы данных.