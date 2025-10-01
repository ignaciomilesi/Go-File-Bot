package cli

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"

	"go-file-bot/pkg/configBot"
	"go-file-bot/pkg/controller"
)

type ControllerCLI struct {
	controller.ControllerBase
}

func (cli *ControllerCLI) Setear() {

	var wgBotIniciado sync.WaitGroup

	wgBotIniciado.Go(cli.CargarConfig)
	wgBotIniciado.Go(cli.IniciarBot)

	wgBotIniciado.Wait()
}

func (cli *ControllerCLI) Ejecutar() {

	reader := bufio.NewReader(os.Stdin)

	var listaExpediente []string
	var incluirArchivosDT = true
	for {

		fmt.Println("\n==================================================================================================================")
		fmt.Println("Ingrese el expediente (ingrese \"help\" para mostrar la ayuda):")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input) //elimina cualquier signo especial
		input = strings.ToLower(input)

		switch input {
		case "":
			fmt.Println("No hubo ingreso")

		case "help":
			fmt.Print("\033[H\033[2J") //limpia la consola
			cli.mostrarAyuda()
			continue

		case "config":
			fmt.Print("\033[H\033[2J") //limpia la consola
			cli.mostrarConfig()
			cli.actualizarConfig()
			cli.mostrarConfig()
			continue

		case "shownav":
			fmt.Print("\033[H\033[2J") //limpia la consola

			cli.MostrarVentanaNavegador = !cli.MostrarVentanaNavegador

			if cli.MostrarVentanaNavegador {
				fmt.Println("Se mostrara la ventana del navegador. Recargando bot...")
			} else {
				fmt.Println("No se mostrara la ventana del navegador. Recargando bot...")
			}

			cli.IniciarBot()
			continue
		}

		listaExpediente = controller.ParsearIngreso(input)

		if len(listaExpediente) == 0 {
			fmt.Println("No se ha indicado Expediente valido")
			continue
		}

		// Verificar si se incluyen los archivos para DT
		re := regexp.MustCompile(`-sindt`)
		if re.MatchString(input) {
			incluirArchivosDT = false
			fmt.Println("No se copiaran los archivos para DT")
		}

		break
	}

	fmt.Println("\n", listaExpediente)

	cli.ProcesarExpediente(listaExpediente, incluirArchivosDT)

	fmt.Scanln()

}

func (cli ControllerCLI) mostrarConfig() {

	fmt.Println("\n============================================== Configuración Actual ==============================================")
	fmt.Println(" - Usuario:", cli.Config.Usuario)
	fmt.Println(" - Password:", cli.Config.Password)
	fmt.Println(" - Carpeta de Descarga:", cli.Config.CarpetaDeDescarga)
}

func (cli *ControllerCLI) actualizarConfig() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n============================================ Actualizar Configuración ============================================")

	for {
		fmt.Println("Para actualizar ingrese \"N:nuevo valor\" siendo:")
		fmt.Println(" - \"N\" numero correspondiente al campo que se desea actualizar")
		fmt.Println("   - (1 para usuario, 2 para Password y 3 para Carpeta de Descarga)")
		fmt.Println(" - \"nuevo valor\" el nuevo valor del campo")
		fmt.Println("(\"c\" para cancelar):")

		input, _ := reader.ReadString('\n')

		input = strings.TrimSpace(input) //elimina cualquier signo especial

		if strings.ToLower(input) == "c" {
			fmt.Println("Cancelado")
			break
		}

		re := regexp.MustCompile(`^(\d+):(.+)$`)
		matchesInput := re.FindStringSubmatch(input)

		var campoActualziar *string

		if len(matchesInput) != 3 {
			fmt.Println("No se ha indicado un ingreso valido")
			continue
		}

		fmt.Println()

		switch matchesInput[1] {
		case "1":
			fmt.Println("Se actualiza el campo --Usuario.")
			campoActualziar = &cli.Config.Usuario

		case "2":
			fmt.Println("Se actualiza el campo --Password.")
			campoActualziar = &cli.Config.Password

		case "3":
			fmt.Println("Se actualiza el campo Carpeta de --Descarga.")
			campoActualziar = &cli.Config.CarpetaDeDescarga

		default:
			fmt.Println("Elección incorrecta")
			continue
		}

		fmt.Printf("Nuevo valor: %s, anterior: %s (\"c\" para cancelar): ", matchesInput[2], *campoActualziar)
		input, _ = reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "c" {
			fmt.Println("Cancelado")

		} else {

			fmt.Println("Campo Actualizado")
			*campoActualziar = matchesInput[2]
			configBot.GuardarConfig(cli.Config)
		}

		break
	}
}

func (cli ControllerCLI) mostrarAyuda() {
	fmt.Println("\n====================================================== Ayuda =====================================================")
	fmt.Println("El expediente a ingresar solo requiere EX-####-########.")
	fmt.Println("Ademas, se puede ingresar mas de un expediente. La búsqueda se realizara en simultaneo.")
	fmt.Println("Por ultimo, agregando la bandera \"-sinDT\" no se copiaran los archivos para DT)")
	fmt.Println()
	fmt.Println("En el campo de expediente puede ingresar:")
	fmt.Println(" - \"config\" para ingresar a la configuración.")
	fmt.Println(" - \"showNav\" para setear que se muestre o no la ventana del navegador durante la ejecución")
	fmt.Println()
	fmt.Println("Lanzando la ejecución con \"-gui=true\" el programa se abrirá usando la interface gráfica.")
}
