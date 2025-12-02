package main

import (
	"log"
	"net"
	
	"ProjetoCC-G0/internal/nave-mae"
)

func main() {
	// inicia TCP em background
	go navemae.StartTCPServer()

	// inicia Web Server em background
	go navemae.StartHTTPServer()

	// inicia UDP e o menu
	udpAddr, _ := net.ResolveUDPAddr("udp", ":9999")
	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer udpConn.Close()

	log.Println("🚀 [UDP] Controlo de Missão na porta 9999")

	// escuta pacotes UDP em background
	go navemae.StartUDPServer(udpConn)

	// inicia o menu na thread principal (bloqueia aqui)

	navemae.HandleUDPMenu(udpConn)
}	
