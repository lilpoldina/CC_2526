# ProjetoCC-G0
Abrir topologia tp2 no core.

1. Na Nave-Mãe (Configuração)
Abra o Terminal da Nave-Mãe.

Execute o script de rotas (ou execute os comandos diretamente) e inicie o executável:

Bash

# 1. Configurar rotas
chmod +x coreconfig.sh
./coreconfig.sh

# 2. Iniciar o processo da Nave-Mãe
./exenavemae

2. Nos Rovers (Cliente)
Abra o Terminal em cada Rover (RoverThis, RoverThat, RoverThere).

Execute o cliente, substituindo <ID> pelo identificador do Rover (e.g., R1, R2, R3) 

Bash

./exerover -id <ID> 

3. No Ground Control (Comando)
Abra o Terminal do Ground Control.

Execute o processo de controle de missões:

Bash

./exemissioncontrol