package controller

// comunicación entre el bot y el botGUI

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"go-file-bot/pkg/bot"
	cf "go-file-bot/pkg/confidencial"
	"go-file-bot/pkg/configBot"
	"go-file-bot/pkg/gestorArchivos"

	g "github.com/AllenDang/giu"
)

var (
	config                  configBot.Configuracion
	wgBotIniciado           sync.WaitGroup
	MostrarVentanaConfig    = false
	VentanaPrincipal        = &g.MasterWindow{}
	MostrarVentanaNavegador = false
)

func IniciarBot() {

	wgBotIniciado.Add(1) // para asegurar que el bot haya iniciado
	defer wgBotIniciado.Done()

	msgError := "No se ha podido iniciar el bot"

	fmt.Println("Iniciando Navegador")

	if err := bot.IniciarNavegador(MostrarVentanaNavegador); err != nil {
		fmt.Printf("%s. Error al iniciar el navegador%v", msgError, err)
		return
	}

	fmt.Println("Bot Iniciado")

}

func ProcesarExpediente(InputExpediente string, seleccionArchivosDT bool) {

	if InputExpediente == "" {
		fmt.Println("No se ha indicado Expediente para buscar")
		return
	}

	wgBotIniciado.Wait()

	fmt.Println("Iniciando sesión")
	if err := bot.IniciarSesion(config.Usuario, config.Password); err != nil {
		fmt.Printf("Error al iniciar sesión%v", err)
		return
	}

	listaExpediente := parsearIngreso(InputExpediente)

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

		if err := bot.DescargarExpediente(pestañaBusqueda, expediente, config.CarpetaDeDescarga); err != nil {
			fmt.Printf("Error al realizar la descargar%v", err)
			return

		}

		fmt.Println("Se ha descargado el expediente:", expediente)

		go func() {
			//cerramos la pestaña
			pestañaBusqueda.Close()
		}()

		wg.Go(func() {

			pathExpedienteComprimido := filepath.Join(config.CarpetaDeDescarga, expediente) + ".zip"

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
				pathCarpeta := filepath.Join(config.CarpetaDeDescarga, expediente)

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
					nuevoNombreArchivo := "SolPed " + numeroSolped + " EX" + expediente[len(expediente)-8:] + ".docx"
					err := gestorArchivos.CopiarArchivo("archivosParaDT\\SolPed EX.docx", pathCarpeta, nuevoNombreArchivo)
					if err != nil {
						fmt.Printf("Error al mover word para DT del %s, %v", expediente, err)
					}
				}()
			}

		})

	}
	wg.Wait()

	fmt.Println("\nEl procesamiento de los expedientes ha sido finalizado.")
}

// Devuelve una lista con los input ingresados
func parsearIngreso(input string) []string {

	// lo paso por una expresión regular para quedarme con lo que me interesa
	re, _ := regexp.Compile(`EX-\d{4}-\d{8}`)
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

////// ----------------------- Ventana Config ----------------------- //////

func ObtenerCamposConfig() (usuario, password, carpetaDeDescarga *string) {
	return &config.Usuario, &config.Password, &config.CarpetaDeDescarga
}

// si no hay config, abro la ventana de configuración y le cargo una config vacía
func CargarConfig() {

	if !configBot.ConfigExiste() {

		MostrarVentanaConfig = true
		fmt.Println("Generando Config Nueva")
		return
	}

	fmt.Print("Cargando Config. ")

	nuevaConfig, err := configBot.ObtenerConfig()
	if err != nil {
		fmt.Printf("Error al cargar Config%v", err)
		return
	} else {
		config = nuevaConfig
	}

	fmt.Println("--> Config Cargada")
}

func MostrarConfigGUI() {

	nuevaConfig, err := configBot.ObtenerConfig()

	if err != nil {
		fmt.Println("No se pudo obtener la configuración")
		return
	} else {
		config = nuevaConfig
	}

	MostrarVentanaConfig = true

}

func ActualizarConfig() error {

	if err := configBot.GuardarConfig(config); err != nil {

		fmt.Printf("No se pudo actualizar el config, %v", err)

		return errors.New("Error")
	}

	fmt.Println("Se Actualizo el config")

	return nil
}
