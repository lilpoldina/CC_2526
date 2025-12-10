package rover

import (
	"net"
	"math"
	"sync"
	"time"

	"ProjetoCC-G0/pkg/shared"
)

type MissionRuntime struct {
	missao shared.PacketMissao
	start  time.Time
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

func (r *Rover) SetMission(p shared.PacketMissao,conn *net.UDPConn) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.currentMission = &MissionRuntime{
		missao: p,
		start:  time.Now(),
	}

	shared.SendReports(p, conn)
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

/*func dentroDaArea(a shared.Area, x, y float32, tipoArea int) bool {
	switch tipoArea {
	case 0: // rectangular
		return (x >= a.P1X && x <= a.P2X) && (y >= a.P1Y && y <= a.P2Y)
	case 1: // circular
		return (a.CenterX - x)**2 + (a.CenterY - y)**2 <= (a.Raio) **2
	default:
		return false
	}
}*/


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

	// se a duracao ja passou, damos como concluida
	if m.Duracao > 0 {
		if time.Since(r.currentMission.start) > time.Duration(m.Duracao)*time.Second {
			r.State = "idle"
			r.currentMission = nil
			return
		}
	}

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
	}

	//ja estamos "dentro" da area -> comportamento parado mas a trabalhar
	r.State = "em_missao"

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