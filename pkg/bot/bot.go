package bot

import (
	"fmt"
	"log"
	"path/filepath"

	cf "go-file-bot/pkg/confidencial"

	"github.com/playwright-community/playwright-go"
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

var (
	pw      *playwright.Playwright
	browser playwright.Browser
	context playwright.BrowserContext
)

func IniciarNavegador(visualizarNavegador bool) error {

	// Iniciamos el playwright
	nuevoPw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf(". Error iniciar playwright, %v", err)
	}

	// Iniciamos el navegador
	nuevoBrowser, err := nuevoPw.Chromium.Launch(
		playwright.BrowserTypeLaunchOptions{
			Headless: playwright.Bool(!visualizarNavegador), // Permite que se vea la ventana del navegador
		})

	if err != nil {
		return fmt.Errorf(". Error al lanzar Chromium, %v", err)
	}

	nuevoContext, err := nuevoBrowser.NewContext()
	if err != nil {
		return fmt.Errorf(". Error al generar el contexto, %v", err)
	}

	pw = nuevoPw
	browser = nuevoBrowser
	context = nuevoContext

	return nil
}

// Genera una nueva pestaña e inicia sección
func IniciarSesion(usuario, password string) error {

	pestañaPaginaInicio, err := irAPagina(cf.Link0)
	if err != nil {
		return fmt.Errorf(". Error al ir a la pagina de inicio, %v", err)
	}

	// Buscamos la base del ID
	baseID, err := encontrarIdBase(pestañaPaginaInicio)
	if err != nil {
		return fmt.Errorf(". Error al obtener el ID base, %v", err)
	}

	// Completamos el campo usuario
	divUsuario := pestañaPaginaInicio.Locator("#" + baseID + sufijoIdUsuario)
	if err := rellenarCampo(divUsuario, usuario); err != nil {
		return fmt.Errorf(". Error al completar el campo usuario, %v", err)
	}

	// Completamos el campo password
	divPassword := pestañaPaginaInicio.Locator("#" + baseID + sufijoIdPassword)
	if err := rellenarCampo(divPassword, password); err != nil {
		return fmt.Errorf(". Error al completar el campo password, %v", err)
	}

	// Le damos a ingresar
	divBotonIngreso := pestañaPaginaInicio.Locator("#" + baseID + sufijoIdBotonIngreso)
	if err := clickearCampo(divBotonIngreso); err != nil {
		return fmt.Errorf(". Error al ingresar, %v", err)
	}

	// Esperamos que haya cambiado la pagina (60s)
	if err := pestañaPaginaInicio.WaitForURL(cf.Link1, playwright.PageWaitForURLOptions{
		Timeout: playwright.Float(60000),
	}); err != nil {
		return fmt.Errorf(". No cargo la pagina de búsqueda, %v", err)
	}

	return nil
}

// Genera una nueva pestaña y busca el expediente, devuelve la pestaña generada
func BuscarExpediente(expediente string) (pestaña playwright.Page, err error) {

	pestaña, err = irAPagina(cf.Link1)
	if err != nil {
		return nil, fmt.Errorf(". Error al generar una nueva pestaña, %v", err)
	}

	// Buscamos la base del ID
	baseID, err := encontrarIdBase(pestaña)
	if err != nil {
		return nil, fmt.Errorf(". Error al obtener el ID base (Búsqueda), %v", err)
	}

	// Completamos el campo de búsqueda
	divBusqueda := pestaña.Locator("#" + baseID + sufijoIdExpediente)
	if err := rellenarCampo(divBusqueda, expediente); err != nil {
		return nil, fmt.Errorf(". Error al completar el campo de búsqueda, %v", err)
	}

	// le damos a buscar
	divBotonBusqueda := pestaña.Locator("#" + baseID + sufijoIdBotonBusquedaExpediente)
	if err := clickearCampo(divBotonBusqueda); err != nil {
		return nil, fmt.Errorf(". Error al buscar, %v", err)
	}

	// Esperamos que haya cambiado la pagina (10s)
	if e := pestaña.WaitForURL(cf.Link2, playwright.PageWaitForURLOptions{
		Timeout: playwright.Float(10000),
	}); e != nil {
		return nil, fmt.Errorf(". No cargo la pagina de descarga, %v", err)
	}

	return pestaña, nil
}

// Espera a que finalice la descarga, no es necesario una verificación posterior
func DescargarExpediente(pestaña playwright.Page, expediente, pathCarpetaDeDescarga string) error {

	// Buscamos la base del ID
	baseID, err := encontrarIdBase(pestaña)

	if err != nil {
		return fmt.Errorf(". Error al obtener el ID base (Descarga), %v", err)
	}

	// Click al desplegable
	divDesplegable := pestaña.Locator("#" + baseID + sufijoIdDesplegable)
	if e := clickearCampo(divDesplegable); e != nil {
		return fmt.Errorf(". Error clickear el desplegable, %v", err)
	}

	// seleccionamos visualizar
	divVisualizar := pestaña.Locator("#" + baseID + sufijoIdVisualizar)
	if e := clickearCampo(divVisualizar); e != nil {
		return fmt.Errorf(". Error al seleccionar visualizar, %v", err)
	}

	// Localizamos el botón de descarga
	divBotonDescarga := pestaña.Locator("#" + baseID + sufijoIdBotonDescarga)

	// Capturamos la descarga.
	download, err := pestaña.ExpectDownload(func() error {
		return divBotonDescarga.Click()
	})
	if err != nil {
		return fmt.Errorf(". Error al iniciar la descarga, %v", err)
	}

	//fmt.Println("Descargando:", download.SuggestedFilename())

	// Guardamos el archivo
	rutaFinal := filepath.Join(pathCarpetaDeDescarga, expediente) + ".zip"
	if err := download.SaveAs(rutaFinal); err != nil {
		return fmt.Errorf(". Error al guardar descarga, %v", err)
	}

	return nil
}

func Apagar() {

	if browser == nil {
		log.Fatal("El navegador no fue iniciado")
	}

	if err := browser.Close(); err != nil {
		log.Fatalf("Error al cerrar el navegador:   %v", err)
	}

	if err := pw.Stop(); err != nil {
		log.Fatalf("Error al detener el Playwright:   %v", err)
	}
}

// Genera una nueva pestaña y se dirige al link indicado, devuelve la pestaña
func irAPagina(link string) (playwright.Page, error) {

	if context == nil {
		return nil, fmt.Errorf(". Context no iniciado")
	}

	nuevaPestaña, err := context.NewPage()
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear la nueva pestaña:   %v", err)
	}

	if _, err = nuevaPestaña.Goto(link); err != nil {
		return nil, fmt.Errorf("no se pudo ir a la dirección:   %v", err)
	}

	return nuevaPestaña, nil
}

func encontrarIdBase(pestaña playwright.Page) (string, error) {
	// La base del id son los primeros 4 caracteres del id del primer div

	div := pestaña.Locator("xpath=/html/body/div").First()

	// espero por 10 segundos
	e := div.WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateAttached, // espera que este en el DOM
		Timeout: playwright.Float(10000),                 // espera 10segundos
	})
	if e != nil {
		return "", fmt.Errorf("no se encontró el div, %v", e)
	}

	id, e := div.GetAttribute("id")
	if e != nil {
		return "", fmt.Errorf("error al obtener el atributo, %v", e)
	}

	return id[:4], nil
}

func rellenarCampo(elemento playwright.Locator, valorDeRelleno string) error {

	// espero por 10 segundos
	if e := elemento.WaitFor(playwright.LocatorWaitForOptions{
		Timeout: playwright.Float(10000),
	}); e != nil {
		return fmt.Errorf("no se encontró el elemento, %v", e)
	}

	// Escribir en el campo
	if err := elemento.Fill(valorDeRelleno); err != nil {
		return fmt.Errorf("error al llenar el elemento, %v", err)
	}

	return nil
}

func clickearCampo(elemento playwright.Locator) error {

	// espero por 10 segundos
	if e := elemento.WaitFor(playwright.LocatorWaitForOptions{
		Timeout: playwright.Float(10000),
	}); e != nil {
		return fmt.Errorf("no se encontró el elemento, %v", e)
	}

	// Click en el campo
	if err := elemento.Click(); err != nil {
		return fmt.Errorf("error al hacer click: %v", err)
	}

	return nil
}
