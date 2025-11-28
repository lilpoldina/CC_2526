package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"math"
	"net"
	"time"
	"fmt"
)

func StartTCPServer() {
	addr := "0.0.0.0:9998"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Erro TCP: %v", err)
	}
	log.Printf(" A receber telemetria em %s", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("Erro TCP Accept:", err)
			continue
		}
		go handleTCPConnection(conn)
	}
}

func decodeState(b byte) string {
	switch b {
	case 0:
		return "idle"
	case 1:
		return "em_missao"
	case 2:
		return "low_battery"
	default:
		return "desconhecido"
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	// O pacote binário tem um tamanho fixo de 29 bytes:
	// ID (16) + State (1) + X (4) + Y (4) + Battery (4)
	buf := make([]byte, 29)

	for {
		// Lê exatamente 29 bytes da conexão
		_, err := io.ReadFull(conn, buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("Erro a ler telemetria binária de %s: %v", conn.RemoteAddr(), err)
			}
			return // Cliente desconectou ou ocorreu um erro
		}

		var msg Telemetry

		// Descodifica o RoverID (primeiros 16 bytes)
		// TrimRight remove os bytes nulos (0) do final da string
		msg.RoverID = string(bytes.TrimRight(buf[0:16], "\x00"))
		
		// Descodifica o State (byte na posição 16)
		msg.State = decodeState(buf[16])

		// Descodifica X, Y e Battery (float32, 4 bytes cada)
		// A struct Telemetry usa float64, por isso fazemos a conversão
		bitsX := binary.BigEndian.Uint32(buf[17:21]) // X: bytes 17, 18, 19, 20
		msg.X = float64(math.Float32frombits(bitsX))

		bitsY := binary.BigEndian.Uint32(buf[21:25]) // Y: bytes 21, 22, 23, 24
		msg.Y = float64(math.Float32frombits(bitsY))

		bitsBattery := binary.BigEndian.Uint32(buf[25:29]) // Battery: bytes 25, 26, 27, 28
		msg.Battery = float64(math.Float32frombits(bitsBattery))

		// Adiciona o timestamp e atualiza o mapa global
		msg.Time = time.Now()

		 fmt.Printf("DEBUG [TCP] Recebido -> ID: '%s' | IP: %s | Bat: %.1f%%", 
            msg.RoverID, 
            conn.RemoteAddr().String(), 
            msg.Battery)
        // --------------------------------

		GlobalMutex.Lock()
		RoverTelemetry[msg.RoverID] = msg
		GlobalMutex.Unlock()
	}
}
