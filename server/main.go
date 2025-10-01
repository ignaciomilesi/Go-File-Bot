package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"server-prueba-bot/handlers"
)

func main() {
	// Ruta para mostrar el ingreso
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.Ingreso(w, r, false)
	})

	// Ruta para procesar ingreso
	http.HandleFunc("/submitingreso", handlers.SubmitIngreso)

	http.HandleFunc("/busqueda", func(w http.ResponseWriter, r *http.Request) {
		handlers.Busqueda(w, r, false)
	})

	http.HandleFunc("/submitBusqueda", handlers.SubmitBusqueda)

	http.HandleFunc("/descarga", func(w http.ResponseWriter, r *http.Request) {
		handlers.Descarga(w, r, false)
	})

	http.HandleFunc("/submitDescarga", handlers.SubmitDescarga)

	fmt.Println("Servidor escuchando en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if errors.Is(err, http.ErrServerClosed) {

		fmt.Printf("server closed\n")

	} else if err != nil {

		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}
