package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"

	// O TEU PACOTE SHARED
	"ProjetoCC-G0/pkg/shared"
)

// --- ESTRUTURAS ADAPTADAS AO TEU GLOBALS.GO ---

// Esta struct tem de bater certo com o ReportLog do globals.go
type ReportLog struct {
	RoverIP string    `json:"rover_ip"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

// Esta struct tem de bater certo com o DashboardData do globals.go
type DashboardData struct {
	// ATENÇÃO: json:"telemetry" para bater certo com o servidor
	Rovers map[string]shared.TelemetryDashboard `json:"telemetry"`

	// ATENÇÃO: json:"reports" (minúsculo)
	Reports []ReportLog `json:"reports"`
}

// -------------------------------------------------

func main() {
	serverIP := flag.String("server", "localhost", "IP da Nave-Mãe")
	flag.Parse()

	url := fmt.Sprintf("http://%s:8080/events", *serverIP)

	fmt.Println("--------------------------------------------------")
	fmt.Printf(" [CLI] A conectar à Nave-Mãe em: %s\n", url)
	fmt.Println("--------------------------------------------------")

	client := &http.Client{Timeout: 0}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("Erro ao criar pedido:", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Erro: %v\nVerifica se o IP %s está correto.", err, *serverIP)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatalf("Erro Servidor: HTTP %d", resp.StatusCode)
	}

	fmt.Println(" [CONECTADO] A receber fluxo de dados...")
	time.Sleep(1 * time.Second)

	scanner := bufio.NewScanner(resp.Body)
	// Buffer grande para prevenir erros em JSONs gigantes
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// O servidor envia "data: {JSON}"
		if strings.HasPrefix(line, "data: ") {
			jsonData := strings.TrimPrefix(line, "data: ")

			var data DashboardData

			// Tenta descodificar o JSON recebido
			err := json.Unmarshal([]byte(jsonData), &data)
			if err != nil {
				// Se der erro de parse, descomenta a linha abaixo para debug
				// fmt.Printf("DEBUG JSON ERROR: %v\n", err)
				continue
			}

			renderDashboard(data)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Println("Conexão perdida:", err)
	}
}

func renderDashboard(data DashboardData) {
	clearScreen()

	now := time.Now().Format("15:04:05")

	fmt.Println("==============================================================")
	fmt.Printf("   NAVE-MÃE: MISSION CONTROL CLI  |  Link: OK  |  %s\n", now)
	fmt.Println("==============================================================")
	fmt.Println("")

	// --- TABELA DE ROVERS ---
	fmt.Println(" [ FROTA DE ROVERS ]")
	fmt.Printf(" %-15s | %-12s | %-10s | %-15s\n", "ID", "STATUS", "BATERIA", "POSIÇÃO (X,Y)")
	fmt.Println(strings.Repeat("-", 62))

	if len(data.Rovers) == 0 {
		fmt.Println("  >> Nenhum sinal de telemetria recebido...")
	} else {
		// Ordenar chaves
		keys := make([]string, 0, len(data.Rovers))
		for k := range data.Rovers {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, id := range keys {
			rover := data.Rovers[id]

			batBar := drawBattery(rover.Battery)
			pos := fmt.Sprintf("(%.1f, %.1f)", rover.X, rover.Y)

			fmt.Printf(" %-15s | %-12s | %s | %-15s\n",
				truncate(rover.RoverID, 15),
				strings.ToUpper(rover.State),
				batBar,
				pos)
		}
	}
	fmt.Println("")

	// --- LOG DE MISSÃO ---
	fmt.Println(" [ RELATÓRIOS RECENTES ]")
	fmt.Println(strings.Repeat("-", 62))

	maxReports := 5
	totalReports := len(data.Reports)

	if totalReports == 0 {
		fmt.Println("  >> Sem relatórios de missão.")
	} else {
		// Mostrar apenas os mais recentes (o teu AddReport mete os novos no início)
		limit := maxReports
		if totalReports < limit {
			limit = totalReports
		}

		for i := 0; i < limit; i++ {
			r := data.Reports[i]
			// Formata a hora do servidor
			tStr := r.Time.Format("15:04:05")
			fmt.Printf(" > [%s] %s: %s\n", tStr, r.RoverIP, r.Message)
		}
	}

	fmt.Println("")
	fmt.Println("==============================================================")
	fmt.Println(" Pressione Ctrl+C para encerrar.")
}

func drawBattery(level float64) string {
	bars := int(level / 10)
	if bars > 10 {
		bars = 10
	}
	if bars < 0 {
		bars = 0
	}

	full := strings.Repeat("=", bars)
	empty := strings.Repeat(" ", 10-bars)

	return fmt.Sprintf("[%s%s] %3.0f%%", full, empty, level)
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}
