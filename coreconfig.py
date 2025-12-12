import subprocess

def adicionar_rota(node_name, network, gateway, interface):
    
    command = f"vcmd -c {node_name} -- ip route add {network} via {gateway} dev {interface}"
    
    try:
        subprocess.run(command, shell=True, check=True)
    except subprocess.CalledProcessError:
        pass

def main():
    adicionar_rota("Nave-mae", "10.0.4.0/24", "10.0.7.1", "eth2")
    adicionar_rota("Nave-mae", "10.0.2.0/24", "10.0.0.1", "eth0")
    adicionar_rota("Nave-mae", "10.0.1.0/24", "10.0.0.1", "eth0")
    adicionar_rota("Nave-mae", "10.0.6.0/24", "10.0.5.1", "eth1")

if __name__ == "__main__":
    main()