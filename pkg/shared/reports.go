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

func SendReports( m *PacketMissao, conn net.Conn) error {

	var tempo int32 = 0
	var intervaloProgresso float32
	var intervaloTempo int32
	var progressoAtual float32 = 0.0

	intervaloTempo, intervaloProgresso = CalculaIntervalos(m.Duracao*60, m.TipoAtualizacao, m.NumeroAtualizacao)
	
	// Loop enquanto não atingir a duração total
	for tempo < m.Duracao*60 {
		if tempo+intervaloTempo > m.Duracao*60 {
			intervaloTempo = m.Duracao*60 - tempo
		}
		tempo += intervaloTempo
		progressoAtual += intervaloProgresso
		if progressoAtual > 1.0 { progressoAtual = 1.0 }

		time.Sleep(time.Duration(intervaloTempo) * time.Second)
		
		report := NewReport(m.IDMissao, m.RoverID, progressoAtual, m.InformacaoAdicional)
		
		// enviar o report
		reportData, _ := report.Pack()

		// Encapsula os dados num pacote com a tag "REP"
		pkt := NewPacketDadosTexto("REP", reportData)
		data, _ := pkt.Pack()
		
		// Adiciona Checksum (necessário para a Nave-Mãe aceitar o pacote)
		cks := InternetChecksum(data)
		packetWithCks := append(data, byte(cks), byte(cks>>8))
		
		conn.Write(packetWithCks)
		fmt.Printf("[Report] Enviado progresso %.2f da Missão %d\n", progressoAtual, m.IDMissao)
	}



	return nil
}
