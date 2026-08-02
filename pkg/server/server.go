package server

import (
	"fmt"
	"net/http"

	"final-project-tdp/pkg/api"

	"github.com/go-chi/chi/v5"
)

var Server *http.Server

func Init(port string) error {

	router := chi.NewRouter()
	api.Init(router)

	fileServer := http.Dir("./web")
	router.Handle("/*", http.FileServer(fileServer))

	fmt.Println("Запуск сервера...")

	address := fmt.Sprintf(":%s", port)
	Server = &http.Server{
		Addr:    address,
		Handler: router,
	}

	err := Server.ListenAndServe()
	if err != nil {
		return fmt.Errorf("failed to start the server: %w", err)
	}

	return nil
}
