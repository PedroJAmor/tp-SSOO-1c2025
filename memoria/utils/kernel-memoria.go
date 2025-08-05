package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
)

// funcion donde kernel envia json y verifica si hay espacio libre o no
func VerificarMemoria(peticion http.ResponseWriter, solicitud *http.Request) {
	var proceso globals.EspacioMemoriaProceso

	// Decodificar el JSON recibido
	err := json.NewDecoder(solicitud.Body).Decode(&proceso)
	if err != nil {
		slog.Error("Error al decodificar solicitud de memoria:", "error", err.Error())
		http.Error(peticion, "Solicitud Invalida", http.StatusBadRequest)
		return
	}
	slog.Debug("Parametros que nos llega de KERNEL", "PID: ", proceso.PID, "TAMANIO:", proceso.TAMANIO, "NombreArchivo", proceso.NOMBREARCHIVO)
	// VERIFICA SI HAY ESPACIO SUFICIENTE
	if EspacioDisponible(proceso.TAMANIO) {
		// Intentar crear el proceso
		if err := IniciarProceso(proceso); err != nil {
			slog.Error("Error al crear estructura del proceso", "error", err.Error())
			http.Error(peticion, "Error interno al asignar memoria", http.StatusInternalServerError)
			return
		}

		// Respuesta exitosa
		respuesta := globals.Respuesta{Status: "OK"}
		peticion.Header().Set("Content-Type", "application/json")
		json.NewEncoder(peticion).Encode(respuesta)

		//slog.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamanio: %d", proceso.PID, proceso.TAMANIO))
	} else {
		// No hay espacio
		respuesta := globals.Respuesta{Status: "ERROR"}
		peticion.Header().Set("Content-Type", "application/json")
		json.NewEncoder(peticion).Encode(respuesta)

		slog.Debug(fmt.Sprintf("No se pudo Asignar Memoria al proceso PID: %d", proceso.PID))
	}
}

// finaliza el proceso
func FinalizarProceso(w http.ResponseWriter, r *http.Request) {
	var req globals.SolicitudFinalizarProceso

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	slog.Debug("Pedido de Finalizar proceso", "Pid:", req.PID, "Tamanio: ", req.TAMANIO)

	err := EliminarProceso(req.PID)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al finalizar proceso %d: %v", req.PID, err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

func SuspenderProceso(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID int `json:"pid"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	err := Suspender(req.PID)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al suspender proceso %d: %v", req.PID, err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//Respuesta que espera kernel
	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

func DesuspenderProceso(w http.ResponseWriter, r *http.Request) {
	var proceso globals.EspacioMemoriaProceso

	if err := json.NewDecoder(r.Body).Decode(&proceso); err != nil {
		http.Error(w, "solicitud inválida", http.StatusBadRequest)
		return
	}

	slog.Debug("Llamar a DesSuspender()")

	// Llamar a la lógica de des-suspensión
	err := DesSuspender(proceso.PID)
	if err != nil {
		respuesta := globals.Respuesta{Status: "ERROR"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(respuesta)

		slog.Debug(fmt.Sprintf("No se pudo Des-suspender el proceso PID: %d", proceso.PID))
		return
	}
	slog.Debug("Des-suspender Exitoso antes de enviar a kernel")
	// Responder OK
	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
	slog.Debug("Des-suspender Exitoso")
}

func MemoryDump(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID int `json:"pid"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Solicitud invalida", http.StatusBadRequest)
		return
	}

	slog.Info(fmt.Sprintf("## PID: %d - Memory Dump solicitado", req.PID))

	if err := CrearArchivoMemoryDump(req.PID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}
