package bot

import (
	"encoding/json"
	"fmt"
	"os"
)

var sf = sufijos{}

type sufijos struct {
	SufijoIdUsuario                 string
	SufijoIdPassword                string
	SufijoIdBotonIngreso            string
	SufijoIdExpediente              string
	SufijoIdBotonBusquedaExpediente string
	SufijoIdDesplegable             string
	SufijoIdVisualizar              string
	SufijoIdBotonDescarga           string
}

func CargarSufijos() error {

	// Abrir archivo
	archivo, err := os.ReadFile("sufijos.json")
	if err != nil {
		return fmt.Errorf(". Error al leer el archivo, %v", err)
	}

	// Parsear JSON a struct
	err = json.Unmarshal(archivo, &sf)
	if err != nil {
		return fmt.Errorf(". Error al parsear el json, %v", err)
	}

	return nil
}
