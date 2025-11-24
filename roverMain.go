package main

import{
	"log"
	"flag"
}

func main() {
    // flags comuns
    roverID    := flag.String("id", "", "identificador do rover (ex.: RoverThat)")

    // servidor TCP (telemetria)
    tcpServer  := flag.String("tcp-server", "10.0.7.10:9999", "endereco TCP da Nave-Mae para TS")

    // servidor UDP (missoes)
    udpServer  := flag.String("udp-server", "10.0.7.10:9999", "endereco UDP da Nave-Mae para missoes")

    flag.Parse()

    if *roverID == "" {
        log.Fatalf("roverID obrigatorio (usa -id <RoverID>)")
    }

    errCh := make(chan error, 2)

    // --- goroutine para RECEBER missoes via UDP ---
    go func() {
        errCh <- runUDPRover(*udpLocal, *udpServer)
    }()

    // --- goroutine para ENVIAR telemetria via TCP ---
    go func() {
        errCh <- runTCPRover(*roverID, *tcpServer)
    }()

    // se uma das goroutines morrer com erro, termina o programa
    if err := <-errCh; err != nil {
        log.Fatalf("rover terminou com erro: %v", err)
    }
}