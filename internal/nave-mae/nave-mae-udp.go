package navemae

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"ProjetoCC-G0/pkg/shared"
)

// Session representa um cliente/rover conectado
// (Definida aqui, mas visível no udp-garantias.go porque é package main)
type Session struct {
	Addr    *net.UDPAddr
	Msg     chan []byte
	State   string
	LastMsg []byte

	TransmissionChunks [][]byte // Todos os pedaços da missão
	ChunkIdx           int      // Qual pedaço estamos a enviar agora

	Mutex   sync.Mutex
}

var (
	UDPSessions = make(map[string]*Session)
	UDPMutex    sync.Mutex
)

func makeTextPacket(msg string) ([]byte, error) {
	pkt := shared.NewPacketDadosTexto(msg, nil)
	data, err := pkt.Pack()
	if err != nil { return nil, err }
	
	cks := shared.InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8)), nil
}

// --- Helper para adicionar Checksum ---
func withChecksum(data []byte) []byte {
	cks := shared.InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8))
}

// --- Helpers para gestão segura de estado ---
func (s *Session) safeSetState(newState string) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	s.State = newState
}

func (s *Session) safeGetState() string {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	return s.State
}

func (s *Session) safeSetLastMsg(msg []byte) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	s.LastMsg = msg
}

func (s *Session) initSegmentation(chunks [][]byte) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	
	s.TransmissionChunks = chunks
	s.ChunkIdx = 0
	if len(chunks) > 0 {
		s.LastMsg = chunks[0]
	}
}

// StartUDPServer corre em background processando pacotes da rede
func StartUDPServer(conn *net.UDPConn) {
	buf := make([]byte, 40960)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Erro UDP:", err)
			continue
		}

		data := make([]byte, n)
		copy(data, buf[:n])
		
		if !shared.CheckPacketIntegrity(data) {
			continue
		}

		cleanData := data[:n-2]
		key := addr.String()

		UDPMutex.Lock()
		sess, exists := UDPSessions[key]
		if !exists {

			hostIP := addr.IP.String()
			
			GlobalMutex.Lock()
			RoverLestseen[hostIP] = time.Now()
			GlobalMutex.Unlock()

			sess = &Session{
				Addr:  addr,
				Msg:   make(chan []byte, 100),
				State: "NEW",
			}
			UDPSessions[key] = sess
			go sessionloop(conn, sess)
		}
		UDPMutex.Unlock()

		sess.Msg <- cleanData
	}
}

func sessionloop(conn *net.UDPConn, s *Session) {
	hostIP := s.Addr.IP.String()

	for {
		select {
		// CASO 1: Processar mensagem UDP normal
		case msg, ok := <-s.Msg:
			if !ok { return }
			
			processUDPMessage(conn, s, msg)

		// CASO 2: Verificar se o TCP ainda está vivo (A CADA 1 SEGUNDO)
		case <-time.After(1 * time.Second):
			GlobalMutex.Lock()
			lastTCP, found := RoverLestseen[hostIP]
			GlobalMutex.Unlock()

			// Lógica: Se nunca vimos o TCP ou se já passou 10min desde o último TCP
			if !found || time.Since(lastTCP) > 600*time.Second {
				fmt.Printf("\n[MORTE SÚBITA] O Rover %s perdeu a telemetria TCP (>10min). A fechar UDP.\n> ", s.Addr)
				
				// Remove sessão UDP
				UDPMutex.Lock()
				delete(UDPSessions, s.Addr.String())
				UDPMutex.Unlock()
				return // Mata a goroutine UDP
			}
		}
	}
}

func processUDPMessage(conn *net.UDPConn, s *Session, msg []byte){
	var pkt shared.PacketDadosTexto
	if err := pkt.Unpack(msg); err != nil {
		fmt.Printf("[Erro] Formato inválido recebido de %s. Ignorando.\n", s.Addr)
		return
	}

	// Atualiza heartbeat
	RoverLestseen[s.Addr.String()] = time.Now()

	// 2. ANALISAR MENSAGEM (pkt.Mensagem contém a string limpa: "ACK", "PPR", etc)
	msgType := pkt.Mensagem
	
	switch s.safeGetState() {
		case "NEW":
			if msgType == "PPR" {
				s.safeSetState("ESTABLISHED")
			
			// Envia ACK e inicia timer de retransmissão
			resp, _ := makeTextPacket("ACK")
			conn.WriteToUDP(resp, s.Addr)
			
			// Guarda a msg para retransmissão se necessário
			
			go func() {
				// Envia 10 vezes (10 segundos)
				for i := 0; i < 10; i++ {
					// Verifica se a sessão ainda existe ou se já estamos a fechar
					if s.safeGetState() == "CLOSING" {
						return
					}
					
					conn.WriteToUDP(resp, s.Addr)
					time.Sleep(1 * time.Second)
				}
			}()
			}
		case "M_SENT":
			if msgType == "ACK" {
				s.Mutex.Lock() 
				s.ChunkIdx++ // Avança para o próximo pedaço
			
				if s.ChunkIdx < len(s.TransmissionChunks) {
					// AINDA HÁ DADOS: Envia o próximo pedaço
					nextChunk := s.TransmissionChunks[s.ChunkIdx]

					// Atualiza LastMsg para o timeout saber o que retransmitir
					s.LastMsg = nextChunk

					fmt.Printf("[Progresso] Enviando segmento %d/%d para %s...\n", s.ChunkIdx+1, len(s.TransmissionChunks), s.Addr)
					conn.WriteToUDP(nextChunk, s.Addr)
					s.Mutex.Unlock()

					// Inicia o timer para este novo pedaço
					go timeout(s, conn, "M_SENDING")

				} else {
					// ACABOU: Todos os segmentos foram confirmados
					fmt.Printf("\n[Sucesso] Rover %s recebeu a missão completa.\n> ", s.Addr)

					// Limpa memória da missão
					s.LastMsg = nil
					s.TransmissionChunks = nil
					s.safeSetState("ESTABLISHED")
					s.Mutex.Unlock()
			}
				
			} else if msgType == "REP" {
				var r shared.Report
				if err := r.Unpack(pkt.Dados); err == nil {
					msg := fmt.Sprintf("Progresso: %.0f%% | %s", r.Progresso*100, r.Mensagem)
					AddReport(s.Addr.String(), msg)
				} else {
					AddReport(s.Addr.String(), "Report (Erro de Leitura)")
				}

				ackData, _ := makeTextPacket("ACK")
				conn.WriteToUDP(ackData, s.Addr)
			
				s.safeSetState("ESTABLISHED")
			}
		case "ESTABLISHED", "buffer_full":
			switch msgType {
			case "REP":
				var r shared.Report
				if err := r.Unpack(pkt.Dados); err == nil {
					msg := fmt.Sprintf("Progresso: %.0f%% | %s", r.Progresso*100, r.Mensagem)
					AddReport(s.Addr.String(), msg)
				} else {
					AddReport(s.Addr.String(), "Report (Erro de Leitura)")
				}
				
				ackData, _ := makeTextPacket("ACK")
				conn.WriteToUDP(ackData, s.Addr)

			case "FIN":
				fmt.Printf("\n[Rover %s] Desconectou-se.\n> ", s.Addr)
				
				s.safeSetState("CLOSING")
				
				resp, _ := makeTextPacket("ACK")
				conn.WriteToUDP(resp, s.Addr)
			
				s.safeSetLastMsg(resp)				// Chama a função que está no udp-garantias.go
				go timeout(s, conn, "CLOSING")
			case "FULL":
				if s.safeGetState() != "buffer_full" {
					fmt.Printf("\n[Aviso] Buffer do Rover %s cheio.\n> ", s.Addr)
					s.safeSetState("buffer_full")
				}
				ackData, _ := makeTextPacket("ACK")
				conn.WriteToUDP(ackData, s.Addr)
			
			case "Empty":
				if s.safeGetState() == "buffer_full" {
				fmt.Printf("\n[Info] Buffer do Rover %s libertado.\n> ", s.Addr)
				s.safeSetState("ESTABLISHED")
			}
			ackData, _ := makeTextPacket("ACK")
			conn.WriteToUDP(ackData, s.Addr)
		}
		case "CLOSING":
			if msgType == "ACK" {
				UDPMutex.Lock()
				delete(UDPSessions, s.Addr.String())
				UDPMutex.Unlock()
				return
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

func readFloatInput(scanner *bufio.Scanner, prompt string) (float64, error) {
	fmt.Print(prompt)
	if scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "c" {
			return 0, fmt.Errorf("operação cancelada")
		}
		val, err := strconv.ParseFloat(input, 64)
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
					fmt.Printf("- %s [%s]\n", k, s.safeGetState())
				}
				UDPMutex.Unlock()
			} else if cmd == "2" {
				UDPMutex.Lock()
				var availableRovers []*Session
				fmt.Println("Rovers prontos para missão (ESTABLISHED):")
				i := 1
				for _, s := range UDPSessions {
					if s.safeGetState() == "ESTABLISHED" {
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
							p1x, err1 := readFloatInput(scanner, "  - Ponto 1 - X: ")
							p1y, err2 := readFloatInput(scanner, "  - Ponto 1 - Y: ")
							p2x, err3 := readFloatInput(scanner, "  - Ponto 2 - X: ")
							p2y, err4 := readFloatInput(scanner, "  - Ponto 2 - Y: ")
							if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
								fmt.Println("Entrada inválida para coordenadas.")
								continue
							}
							areaMissao = &shared.AreaRectangular{P1X: float32(p1x), P1Y: float32(p1y), P2X: float32(p2x), P2Y: float32(p2y)}
						} else if areaType == 2 { // Circular
							cx, err1 := readFloatInput(scanner, "  - Centro - X: ")
							cy, err2 := readFloatInput(scanner, "  - Centro - Y: ")
							raio, err3 := readFloatInput(scanner, "  - Raio: ")
							if err1 != nil || err2 != nil || err3 != nil {
								fmt.Println("Entrada inválida para coordenadas.")
								continue
							}
							areaMissao = &shared.AreaCircular{CenterX: float32(cx), CenterY: float32(cy), Radius: float32(raio)}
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
							1, 101, 7,
							int32(areaType), // IDs e TTL padrão
							areaMissao,
							int32(missionType),
							int32(duracao),
							1, // Tipo de atualização padrão
							5, // Timeout padrão
							missionDescriptions[missionType],
						)

						sendMissionPacket(conn, target, missao)
					}
				}
			} else if cmd == "3" {
				fmt.Println("A encerrar... Enviando END para todos os rovers.")
				UDPMutex.Lock()
				endPkt, _ := makeTextPacket("END")
				for _, s := range UDPSessions {
					conn.WriteToUDP(endPkt, s.Addr)
				}
				UDPMutex.Unlock()
				time.Sleep(500 * time.Millisecond) // Pausa para garantir o envio
				os.Exit(0)
			}
		}
	}
}

func sendMissionPacket(conn *net.UDPConn, target *Session, missao *shared.PacketMissao) {
	fmt.Printf("Enviando missão '%d' para %s...\n", missao.IDMissao, target.Addr)
	
	missionData, err := missao.Pack()
	if err != nil {
		fmt.Println("Erro Pack Missão:", err)
		return
	}

	// 2. EMBRULHAR NO CONTAINER (A tal Matrioska)
	// Colocamos os bytes da missão DENTRO da estrutura unificada
	// A "missionInfo" vai no campo Mensagem do cabeçalho
	data := shared.NewPacketDadosTexto("MIN", missionData)
	dataBytes, err := data.Pack()
	if err != nil {
		fmt.Println("Erro Pack Container:", err)
		return
	}

	// 3. SEGMENTAR O CONTAINER (não a missão crua)
	rawChunks, err := shared.SegmentData(dataBytes, 1500)
	if err != nil {
		fmt.Printf("Erro Segmentação: %v\n", err)
		return
	}

	//add checksum
	var finalChunks [][]byte
	for _, chunk := range rawChunks {
		// withChecksum é a função local da nave-mae que adiciona os 2 bytes finais
		packet := withChecksum(chunk)
		finalChunks = append(finalChunks, packet)
	}

	target.initSegmentation(finalChunks)

	target.safeSetState("M_SENT")

	target.safeSetLastMsg(finalChunks[0])
	fmt.Printf("Enviando segmento 1 de %d...\n", len(finalChunks))
	conn.WriteToUDP(finalChunks[0], target.Addr)

	go timeout(target, conn, "M_SENT")

	fmt.Println(" Pacote binário enviado! (Aguardando ACK...)")
}