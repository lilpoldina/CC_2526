package main

import (
	"fmt"
	"net"
)

func main() {
	addr := net.UDPAddr{
		Port: 9999,
		IP:   net.ParseIP("0.0.0.0"),
	}

	conn, err := net.ListenUDP("udp", &addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("UDP server ready")

	buf := make([]byte, 1024)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Erro ao ler", err)
			continue
		}

		msg := string(buf[:n])
		fmt.Printf("Recebendo de  %s: %s\n", clientAddr.String(), msg)

		_, err = conn.WriteToUDP([]byte("pong"), clientAddr)
		if err != nil {
			fmt.Println("Erro ao mandar mensagem:", err)
		}
	}
}
