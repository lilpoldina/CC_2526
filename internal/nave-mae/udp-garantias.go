package navemae

import (
	"fmt"
	"net"
	"time"
)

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
		case "M_SENDING":
            sess.Mutex.Lock()
            count := len(sess.SegmentosWaitingAck)
            
            if count > 0 {
                fmt.Printf("\n[Timeout] Reenviando %d segmentos perdidos...\n", count)
                // Percorre o mapa e reenvia o que falta
                for _, pkt := range sess.SegmentosWaitingAck {
                    conn.WriteToUDP(pkt, sess.Addr)
                    time.Sleep(2 * time.Millisecond)
                }
            }
            sess.Mutex.Unlock()
        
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
		
		case "M_SENDING":
			// Missão falhou. Não desconectamos, apenas revertemos estado.
			sess.State = "ESTABLISHED"
			sess.LastMsg = nil
			fmt.Printf("[!] Envio de missão cancelado (sem ACK).\n> ")
	}
}