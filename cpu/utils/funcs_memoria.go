package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"time"
)

// configsque me envia memoria
func SolicitarConfiguracionMemoria() error {
	var data struct {
		Mensaje string `json:"mensaje"`
	}
	data.Mensaje = "solicito configuracion de memoria"

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("error al serializar el mensaje de CPU: %v", err)
	}
	respBody, err := general.EnviarMensaje(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory, jsonData, "configMemoria")
	if err != nil {
		slog.Error("Error al enviar mensaje a Memoria:", "Error", err.Error())
		return err
	}

	var configTmp struct {
		TAM_PAGINA          int `json:"tam_pagina"`
		CANT_NIVELES        int `json:"cant_niveles"`
		CANT_ENTRADAS_TABLA int `json:"cant_entredas_tabla"`
	}

	if err := json.Unmarshal(respBody, &configTmp); err != nil {
		slog.Error("Error al decodificar respuesta de Memoria:", "Error", err.Error())
		return err
	}

	//Asignamos directamente a las variables globales
	globals.TAM_PAGINA = configTmp.TAM_PAGINA
	globals.CANT_ENTRADAS_TABLA = configTmp.CANT_ENTRADAS_TABLA
	globals.CANT_NIVELES = configTmp.CANT_NIVELES

	slog.Debug(fmt.Sprintf("Handshake completo - Tamanio Pagina: %d bytes - Entradas por tabla: %d",
		globals.TAM_PAGINA, globals.CANT_ENTRADAS_TABLA))

	return nil
}

// Lee un valor entero desde la direccion logica (con cache)
func LeerDeMemoria(pid int, dirFisica int, tam int) []byte {

	slog.Debug(fmt.Sprintf("PID: %d - Iniciando Lectura - Dirección Física: %d", pid, dirFisica))

	pageSize := globals.TAM_PAGINA
	numPagina := dirFisica / pageSize

	marco := globals.MarcoActual
	contenido := LeerPaginaEnCacheConMarco(pid, numPagina, dirFisica, tam, marco)

	// Validar que el contenido no sea nil
	if contenido == nil {
		slog.Warn("Contenido leído es nil", "PID", pid, "dirFisica", dirFisica, "tam", tam)
		return nil
	}

	slog.Info(fmt.Sprintf("PID: %d - Acción: LEER - Dirección Física: %d - Valor: %s", pid, dirFisica, string(contenido))) //obligatorio 
	time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

	return contenido
}

// Escribe un valor entero en la dirección lógica (con caché)
func EscribirEnMemoria(pid int, dirFisica int, valor []byte) {
	pageSize := globals.TAM_PAGINA
	numPagina := dirFisica / pageSize

	marco := globals.MarcoActual
	
	//guardar página modificada en caché
	EscribirPaginaEnCache(pid, numPagina, valor, marco, dirFisica)

	slog.Info(fmt.Sprintf("PID: %d - Acción: ESCRIBIR - Dirección Física: %d - Valor: %d", pid, dirFisica, valor))
	time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

}
