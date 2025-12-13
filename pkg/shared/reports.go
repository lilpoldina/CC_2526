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
	Progresso	float32
	Mensagem	string
	Data		[]byte
}

func NewReport(missao int32, progresso float32, mensagem string, data []byte) Report {
	return Report{
		IDMissao:   missao,
		Progresso:  progresso,
		Mensagem:   mensagem,
		Data:		data,
	}
}



func (r Report) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, r.IDMissao); err != nil {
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

	if err := binary.Write(buf, binary.LittleEndian, int32(len(r.Data))); err != nil {
		return nil, err
	}

	if len(r.Data) > 0 {
		if _, err := buf.Write(r.Data); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func (r *Report) Unpack(data []byte) error {
	buf := bytes.NewReader(data)
	if err := binary.Read(buf, binary.LittleEndian, &r.IDMissao); err != nil {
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
	var dataLen int32
	if err := binary.Read(buf, binary.LittleEndian, &dataLen); err != nil {
		return err
	}
	if dataLen > 0 {
		r.Data = make([]byte, dataLen)
		if _, err := buf.Read(r.Data); err != nil {
			return err
		}
	} else {
		r.Data = []byte{}
	}
	return nil
}

func CalculaIntervalos(duracao int32, tipoAtualizacao int32, x int32) int32 {
	var intervaloSegundos int32
	
	if x <= 0 { x = 1 }
	
	switch tipoAtualizacao {
	case 0: // Atualização a cada x segundos
		intervaloSegundos = x
	case 1: // Atualização a cada x minutos
		intervaloSegundos = x
	case 2: // x atualizações uniformemente distribuídas
		intervaloSegundos = duracao / x
	default: // Apenas atualização final
		intervaloSegundos = duracao
	}
	if intervaloSegundos < 1 { intervaloSegundos = 1 }
	return intervaloSegundos
}

func withChecksum(data []byte) []byte {
	cks := InternetChecksum(data)
	return append(data, byte(cks), byte(cks>>8))
}


func SendReports( m *PacketMissao, conn net.Conn, ackChan chan uint16, getPos func() (float32, float32),getMissionData func() ([]byte, string), rtoBase time.Duration) error {

	var tempo int32 = 0
	var progressoAtual float32 = 0.0

	intervaloTempo := CalculaIntervalos(m.Duracao, m.TipoAtualizacao, m.NumeroAtualizacao)

	

	for tempo <= m.Duracao || m.Duracao == 0 { 

		missionData, msgLog := getMissionData()

		fullMsg := fmt.Sprintf("%s - %s", m.InformacaoAdicional, msgLog)
		
		fmt.Printf("[Report] Preparando progresso %.2f (Tempo: %d/%d) %s\n", progressoAtual, tempo, m.Duracao, missionData)

		report := NewReport(m.IDMissao, progressoAtual, fullMsg	, missionData)
		reportData, _ := report.Pack()

		// 1. Cria pacote "REP"
		pkt := NewPacketDadosTexto("REP", reportData)
		data, _ := pkt.Pack()

		// 2. Segmentar 
		chunks, err := SegmentData(data, 1500)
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
		maxAttempts := 20
		sentSuccess := false

		rtoBaseDuration := rtoBase * 3 / 2 
        
        // Garante um RTO mínimo de 500ms
        if rtoBaseDuration < 500 * time.Millisecond {
            rtoBaseDuration = 500 * time.Millisecond
        }
        
        currentRTO := rtoBaseDuration

		for len(pendingSegments) > 0 && attempts < maxAttempts {

			for _, chunkData := range pendingSegments {
				conn.Write(chunkData)
				time.Sleep(1 * time.Millisecond)
			}

			// Espera ACKs
			timeoutDuration := currentRTO + time.Duration(len(pendingSegments)) * 10 * time.Millisecond			
			timeout := time.After(timeoutDuration)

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
				currentRTO *= 2
			}
		}

		if sentSuccess {
			fmt.Printf("[Report] Enviado com sucesso!\n")
		} else {
			fmt.Printf("[Report] Falha crítica: Nave-Mãe não respondeu.\n")
		}

		if m.Duracao > 0 && tempo >= m.Duracao {
			break 
		}

		// Loop de espera: avança segundo a segundo, mas só conta se estiver na área
		var timeWaited int32 = 0
		for timeWaited < intervaloTempo && (m.Duracao == 0 || tempo < m.Duracao) {
			time.Sleep(1 * time.Second)
			x, y := getPos()
			if m.AreaMissao.IsInside(x, y) {
				tempo++
				timeWaited++
			}
		}
		
		if m.Duracao > 0 {
			progressoAtual = float32(tempo) / float32(m.Duracao)
			if progressoAtual > 1.0 { progressoAtual = 1.0 }
		}
	}

	return nil
}
