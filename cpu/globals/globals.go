package globals

import (
	"sync"
)

type ConfigCpu struct {
	Port_cpu          int    `json:"port_cpu"`
	Ip_cpu            string `json:"ip_cpu"`
	Ip_memory         string `json:"ip_memory"`
	Port_memory       int    `json:"port_memory"`
	Ip_kernel         string `json:"ip_kernel"`
	Port_kernel       int    `json:"port_kernel"`
	Tlb_entries       int    `json:"tlb_entries"`
	Tlb_replacement   string `json:"tlb_replacement"`
	Cache_entries     int    `json:"cache_entries"`
	Cache_replacement string `json:"cache_replacement"`
	Cache_delay       int    `json:"cache_delay"`
	Log_level         string `json:"log_level"`
}

var ClientConfig *ConfigCpu

var CPUID int

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

// config memoria
var TAM_PAGINA int
var CANT_NIVELES int
var CANT_ENTRADAS_TABLA int

// Variable temporal para pasar el marco entre decode y execute
var MarcoActual int

// Estructura que espera la memoria
type PedidoDeInstruccion struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

// Estructura que devuelve decode
type InstruccionDecodificada struct {
	Operacion       string
	Parametros      []string
	DireccionFisica int // solo para instrucciones que acceden a memoria
}

// Estructura que representa un proceso simulado para el ciclo de instrucción
type Proceso struct {
	PID int // Identificador del proceso
	PC  int // Program Counter: indica qué instrucción debe ejecutar
}

// Estructuras y globals

type EntradaCache struct {
	PID        int
	Pagina     int
	Contenido  []byte
	Modificado bool
	Usado      bool // Bit de uso (CLOCK y CLOCK-M)
	Marco      int
	DirFisica  int
}

var (
	Cache            []*EntradaCache
	EntradasCache    int
	CacheReplacement string
	CacheMutex       sync.Mutex
	ClockPointer     int
)

// var Interrupciones = make(map[int]bool) // PID → bool
var InterruptMutex sync.Mutex

type Interrupcion struct {
	PidActual int `json:"pidActual"`
	PidNuevo  int `json:"pidNuevo"`
	PCNuevo   int `json:"pcnuevo"`
}

var Interrupciones []Interrupcion
