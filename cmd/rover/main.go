package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"ProjetoCC-G0/internal/rover"
)

// Definição das Portas Estáticas
const (
	TcpPort = "9998" // Porta para Latência e Telemetria
	UdpPort = "9999" // Porta para Receção de Missões
)

// checkLatency devolve o tempo que demora a chegar á localização
func checkLatency(ip string) (time.Duration, error) {
    
    address := net.JoinHostPort(ip, TcpPort)
    fmt.Println(address)
    var err error
    
    minRTT := 10 * time.Second 
    foundSuccess := false 

    // Tenta a conexão até 10 vezes
    for i := 0; i < 10; i++ {
        start := time.Now()

        conn, connErr := net.DialTimeout("tcp", address, 5000*time.Millisecond)
        
        if connErr == nil {
            conn.Close() 
            currentRTT := time.Since(start)
            
            if currentRTT < minRTT {
                minRTT = currentRTT
            }
            
            foundSuccess = true
            err = nil 
			time.Sleep(10 * time.Millisecond) 
            
        } else {
            err = connErr 
			time.Sleep(500 * time.Millisecond)
        }
    }
    
    if foundSuccess {
        return minRTT, nil 
    }
    
    return 0, err 
}
// findBestServer recebe lista de IPs e devolve o melhor IP
func findBestServer(ips []string) (string, time.Duration) {
	var bestIP string
	var minLatency time.Duration = 1000000 * time.Second
	var actualMinLatency time.Duration = 0

	fmt.Println("A analisar redes de satélites disponíveis...")
	fmt.Println("------------------------------------------------")

	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}

		latency, err := checkLatency(ip)
		if err != nil {
			fmt.Printf("[FALHA] %s: Inacessível (%v)\n", ip, err)
			continue
		}

		if latency == 0 {
            fmt.Printf("[IGNORADO] %s: Latência 0s (Provável erro de rede/firewall)\n", ip)
            continue
        }

		fmt.Printf("[OK] %s: Latência = %v\n", ip, latency)

		if latency < minLatency {
			minLatency = latency
			bestIP = ip
			actualMinLatency = latency
		}
	}
	fmt.Println("------------------------------------------------")

	return bestIP, actualMinLatency
}

func main() {
	roverID := flag.String("id", "", "identificador do rover")
	
	serverList := flag.String("servers", "10.0.7.10,10.0.0.10", "lista de IPs dos satélites")

	speed := flag.Int("speedup", 60, "fator de aceleração da simulação (padrão 60x)")

	flag.Parse()

	if *roverID == "" {
		log.Fatalf("Erro: roverID obrigatorio (usa -id <RoverID>)")
	}

	servers := strings.Split(*serverList, ",")
	if len(servers) == 0 {
		log.Fatalf("Erro: Nenhum servidor especificado.")
	}

	bestIP, minLatency := findBestServer(servers)

	if bestIP == "" {
		log.Fatalf("ERRO CRÍTICO: Nenhum satélite está acessível! A abortar missão.")
	}

	fmt.Printf("Rota Selecionada: %s (Melhor Sinal)\n\n", bestIP)

	// CRIA A INSTÂNCIA DO ROVER!
	theRover := rover.NewRover(*roverID, int32(*speed))

	errCh := make(chan error, 2)

	// Inicia UDP na porta estática 9999
	go func() {
		// Constrói string "IP:9999"
		udpAddr := fmt.Sprintf("%s:%s", bestIP, UdpPort)
		errCh <- rover.RunUDPRover(theRover, udpAddr, minLatency)
	}()

	// Inicia TCP na porta estática 9998
	go func() {
		// Constrói string "IP:9998"
		tcpAddr := fmt.Sprintf("%s:%s", bestIP, TcpPort)
		errCh <- rover.RunTCPRover(theRover, tcpAddr)
	}()

	if err := <-errCh; err != nil {
		log.Fatalf("Rover terminou com erro: %v", err)
	}
}