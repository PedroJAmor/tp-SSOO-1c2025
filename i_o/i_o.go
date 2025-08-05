package main

import (
	"general"
	"i_o/globals"
	"i_o/utils"
	"os"
	"fmt"
	"log/slog"
	"net/http"
)

func main() {

	// Verificamos si se introdujo bien el parámetro
	if len(os.Args) < 3 {
		slog.Error("Falta el parámetro para iniciar la Entrada/Salida, se debe escribir el NOMBRE y NOMBRE DEL CONFIG.")
		os.Exit(1) // fin de la ejecución
	}

	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	configPath := fmt.Sprintf("%sConfig.json", os.Args[2]) // ej: io1Config.json
	globals.ClientConfig = utils.IniciarConfiguracion(configPath)

	//Confuración del logger
	logPath := fmt.Sprintf("%s.log", os.Args[2]) //io1.log
	general.ConfigurarLogger(logPath, globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config
	
	globals.NombreIO = os.Args[1] //argumeto pasado por parametro: Nombre de la io

	// Enviamos la configuración de IO al KERNEL, handshake
	utils.EnviarConfiguracionIO(globals.NombreIO)

	// Maneja señales de desconexión (SIGINT, SIGTERM)
	utils.ManejoDeDesconexion(globals.NombreIO)

	// Crear enrutador HTTP para manejar múltiples endpoints.
	mux := http.NewServeMux()

	// Este handler se encargará de procesar solicitudes relacionadas con el envío y recepción de paquetes.
	mux.HandleFunc("/IORequest", utils.SimularIO)

	//Servidor HTTP para recibir instrucciones
	go utils.IniciarServer(globals.ClientConfig.Port_io, mux)
	select {} // Bloqueamos el programa para que no termine
}
