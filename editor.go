package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Вспомогательная структура для ответа со списками файлов
type FileInfo struct {
	Name  string `json:"name"`  // Имя файла (например, "script.js")
	Path  string `json:"path"`  // Относительный путь от папки страницы (например, "img/pic.png")
	IsDir bool   `json:"isDir"` // Папка это или файл
}

// Защищенная функция для получения безопасного пути к файлу внутри страницы
func getSafeEditorPath(staticDir, pageName, relativePath string) (string, string, bool) {
	// 1. Очищаем имена от Path Traversal (убираем .. и лишние слеши)
	pageName = filepath.Clean(pageName)
	relativePath = filepath.Clean(relativePath)

	if pageName == "." || pageName == ".." || strings.Contains(pageName, "/") || strings.Contains(pageName, "\\") {
		return "", "", false
	}

	// 2. Строим базовый путь к папке страницы
	pageDir := filepath.Join(staticDir, "pages", pageName)

	// 3. Строим полный путь к запрашиваемому файлу/папке
	var fullPath string
	if relativePath == "." || relativePath == "" {
		fullPath = pageDir
	} else {
		fullPath = filepath.Join(pageDir, relativePath)
	}

	// Важнейшая проверка безопасности: файл ОБЯЗАН находиться внутри папки страницы
	if !strings.HasPrefix(fullPath, pageDir) {
		return "", "", false
	}

	return fullPath, pageDir, true
}

// Вспомогательный отправщик JSON-ошибок
func sendEditorError(w http.ResponseWriter, statusCode int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// 1. API: Получить список всех файлов страницы (включая подпапки)
func HandleListFiles(staticDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pageName := r.URL.Query().Get("page")
		
		fullPath, pageDir, ok := getSafeEditorPath(staticDir, pageName, ".")
		if !ok {
			sendEditorError(w, http.StatusBadRequest, "Недопустимое имя страницы")
			return
		}

		var files []FileInfo

		// Рекурсивно обходим всю папку страницы
		err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			// Пропускаем саму корневую папку страницы в списке
			if path == pageDir {
				return nil
			}

			// Вычисляем относительный путь для фронтенда (например, "img/logo.png")
			rel, _ := filepath.Rel(pageDir, path)
			// Переводим Windows-слеши в стандартные веб-слеши
			rel = filepath.ToSlash(rel)

			files = append(files, FileInfo{
				Name:  info.Name(),
				Path:  rel,
				IsDir: info.IsDir(),
			})
			return nil
		})

		if err != nil {
			sendEditorError(w, http.StatusInternalServerError, "Ошибка чтения структуры папок")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(files)
	}
}

// 2. API: Получить содержимое текстового файла для редактора
func HandleGetFile(staticDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pageName := r.URL.Query().Get("page")
		filePath := r.URL.Query().Get("file") // Например: "index.html" или "js/main.js"

		fullPath, _, ok := getSafeEditorPath(staticDir, pageName, filePath)
		if !ok || filePath == "" || filePath == "." {
			sendEditorError(w, http.StatusBadRequest, "Неверный путь к файлу")
			return
		}

		// Проверяем, существует ли файл и не папка ли это
		info, err := os.Stat(fullPath)
		if os.IsNotExist(err) || info.IsDir() {
			sendEditorError(w, http.StatusNotFound, "Файл не найден")
			return
		}

		// Читаем контент
		data, err := os.ReadFile(fullPath)
		if err != nil {
			sendEditorError(w, http.StatusInternalServerError, "Не удалось прочитать файл")
			return
		}

		// Отдаем как чистый текст
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(data)
	}
}

// 3. API: Сохранить измененный код файла
func HandleSaveFile(staticDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			sendEditorError(w, http.StatusMethodNotAllowed, "Разрешен только POST")
			return
		}

		pageName := r.URL.Query().Get("page")
		filePath := r.URL.Query().Get("file")

		fullPath, _, ok := getSafeEditorPath(staticDir, pageName, filePath)
		if !ok || filePath == "" || filePath == "." {
			sendEditorError(w, http.StatusBadRequest, "Неверный путь к файлу")
			return
		}

		// Читаем то, что прислал браузер в теле запроса
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			sendEditorError(w, http.StatusBadRequest, "Ошибка чтения тела запроса")
			return
		}
		defer r.Body.Close()

		// Перезаписываем файл
		err = os.WriteFile(fullPath, bodyBytes, 0644)
		if err != nil {
			sendEditorError(w, http.StatusInternalServerError, "Не удалось сохранить файл")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Файл успешно сохранен"})
	}
}

// 4. API: Создать новый файл или новую папку
func HandleCreateFile(staticDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			sendEditorError(w, http.StatusMethodNotAllowed, "Разрешен только POST")
			return
		}

		pageName := r.URL.Query().Get("page")
		newPath := r.URL.Query().Get("path") // Например: "about.html" или "js/utils.js" или "css"
		isDir := r.URL.Query().Get("isDir") == "true"

		fullPath, _, ok := getSafeEditorPath(staticDir, pageName, newPath)
		if !ok || newPath == "" || newPath == "." {
			sendEditorError(w, http.StatusBadRequest, "Неверный путь для создания")
			return
		}

		// Проверяем, не существует ли уже такой файл
		if _, err := os.Stat(fullPath); !os.IsNotExist(err) {
			sendEditorError(w, http.StatusConflict, "Файл или папка уже существует")
			return
		}

		if isDir {
			// Создаем папку
			err := os.MkdirAll(fullPath, 0755)
			if err != nil {
				sendEditorError(w, http.StatusInternalServerError, "Не удалось создать папку")
				return
			}
		} else {
			// Создаем сначала родительские папки, если они указаны (например, для "js/utils.js" создаст "js")
			err := os.MkdirAll(filepath.Dir(fullPath), 0755)
			if err != nil {
				sendEditorError(w, http.StatusInternalServerError, "Не удалось создать директорию файла")
				return
			}

			// Создаем пустой файл
			file, err := os.Create(fullPath)
			if err != nil {
				sendEditorError(w, http.StatusInternalServerError, "Не удалось создать файл")
				return
			}
			file.Close()
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Успешно создано"})
	}
}
