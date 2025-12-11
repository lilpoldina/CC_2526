package navemae

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"ProjetoCC-G0/pkg/shared"
)

func sseHandler(w http.ResponseWriter, r *http.Request) {
	// Configuração dos headers para Server-Sent Events (SSE)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Verifica se o cliente suporta flushing (streaming)
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", 500)
		return
	}

	// Atualiza o browser a cada 1 segundo
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			// Cliente desconectou
			return
		case <-ticker.C:
			// --- SECÇÃO CRÍTICA: LER DADOS GLOBAIS ---
			GlobalMutex.Lock()
			
			// 1. Copiar Reports (Slice)
			// Fazemos uma cópia para poder libertar o mutex rapidamente
			reportsCopy := make([]ReportLog, len(MissionReports))
			copy(reportsCopy, MissionReports)

			// 2. Copiar Telemetria (Map)
			// É OBRIGATÓRIO copiar o mapa. Se o JSON tentar ler o mapa enquanto
			// o UDP escreve nele, o programa vai crashar (concurrent map read/write).
			telemetryCopy := make(map[string]shared.TelemetryDashboard)
			for k, v := range RoverTelemetry {
				telemetryCopy[k] = v
			}

			GlobalMutex.Unlock()
			// --- FIM DA SECÇÃO CRÍTICA ---

			// Prepara a estrutura para envio
			data := DashboardData{
				Rovers:  telemetryCopy,
				Reports: reportsCopy,
			}

			// Converte para JSON
			jsonData, err := json.Marshal(data)
			if err != nil {
				fmt.Println("Erro no Marshal JSON:", err)
				continue
			}

			// Escreve no stream no formato SSE ("data: <json>\n\n")
			fmt.Fprintf(w, "data: %s\n\n", jsonData)
			flusher.Flush() // Envia imediatamente para o cliente
		}
	}
}

func StartHTTPServer() {
	// Rota para os eventos (SSE)
	http.HandleFunc("/events", sseHandler)
	
	// Rota para servir o HTML/JS estático (pasta ./static)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	log.Println(" [WEB] Dashboard a rodar em http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Erro HTTP:", err)
	}
}