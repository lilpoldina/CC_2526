package shared

import (
	"time"
)

// TelemetryPacket é a estrutura usada pelo Rover para enviar os seus dados
// de telemetria de forma binária para a Nave-Mãe.
type TelemetryPacket struct {
	RoverID string
	X       float32
	Y       float32
	State   string
	Battery float32
}

// TelemetryDashboard é a estrutura usada pela Nave-Mãe para armazenar os dados
// e enviá-los como JSON para a interface web.
type TelemetryDashboard struct {
	RoverID string    `json:"rover_id"`
	X       float64   `json:"x"`
	Y       float64   `json:"y"`
	State   string    `json:"state"`
	Battery float64   `json:"battery"`
	Time    time.Time `json:"time"`
}
