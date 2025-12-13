# ProjetoCC-G0

## Abrir a topologia no CORE
Abra a topologia `tp2` no CORE antes de iniciar os processos.

## Nave-Mãe (Configuração)
Abra o terminal da Nave-Mãe.

### Configurar rotas
Execute o script de rotas (ou os comandos diretamente):

```bash
chmod +x coreconfig.sh
./coreconfig.sh
```

### Iniciar o processo da Nave-Mãe
```bash
./exenavemae
```

## Rovers (Cliente)
Abra um terminal em cada Rover:
- RoverThis
- RoverThat
- RoverThere

Execute o cliente, substituindo pelo identificador do Rover (ex.: R1, R2, R3):

```bash
./exerover -id
```

## Ground Control (Comando)
Abra o terminal do Ground Control.

Execute o processo de controle de missões:

```bash
./exemissioncontrol
```

## Ordem de execução recomendada
1. Configurar rotas na Nave-Mãe
2. Iniciar o processo da Nave-Mãe
3. Iniciar os Rovers
4. Iniciar o Ground Control
