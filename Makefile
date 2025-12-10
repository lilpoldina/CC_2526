# Nomes dos executáveis finais
SERVER_BINARY_NAME=exenavemae
ROVER_BINARY_NAME=exerover
CONTROL_BINARY_NAME=exemissioncontrol

# Caminhos para os pacotes principais (onde está o main.go de cada um)
SERVER_PKG=./cmd/nave-mae
ROVER_PKG=./cmd/rover
CONTROL_PKG=./cmd/mission-control
# Variáveis para configurar o rover
ID ?= Rover1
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
	@echo "🚀 Iniciando Nave-Mãe..."
	go run $(SERVER_PKG)

# 2. Rodar o Simulador de Rover (Cliente)
# Passa a lista de IPs (as portas são adicionadas pelo programa)
rover:
	@echo "🛰️  Iniciando Rover $(ID)..."
	@echo "📡 A procurar sinal em: $(SERVERS)"
	go run $(ROVER_PKG) -id $(ID) -servers "$(SERVERS)"

# 2. Rodar o Mission Control
control:
	@echo "🎮 Iniciando Mission Control..."
	go run $(CONTROL_PKG)

# 3. Compilar o executável da Nave-Mãe (cria um arquivo binário)
build:
	make build-server
	make build-rover
	make build-control

build-server:
	@echo "📦 Compilando Nave-Mãe (Servidor)..."
	go build -o $(SERVER_BINARY_NAME) $(SERVER_PKG)

build-rover:
	@echo "📦 Compilando Simulador de Rover..."
	go build -o $(ROVER_BINARY_NAME) $(ROVER_PKG)

build-control:
	@echo "📦 Compilando Mission Control..."
	go build -o $(CONTROL_BINARY_NAME) $(CONTROL_PKG)


# 4. Limpar arquivos temporários e binários
clean:
	@echo "🧹 Limpando..."
	go clean
	rm -f $(SERVER_BINARY_NAME)
	rm -f $(ROVER_BINARY_NAME)
	rm -f $(CONTROL_BINARY_NAME)		

# 5. Instalar dependências (caso uses go.mod)
deps:
	go mod tidy

# Ajuda
help:
	@echo "Comandos disponíveis:"
	@echo "  make run    - Roda o servidor (Nave-Mãe)"
	@echo "  make rover  - Roda um simulador de Rover (ex: make rover ID=RoverX)"
	@echo "  make build  - Compila o servidor e o rover em executáveis"
	@echo "  make build-server - Compila apenas o servidor"
	@echo "  make build-rover  - Compila apenas o rover"
	@echo "  make build-control - Compila apenas o mission control"
	@echo "  make clean  - Remove arquivos compilados"

# Declara alvos que não são ficheiros para que o make os execute sempre
.PHONY: all run rover build clean deps help