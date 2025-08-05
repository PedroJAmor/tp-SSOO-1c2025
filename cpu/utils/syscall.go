package utils

import (
	"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log"
	"log/slog"
	"net/http"
	"strconv"
)

func SyscallIO(p globals.PedidoDeInstruccion, instruccion string, parametros []string) {
	slog.Debug(fmt.Sprintf("## (%d) - Solicitó syscall: IO", p.PID))

	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/syscall", ip, port)

	payload := map[string]interface{}{
		"pid":         p.PID,
		"instruccion": instruccion, //sirve tambien como motivo
		"parametros":  parametros,
		"pc":          p.PC,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Error al serializar JSON para syscall IO", "error", err)
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al hacer POST de syscall IO al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

}

func SyscallInitProc(p globals.PedidoDeInstruccion, instruccion string, parametros []string) {
	slog.Debug(fmt.Sprintf("## (%d) - Solicitó syscall: INIT_PROC", p.PID))

	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/syscall", ip, port)

	var payload struct {
		PID         int      `json:"pid"`
		Instruccion string   `json:"instruccion"`
		Parametros  []string `json:"parametros"`
		PC          int      `json:"pc"`
	}
	payload.PID = p.PID
	payload.Instruccion = instruccion
	payload.Parametros = parametros
	payload.PC = p.PC

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar INIT_PROC al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

}

// le solicita a la memoria, junto al PID que lo solicitó, que haga un Dump del proceso
func SyscallDumpMemory(p globals.PedidoDeInstruccion, instruccion string, parametros []string) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/syscall", ip, port)

	payload := map[string]interface{}{
		"pid":         p.PID,
		"instruccion": instruccion,
		"tamanio":     parametros,
		"pc":          p.PC,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar DUMP_MEMORY al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

	// Si todo va bien, el proceso se desbloquea. Si no, va a EXIT (eso lo resuelve Kernel)
	slog.Debug(fmt.Sprintf("## (%d) - Solicitó syscall: DUMP_MEMORY", p.PID))
}

func SyscallExit(p globals.PedidoDeInstruccion, instruccion string, parametros []string) error {

	payload := map[string]interface{}{
		"pid":         p.PID,
		"instruccion": instruccion,
		"tamanio":     parametros,
		"pc":          p.PC,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "syscall")
	if err != nil {
		return err
	}
	var respuesta struct {
		Mensaje string `json:"mensaje"`
	}
	_ = json.Unmarshal(resp, &respuesta)
	if respuesta.Mensaje == "OK" {
		slog.Debug("Proceso terminado correctamente")
	}
	log.Printf("Syscall EXIT enviada al Kernel para el PID: %d", p.PID)
	return nil
}
