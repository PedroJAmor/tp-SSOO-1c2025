package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

// Constantes de Algoritmos de Planificación
const FIFO = "FIFO"
const PMCP = "PMCP"
const SJF = "SJF"
const SRT = "SRT"

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type Paquete struct {
	Valores []string `json:"valores"`
}

func RecibirPaquetes(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var paquete Paquete
	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Error("error al decodificar mensaje: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Debug("me llego un paquete de un cliente", "Paquete", paquete)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Error("Error al decodificar mensaje: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Debug("Me llego un mensaje de un cliente", "Mensaje:", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error(err.Error())
		return
	}
}
func IniciarConfiguracion(filePath string) *globals.ConfigKernel {
	var config *globals.ConfigKernel
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leídos del .json en la estructura definida para el manejo de configs.

	return config
}

func EnviarHandshakeAMemoria() {
	var mensaje globals.Mensaje
	mensaje.Mensaje = "soy Kernel"
	jsonData, err := json.Marshal(mensaje)
	if err != nil {
		slog.Error("Error al serializar el mensaje de CPU", "error", err)
	}
	general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, jsonData, "mensaje")
}

////////////////////////* CREACION PROCESO INICIAL *////////////////////////

func CrearProcesoKernel(ArcPseudo string, tamanioProceso int) {
	CrearProceso(tamanioProceso, ArcPseudo)

	slog.Debug("Ejecutar Largo Plazo")
	go EjecutarPlanificadorLargoPlazo()
	slog.Debug("Ejecutar Corto Plazo")
	go EjecutarPlanificadorCortoPlazo()
	// go EjecutarPlanificadorMedianoPlazo()

}

// Funcion thread-safe
func BuscarPCB(pid int) *globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	todasLasColas := []*globals.ColaProcesos{
		&globals.ProcesosNew,
		&globals.ProcesosReady,
		&globals.ProcesosExec,
		&globals.ProcesosBlocked,
		&globals.ProcesosSuspReady,
		&globals.ProcesosSuspBlocked,
	}

	for _, cola := range todasLasColas {
		for _, pcb := range cola.Procesos {
			if pcb.PID == pid {
				return pcb
			}
		}
	}

	return nil
}

////////////////////////* MANEJO DE PROCESOS *////////////////////////

// Funcion thread-safe
func CambiarEstadoProceso(proceso *globals.PCB, nuevoEstado globals.Estado) {

	globals.MutexColas.Lock()

	QuitarDeCola(proceso.EstadoActual, proceso.PID)
	ActualizarMetricasYCambiarEstado(proceso, nuevoEstado)
	AgregarACola(proceso, nuevoEstado)

	// VALIDAR
	if nuevoEstado == globals.Blocked {
		globals.MutexColas.Unlock()
		cantidad := proceso.MEyMT[globals.Blocked].CantVeces
		go IniciarTimerSuspension(proceso, cantidad)
		slog.Debug(fmt.Sprintf("## (%d) - Timer de suspensión iniciado", proceso.PID))
	} else {
		globals.MutexColas.Unlock()
	}
}

func ActualizarMetricasYCambiarEstado(proceso *globals.PCB, nuevoEstado globals.Estado) {

	slog.Info(fmt.Sprintf("## (%d) Pasa del estado %s al estado %s",
		proceso.PID,
		proceso.EstadoActual.String(),
		nuevoEstado.String()))

	//Actualizar métricas EyT
	tiempoActualMilisegundos := time.Now().UnixMilli()
	duracionEstado := tiempoActualMilisegundos - proceso.TiempoEntradaEstado

	proceso.MEyMT[proceso.EstadoActual].Estado = proceso.EstadoActual
	proceso.MEyMT[proceso.EstadoActual].Tiempo += int(duracionEstado)

	proceso.EstadoActual = nuevoEstado                     // Actualizar el estado actual del proceso
	proceso.TiempoEntradaEstado = tiempoActualMilisegundos // Actualizar el tiempo de entrada al nuevo estado

	proceso.MEyMT[nuevoEstado].Estado = nuevoEstado
	proceso.MEyMT[nuevoEstado].CantVeces++

}

// //////////////////////* MANEJO DE COLAS *////////////////////////

func AgregarACola(proceso *globals.PCB, estado globals.Estado) {

	switch estado {
	case globals.New:
		globals.TodosLosProcesos.Procesos = append(globals.TodosLosProcesos.Procesos, proceso)
		globals.ProcesosNew.Procesos = append(globals.ProcesosNew.Procesos, proceso)
		slog.Info(fmt.Sprintf("## (%d) Se crea el proceso - Estado: NEW", proceso.PID))

	case globals.Ready:
		globals.ProcesosReady.Procesos = append(globals.ProcesosReady.Procesos, proceso)
		//slog.Debug(fmt.Sprintf("## (<%d>) Pasa del estado <%s> al estado: READY", proceso.PID, proceso.EstadoActual.String()))

	case globals.Exec:
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		//slog.Debug(fmt.Sprintf("Proceso PID %d pasó a EXEC", proceso.PID))

	case globals.Blocked:
		globals.ProcesosBlocked.Procesos = append(globals.ProcesosBlocked.Procesos, proceso)
		//slog.Debug(fmt.Sprintf("Proceso PID %d pasó a BLOCKED", proceso.PID))

	case globals.SuspBlocked:
		globals.ProcesosSuspBlocked.Procesos = append(globals.ProcesosSuspBlocked.Procesos, proceso)
		//slog.Debug(fmt.Sprintf("Proceso PID %d pasó a SUSPBLOCKED", proceso.PID))

	case globals.SuspReady:
		globals.ProcesosSuspReady.Procesos = append(globals.ProcesosSuspReady.Procesos, proceso)
		//slog.Debug(fmt.Sprintf("Proceso PID %d pasó a SUSPREADY", proceso.PID))
	case globals.Exit:
		globals.ProcesosExit.Procesos = append(globals.ProcesosExit.Procesos, proceso)
		slog.Debug(fmt.Sprintf("Proceso PID %d pasó a EXIT", proceso.PID))
	default:
		slog.Warn(fmt.Sprintf("Estado no reconocido para proceso PID %d", proceso.PID))
	}
}

func QuitarDeCola(estado globals.Estado, pid int) {
	var cola *globals.ColaProcesos

	switch estado {
	case globals.New:
		cola = &globals.ProcesosNew
	case globals.Ready:
		cola = &globals.ProcesosReady
	case globals.Exec:
		cola = &globals.ProcesosExec
	case globals.Blocked:
		cola = &globals.ProcesosBlocked
	case globals.SuspReady:
		cola = &globals.ProcesosSuspReady
	case globals.SuspBlocked:
		cola = &globals.ProcesosSuspBlocked
	case globals.Exit:
		// No se quita de la cola de exit, ya que no es necesario
		slog.Warn(fmt.Sprintf("No se puede quitar un proceso de la cola Exit, PID: %d", pid))
	default:
		slog.Warn(fmt.Sprintf("Estado no reconocido: %s", estado.String()))
		return
	}

	// Buscar y eliminar el proceso
	for i, p := range cola.Procesos {
		if p.PID == pid {
			cola.Procesos = append(cola.Procesos[:i], cola.Procesos[i+1:]...)
			slog.Debug(fmt.Sprintf("Proceso PID %d eliminado de cola %s", pid, estado.String()))
			return
		}
	}
	slog.Debug(fmt.Sprintf("Proceso PID %d no encontrado en cola %s", pid, estado.String()))
}

/////////////////// LOGGEO MÉTRICAS //////////////////////

func LogMetricasEstado(pcb *globals.PCB) {
	mensaje := fmt.Sprintf("## (%d) - Métricas de estado:", pcb.PID)

	for _, metrica := range pcb.MEyMT {
		mensaje += fmt.Sprintf(" %s (%d) (%dms),", metrica.Estado.String(), metrica.CantVeces, metrica.Tiempo)
	}

	// Eliminar la última coma
	mensaje = mensaje[:len(mensaje)-1]

	slog.Info(mensaje)
}

// Funcion thread-safe
func ObtenerProcesosNew() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosNew.Procesos))
	copy(copia, globals.ProcesosNew.Procesos)
	// slog.Debug("Procesos en cola new ", "Cantidad: ", len(globals.ProcesosNew.Procesos))
	return copia
}

// Funcion thread-safe
func ObtenerProcesosReady() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosReady.Procesos))
	copy(copia, globals.ProcesosReady.Procesos)
	return copia
}

// Funcion thread-safe
func ObtenerProcesosExec() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosExec.Procesos))
	copy(copia, globals.ProcesosExec.Procesos)
	return copia
}

// Funcion thread-safe
func ObtenerProcesosBlocked() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosBlocked.Procesos))
	copy(copia, globals.ProcesosBlocked.Procesos)
	return copia
}

// Funcion thread-safe
func ObtenerProcesosSuspReady() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosSuspReady.Procesos))
	copy(copia, globals.ProcesosSuspReady.Procesos)
	return copia
}

// Funcion thread-safe
func ObtenerProcesosSuspBlocked() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosSuspBlocked.Procesos))
	copy(copia, globals.ProcesosSuspBlocked.Procesos)
	return copia
}

// Funcion thread-safe
func ObtenerProcesosExit() []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	copia := make([]*globals.PCB, len(globals.ProcesosExit.Procesos))
	copy(copia, globals.ProcesosExit.Procesos)
	return copia
}
