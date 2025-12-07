package rover

import (
	"fmt"
	"net"
	"sync"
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

func endedConnection(data []byte) bool {
	if string(data) == "END" {
		fmt.Println("Conexão terminada pela Nave-Mãe.")
		return true
	}
	return false
}

func avisoQueueCheia(conn *net.UDPConn) {
	_, err := conn.Write([]byte("FULL"))
	if err != nil {
		fmt.Println("[Erro] Falha ao enviar aviso de fila cheia:", err)
	} else {
		fmt.Println("[Sucesso] Aviso de fila cheia enviado para a Nave-Mãe.")
	}
}

func avisoQueueDisponivel(conn *net.UDPConn) {
	_, err := conn.Write([]byte("SPACE"))
	if err != nil {
		fmt.Println("[Erro] Falha ao enviar aviso de fila disponível:", err)
	} else {
		fmt.Println("[Sucesso] Aviso de fila disponível enviado para a Nave-Mãe.")
	}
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
	acabou := false
	primeiroLoop := true
	var lmissoes sync.Mutex
	cond := sync.NewCond(&lmissoes)

	queue := make(chan shared.PacketMissao, 10)

	for {

		// recebe resposta
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return fmt.Errorf("erro a ler UDP: %w", err)
		}
		fmt.Printf("BYTES RECEBIDOS (%d): %v\n", n, buf[:n])
		// 1. Criar uma variável vazia para receber os dados
		var missao shared.PacketMissao

		/*if(acabou.endedConnection(buf[:n])){
			break
		}*/

		// 2. Chamar o Unpack sobre essa variável
		// Passamos apenas os bytes válidos (buf[:n])
		err = missao.Unpack(buf[:n])

		if err != nil {
			fmt.Println("Erro ao desempacotar:", err)
			continue
		}

		// 3. Sucesso! Pode imprimir a struct
		// %+v imprime o nome dos campos e os valores
		fmt.Printf("Missão Recebida: %+v\n", missao)

		_, err = conn.Write([]byte("ACK"))

		if err != nil {
			fmt.Println("[Erro] Falha ao enviar ACK:", err)
		} else {
			fmt.Println("[Sucesso] ACK enviado para a Nave-Mãe.")
		}

		lmissoes.Lock()
		if len(queue) == cap(queue) {
			avisoQueueCheia(conn)
			lmissoes.Unlock()
			queue <- missao // bloqueia se cheio; NÃO PERDE MISSÃO
		} else {
			queue <- missao
			lmissoes.Unlock()
			cond.Signal()
		}

		fmt.Println("MISSÃO RECEBIDA")

		if primeiroLoop {
			go func() {
				for !acabou{
					lmissoes.Lock()
					if len(queue) == 0 {
						cond.Wait()
					}
					missao := <-queue
					if len(queue) < cap(queue){
						avisoQueueDisponivel(conn)
					}
					r.SetMission(missao)
				}
				}()
				primeiroLoop = false
		}
	}
}
