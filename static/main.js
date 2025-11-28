const telemetryContainer = document.getElementById('telemetry-container');
const reportList = document.getElementById('report-list');
const connStatus = document.getElementById('connection-status');


const evtSource = new EventSource('/events');


evtSource.onopen = () => {
    connStatus.innerText = "🟢 Conectado (Recebendo Stream)";
    connStatus.style.color = "#238636";
};


evtSource.onmessage = (event) => {
    try {
        const data = JSON.parse(event.data);
        renderTelemetry(data.telemetry);
        renderReports(data.reports);
    } 
    catch (e) {
        console.error("Erro ao processar dados:", e);
    }
};


evtSource.onerror = () => {
    connStatus.innerText = "🔴 Desconectado (Tentando reconectar...)";
    connStatus.style.color = "#da3633";
};


function renderTelemetry(telemetryMap) {
    telemetryContainer.innerHTML = '';
    const rovers = Object.values(telemetryMap);


    if (rovers.length === 0) {
        telemetryContainer.innerHTML = '<p style="text-align:center; color:#484f58;">Nenhum rover ativo.</p>';
    return;
}


rovers.sort((a, b) => a.rover_id.localeCompare(b.rover_id));


rovers.forEach(rover => {
    const isLowBat = rover.battery < 20;
    const color = isLowBat ? '#da3633' : '#3fb950';


    const card = document.createElement('div');
    card.className = `rover-card ${isLowBat ? 'danger' : ''}`;
    card.innerHTML = `
    <div class="rover-header">
        <span>${rover.rover_id}</span>
    <span style="color:${color}">🔋 ${rover.battery.toFixed(1)}%</span>
</div>
    <div class="rover-stats">
    <div class="stat-row"><span>Estado:</span><span style="color:#fff">${rover.state}</span></div>
    <div class="stat-row"><span>Posição (X,Y):</span><span>${rover.x.toFixed(2)}, ${rover.y.toFixed(2)}</span></div>
    <div class="stat-row"><span>Último Sinal:</span><span>${new Date(rover.time).toLocaleTimeString()}</span></div>
</div>`;


    telemetryContainer.appendChild(card);
});
}


function renderReports(reportsArray) {
    reportList.innerHTML = '';


if (!reportsArray || reportsArray.length === 0) {
    reportList.innerHTML = '<p style="text-align:center; color:#484f58;">Nenhum report recebido.</p>';
    return;
}


reportsArray.forEach(rep => {
    const item = document.createElement('div');
    item.className = 'log-entry';
    item.innerHTML = `
    <div class="log-meta">IP: ${rep.rover_ip}</div>
    <div class="log-msg">${rep.message}</div>
    <div class="log-time">${new Date(rep.time).toLocaleTimeString()}</div>`;
    reportList.appendChild(item);
});
}