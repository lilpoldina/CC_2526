package main

import (
	"log"
	"net"
	
	"ProjetoCC-G0/internal/nave-mae"
)

func main() {
	// 1. Inicia TCP em Background
	go navemae.StartTCPServer()

	// 2. Inicia Web Server em Background
	go navemae.StartHTTPServer()

	// 3. Inicia UDP e Menu
	udpAddr, _ := net.ResolveUDPAddr("udp", ":9999")
	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer udpConn.Close()

	log.Println("🚀 [UDP] Controlo de Missão na porta 9999")

	// Escuta pacotes UDP em background
	go navemae.StartUDPServer(udpConn)

	// Inicia o Menu na thread principal (bloqueia aqui)

	navemae.HandleUDPMenu(udpConn)
}	
