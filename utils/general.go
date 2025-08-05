package general

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
)

func ConfigurarLogger(ruta_log string, log_level string) {

	//Crear el archivo modulo.log en modo escritura, si ocurre algún error finalizamos con panic.
	logFile, err := os.OpenFile(ruta_log, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)

	if err != nil {
		panic(err)
	}

	// Usa io.MultiWriter para escribir a múltiples destinos: consola y archivo.
	//mW := io.MultiWriter(os.Stdout, logFile)
	mW := io.MultiWriter(os.Stdout, logFile)
	// Convertir el Log_Level del config al tipo slog.Level.
	level, err := convertirLogLevelDeConfig(log_level)

	// Crear un nuevo manejador de registros (handler) para colocar.
	handler := slog.NewTextHandler(mW, &slog.HandlerOptions{
		Level: level, // Toma el valor del level_log que se define arriba con convertirLogLevelDeConfig.
	})

	// Configura slog para que use el manejador que creamos anteriormente.
	slog.SetDefault(slog.New(handler))

	// Escribimos en el log el warning que obtenemos por no setear el log_level
	if err != nil {
		slog.Warn(err.Error())
	}

	slog.Debug("Se ha configurado correctamente el logger y el archivo de configuración")
}

// El objetivo de esta función es seterar dinámicamente el nivel de log que deseamos tener en el sistema.
func convertirLogLevelDeConfig(levelStr string) (slog.Level, error) {
	switch levelStr {
	case "DEBUG":
		return slog.LevelDebug, nil
	case "INFO":
		return slog.LevelInfo, nil
	case "WARN":
		return slog.LevelWarn, nil
	case "ERROR":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("no hay un Log_level seteado, se coloca INFO por default")
	}
}

//------------cliente-------------
func EnviarMensaje(ip string, puerto int, mensajeTxt []byte, endpoint string) ([]byte, error) { //endpoint: define la ruta o el punto final específico en el servidor al que se enviará el mensaje.
	url := fmt.Sprintf("http://%s:%d/%s", ip, puerto, endpoint)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(mensajeTxt))
	if err != nil {
		slog.Debug("error enviando mensaje a ip:%s puerto:%d", ip, puerto)
		return nil, err
	}
	defer resp.Body.Close()

	slog.Debug(fmt.Sprintf("Estado de la respuesta del servidor del MENSAJE: %s", resp.Status) )//Para saber si la solicitud fue exitosa o fallida a nivel HTTP

	respBody, err := io.ReadAll(resp.Body) //Lee todo el contenido del cuerpo de la respuesta HTTP (resp.Body) utilizando la función io.ReadAll() del paquete io.
	if err != nil {
		log.Printf("error leyendo la respuesta del servidor: %v", err)
		return nil, err
	}

	//slog.Debug(fmt.Sprintf("Cuerpo de la respuesta del servidor del MENSAJE: %s", string(respBody))) //Para ver el contenido que devolvió el servidor
	return respBody, nil
}
