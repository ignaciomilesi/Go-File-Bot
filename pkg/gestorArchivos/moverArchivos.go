package gestorArchivos

import (
	"io"
	"os"
	"path/filepath"
)

// CopiarArchivo copia un archivo de origen a destino
func CopiarArchivo(origen, carpetaDestino, nuevoNombre string) error {
	// Abrimos el archivo de origen
	srcFile, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	destino := filepath.Join(carpetaDestino, nuevoNombre)

	// Creamos el archivo de destino
	dstFile, err := os.Create(destino)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	// Copiamos el contenido
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	// Copiamos los permisos del archivo original
	info, err := os.Stat(origen)
	if err != nil {
		return err
	}
	return os.Chmod(destino, info.Mode())
}
