package utils

import (
	"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Inicialización
func InicializarCache(entries int, algoritmo string) {
	globals.EntradasCache = entries
	globals.CacheReplacement = algoritmo
	globals.Cache = []*globals.EntradaCache{}
	globals.ClockPointer = 0
	slog.Debug(fmt.Sprintf("Cache inicializada - Entradas: %d - Algoritmo: %s", entries, algoritmo))
}

/* // Leer una página desde la caché (si está). Si no traerla desde Memoria.
func LeerPaginaEnCache(pid int, pagina int, dirFisica int, tam int) []byte {
	return LeerPaginaEnCacheConMarco(pid, pagina, dirFisica, tam, dirFisica/globals.TAM_PAGINA)
} */

// Versión extendida que recibe el marco correcto
func LeerPaginaEnCacheConMarco(pid int, pagina int, dirFisica int, tam int, marco int) []byte {
	globals.CacheMutex.Lock()
	defer globals.CacheMutex.Unlock()

	if globals.EntradasCache == 0 {
		// Cache deshabilitada
		slog.Debug(fmt.Sprintf("PID: %d - Cache deshabilitada - Leyendo directo Memoria", pid))
		return LeerPaginaDesdeMemoria(pid, dirFisica, tam)
	}

	// Buscar en caché
	for _, entrada := range globals.Cache {
		if entrada.PID == pid && entrada.Pagina == pagina {
			entrada.Usado = true
			bytesLeidos := CalcularBytesLeidos(entrada, dirFisica, tam)

			if bytesLeidos == nil {
				slog.Error("Error al calcular bytes leídos desde cache", "PID", pid, "pagina", pagina)
				return nil
			}

			time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

			slog.Info(fmt.Sprintf("PID: %d - Cache Hit - Pagina: %d", pid, pagina)) //cache hit lectura

			slog.Debug(fmt.Sprintf("Bytes leídos: %s", string(bytesLeidos)))

			return bytesLeidos
		}
	}

	slog.Info(fmt.Sprintf("PID: %d - Cache Miss - Pagina: %d", pid, pagina)) //cache miss lectura

	// Simular acceso a Memoria
	dirFisica2 := marco * globals.TAM_PAGINA
	contenido := LeerPaginaDesdeMemoria(pid, dirFisica2, globals.TAM_PAGINA)

	slog.Debug(fmt.Sprintf("CONTENIDO LEÍDO: %v", string(contenido)))

	// Usar el marco que se pasa como parámetro
	AgregarACache(pid, pagina, contenido, false, marco, dirFisica)

	// Buscar la entrada recién agregada en lugar de asumir que está al final
	var entradaReciente *globals.EntradaCache
	for _, entrada := range globals.Cache {
		if entrada.PID == pid && entrada.Pagina == pagina {
			entradaReciente = entrada
			break
		}
	}

	if entradaReciente == nil {
		slog.Error("Error: no se pudo encontrar la entrada recién agregada a cache")
		return nil
	}

	bytesLeidos := CalcularBytesLeidos(entradaReciente, dirFisica, tam)

	if bytesLeidos == nil {
		slog.Error("Error al calcular bytes leídos desde entrada recién agregada", "PID", pid, "pagina", pagina)
		return nil
	}

	time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

	return bytesLeidos
}

func CalcularBytesLeidos(entrada *globals.EntradaCache, dirFisica int, tam int) []byte {
	pageSize := globals.TAM_PAGINA
	offset := dirFisica % pageSize

	// Validar que no se salga del rango
	if offset+tam > len(entrada.Contenido) {
		slog.Error(fmt.Sprintf("Offset fuera de rango: offset=%d, tam=%d, contenido_len=%d", offset, tam, len(entrada.Contenido)))
		// Si el offset es válido pero no hay suficientes bytes, devolver los que estén disponibles
		if offset < len(entrada.Contenido) {
			return entrada.Contenido[offset:]
		}
		return nil
	}

	// Extraer exactamente los bytes solicitados
	return entrada.Contenido[offset : offset+tam]
}

// Escribir en una página (modificando el contenido en caché)
func EscribirPaginaEnCache(pid int, pagina int, contenido []byte, marco int, dirFisica int) {
	globals.CacheMutex.Lock()
	defer globals.CacheMutex.Unlock()

	if globals.EntradasCache == 0 {
		// Cache deshabilitada - escribir directo en Memoria
		slog.Debug(fmt.Sprintf("PID: %d - Cache deshabilitada - Escribiendo directo Memoria", pid))

		EscribirPaginaEnMemoria(pid, dirFisica, contenido, marco)

		time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

		return
	}

	for _, entrada := range globals.Cache {
		if entrada.PID == pid && entrada.Pagina == pagina {
			/* offset := dirFisica % globals.TAM_PAGINA

			if offset+len(contenido) > len(entrada.Contenido) {
				slog.Error(fmt.Sprintf("WRITE fuera de rango: offset %d + len %d > página (%d)", offset, len(contenido), len(entrada.Contenido)))
				return
			}

			copy(entrada.Contenido[offset:], contenido)
			*/
			entrada.Contenido = contenido
			entrada.DirFisica = dirFisica
			entrada.Modificado = true
			entrada.Usado = true

			slog.Info(fmt.Sprintf("PID: %d - Cache Hit - Pagina: %d (actualizada),", pid, pagina)) //Cache hit escritura
			time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)
			return
		}
	}

	slog.Info(fmt.Sprintf("PID: %d - Cache Miss - Pagina: %d", pid, pagina)) //cache miss escritura
	// No modificamos el marco aquí, se debe pasar el correcto desde la traducción
	AgregarACache(pid, pagina, contenido, true, marco, dirFisica)
	time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)
}

// Limpia la caché de un proceso y escribe páginas modificadas en Memoria
func LimpiarCache(pid int) {
	globals.CacheMutex.Lock()
	defer globals.CacheMutex.Unlock()

	for i := 0; i < len(globals.Cache); {
		entrada := globals.Cache[i]
		if entrada.PID == pid {
			if entrada.Modificado {
				EscribirPaginaEnMemoria(entrada.PID, entrada.DirFisica, entrada.Contenido, entrada.Marco)
				// slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d - Frame: %d", entrada.PID, entrada.Pagina, entrada.Marco))
			}
			globals.Cache = append(globals.Cache[:i], globals.Cache[i+1:]...)
		} else {
			i++
		}
	}
}

// Algoritmo de reemplazo
func AgregarACache(pid int, pagina int, contenido []byte, modificado bool, marco int, dirFisica int) {

	if len(globals.Cache) < globals.EntradasCache {
		// Espacio disponible
		slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina)) //cache add

		globals.Cache = append(globals.Cache, &globals.EntradaCache{
			PID:        pid,
			Pagina:     pagina,
			Contenido:  contenido,
			Modificado: modificado,
			Usado:      true,
			Marco:      marco,
			DirFisica:  dirFisica,
		})
		// Log de la caché
		for i, e := range globals.Cache {
			slog.Debug(fmt.Sprintf("CACHE[%d] -> PID=%d, Pagina=%d, DirFisica=%d, Marco=%d, Modificado=%v, Usado=%v",
				i, e.PID, e.Pagina, e.DirFisica, e.Marco, e.Modificado, e.Usado))
		}
		return
	}

	// Selección de víctima según el algoritmo configurado
	switch globals.CacheReplacement {
	case "CLOCK":
		reemplazoClock(pid, pagina, contenido, modificado, marco, dirFisica)
	case "CLOCK-M":
		reemplazoClockM(pid, pagina, contenido, modificado, marco, dirFisica)
	default:
		slog.Warn("Algoritmo de reemplazo desconocido, usando CLOCK por defecto")
		reemplazoClock(pid, pagina, contenido, modificado, marco, dirFisica)
	}

	slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina)) //obligatorio
}

// CLOCK tradicional
func reemplazoClock(pid int, pagina int, contenido []byte, modificado bool, marco int, dirFisica int) {
	for {
		entrada := globals.Cache[globals.ClockPointer]
		slog.Debug(fmt.Sprintf("La entrada elegida es: pid %d, pag %d, modificado %v, dirFisica %d, marco %d, usado %v", entrada.PID, entrada.Pagina, entrada.Modificado,
			entrada.DirFisica, entrada.Marco, entrada.Usado))

		if !entrada.Usado {
			if entrada.Modificado {
				EscribirPaginaEnMemoria(entrada.PID, entrada.DirFisica, entrada.Contenido, entrada.Marco)
				//slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d - Frame: %d", entrada.PID, entrada.Pagina, entrada.Marco)) //obligatorio
			}

			globals.Cache[globals.ClockPointer] = &globals.EntradaCache{
				PID:        pid,
				Pagina:     pagina,
				Contenido:  contenido,
				Modificado: modificado,
				Usado:      true,
				Marco:      marco,
				DirFisica:  dirFisica,
			}
			slog.Debug(fmt.Sprintf("PID: %d - Cache Replace - Página: %d - DirFisica: %d", pid, pagina, dirFisica))
			globals.ClockPointer = (globals.ClockPointer + 1) % globals.EntradasCache
			return
		}

		entrada.Usado = false
		globals.ClockPointer = (globals.ClockPointer + 1) % globals.EntradasCache
	}
}

// CLOCK Mejorado (CLOCK-M)
func reemplazoClockM(pid int, pagina int, contenido []byte, modificado bool, marco int, dirFisica int) {
	for vuelta := 0; vuelta < 4; vuelta++ {
		for i := 0; i < globals.EntradasCache; i++ {
			entrada := globals.Cache[globals.ClockPointer]

			slog.Debug(fmt.Sprintf(
				"CLOCK-M [vuelta %d] Ptr:%d -> Victima PID:%d Pag:%d U:%v M:%v DirFisica:%d",
				vuelta, globals.ClockPointer, entrada.PID, entrada.Pagina, entrada.Usado, entrada.Modificado, entrada.DirFisica))

			switch vuelta {
			case 0, 2:
				// Clase 1: U=0 M=0 → reemplazar directo
				if !entrada.Usado && !entrada.Modificado && (vuelta%2 == 0) {
					slog.Debug(fmt.Sprintf("CLOCK-M >> Clase1 (U=0,M=0) -> reemplazando Pag:%d", entrada.Pagina))
					reemplazarEntrada(entrada, pid, pagina, contenido, modificado, marco, dirFisica)
					return
				}

			case 1, 3:
				// Clase 2: U=0 M=1 → solo en la segunda vuelta
				if !entrada.Usado && entrada.Modificado && (vuelta%2 == 1) {
					slog.Debug(fmt.Sprintf("CLOCK-M >> Clase2 (U=0,M=1) -> WriteBack Pag:%d", entrada.Pagina))
					EscribirPaginaEnMemoria(entrada.PID, entrada.DirFisica, entrada.Contenido, entrada.Marco)
					reemplazarEntrada(entrada, pid, pagina, contenido, modificado, marco, dirFisica)
					return
				}
				entrada.Usado = false // Bajar bit de uso
			}

			// Clases 3 y 4: bajar bit de uso y avanzar
			//entrada.Usado = false
			globals.ClockPointer = (globals.ClockPointer + 1) % globals.EntradasCache
		}
	}
	slog.Warn("CLOCK-M >> No se encontró víctima después de 2 vueltas (esto no debería pasar)")
}

// Helper para reemplazo
func reemplazarEntrada(vieja *globals.EntradaCache, pid int, pagina int, contenido []byte, modificado bool, marco int, dirFisica int) {
	*vieja = globals.EntradaCache{
		PID:        pid,
		Pagina:     pagina,
		Contenido:  contenido,
		Modificado: modificado,
		Usado:      true,
		Marco:      marco,
		DirFisica:  dirFisica,
	}
	slog.Debug(fmt.Sprintf("PID: %d - Cache Replace - Página: %d", pid, pagina))
	globals.ClockPointer = (globals.ClockPointer + 1) % globals.EntradasCache
}

// Comunicación con Memoria
func LeerPaginaDesdeMemoria(pid int, dirFisica int, tam int) []byte {
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/leer", ip, port)

	payload := map[string]int{
		"pid":             pid,
		"direccionFisica": dirFisica,
		"tamanio":         tam,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al solicitar página a Memoria", "error", err)
		return make([]byte, globals.TAM_PAGINA)
	}
	defer resp.Body.Close()

	var res struct {
		Contenido []byte `json:"contenido"`
	}

	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		slog.Error("Error al decodificar contenido de página", "error", err)
		return make([]byte, globals.TAM_PAGINA)
	}
	slog.Debug(fmt.Sprintf("PID: %d - LEYÓ DE MEMORIA - DirFisica: %d - Contenido: %s", pid, dirFisica, string(res.Contenido)))
	return res.Contenido

}

func EscribirPaginaEnMemoria(pid int, dirFisica int, contenido []byte, marco int) {
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/escribir", ip, port)

	slog.Debug(fmt.Sprintf("DEBUG >> Enviando a memoria: dirFisica=%d marco=%d", dirFisica, marco))

	payload := map[string]interface{}{
		"pid":             pid,
		"direccionFisica": dirFisica,
		"datos":           contenido,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar página a Memoria", "error", err)
		return
	}
	defer resp.Body.Close()

	numeroPagina := dirFisica / globals.TAM_PAGINA
	slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d - Frame: %d", pid, numeroPagina, marco))

}
