package shared

import (
	"time"
	"net"
	"fmt"
	"bytes"
	"encoding/binary"
)


type Report struct {
	IDMissao	int32
	RoverID		int32
	Progresso	float32
	Mensagem	string
}

func NewReport(missao int32, roverID int32, progresso float32, mensagem string) Report {
	return Report{
		IDMissao:   missao,
		RoverID:    roverID,
		Progresso:  progresso,
		Mensagem:   mensagem,
	}
}

func (r Report) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, r.IDMissao); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, r.RoverID); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, r.Progresso); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(len(r.Mensagem))); err != nil {
		return nil, err
	}
	if _, err := buf.Write([]byte(r.Mensagem)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Report) Unpack(data []byte) error {
	buf := bytes.NewReader(data)
	if err := binary.Read(buf, binary.LittleEndian, &r.IDMissao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &r.RoverID); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &r.Progresso); err != nil {
		return err
	}
	var msgLen int32
	if err := binary.Read(buf, binary.LittleEndian, &msgLen); err != nil {
		return err
	}
	msgBytes := make([]byte, msgLen)
	if _, err := buf.Read(msgBytes); err != nil {
		return err
	}
	r.Mensagem = string(msgBytes)
	return nil
}

func CalculaIntervalos(duracao int32, tipoAtualizacao int32, x int32) (int32, float32) {
	var intervaloSegundos int32
	
	if x <= 0 { x = 1 }
	
	switch tipoAtualizacao {
	case 0: // Atualização a cada x segundos
		intervaloSegundos = x
	case 1: // Atualização a cada x minutos
		intervaloSegundos = x * 60
	case 2: // x atualizações uniformemente distribuídas
		intervaloSegundos = duracao / x
	default: // Apenas atualização final
		intervaloSegundos = duracao
	}
	return intervaloSegundos, float32(intervaloSegundos) / float32(duracao)
}

func withChecksum(data []byte) []byte {
	cks := InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8))
}


func SendReports( m *PacketMissao, conn net.Conn, ackChan chan uint16) error {

	var tempo int32 = 0
	var intervaloProgresso float32
	var intervaloTempo int32
	var progressoAtual float32 = 0.0

	intervaloTempo, intervaloProgresso = CalculaIntervalos(m.Duracao, m.TipoAtualizacao, m.NumeroAtualizacao)

	

	for tempo <= m.Duracao { 
		
		fmt.Printf("[Report] Preparando progresso %.2f (Tempo: %d/%d)\n", progressoAtual, tempo, m.Duracao)

		report := NewReport(m.IDMissao, m.RoverID, progressoAtual, m.InformacaoAdicional)
		reportData, _ := report.Pack()

		// 1. Cria pacote "REP"
		pkt := NewPacketDadosTexto("REP", reportData)
		data, _ := pkt.Pack()

		// 2. Segmentar 
		chunks, err := SegmentData(data, 1024)
		if err != nil {
			fmt.Println("Erro ao segmentar report:", err)
			continue
		}

		// 3. Preparar envio
		pendingSegments := make(map[uint16][]byte)
		for i, chunk := range chunks {
			seq := uint16(i + 1)
			pendingSegments[seq] = withChecksum(chunk)
		}

		// 4. Loop de Envio Fiável (Retransmissão)
		attempts := 0
		maxAttempts := 5
		sentSuccess := false

		for len(pendingSegments) > 0 && attempts < maxAttempts {
			// Envia burst
			for _, chunkData := range pendingSegments {
				conn.Write(chunkData)
				time.Sleep(2 * time.Millisecond)
			}

			// Espera ACKs
			timeout := time.After(1 * time.Second) // 1s timeout
			
			WaitAcks:
			for {
				select {
				case ackSeq := <-ackChan:
					delete(pendingSegments, ackSeq)
					if len(pendingSegments) == 0 {
						sentSuccess = true
						break WaitAcks
					}
				case <-timeout:
					break WaitAcks
				}
			}
			attempts++
			if !sentSuccess {
				fmt.Println("[Report] Timeout. Retransmitindo...")
			}
		}

		if sentSuccess {
			fmt.Printf("[Report] Enviado com sucesso!\n")
		} else {
			fmt.Printf("[Report] Falha crítica: Nave-Mãe não respondeu.\n")
		}

		if tempo >= m.Duracao {
			break 
		}

		// Dorme APÓS enviar (Send-then-Wait)
		tempoADormir := intervaloTempo
		if tempo+tempoADormir > m.Duracao {
			tempoADormir = m.Duracao - tempo
		}

		time.Sleep(time.Duration(tempoADormir) * time.Second)
		
		tempo += tempoADormir
		progressoAtual += intervaloProgresso
		if progressoAtual > 1.0 { progressoAtual = 1.0 }
	}

	return nil
}
