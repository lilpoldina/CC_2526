package navemae

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

func sseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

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
			return
		case <-ticker.C:
			GlobalMutex.Lock()
			data := DashboardData{
				Rovers:  RoverTelemetry,
				Reports: MissionReports,
			}
			jsonData, _ := json.Marshal(data)
			GlobalMutex.Unlock()

			fmt.Fprintf(w, "data: %s\n\n", jsonData)
			flusher.Flush()
		}
	}
}

func StartHTTPServer() {
	http.HandleFunc("/events", sseHandler)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	log.Println(" [WEB] Dashboard a rodar em http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Erro HTTP:", err)
	}
}
