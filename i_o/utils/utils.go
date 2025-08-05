package utils

import (
	//"bufio"
	//"bytes"
	"encoding/json"
	"fmt"
	"general"
	"i_o/globals"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// Función que recibe cómo parámetro la ubicación del .json con las configuraciones
func IniciarConfiguracion(filePath string) *globals.ConfigIO {

	var config *globals.ConfigIO
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leídos del .json en la estructura definida para el manejo de configs.

	return config
}

// Funciones propias de Servidor:
func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error(err.Error())
		return
	}
}

// para el handshake
func EnviarConfiguracionIO(nombreIO string) {
	handshake := map[string]interface{}{
		"nombre": nombreIO,
		"ip":     globals.ClientConfig.Ip_io,
		"puerto": globals.ClientConfig.Port_io,
	}
	slog.Debug(fmt.Sprintf("IO <%s> escuchando en puerto %d", nombreIO, globals.ClientConfig.Port_io))
	jsonData, err := json.Marshal(handshake)
	if err != nil {
		slog.Error("Error al serializar el handshake IO:", "error", err)
	} else {
		id, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "loggearIO")
		idNum := struct {
			IO_ID int `json:"IO_ID"`
		}{}
		errID := json.Unmarshal(id, &idNum)
		if errID != nil {
			slog.Error("No se pudo decodificar el ID del Kernel:", "error", err)
		} else {
			globals.IdIO = idNum.IO_ID
			slog.Debug(fmt.Sprintf("ID recibido del Kernel: %d", idNum))
		}

		if err != nil {
			slog.Error("No se pudo enviar handshake al Kernel", "error", err)
		} else {
			slog.Debug("Handshake IO enviado correctamente al Kernel")
		}

	}
}

// para recibir solicitu de KERNEL
func SimularIO(w http.ResponseWriter, r *http.Request) {
	var paquete globals.PaqueteIO
	decoder := json.NewDecoder(r.Body)

	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Error("Error al decodificar paquete:", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al procesar el paquete"))
		return
	}

	slog.Debug(fmt.Sprintf("Proceso recibido PID: %d, Tiempo: %d", paquete.PID, paquete.TiempoIO))

	// Validar que el PID no esté vacío y que el tiempo sea mayor a 0
	if paquete.PID < 0 || paquete.TiempoIO <= 0 {
		slog.Error("Datos inválidos recibidos", slog.Int("PID", paquete.PID), slog.Int("TiempoIO", paquete.TiempoIO))
		http.Error(w, "PID o Tiempo de I/O inválidos", http.StatusBadRequest)
		return
	}

	slog.Info("## PID: <" + strconv.Itoa(paquete.PID) + "> - Inicio de IO - Tiempo: <" + strconv.Itoa(paquete.TiempoIO) + ">") //slo.info recibe solo cadenas de caracteres.

	IniciarsimulacionIO(paquete.TiempoIO)

	//respuesta para el Kernel de IO recibido
	respuesta := map[string]interface{}{
		"respuesta": "OK",
	}
	w.Header().Set("Content-Type", "application/json") // Especificamos que la respuesta es JSON
	w.WriteHeader(http.StatusOK)                       // Código 200 → operación exitosa
	json.NewEncoder(w).Encode(respuesta)               // Enviar respuesta al Kernel

	slog.Info("## PID: <" + strconv.Itoa(paquete.PID) + "> - Fin de IO")
	NotificarFinIO(globals.NombreIO, paquete.PID) // Notificar al Kernel que la I/O ha finalizado
}

func IniciarsimulacionIO(tiempo int) {
	time.Sleep(time.Duration(tiempo) * time.Millisecond) // Simulación de I/O
}

func NotificarFinIO(nombre string, pid int) {
	body := map[string]interface{}{
		"id":     globals.IdIO,
		"nombre": nombre,
		"motivo": "FIN_IO",
	}
	jsonData, _ := json.Marshal(body)
	_, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "respuestaIO")
	if err != nil {
		slog.Error("Error al notificar FIN_IO al Kernel", "error", err)
	}
}

func ManejoDeDesconexion(nombre string) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {

		sig := <-sigs
		slog.Debug(fmt.Sprintf("Señal recibida: %v. Iniciando desconexión...", sig))

		body := map[string]interface{}{
			"id":     globals.IdIO,
			"nombre": nombre,
			"motivo": "DESCONECTADO",
		}
		jsonData, _ := json.Marshal(body)

		slog.Debug("Enviando mensaje de desconexión al kernel",
			"ip", globals.ClientConfig.Ip_kernel,
			"port", globals.ClientConfig.Port_kernel,
			"data", string(jsonData))

		_, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "respuestaIO")
		if err != nil {
			slog.Error("Error al enviar DESCONECTADO al Kernel", "error", err)
		} else {
			slog.Debug(fmt.Sprintf("IO <%s> desconectado correctamente", nombre))
		}
		os.Exit(0)
	}()

	time.Sleep(100 * time.Millisecond)
	slog.Debug("Manejo de desconexión inicializado correctamente")
}
