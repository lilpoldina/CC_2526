package rover

import (
	"time"
	"net"
	"fmt"
	"bytes"
	"encoding/binary"

	"ProjetoCC-G0/pkg/shared"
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

func SendReports(r *Rover, m *shared.PacketMissao, server string) error {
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
	if err := doHandshake(conn); err != nil {
		return fmt.Errorf("handshake falhou: %w", err)
	}

	var tempo int32 = 0
	var intervaloProgresso float32
	var intervaloTempo int32
	intervaloTempo, intervaloProgresso = CalculaIntervalos(m.Duracao*60, m.TipoAtualizacao, m.NumeroAtualizacao)
	for tempo <= m.Duracao*60 {
		if tempo+intervaloTempo > m.Duracao*60 {
			intervaloTempo = m.Duracao*60 - tempo
		}
		tempo += intervaloTempo
		time.Sleep(time.Duration(intervaloTempo) * time.Second)
		report := NewReport(m.IDMissao, m.RoverID, intervaloProgresso, m.InformacaoAdicional)
		// enviar o report

	}
	/*{
		TipoPacket          int32
		IDMissao            int32
		RoverID             int32
		TipoArea            int32
		AreaMissao          Area
		TipoTarefa          int32
		Duracao             int32
		TipoAtualizacao     int32
		NumeroAtualizacao   int32
		InformacaoAdicional string
	}*/

	return nil
}