package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// Función para procesar los datos del formulario
func SubmitDescarga(w http.ResponseWriter, r *http.Request) {
	if !(r.Method == "POST") {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}

	// Obtener los datos del formulario
	clickDesplegable := r.FormValue("desplegable") != ""
	clickVisualizar := r.FormValue("visualizar") != ""

	if !clickDesplegable || !clickVisualizar {
		Descarga(w, r, true)
	}

	// Ruta del archivo ZIP a enviar
	zipPath := "prueba.zip"

	// Verificamos que el archivo existe
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		http.Error(w, "Archivo ZIP no encontrado", http.StatusInternalServerError)
		return
	}

	// Establecer headers para descargar el archivo
	w.Header().Set("Content-Disposition", "attachment; filename="+filepath.Base(zipPath))
	w.Header().Set("Content-Type", "application/zip")

	fmt.Println("Descarga correcta")
	// Abrimos el archivo y lo copiamos a la respuesta
	http.ServeFile(w, r, zipPath)

}
