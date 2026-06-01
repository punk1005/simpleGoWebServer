package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"html/template"
	"bytes"
	"regexp"
)

// Структура для передачи данных в шаблоны
type PageData struct {
	PageName string
}

// Глобальная карта шаблонов файлов.
// Обратные кавычки `` ` `` позволяют писать многострочный текст.
// Синтаксис {{.PageName}} автоматически подставит имя страницы при компиляции шаблона.
var pageTemplates = map[string]string{
	"index.html": `
	<html>
    <head>
        <meta charset="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>SimpleWebServer</title>
        <link href="/css/bootstrap.min.css" rel="stylesheet" />         
    </head>
    <body class="bg-light">

        <!-- ==================== ШАПКА СТРАНИЦЫ (HEADER) ==================== -->
        <header class="bg-white border-bottom shadow-sm py-3 mb-4">
            <div class="container-fluid px-4">
                <div class="row align-items-center position-relative">
                    
                    <!-- Левая часть: кнопка На главную -->
                    <div class="col-auto position-absolute start-0 ms-4 z-1">
                        <a href="/home/" class="btn btn-outline-secondary d-inline-flex align-items-center rounded-pill px-3 py-2 fw-medium shadow-sm">
                            <span class="me-2">🏠</span> На главную
                        </a>
                    </div>

                    <!-- Центральная часть: заголовок страницы -->
                    <div class="col text-center">
                        <h1 class="h3 mb-0 fw-bold text-dark">Page {{.PageName}}</h1>
                    </div>

                </div>
            </div>
        </header>
        <!-- ==================== КОНЕЦ ШАПКИ ==================== -->

        <!-- Основной контент страницы (сюда можно добавлять остальные элементы) -->
        <main class="container">
            <!-- Контент вашей новой страницы -->
        </main>

    </body>    
    <!-- LIBRARIES -->
    <script defer src="/jslib/jquery-3.6.0.min.js"></script>    
	<script defer src="/jslib/bootstrap.5.3.0.bundle.min.js"></script>
    <!--    DATA   -->
    <script defer src="data.js"></script>
    <!--   SELF PAGE's SCRIPTS-->
    <script defer src="selfCode.js"></script>       
    <!--  INITIALIZATION  PAGE  -->            
    <script defer src="init.js"></script>
	</html>	
	`,

	"data.js": `
	class selfData {
		static #testData = ['array', 'of', 'data'];
		static getTestData() { return this.#testData; }    
    }
	`,

	"eventsSubscriber.js": `
	// Подписчик окна {{.PageName}}
	// здесь происходят подписки на события

	class eventSubscriber {
		
		// HERE YOU WRITE EVENTS CLASS
		
		// EXAMPLE: 
		/*
		static CreateNewSectionBtn() {
			$('#create-new-theme-btn').on('click', function() {
				console.log('сделан клик на создание новой секции');
				renderModals.renderModal("createNewSectionModal");
			});
		}
		*/

	}

	async function initEventSubscriber() {
		
		// HERE YOU INIT YOUR EVENTS

		// EXAMPLE:
		/*
		eventSubscriber.CreateNewSectionBtn();
		*/
	}
    `,
	"selfCode.js": `
	
	// HERE YOUR FUNCTIONS AND CLASSES FOR THIS PAGE
	// GOOD LUCK !
	
	// remove me ;)
	async function selfFunctionForPage_{{.PageName}}() {
		console.log('self function for page {{.PageName}}');
	}
	
	`,
	"init.js": `
	async function init() {
		console.log('init start...');
		
		// YOUR INIT CODE HERE

		console.log('init end...');
	}

	// Запускаем через jQuery ready, чтобы DOM точно был готов
	$(document).ready(() => {
		init();
	});
	`,
}

// ОСНОВНАЯ ФУНКЦИЯ, САМ СЕРВЕР СОБСТНА
func main() {
	staticDir := "./public"

	mux := http.NewServeMux()

	// 1. Статика
	mux.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir(filepath.Join(staticDir, "css")))))
	mux.Handle("/jslib/", http.StripPrefix("/jslib/", http.FileServer(http.Dir(filepath.Join(staticDir, "jslib")))))

	// 2.1. API: Получение списка страниц в JSON
	mux.HandleFunc("/api/getPages", func(w http.ResponseWriter, r *http.Request) {
		pagesDir := filepath.Join(staticDir, "pages")
		entries, err := os.ReadDir(pagesDir)
		if err != nil {
			http.Error(w, "Directory not found", http.StatusInternalServerError)
			return
		}

		var pages []string
		for _, entry := range entries {
			if entry.IsDir() {
				pages = append(pages, entry.Name())
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pages)
	})
	// 2.2 API: Создание новой страницы по имени
	mux.HandleFunc("/api/createPage", func(w http.ResponseWriter, r *http.Request) {
		// Вспомогательная функция для отправки JSON-ошибок
		sendError := func(statusCode int, msg string) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(map[string]string{"message": msg})
		}

		// 1. Получение и валидация имени
		pageName := r.URL.Query().Get("name")
		isValidName, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9]*$`, pageName)
		if !isValidName {
			sendError(http.StatusInternalServerError, "bad Name")
			return
		}

		// Полный путь к новой директории
		pagesDir := filepath.Join(staticDir, "pages")
		newPageDir := filepath.Join(pagesDir, pageName)
		newImgDir := filepath.Join(newPageDir, "img")

		// 2. Создание папки
		err := os.MkdirAll(newPageDir, 0755)
		if err != nil {
			sendError(http.StatusInternalServerError, "failed to create directory")
			return
		}
		// 3. Создание папки img
		err = os.MkdirAll(newImgDir, 0755)
		if err != nil {
			sendError(http.StatusInternalServerError, "failed to create img directory")
			return
		}

		// Подготовка структуры с данными для подстановки в шаблоны
		data := PageData{PageName: pageName}

		// 3 и 4. Генерация текста из шаблонов и запись файлов
		for fileName, templateContent := range pageTemplates {
			// Создаем и парсим шаблон из глобальной карты
			tmpl, err := template.New(fileName).Parse(templateContent)
			if err != nil {
				sendError(http.StatusInternalServerError, "failed to parse template: "+fileName)
				return
			}

			// Буфер для хранения готового текста перед записью
			var buf bytes.Buffer
			
			// Выполняем подстановку (заменяем {{.PageName}} на реальное имя)
			err = tmpl.Execute(&buf, data)
			if err != nil {
				sendError(http.StatusInternalServerError, "failed to execute template: "+fileName)
				return
			}

			// Записываем сгенерированный контент на диск
			filePath := filepath.Join(newPageDir, fileName)
			err = os.WriteFile(filePath, buf.Bytes(), 0644)
			if err != nil {
				sendError(http.StatusInternalServerError, "failed to write file: "+fileName)
				return
			}
		}

		// Успешный ответ
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		 // Создаем структуру ответа для безопасного кодирования
		response := map[string]string{
			"status": "success",
			"path":   newPageDir, // Теперь Windows-пути со слешами заэкранируются корректно
		}
		json.NewEncoder(w).Encode(response)
	})	

	// 3. Роутер для страниц
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			// Физически перенаправляем браузер на /home/
			http.Redirect(w, r, "/home/", http.StatusFound)
			return
		}
		log.Println(path)

		fullPath := filepath.Join(staticDir, "pages", path)
		info, err := os.Stat(fullPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		if info.IsDir() {
			http.ServeFile(w, r, filepath.Join(fullPath, "index.html"))
		} else {
			http.ServeFile(w, r, fullPath)
		}
	})

	// Middleware No-Cache
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		mux.ServeHTTP(w, r)
	})

	fmt.Println("Сервер: http://localhost:7999")
	log.Fatal(http.ListenAndServe(":7999", handler))
}
