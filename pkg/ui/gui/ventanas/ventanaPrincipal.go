package ventanas

import (
	"fmt"

	g "github.com/AllenDang/giu"

	"go-file-bot/pkg/controller"
)

type VentanaPrincipal struct {
	ventanaGenerica
	Control             *controller.ControllerBase
	inputExpediente     string
	seleccionArchivosDT bool
	MostrarConfig       func()
}

func (vp *VentanaPrincipal) Esquema() {

	g.SingleWindowWithMenuBar().Layout(
		g.MenuBar().Layout(
			g.MenuItem("Configuración").OnClick(vp.MostrarConfig),
		),

		func() *g.RowWidget {
			t := "No se mostrara la ventana del navegador"
			if vp.Control.MostrarVentanaNavegador {
				t = "Se mostrara la ventana del navegador"
			}
			return g.Row(
				g.Style().
					SetFontSize(10).To(
					g.Label(t),
					g.Button("Cambiar").OnClick(func() {
						vp.Control.MostrarVentanaNavegador = !vp.Control.MostrarVentanaNavegador
						vp.Control.IniciarBot()
					}),
				),
			)
		}(),
		g.Dummy(5, 5),

		vp.selectorExpediente(),
	)

}

func (vp *VentanaPrincipal) selectorExpediente() *g.StyleSetter {

	anchoBotonBuscar := float32(80)

	return g.Style().SetDisabled(!vp.Activa).To(
		g.Row(
			g.Style().
				SetFontSize(13).To(
				g.Label(" Ingrese expediente:"),
			),
			g.Style().
				SetFontSize(10).To(
				g.Label(" (Solo requiere EX-####-########, puede ser mas de 1)"),
			),
		),

		g.Row(
			g.InputText(&vp.inputExpediente).Size(g.Auto-anchoBotonBuscar),
			g.Button("Buscar").Size(anchoBotonBuscar, 0).OnClick(func() {
				vp.botonBuscarExpediente(vp.inputExpediente, vp.seleccionArchivosDT)
			}),
		),

		g.Style().
			SetFontSize(13).To(
			g.Checkbox("Agregar archivos para DT", &vp.seleccionArchivosDT),
		),
	)

}

func (vp *VentanaPrincipal) botonBuscarExpediente(input string, seleccionDT bool) {

	listaExpediente := controller.ParsearIngreso(input)

	if len(listaExpediente) == 0 {
		fmt.Println("No se ha indicado Expediente valido")
		return
	}

	fmt.Println("\n", listaExpediente)

	vp.Control.ProcesarExpediente(listaExpediente, seleccionDT)
}
