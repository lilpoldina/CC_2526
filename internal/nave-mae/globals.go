package navemae

import (
	"sync"
	"time"

	"ProjetoCC-G0/pkg/shared"
)

type ReportLog struct {
	RoverIP string    `json:"rover_ip"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

type DashboardData struct {
	Rovers  map[string]shared.TelemetryDashboard `json:"telemetry"`
	Reports []ReportLog          `json:"reports"`
}

// Variáveis Globais (O "Banco de Dados" em memória)
var (
	RoverLestseen = make(map[string]time.Time)
	RoverTelemetry = make(map[string]shared.TelemetryDashboard)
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
