package main

import (
	"sync"
	"time"
)

// Estruturas de Dados
type Telemetry struct {
	RoverID string    `json:"rover_id"`
	X       float64   `json:"x"`
	Y       float64   `json:"y"`
	State   string    `json:"state"`
	Battery float64   `json:"battery"`
	Time    time.Time `json:"time"`
}

type ReportLog struct {
	RoverIP string    `json:"rover_ip"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

type DashboardData struct {
	Rovers  map[string]Telemetry `json:"telemetry"`
	Reports []ReportLog          `json:"reports"`
}

// Variáveis Globais (O "Banco de Dados" em memória)
var (
	RoverTelemetry = make(map[string]Telemetry)
	MissionReports = make([]ReportLog, 0)
	GlobalMutex    sync.Mutex
)

// Função auxiliar para adicionar reports de forma segura
func AddReport(ip, msg string) {
	GlobalMutex.Lock()
	defer GlobalMutex.Unlock()

	newRep := ReportLog{
		RoverIP: ip,
		Message: msg,
		Time:    time.Now(),
	}
	// Adiciona no início da lista (mais recente primeiro)
	MissionReports = append([]ReportLog{newRep}, MissionReports...)

	// Mantém apenas os últimos 20 reports
	if len(MissionReports) > 20 {
		MissionReports = MissionReports[:20]
	}
}
