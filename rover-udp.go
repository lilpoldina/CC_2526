package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	// Endereço do servidor
	serverAddr, err := net.ResolveUDPAddr("udp", "10.0.7.10:9999")
	if err != nil {
		fmt.Println("Erro no endereço:", err)
		os.Exit(1)
	}

	// Cria o socket UDP do cliente
	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		fmt.Println("Erro ao criar  a ligação UDP:", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Enviar mensagem
	msg := []byte("ping")
	_, err = conn.Write(msg)
	if err != nil {
		fmt.Println("Erro ao enviar:", err)
		return
	}

	// Receber resposta
	buffer := make([]byte, 1024)
	n, _, err := conn.ReadFromUDP(buffer)
	if err != nil {
		fmt.Println("Erro ao receber:", err)
		return
	}

	fmt.Println("Resposta do servidor:", string(buffer[:n]))
}
