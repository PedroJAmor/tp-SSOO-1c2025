package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"strconv"
	"strings"
	//"time"
)

func Fetch(proceso globals.PedidoDeInstruccion) (string, error) {
	slog.Info(fmt.Sprintf("## PID: %d - FETCH - Program Counter: %d", proceso.PID, proceso.PC)) //obligatorio

	// Armamos el request con PID y PC
	req := globals.PedidoDeInstruccion{
		PID: proceso.PID,
		PC:  proceso.PC,
	}

	// Lo convertimos a JSON (Marshal)
	reqBytes, err := json.Marshal(req)
	if err != nil {
		slog.Error("Error al codificar request para Memoria", "error", err)
		return "EXIT", nil
	}

	// Hacemos la peticion POST a Memoria
	bodyBytes, err := general.EnviarMensaje(
		globals.ClientConfig.Ip_memory,
		globals.ClientConfig.Port_memory,
		reqBytes,
		"obtenerInstruccion",
	)
	if err != nil {
		slog.Error("Error al hacer peticion a Memoria", "error", err)
		return "EXIT", nil
	}

	// Estructura esperada de la respuesta JSON
	var res struct {
		Instruccion string `json:"instruccion"`
	}

	// Parseamos el JSON recibido
	err = json.Unmarshal(bodyBytes, &res)
	if err != nil {
		slog.Error("Error al parsear el JSON de Memoria", "error", err)
		return "EXIT", nil
	}

	slog.Debug("Instruccion obtenida desde Memoria", "instr", res.Instruccion)
	return res.Instruccion, nil
}

// Decode
func Decode(instruccion string, p globals.PedidoDeInstruccion) (globals.InstruccionDecodificada, error) {
	partes := strings.Fields(instruccion)
	if len(partes) == 0 {
		return globals.InstruccionDecodificada{}, fmt.Errorf("instruccion vacia")
	}

	decoded := globals.InstruccionDecodificada{
		Operacion:  partes[0],
		Parametros: partes[1:],
	}

	if decoded.Operacion == "READ" || decoded.Operacion == "WRITE" {
		dirLog, _ := strconv.Atoi(partes[1])
		dirFisica, marco, err := TraducirDireccionLogicaConMarco(p.PID, dirLog)
		if err != nil {
			return globals.InstruccionDecodificada{}, err
		}
		decoded.DireccionFisica = dirFisica
		// Guardamos el marco en una variable global temporal para usarlo en Execute
		globals.MarcoActual = marco
	}

	return decoded, nil
}

// Execute
func Execute(p *globals.PedidoDeInstruccion, instr globals.InstruccionDecodificada) bool {
	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %v", p.PID, instr.Operacion, instr.Parametros)) //obligatorio

	switch instr.Operacion {
	case "NOOP":
		return true

	case "WRITE":
		valorTexto := instr.Parametros[1]
		data := []byte(valorTexto)

		EscribirEnMemoria(p.PID, instr.DireccionFisica, data)

		return true

	case "READ":
		tam, _ := strconv.Atoi(instr.Parametros[1])
		valor := LeerDeMemoria(p.PID, instr.DireccionFisica, tam)
		if valor == nil {
			slog.Error("Error al leer de memoria, valor es nil", "PID", p.PID, "DireccionFisica", instr.DireccionFisica)
			return false
		} //valorLeido := string(valor)

		return true

	case "GOTO":
		nuevoPC, _ := strconv.Atoi(instr.Parametros[0])
		p.PC = nuevoPC
		slog.Debug("GOTO ejecutado", "nuevo PC", nuevoPC)
		return true

	case "IO":
		SyscallIO(*p, instr.Operacion, instr.Parametros)
		return false

	case "INIT_PROC":

		SyscallInitProc(*p, instr.Operacion, instr.Parametros)
		return true

	case "DUMP_MEMORY":
		SyscallDumpMemory(*p, instr.Operacion, instr.Parametros)
		return false

	case "EXIT":
		slog.Info("## Finaliza el proceso", "PID", p.PID)
		LimpiarTLB(p.PID)
		LimpiarCache(p.PID)
		SyscallExit(*p, instr.Operacion, instr.Parametros)
		return false

	default:
		slog.Warn("Instruccion no reconocida", "Instr", instr.Operacion)
		return false
	}
}

func CicloInstruccion(proceso globals.PedidoDeInstruccion) {
	var interrumpido bool
	var pidNuevo int
	var pcNuevo int

	for {
		// FETCH
		rawInstr, err := Fetch(proceso)
		if err != nil {
			slog.Error("Error obteniendo instruccion", "error", err)
			break
		}

		// DECODE
		decoded, err := Decode(rawInstr, proceso)
		if err != nil {
			slog.Error("Error en Decode", "error", err)
			break
		}

		// EXECUTE
		proceso.PC++
		flagExecute := Execute(&proceso, decoded)
		/*if !flagExecute {
			break
		}*/

		// CHECK INTERRUPT
		interrumpido, pidNuevo, pcNuevo = CheckInterrupt(proceso.PID, proceso.PC)
		if interrumpido {
			slog.Debug(fmt.Sprintf("## PID: %d - Proceso interrumpido", proceso.PID))

			break // Detiene el ciclo de instruccion
		}

		if !flagExecute {
			break
		}
		//PC++
		//proceso.PC++
	}

	if interrumpido {
		var procesoAEjecutar globals.PedidoDeInstruccion

		procesoAEjecutar.PID = pidNuevo
		procesoAEjecutar.PC = pcNuevo

		slog.Debug("Me llego el proceso:", "PID", procesoAEjecutar.PID)
		CicloInstruccion(procesoAEjecutar)
	}
}
