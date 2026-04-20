package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/asirkhaeva/final-project/pkg/api"
	"github.com/asirkhaeva/final-project/pkg/db"
	"github.com/asirkhaeva/final-project/pkg/nextdate"
)

func main() {
	dbFile := getDBFile()
	err := db.Init(dbFile)
	if err != nil {
		fmt.Printf("Ошибка инициализации БД: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	port := getPort()

	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	http.HandleFunc("/api/nextdate", handleNextDate)
	http.HandleFunc("/api/signin", api.SignInHandler)
	http.HandleFunc("/api/task", api.Auth(api.TaskHandler))
	http.HandleFunc("/api/tasks", api.Auth(api.TasksHandler))
	http.HandleFunc("/api/task/done", api.Auth(api.TaskDoneHandler))

	fmt.Printf("Сервер запущен на порту %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		os.Exit(1)
	}
}

func getPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	return port
}

func getDBFile() string {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	return dbFile
}

func handleNextDate(w http.ResponseWriter, r *http.Request) {
	nowStr := r.URL.Query().Get("now")
	dateStr := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	now, err := time.Parse("20060102", nowStr)
	if err != nil {
		http.Error(w, "invalid 'now' parameter", http.StatusBadRequest)
		return
	}

	result, err := nextdate.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(result))
}
