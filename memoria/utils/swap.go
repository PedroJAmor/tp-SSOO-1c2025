package utils

import (
	"fmt"
	"log/slog"
	"math"
	"memoria/globals"
	"os"
	"time"
)

// Inicializamos la swap
func InicializarSwap() error {
	swapPath := globals.ServerConfig.Swapfile_path

	if _, err := os.Stat(swapPath); os.IsNotExist(err) {
		file, err := os.Create(swapPath)
		if err != nil {
			return fmt.Errorf("error al crear archivo de swap: %v", err)
		}
		file.Close()
	}

	// Lo abrimos para lectura/escritura
	file, err := os.OpenFile(swapPath, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("error al abrir archivo de swap: %v", err)
	}
	defer file.Close()

	// Obtenemos tamanio actual del archivo
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("error al obtener informacion del archivo swap: %v", err)
	}

	cantPaginas := int(info.Size()) / globals.ServerConfig.Page_size

	// Inicializamos el bitmap (todo libre por default (false si esta libre))
	globals.BitmapSwap = make([]bool, cantPaginas) // si el archivo esta vacio, arranca en 0 paginas

	slog.Debug(fmt.Sprintf("Swap inicializado - Paginas: %d ", cantPaginas))
	return nil
}

// Asignamos paginas
func AsignarPaginaSwap() int {
	globals.MutexSwap.Lock()
	defer globals.MutexSwap.Unlock()
	for i, ocupado := range globals.BitmapSwap {
		if !ocupado {
			//busca en el bitMapSwap uno libre y lo devuelve, cambia el flag a true
			slog.Debug("Se asigna", "PAGINA:", i)
			globals.BitmapSwap[i] = true
			return i
		}
	}
	//Si no hay lugar, agregamos nueva pagina al bitmap y lo devolvemos
	globals.BitmapSwap = append(globals.BitmapSwap, true)
	// slog.Debug("Se asigna cuando o hay espacio en la bitmap", "pagina: ", len(globals.BitmapSwap)-1)
	return len(globals.BitmapSwap) - 1
}

// Liberar Paginas
func LiberarPaginaSwap(indice int) {
	globals.MutexSwap.Lock()
	defer globals.MutexSwap.Unlock()

	if indice >= 0 && indice < len(globals.BitmapSwap) {

		globals.BitmapSwap[indice] = false
	}
}

// Escribir Swap
/* func EscribirEnSwap(indice int, datos []byte) error {
	globals.MutexSwapFile.Lock()
	defer globals.MutexSwapFile.Unlock()

	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	offset := int64(indice * globals.ServerConfig.Page_size)
	_, err = file.WriteAt(datos, offset)
	return err
} */

func EscribirEnSwap(file *os.File, indice int, datos []byte) error {
	offset := int64(indice * globals.ServerConfig.Page_size)
	requiredSize := offset + int64(len(datos))

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("error al obtener información del archivo SWAP: %v", err)
	}

	if info.Size() < requiredSize {
		if err := file.Truncate(requiredSize); err != nil {
			return err
		}
	}

	_, err = file.WriteAt(datos, offset)
	return err
}

func LeerDesdeSwap(indice int) ([]byte, error) {
	globals.MutexSwapFile.Lock()
	defer globals.MutexSwapFile.Unlock()

	file, err := os.Open(globals.ServerConfig.Swapfile_path)
	if err != nil {
		return nil, fmt.Errorf("error al abrir archivo SWAP: %v", err)
	}
	defer file.Close()

	offset := int64(indice * globals.ServerConfig.Page_size)
	buffer := make([]byte, globals.ServerConfig.Page_size)

	// Validar tamaño del archivo antes de leer
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("error al obtener información del archivo SWAP: %v", err)
	}

	if offset+int64(len(buffer)) > info.Size() {
		return nil, fmt.Errorf("lectura fuera de rango: offset %d, tamaño %d, archivo %d", offset, len(buffer), info.Size())
	}

	// Realizar lectura
	_, err = file.ReadAt(buffer, offset)
	if err != nil {
		return nil, fmt.Errorf("error al leer desde SWAP en offset %d: %v", offset, err)
	}

	return buffer, nil
}

// Leer desde la swap
func LeerDesdeSwap0(indice int) ([]byte, error) {
	globals.MutexSwapFile.Lock()
	defer globals.MutexSwapFile.Unlock()

	file, err := os.Open(globals.ServerConfig.Swapfile_path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	buffer := make([]byte, globals.ServerConfig.Page_size)
	offset := int64(indice * globals.ServerConfig.Page_size)
	_, err = file.ReadAt(buffer, offset)
	return buffer, err
}

func CalcularNumeroPagina(nivelActual, indiceEntrada, nivelesTotales, entradasPorNivel, baseLogica int) int {
	potencia := nivelesTotales - nivelActual
	return baseLogica*entradasPorNivel + indiceEntrada*int(math.Pow(float64(entradasPorNivel), float64(potencia)))
}

func SwappearTablaJerarquica(tabla globals.TablaPaginas, nivelActual, paginaBase, pid int, file *os.File) error {
	// slog.Debug(fmt.Sprintf("SwappearTablaJerarquica: Nivel actual %d, Página base %d, PID %d", nivelActual, paginaBase, pid))
	// slog.Debug(fmt.Sprintf("Tabla tiene %d entradas", len(tabla)))

	for i, entrada := range tabla {
		//slog.Debug(fmt.Sprintf("Procesando entrada %d de %d", i, len(tabla)))
		if entrada == nil {
			slog.Error(fmt.Sprintf("Entrada nula en nivel %d, índice %d", nivelActual, i))
			continue
		}

		// Calcular número de página lógica
		paginaLogica := CalcularNumeroPagina(
			nivelActual,
			i,
			globals.ServerConfig.Number_of_levels,
			globals.ServerConfig.Entries_per_page,
			paginaBase,
		)

		if nivelActual == globals.ServerConfig.Number_of_levels {
			//eliminar despues
			// slog.Debug("estoy en el ultimo nivel de la tabla", "pid", pid)

			//swapear toda página con marco válido, aunque Presente sea false
			if entrada.Marco >= 0 && entrada.Presente {
				/* if !entrada.Presente {
					entrada.Presente = true // aseguramos flag
				} */

				// Obtener contenido de memoria
				//globals.MutexMarcos.Lock()
				inicio := entrada.Marco * globals.ServerConfig.Page_size
				contenido := make([]byte, globals.ServerConfig.Page_size)
				copy(contenido, globals.EspacioDeMemoria[inicio:inicio+globals.ServerConfig.Page_size])
				//globals.MutexMarcos.Unlock()

				// Asignar página en SWAP y escribir contenido
				swapIndex := AsignarPaginaSwap()
				err := EscribirEnSwap(file, swapIndex, contenido)
				if err != nil {
					LiberarPaginaSwap(swapIndex)
					return fmt.Errorf("error al escribir en SWAP: %v", err)
				}

				//Guardar en el mapa de páginas en swap
				//globals.MutexProcesos.Lock()
				globals.Procesos[pid].PaginasEnSwap[paginaLogica] = swapIndex
				globals.Procesos[pid].Metricas.CantidadBajadasSwap++
				//globals.MutexProcesos.Unlock()

				// Liberar el marco físico
				//globals.MutexMarcos.Lock()
				if entrada.Marco >= 0 && entrada.Marco < len(globals.MarcosLibres) {
					globals.MarcosLibres[entrada.Marco] = false
				}

				entrada.Marco = -1
				entrada.Presente = false
				//globals.MutexMarcos.Unlock()

				slog.Debug(fmt.Sprintf("PID %d - Página lógica %d swappeada en bloque %d", pid, paginaLogica, swapIndex))
				// slog.Debug(fmt.Sprintf("Simulando retardo de SWAP para PID %d", pid))
				time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
			} else {
				//slog.Debug(fmt.Sprintf("PID %d - Página lógica %d no tiene marco asignado o no está presente", pid, paginaLogica))
			}

		} else if entrada.Subtabla != nil {
			// Recursión para niveles superiores
			err := SwappearTablaJerarquica(entrada.Subtabla, nivelActual+1, paginaLogica, pid, file)
			if err != nil {
				return err
			}
			//slog.Debug(fmt.Sprintf("SwappearTablaJerarquica: Procesando entrada %d en nivel %d", i, nivelActual))
		}
	}
	return nil
}

// Suspender
func Suspender(pid int) error {
	globals.MutexProcesos.Lock()
	defer globals.MutexProcesos.Unlock()

	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("proceso %d no encontrado", pid)
	}

	slog.Debug(fmt.Sprintf("Suspensión iniciada para PID %d", pid))

	// Si el proceso tiene tamaño 0, solo cambiamos estado
	if proceso.TAMANIO == 0 {
		proceso.Estado = "SUSPENDIDO"
		slog.Debug(fmt.Sprintf("PID %d - Proceso tamaño 0 suspendido (sin páginas ni swap)", pid))
		return nil
	}

	// Abrimos archivo swap
	slog.Debug("se abre archivo swap")
	globals.MutexSwapFile.Lock()
	defer globals.MutexSwapFile.Unlock()
	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("error al abrir archivo SWAP: %v", err)
	}
	//defer func() {
	defer file.Close()

	//	globals.MutexSwapFile.Unlock()
	//}()

	proceso.PaginasEnSwap = make(map[int]int) // direccion logica (indice SWAP)

	// Recorrer tabla jerárquica y swappear páginas con marco
	err = SwappearTablaJerarquica(proceso.TablaPaginas, 1, 0, pid, file)
	if err != nil {

		return fmt.Errorf("no se pudo acceder a la tabla para swappear los marcos")
	}

	// Liberar marcos físicos marcados en la jerarquía
	globals.MutexMarcos.Lock()
	slog.Debug(fmt.Sprintf("PID %d - Swap completado. Liberando marcos...", pid))
	LiberarFramesBitmap(proceso.TablaPaginas)
	LiberarFramesAsignados(pid)
	slog.Debug(fmt.Sprintf("PID %d - Marcos liberados. Estado final: SUSPENDIDO", pid))
	globals.MutexMarcos.Unlock()

	proceso.MarcosAsignados = nil
	proceso.Estado = "SUSPENDIDO"

	slog.Debug(fmt.Sprintf("PID %d - Suspendido con %d páginas en swap", pid, len(proceso.PaginasEnSwap)))
	return nil
}

func ObtenerIndicesEntrada(direccionLogica int) []int {
	indices := []int{}
	niveles := globals.ServerConfig.Number_of_levels
	entradas := globals.ServerConfig.Entries_per_page

	for i := 0; i < niveles; i++ {
		potencia := int(math.Pow(float64(entradas), float64(niveles-i-1)))
		indice := direccionLogica / potencia
		indices = append(indices, indice)
		direccionLogica %= potencia
	}
	return indices
}

// DesSuspender
func DesSuspender(pid int) error {
	globals.MutexProcesos.Lock()
	defer globals.MutexProcesos.Unlock()

	proceso, existe := globals.Procesos[pid]

	if !existe {
		return fmt.Errorf("proceso %d no encontrado", pid)
	}

	slog.Debug(fmt.Sprintf("Des-suspensión iniciada para PID %d", pid))

	// Si el proceso tiene tamaño 0, solo cambiamos estado
	if proceso.TAMANIO == 0 {
		proceso.Estado = "DESUSPENDIDO"
		slog.Debug(fmt.Sprintf("PID %d - Proceso tamaño 0 des-suspendido (sin páginas ni swap)", pid))
		return nil
	}

	if proceso.Estado != "SUSPENDIDO" {
		return fmt.Errorf("proceso %d no está suspendido", pid)
	}

	cantPaginas := len(proceso.PaginasEnSwap)

	if len(proceso.PaginasEnSwap) > 0 {

		if !EspacioDisponible(cantPaginas * globals.ServerConfig.Page_size) {
			return fmt.Errorf("memoria insuficiente para des-suspender proceso %d", pid)
		}

		marcos, err := AsignarFrame(cantPaginas)
		if err != nil {
			return fmt.Errorf("error al asignar marcos: %v", err)
		}
		// Abrimos archivo swap
		slog.Debug("se abre archivo swap")
		globals.MutexSwapFile.Lock()
		defer globals.MutexSwapFile.Unlock()
		file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_RDWR, 0666)
		if err != nil {
			return fmt.Errorf("error al abrir archivo SWAP: %v", err)
		}
		defer file.Close()

		i := 0
		for paginaLogica, swapIndex := range proceso.PaginasEnSwap {
			// Leer desde SWAP
			buffer := make([]byte, globals.ServerConfig.Page_size)
			offset := swapIndex * globals.ServerConfig.Page_size
			_, err := file.ReadAt(buffer, int64(offset))
			if err != nil {
				return fmt.Errorf("error leyendo página lógica %d desde SWAP: %v", paginaLogica, err)
			}

			// Escribir en marco
			//globals.MutexMemoria.Lock()
			marco := marcos[i]
			inicio := marco * globals.ServerConfig.Page_size
			copy(globals.EspacioDeMemoria[inicio:], buffer)
			//globals.MutexMemoria.Unlock()

			//globals.MutexProcesos.Lock()
			proceso.MarcosAsignados = append(proceso.MarcosAsignados, marco)
			//globals.MutexProcesos.Unlock()

			// Acceder a entrada jerárquica y actualizar
			indices := ObtenerIndicesEntrada(paginaLogica)
			entrada, err := AccederTablaPagina(pid, indices)
			if err != nil {
				return fmt.Errorf("error accediendo a entrada de página lógica %d: %v", paginaLogica, err)
			}
			entrada.Presente = true
			entrada.Marco = marco

			// Liberar swap y loguear
			LiberarPaginaSwap(swapIndex)
			slog.Debug(fmt.Sprintf("PID %d - Página lógica %d restaurada en marco %d", pid, paginaLogica, marco))

			time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
			i++
		}
	} else if len(proceso.PaginasEnSwap) == 0 {
		slog.Debug("el proceso tiene 0 paginas en swap")
		// Si no hay páginas en swap, asignamos marcos directamente
		if !EspacioDisponible(proceso.TAMANIO) {
			return fmt.Errorf("memoria insuficiente para des-suspender proceso %d", pid)
		}
		cantidadMarcos := CalcularCantFrame(proceso.TAMANIO)
		proceso.MarcosAsignados, _ = AsignarFrame(cantidadMarcos)

	}

	proceso.PaginasEnSwap = make(map[int]int)
	proceso.Estado = "DESUSPENDIDO"
	proceso.Metricas.CantidadSubidadMP++ //cantidad de des-suspensiones del proceso

	slog.Debug(fmt.Sprintf("PID %d des-suspendido - %d páginas restauradas", pid, cantPaginas))
	return nil
}
