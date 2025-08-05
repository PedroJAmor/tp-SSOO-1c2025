package utils

import (
	"encoding/json"
	"general"
	"kernel/globals"
	"log/slog"
	"strings"
)

func ValidarEspacioMemoria(proceso globals.ProcesoMemoria) bool {
	pcb := BuscarPCB(proceso.PID)
	if pcb == nil {
		slog.Warn("ValidarEspacioMemoria - Proceso no encontrado", "pid", proceso.PID)
		return false
	}

	// Determinar el endpoint
	var endpoint string
	switch pcb.EstadoActual {
	case globals.SuspReady:
		endpoint = "desuspenderProceso"
	case globals.New:
		endpoint = "verificarMemoria"
	default:
		slog.Warn("ValidarEspacioMemoria - Estado no válido para validación", "pid", proceso.PID, "estado", pcb.EstadoActual.String())
		return false
	}

	// Serializar el proceso a JSON
	mensaje, err := json.Marshal(proceso)
	if err != nil {
		slog.Error("Error codificando mensaje para memoria", "error", err)
		return false
	}

	slog.Debug("ValidarEspacioMemoria - Enviando mensaje a memoria", "pid", proceso.PID, "endpoint", endpoint)


	// Enviar mensaje a memoria
	respMemoriaJson, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, mensaje, endpoint)
	if err != nil {
		slog.Warn("No hay espacio suficiente en memoria (error de conexión)", "pid", proceso.PID)
		return false
	}

	slog.Debug("ValidarEspacioMemoria - Respuesta de memoria recibida", "pid", proceso.PID)


	// Decodificar respuesta JSON
	var respuesta struct {
		Status string `json:"status"`
	}

	if err := json.Unmarshal(respMemoriaJson, &respuesta); err != nil {
		slog.Error("Fallo al decodificar respuesta de memoria", "pid", proceso.PID, "error", err)
		return false
	}

	// Evaluar respuesta
	if strings.ToUpper(respuesta.Status) == "OK" {
		slog.Debug("Memoria disponible confirmada para PID", "pid", proceso.PID)
		return true
	}

	slog.Debug("No hay memoria suficiente para PID", "pid", proceso.PID)
	return false
}

/*
func ValidarEspacioMemoria(procesoMemoria globals.ProcesoMemoria) bool {

	pcb := BuscarPCB(procesoMemoria.PID)
	if pcb == nil {
		slog.Warn("ValidarEspacioMemoria - Proceso no encontrado", "pid", procesoMemoria.PID)
		return false
	}

	var endpoint string
	switch pcb.EstadoActual {
	case globals.SuspReady:
		endpoint = "desuspenderProceso"
	case globals.New:
		endpoint = "verificarMemoria"
	default:
		slog.Warn("ValidarEspacioMemoria - Estado no válido para validación", "pid", procesoMemoria.PID, "estado", pcb.EstadoActual.String())
		return false
	}

	mensaje, err := json.Marshal(procesoMemoria) // codifica para mandar el espacio a memoria
	if err != nil {
		slog.Error("Error codificando mensaje.")
		return false
	}

	respMemoriaJson, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, mensaje, endpoint)

	var respuesta struct {
		Status string `json:"status"`
	}

	err = json.Unmarshal(respMemoriaJson, &respuesta)
	if err != nil {
		slog.Error("Fallo al decodificar la respuesta de memoria para crear el proceso con PID:", "pid", procesoMemoria.PID)
		return false
	}

	disponible := respuesta.Status == "OK"
	if disponible {
		slog.Debug("Memoria disponible confirmada para el proceso PID:", "pid", procesoMemoria.PID)
	} else {
		slog.Debug("Memoria NO disponible para el proceso PID:", "pid", procesoMemoria.PID)
	}

	return disponible
}*/

// Syscall exit
func LiberarMemoria(p globals.ProcesoMemoria) bool {
	body, _ := json.Marshal(p)
	resp, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, body, "finalizarProceso")

	if err != nil {
		slog.Error("Error al liberar memoria", "PID", p.PID)
		return false
	}

	var r struct{ Status string }
	json.Unmarshal(resp, &r)

	if r.Status == "OK" {
		slog.Debug("Memoria liberada para PID:", "PID", p.PID)
		return true
	}

	return false
}
