package main

import (
    "encoding/json"
    "flag"
    "io"
    "log"
    "net"
    "sync"
    "time"
)

type Telemetry struct {
    RoverID string  `json:"rover_id"`
    X       float64 `json:"x"`
    Y       float64 `json:"y"`
    State   string  `json:"state"`
    Battery float64 `json:"battery"`
    Time    time.Time `json:"time"` // preenchido na chegada
}

var (
    mu          sync.Mutex
    lastByRover = make(map[string]Telemetry)
)

func main() {
    listenAddr := flag.String("listen", "0.0.0.0:9999", "endereco de escuta TCP para TS")
    flag.Parse()

	// Cria o servidor TCP
    ln, err := net.Listen("tcp", *listenAddr)
    if err != nil {
        log.Fatalf("erro a fazer listen em %s: %v", *listenAddr, err)
    }
    log.Printf("Nave-Mae TS a escutar em %s", *listenAddr)

    for {
		// Loop que aceita rovers (cada rover = uma ligacao TCP diferente)
        conn, err := ln.Accept()
        if err != nil {
            log.Printf("erro em Accept: %v", err)
            continue
        }
        log.Printf("nova ligacao TS de %s", conn.RemoteAddr())

		// As ligacoes correm em paralelo numa goroutine
        go handleConnection(conn)
    }
}


// Trata 1 rover
func handleConnection(conn net.Conn) {
	defer conn.Close()

	// Decoder JSON que le diretamente do socket TCP.
	dec := json.NewDecoder(conn)

	for {
		var msg Telemetry

		// Le uma mensagem JSON completa do canal TCP.
		// Se o rover fechar -> EOF.
		if err := dec.Decode(&msg); err != nil {
			if err == io.EOF {
				log.Printf("Ligação fechada por %s", conn.RemoteAddr())
			} else {
				log.Printf("Erro ao decodificar de %s: %v", conn.RemoteAddr(), err)
			}
			return
		}

		// Guardamos o timestamp da rececao
		msg.Time = time.Now()

		// Guardamos o ultimo estado do rover no mapa global.
		// Temos de usar mutex porque multiplos rovers escrevem aqui ao mesmo tempo.
		mu.Lock()
		lastByRover[msg.RoverID] = msg
		mu.Unlock()

		log.Printf("TS recebido: rover=%s x=%.2f y=%.2f state=%s bat=%.1f%%",
			msg.RoverID, msg.X, msg.Y, msg.State, msg.Battery)
	}
}
