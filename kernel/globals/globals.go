package globals

import (
	"sync"
)

type ConfigKernel struct {
	Ip_memory               string  `json:"ip_memory"`
	Port_memory             int     `json:"port_memory"`
	Scheduler_algorithm     string  `json:"scheduler_algorithm"`
	Ready_ingress_algorithm string  `json:"ready_ingress_algorithm"`
	New_algorithm           string  `json:"new_algorithm"`
	Alpha                   float64 `json:"alpha"`
	Initial_estimate        float64 `json:"initial_estimate"`
	Suspension_time         int     `json:"suspension_time"`
	Log_level               string  `json:"log_level"`
	Port_kernel             int     `json:"port_kernel"`
	Ip_kernel               string  `json:"ip_kernel"`
	Mensaje                 string  `json:"mensaje"`
}

var ServerConfig *ConfigKernel

var MutexColas sync.Mutex
var MutexCPUs sync.Mutex
var MutexIO sync.Mutex

////////////////////////* GENERADOR DE PIDs *////////////////////////

var numeroPID int = 0
var mutexPID sync.Mutex

func ObtenerPID() int {
	mutexPID.Lock()
	defer mutexPID.Unlock()

	pidActual := numeroPID
	numeroPID++
	return pidActual
}

////////////////////////* ESTRCUTURAS *////////////////////////

type Estado int

type PCB struct {
	PID                 int
	PC                  int
	MEyMT               [7]MetEstadoYTiempo
	EstadoActual        Estado
	NombreArchivo       string
	Tamanio             int
	TiempoEntradaEstado int64 // Tiempo en el que entró al estado actual
	DuracionEstimada    float64
	//UltimaRafagaReal    float64
}

// Struct de metricas de estado y tiempo
type MetEstadoYTiempo struct {
	Estado    Estado
	Tiempo    int
	CantVeces int
}

// iota le asigna un valor incremental desde New hasta SuspBlocked
const (
	New Estado = iota
	Ready
	Exec
	Blocked
	Exit
	SuspReady
	SuspBlocked
)

var ID_IO int = 1

type DispositivoIO struct {
	ID         int    // ID único del dispositivo IO
	Nombre     string // Ej. "DISCO"
	IP         string
	PUERTO     int
	Disponible bool
	Ejecutando *SolicitudIO // PID actual bloqueando la IO
	//ColaEspera []*SolicitudIO // Procesos esperando esta IO
}

//var DispositivosIO map[string][]*DispositivoIO = make(map[string][]*DispositivoIO)

type DispositivosIOColas struct {
	Nombre       string
	Dispositivos []*DispositivoIO
	ColaEspera   []*SolicitudIO
}

var DispositivosIO map[string]*DispositivosIOColas = make(map[string]*DispositivosIOColas)

type SolicitudIO struct {
	Proceso *PCB
	Tiempo  int
}

type CPU struct {
	ID            int
	IP            string
	PUERTO        int
	Disponible    bool
	ProcesoActual *PCB
}

var CPUs map[int]*CPU = make(map[int]*CPU)

////////////////////////* COLAS DE ESTADOS *////////////////////////

type ColaProcesos struct {
	Procesos []*PCB
	Nombre   string
}

var TodosLosProcesos = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "TODOS_LOS_PROCESOS",
}

var ProcesosNew = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_NEW",
}

var ProcesosReady = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_READY",
}

var ProcesosExec = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_EXEC",
}

var ProcesosBlocked = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_BLOCKED",
}

var ProcesosSuspBlocked = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_SUSP_BLOCKED",
}

var ProcesosSuspReady = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_SUSP_READY",
}

var ProcesosExit = ColaProcesos{
	Procesos: []*PCB{},
	Nombre:   "PROCESOS_EXIT",
}

var PlaniLargoPlazoPausado bool = true

// Método String() para el tipo Estado (Esto es para los logs)
func (estado Estado) String() string {
	switch estado {
	case New:
		return "New"
	case Ready:
		return "Ready"
	case Exec:
		return "Exec"
	case Blocked:
		return "Blocked"
	case Exit:
		return "Exit"
	case SuspReady:
		return "SuspReady"
	case SuspBlocked:
		return "SuspBlocked"
	default:
		return "Desconocido"
	}
}

// Estructura para enviar proceso a memoria x espacio de memoria
type ProcesoMemoria struct {
	PID        int    `json:"pid"`
	Tamanio    int    `json:"tamanio"`
	NombreArch string `json:"nombrearchivo"`
}
type Mensaje struct {
	Mensaje string `json:"mensaje"`
}
