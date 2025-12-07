package navemae

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"math"
	"net"
	"time"

	"ProjetoCC-G0/pkg/shared"
)

// inicia o servidor tcp para escutar telemetria dos rovers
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
		// lanca uma goroutine para cada rover que se conecta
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

// gere a conexao com um unico rover
func handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	// o pacote binario tem um tamanho fixo de 29 bytes:
	// ID (16) + State (1) + X (4) + Y (4) + Battery (4)
	buf := make([]byte, 29)

	host, _, _ := net.SplitHostPort(conn.RemoteAddr().String())

	for {
		// le exatamente 29 bytes da conexão
		_, err := io.ReadFull(conn, buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("Erro a ler telemetria binária de %s: %v", conn.RemoteAddr(), err)
			}
			return // cliente desconectou ou ocorreu um erro
		}
		GlobalMutex.Lock()
		RoverLestseen[host] = time.Now()
		GlobalMutex.Unlock()


		var msg shared.TelemetryDashboard

		// descodifica o roverid (primeiros 16 bytes)
		// trimright remove os bytes nulos (0) do final da string
		msg.RoverID = string(bytes.TrimRight(buf[0:16], "\x00"))
		
		// descodifica o state (byte na posicao 16)
		msg.State = decodeState(buf[16])

		// descodifica x, y e battery (float32, 4 bytes cada)
		// a struct telemetry usa float64, por isso fazemos a conversao
		bitsX := binary.BigEndian.Uint32(buf[17:21]) // X: bytes 17, 18, 19, 20
		msg.X = float64(math.Float32frombits(bitsX))

		bitsY := binary.BigEndian.Uint32(buf[21:25]) // Y: bytes 21, 22, 23, 24
		msg.Y = float64(math.Float32frombits(bitsY))

		bitsBattery := binary.BigEndian.Uint32(buf[25:29]) // battery: bytes 25, 26, 27, 28
		msg.Battery = float64(math.Float32frombits(bitsBattery))

		// adiciona o timestamp e atualiza o mapa global
		msg.Time = time.Now()

		GlobalMutex.Lock()
		RoverTelemetry[msg.RoverID] = msg
		GlobalMutex.Unlock()
	}
}
