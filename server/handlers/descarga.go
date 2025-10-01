package handlers

import (
	"html/template"
	"net/http"
)

// Función para mostrar la pagina de ingreso
func Descarga(w http.ResponseWriter, r *http.Request, errorInput bool) {

	IdPrefijo := generarPrefijo()

	var pagDescarga = `<!DOCTYPE html>
		<html lang="es">
		<head></head>
		<body>
			<div id="` + IdPrefijo + `"></div>
			<form action="/submitDescarga" method="post">

				<label>
				<button type="button" id="` + IdPrefijo + sufijoIdDesplegable + `" onclick="marcarCheckbox(1)">Desplegable</button>
				<input type="checkbox" id="check1" name="desplegable">
				</label><br>
				
				<label>
				<button type="button" id="` + IdPrefijo + sufijoIdVisualizar + `" onclick="marcarCheckbox(2)">Visualizar</button>
				<input type="checkbox" id="check2" name="visualizar"> 
				</label><br>

			<script>
				function marcarCheckbox(numero) {
				const checkbox = document.getElementById("check" + numero);
				checkbox.checked = true;
				}
			</script>

				`

	if errorInput {
		pagDescarga += "<p style=\"color: red;\">Error</p>"
	}

	pagDescarga += `<br><button id="` + IdPrefijo + sufijoIdBotonDescarga + `">Buscar</button></form></body></html>`

	tmpl, err := template.New("form").Parse(pagDescarga)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
