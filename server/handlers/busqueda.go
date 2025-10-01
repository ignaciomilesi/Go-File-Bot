package handlers

import (
	"html/template"
	"net/http"
)

// Función para mostrar la pagina de ingreso
func Busqueda(w http.ResponseWriter, r *http.Request, errorInput bool) {

	IdPrefijo := generarPrefijo()

	var pagBusquedad = `<!DOCTYPE html>
		<html lang="es">
		<head></head>
		<body>
			<div id="` + IdPrefijo + `"></div>
			<form action="/submitBusqueda" method="post">

				<label>Expediente:</label><br>
				<input type="text" id="` + IdPrefijo + sufijoIdExpediente + `" name="expediente" required><br>`

	if errorInput {
		pagBusquedad += "<p style=\"color: red;\">Error en el input</p>"
	}

	pagBusquedad += `<br><button id="` + IdPrefijo + sufijoIdBotonBusquedaExpediente + `">Buscar</button></form></body></html>`

	tmpl, err := template.New("form").Parse(pagBusquedad)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
