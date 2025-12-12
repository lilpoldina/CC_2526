package rover

import (
	"bytes"
	"math"
	"sync"
	"time"
	"math/rand"
	"ProjetoCC-G0/pkg/shared"
	"encoding/binary"
)

type MissionRuntime struct {
	missao          shared.PacketMissao
	start           time.Time
	AccumulatedWork time.Duration
}

// Rover contém todo o estado de uma instância de um rover.
type Rover struct {
	mu             sync.Mutex
	currentMission *MissionRuntime
	PosX           float32
	PosY           float32
	Battery        float32
	State          string
}

// NewRover cria uma nova instância de Rover com valores padrão.
func NewRover() *Rover {
	return &Rover{
		PosX:    0,
		PosY:    0,
		Battery: 100,
		State:   "idle",
	}
}

func (r *Rover) SetMission(p shared.PacketMissao) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.currentMission = &MissionRuntime{
		missao: p,
		start:  time.Now(),
	}
}

// funcao para o TCP ler dados de forma segura
func (r *Rover) GetTelemetryData() (float32, float32, float32, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.PosX, r.PosY, r.Battery, r.State
}

// devolve o centro de uma area, a ser usado como destino
func centroDaArea(a shared.Area) (float64, float64) {
	switch v := a.(type) {
	case *shared.AreaRectangular:
		cx := float64((v.P1X + v.P2X) / 2)
		cy := float64((v.P1Y + v.P2Y) / 2)
		return cx, cy
	case *shared.AreaCircular:
		return float64(v.CenterX), float64(v.CenterY)
	default:
		return 0, 0
	}
}

// dentroDaArea foi movida para o missionlink sob a forma de uma funçao na interface area

func (r *Rover) StepMission() {
	r.mu.Lock()
	defer r.mu.Unlock()

	// logica para quando o rover nao tem missão
	if r.currentMission == nil {
		// se a bateria esta criticamente baixa, entra em modo de carregamento de emergencia
		if r.State == "low_battery" {
			// carrega mais rapido em modo de emergencia
			r.Battery += 0.2
			// quando atinge 20%, volta a estar idle e pronto para missoes
			if r.Battery >= 20 {
				r.State = "idle"
			}
		} else { // se nao está em low_battery, está idle
			r.State = "idle"
			// carrega lentamente enquanto está idle
			r.Battery += 0.10
			if r.Battery > 100 {
				r.Battery = 100
			}
		}
		return
	}

	m := r.currentMission.missao

	// se bateria critica, aborta missao
	if r.Battery <= 5 {
		r.State = "low_battery"
		r.currentMission = nil
		return
	}

	// pbter o alvo com base na AreaMissao
	targetX, targetY := centroDaArea(m.AreaMissao)

	dx := float64(targetX) - float64(r.PosX)
	dy := float64(targetY) - float64(r.PosY)
	dist := math.Hypot(dx, dy)

	// se ainda estamos longe do alvo, andar na direcao do centro
	if dist >= 0.5 {
		// velocidade base
		step := 0.5

		// dx/dist e dy/dist formam um vetor na direcao do alvo.
		// multiplicar este vetor pelo step dá-nos o vetor de movimento para este ciclo.
		r.PosX += float32(step * dx / dist)
		r.PosY += float32(step * dy / dist)

		// consumo de bateria por movimento
		r.Battery -= 0.18
		if r.Battery < 0 {
			r.Battery = 0
		}

		r.State = "em_missao"
		return
	} else {
		r.PosX = float32(targetX)
		r.PosY = float32(targetX)

		r.Battery -= 0.08
		if r.Battery < 0 {
			r.Battery = 0
		}

		r.State = "em_missao"
	}

	//ja estamos "dentro" da area -> comportamento parado mas a trabalhar
	r.State = "em_missao"

	// Incrementa o tempo de trabalho efetivo (assumindo step de ~1s)
	r.currentMission.AccumulatedWork += 1 * time.Second

	// Verifica se a missão terminou com base no trabalho realizado
	if m.Duracao > 0 && r.currentMission.AccumulatedWork >= time.Duration(m.Duracao)*time.Second {
		r.State = "idle"
		r.currentMission = nil
		return
	}

	// consumo de bateria parado, mas a executar a tarefa
	switch m.TipoTarefa {
	case 1: // coleta de amostras (consumo moderado)
		r.Battery -= 0.10
	case 2: // captura de imagens (maior consumo)
		r.Battery -= 0.15
	case 3: // análise ambiental (menor consumo)
		r.Battery -= 0.08
	default: // consumo base
		r.Battery -= 0.05
	}

	if r.Battery < 0 {
		r.Battery = 0
	}
}

func (r *Rover) GenerateSampleData() []byte {
	minerais := []string{"Ferro", "Silicio", "Titanio", "Gelo", "Regolito", "Basalto"}
	
	// Escolhe um mineral aleatório
	tipo := minerais[rand.Intn(len(minerais))]
	
	// Gera um peso aleatório entre 0.1kg e 5.0kg
	peso := 0.1 + rand.Float32() * 4.9

	buf := new(bytes.Buffer)
	
	// 1. Escreve o tamanho da string (necessário para o Unpack saber ler)
	binary.Write(buf, binary.LittleEndian, int32(len(tipo)))
	
	// 2. Escreve a string em bytes
	buf.WriteString(tipo)
	
	// 3. Escreve o peso
	binary.Write(buf, binary.LittleEndian, peso)

	return buf.Bytes()
}



func (r *Rover) GenerateImageData() []byte {
	// ID único (baseado no timestamp nano para variar)
	idFoto := int32(time.Now().UnixNano() % 10000)
	
	// Tamanho simulado da imagem (ex: 100kb a 500kb)
	tamanho := int32(rand.Intn(4096) + 1024)

	buf := new(bytes.Buffer)
	binary.Write(buf, binary.LittleEndian, idFoto)
	binary.Write(buf, binary.LittleEndian, tamanho)
	
	// Simula header JPEG (Start of Image) e alguns dados lixo
	buf.Write([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46}) 
	
	return buf.Bytes()
}

// GenerateEnvData cria os dados binários para Missão 3 (Ambiente)
// Formato: [Temperatura(float32)][Radiacao(float32)]
func (r *Rover) GenerateEnvData() []byte {
	// CORREÇÃO: Mudei de float64 para float32
	var baseTemp float32 = -60.0 
	
	variacao := (rand.Float32() * 10.0) - (r.PosY * 0.1) 
	temperatura := baseTemp + variacao

	// Radiação aleatória
	radiacao := rand.Float32() * 100.0 

	buf := new(bytes.Buffer)
	binary.Write(buf, binary.LittleEndian, temperatura)
	binary.Write(buf, binary.LittleEndian, radiacao)
	
	return buf.Bytes()
}

func (r *Rover) GenerateMissionData() ([]byte, string) {
	if r.currentMission == nil {
		return []byte{}, "Sem missão"
	}

	switch r.currentMission.missao.TipoTarefa {
	case 1:
		return r.GenerateSampleData(), "Amostra Coletada"
	case 2:
		return r.GenerateImageData(), "Imagem Capturada"
	case 3:
		return r.GenerateEnvData(), "Dados Ambientais"
	default:
		return []byte{}, "Dados Genéricos"
	}
}
