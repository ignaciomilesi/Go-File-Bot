package gestorArchivos

import (
	"fmt"
	"regexp"

	"github.com/ledongthuc/pdf"
)

// Busca el numero de solped en el PDF pasado
func ObtenerSolped(pathPDF string) (string, error) {

	f, r, err := pdf.Open(pathPDF)
	if err != nil {
		return "", fmt.Errorf("error al procesar %s. %v", pathPDF, err)
	}
	defer f.Close()

	oraciones, err := r.GetStyledTexts()
	if err != nil {
		return "", fmt.Errorf("error al procesar %s. %v", pathPDF, err)
	}

	numeroSolped := ""
	for i, oracion := range oraciones {

		if oracion.S == "Sol.Ped. N°:" {

			//para asegurarme que tomo un numero de 8 dígitos
			re := regexp.MustCompile(`\b\d{8}\b`)
			match := re.FindString(oraciones[i+1].S)

			numeroSolped = match
			break
		}
	}

	return numeroSolped, nil
}
