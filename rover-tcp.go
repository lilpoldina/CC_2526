package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "net"
    "os"
    "time"
)

type Telemetry struct {
    RoverID string  `json:"rover_id"`
    X       float64 `json:"x"`
    Y       float64 `json:"y"`
    State   string  `json:"state"`
    Battery float64 `json:"battery"`
}

func intervaloTelemetria() time.Duration {
	// TODO: substituir por logica da missao (fora da competencia do TS)
	return 2 * time.Second
}

func main() {
	// flags: id do rover e endereco da Nave-Mae
    roverID := flag.String("id", "", "identificador do rover (ex.: RoverThat)")
    server := flag.String("server", "10.0.7.10:9999", "endereco TCP da Nave-Mae para TS")
    flag.Parse()

    if *roverID == "" {
        fmt.Fprintf(os.Stderr, "Uso: %s -id <RoverID> [-server 10.0.0.10:5000]\n", os.Args[0])
        os.Exit(1)
    }

	// Abre o socket TCP
	conn, err := net.Dial("tcp", *server)
    if err != nil {
        log.Fatalf("erro a ligar à Nave-Mae (%s): %v", *server, err)
    }
	defer conn.Close()
    log.Printf("Rover %s ligado à Nave-Mae em %s", *roverID, *server)

	enc := json.NewEncoder(conn)

	for {
		stepMission()

		t := Telemetry{
			RoverID: *roverID,
			X:       posX,
			Y:       posY,
			State:   state,
			Battery: battery,
		}

		if err := enc.Encode(&t); err != nil {
			log.Printf("erro a enviar telemetria: %v", err)
			return
		}

		log.Printf("TS enviado: rover=%s x=%.2f y=%.2f state=%s bat=%.1f%%",
			t.RoverID, t.X, t.Y, t.State, t.Battery)


		time.Sleep(intervaloTelemetria())
	}

}