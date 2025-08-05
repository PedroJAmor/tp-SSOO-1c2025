package main

import (
	"cpu/globals"
	"cpu/utils"
	"fmt"
	"general"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	//"strings"
	//"time"
)

func main() {

	if len(os.Args) < 3 {
		slog.Error("Falta el nombre clave dej .json de la CPU como argumento y ID")
		os.Exit(1)
	}

	configPath := fmt.Sprintf("%sConfig.json", os.Args[1]) // ej: cpu1Config.json
	globals.ClientConfig = utils.IniciarConfiguracion(configPath)

	globals.CPUID, _ = strconv.Atoi(os.Args[2])
	
	//globals.ClientConfig = utils.IniciarConfiguracion("cpuConfig.json")

	//Confuración del logger
	logPath := fmt.Sprintf("cpu%s.log", os.Args[2]) //
	general.ConfigurarLogger(logPath, globals.ClientConfig.Log_level)

	//slog.Info(fmt.Sprintf("Configuración CPU cargada: %+v", globals.ClientConfig))

	// HANDSHAKE CON MEMORIA
	err := utils.SolicitarConfiguracionMemoria()
	if err != nil {
		slog.Error(fmt.Sprintf(" No se pudo realizar handshake con Memoria: %v", err))
	} else {
		slog.Info("## Handshake con Memoria realizado correctamente")
	}

	// HANDSHAKE CON KERNEL
	errK := utils.EnviarConfiguracionCPU()

	if errK != nil {
		slog.Error(fmt.Sprintf("No se pudo realizar handshake con Kernel: %v", err))
	} else {
		slog.Info(fmt.Sprintf("## CPU %d conectada al Kernel", globals.CPUID))
	}

	utils.InicializarTLB(globals.ClientConfig.Tlb_entries)
	utils.InicializarCache(globals.ClientConfig.Cache_entries, globals.ClientConfig.Cache_replacement)

	// Crear enrutador HTTP para manejar múltiples endpoints.
	mux := http.NewServeMux()
	// Este handler se encargará de procesar mensajes simples enviados por el cliente.
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)
	//kernel te enviael pid y pc para iniciar el fetch
	mux.HandleFunc("/CPURequest", utils.IniciarProceso)
	//recibir interrupciones
	mux.HandleFunc("/checkInterrupt", utils.RecibirInterrupcion)

	//Servidor HTTP para recibir instrucciones
	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ClientConfig.Port_cpu, mux)
	}()
	select {} // Bloqueamos el programa para que no termine
}
