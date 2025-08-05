package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	//"crypto/sha256"
)

// Función que recibe cómo parámetro la ubicación del .json con las configuraciones
func IniciarConfiguracion(filePath string) *globals.ConfigCpu {
	var config *globals.ConfigCpu
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leídos del .json en la estructura definida para el manejo de configs.

	// Loguear deshabilitación de TLB y Cache
	if config.Tlb_entries == 0 {
		slog.Debug("TLB deshabilitada (entries = 0)")
	}
	if config.Cache_entries == 0 {
		slog.Debug("Cache deshabilitada (entries = 0)")
	}

	return config
}
func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error(err.Error())
		return
	}
}

func IniciarProceso(respuesta http.ResponseWriter, solicitud *http.Request) {
	decoder := json.NewDecoder(solicitud.Body)
	var procesoAEjecutar globals.PedidoDeInstruccion

	err := decoder.Decode(&procesoAEjecutar)
	if err != nil {

		slog.Debug("Error al decodificar mensaje" + err.Error())
		respuesta.WriteHeader(http.StatusBadRequest)
		respuesta.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Debug("Me llego el proceso:", "PID", procesoAEjecutar.PID)
	CicloInstruccion(procesoAEjecutar)

	respuesta.WriteHeader(http.StatusOK)
	respuesta.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje globals.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Debug("Error al decodificar mensaje" + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Debug("Me llego un mensaje de un cliente", "Mensaje:", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}


func EnviarConfiguracionCPU() error {

	var data struct {
		ID     int    `json:"id"`
		IP     string `json:"ip"`
		Puerto int    `json:"puerto"`
	}
	data.ID = globals.CPUID
	data.IP = globals.ClientConfig.Ip_cpu
	data.Puerto = globals.ClientConfig.Port_cpu

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("error al serializar el mensaje de CPU: %v", err)
	}

	resp , err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "loggearCPU")
	if err != nil {
		return fmt.Errorf("error al enviar mensaje: %v", err)
	}

	slog.Debug("Respuesta del Kernel", "body", string(resp))


	return nil
}
