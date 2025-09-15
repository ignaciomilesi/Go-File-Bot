package configBot

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Configuracion struct {
	Usuario           string
	Password          string
	CarpetaDeDescarga string
	LinkDeComienzo    string
}

func ObtenerConfig() (Configuracion, error) {

	config := Configuracion{}

	// Abrir archivo
	archivo, err := os.ReadFile("config.json")
	if err != nil {
		return config, fmt.Errorf(". Error al leer el archivo, %v", err)
	}

	// Parsear JSON a struct
	err = json.Unmarshal(archivo, &config)
	if err != nil {
		return config, fmt.Errorf(". Error al parsear el json, %v", err)
	}

	return config, nil
}

func GuardarConfig(nuevaConfig Configuracion) error {

	file, err := os.Create("config.json")
	if err != nil {
		return fmt.Errorf("error creando archivo config, %v", err)
	}

	defer file.Close()

	encoder := json.NewEncoder(file)

	if err := encoder.Encode(nuevaConfig); err != nil {
		return fmt.Errorf("error codificando JSON, %v", err)
	}

	log.Println("Config guardada")

	return nil
}

func ConfigExiste() bool {
	_, err := os.Stat("config.json")
	return err == nil || !os.IsNotExist(err)
}
