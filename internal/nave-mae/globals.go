package navemae

import (
	"fmt"
	"sync"
	"time"

	"ProjetoCC-G0/pkg/shared"
)

var (
	MissionReports_shared []shared.Report // Renamed to avoid conflict with local MissionReports
	ReportsMutex   sync.Mutex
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
func AddReport(roverIP string, r shared.Report) {
	GlobalMutex.Lock()
	defer GlobalMutex.Unlock()


// 1. Formata a mensagem
	msgFormatada := fmt.Sprintf("[Missão %d] %.0f%%: %s", 
		r.IDMissao, 
		r.Progresso*100, 
		r.Mensagem,
	)

	for _, log := range MissionReports {
		// Se encontrarmos um log de outro rover, continuamos a procurar
		if log.RoverIP != roverIP {
			continue
		}

		// Encontrámos o registo mais recente deste rover.
		// Se a mensagem for igual, é duplicado. Ignoramos.
		if log.Message == msgFormatada {
			return 
		}

		// Se encontrámos o rover mas a mensagem é diferente, 
		// paramos de procurar (porque os anteriores já são antigos).
		break
	}

	// 3. Cria o novo log
	newLog := ReportLog{
		RoverIP: roverIP,
		Message: msgFormatada,
		Time:    time.Now(),
	}

	// 4. PREPEND: Adiciona ao INÍCIO da slice
	// Cria uma nova slice com o novo elemento e junta os antigos depois
	MissionReports = append([]ReportLog{newLog}, MissionReports...)

	// 5. Limpeza: Mantém apenas os 50 primeiros (os mais recentes)
	// Se tiver mais de 50, cortamos o excesso no final
	if len(MissionReports) > 50 {
		MissionReports = MissionReports[:50]
	}
}

