package utils

import (
	//"encoding/json"
	"bufio"
	"fmt"
	"kernel/globals"
	"log/slog"
	"sort"
	"strings"
	"time"

	//"net/http"
	"os"
)

func IniciarPlanificadorLargoPlazo() {

	globals.PlaniLargoPlazoPausado = true
	slog.Debug("El Planificador de largo plazo pausado")

	bufio.NewReader(os.Stdin).ReadBytes('\n') // espera Enter para iniciar planificador

	globals.PlaniLargoPlazoPausado = false
	slog.Debug("El Planificador de largo plazo iniciado")

}

// Funcion thread-safe
func EjecutarPlanificadorLargoPlazo() {

	IniciarPlanificadorLargoPlazo()

	for {
		//slog.Debug("ITERACION DEL PLANIFICADOR DE LARGO PLAZO")

		IntentarInicializarProcesos()

		time.Sleep(500 * time.Millisecond)
	}
}

// Funcion thread-safe
func IntentarInicializarProcesos() {
	//slog.Debug("PLP - IntentarInicializarProcesos INICIO")

	suspReady := ObtenerProcesosSuspReady()
	new := ObtenerProcesosNew()

	//slog.Debug(fmt.Sprintf("PLP - SuspReady: %d, New: %d", len(suspReady), len(new)))

	if len(suspReady) > 0 {
		//slog.Debug("PLP - Procesando SuspReady...")
		ProcesarSuspReady()
		//slog.Debug("PLP - SuspReady completado")
	}

	if len(suspReady) == 0 && len(new) > 0 {
		//slog.Debug("PLP - Procesando New...")
		ProcesarProcesosNew()
		//slog.Debug("PLP - New completado")
	}

	//slog.Debug("PLP - IntentarInicializarProcesos FIN")
}

// Funcion thread-safe
func ProcesarSuspReady() {

	suspReady := ObtenerProcesosSuspReady()
	candidatos := ObtenerCandidatosOrdenadosLargoPlazo(suspReady)

	for _, proceso := range candidatos {
		if intentarMoverProceso(proceso) {
			//slog.Info(fmt.Sprintf("Proceso PID %d pasó de SUSP.READY a READY", proceso.PID))
		} else {
			//slog.Debug(fmt.Sprintf("Proceso PID %d permanece en SUSP.READY esperando memoria", proceso.PID))
			break // Si no hay memoria, los siguientes tampoco podrán entrar
		}
	}
}

// Funcion thread-safe
func ProcesarProcesosNew() {

	new := ObtenerProcesosNew()
	candidatos := ObtenerCandidatosOrdenadosLargoPlazo(new)

	for _, proceso := range candidatos {
		if intentarMoverProceso(proceso) {
			//slog.Info(fmt.Sprintf("Proceso PID %d pasó de NEW a READY", proceso.PID))
		} else {
			//slog.Debug(fmt.Sprintf("Proceso PID %d permanece en NEW esperando memoria", proceso.PID))
			break
		}
	}
}

func ObtenerCandidatosOrdenadosLargoPlazo(procesos []*globals.PCB) []*globals.PCB {
	var candidatos []*globals.PCB

	switch globals.ServerConfig.Ready_ingress_algorithm {
	case FIFO:
		candidatos = procesos
	case PMCP:
		candidatos = make([]*globals.PCB, len(procesos))
		copy(candidatos, procesos)
		sort.Slice(candidatos, func(i, j int) bool {
			return candidatos[i].Tamanio < candidatos[j].Tamanio
		})
	default:
		slog.Warn(fmt.Sprintf("Algoritmo no reconocido: %s", globals.ServerConfig.Ready_ingress_algorithm))
		candidatos = procesos
	}

	return candidatos
}
func intentarMoverProceso(proceso *globals.PCB) bool {
	//slog.Debug(fmt.Sprintf("PLP - intentarMoverProceso INICIO - PID %d", proceso.PID))
	estadoAnterior := proceso.EstadoActual

	mem := globals.ProcesoMemoria{
		PID:        proceso.PID,
		Tamanio:    proceso.Tamanio,
		NombreArch: proceso.NombreArchivo,
	}

	// Validar memoria (ya maneja New y SuspReady internamente)
	if ValidarEspacioMemoria(mem) {
		//slog.Debug(fmt.Sprintf("PLP - Memoria OK para PID %d", proceso.PID))
		CambiarEstadoProceso(proceso, globals.Ready)

		if estadoAnterior == globals.SuspReady {
			slog.Debug(fmt.Sprintf("## (%d) - Proceso desuspendido de swap a RAM", proceso.PID))
		} else {
			slog.Debug(fmt.Sprintf("## (%d) - Proceso pasó a READY desde NEW", proceso.PID))
		}
		return true
	}

	//slog.Debug(fmt.Sprintf("PLP - No hay memoria para PID %d", proceso.PID))
	return false
}

// Funcion thread-safe
/*
func intentarMoverProceso(proceso *globals.PCB) bool {
	slog.Debug(fmt.Sprintf("PLP - intentarMoverProceso INICIO - PID %d", proceso.PID))

	mem := globals.ProcesoMemoria{
		PID:        proceso.PID,
		Tamanio:    proceso.Tamanio,
		NombreArch: proceso.NombreArchivo,
	}

	slog.Debug(fmt.Sprintf("PLP - Llamando ValidarEspacioMemoria para PID %d...", proceso.PID))

	if ValidarEspacioMemoria(mem) {
		slog.Debug(fmt.Sprintf("PLP - Memoria OK para PID %d", proceso.PID))

		estadoAnterior := proceso.EstadoActual
		CambiarEstadoProceso(proceso, globals.Ready)

		if estadoAnterior == globals.SuspReady {
			slog.Debug(fmt.Sprintf("PLP - Enviando desuspender para PID %d...", proceso.PID))

			body := map[string]int{"PID": proceso.PID}
			bodyBytes, _ := json.Marshal(body)
			_, err := general.EnviarMensaje(
				globals.ServerConfig.Ip_memory,
				globals.ServerConfig.Port_memory,
				bodyBytes,
				"desuspenderProceso",
			)

			if err != nil {
				slog.Error(fmt.Sprintf("Error al desuspender proceso - PID %d: %v", proceso.PID, err))
			} else {
				slog.Debug(fmt.Sprintf("## (%d) - Proceso desuspendido de swap a RAM", proceso.PID))
			}
		}

		slog.Debug(fmt.Sprintf("PLP - intentarMoverProceso FIN (true) - PID %d", proceso.PID))
		return true
	} else {
		slog.Debug(fmt.Sprintf("PLP - No hay memoria para PID %d", proceso.PID))
		slog.Debug(fmt.Sprintf("PLP - intentarMoverProceso FIN (false) - PID %d", proceso.PID))
		return false
	}
}*/

// Funcion thread-safe
func CrearProceso(tamanio int, NombreArch string) *globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	pid := globals.ObtenerPID()

	PCB := &globals.PCB{
		PID:           pid,
		PC:            0,
		EstadoActual:  globals.New,
		NombreArchivo: NombreArch,
		Tamanio:       tamanio,
		MEyMT: [7]globals.MetEstadoYTiempo{
			0: {
				Estado:    globals.New,
				Tiempo:    0,
				CantVeces: 1,
			},
			// Los otros 6 elementos quedan con valores por defecto (Estado: "", Tiempo: 0, CantVeces: 0)
		},
		DuracionEstimada: float64(globals.ServerConfig.Initial_estimate),
		// UltimaRafagaReal:    0,
		TiempoEntradaEstado: time.Now().UnixMilli(),
	}

	//Agregar proceso a la cola NEW y a la cola de procesos
	AgregarACola(PCB, globals.New)

	//slog.Info(fmt.Sprintf("## (%d) - Se crea el proceso - Estado: NEW", pid))

	return PCB
}

// Funcion thread-safe
func FinalizarProceso(proceso *globals.PCB) {

	globals.MutexColas.Lock()

	// Liberar memoria
	procesoMemoria := globals.ProcesoMemoria{PID: proceso.PID, Tamanio: proceso.Tamanio}
	if !LiberarMemoria(procesoMemoria) {
		slog.Warn(fmt.Sprintf("No se pudo liberar memoria para el proceso PID %d", proceso.PID))
	}
	globals.MutexColas.Unlock()

	CambiarEstadoProceso(proceso, globals.Exit)

	// Imprimir métricas finales
	slog.Info(fmt.Sprintf("## (%d) - Finaliza el proceso", proceso.PID))
	LogMetricasEstado(proceso)

	slog.Debug(fmt.Sprintf("NEW: %v", obtenerListaPIDs(globals.ProcesosNew.Procesos)))
	slog.Debug(fmt.Sprintf("SUSP.READY: %v", obtenerListaPIDs(globals.ProcesosSuspReady.Procesos)))
	slog.Debug(fmt.Sprintf("READY: %v", obtenerListaPIDs(globals.ProcesosReady.Procesos)))
	slog.Debug(fmt.Sprintf("EXEC: %v", obtenerListaPIDs(globals.ProcesosExec.Procesos)))
	slog.Debug(fmt.Sprintf("BLOCKED: %v", obtenerListaPIDs(globals.ProcesosBlocked.Procesos)))
	slog.Debug(fmt.Sprintf("SUSP.BLOCKED: %v", obtenerListaPIDs(globals.ProcesosSuspBlocked.Procesos)))
	slog.Debug(fmt.Sprintf("EXIT: %v", obtenerListaPIDs(globals.ProcesosExit.Procesos)))

	// Aca tiene que replanificar
	IntentarInicializarProcesos()
}

func obtenerListaPIDs(procesos []*globals.PCB) string {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	var pids []string
	for _, proceso := range procesos {
		pids = append(pids, fmt.Sprintf("%d", proceso.PID))
	}
	return fmt.Sprintf("[%s]", strings.Join(pids, ", "))
}
