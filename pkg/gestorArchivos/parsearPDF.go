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

	var numeroSolped string
	var encontradoPuntoDeInicio bool

	for _, oracion := range oraciones {

		if !encontradoPuntoDeInicio {
			re := regexp.MustCompile(`Sol.Ped. N°:`)
			encontradoPuntoDeInicio = re.MatchString(oracion.S)

		}
		if encontradoPuntoDeInicio {

			re := regexp.MustCompile(`\b\d{8}\b`)
			match := re.FindString(oracion.S)

			if match != "" {
				numeroSolped = match
				break
			}
		}
	}

	return numeroSolped, nil
}
