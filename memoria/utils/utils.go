package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
)


//handshake con cpu
func ConfigMemoria(w http.ResponseWriter, r *http.Request) {
	var mensaje struct {
		Mensaje string `json:"mensaje"`
	}

	err := json.NewDecoder(r.Body).Decode(&mensaje)
	if err != nil {
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	slog.Debug(fmt.Sprintf("Handshake recibido desde CPU: %s", mensaje))

	var respuesta struct {
		TAM_PAGINA          int `json:"tam_pagina"`
		CANT_NIVELES        int `json:"cant_niveles"`
		CANT_ENTRADAS_TABLA int `json:"cant_entredas_tabla"`
	}
	respuesta.TAM_PAGINA = globals.ServerConfig.Page_size
	respuesta.CANT_NIVELES = globals.ServerConfig.Number_of_levels
	respuesta.CANT_ENTRADAS_TABLA = globals.ServerConfig.Entries_per_page

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)

	slog.Debug("CPU conectada - 	Respondiendo parametros de memoria")
}

//handshake con kernel
func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje globals.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Error("Error al decodificar mensaje: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Debug("Me llego un mensaje de un cliente", "Mensaje:", mensaje)

	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}
