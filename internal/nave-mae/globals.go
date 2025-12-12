package navemae

import (
	"fmt"
	"sync"
	"time"
	"bytes"
	"encoding/binary"
	"strings"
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

func DecodeMissionData(msg string, data []byte) string {
	if len(data) == 0 {
		return ""
	}

	buf := bytes.NewReader(data)
	
	// Lógica de parsing baseada no texto da mensagem (Heurística)
	if strings.Contains(msg, "Amostra") {
		// Formato: [Len(int32)][String][Peso(float32)]
		var strLen int32
		if err := binary.Read(buf, binary.LittleEndian, &strLen); err != nil { return "[Erro Decode]" }
		
		nameBytes := make([]byte, strLen)
		buf.Read(nameBytes)
		
		var peso float32
		binary.Read(buf, binary.LittleEndian, &peso)
		
		return fmt.Sprintf("Minério: %s (%.2fkg)", string(nameBytes), peso)

	} else if strings.Contains(msg, "Imagem") {
		// Formato: [ID(int32)][Tamanho(int32)]...
		var id, size int32
		binary.Read(buf, binary.LittleEndian, &id)
		binary.Read(buf, binary.LittleEndian, &size)
		return fmt.Sprintf("Foto #%d (%d KB)", id, size)

	} else if strings.Contains(msg, "Ambiental") {
		// Formato: [Temp(float32)][Rad(float32)]
		var temp, rad float32
		binary.Read(buf, binary.LittleEndian, &temp)
		binary.Read(buf, binary.LittleEndian, &rad)
		return fmt.Sprintf("Temp: %.1fºC | Rad: %.1f", temp, rad)
	}

	return "[Dados Binários Recebidos]"
}

// Função auxiliar para adicionar reports de forma segura
func AddReport(roverIP string, r shared.Report) {
	GlobalMutex.Lock()
	defer GlobalMutex.Unlock()

	details := DecodeMissionData(r.Mensagem, r.Data)

	finalMsg := r.Mensagem
	if details != "" {
		finalMsg = fmt.Sprintf("%s -> %s", r.Mensagem, details)
	}
	
	msgFormatada := fmt.Sprintf("[Missão %d] %.0f%%: %s", 
		r.IDMissao, 
		r.Progresso*100, 
		finalMsg,
	)

	// Verificação de duplicados (Log simples)
	for _, log := range MissionReports {
		if log.RoverIP == roverIP {
			// Se a mensagem for exatamente igual, ignoramos
			if log.Message == msgFormatada {
				return 
			}
			break
		}
	}

	newLog := ReportLog{
		RoverIP: roverIP,
		Message: msgFormatada,
		Time:    time.Now(),
	}

	MissionReports = append([]ReportLog{newLog}, MissionReports...)

	if len(MissionReports) > 50 {
		MissionReports = MissionReports[:50]
	}
}

