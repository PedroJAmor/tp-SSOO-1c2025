package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"math"
	"time"
)

// Traduce una dirección lógica a física simulando MMU + TLB
func TraducirDireccionLogica(pid int, dirLogica int) (int, error) {
	dirFisica, _, err := TraducirDireccionLogicaConMarco(pid, dirLogica)
	return dirFisica, err
}

// Versión extendida que también devuelve el marco físico
func TraducirDireccionLogicaConMarco(pid int, dirLogica int) (int, int, error) {
	// calcular número de página y desplazamiento
	nroPagina := int(math.Floor(float64(dirLogica) / float64(globals.TAM_PAGINA))) //1)
	desplazamiento := dirLogica % globals.TAM_PAGINA                               //2)

	// buscar en la TLB solo si está habilitada
	if globals.ClientConfig.Tlb_entries > 0 {
		if marco, ok := BuscarEnTLB(pid, nroPagina); ok {
			dirFisica := marco*globals.TAM_PAGINA + desplazamiento
			slog.Info(fmt.Sprintf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina)) //obligatorio
			return dirFisica, marco, nil
		}
	}

	slog.Info(fmt.Sprintf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina)) //obligatorio

	entradas := make([]int, globals.CANT_NIVELES)
	for nivel := 1; nivel <= globals.CANT_NIVELES; nivel++ {
		exp := globals.CANT_NIVELES - nivel
		divisor := int(math.Pow(float64(globals.CANT_ENTRADAS_TABLA), float64(exp)))
		entradas[nivel-1] = (nroPagina / divisor) % globals.CANT_ENTRADAS_TABLA
	}

	
	ip := globals.ClientConfig.Ip_memory
	port := globals.ClientConfig.Port_memory
	//url := fmt.Sprintf("http://%s:%s/obtenerMarco", ip, port)
	slog.Debug(fmt.Sprintf("Obteniendo marco de Memoria para PID: %d, Página: %d, Entradas: %v", pid, nroPagina, entradas))
	// Preparar el payload para enviar a Memoria

	payload := map[string]interface{}{
		"pid":     pid,
		"entradas": entradas,
	}
	jsonData, _ := json.Marshal(payload)

	resp, err := general.EnviarMensaje(ip, port, jsonData, "obtenerMarco")
	//resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al obtener marco desde Memoria", "error", err)
		return 0, 0, err
	}

	var data struct {
		Marco    int  `json:"marco"`
		Presente bool `json:"presente"`
	}
	err = json.Unmarshal(resp, &data)
	if err != nil {
		slog.Error("Error al parsear marco de Memoria", "error", err)
		return 0, 0, err
	}

	marco := data.Marco
	slog.Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página: %d - Marco: %d", pid, nroPagina, marco)) //obligatorio

	
	if globals.ClientConfig.Tlb_entries > 0 {
		ActualizarTLB(pid, nroPagina, marco)
	}

	
	time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

	// Calcular dirección física
	dirFisica := marco*globals.TAM_PAGINA + desplazamiento
	return dirFisica, marco, nil
}
