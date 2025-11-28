package main

import (
	"encoding/json"
	"log"
	"net"
	"time"
)

func StartTCPServer() {
	addr := "0.0.0.0:9998"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Erro TCP: %v", err)
	}
	log.Printf(" Recebendo telemetria em %s", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("Erro TCP Accept:", err)
			continue
		}
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	dec := json.NewDecoder(conn)

	for {
		var msg Telemetry
		if err := dec.Decode(&msg); err != nil {
			return // Cliente desconectou
		}

		msg.Time = time.Now()

		GlobalMutex.Lock()
		RoverTelemetry[msg.RoverID] = msg
		GlobalMutex.Unlock()
	}
}
