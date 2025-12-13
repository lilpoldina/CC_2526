package shared

import (
	"encoding/binary"
	"errors"
	"math"
)

// HeaderSize define o tamanho do cabeçalho de segmentação (SeqNum + x\)
const HeaderSize = 34 // (2 bytes para Seq, 2 para Total, 2 para o checksum , 20 para o caeçalho ip, 8 para o cabeçalho udp)

// SegmentData divide um slice de bytes em pedaços com cabeçalho [Seq][Total]
func SegmentData(data []byte, blockSize int) ([][]byte, error) {
	totalSize := len(data)
	// O payload real é o bloco menos o cabeçalho
	payloadSize := blockSize - HeaderSize

	if payloadSize <= 0 {
		return nil, errors.New("tamanho do bloco demasiado pequeno para o header")
	}

	totalSegments := int(math.Ceil(float64(totalSize) / float64(payloadSize)))

	if totalSegments > math.MaxUint16 { 
		return nil, errors.New("tamanho demasiado grande: maximo de 65535 segmentos suportado")
	}

	var chunks [][]byte

	for i := 0; i < totalSegments; i++ {
		start := i * payloadSize
		end := start + payloadSize
		if end > totalSize {
			end = totalSize
		}

		// 1. Criar Cabeçalho [Seq] [Total] com uint16
		header := make([]byte, HeaderSize)
		// Seq começa em 1
		seqNum := uint16(i + 1)
		totalSegs := uint16(totalSegments)

		binary.BigEndian.PutUint16(header[0:2], seqNum)
		binary.BigEndian.PutUint16(header[2:4], totalSegs)

		// 2. Juntar Payload
		chunkPayload := data[start:end]

		// 3. Criar pacote final (Header + Payload)
		fullChunk := append(header, chunkPayload...)

		chunks = append(chunks, fullChunk)
	}

	return chunks, nil
}

// ParseSegmentHeader lê os metadados do pacote e retorna os dados limpos
func ParseSegmentHeader(packet []byte) (seqNum, totalSegs uint16, payload []byte, err error) { // Retorna uint16
	if len(packet) < HeaderSize {
		return 0, 0, nil, errors.New("packet too short for segmentation header")
	}

	seqNum = binary.BigEndian.Uint16(packet[0:2])
	totalSegs = binary.BigEndian.Uint16(packet[2:4])
	payload = packet[HeaderSize:]

	return seqNum, totalSegs, payload, nil
}
