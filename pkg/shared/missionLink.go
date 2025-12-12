package shared

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// define a interface para pacotes que podem ser empacotados e desempacotados
type PacketI interface {
	Pack() ([]byte, error)
	Unpack(data []byte) error
}

// imprime os dados de um pacote empacotado
func PrintPackedPacket(p PacketI) {
	data, err := p.Pack()
	if err != nil {
		fmt.Println("Error packing packet:", err)
		return
	}
	fmt.Println("Packed Data:", data)
}

// representa um pacote de dados de missao
type PacketMissao struct {
	IDMissao            int32
	TipoArea            int32
	AreaMissao          Area
	TipoTarefa          int32
	Duracao             int32
	TipoAtualizacao     int32
	NumeroAtualizacao   int32
	InformacaoAdicional string
}

// cria um novo pacote de missao com os dados fornecidos
func NewPacketMissao(IdMissao int32, TipodeArea int32,
	AreadaMissao Area, TipodeTarefa int32, DuracaoMissao int32, TipodeAtualizacao int32,
	TempodeAtualizacao int32, InformacaoExtra string) *PacketMissao {
	pacote := &PacketMissao{
		IDMissao:            IdMissao,
		TipoArea:            TipodeArea,
		AreaMissao:          AreadaMissao,
		TipoTarefa:          TipodeTarefa,
		Duracao:             DuracaoMissao,
		TipoAtualizacao:     TipodeAtualizacao,
		NumeroAtualizacao:   TempodeAtualizacao,
		InformacaoAdicional: InformacaoExtra,
	}
	return pacote
}

// empacota o packetmissao para uma slice de bytes
func (p PacketMissao) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, p.IDMissao); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, p.TipoArea); err != nil {
		return nil, err
	}

	areaData, err := p.AreaMissao.Pack()
	if err != nil {
		return nil, err
	}
	if _, err := buf.Write(areaData); err != nil {
		return nil, err
	}

	if err := binary.Write(buf, binary.LittleEndian, p.TipoTarefa); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, p.Duracao); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, p.TipoAtualizacao); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, p.NumeroAtualizacao); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(len(p.InformacaoAdicional))); err != nil {
		return nil, err
	}
	if _, err := buf.Write([]byte(p.InformacaoAdicional)); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// desempacota uma slice de bytes para o packetmissao
func (p *PacketMissao) Unpack(data []byte) error {
	buf := bytes.NewReader(data)
	if err := binary.Read(buf, binary.LittleEndian, &p.IDMissao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.TipoArea); err != nil {
		return err
	}

	switch p.TipoArea {
		case 1:
			area := &AreaRectangular{}
			areaData := make([]byte, 16)
			if _, err := buf.Read(areaData); err != nil {
				return err
			}
			if err := area.Unpack(areaData); err != nil {
				return err
			}
			p.AreaMissao = area
		case 2:
			area := &AreaCircular{}
			areaData := make([]byte, 16)
			if _, err := buf.Read(areaData); err != nil {
				return err
			}
			if err := area.Unpack(areaData); err != nil {
				return err
			}
			p.AreaMissao = area
		default:
			return fmt.Errorf("erro no tipo de area: %d", p.TipoArea)
		}

	if err := binary.Read(buf, binary.LittleEndian, &p.TipoTarefa); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.Duracao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.TipoAtualizacao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.NumeroAtualizacao); err != nil {
		return err
	}
	var infoSize int32

	if err := binary.Read(buf, binary.LittleEndian, &infoSize); err != nil {
		return err
	}
	infoData := make([]byte, infoSize)
	if _, err := buf.Read(infoData); err != nil {
		return err
	}

	p.InformacaoAdicional = string(infoData)
	return nil
}

// define a interface para areas que podem ser empacotadas e desempacotadas
type Area interface {
	Pack() ([]byte, error)
	Unpack(data []byte) error
	IsInside(x, y float32) bool
}

// representa uma area rectangular definida por dois pontos
type AreaRectangular struct {
	P1X float32
	P1Y float32
	P2X float32
	P2Y float32
}

// representa uma area circular definida por um centro e um raio
type AreaCircular struct {
	CenterX float32
	CenterY float32
	Radius  float64
}

// empacota a arearectangular para uma slice de bytes
func (a *AreaRectangular) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	// a ordem de escrita e importante para a consistencia do empacotamento
	binary.Write(buf, binary.LittleEndian, a.P1X)
	binary.Write(buf, binary.LittleEndian, a.P1Y)
	binary.Write(buf, binary.LittleEndian, a.P2X)
	binary.Write(buf, binary.LittleEndian, a.P2Y)
	return buf.Bytes(), nil
}

// empacota a areacircular para uma slice de bytes
func (a *AreaCircular) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	// a ordem de escrita e importante para a consistencia do empacotamento
	binary.Write(buf, binary.LittleEndian, a.CenterX)
	binary.Write(buf, binary.LittleEndian, a.CenterY)
	binary.Write(buf, binary.LittleEndian, a.Radius)
	return buf.Bytes(), nil
}

// desempacota uma slice de bytes para a arearectangular
func (a *AreaRectangular) Unpack(data []byte) error {
	buf := bytes.NewReader(data)
	if err := binary.Read(buf, binary.LittleEndian, &a.P1X); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &a.P1Y); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &a.P2X); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &a.P2Y); err != nil {
		return err
	}
	return nil
}

// verifica se um ponto esta dentro da area rectangular
func (a *AreaRectangular) IsInside(x, y float32) bool {
	minX, maxX := a.P1X, a.P2X
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := a.P1Y, a.P2Y
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	return x >= minX && x <= maxX && y >= minY && y <= maxY
}

// verifica se um ponto esta dentro da area circular
func (a *AreaCircular) IsInside(x, y float32) bool {
	dx := x - a.CenterX
	dy := y - a.CenterY
	return float64(dx*dx + dy*dy) <= (a.Radius * a.Radius)
}

// desempacota uma slice de bytes para a areacircular
func (a *AreaCircular) Unpack(data []byte) error {
	buf := bytes.NewReader(data)
	if err := binary.Read(buf, binary.LittleEndian, &a.CenterX); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &a.CenterY); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &a.Radius); err != nil {
		return err
	}
	return nil
}
