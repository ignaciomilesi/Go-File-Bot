package guiBot

import (
	g "github.com/AllenDang/giu"
)

func Esquema() {

	g.SingleWindowWithMenuBar().Layout(

		NuevoBarraMenu(),

		g.Dummy(5, 5),

		NuevoSelectorExpediente(),
	)

}
