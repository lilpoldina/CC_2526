	package rover

	import (
		"encoding/binary"
		"fmt"
		"log"
		"math"
		"net"
		"time"

		"ProjetoCC-G0/pkg/shared"
	)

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

	func RunTCPRover(r *Rover, roverID, server string) error {
		if roverID == "" {
			return fmt.Errorf("roverID obrigatorio (usa -id <RoverID>)")
		}

		conn, err := net.Dial("tcp", server)
		if err != nil {
			return fmt.Errorf("erro a ligar à Nave-Mae (%s): %w", server, err)
		}
		defer conn.Close()
		log.Printf("Rover %s ligado à Nave-Mae em %s", roverID, server)

		for {
			// Atualiza a simulação da missão (movimento, bateria, etc)
			r.StepMission()

			// LEITURA SEGURA:
			// Agora chamamos o método GetTelemetryData no nosso objeto rover.
			pX, pY, bat, st := r.GetTelemetryData()

			t := shared.TelemetryPacket{
				RoverID: roverID,
				X:       pX,
				Y:       pY,
				State:   st,
				Battery: bat,
			}

			// --- Lógica para empacotar e enviar os dados binários ---
			var id [16]byte
			copy(id[:], []byte(t.RoverID))
			stateByte := encodeState(t.State)

			buf := make([]byte, 0, 29) // 16(id) + 1(state) + 4(x) + 4(y) + 4(bat)
			buf = append(buf, id[:]...)
			buf = append(buf, stateByte)

			tmp := make([]byte, 4)
			binary.BigEndian.PutUint32(tmp, math.Float32bits(t.X))
			buf = append(buf, tmp...)
			binary.BigEndian.PutUint32(tmp, math.Float32bits(t.Y))
			buf = append(buf, tmp...)
			binary.BigEndian.PutUint32(tmp, math.Float32bits(t.Battery))
			buf = append(buf, tmp...)

			if _, err := conn.Write(buf); err != nil {
				return fmt.Errorf("erro a enviar telemetria binária: %w", err)
			}

			// log.Printf("TS enviado: rover=%s x=%.2f y=%.2f state=%s bat=%.1f%%",
			//	t.RoverID, t.X, t.Y, t.State, t.Battery)

			time.Sleep(intervaloTelemetria())
		}
	}