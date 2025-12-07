package rover

import (
	"fmt"
	"net"
	"time"
)

// Nota: As variáveis RoverState e StateMutex foram removidas daqui
// porque já estão declaradas no rover-udp.go (mesmo package).

// A função timeout monitoriza o estado global e reenvia o pacote se necessário
func timeout(conn *net.UDPConn, stateToCheck string, dataToSend []byte) {
	
	// Tenta durante 20 segundos
	for i := 0; i < 20; i++ {
		time.Sleep(1 * time.Second)

		StateMutex.Lock()
		currentState := RoverState
		StateMutex.Unlock()

		// CORREÇÃO CRÍTICA AQUI:
		// Se o estado ATUAL for igual ao estado QUE QUEREMOS (stateToCheck),
		// significa que recebemos a resposta (Sucesso). Então paramos (return).
		if currentState == stateToCheck {
			return
		}

		// Se ainda NÃO estamos no estado desejado, reenviamos
		fmt.Printf("[Timeout] Ainda à espera do estado '%s' (Atual: '%s'). Reenviando...\n", stateToCheck, currentState)
		
		_, err := conn.Write(dataToSend)
		if err != nil {
			fmt.Printf("Erro ao reenviar no timeout: %v\n", err)
		}
	}

	fmt.Println("\n[Timeout Fatal] O servidor não respondeu após várias tentativas.")
}
