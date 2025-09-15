package guiBot

import (
	"go-file-bot/pkg/controller"

	g "github.com/AllenDang/giu"
)

type barraMenu struct{}

func NuevoBarraMenu() *barraMenu {
	return &barraMenu{}
}

func (b *barraMenu) Build() {

	g.MenuBar().Layout(
		g.MenuItem("Configurar ubicaciones").OnClick(controller.MostrarConfigGUI),
	).Build()
}
