package handlers

import (
	"fmt"
	"net/http"
)

// Función para procesar los datos del formulario
func SubmitIngreso(w http.ResponseWriter, r *http.Request) {
	if !(r.Method == "POST") {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}

	// Obtener los datos del formulario
	usuario := r.FormValue("usuario")
	password := r.FormValue("password")

	if usuario != "admin" || password != "admin1" {
		Ingreso(w, r, true)
		return
	}

	fmt.Println("Ingreso correcto")
	// Redirigir a una página de "gracias"
	http.Redirect(w, r, "/busqueda", http.StatusSeeOther)

}
