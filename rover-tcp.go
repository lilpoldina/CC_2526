	package main

	import (
		"encoding/binary"
		"encoding/json"
		"fmt"
		"io"
		"log"
		"math"
		"net"
		"time"
	)

	type Telemetry struct {
		RoverID string
		X       float32
		Y       float32
		State   string
		Battery float32
	}

	func encodeState(s string) byte {
		switch s {
		case "idle":
			return 0
		case "em_missao":
			return 1
		case "low_battery":
			return 2
		default:
			return 255 // desconhecido
		}
	}

	// Definição do intervalo de envio (estava em falta)
	func intervaloTelemetria() time.Duration {
		return 1 * time.Second
	}

	// Esta função está aqui caso queiras usar binário no futuro,
	// mas o loop principal abaixo está a usar JSON.
	func writeTelemetryBinary(w io.Writer, t Telemetry) error {
		// RoverID em 16 bytes
		var id [16]byte
		copy(id[:], []byte(t.RoverID))
		stateByte := encodeState(t.State)

		// buffer com tamanho previsivel: 29 bytes
		buf := make([]byte, 0, 16+1+4+4+4)

		// 16 bytes do ID
		buf = append(buf, id[:]...)
		buf = append(buf, stateByte)

		tmp := make([]byte, 4)

		binary.BigEndian.PutUint32(tmp, math.Float32bits(t.X))
		buf = append(buf, tmp...)

		binary.BigEndian.PutUint32(tmp, math.Float32bits(t.Y))
		buf = append(buf, tmp...)

		binary.BigEndian.PutUint32(tmp, math.Float32bits(t.Battery))
		buf = append(buf, tmp...)

		_, err := w.Write(buf)
		return err
	}

	func runTCPRover(roverID, server string) error {
		if roverID == "" {
			return fmt.Errorf("roverID obrigatorio (usa -id <RoverID>)")
		}

		conn, err := net.Dial("tcp", server)
		if err != nil {
			return fmt.Errorf("erro a ligar à Nave-Mae (%s): %w", server, err)
		}
		defer conn.Close()
		log.Printf("Rover %s ligado à Nave-Mae em %s", roverID, server)

		enc := json.NewEncoder(conn)

		for {
			// Atualiza a simulação da missão (movimento, bateria, etc)
			stepMission()

			// LEITURA SEGURA:
			// Em vez de ler as globais diretamente, usamos a função protegida por Mutex
			// que criámos no missionSim.go
			pX, pY, bat, st := GetTelemetryData()

			t := Telemetry{
				RoverID: roverID,
				X:       pX,
				Y:       pY,
				State:   st,
				Battery: bat,
			}

			if err := enc.Encode(&t); err != nil {
				log.Printf("erro a enviar telemetria: %v", err)
				return fmt.Errorf("erro a enviar telemetria: %w", err)
			}

			// log.Printf("TS enviado: rover=%s x=%.2f y=%.2f state=%s bat=%.1f%%",
			//	t.RoverID, t.X, t.Y, t.State, t.Battery)

			time.Sleep(intervaloTelemetria())
		}
	}