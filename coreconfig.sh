#!/bin/bash
# Script de configuração de rotas estáticas para a Nave-Mãe

echo "Iniciando configuração de rotas estáticas..."

# Rotas para Satélite 1 (Gateway 10.0.0.1 em eth0):
ip route add 10.0.2.0/24 via 10.0.0.1 dev eth0
ip route add 10.0.1.0/24 via 10.0.0.1 dev eth0

# Rotas para Satélite 2 (Gateway 10.0.7.1 em eth2):
ip route add 10.0.4.0/24 via 10.0.7.1 dev eth2

# Rotas para Satélite 3 (Gateway 10.0.5.1 em eth1):
ip route add 10.0.6.0/24 via 10.0.5.1 dev eth1

echo "Configuração de rotas estáticas concluída."