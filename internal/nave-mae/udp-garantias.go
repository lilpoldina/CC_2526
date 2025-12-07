package navemae

import (
	"fmt"
	"net"
	"time"
)

// A função timeout deve estar no package main para ver as variáveis globais
func timeout(sess *Session, conn *net.UDPConn, state string) {
	
	for i := 0; i < 20; i++ {
		time.Sleep(1 * time.Second)

		UDPMutex.Lock()
		currentState := sess.State
		UDPMutex.Unlock()

		if currentState != state {
			return
		}
		switch state{
		case "PPR_RECEIVED":
			conn.WriteToUDP([]byte("ACK"), sess.Addr)
		case "CLOSING":
			conn.WriteToUDP([]byte("ACK"), sess.Addr)
		case "M_SENT":
			UDPMutex.Lock()
			if sess.LastMsg != nil {
     			conn.WriteToUDP(sess.LastMsg, sess.Addr)
    		}
			UDPMutex.Unlock()
		case "REP":
			// Nada
		}
	}

	fmt.Printf("\nTimeout: Cliente %s não respondeu ao ACK.\n> ", sess.Addr)

	// Validação final e limpeza
	UDPMutex.Lock()
	defer UDPMutex.Unlock()

	// Se o estado mudou no último segundo, abortamos
	if sess.State != state {
		return 
	}

	switch state {
		case "CLOSING", "PPR_RECEIVED":
			// Limpeza de conexões mortas
    	    delete(UDPSessions, sess.Addr.String()) 
    	    fmt.Printf("[!] Sessão removida por inatividade.\n> ")
		
		case "M_SENT":
			// Missão falhou. Não desconectamos, apenas revertemos estado.
			sess.State = "ESTABLISHED"
			sess.LastMsg = nil
			fmt.Printf("[!] Envio de missão cancelado (sem ACK).\n> ")
	}
}