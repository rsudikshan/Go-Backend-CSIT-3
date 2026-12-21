package bootstrap

import (
	"class-2/handlers"
	"class-2/infrastructure"
	//"fmt"
)

func Run() {
	//fmt.Print("Hello world!")
	router := infrastructure.NewRouter()
	userHandler := handlers.NewUserHandler()

	router.Mux.HandleFunc("POST /user", userHandler.CreateUser)
	router.Mux.HandleFunc("GET /user", userHandler.GetUser)
	
	router.ListenAndServe()
}