package main

import{
	"time"
	"math"
}

type MissionRuntime struct {
	missao PacketMissao
	start time.Time
}

var{
	currentMission *MissionRuntime

	posX float32 = 0
	posY float32 = 0
	battery float32 = 100
	state = "idle"
}

func SetMission(p PacketMissao){
	currentMission = &MissionRuntime{
		missao = p,
		start = time.Now(),
	}
	state = "em missao"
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
	// Sem missão → nada a fazer
	if currentMission == nil {
		if state == "" {
			state = "idle"
		}
		return
	}

	m := currentMission.Missao

	// Se a duracao ja passou, damos como concluida
	if m.Duracao > 0 {
		if time.Since(currentMission.Start) > time.Duration(m.Duracao)*time.Second {
			state = "concluida"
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

	dx := targetX - posX
	dy := targetY - posY
	dist := math.Hypot(dx, dy)

	// 2) Se ainda estamos longe do alvo, andar na direcao do centro
	if dist >= 0.1 {
		// velocidade base
		step := 0.5

		// ajustar “estilo” consoante TipoTarefa
		switch m.TipoTarefa {
		case 1: // coleta de amostras
			step = 0.3
		case 2: // captura de imagens
			step = 0.6
		case 3: // análise ambiental
			step = 0.25
		case 4: // 4ª tarefa (TBD)
			step = 0.5
		}

		posX += step * dx / dist
		posY += step * dy / dist

		// consumo de bateria por movimento
		battery -= 0.2
		if battery < 0 {
			battery = 0
		}

		state = "em_missao"
		return
	}

	// 3) Já estamos “dentro” da area -> comportamento parado mas a trabalhar
	switch m.TipoTarefa {
	case 1:
		state = "coleta_amostras"
	case 2:
		state = "captura_imagens"
	case 3:
		state = "analise_ambiental"
	case 4:
		state = "tarefa_extra"
	default:
		state = "em_missao"
	}

	// parado mas a gastar um bocadinho de bateria
	battery -= 0.05
	if battery < 0 {
		battery = 0
	}
}