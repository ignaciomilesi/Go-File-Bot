package handlers

import (
	"math/rand"
	"strings"
)

const (
	sufijoIdUsuario                 = "l"
	sufijoIdPassword                = "r"
	sufijoIdBotonIngreso            = "t"
	sufijoIdExpediente              = "i"
	sufijoIdBotonBusquedaExpediente = "s0"
	sufijoIdDesplegable             = "hb-btn" // 18-btn
	sufijoIdVisualizar              = "jb"     // 38
	sufijoIdBotonDescarga           = "7c"
)

func generarPrefijo() string {

	// Definimos los caracteres posibles (letras mayúsculas y minúsculas)
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	// Creamos un slice de 4 caracteres aleatorios
	var codigo strings.Builder
	for i := 0; i < 4; i++ {
		// Elegimos un índice aleatorio del charset
		codigo.WriteByte(charset[rand.Intn(len(charset))])
	}

	// Retornamos el código como un string
	return codigo.String()
}
