package handlers

import (
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загрузку файла и конвертирует его содержимое
func UploadHandler(w http.ResponseWriter, r *http.Request) {

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Ошибка парсинга формы: "+err.Error(), http.StatusBadRequest)
		return
	}
	var file multipart.File
	var found bool
	for _, files := range r.MultipartForm.File {
		if len(files) > 0 {
			file, err = files[0].Open()
			if err != nil {
				http.Error(w, "Ошибка открытия файла: "+err.Error(), http.StatusInternalServerError)
				return
			}
			found = true
			break
		}
	}

	if !found {
		http.Error(w, "Файл не найден в запросе", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Ошибка при получении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := service.AutoConvert(string(data))
	if err != nil {
		http.Error(w, "Ошибка при конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Получаем расширение исходного файла
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}

	newFileName := time.Now().Format("2006-01-02_15-04-05") + ".txt"

	// Создаём локальный файл
	newFile, err := os.Create(newFileName)
	if err != nil {
		http.Error(w, "Ошибка при создании файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	defer newFile.Close()

	// Записываем результат в файл
	_, err = newFile.WriteString(result)
	if err != nil {
		http.Error(w, "Ошибка при записи в файл: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
