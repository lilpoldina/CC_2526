package rover

import (
	"fmt"
	"net"
	"time"
)


func timeout(conn *net.UDPConn, stateToCheck string, dataToSend []byte, RTO time.Duration) {
	
	// Tenta durante 20 segundos
	for i := 0; i < 20; i++ {
		time.Sleep(1 * time.Second)

		StateMutex.Lock()
		currentState := RoverState
		StateMutex.Unlock()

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
