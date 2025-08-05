package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"time"
)

func IniciarTimerSuspension(proceso *globals.PCB, cantidad int) {

	time.Sleep(time.Duration(globals.ServerConfig.Suspension_time) * time.Millisecond)
	slog.Debug("terminó timer de suspensión para el proceso PID:", "pid", proceso.PID)

	globals.MutexColas.Lock()

	if proceso.EstadoActual == globals.Blocked && proceso.MEyMT[globals.Blocked].CantVeces == cantidad {

		slog.Debug(fmt.Sprintf("## (%d) - Suspendido por bloqueo prolongado", proceso.PID))

		globals.MutexColas.Unlock()

		CambiarEstadoProceso(proceso, globals.SuspBlocked)

		// Informar a Memoria que debe mover a swap
		body := map[string]int{"pid": proceso.PID}
		bodyBytes, _ := json.Marshal(body)
		_, err := general.EnviarMensaje(
			globals.ServerConfig.Ip_memory,
			globals.ServerConfig.Port_memory,
			bodyBytes,
			"suspenderProceso",
		)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar a swap - PID %d: %v", proceso.PID, err))
		}

		slog.Debug(fmt.Sprintf("## (%d) - Enviado a swap", proceso.PID))

		// Intentar reingreso de procesos
		//IntentarInicializarProcesos()
	} else {
		globals.MutexColas.Unlock()
	}
}
