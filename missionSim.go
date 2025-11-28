package main

import (
	"math"
	"sync"
	"time"
)

type MissionRuntime struct {
	missao PacketMissao
	start  time.Time
}

var (
	// Mutex para proteger o acesso concorrente (TCP lê, UDP escreve)
	mu sync.Mutex

	currentMission *MissionRuntime

	posX    float32 = 0
	posY    float32 = 0
	battery float32 = 100
	state   string  = "idle"
)

func SetMission(p PacketMissao) {
	mu.Lock()
	defer mu.Unlock()

	// CORREÇÃO: Usar chavetas {} e dois pontos :
	currentMission = &MissionRuntime{
		missao: p,
		start:  time.Now(),
	}
}

// Função para o TCP ler dados de forma segura
func GetTelemetryData() (float32, float32, float32, string) {
	mu.Lock()
	defer mu.Unlock()
	return posX, posY, battery, state
}

func centroDaArea(a Area) (float64, float64) {
	switch v := a.(type) {
	case *AreaRectangular:
		cx := float64((v.P1X + v.P2X) / 2)
		cy := float64((v.P1Y + v.P2Y) / 2)
		return cx, cy
	case *AreaCircular:
		return float64(v.CenterX), float64(v.CenterY)
	default:
		return 0, 0
	}
}

func stepMission() {
	mu.Lock()
	defer mu.Unlock()

	// Lógica para quando o rover NÃO tem missão (está idle ou a carregar)
	if currentMission == nil {
		// Se a bateria está criticamente baixa, entra em modo de carregamento de emergência
		if state == "low_battery" {
			// Carrega mais rápido em modo de emergência
			battery += 0.2
			if battery > 100 {
				battery = 100
			}
			// Quando atinge 20%, volta a estar 'idle' e pronto para missões
			if battery >= 20 {
				state = "idle"
			}
		} else { // Se não está em low_battery, está idle
			state = "idle"
			// Carrega lentamente enquanto está idle
			battery += 0.10
			if battery > 100 {
				battery = 100
			}
		}
		return
	}

	// CORREÇÃO: Aceder aos campos em minúsculo (missao, start)
	m := currentMission.missao

	// Se a duracao ja passou, damos como concluida
	if m.Duracao > 0 {
		if time.Since(currentMission.start) > time.Duration(m.Duracao)*time.Second {
			state = "idle"
			currentMission = nil
			return
		}
	}

	// Se bateria critica, aborta missao
	if battery <= 5 {
		state = "low_battery"
		currentMission = nil
		return
	}

	// 1) Obter o alvo com base na AreaMissao
	targetX, targetY := centroDaArea(m.AreaMissao)

	dx := float64(targetX) - float64(posX)
	dy := float64(targetY) - float64(posY)
	dist := math.Hypot(dx, dy)

	// 2) Se ainda estamos longe do alvo, andar na direcao do centro
	if dist >= 0.5 {
		// velocidade base
		step := 0.5

		// ajustar "estilo" consoante TipoTarefa
		switch m.TipoTarefa {
		case 1: // coleta de amostras
			step = 0.3
		case 2: // captura de imagens
			step = 0.6
		case 3: // análise ambiental
			step = 0.25
		default:
			step = 0.5
		}

		posX += float32(step * dx / dist)
		posY += float32(step * dy / dist)

		// consumo de bateria por movimento
		battery -= 0.18
		if battery < 0 {
			battery = 0
		}

		state = "em_missao"
		return
	}

	// 3) Já estamos "dentro" da area -> comportamento parado mas a trabalhar
	state = "em_missao"

	// parado mas a gastar um bocadinho de bateria
	battery -= 0.05
	if battery < 0 {
		battery = 0
	}
}