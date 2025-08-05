package utils

import (
	"fmt"
	"log/slog"
	"memoria/globals"
	"os"
	"time"
)

func CrearArchivoMemoryDump(pid int) error {
	// Proteger acceso al mapa de procesos
	globals.MutexProcesos.Lock()
	proceso, ok := globals.Procesos[pid]
	globals.MutexProcesos.Unlock()

	if !ok {
		return fmt.Errorf("proceso PID %d no encontrado", pid)
	}

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("%s/%d-%s.dmp", globals.ServerConfig.Dump_path, pid, timestamp)

	// Crear la carpeta si no existe
	if err := os.MkdirAll(globals.ServerConfig.Dump_path, os.ModePerm); err != nil {
		return fmt.Errorf("error creando carpeta dump: %v", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("error creando archivo dump: %v", err)
	}
	defer file.Close()

	entradas := ObtenerUltimosNivel(proceso.TablaPaginas)
	slog.Debug(fmt.Sprintf("Total de páginas presentes para PID %d: %d", pid, len(entradas)))
	pageSize := globals.ServerConfig.Page_size

	for _, entrada := range entradas {
		if entrada.Presente {
			offset := entrada.Marco * pageSize
			if offset+pageSize > len(globals.EspacioDeMemoria) {
				return fmt.Errorf("offset fuera de rango: %d, tamaño de memoria: %d", offset+pageSize, len(globals.EspacioDeMemoria))
			}
			globals.MutexMemoria.Lock()
			contenido := globals.EspacioDeMemoria[offset : offset+pageSize]
			globals.MutexMemoria.Unlock()

			slog.Debug(fmt.Sprintf("Escribiendo marco %d en dump para PID %d", entrada.Marco, pid))
			if _, err := file.Write(contenido); err != nil {
				return fmt.Errorf("error escribiendo marco %d en dump: %v", entrada.Marco, err)
			}
		}
	}

	slog.Debug(fmt.Sprintf("Dump exitoso para PID %d en %s", pid, filename))
	return nil
}

func ObtenerUltimosNivel(tabla globals.TablaPaginas) []*globals.EntradaPagina {
	var ultimasPag []*globals.EntradaPagina

	for _, entrada := range tabla {
		if entrada.Subtabla == nil {
			//ultimo nivel
			slog.Debug(fmt.Sprintf("Entrada encontrada: Marco %d, Presente %v", entrada.Marco, entrada.Presente))

			ultimasPag = append(ultimasPag, entrada)
		} else {
			//subTablas, seguir recorriendo
			subTablas := ObtenerUltimosNivel(entrada.Subtabla)
			ultimasPag = append(ultimasPag, subTablas...)
		}
	}

	return ultimasPag
}
