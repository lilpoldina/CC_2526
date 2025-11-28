# Nome do executável final
BINARY_NAME=navemae

# Lista de arquivos que compõem o SERVIDOR (Nave-Mãe)
SERVER_FILES=main.go missionLink.go globals.go nave-mae-tcp.go nave-mae-udp.go websocket.go udp-garantias.go

# Lista de arquivos que compõem o ROVER (Simulador)
# Nota: Incluímos missionLink.go aqui para ele ter acesso à struct PacketMissao
ROVER_FILES=roverMain.go rover-tcp.go rover-udp.go missionSim.go missionLink.go

ID ?= Rover1
# Define os IPs dos dois satélites (ou interfaces) da Nave-Mãe
SAT1 ?= 0.0.0.0
SAT2 ?= 127.0.0.1

SERVERS ?= $(SAT1),$(SAT2)

# ==========================================
# COMANDOS PRINCIPAIS
# ==========================================

# Comando padrão (se digitares apenas 'make')
all: build

# 1. Rodar a Nave-Mãe (Servidor)
run:
	@echo " Iniciando Nave-Mãe..."
	go run $(SERVER_FILES)

# 2. Rodar o Simulador de Rover (Cliente)
# Passa a lista de IPs (as portas são adicionadas pelo programa)
rover:
	@echo " Iniciando Rover $(ID)..."
	@echo " A procurar sinal em: $(SERVERS)"
	go run $(ROVER_FILES) -id $(ID) -servers "$(SERVERS)"

# 3. Compilar o executável da Nave-Mãe (cria um arquivo binário)
build:
	@echo " Compilando servidor..."
	go build -o $(BINARY_NAME) $(SERVER_FILES)
	@echo " Compilado com sucesso! Execute ./$(BINARY_NAME)"
	go build -id $(ID) -servers "$(SERVERS)"

# 4. Limpar arquivos temporários e binários
clean:
	@echo " Limpando..."
	go clean
	rm -f $(BINARY_NAME)
	rm -f rover_sim

# 5. Instalar dependências (caso uses go.mod)
deps:
	go mod tidy

# Ajuda
help:
	@echo "Comandos disponíveis:"
	@echo "  make run    - Roda o servidor (Nave-Mãe)"
	@echo "  make rover  - Roda um simulador de Rover"
	@echo "  make build  - Compila o servidor num executável"
	@echo "  make clean  - Remove arquivos compilados"