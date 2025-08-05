package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"io"
	"kernel/globals"
	"log/slog"
	"net/http"
)

////////////////////////* COMUNICACION *////////////////////////

func EnviarACPU(proceso *globals.PCB, solicitud *globals.CPU) {
	body := map[string]int{
		"PID": proceso.PID,
		"PC":  proceso.PC,
	}

	bodyBytes, err := json.Marshal(body)

	if err != nil {
		slog.Error(fmt.Sprintf("Error serializando mensaje a CPU: %v", err))
		FinalizarProceso(solicitud.ProcesoActual)
		return
	}

	respBody, err := general.EnviarMensaje(
		solicitud.IP,
		solicitud.PUERTO,
		bodyBytes,
		"CPURequest",
	)

	if err != nil {
		slog.Error(fmt.Sprintf("Error al enviar a CPU: %v", err))
		FinalizarProceso(solicitud.ProcesoActual)
		return
	}

	slog.Debug(fmt.Sprintf("Respuesta CPU: %s", string(respBody)))

}

func RecibirCPU(w http.ResponseWriter, r *http.Request) {
	var data struct {
		ID     int    `json:"id"`
		IP     string `json:"ip"`
		Puerto int    `json:"puerto"`
	}
	bodyBytes, _ := io.ReadAll(r.Body)
	slog.Debug("Cuerpo recibido", "raw", string(bodyBytes))

	err := json.Unmarshal(bodyBytes, &data)

	//err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		slog.Error("Error decodificando datos de CPU")
		http.Error(w, "Formato inválido", http.StatusBadRequest)
		return
	}
	RegistrarCPU(data.ID, data.IP, data.Puerto)
	slog.Debug(fmt.Sprintf("CPU registrada: ID=%d, IP=%s, Puerto=%d", data.ID, data.IP, data.Puerto))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("CPU registrada correctamente"))
}

func RegistrarCPU(id int, ip string, puerto int) {
	globals.MutexCPUs.Lock()
	defer globals.MutexCPUs.Unlock()

	globals.CPUs[id] = &globals.CPU{
		ID:         id,
		IP:         ip,
		PUERTO:     puerto,
		Disponible: true,
	}
}

// Función thread-safe CPU
func ObtenerCPUDisponible() (*globals.CPU, bool) {
	globals.MutexCPUs.Lock()
	defer globals.MutexCPUs.Unlock()

	for _, cpu := range globals.CPUs {
		if cpu.Disponible {
			cpu.Disponible = false
			return cpu, true
		}
	}
	return nil, false
}

func LiberarCPU(cpuID int) {
	globals.MutexCPUs.Lock()
	defer globals.MutexCPUs.Unlock()

	if cpu, existe := globals.CPUs[cpuID]; existe {
		cpu.Disponible = true
		cpu.ProcesoActual = nil
	} else {
		slog.Warn(fmt.Sprintf("No se encontró la CPU con ID %d para liberar", cpuID))
	}
}
