## Herramienta de Automatización en Go con Playwright-Go

Herramienta de Automatización en Go con Playwright-Go

Esta herramienta automatizada, escrita en Go, utiliza Playwright-Go para iniciar sesión en un sitio web privado y realizar tareas específicas de gestión de archivos. El programa permite descargar archivos predefinidos y mover otros dentro del sistema local, todo de forma automática y sin intervención manual.

Dado que la página desde la cual se realiza la descarga es privada, en la carpeta `server` se incluye un servidor básico para probar la herramienta en `localhost`.

Por defecto, la herramienta se ejecuta desde la línea de comandos (CLI), pero también cuenta con una interfaz gráfica (GUI) que puede activarse lanzando la aplicación con la opción `-gui=true`.