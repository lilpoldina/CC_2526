package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type PacketI interface {
	Pack() ([]byte, error)
	Unpack(data []byte) error
}

func PrintPackedPacket(p PacketI) {
	data, err := p.Pack()
	if err != nil {
		fmt.Println("Error packing packet:", err)
		return
	}
	fmt.Println("Packed Data:", data)
}

type PacketMissao struct {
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
}

func NewPacketMissao(TipoPacote int32, IdMissao int32, IdRover int32, TipodeArea int32,
	AreadaMissao Area, TipodeTarefa int32, DuracaoMissao int32, TipodeAtualizacao int32,
	TempodeAtualizacao int32, InformacaoExtra string) *PacketMissao {
	pacote := &PacketMissao{
		TipoPacket:          TipoPacote,
		IDMissao:            IdMissao,
		RoverID:             IdRover,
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

func (p PacketMissao) Pack() ([]byte, error) {
	//Implement packing logic
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, int32(p.TipoPacket)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.IDMissao)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.RoverID)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.TipoArea)); err != nil {
		return nil, err
	}
	areaData, err := p.AreaMissao.Pack()
	if err != nil {
		return nil, err
	}
	if _, err := buf.Write(areaData); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.TipoTarefa)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.Duracao)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.TipoAtualizacao)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.NumeroAtualizacao)); err != nil {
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

func (p *PacketMissao) Unpack(data []byte) error {
	buf := bytes.NewReader(data)
	if err := binary.Read(buf, binary.LittleEndian, &p.TipoPacket); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.IDMissao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.RoverID); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.TipoArea); err != nil {
		return err
	}

	if p.TipoArea == 0 {
		area := &AreaRectangular{}
		areaData := make([]byte, 16)
		if _, err := buf.Read(areaData); err != nil {
			return err
		}
		if err := area.Unpack(areaData); err != nil {
			return err
		}
		p.AreaMissao = area
	} else if p.TipoArea == 1 {
		area := &AreaCircular{}
		areaData := make([]byte, 12)
		if _, err := buf.Read(areaData); err != nil {
			return err
		}
		if err := area.Unpack(areaData); err != nil {
			return err
		}
		p.AreaMissao = area
	} else {
		return fmt.Errorf("Erro no tipo de area: %d", p.TipoArea)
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

type Area interface {
	Pack() ([]byte, error)
	Unpack(data []byte) error
}

type AreaRectangular struct {
	P1X float32
	P1Y float32
	P2X float32
	P2Y float32
}

type AreaCircular struct {
	CenterX float32
	CenterY float32
	Radius  float32
}

func (a *AreaRectangular) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, int32(a.P1X)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(a.P1Y)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(a.P2X)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(a.P2Y)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (a *AreaCircular) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, int32(a.CenterX)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(a.CenterY)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(a.Radius)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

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
