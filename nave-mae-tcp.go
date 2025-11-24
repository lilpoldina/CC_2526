package main

import (
    "encoding/binary"
    "flag"
    "io"
    "log"
    "net"
    "sync"
    "time"
    "math"
)

type Telemetry struct {
    RoverID string 
    X       float64 
    Y       float64 
    State   string  
    Battery float64 
    Time    time.Time  // preenchido na chegada
}

var (
    mu          sync.Mutex
    lastByRover = make(map[string]Telemetry)
)

func decodeState(b byte) string {
    switch b {
    case 0:
        return "idle"
    case 1:
        return "em_missao"
    case 2:
        return "low_battery"
    default:
        return "UNKNOWN"
    }
}

func readTelemetryBinary(r io.Reader) (Telemetry, error) {
    var t Telemetry
    buf := make([]byte, 29)

    if _, err := io.ReadFull(r, buf); err != nil {
        return t, err
    }

    idBytes := buf[0:16]
    stateByte := buf[16]
    xBytes := buf[17:21]
    yBytes := buf[21:25]
    batBytes := buf[25:29]

    t.RoverID = string(idBytes)
    // opcional: strings.TrimRight(t.RoverID, "\x00")

    t.State = decodeState(stateByte)
    t.X = math.Float32frombits(binary.BigEndian.Uint32(xBytes))
    t.Y = math.Float32frombits(binary.BigEndian.Uint32(yBytes))
    t.Battery = math.Float32frombits(binary.BigEndian.Uint32(batBytes))

    return t, nil
}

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

    remote := conn.RemoteAddr().String()
    log.Printf("Rover ligado por TCP: %s", remote)

    for {
        msg, err := readTelemetryBinary(conn)
        if err == io.EOF {
            log.Printf("Ligação terminada pelo rover (%s)", remote)
            return
        }
        if err != nil {
            log.Printf("Erro ao ler telemetria do rover (%s): %v", remote, err)
            return
        }

        // timestamp da receção
        msg.Time = time.Now()

        // guardar telemetria no mapa
        mu.Lock()
        lastByRover[msg.RoverID] = msg
        mu.Unlock()

        // log da telemetria recebida
        log.Printf("TS recebido: rover=%s x=%.2f y=%.2f state=%s bat=%.1f%%",
            msg.RoverID, msg.X, msg.Y, msg.State, msg.Battery)
    }
}
