// Netria Dashboard Application
let devicesData = [];
let clientsData = [];
let trafficData = [];

// Initialize app when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    initializeTabs();
    loadAllData();
    
    // Auto-refresh every 30 seconds
    setInterval(loadAllData, 30000);
    
    // Traffic refresh button
    document.getElementById('refresh-traffic')?.addEventListener('click', loadTrafficData);
    document.getElementById('traffic-hours')?.addEventListener('change', loadTrafficData);
});

// Tab switching functionality
function initializeTabs() {
    const tabButtons = document.querySelectorAll('.tab-button');
    const tabContents = document.querySelectorAll('.tab-content');
    
    tabButtons.forEach(button => {
        button.addEventListener('click', () => {
            const targetTab = button.getAttribute('data-tab');
            
            // Update active states
            tabButtons.forEach(btn => btn.classList.remove('active'));
            tabContents.forEach(content => content.classList.remove('active'));
            
            button.classList.add('active');
            document.getElementById(targetTab)?.classList.add('active');
            
            // Load data for specific tabs
            if (targetTab === 'traffic') {
                loadTrafficData();
            }
        });
    });
}

// Load all data
async function loadAllData() {
    await Promise.all([
        loadDevices(),
        loadClients()
    ]);
    updateOverview();
    updateLastUpdateTime();
}

// Fetch and display devices
async function loadDevices() {
    try {
        const response = await fetch('/api/devices');
        devicesData = await response.json() || [];
        renderDevices(devicesData);
    } catch (error) {
        console.error('Failed to load devices:', error);
        document.getElementById('devices-tbody').innerHTML = 
            '<tr><td colspan="7" class="loading">Failed to load devices</td></tr>';
    }
}

// Render devices table
function renderDevices(devices) {
    const tbody = document.getElementById('devices-tbody');
    
    if (!devices || devices.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="loading">No devices found</td></tr>';
        return;
    }
    
    tbody.innerHTML = devices.map(device => `
        <tr>
            <td><strong>${escapeHtml(device.name || 'Unknown')}</strong></td>
            <td>${escapeHtml(device.model || '-')}</td>
            <td>${escapeHtml(device.type || '-')}</td>
            <td>${escapeHtml(device.ip || '-')}</td>
            <td><code>${escapeHtml(device.mac || '-')}</code></td>
            <td>
                <span class="status-badge ${device.adopted ? 'status-online' : 'status-offline'}">
                    ${device.adopted ? '✓ Adopted' : '✗ Not Adopted'}
                </span>
            </td>
            <td>${formatUptime(device.uptime)}</td>
        </tr>
    `).join('');
}

// Fetch and display clients
async function loadClients() {
    try {
        const response = await fetch('/api/clients');
        clientsData = await response.json() || [];
        renderClients(clientsData);
    } catch (error) {
        console.error('Failed to load clients:', error);
        document.getElementById('clients-tbody').innerHTML = 
            '<tr><td colspan="7" class="loading">Failed to load clients</td></tr>';
    }
}

// Render clients table
function renderClients(clients) {
    const tbody = document.getElementById('clients-tbody');
    
    if (!clients || clients.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="loading">No clients connected</td></tr>';
        return;
    }
    
    tbody.innerHTML = clients.map(client => `
        <tr>
            <td><strong>${escapeHtml(client.name || client.hostname || 'Unknown')}</strong></td>
            <td>${escapeHtml(client.hostname || '-')}</td>
            <td>${escapeHtml(client.ip || '-')}</td>
            <td><code>${escapeHtml(client.mac || '-')}</code></td>
            <td>
                <span class="connection-${client.is_wired ? 'wired' : 'wireless'}">
                    ${client.is_wired ? '🔌 Wired' : '📡 Wireless'}
                    ${!client.is_wired && client.essid ? ` (${escapeHtml(client.essid)})` : ''}
                </span>
            </td>
            <td>${client.is_wired ? '-' : formatSignal(client.signal)}</td>
            <td>
                ↑ ${formatBytes(client.tx_bytes || 0)}<br>
                ↓ ${formatBytes(client.rx_bytes || 0)}
            </td>
        </tr>
    `).join('');
}

// Fetch and display traffic data
async function loadTrafficData() {
    const hours = document.getElementById('traffic-hours')?.value || 24;
    
    try {
        const response = await fetch(`/api/traffic?hours=${hours}`);
        trafficData = await response.json() || [];
        renderTrafficData(trafficData);
    } catch (error) {
        console.error('Failed to load traffic data:', error);
        document.getElementById('traffic-chart').innerHTML = 
            '<p class="loading">Failed to load traffic data</p>';
    }
}

// Render traffic data (simple text display, can be enhanced with charts)
function renderTrafficData(data) {
    const container = document.getElementById('traffic-chart');
    const statsContainer = document.getElementById('traffic-stats');
    
    if (!data || data.length === 0) {
        container.innerHTML = '<p class="loading">No traffic data available</p>';
        statsContainer.innerHTML = '';
        return;
    }
    
    // Calculate totals
    const totalWanTx = data.reduce((sum, d) => sum + (d.wan_tx_bytes || 0), 0);
    const totalWanRx = data.reduce((sum, d) => sum + (d.wan_rx_bytes || 0), 0);
    const avgClients = Math.round(data.reduce((sum, d) => sum + (d.num_clients || 0), 0) / data.length);
    
    // Display chart placeholder
    container.innerHTML = `
        <div style="text-align: center; padding: 40px;">
            <h3>Traffic Overview</h3>
            <p style="color: #666; margin-top: 10px;">
                Displaying ${data.length} data points
            </p>
        </div>
    `;
    
    // Display stats summary
    statsContainer.innerHTML = `
        <div class="stat-card">
            <h3>WAN Upload</h3>
            <p class="stat-value" style="font-size: 1.5rem;">${formatBytes(totalWanTx)}</p>
        </div>
        <div class="stat-card">
            <h3>WAN Download</h3>
            <p class="stat-value" style="font-size: 1.5rem;">${formatBytes(totalWanRx)}</p>
        </div>
        <div class="stat-card">
            <h3>Avg Clients</h3>
            <p class="stat-value" style="font-size: 1.5rem;">${avgClients}</p>
        </div>
    `;
}

// Update overview statistics
function updateOverview() {
    document.getElementById('total-devices').textContent = devicesData.length;
    document.getElementById('total-clients').textContent = clientsData.length;
    
    const adoptedDevices = devicesData.filter(d => d.adopted).length;
    document.getElementById('adopted-devices').textContent = adoptedDevices;
    
    const wiredClients = clientsData.filter(c => c.is_wired).length;
    document.getElementById('wired-clients').textContent = wiredClients;
    
    // Display recent activity
    const activityContainer = document.getElementById('recent-activity');
    const recentClients = clientsData.slice(0, 5);
    
    if (recentClients.length === 0) {
        activityContainer.innerHTML = '<p class="loading">No recent activity</p>';
        return;
    }
    
    activityContainer.innerHTML = recentClients.map(client => `
        <div class="activity-item">
            <strong>${escapeHtml(client.name || client.hostname || 'Unknown Device')}</strong>
            <div style="font-size: 0.9rem; color: #666; margin-top: 4px;">
                ${escapeHtml(client.ip || 'No IP')} • ${client.is_wired ? '🔌 Wired' : '📡 Wireless'}
                • Last seen: ${formatTimestamp(client.last_seen)}
            </div>
        </div>
    `).join('');
}

// Utility functions
function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round((bytes / Math.pow(k, i)) * 100) / 100 + ' ' + sizes[i];
}

function formatUptime(seconds) {
    if (!seconds) return '-';
    const days = Math.floor(seconds / 86400);
    const hours = Math.floor((seconds % 86400) / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    
    if (days > 0) return `${days}d ${hours}h`;
    if (hours > 0) return `${hours}h ${minutes}m`;
    return `${minutes}m`;
}

function formatSignal(signal) {
    if (!signal) return '-';
    const strength = signal >= -50 ? 'Excellent' : 
                    signal >= -60 ? 'Good' : 
                    signal >= -70 ? 'Fair' : 'Weak';
    return `${signal} dBm (${strength})`;
}

function formatTimestamp(timestamp) {
    if (!timestamp) return '-';
    const date = new Date(timestamp);
    const now = new Date();
    const diff = Math.floor((now - date) / 1000);
    
    if (diff < 60) return 'just now';
    if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
    return date.toLocaleDateString();
}

function updateLastUpdateTime() {
    const now = new Date();
    document.getElementById('last-update').textContent = now.toLocaleTimeString();
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
