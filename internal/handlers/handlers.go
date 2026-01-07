package handlers

import (
	"io"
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

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Ошибка при получении файлаfffffffffffffffffffffffffffffffffffffffffffffffffff: "+err.Error(), http.StatusInternalServerError)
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
