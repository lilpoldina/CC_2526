package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// Session representa um cliente/rover conectado
type Session struct {
	Addr  *net.UDPAddr
	Msg   chan []byte
	State string // "NEW", "PPR_RECEIVED", "ESTABLISHED", "CLOSING", "in mission"
}

var (
	sessions = make(map[string]*Session)
	mu       sync.Mutex
)

// GetEstablishedSessions retorna uma lista segura de sessões ativas
func GetEstablishedSessions() []*Session {
	mu.Lock()
	defer mu.Unlock()

	var ready []*Session
	for _, sess := range sessions {
		if sess.State == "ESTABLISHED" {
			ready = append(ready, sess)
		}
	}
	return ready
}

func sessionloop(conn *net.UDPConn, s *Session) {

	for msg := range s.Msg {
		message := string(msg)

		message = strings.TrimSpace(message)

		switch s.State {

		// ============================
		// ESTADO 1 — Novo cliente
		// ============================
		case "NEW":
			if message == "PPR" {
				conn.WriteToUDP([]byte("ACK"), s.Addr)
				s.State = "PPR_RECEIVED"
			}

		// ============================
		// ESTADO 2 — Esperando ACK final
		// ============================
		case "PPR_RECEIVED":
			if message == "ACK" {
				s.State = "ESTABLISHED"
				fmt.Printf("\n[!] Novo Rover Conectado: %s\n> ", s.Addr)
			}

		// ============================
		// ESTADO 3 — Sessão estabelecida
		// ============================
		case "ESTABLISHED":
			switch message {
			case "REP":
				fmt.Printf("\n[Rover %s] Enviou Report (REP)\n> ", s.Addr)
			case "FIN":
				fmt.Printf("\n[Rover %s] Pediu para sair (FIN)\n> ", s.Addr)
				s.State = "CLOSING"
				conn.WriteToUDP([]byte("ACK"), s.Addr)
			default:

			}

		case "CLOSING":
			if message == "ACK" {
				fmt.Printf("\n[Rover %s] Desconectado.\n> ", s.Addr)
				mu.Lock()
				delete(sessions, s.Addr.String())
				mu.Unlock()
				return
			}

		default:
			// Estado inválido
		}
	}
}

func printMenu() {
	fmt.Println("\n====== COMANDOS ======")
	fmt.Println(" 1 - Listar Rovers Disponíveis")
	fmt.Println(" 2 - Enviar Nova Missão")
	fmt.Println(" 3 - Sair")
	fmt.Println("======================")
	fmt.Print("> ")
}

func main() {
	addr := net.UDPAddr{Port: 9999, IP: net.ParseIP("127.0.0.1")}
	conn, err := net.ListenUDP("udp", &addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	buf := make([]byte, 4096)

	fmt.Println("Servidor de Controle de Rovers Iniciado (Porta 9999)")
	printMenu()

	// Goroutine para ler input do terminal
	inputChan := make(chan string)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				inputChan <- line
			}
		}
	}()

	// Goroutine para ler do socket UDP
	type udpMessage struct {
		data []byte
		addr *net.UDPAddr
	}
	udpChan := make(chan udpMessage)
	go func() {
		for {
			n, clientAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				fmt.Println("Erro UDP:", err)
				continue
			}
			// Copia os dados para evitar race conditions no buffer
			data := make([]byte, n)
			copy(data, buf[:n])
			udpChan <- udpMessage{data: data, addr: clientAddr}
		}
	}()

	// Loop principal (Select)
	for {
		select {
		case input, ok := <-inputChan:
			if !ok {
				return
			}
			handleInput(input, conn)
			// Reimprime o menu após processar o comando
			time.Sleep(200 * time.Millisecond) // Pequeno delay para o output não encavalar
			printMenu()

		case msg := <-udpChan:
			key := msg.addr.String()

			mu.Lock()
			sess, exists := sessions[key]
			if !exists {
				sess = &Session{
					Addr:  msg.addr,
					Msg:   make(chan []byte, 100), // Buffer um pouco maior
					State: "NEW",
				}
				sessions[key] = sess
				go sessionloop(conn, sess)
			}
			mu.Unlock()

			// Envia mensagem para o canal da sessão específica
			sess.Msg <- msg.data
		}
	}
}

// handleInput processa a lógica do menu
func handleInput(input string, conn *net.UDPConn) {
	switch input {
	case "1":
		rovers := GetEstablishedSessions()
		fmt.Printf("\n--- Rovers Prontos (%d) ---\n", len(rovers))
		if len(rovers) == 0 {
			fmt.Println("Nenhum rover conectado e estabelecido.")
		}
		for i, r := range rovers {
			fmt.Printf(" #%d | IP: %s | Status: %s\n", i+1, r.Addr, r.State)
		}
		fmt.Println("--------------------------")

	// Permite escolher um rover pelo índice para enviar uma missão
	case "2":
		rovers := GetEstablishedSessions()
		if len(rovers) == 0 {
			fmt.Println("\n[Erro] Não há rovers conectados.")
			break
		}
		fmt.Println("\n--- Selecione o rover para enviar a missão ---")
		for i, r := range rovers {
			fmt.Printf(" #%d | IP: %s | Status: %s\n", i+1, r.Addr, r.State)
		}
		fmt.Print("Digite o número do rover desejado: ")
		reader := bufio.NewReader(os.Stdin)
		choiceStr, err := reader.ReadString('\n')

		choiceStr = strings.TrimSpace(choiceStr)
		var idx int
		_, err = fmt.Sscanf(choiceStr, "%d", &idx)

		selected := rovers[idx-1]

		mission := createMission()
		data, err := mission.Pack()
		if err != nil {
			fmt.Println("[Erro] Falha ao empacotar missão:", err)
			break
		}

		// 3. Envia os bytes empacotados
		_, err = conn.WriteToUDP(data, selected.Addr)

		if err != nil {
			fmt.Println("[Erro] Falha ao enviar missão:", err)
		} else {
			fmt.Printf("Missão enviada para o rover %s com sucesso.\n", selected.Addr)
			selected.State = "in mission"
		}

	case "3", "quit", "exit":
		fmt.Println("Encerrando servidor...")
		os.Exit(0)

	default:
		fmt.Println("Comando desconhecido. Digite 1, 2 ou 3.")
	}
}

func createMission() PacketMissao {
	return PacketMissao{
		TipoPacket:          1,
		IDMissao:            100,
		RoverID:             1,
		TipoArea:            0,
		AreaMissao:          &AreaRectangular{P1X: 0, P1Y: 0, P2X: 50, P2Y: 50},
		TipoTarefa:          1,
		Duracao:             600,
		TipoAtualizacao:     1,
		NumeroAtualizacao:   10,
		InformacaoAdicional: "Explorar cratera",
	}
}
