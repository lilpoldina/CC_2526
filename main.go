package main

import (
	"log"
	"net"
)

func main() {
	// 1. Inicia TCP em Background
	go StartTCPServer()

	// 2. Inicia Web Server em Background
	go StartHTTPServer()

	// 3. Inicia UDP e Menu
	udpAddr, _ := net.ResolveUDPAddr("udp", ":9999")
	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer udpConn.Close()

	log.Println("🚀 [UDP] Controlo de Missão na porta 9999")

	// Escuta pacotes UDP em background
	go StartUDPServer(udpConn)

	// Inicia o Menu na thread principal (bloqueia aqui)

	HandleUDPMenu(udpConn)
}	
