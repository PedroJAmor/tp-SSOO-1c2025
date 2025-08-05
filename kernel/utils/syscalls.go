package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"net/http"
	"strconv"
)

func ManejoSyscalls(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID         int      `json:"pid"`
		Instruccion string   `json:"instruccion"`
		Parametros  []string `json:"parametros"`
		PC          int      `json:"pc"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall : %s", req.PID, req.Instruccion))

	proceso := BuscarPCB(req.PID)

	proceso.PC = req.PC

	switch req.Instruccion {
	case "INIT_PROC":
		InitProc(req.PID, req.Parametros)
	case "EXIT":
		Exit(req.PID)
	case "IO":
		IO(req.PID, req.Parametros)
	case "DUMP_MEMORY":
		DumpMemory(req.PID)
	default:
		slog.Warn("Syscall desconocida")
	}
}

// PROCESOS //

// Esta mal pid
func InitProc(pid int, parametros []string) {
	if len(parametros) < 2 {
		slog.Warn(fmt.Sprintf("## (%d) - INIT_PROC - parámetros insuficientes", pid))
		return
	}

	nombreArchivo := parametros[0]
	tamanio, err := strconv.Atoi(parametros[1])
	if err != nil {
		slog.Warn(fmt.Sprintf("## (%d) - INIT_PROC - error al parsear tamaño", pid))
		return
	}

	CrearProceso(tamanio, nombreArchivo)

	//slog.Info(fmt.Sprintf("## (%d) Se crea el proceso - Estado: NEW", proceso.PID))

	// Intento inmediato de ingreso a READY si hay memoria disponible
	IntentarInicializarProcesos()
}

func Exit(pid int) {

	proceso := BuscarPCB(pid)
	if proceso == nil {
		slog.Warn("EXIT - Proceso no encontrado")
		return
	}

	FinalizarProceso(proceso)

	// Liberar la CPU
	globals.MutexCPUs.Lock()
	cpu := BuscarCPUPorProceso(proceso)
	globals.MutexCPUs.Unlock()

	if cpu != nil {

		cpuID := cpu.ID
		LiberarCPU(cpuID)

		slog.Debug("Memoria liberada por el proceso PID:", "pid", pid)

	} else {

		slog.Debug(fmt.Sprintf("EXIT - Proceso %d no estaba en ejecución (Interrumpido)", pid))

	}

}

// MEMORIA //
func DumpMemory(pid int) {
	proceso := BuscarPCB(pid)
	if proceso == nil {
		slog.Warn("DUMP_MEMORY - Proceso no encontrado")
		return
	}

	if globals.ServerConfig.Scheduler_algorithm == "SJF" || globals.ServerConfig.Scheduler_algorithm == "SRT" {
		globals.MutexColas.Lock()
		ActualizarEstimacionSJF(proceso)
		globals.MutexColas.Unlock()
	}

	CambiarEstadoProceso(proceso, globals.Blocked)

	globals.MutexCPUs.Lock()
	cpu := BuscarCPUPorProceso(proceso)
	globals.MutexCPUs.Unlock()

	if cpu != nil {

		cpuID := cpu.ID
		LiberarCPU(cpuID)

		slog.Debug("Memoria liberada por el proceso PID:", "pid", pid)

	} else {

		slog.Debug(fmt.Sprintf("IO - Proceso %d no estaba en ejecución (Interrumpido)", pid))

	}

	go func() {
		body := map[string]int{"PID": pid}
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			slog.Error(fmt.Sprintf("Error serializando mensaje dump: %v", err))
			FinalizarProceso(proceso)
			return
		}

		respBody, err := general.EnviarMensaje(
			globals.ServerConfig.Ip_memory,
			globals.ServerConfig.Port_memory,
			bodyBytes,
			"memoryDump",
		)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar dump a Memoria: %v", err))
			FinalizarProceso(proceso)
			return
		}

		slog.Debug(fmt.Sprintf("Respuesta dump memoria: %s", string(respBody)))

		CambiarEstadoProceso(proceso, globals.Ready)

		slog.Debug(fmt.Sprintf("DUMP_MEMORY OK - PID %d desbloqueado", pid))
	}()
}

// IO //

func IO(pid int, parametros []string) {
	nombreIO := parametros[0]
	tiempo, _ := strconv.Atoi(parametros[1])

	// Buscar la lista de instancias
	/*instancias, existe := globals.DispositivosIO[nombreIO]
	if !existe || len(instancias) == 0 {
		slog.Warn(fmt.Sprintf("IO - Dispositivo '%s' inexistente → EXIT", nombreIO))
		Exit(pid)
		return
	}*/

	tipoDispositivo, existe := globals.DispositivosIO[nombreIO]
	if !existe || len(tipoDispositivo.Dispositivos) == 0 {
		slog.Debug(fmt.Sprintf("Respuesta IO - Dispositivo '%s' no encontrado", nombreIO))
		Exit(pid) //uso exit porque libera la cpu
		return
	}

	instancias := tipoDispositivo.Dispositivos

	proceso := BuscarPCB(pid)

	slog.Debug(fmt.Sprintf("PCP [%s] - PID %d devuelto a Blocked por IO",
		globals.ServerConfig.Scheduler_algorithm, proceso.PID))

	if globals.ServerConfig.Scheduler_algorithm == "SJF" || globals.ServerConfig.Scheduler_algorithm == "SRT" {
		globals.MutexColas.Lock()
		ActualizarEstimacionSJF(proceso)
		globals.MutexColas.Unlock()
	}

	CambiarEstadoProceso(proceso, globals.Blocked)
	slog.Info(fmt.Sprintf("## (%d) - Bloqueado por IO: %s", pid, nombreIO))

	globals.MutexCPUs.Lock()
	cpu := BuscarCPUPorProceso(proceso)
	globals.MutexCPUs.Unlock()

	if cpu != nil {

		cpuID := cpu.ID
		LiberarCPU(cpuID)

		slog.Debug("Memoria liberada por el proceso PID:", "pid", pid)

	} else {

		slog.Debug(fmt.Sprintf("IO - Proceso %d no estaba en ejecución (Interrumpido)", pid))

	}

	// Crear solicitud IO
	solicitud := &globals.SolicitudIO{Proceso: proceso, Tiempo: tiempo}

	globals.MutexIO.Lock()
	defer globals.MutexIO.Unlock()

	// Buscar una instancia disponible
	for _, ioDispositivo := range instancias {
		if ioDispositivo.Disponible && ioDispositivo.Ejecutando == nil {
			// Asignar la solicitud directamente
			ioDispositivo.Ejecutando = solicitud
			ioDispositivo.Disponible = false
			slog.Debug("Enviando a IO por Syscall IO")
			go EnviarIO(ioDispositivo, solicitud)

			slog.Debug(fmt.Sprintf("## (%d) - IO asignado directamente a '%s'", pid, nombreIO))
			return
		}
	}

	// No hay instancia libre, encolar
	tipoDispositivo.ColaEspera = append(tipoDispositivo.ColaEspera, solicitud)
}
