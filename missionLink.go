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
	TipoPacket int32
	IDMissao int32
	RoverID int32
	TipoArea int32
	AreaMissao Area
	TipoTarefa int32
	Duracao int32
	TipoAtualizacao int32
	NumeroAtualizacao int32
	InformacaoAdicional string
}

func (p PacketMissao) Pack() ([]byte, error) {
	//Implement packing logic
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, int32(p.Tipo)); err != nil {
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
	if err := binary.Write(buf, binary.LittleEndian, int32(p.Area.Width)); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.LittleEndian, int32(p.Area.Height)); err != nil {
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
	if err := binary.Write(buf, binary.LittleEndian, int32(p.TempoAtualizacao)); err != nil {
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
	if err := binary.Read(buf, binary.LittleEndian, &p.Tipo); err != nil {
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

	var area area
	binary.Read(buf, binary.LittleEndian, &area.Width)
	binary.Read(buf, binary.LittleEndian, &area.Height)
	p.Area = area

	if err := binary.Read(buf, binary.LittleEndian, &p.TipoTarefa); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.Duracao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.TipoAtualizacao); err != nil {
		return err
	}
	if err := binary.Read(buf, binary.LittleEndian, &p.TempoAtualizacao); err != nil {
		return err
	}
	var infoSize int32
	if err := binary.Read(buf, binary.LittleEndian, &infoSize); err != nil {
		return err
	}
	infoData := make([]byte, infoSize)
	if err := buf.Read(infoData); err != nil {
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


func (a *Area) Pack() ([]byte, error) {
	buf := new(bytes.Buffer)
	
}