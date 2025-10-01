package controller

import (
	"context"
	"fmt"
	"go-file-bot/pkg/bot"
	cf "go-file-bot/pkg/confidencial"
	"go-file-bot/pkg/configBot"
	"go-file-bot/pkg/gestorArchivos"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type ControllerBase struct {
	MostrarVentanaNavegador bool
	Config                  configBot.Configuracion
}

func (b ControllerBase) IniciarBot() {

	if err := bot.IniciarNavegador(b.MostrarVentanaNavegador); err != nil {
		fmt.Printf("No se ha podido iniciar el bot. Error al iniciar el navegador%v", err)
		return
	}

	if err := bot.CargarSufijos(); err != nil {
		fmt.Printf("No se ha podido iniciar el bot. Error al cargar los sufijos%v", err)
		return
	}

	fmt.Println("Bot Iniciado")
}

// si no hay config, abro la ventana de configuración y le cargo una config vacía
func (b *ControllerBase) CargarConfig() {

	if !configBot.ConfigExiste() {

		fmt.Printf("Generando Config Nueva... ")

		b.Config = configBot.Configuracion{}

		configBot.GuardarConfig(b.Config)

		fmt.Println("Se genero un nuevo archivo config.json")
	}

	nuevaConfig, err := configBot.ObtenerConfig()
	if err != nil {
		fmt.Printf("Error al cargar Config%v \n", err)
		return
	}

	b.Config = nuevaConfig
	fmt.Println("Config Cargada")

}

func (b ControllerBase) ProcesarExpediente(listaExpediente []string, seleccionArchivosDT bool) {

	if len(listaExpediente) == 0 {
		fmt.Println("No se ha indicado Expediente valido")
		return
	}

	fmt.Println("Iniciando sesión")
	if err := bot.IniciarSesion(b.Config.Usuario, b.Config.Password); err != nil {
		fmt.Printf("Error al iniciar sesión%v", err)
		return
	}

	// creamos el contador
	var wg sync.WaitGroup

	for _, expediente := range listaExpediente {

		fmt.Println("Buscando expediente:", expediente)

		expedienteABuscar := expediente + cf.Final_input

		pestañaBusqueda, err := bot.BuscarExpediente(expedienteABuscar)
		if err != nil {
			fmt.Printf("Error al  buscar el expediente%v", err)
			return

		}

		fmt.Println("Descargando expediente:", expediente)

		if err := bot.DescargarExpediente(pestañaBusqueda, expediente, b.Config.CarpetaDeDescarga); err != nil {
			fmt.Printf("Error al realizar la descargar%v", err)
			return

		}

		fmt.Println("Se ha descargado el expediente:", expediente)

		go func() {
			//cerramos la pestaña
			pestañaBusqueda.Close()
		}()

		wg.Go(func() {

			pathExpedienteComprimido := filepath.Join(b.Config.CarpetaDeDescarga, expediente) + ".zip"

			if err := gestorArchivos.DescomprimirZipEnCarpeta(pathExpedienteComprimido); err != nil {
				fmt.Printf("Error el descomprimir %s%v", expediente, err)
				return
			}
			fmt.Printf("Se ha descomprimido %s", expediente)

			go func() {
				if err := os.Remove(pathExpedienteComprimido); err != nil {

					fmt.Printf("Error al eliminar el comprimido del expediente: %s", expediente)
					return
				}
			}()

			if seleccionArchivosDT {
				pathCarpeta := filepath.Join(b.Config.CarpetaDeDescarga, expediente)

				fmt.Printf("\nBuscando numero de solped")
				numeroSolped := buscarNumeroSolped(pathCarpeta, 3)
				fmt.Println(" -->", numeroSolped)

				fmt.Println("Moviendo archivos para DT")
				go func() {

					nuevoNombreArchivo := "SP" + numeroSolped + ".xlsm"
					err := gestorArchivos.CopiarArchivo("archivosParaDT\\SP.xlsm", pathCarpeta, nuevoNombreArchivo)
					if err != nil {
						fmt.Printf("Error al mover excel para DT del %s, %v", expediente, err)
					}
				}()

				//solo tomo los 8 dígitos del expediente
				go func() {
					nuevoNombreArchivo := "SolPed " + numeroSolped + " EX " + expediente[8:] + ".docx"
					err := gestorArchivos.CopiarArchivo("archivosParaDT\\SolPed EX.docx", pathCarpeta, nuevoNombreArchivo)
					if err != nil {
						fmt.Printf("Error al mover word para DT del %s, %v", expediente, err)
					}
				}()
			}

		})

	}
	wg.Wait()

	fmt.Println("\n\nEl procesamiento de los expedientes ha sido finalizado.")
}

// Devuelve una lista con los input ingresados
func ParsearIngreso(input string) []string {

	// lo paso por una expresión regular para quedarme con lo que me interesa
	re, _ := regexp.Compile(`EX-\d{4}-\d{8,9}`)
	list_input := re.FindAllString(strings.ToUpper(input), -1)

	return list_input
}

// utiliza un workerPool para encontrar el numero de solped, en caso de no encontrarlo responde en blanco
func buscarNumeroSolped(pathCarpeta string, numeroDeWorker int) string {

	msgSalida := "No se pudo encontrar el numero de solped"

	listaPdf, err := os.ReadDir(pathCarpeta)
	if err != nil {
		fmt.Printf("%s. Error leyendo la carpeta: %v", msgSalida, err)
		return ""
	}

	// genero los canales de trabajo y resultado, y el contexto
	canalTrabajo := make(chan os.DirEntry)
	canalResultado := make(chan string)
	ctx, cancelCtx := context.WithCancel(context.Background())
	defer cancelCtx()

	var wg sync.WaitGroup

	// lanzo los worker
	for w := 1; w <= numeroDeWorker; w++ {

		wg.Go(func() {
			for pdfParaBuscar := range canalTrabajo {
				select {
				case <-ctx.Done():
					return //cancelo el worker

				default: //realizo la búsqueda

					if pdfParaBuscar.IsDir() {
						continue
					}

					pathArchivo := filepath.Join(pathCarpeta, pdfParaBuscar.Name())

					if filepath.Ext(pathArchivo) != ".pdf" {
						continue
					}

					numSolped, err := gestorArchivos.ObtenerSolped(pathArchivo)
					if err != nil {
						fmt.Println(err)
						continue
					}

					if numSolped != "" {
						//hago una verificación, por si ya mande la respuesta mientras la buscaba
						select {
						case <-ctx.Done():
							//  Ya fue cancelado, no hago nada

						case canalResultado <- numSolped: //intento de mandar el resultado y cancelo
							cancelCtx()
						}
						return
					}

				}

			}

		})
	}

	// cargo el canal de trabajo
	go func() {
		for _, pdf := range listaPdf {
			canalTrabajo <- pdf
		}

		close(canalTrabajo)

		wg.Wait() // espero que cierren los canales

		// si no llego a encontrar el numSolped, envío una respuesta en blanco
		canalResultado <- ""
		fmt.Println("No se encontró numero de solped")
	}()

	return <-canalResultado

}
