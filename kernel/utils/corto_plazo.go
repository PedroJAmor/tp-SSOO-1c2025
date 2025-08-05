package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"math"
	"sort"
	"time"
)

func EjecutarPlanificadorCortoPlazo() {

	for {
		ready := ObtenerProcesosReady()
		exec := ObtenerProcesosExec()

		if len(ready) == 0 {
			time.Sleep(300 * time.Millisecond)
		}

		candidatos := ObtenerCandidatosOrdenadosCortoPlazo(ready)
		var pids []int
		for _, candidato := range candidatos {
			pids = append(pids, candidato.PID)
		}
		slog.Debug(fmt.Sprintf("PCP [%s] - PIDs de candidatos ordenados: %v",
			globals.ServerConfig.Scheduler_algorithm, pids))

		procesosExec := ObtenerExecOrdenado(exec)

		var pidsExec []int
		for _, proceso := range procesosExec {
			pidsExec = append(pidsExec, proceso.PID)
		}
		slog.Debug(fmt.Sprintf("PCP [%s] - Procesos en ejecución: %v",
			globals.ServerConfig.Scheduler_algorithm, pidsExec))

		for _, proceso := range candidatos {
			// Intentar obtener una CPU disponible
			cpu, hayDisponible := ObtenerCPUDisponible()
			if hayDisponible {
				cpu.ProcesoActual = proceso
				CambiarEstadoProceso(proceso, globals.Exec)

				go EnviarACPU(proceso, cpu)
				slog.Debug(fmt.Sprintf("PCP [%s] - PID %d enviado a CPU %d",
					globals.ServerConfig.Scheduler_algorithm, proceso.PID, cpu.ID))

			} else if globals.ServerConfig.Scheduler_algorithm == SRT && len(procesosExec) > 0 {

				// Lógica de desalojo para SRT cuando no hay CPUs disponibles

				slog.Debug(fmt.Sprintf("Evaluando desalojo: PID %d (%.2fs) vs PID %d (%.2fs)",
					proceso.PID, proceso.DuracionEstimada,
					procesosExec[0].PID, TiempoRestante(procesosExec[0])))

				if proceso.DuracionEstimada < TiempoRestante(procesosExec[0]) {
					slog.Info(fmt.Sprintf("## (%d) SRT - Desalojado por algoritmo SRT",
						procesosExec[0].PID,
					))

					slog.Debug(fmt.Sprintf("SRT - Desalojo: PID %d (%.2fs) reemplaza a PID %d (%.2fs)",
						proceso.PID, proceso.DuracionEstimada,
						procesosExec[0].PID, TiempoRestante(procesosExec[0])))

					go InterrumpirCPU(procesosExec[0], proceso)
				}
				break
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func ObtenerCandidatosOrdenadosCortoPlazo(procesos []*globals.PCB) []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	var candidatos []*globals.PCB

	switch globals.ServerConfig.Scheduler_algorithm {
	case FIFO:
		candidatos = procesos
	case SJF, SRT:

		candidatos = make([]*globals.PCB, len(procesos))
		copy(candidatos, procesos)
		sort.Slice(candidatos, func(i, j int) bool {
			return int(candidatos[i].DuracionEstimada) < int(candidatos[j].DuracionEstimada)
		})
	default:
		slog.Warn(fmt.Sprintf("Algoritmo no reconocido: %s", globals.ServerConfig.Scheduler_algorithm))
		candidatos = procesos
	}

	return candidatos
}

func ObtenerExecOrdenado(procesos []*globals.PCB) []*globals.PCB {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	candidatos := make([]*globals.PCB, len(procesos))
	copy(candidatos, procesos)
	sort.Slice(candidatos, func(i, j int) bool {
		return int(candidatos[i].DuracionEstimada) > int(candidatos[j].DuracionEstimada)
	})

	return candidatos
}

// Función thread-safe CPU
func InterrumpirCPU(actual *globals.PCB, elegido *globals.PCB) {

	cpu := BuscarCPUPorProceso(actual)

	// Interrumpir el proceso en ejecución y esperar respuesta
	interrupcionBody := map[string]interface{}{
		"PidActual": actual.PID,
		"PidNuevo":  elegido.PID,
		"PCNuevo":   elegido.PC,
	}

	jsonData, _ := json.Marshal(interrupcionBody)

	// Enviar interrupción y esperar respuesta sincrónica
	resp, err := general.EnviarMensaje(cpu.IP, cpu.PUERTO, jsonData, "checkInterrupt") //http.Post("http://CPU_IP/interrupt", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error enviando interrupción a CPU", "error", err)
		return
	}

	var r struct{ Status string }
	err = json.Unmarshal(resp, &r)
	if err != nil {
		slog.Error("Error al interpretar respuesta de interrupción", "error", err)
		return
	}

	// Verificar que la CPU aceptó la interrupción
	if r.Status == "OK" {
		// CPU aceptó la interrupción
		globals.MutexCPUs.Lock()
		cpu.ProcesoActual = elegido
		actual.DuracionEstimada -= TiempoEjecutado(actual)
		globals.MutexCPUs.Unlock()
		CambiarEstadoProceso(actual, globals.Ready)
		CambiarEstadoProceso(elegido, globals.Exec)

		// Enviar el nuevo proceso a la CPU
		// go EnviarACPU(elegido, cpu)
		slog.Debug(fmt.Sprintf("Interrumpiendo PID %d y enviando PID %d a CPU %d",
			actual.PID, elegido.PID, cpu.ID))
	} else {
		slog.Warn("CPU rechazó la interrupción", "status", r.Status)
	}
}

func BuscarCPUPorProceso(proceso *globals.PCB) *globals.CPU {

	for _, cpu := range globals.CPUs {
		if cpu.ProcesoActual == proceso {
			return cpu
		}
	}
	return nil
}

////////////////////////* CALCULO SJF *////////////////////////

// Metodo que calcula el tiempo restante
func TiempoEjecutado(p *globals.PCB) float64 {
	if p.EstadoActual == globals.Exec {
		return float64(time.Now().UnixMilli() - p.TiempoEntradaEstado)
	} else {
		return 0
	}
}

func TiempoRestante(p *globals.PCB) float64 {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()
	return math.Max(0, p.DuracionEstimada-TiempoEjecutado(p))
}

func ActualizarEstimacionSJF(p *globals.PCB) {

	rafagaReal := TiempoEjecutado(p)
	// p.UltimaRafagaReal = rafagaReal
	alpha := globals.ServerConfig.Alpha
	anterior := p.DuracionEstimada
	nueva := alpha*rafagaReal + (1-alpha)*anterior
	p.DuracionEstimada = nueva

	slog.Debug(fmt.Sprintf("Estimación actualizada - PID %d: R(n)=%.2f | Est(n)=%.2f → Est(n+1)=%.2f",
		p.PID, rafagaReal, anterior, nueva))
}

/*func CalcularRafagaReal(p *globals.PCB) float64 {
	if p.EstadoActual == globals.Exec {
		return float64(time.Now().UnixMilli() - p.TiempoEntradaEstado)
	} else {
		return 0
	}
}*/
