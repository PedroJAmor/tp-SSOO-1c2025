package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"

	//"general"
	"log/slog"
	"net/http"
)

// CheckInterrupt consulta al Kernel si hay una interrupcion para el proceso p
// y limpia la TLB si corresponde.
func RecibirInterrupcion(w http.ResponseWriter, r *http.Request) {

	var data globals.Interrupcion

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		slog.Error("Error al decodificar interrupcion", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	globals.InterruptMutex.Lock()
	//globals.Interrupciones[data.PID] = true//mas datos
	globals.Interrupciones = append(globals.Interrupciones, data)
	globals.InterruptMutex.Unlock()

	slog.Info("## Llega interrupcion al puerto Interrupt") //obligatorio

	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

func CheckInterrupt(pid int, pc int) (bool, int, int) {
	globals.InterruptMutex.Lock()

	if len(globals.Interrupciones) > 0 {

		flagInterrupcionProcesada := false
		pidNuevo := -1
		pcNuevo := -1

		for _, interrupcion := range globals.Interrupciones {
			if interrupcion.PidActual == pid {
				flagInterrupcionProcesada = true
				slog.Debug(fmt.Sprintf("## PID: %d - Interrupcion encontrada - PC: %d", pid, pc))

				pidNuevo = interrupcion.PidNuevo
				pcNuevo = interrupcion.PCNuevo

				slog.Debug(fmt.Sprintf("## PID: %d - Interrupcion procesada - PC: %d", pid, pc))
			} else {
				slog.Debug(fmt.Sprintf("No se pudo procesar la interrupcion para el PID: %d - PC: %d", pid, pc))
			}
		}

		globals.Interrupciones = nil
		globals.InterruptMutex.Unlock()
		return flagInterrupcionProcesada, pidNuevo, pcNuevo
	}

	globals.InterruptMutex.Unlock()
	return false, -1, -1
}
