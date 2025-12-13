package navemae

import (
	"bytes"
	"bufio"
	"fmt"
	"net"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"encoding/binary"
	"ProjetoCC-G0/pkg/shared"
)

type Session struct {
	Addr    *net.UDPAddr
	Msg     chan []byte
	State   string
	LastMsg []byte

	RTOBase time.Duration

	TransmissionChunks [][]byte // Todos os pedaços da missão
	ChunkIdx           int      // Qual pedaço estamos a enviar agora
	SegmentosWaitingAck map[uint16][]byte


	ReassemblyBuf []byte
	LastSeqRecv   uint16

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

		const defaultRTO = 1 * time.Second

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
				RTOBase: defaultRTO, 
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

func processUDPMessage(conn *net.UDPConn, s *Session, msg []byte) {
    var pkt shared.PacketDadosTexto
    var packetReady bool = false

    seqNum, totalSegs, payload, err := shared.ParseSegmentHeader(msg)

  
    isValidSegment := (err == nil) && (totalSegs > 0) && (seqNum > 0) && (seqNum <= totalSegs)

    if isValidSegment {

        s.Mutex.Lock()
        if seqNum == 1 {
            s.ReassemblyBuf = make([]byte, 0)
        }
        
        if len(s.ReassemblyBuf) > 0 || seqNum == 1 {
            s.ReassemblyBuf = append(s.ReassemblyBuf, payload...)
        }
        s.Mutex.Unlock()

        seqBytes := make([]byte, 2)
        binary.LittleEndian.PutUint16(seqBytes, seqNum)
        pAck := shared.NewPacketDadosTexto("ACK", seqBytes)
        pAckData, _ := pAck.Pack()
        conn.WriteToUDP(withChecksum(pAckData), s.Addr)

        // Verifica se completou
        if seqNum == totalSegs {
            // Tenta desempacotar o conteúdo remontado
            if err := pkt.Unpack(s.ReassemblyBuf); err != nil {
                fmt.Printf("[Erro] Falha ao desempacotar container remontado de %s\n", s.Addr)
                // Limpa buffer em caso de erro para não bloquear futuras mensagens
                s.Mutex.Lock()
                s.ReassemblyBuf = nil
                s.Mutex.Unlock()
                return
            }
            packetReady = true
            
            // Limpa buffer após sucesso
            s.Mutex.Lock()
            s.ReassemblyBuf = nil
            s.Mutex.Unlock()
        } else {
            return // Espera pelos próximos segmentos
        }

    } else {
        
        if err := pkt.Unpack(msg); err != nil {
            fmt.Printf("[Erro] Formato inválido recebido de %s. Ignorando.\n", s.Addr)
            return
        }
        packetReady = true
    }

    if !packetReady {
        return
    }


	GlobalMutex.Lock()
	RoverLestseen[s.Addr.String()] = time.Now()
	GlobalMutex.Unlock()

	msgType := pkt.Mensagem
	switch s.safeGetState() {
		case "NEW":
			if msgType == "PPR" {
				s.safeSetState("ESTABLISHED")

			if len(pkt.Dados) == 8 {
                   rttBytes := pkt.Dados[:8] 
                    
                    // Converte os 8 bytes (int64) para o valor numérico
                    rttNano := binary.LittleEndian.Uint64(rttBytes)
                    
                    s.RTOBase = time.Duration(rttNano)
                    
                    if s.RTOBase == 0 {
                        s.RTOBase = 1 * time.Second 
                    }

                    fmt.Printf("[PPR %s] RTT Base recebido: %v\n", s.Addr, s.RTOBase)
                } else {
                    // Fallback para valor seguro se o formato estiver errado
                    s.RTOBase = 1 * time.Second 
                    fmt.Printf("[PPR %s] RTT Base não encontrado, usando default: %v\n", s.Addr, s.RTOBase)
                }
			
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
		case "M_SENDING":
			if msgType == "ACK" {	
			
				fmt.Printf("-> Recebido ACK para segmento %d\n", binary.LittleEndian.Uint16(pkt.Dados))
				if len(pkt.Dados) < 2 {
                	return 
        		}
				ackSeq := binary.LittleEndian.Uint16(pkt.Dados)

				s.Mutex.Lock()
			
				if _, exists := s.SegmentosWaitingAck[ackSeq]; exists {
                delete(s.SegmentosWaitingAck, ackSeq)
                fmt.Printf("[Progresso] Segmento %d confirmado. Restam: %d\n", ackSeq, len(s.SegmentosWaitingAck))
                }
                
                remaining := len(s.SegmentosWaitingAck)
                s.Mutex.Unlock()
    
                if remaining == 0 {
                    fmt.Printf("\n[Sucesso] Rover %s confirmou TODOS os segmentos.\n> ", s.Addr)
                    s.safeSetState("ESTABLISHED")
                }

			} else if msgType == "REP" {
				var r shared.Report
    			if err := r.Unpack(pkt.Dados); err == nil {
        	fmt.Printf("[Relatório %s] Progresso: %.0f%%\n", s.Addr, r.Progresso*100)
        
        	// Chamada correta para o novo globals.go:
        	AddReport(s.Addr.String(), r) 
   			 }
			}
		case "ESTABLISHED", "buffer_full":
			switch msgType {
			case "REP":
				var r shared.Report
    			if err := r.Unpack(pkt.Dados); err == nil {
					caminhoFicheiro := saveFile(r.IDMissao, r.Data)

					extraInfo := formatReportData(r.IDMissao, r.Data)

       				if caminhoFicheiro != "" {
                        extraInfo += fmt.Sprintf(" [Salvo: %s]", caminhoFicheiro)
                    }

                    if extraInfo != "" {
                        r.Mensagem = fmt.Sprintf("%s %s", r.Mensagem, extraInfo)
                    }

                    fmt.Printf("[Relatório %s] %s (%.0f%%)\n> ", s.Addr, r.Mensagem, r.Progresso*100)
                    
                    // 3. Guarda o log de texto na memória (para o WebSocket enviar)
                    AddReport(s.Addr.String(), r)
    			}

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
			
			case "SPACE":
				if s.safeGetState() == "buffer_full" {
				fmt.Printf("\n[Info] Buffer do Rover %s libertado.\n> ", s.Addr)
				s.safeSetState("ESTABLISHED")
			}
			ackData, _ := makeTextPacket("ACK")
			conn.WriteToUDP(ackData, s.Addr)

			case "Q_LIST":
				fmt.Printf("\n[Queue %s]%s\n> ", s.Addr, string(pkt.Dados))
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

// FUNÇÃO Reports FOTOS

func formatReportData(missionID int32, data []byte) string {
	if len(data) == 0 {
		return ""
	}

	buf := bytes.NewReader(data)


	// 1. Tenta ler como AMOSTRA (Estrutura: [LenString(int32)][String...][Peso(float32)])
	// O tamanho mínimo seria 4 bytes (len) + 1 byte (char) + 4 bytes (peso) = 9 bytes
	if len(data) >= 9 {
		var strLen int32
		if err := binary.Read(buf, binary.LittleEndian, &strLen); err == nil {
			if int(strLen) > 0 && int(strLen) < len(data)-4 {
				strBytes := make([]byte, strLen)
				if _, err := buf.Read(strBytes); err == nil {
					var peso float32
					if err := binary.Read(buf, binary.LittleEndian, &peso); err == nil {
						// Se chegámos aqui sem erro, assumimos que é uma Amostra
						return fmt.Sprintf("[Amostra: %s (%.2fkg)]", string(strBytes), peso)
					}
				}
			}
		}
	}
	
	// Reset ao buffer para tentar outra leitura
	buf.Seek(0, 0)

	// 2. Tenta ler como AMBIENTE (Estrutura: [Temp(float32)][Rad(float32)] = 8 bytes exatos)
	if len(data) == 8 {
		var temp, rad float32
		if err := binary.Read(buf, binary.LittleEndian, &temp); err == nil {
			if err := binary.Read(buf, binary.LittleEndian, &rad); err == nil {
				return fmt.Sprintf("[Ambiente: %.1fºC | Rad: %.1f]", temp, rad)
			}
		}
	}

	// Reset ao buffer
	buf.Seek(0, 0)

	// 3. Tenta ler como IMAGEM (Estrutura: [ID(int32)][Size(int32)][FF D8...])
	// Mínimo 8 bytes de cabeçalho
	if len(data) > 8 {
		var id, size int32
		binary.Read(buf, binary.LittleEndian, &id)
		binary.Read(buf, binary.LittleEndian, &size)
		
		// Validação simples: se o tamanho declarado for próximo do real
		if size > 0 {
			return fmt.Sprintf("[Imagem #%d: %dKB]", id, size)
		}
	}

	return "[Dados Binários]"
}

func saveFile(missionID int32, data []byte) string {
    if len(data) < 12 {
        return ""
    }
if data[8] != 0xFF || data[9] != 0xD8 {
        return "" // Não parece ser uma imagem válida
    }

    buf := bytes.NewReader(data)
    var idFoto int32
    binary.Read(buf, binary.LittleEndian, &idFoto)

     _ = os.Mkdir("dados_recebidos", 0755)

    fileName := fmt.Sprintf("dados_recebidos/foto_missao_%d_id_%d.bin", missionID, idFoto)
    
    err := os.WriteFile(fileName, data[8:], 0644)
    if err != nil {
        fmt.Println("Erro ao gravar ficheiro:", err)
        return ""
    }

    return fileName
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

	return 0, fmt.Errorf("operação cancelada")
}

func HandleUDPMenu(conn *net.UDPConn) {
	var missionIDCounter int32 = 1
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== NAVE MÃE COMMAND ===")
		fmt.Println("1. Listar Rovers (UDP)")
		fmt.Println("2. Enviar Missão Binária")
		fmt.Println("3. Desligar Rover")
		fmt.Println("4. Listar Queues dos Rovers")
		fmt.Println("5. Sair")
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
							areaMissao = &shared.AreaCircular{CenterX: float32(cx), CenterY: float32(cy), Radius: float64(raio)}
						} else {
							fmt.Println("Tipo de área inválido.")
							continue
						}

						duracao, err := readIntInput(scanner, "Duração da missão (em minutos na simulação, 0 para indefinido): ")
						if err != nil {
							fmt.Println(err)
							continue
						}

						// Se o utilizador inserir 0, definimos a duração como o máximo inteiro possível
						if duracao == 0 {
							duracao = math.MaxInt32
						}

						// --- Configuração de Reports ---
						fmt.Println("\nConfiguração de Reports:")
						fmt.Println("  1. A cada X segundos")
						fmt.Println("  2. A cada X minutos")
						fmt.Println("  3. X reports distribuídos")
						fmt.Println("  4. Apenas no final")
						reportType, err := readIntInput(scanner, "Tipo de atualização (1-4): ")
						if err != nil { reportType = 1 }

						var reportNum int = 1
						if reportType >= 1 && reportType <= 3 {
							val, err := readIntInput(scanner, "Valor de X: ")
							if err == nil { reportNum = val }
						}

						// Cria o pacote da missão com os dados inseridos
						missao := shared.NewPacketMissao(
							missionIDCounter,
							int32(areaType),
							areaMissao,
							int32(missionType),
							int32(duracao),
							int32(reportType-1),
							int32(reportNum),
							missionDescriptions[missionType],
						)

						missionIDCounter++
						sendMissionPacket(conn, target, missao)
					}
				}
			} else if cmd == "3" {
				UDPMutex.Lock()
				var rovers []*Session
				fmt.Println("Rovers conectados:")
				i := 1
				for _, s := range UDPSessions {
					fmt.Printf("  %d. %s [%s]\n", i, s.Addr.String(), s.safeGetState())
					rovers = append(rovers, s)
					i++
				}
				UDPMutex.Unlock()

				if len(rovers) == 0 {
					fmt.Println("Nenhum rover disponível.")
					continue
				}

				fmt.Print("Escolha o rover para desligar (ou 'c' para cancelar): ")
				if scanner.Scan() {
					choiceStr := strings.TrimSpace(scanner.Text())
					if choiceStr != "c" && choiceStr != "" {
						choice, err := strconv.Atoi(choiceStr)
						if err == nil && choice >= 1 && choice <= len(rovers) {
							target := rovers[choice-1]
							endPkt, _ := makeTextPacket("END")
							conn.WriteToUDP(endPkt, target.Addr)
							fmt.Printf("Comando END enviado para %s.\n", target.Addr)
							target.safeSetState("CLOSING")
							} else {
							fmt.Println("Escolha inválida.")
						}
					}
				}
			} else if cmd == "4" {
				UDPMutex.Lock()
				var rovers []*Session
				fmt.Println("Rovers conectados:")
				i := 1
				for _, s := range UDPSessions {
					fmt.Printf("  %d. %s\n", i, s.Addr.String())
					rovers = append(rovers, s)
					i++
				}
				UDPMutex.Unlock()

				if len(rovers) == 0 {
					fmt.Println("Nenhum rover disponível.")
					continue
				}

				fmt.Print("Ver queue de qual rover? (0 para todos): ")
				if scanner.Scan() {
					choiceStr := strings.TrimSpace(scanner.Text())
					reqPkt, _ := makeTextPacket("REQ_QUEUE")
					
					if choiceStr == "0" {
						for _, r := range rovers {
							conn.WriteToUDP(reqPkt, r.Addr)
						}
						fmt.Println("Pedido enviado a todos os rovers...")
					} else if choice, err := strconv.Atoi(choiceStr); err == nil && choice >= 1 && choice <= len(rovers) {
						conn.WriteToUDP(reqPkt, rovers[choice-1].Addr)
						fmt.Println("Pedido enviado.")
					}
				}
			} else if cmd == "5" {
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

	data := shared.NewPacketDadosTexto("MIS", missionData)
	dataBytes, err := data.Pack()
	if err != nil {
		fmt.Println("Erro Pack Container:", err)
		return
	}


	rawChunks, err := shared.SegmentData(dataBytes, 1500)
	if err != nil {
		fmt.Printf("Erro Segmentação: %v\n", err)
		return
	}

	//add checksum
	target.Mutex.Lock()
    target.SegmentosWaitingAck = make(map[uint16][]byte)
    
    // Adiciona o Checksum e guarda no mapa
    for i, chunk := range rawChunks {
        packet := withChecksum(chunk)
        seqNum := uint16(i + 1) // Seq começa em 1
        
        target.SegmentosWaitingAck[seqNum] = packet
    }
	target.State = "M_SENDING"
    target.Mutex.Unlock()


    // Envia tudo de uma vez para a rede
    target.Mutex.Lock()
    for _, pkt := range target.SegmentosWaitingAck {
        conn.WriteToUDP(pkt, target.Addr)
        // Pequena pausa para não engasgar o buffer UDP do SO se forem muitos pacotes
        time.Sleep(2 * time.Millisecond) 
    }
    target.Mutex.Unlock()

    go timeout(target, conn, "M_SENDING")
}