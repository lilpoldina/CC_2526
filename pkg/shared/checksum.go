package shared

func InternetChecksum(data []byte) uint16 {
	sum := 0 // Usamos int para caber a soma sem perder o transbordo

	// 1. Soma de pares de bytes (16 bits por vez)
	for i := 0; i < len(data)-1; i += 2 {
		
		word16 := int(data[i+1])<<8 | int(data[i])
		sum += word16
	}

	// 2. Se o tamanho for ímpar, soma o último byte sozinho
	if len(data)%2 == 1 {
		sum += int(data[len(data)-1])
	}
	

	for (sum >> 16) > 0 {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}

	// 4. Complemento de Um (Inverte os bits)
	return ^uint16(sum)
}

// CheckPacketIntegrity verifica se um pacote recebido é válido.
// Assume que os últimos 2 bytes são o checksum (Little Endian).
func CheckPacketIntegrity(data []byte) bool {
	if len(data) < 2 {
		return false // Pacote muito pequeno para ter checksum
	}

	n := len(data)
	// Separa o conteúdo útil (payload) do checksum anexado
	payload := data[:n-2]
	checksumBytes := data[n-2:]

	// Reconstrói o checksum original (uint16) a partir dos 2 bytes finais.
	// Seguindo a lógica Little Endian da função de soma: [Low, High]
	receivedChecksum := uint16(checksumBytes[1])<<8 | uint16(checksumBytes[0])

	// Calcula o checksum do payload e compara
	calculated := InternetChecksum(payload)

	return calculated == receivedChecksum
}