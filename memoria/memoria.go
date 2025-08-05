package main

import (
	"general"
	"memoria/globals"
	"memoria/utils"
	"net/http"
)

func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ServerConfig = utils.IniciarConfiguracion("memoriaConfig.json")

	// Configuramos el logger
	general.ConfigurarLogger("memoria.log", globals.ServerConfig.Log_level)

	utils.InicializarMemoriaUsuario()
	utils.InicializarFrame()
	utils.InicializarSwap()

	//	Crea un multiplexor HTTP para gestionar rutas
	mux := http.NewServeMux()

	//kernel
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)
	mux.HandleFunc("/verificarMemoria", utils.VerificarMemoria) //sirve para crear el procesoInicial y los demas por syscalls
	mux.HandleFunc("/finalizarProceso", utils.FinalizarProceso)
	mux.HandleFunc("/suspenderProceso", utils.SuspenderProceso)
	mux.HandleFunc("/desuspenderProceso", utils.DesuspenderProceso)
	mux.HandleFunc("/memoryDump", utils.MemoryDump)
	//cpu
	mux.HandleFunc("/configMemoria", utils.ConfigMemoria)
	mux.HandleFunc("/obtenerInstruccion", utils.ObtenerInstruccion) //sirve para devolver la instruccion pedida por cpu
	mux.HandleFunc("/leer", utils.LeerEspacioUsuario)               
	mux.HandleFunc("/escribir", utils.EscribirEspacioUsuario)
	mux.HandleFunc("/obtenerMarco", utils.ObtenerMarco)

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_memory, mux)
	}()
	select {}
}
