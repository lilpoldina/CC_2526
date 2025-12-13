package navemae

import (
	"fmt"
	"net"
	"time"
)

func timeout(sess *Session, conn *net.UDPConn, state string) {
	
	rtoBase := sess.RTOBase
	if rtoBase == 0 {
		rtoBase = 1 * time.Second 
	}
	
	currentRTO := rtoBase
	maxAttempts := 10

	for i := 0; i < maxAttempts; i++ {
		
		time.Sleep(currentRTO)

		UDPMutex.Lock()
		currentState := sess.State
		UDPMutex.Unlock()

		if currentState != state {
			return 
		}
		
		fmt.Printf("[Timeout %s] RTO: %v. Tentativa %d/%d.\n", state, currentRTO, i+1, maxAttempts)
		
		

		switch state {
		case "NEW": 
			resp, _ := makeTextPacket("ACK")
			conn.WriteToUDP(resp, sess.Addr)
			
		case "CLOSING":
			// Reenvia ACK de fecho
			resp, _ := makeTextPacket("ACK")
			conn.WriteToUDP(resp, sess.Addr)
			
		case "M_SENDING":
            sess.Mutex.Lock()
            count := len(sess.SegmentosWaitingAck)
            
            if count > 0 {
                fmt.Printf("\n[Timeout M_SENDING] Reenviando %d segmentos perdidos...\n", count)
                // Percorre o mapa e reenvia o que falta
                for _, pkt := range sess.SegmentosWaitingAck {
                    conn.WriteToUDP(pkt, sess.Addr)
                    // Pausa menor para floodar os segmentos rapidamente
                    time.Sleep(2 * time.Millisecond) 
                }
            }
            sess.Mutex.Unlock()
       
		}
	}
	
	fmt.Printf("\n[Timeout Fatal] Cliente %s falhou no estado '%s'.\n> ", sess.Addr, state)

	// Validação final e limpeza
	UDPMutex.Lock()
	defer UDPMutex.Unlock()

	// Se o estado mudou no último segundo, abortamos (verificação redundante)
	if sess.State != state {
		return 
	}

	switch state {
		case "NEW", "CLOSING":
			// Limpeza de conexões mortas
    	    delete(UDPSessions, sess.Addr.String()) 
    	    fmt.Printf("[!] Sessão removida por inatividade.\n> ")
		
		case "M_SENDING":
			// Missão falhou. Não desconectamos, apenas revertemos estado.
			sess.State = "ESTABLISHED"
			sess.LastMsg = nil
			fmt.Printf("[!] Envio de missão cancelado (sem ACK).\n> ")
	}
}