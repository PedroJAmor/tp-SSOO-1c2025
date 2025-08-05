package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error("Error al Iniciar Servidor" + err.Error())
		return
	}
}

func IniciarConfiguracion(filePath string) *globals.MemoriaConfig {
	var config *globals.MemoriaConfig
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leidos del .json en la estructura definida para el manejo de configs.

	return config
}

func RegistrarProceso(proceso *globals.Proceso) {
	globals.MutexProcesos.Lock()
	globals.Procesos[proceso.PID] = proceso
	globals.MutexProcesos.Unlock()
}

func ObtenerProceso(pid int) (*globals.Proceso, bool) {
	globals.MutexProcesos.Lock()
	proceso, existe := globals.Procesos[pid]
	globals.MutexProcesos.Unlock()
	return proceso, existe
}

// -------------------comunicacion CPU
func BuscarInstruccion(pid int, pc int) (string, error) {
	globals.MutexProcesos.Lock()
	proceso, existe := globals.Procesos[pid]
	globals.MutexProcesos.Unlock()
	if !existe {
		return "", fmt.Errorf("proceso PID %d no encontrado", pid)
	}

	if pc < len(proceso.Instrucciones) {
		return proceso.Instrucciones[pc], nil
	}

	return "", errors.New("no hay mas instrucciones disponibles")
}

// Leemos las instrucciones y las cargamos a un slide de string
func CargarPseudocodigo(pid int, nombreArchivo string) ([]string, error) {

	//creamos ruta de archivo del proceso
	rutaArchivo := globals.ServerConfig.Scripts_path + nombreArchivo
	contenido, err := os.ReadFile(rutaArchivo)
	if err != nil {
		return nil, fmt.Errorf("error al leer instrucciones para PID %d: %v", pid, err)
	}

	instrucciones := strings.Split(string(contenido), "\n") // Dividimos por linea
	return instrucciones, nil
}

// Iniciar proceso
func IniciarProceso(proceso globals.EspacioMemoriaProceso) error {
	// Leer el pseudocódigo desde el archivo
	instrucciones, err := CargarPseudocodigo(proceso.PID, proceso.NOMBREARCHIVO)
	if err != nil {
		slog.Error(fmt.Sprintf("error al cargar pseudocodigo para PID %d: %v", proceso.PID, err))
		return err
	}

	// Calcular la cantidad de páginas que necesita el proceso
	cantPaginas := CalcularCantFrame(proceso.TAMANIO)

	// Si el proceso tiene tamaño 0 no le asignamos marcos ni tabla jerárquica
	if cantPaginas == 0 {
		newProceso := &globals.Proceso{
			PID:             proceso.PID,
			TablaPaginas:    nil, // no necesita tabla
			Instrucciones:   instrucciones,
			Metricas:        &globals.MetricasProceso{}, // inicializar métricas
			MarcosAsignados: nil,                        // no tiene marcos
			Estado:          "ACTIVO",                   // proceso suspendido o des-suspendido
			PaginasEnSwap:   nil,                        // no usa swap
			TAMANIO:         0,
		}

		RegistrarProceso(newProceso)

		slog.Debug(fmt.Sprintf("## PID: %d - Proceso tamaño 0 creado (sin memoria asignada)", proceso.PID))
		return nil
	}

	// Para los demas procesos
	// Verificar si hay marcos suficientes disponibles y asignarlos
	marcosAsignados, err := AsignarFrame(cantPaginas)
	if err != nil {
		return fmt.Errorf("error al asignar marcos para PID %d: %v", proceso.PID, err)
	}

	// Crear tabla jerárquica de páginas
	tablaJerarquica := CrearTablaJerarquica(globals.ServerConfig.Number_of_levels, globals.ServerConfig.Entries_per_page)

	// Crear el proceso con toda la info necesaria
	newProceso := &globals.Proceso{
		PID:             proceso.PID,
		TablaPaginas:    tablaJerarquica,
		Instrucciones:   instrucciones,
		Metricas:        &globals.MetricasProceso{},
		MarcosAsignados: marcosAsignados,
		Estado:          "ACTIVO", // proceso suspendido o des-suspendido
		PaginasEnSwap:   nil,      // usarlo para buscarlo en la swap
		TAMANIO:         proceso.TAMANIO,
	}

	// Registrar el proceso en la memoria del sistema
	RegistrarProceso(newProceso)

	// Log de creación de proceso
	slog.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamaño: %d", proceso.PID, proceso.TAMANIO))

	return nil
}

func EliminarProceso(pid int) error {
	globals.MutexProcesos.Lock()
	defer globals.MutexProcesos.Unlock()

	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("proceso %d no existe", pid)
	}

	// Liberar recursos según el estado del proceso
	switch proceso.Estado {
	case "DESUSPENDIDO", "ACTIVO":
		slog.Debug("Liberar Marcos")
		globals.MutexMarcos.Lock()
		LiberarFramesBitmap(proceso.TablaPaginas)
		LiberarFramesAsignados(proceso.PID)
		globals.MutexMarcos.Unlock()
		proceso.MarcosAsignados = nil
	case "SUSPENDIDO":
		// Liberar bloques de SWAP si está suspendido
		slog.Debug("Liberar Pagina Swap")
		for _, swapIndex := range proceso.PaginasEnSwap {
			LiberarPaginaSwap(swapIndex)
		}
	default:
		return fmt.Errorf("proceso %d no está en estado DESUSPENDIDO o SUSPENDIDO", pid)
	}

	// Log de destrucción del proceso
	slog.Info(fmt.Sprintf(
		"## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d",
		proceso.PID,
		proceso.Metricas.AccesosATablaPaginas,
		proceso.Metricas.CantidadInstrucciones,
		proceso.Metricas.CantidadBajadasSwap,
		proceso.Metricas.CantidadSubidadMP,
		proceso.Metricas.Lecturas,
		proceso.Metricas.Escrituras,
	))

	// Limpiar estructuras
	proceso.PaginasEnSwap = nil
	proceso.TablaPaginas = nil
	proceso.Metricas = nil
	proceso.Instrucciones = nil

	//Eliminar del mapa global
	delete(globals.Procesos, pid)

	slog.Debug(fmt.Sprintf("Proceso %d eliminado. Marcos y SWAP liberados", pid))
	return nil
}
