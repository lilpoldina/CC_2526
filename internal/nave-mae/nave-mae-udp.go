package navemae

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"

	"ProjetoCC-G0/pkg/shared"
)

// Session representa um cliente/rover conectado
// (Definida aqui, mas visível no udp-garantias.go porque é package main)
type Session struct {
	Addr    *net.UDPAddr
	Msg     chan []byte
	State   string
	LastMsg []byte
}

var (
	UDPSessions = make(map[string]*Session)
	UDPMutex    sync.Mutex
)

// StartUDPServer corre em background processando pacotes da rede
func StartUDPServer(conn *net.UDPConn) {
	buf := make([]byte, 4096)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Erro UDP:", err)
			continue
		}

		data := make([]byte, n)
		copy(data, buf[:n])

		key := addr.String()

		UDPMutex.Lock()
		sess, exists := UDPSessions[key]
		if !exists {
			sess = &Session{
				Addr:  addr,
				Msg:   make(chan []byte, 100),
				State: "NEW",
			}
			UDPSessions[key] = sess
			go sessionloop(conn, sess)
		}
		UDPMutex.Unlock()

		sess.Msg <- data
	}
}

func sessionloop(conn *net.UDPConn, s *Session) {
	for msg := range s.Msg {
		message := string(msg)
		message = strings.TrimSpace(message)

		switch s.State {
		case "NEW":
			if message == "PPR" {
				conn.WriteToUDP([]byte("ACK"), s.Addr)
				
				UDPMutex.Lock()
				s.State = "PPR_RECEIVED"
				UDPMutex.Unlock()
				
				// Chama a função que está no arquivo udp-garantias.go
				go timeout(s, conn, "PPR_RECEIVED")
			}
		case "PPR_RECEIVED":
			if message == "ACK" {
				UDPMutex.Lock()
				s.State = "ESTABLISHED"
				UDPMutex.Unlock()
				fmt.Printf("\n[!] Novo Rover Conectado: %s\n> ", s.Addr)
			}
		case "M_SENT":
			if message == "ACK" {
				fmt.Printf("\n[!] Rover %s confirmou recebimento da missão.\n> ", s.Addr)
				
				UDPMutex.Lock()
				s.State = "ESTABLISHED"
				s.LastMsg = nil
				UDPMutex.Unlock()
				
			} else if message == "REP" {
				AddReport(s.Addr.String(), "Missão Cumprida (REP)")
				conn.WriteToUDP([]byte("ACK"), s.Addr)
			}
		case "ESTABLISHED", "buffer_full":
			switch message {
			case "REP":
				fmt.Printf("\n[Rover %s] Report recebido.\n> ", s.Addr)
				AddReport(s.Addr.String(), "Missão Cumprida (REP)")
				conn.WriteToUDP([]byte("ACK"), s.Addr)
			case "FIN":
				fmt.Printf("\n[Rover %s] Desconectou-se.\n> ", s.Addr)
				
				UDPMutex.Lock()
				s.State = "CLOSING"
				UDPMutex.Unlock()
				
				conn.WriteToUDP([]byte("ACK"), s.Addr)
				// Chama a função que está no udp-garantias.go
				go timeout(s, conn, "CLOSING")
			case "FULL":
				s.State = "buffer_full"
				conn.WriteToUDP([]byte("ACK"), s.Addr)
			case "Empty":
				s.State = "ESTABLISHED"
				conn.WriteToUDP([]byte("ACK"), s.Addr)
			}
		case "CLOSING":
			if message == "ACK" {
				UDPMutex.Lock()
				delete(UDPSessions, s.Addr.String())
				UDPMutex.Unlock()
				return
			}
		}
	}
}

// --- Funções Auxiliares para o Menu ---

func readIntInput(scanner *bufio.Scanner, prompt string) (int, error) {
	fmt.Print(prompt)
	if scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "c" {
			return 0, fmt.Errorf("operação cancelada")
		}
		val, err := strconv.Atoi(input)
		if err != nil {
			return 0, fmt.Errorf("entrada inválida, por favor insira um número")
		}
		return val, nil
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("erro ao ler entrada: %w", err)
	}
	// Se o scanner terminar sem input (ctrl+d), consideramos cancelado
	return 0, fmt.Errorf("operação cancelada")
}

func HandleUDPMenu(conn *net.UDPConn) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== NAVE MÃE COMMAND ===")
		fmt.Println("1. Listar Rovers (UDP)")
		fmt.Println("2. Enviar Missão Binária")
		fmt.Println("3. Sair")
		fmt.Print("> ")

		if scanner.Scan() {
			cmd := strings.TrimSpace(scanner.Text())

			if cmd == "1" {
				UDPMutex.Lock()
				fmt.Printf("Rovers conectados: %d\n", len(UDPSessions))
				for k, s := range UDPSessions {
					fmt.Printf("- %s [%s]\n", k, s.State)
				}
				UDPMutex.Unlock()
			} else if cmd == "2" {
				UDPMutex.Lock()
				var availableRovers []*Session
				fmt.Println("Rovers prontos para missão (ESTABLISHED):")
				i := 1
				for _, s := range UDPSessions {
					if s.State == "ESTABLISHED" {
						fmt.Printf("  %d. %s\n", i, s.Addr.String())
						availableRovers = append(availableRovers, s)
						i++
					}
				}
				UDPMutex.Unlock()

				if len(availableRovers) == 0 {
					fmt.Println("Nenhum rover disponível.")
					continue
				}

				fmt.Print("Escolha o número do rover para enviar a missão (ou 'c' para cancelar): ")
				if scanner.Scan() {
					choiceStr := strings.TrimSpace(scanner.Text())
					if choiceStr == "c" || choiceStr == "" {
						continue
					}
					choice, err := strconv.Atoi(choiceStr)
					if err != nil || choice < 1 || choice > len(availableRovers) {
						fmt.Println("Escolha inválida.")
						continue
					}
					target := availableRovers[choice-1]

					// --- NOVO MENU DE MISSÃO ---
					fmt.Println("\nEscolha o tipo de missão:")
					fmt.Println("  1. Coleta de Amostras")
					fmt.Println("  2. Captura de Imagens")
					fmt.Println("  3. Análise Ambiental")
					fmt.Print("Tipo de missão (ou 'c' para cancelar): ")

					if scanner.Scan() {
						missionChoiceStr := strings.TrimSpace(scanner.Text())
						if missionChoiceStr == "c" || missionChoiceStr == "" {
							continue
						}
						missionType, err := strconv.Atoi(missionChoiceStr)
						if err != nil || missionType < 1 || missionType > 3 {
							fmt.Println("Tipo de missão inválido.")
							continue
						}

						missionDescriptions := map[int]string{
							1: "Coleta de amostras de solo",
							2: "Captura de imagens panorâmicas",
							3: "Análise de composição atmosférica",
						}

						// --- Coleta de Dados da Missão ---
						fmt.Println("\n--- Detalhes da Missão ---")
						fmt.Println("Escolha o tipo de área:")
						fmt.Println("  1. Retangular")
						fmt.Println("  2. Circular")

						areaType, err := readIntInput(scanner, "Tipo de área (ou 'c' para cancelar): ")
						if err != nil {
							fmt.Println(err)
							continue
						}

						var areaMissao shared.Area
						if areaType == 1 { // Retangular
							p1x, err1 := readIntInput(scanner, "  - Ponto 1 - X: ")
							p1y, err2 := readIntInput(scanner, "  - Ponto 1 - Y: ")
							p2x, err3 := readIntInput(scanner, "  - Ponto 2 - X: ")
							p2y, err4 := readIntInput(scanner, "  - Ponto 2 - Y: ")
							if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
								fmt.Println("Entrada inválida para coordenadas.")
								continue
							}
							areaMissao = &shared.AreaRectangular{P1X: int32(p1x), P1Y: int32(p1y), P2X: int32(p2x), P2Y: int32(p2y)}
						} else if areaType == 2 { // Circular
							cx, err1 := readIntInput(scanner, "  - Centro - X: ")
							cy, err2 := readIntInput(scanner, "  - Centro - Y: ")
							raio, err3 := readIntInput(scanner, "  - Raio: ")
							if err1 != nil || err2 != nil || err3 != nil {
								fmt.Println("Entrada inválida para coordenadas.")
								continue
							}
							areaMissao = &shared.AreaCircular{CenterX: int32(cx), CenterY: int32(cy), Raio: int32(raio)}
						} else {
							fmt.Println("Tipo de área inválido.")
							continue
						}

						duracao, err := readIntInput(scanner, "Duração da missão (em segundos, 0 para indefinido): ")
						if err != nil {
							fmt.Println(err)
							continue
						}

						// Cria o pacote da missão com os dados inseridos
						missao := shared.NewPacketMissao(
							1, 101, 7, 0, // IDs e TTL padrão
							areaMissao,
							int32(missionType),
							duracao,
							1, // Tipo de atualização padrão
							5, // Timeout padrão
							missionDescriptions[missionType],
						)

						sendMissionPacket(conn, target, missao)
					}
				}
			} else if cmd == "3" {
				// TODO: Enviar comando FIN para todos os rovers antes de sair
				os.Exit(0)
			}
		}
	}
}

func sendMissionPacket(conn *net.UDPConn, target *Session, missao *shared.PacketMissao) {
	fmt.Printf("Enviando missão '%s' para %s...\n", missao.Info, target.Addr)
	
	data, err := missao.Pack()
	if err != nil {
		fmt.Println("Erro ao empacotar:", err)
		return
	}

	conn.WriteToUDP(data, target.Addr)

	UDPMutex.Lock()
	target.LastMsg = data
	target.State = "M_SENT"
	UDPMutex.Unlock()

	// Chama a função que está no udp-garantias.go
	go timeout(target, conn, "M_SENT")

	fmt.Println(" Pacote binário enviado! (Aguardando ACK...)")
}