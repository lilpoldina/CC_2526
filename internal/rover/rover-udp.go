package rover

import (
	"fmt"
	"net"
	"strings"
	"math"
	"sync"
	"ProjetoCC-G0/pkg/shared"
	"encoding/binary"
	"time"
)

var (
	RoverState string      
	StateMutex sync.Mutex  

)

func makeTextPacket(msg string) ([]byte, error) {
	pkt := shared.NewPacketDadosTexto(msg, nil)
	data, err := pkt.Pack()
	if err != nil {
		return nil, err
	}
	cks := shared.InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8)), nil
}

func withChecksum(data []byte) []byte {
	cks := shared.InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8))
}

func makePPRPacket(rttDuration time.Duration) ([]byte, error) {
    
    rttNanoInt64 := rttDuration.Nanoseconds() 
    
    // 1. Serializar o RTT (int64 = 8 bytes)
    rttData := make([]byte, 8)
    binary.LittleEndian.PutUint64(rttData, uint64(rttNanoInt64))
    
    // 2. Criar o pacote PPR com o RTT nos Dados
	pkt := shared.NewPacketDadosTexto("PPR", rttData)
	data, err := pkt.Pack()
	if err != nil { return nil, err }
	
    // 3. Adicionar o Checksum
	cks := shared.InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8)), nil
}


// FUNÇÃO APARTE: faz o Three-Way Handshake

func doHandshake(conn *net.UDPConn, RTT_Base time.Duration) error {
	buf := make([]byte, 1024)

	// 1) Envia PPR

	pprData, err := makePPRPacket(RTT_Base) 
	if err != nil { return err }

	if _, err := conn.Write(pprData); err != nil {
		return fmt.Errorf("erro ao enviar PPR: %v", err)
	}

	go timeout(conn, "HANDSHAKE_DONE", pprData, RTT_Base) 
	StateMutex.Lock()
	RoverState = "WAITING_ACK"
	StateMutex.Unlock()


	// 2) Espera ACK-PPR
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return fmt.Errorf("erro ao receber UDP: %v", err)
		}

		// VERIFICAÇÃO DE INTEGRIDADE
		if !shared.CheckPacketIntegrity(buf[:n]) {
			fmt.Println("[Erro] Checksum inválido no Handshake. Pacote descartado.")
			continue // Ignora e espera o próximo
		}

		// Remove os 2 bytes do checksum para ler a mensagem
		cleanData := buf[:n-2]

		var pkt shared.PacketDadosTexto

		if err := pkt.Unpack(cleanData); err == nil {
			if pkt.Mensagem == "ACK" {
				StateMutex.Lock()
				RoverState = "HANDSHAKE_DONE" 
				StateMutex.Unlock()
				fmt.Println("<- Recebido ACK (Handshake OK).")
				break
			}
		}
	}

	ackData, _ := makeTextPacket("ACK")
	conn.Write(ackData)
	return nil

}

func avisoQueueCheia(conn *net.UDPConn) {
	data, err := makeTextPacket("FULL")
	if err != nil {
		fmt.Println("[Erro] Falha ao criar pacote FULL:", err)
		return
	}
	_, err = conn.Write(data)
	if err != nil {
		fmt.Println("[Erro] Falha ao enviar aviso de fila cheia:", err)
	} else {
		fmt.Println("[Sucesso] Aviso de fila cheia enviado para a Nave-Mãe.")
	}
}

func avisoQueueDisponivel(conn *net.UDPConn) {
	data, err := makeTextPacket("SPACE")
	if err != nil {
		fmt.Println("[Erro] Falha ao criar pacote SPACE:", err)
		return
	}
	_, err = conn.Write(data)
	if err != nil {
		fmt.Println("[Erro] Falha ao enviar aviso de fila disponível:", err)
	} else {
		fmt.Println("[Sucesso] Aviso de fila disponível enviado para a Nave-Mãe.")
	}
}

func RunUDPRover(r *Rover, server string, RTT_Base time.Duration) error {
	serverAddr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		return fmt.Errorf("erro no endereço (%s) : %w", server, err)
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		return fmt.Errorf("erro ao criar ligação UDP: %w", err)
	}
	defer conn.Close()

	// Executa o handshake
	if err := doHandshake(conn, RTT_Base); err != nil {
		return fmt.Errorf("handshake falhou: %w", err)
	}

	//canal para os acks dos reportes
	ackReportChan := make(chan uint16, 10000)

	// Loop normal do cliente após handshake
	buf := make([]byte, 40960)
	acabou := false
	primeiroLoop := true

	var lastProcessedID int32 = 0

	var reassemblyBuffer []byte 


	for {

		// recebe resposta
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return fmt.Errorf("erro a ler UDP: %w", err)
		}

		if !shared.CheckPacketIntegrity(buf[:n]) {
        	fmt.Println("[Erro] Segmento corrompido. Descartando.")
        	continue
    	}

		var pacote shared.PacketDadosTexto


		payloadWithHeader := buf[:n-2]

		pacote.Unpack(payloadWithHeader)


		if err := pacote.Unpack(payloadWithHeader); err == nil {
			
			if pacote.Mensagem == "ACK" {
				// Recebemos um ACK! Se tiver dados, é o numero de sequencia
				if len(pacote.Dados) >= 2 {
					seq := binary.LittleEndian.Uint16(pacote.Dados)
					// Enviar para o canal de reports sem bloquear
					select {
					case ackReportChan <- seq:
					default:
					}
				}
				continue
			}

			if pacote.Mensagem == "END" {
				r.mu.Lock()
				acabou = true
				r.QueueCond.Broadcast()
				r.mu.Unlock()
				break 
			}

			if pacote.Mensagem == "REQ_QUEUE" {
				qStr := r.GetQueueAsString()
				// Envia a lista de volta como pacote Q_LIST
				resp := shared.NewPacketDadosTexto("Q_LIST", []byte(qStr))
				data, _ := resp.Pack()
				conn.Write(withChecksum(data))
				continue
			}

			// Outros comandos simples...
			fmt.Printf("Comando recebido: %s\n", pacote.Mensagem)        	
			continue
		}
		
		seqNum, totalSegs, chunkData, err := shared.ParseSegmentHeader(payloadWithHeader)

		if err != nil {
			fmt.Println("[Erro] Cabeçalho inválido:", err)
			continue
		}

		fmt.Printf("Recebido segmento %d de %d (%d bytes)\n", seqNum, totalSegs, len(chunkData))

		if seqNum == 1 {
			reassemblyBuffer = make([]byte, 0)
		}

		reassemblyBuffer = append(reassemblyBuffer, chunkData...)

		seqBytes := make([]byte, 2)
		binary.LittleEndian.PutUint16(seqBytes, seqNum)
		ackPkt := shared.NewPacketDadosTexto("ACK", seqBytes)

		rawAck, _ := ackPkt.Pack()
		finalAck := withChecksum(rawAck)

		// 4. Enviar
		conn.Write(finalAck)
		fmt.Printf("-> Enviado ACK para segmento %d\n", seqNum)

		if seqNum == totalSegs {

			fmt.Printf("BYTES RECEBIDOS (%d): %v\n", n, payloadWithHeader)
			// 1. Criar uma variável vazia para receber os dados
			var data shared.PacketDadosTexto
			err := data.Unpack(reassemblyBuffer) // Descasca a 1ª camada

			if err != nil {
				fmt.Println("[Erro] Falha ao abrir o container da missão:", err)
				reassemblyBuffer = nil
				continue
			}

			// --- VERIFICAÇÃO DE ID (SEGURANÇA) ---
			msgParts := strings.Split(data.Mensagem, "|")
			if msgParts[0] == "MIS" && len(msgParts) > 1 {
				if msgParts[1] != r.ID {
					fmt.Printf("[Segurança] Missão rejeitada: Destinada a '%s', mas sou '%s'.\n", msgParts[1], r.ID)
					reassemblyBuffer = nil
					continue
				}
			}

			var missao shared.PacketMissao

			// 2. Chamar o Unpack sobre essa variável
			err = missao.Unpack(data.Dados)

			if err != nil {
				fmt.Println("Erro ao desempacotar:", err)
				continue
			}

			// 3. Sucesso! Pode imprimir a struct
			fmt.Printf("Missão Recebida: %+v\n", missao)

			if missao.IDMissao == lastProcessedID {
                fmt.Printf("[Ignorado] Missão #%d já foi processada anteriormente.\n", missao.IDMissao)
                
                reassemblyBuffer = nil 
                continue
            }
			
			lastProcessedID =missao.IDMissao

			r.mu.Lock()
			if len(r.MissionQueue) >= r.QueueCapacity {
				avisoQueueCheia(conn)
				// Bloqueia até haver espaço (substitui o bloqueio do channel)
				for len(r.MissionQueue) >= r.QueueCapacity {
					r.QueueCond.Wait()
				}
			}
			
			r.MissionQueue = append(r.MissionQueue, missao)
			
			//avisar que a fila atinge a capacidade máxima
			if len(r.MissionQueue) == r.QueueCapacity {
				avisoQueueCheia(conn)
			}

			r.QueueCond.Signal() // Acorda o consumidor
			r.mu.Unlock()



			fmt.Println("MISSÃO RECEBIDA")

			if primeiroLoop {
				go func() {
					for {
						r.mu.Lock()
						for len(r.MissionQueue) == 0 {
							if acabou {
								r.mu.Unlock()
								return // Sai da goroutine se acabou e não há missões
							}
							r.QueueCond.Wait()
						}
						missao := r.MissionQueue[0]
						r.MissionQueue = r.MissionQueue[1:]
						
						// Apenas enviamos aviso se a fila estava cheia e agora libertou uma vaga.
						// (len == cap-1 significa que antes de tirar estava em cap)
						wasFull := len(r.MissionQueue) == r.QueueCapacity-1
						r.QueueCond.Signal() // Acorda o produtor se estiver bloqueado
						r.mu.Unlock() // Importante: Libertar o lock antes de processar

						if wasFull {
							avisoQueueDisponivel(conn)
						}

						if(missao.Duracao > 0 && missao.Duracao != math.MaxInt32) {
							missao.Duracao = missao.Duracao*60 / r.Speedup
						}
						if(missao.TipoAtualizacao == 1) {
							missao.NumeroAtualizacao = missao.NumeroAtualizacao*60 / r.Speedup
						} else if(missao.TipoAtualizacao == 0) {
							missao.NumeroAtualizacao = 1
						}

						r.SetMission(missao)
						
						shared.SendReports(
							&missao, 
							conn, 
							ackReportChan, 
							// Callback 1: Posição (já existia)
							func() (float32, float32) {
								x, y, _, _ := r.GetTelemetryData()
								return x, y
							},
							// Callback 2: Dados da Missão (NOVO)
							func() ([]byte, string) {
								return r.GenerateMissionData()
							},RTT_Base,
						)
					}
					}()
					primeiroLoop = false
			}
		}
	}	
	return nil
}
