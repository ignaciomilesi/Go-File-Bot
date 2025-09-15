package gestorArchivos

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
)

// En la carpeta donde se encuentra el zip, genera una carpeta con el nombre del zip
// y descomprime el zip en la carpeta en que se encuentra
func DescomprimirZipEnCarpeta(rutaZip string) error {

	// Abrimos el archivo zip
	r, err := zip.OpenReader(rutaZip)
	if err != nil {
		return err
	}
	defer r.Close()

	//para generar una carpeta con el nombre del zip
	destino := rutaZip[:len(rutaZip)-4]

	// Iteramos sobre los archivos dentro del zip
	for _, f := range r.File {
		rutaDestino := filepath.Join(destino, f.Name)

		if f.FileInfo().IsDir() {
			// Creamos el directorio
			os.MkdirAll(rutaDestino, os.ModePerm)

		} else {
			// si es archivo, Creamos los directorios necesarios
			os.MkdirAll(filepath.Dir(rutaDestino), os.ModePerm)

			// Creamos el archivo
			outFile, err := os.OpenFile(rutaDestino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return err
			}
			defer outFile.Close()

			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()

			// Copiamos el contenido del archivo
			_, err = io.Copy(outFile, rc)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
