package main

import (

	//"fmt"
	"general"
	"kernel/globals"
	"kernel/utils"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ServerConfig = utils.IniciarConfiguracion("kernelConfig.json")

	// Configuramos el logger
	general.ConfigurarLogger("kernel.log", globals.ServerConfig.Log_level)

	slog.AnyValue(globals.ServerConfig) //loggeamos el valor de la config

	// verificamos que se hayan pasado los argumentos necesarios
	if len(os.Args) < 3 {
		slog.Error("NO se enviaron la cantidad de argumentos necesarios")
		os.Exit(1)
	}

	var rutaArcPseudo = os.Args[1]                    // primer argumento pasado por consola, archivo pseudocodigo
	tamanioProceso, error := strconv.Atoi(os.Args[2]) // segundo argumento pasado por consola, tamanio proceso

	//slog.Info(fmt.Sprintf("%d", tamanioProceso))

	if error != nil {
		slog.Error("Tamaño del proceso inválido")
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", utils.RecibirPaquetes)
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)
	mux.HandleFunc("/loggearIO", utils.RecibirEntradasSalidas)
	mux.HandleFunc("/loggearCPU", utils.RecibirCPU)
	mux.HandleFunc("/respuestaIO", utils.ManejarRespuestaIO)
	mux.HandleFunc("/syscall", utils.ManejoSyscalls)

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_kernel, mux)
	}()

	// enviar un mensaje al servidor con el valor de la config

	utils.EnviarHandshakeAMemoria()

	// crear proceso inicial
	// falta verificar si esta pausado
	/*go*/
	utils.CrearProcesoKernel(rutaArcPseudo, tamanioProceso)

	select {} // Bloqueamos el programa para que no termine

}
