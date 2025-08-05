package utils

import (
	//"container/list"
	"cpu/globals"
	"fmt"
	"log/slog"
	"sync"
)

type EntradaTLB struct {
	PID    int
	Pagina int
	Marco  int
	Acceso int // se usa solo para LRU
}

var (
	tlb              []*EntradaTLB
	tlbEntries       int
	tlbReplacement   string
	tlbClock         int
	tlbAccessCounter int
	tlbMutex         sync.Mutex
)

func InicializarTLB(entries int) {
	tlbEntries = entries
	tlb = []*EntradaTLB{}
	tlbReplacement = globals.ClientConfig.Tlb_replacement
	tlbClock = 0
	tlbAccessCounter = 0
	if tlbEntries == 0 {
		slog.Debug("TLB deshabilitada (entries = 0)")
	} else {
		slog.Debug(fmt.Sprintf("TLB inicializada - Entradas: %d - Algoritmo: %s", tlbEntries, tlbReplacement))
	}
}

func BuscarEnTLB(pid int, pagina int) (int, bool) {
	// Si está deshabilitada, siempre Miss
	if tlbEntries == 0 {
		return 0, false
	}
	tlbMutex.Lock()
	defer tlbMutex.Unlock()

	for _, e := range tlb {
		if e.PID == pid && e.Pagina == pagina {
			e.Acceso = tlbAccessCounter // actualización LRU
			tlbAccessCounter++
			return e.Marco, true
		}
	}
	return 0, false
}

func ActualizarTLB(pid int, pagina int, marco int) {
	// Si está deshabilitada, no actualizamos
	if tlbEntries == 0 {
		return
	}

	tlbMutex.Lock()
	defer tlbMutex.Unlock()

	// Si ya existe, solo actualizar el marco sin cambiar la posición
	for _, e := range tlb {
		if e.PID == pid && e.Pagina == pagina {
			e.Marco = marco
			e.Acceso = tlbAccessCounter // actualizar para LRU si es necesario
			tlbAccessCounter++
			slog.Debug(fmt.Sprintf("TLB actualizada - PID: %d, Página: %d, Marco: %d (entrada existente)", pid, pagina, marco))
			return
		}
	}

	// Si está llena, se aplica reemplazo
	if len(tlb) >= tlbEntries {
		if tlbReplacement == "LRU" {
			// Buscar el menos usado
			minAcc := tlb[0].Acceso
			minIdx := 0
			for i, e := range tlb {
				if e.Acceso < minAcc {
					minAcc = e.Acceso
					minIdx = i
				}
			}
			tlb = append(tlb[:minIdx], tlb[minIdx+1:]...)
		} else { // FIFO por defecto
			eliminada := tlb[0]
			slog.Debug(fmt.Sprintf("TLB FIFO reemplazo - Eliminando PID: %d, Página: %d", eliminada.PID, eliminada.Pagina))
			tlb = tlb[1:]
		}
	}

	// Agregar nueva entrada
	tlb = append(tlb, &EntradaTLB{
		PID:    pid,
		Pagina: pagina,
		Marco:  marco,
		Acceso: tlbAccessCounter,
	})
	tlbAccessCounter++
	
	slog.Debug(fmt.Sprintf("TLB nueva entrada - PID: %d, Página: %d, Marco: %d (total entradas: %d)", pid, pagina, marco, len(tlb)))
}

func LimpiarTLB(pid int) {
	tlbMutex.Lock()
	defer tlbMutex.Unlock()

	// Recorrer la TLB y eliminar todas las entradas del proceso dado
	for i := 0; i < len(tlb); {
		if tlb[i].PID == pid {
			tlb = append(tlb[:i], tlb[i+1:]...)
		} else {
			i++
		}
	}

	slog.Debug(fmt.Sprintf("TLB limpiada para PID: %d", pid))
}
