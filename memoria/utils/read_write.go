package utils

import (
	"fmt"
	"log/slog"
	"memoria/globals"
	"time"
)

func InicializarMemoriaUsuario() {
	globals.EspacioDeMemoria = make([]byte, globals.ServerConfig.Memory_size)

}

// Leer Memoria
func LeerMemoria(pid int, direccionFisica int, tamanio int) ([]byte, error) {
	globals.MutexProcesos.Lock()
	proceso, existe := globals.Procesos[pid]
	globals.MutexProcesos.Unlock()

	if !existe {
		return nil, fmt.Errorf("proceso PID %d no existe", pid)
	}

	pageSize := globals.ServerConfig.Page_size
	memoria := globals.EspacioDeMemoria

	//Validacion de rangos
	if direccionFisica < 0 || tamanio <= 0 {
		return nil, fmt.Errorf("direccion o cantidad invalida")
	}
	if (direccionFisica + tamanio) > len(memoria) {
		return nil, fmt.Errorf("lectura excede tamanio de memoria")
	}

	//Validar que no cruza el límite de la página
	paginaInicio := direccionFisica / pageSize
	paginaFin := (direccionFisica + tamanio - 1) / pageSize
	if paginaInicio != paginaFin {
		return nil, fmt.Errorf("la lectura cruza el limite de una pagina")
	}

	// Retardo de acceso
	time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Memory_delay))

	//Realizar lectura
	globals.MutexMemoria.Lock()
	datos := memoria[direccionFisica:(direccionFisica + tamanio)]
	globals.MutexMemoria.Unlock()

	//Actualizar métricas
	globals.MutexProcesos.Lock()
	proceso.Metricas.Lecturas++
	globals.MutexProcesos.Unlock()

	slog.Info(fmt.Sprintf("## PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", pid, direccionFisica, tamanio))

	return datos, nil
}

// Escribir Memoria
func EscribirMemoria(pid int, direccionFisica int, datos []byte) error {
	globals.MutexProcesos.Lock()
	proceso, existe := globals.Procesos[pid]
	globals.MutexProcesos.Unlock()
	if !existe {
		return fmt.Errorf("proceso PID %d no encontrado", pid)
	}

	memoriaUsuario := globals.EspacioDeMemoria

	bytesDatos := datos
	tamanioDatos := len(bytesDatos)

	// Validar que no se salga del rango de memoria
	if (direccionFisica + tamanioDatos) > len(memoriaUsuario) {
		return fmt.Errorf("la escritura excede el limite de memoria")
	}

	// Retardo de acceso
	time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Memory_delay))

	// Escribir en memoria
	globals.MutexMemoria.Lock()
	copy(memoriaUsuario[direccionFisica:], bytesDatos)
	globals.MutexMemoria.Unlock()

	//slog.Debug("Espacio de memoria actualizado: ", "RAM", memoriaUsuario)
	// Actualizar metrica
	globals.MutexProcesos.Lock()
	proceso.Metricas.Escrituras++
	globals.MutexProcesos.Unlock()

	slog.Info(fmt.Sprintf("## PID: %d - Escritura - Dir. Física: %d - Tamaño: %d", pid, direccionFisica, tamanioDatos))

	return nil
}
