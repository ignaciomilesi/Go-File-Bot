package handlers

import (
	"html/template"
	"net/http"
)

// Función para mostrar la pagina de ingreso
func Ingreso(w http.ResponseWriter, r *http.Request, errorInput bool) {

	IdPrefijo := generarPrefijo()

	var pagIngreso = `<!DOCTYPE html>
		<html>
		<head></head>
		<body>
			<div id="` + IdPrefijo + `"></div>
			<form action="/submitingreso" method="post">

				<label>Usuario:</label><br>
				<input type="text" id="` + IdPrefijo + sufijoIdUsuario + `" name="usuario" required><br>

				<label>Contraseña:</label><br>
				<input type="text" id="` + IdPrefijo + sufijoIdPassword + `" name="password" required><br>`

	if errorInput {
		pagIngreso += "<p style=\"color: red;\">Error en el input</p>"
	}

	pagIngreso += `<br><button id="` + IdPrefijo + sufijoIdBotonIngreso + `">Ingresar</button></form></body></html>`

	tmpl, err := template.New("form").Parse(pagIngreso)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
