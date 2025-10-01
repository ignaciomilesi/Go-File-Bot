package handlers

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Función para procesar los datos del formulario
func SubmitBusqueda(w http.ResponseWriter, r *http.Request) {
	if !(r.Method == "POST") {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}

	// Obtener los datos del formulario
	expediente := r.FormValue("expediente")

	fmt.Println()
	// compruebo del formato
	pattern := `^EX-\d{4}-\d{8,9}-FF$`
	re := regexp.MustCompile(pattern)

	if !re.MatchString(strings.ToUpper(expediente)) {
		Busqueda(w, r, true)
		return
	}

	fmt.Println("Búsqueda correcta")
	http.Redirect(w, r, "/descarga", http.StatusSeeOther)

}
