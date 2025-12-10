package shared

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// PacketDadosTexto representa um pacote misto com uma mensagem e dados binários
type PacketDadosTexto struct {
	Mensagem string // Texto (ex: "Configuração Sensor")
	Dados    []byte // Payload binário (ex: imagem, dump de memória)
}

// NewPacketDadosTexto cria uma nova instância
func NewPacketDadosTexto(msg string, dados []byte) *PacketDadosTexto {
	return &PacketDadosTexto{
		Mensagem: msg,
		Dados:    dados,
	}
}

// Pack converte a struct numa slice de bytes para envio
// Formato: [TamanhoMsg (int32)] + [Msg Bytes] + [TamanhoDados (int32)] + [Dados Bytes]
func (p *PacketDadosTexto) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)

	// 1. Escrever o tamanho da string (int32)
	msgLen := int32(len(p.Mensagem))
	if err := binary.Write(buf, binary.LittleEndian, msgLen); err != nil {
		return nil, err
	}

	// 2. Escrever a string (convertida para bytes)
	if _, err := buf.WriteString(p.Mensagem); err != nil {
		return nil, err
	}

	// 3. Escrever o tamanho dos dados binários (int32)
	dataLen := int32(len(p.Dados))
	if err := binary.Write(buf, binary.LittleEndian, dataLen); err != nil {
		return nil, err
	}

	// 4. Escrever os dados binários
	if _, err := buf.Write(p.Dados); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Unpack reconstrói a struct a partir dos bytes recebidos
func (p *PacketDadosTexto) Unpack(data []byte) error {
	buf := bytes.NewReader(data)

	// 1. Ler tamanho da string
	var msgLen int32
	if err := binary.Read(buf, binary.LittleEndian, &msgLen); err != nil {
		return err
	}

	// Validação básica de segurança
	if msgLen < 0 || int(msgLen) > buf.Len() {
		return errors.New("tamanho de mensagem inválido ou pacote corrompido")
	}

	// 2. Ler a string
	msgBytes := make([]byte, msgLen)
	if _, err := buf.Read(msgBytes); err != nil {
		return err
	}
	p.Mensagem = string(msgBytes)

	// 3. Ler tamanho dos dados
	var dataLen int32
	if err := binary.Read(buf, binary.LittleEndian, &dataLen); err != nil {
		return err
	}

	// 4. Ler os dados binários
	if dataLen > 0 {
		p.Dados = make([]byte, dataLen)
		if _, err := buf.Read(p.Dados); err != nil {
			return err
		}
	} else {
		p.Dados = []byte{}
	}

	return nil
}