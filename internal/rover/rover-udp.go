package rover

import (
	"fmt"
	"net"

	"ProjetoCC-G0/pkg/shared"
)

// =====================================================
// FUNÇÃO APARTE: faz o Three-Way Handshake
// =====================================================
func doHandshake(conn *net.UDPConn) error {
	buf := make([]byte, 1024)

	// 1) Envia PPR
	fmt.Println("-> Enviando PPR...")
	_, err := conn.Write([]byte("PPR"))
	if err != nil {
		return fmt.Errorf("erro ao enviar PPR: %v", err)
	}

	// 2) Espera ACK-PPR
	n, _, err := conn.ReadFromUDP(buf)
	if err != nil {
		return fmt.Errorf("erro ao receber ACK-PPR: %v", err)
	}

	resp := string(buf[:n])
	fmt.Println("<- Recebido:", resp)

	if resp != "ACK" {
		return fmt.Errorf("handshake inválido: servidor respondeu %q", resp)
	}

	// 3) Envia ACK final
	fmt.Println("-> Enviando ACK final...")
	_, err = conn.Write([]byte("ACK"))
	if err != nil {
		return fmt.Errorf("erro ao enviar ACK final: %v", err)
	}

	fmt.Println("Á espera de receber missão!")
	return nil
}

func RunUDPRover(r *Rover, server string) error {
	serverAddr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		return fmt.Errorf("erro no endereço (%s) : %w", server, err)
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		return fmt.Errorf("erro ao criar ligação UDP: %w", err)
	}
	defer conn.Close()

	// Executa o handshake
	if err := doHandshake(conn); err != nil {
		return fmt.Errorf("handshake falhou: %w", err)
	}

	// Loop normal do cliente após handshake
	buf := make([]byte, 40960)
	for {

		// recebe resposta
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return fmt.Errorf("erro a ler UDP: %w", err)
		}
		fmt.Printf("BYTES RECEBIDOS (%d): %v\n", n, buf[:n])
		// 1. Criar uma variável vazia para receber os dados
		var missao shared.PacketMissao

		// 2. Chamar o Unpack sobre essa variável
		// Passamos apenas os bytes válidos (buf[:n])
		err = missao.Unpack(buf[:n])

		if err != nil {
			fmt.Println("Erro ao desempacotar:", err)
			continue
		}

		r.SetMission(missao) //comeca a simulacao

		// 3. Sucesso! Pode imprimir a struct
		// %+v imprime o nome dos campos e os valores
		fmt.Printf("Missão Recebida: %+v\n", missao)

		_, err = conn.Write([]byte("ACK"))

		if err != nil {
			fmt.Println("[Erro] Falha ao enviar ACK:", err)
		} else {
			fmt.Println("[Sucesso] ACK enviado para a Nave-Mãe.")
		}
	}
}
