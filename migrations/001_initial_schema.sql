-- Initial database schema for Netria UniFi monitoring

-- Devices table - stores UniFi network devices (APs, Switches, Gateways)
CREATE TABLE IF NOT EXISTS devices (
    id SERIAL PRIMARY KEY,
    mac VARCHAR(17) UNIQUE NOT NULL,
    name VARCHAR(255),
    model VARCHAR(100),
    type VARCHAR(50),
    ip VARCHAR(45),
    version VARCHAR(50),
    adopted BOOLEAN DEFAULT false,
    state INTEGER DEFAULT 0,
    uptime BIGINT,
    last_seen TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Clients table - stores connected clients/users
CREATE TABLE IF NOT EXISTS clients (
    id SERIAL PRIMARY KEY,
    mac VARCHAR(17) UNIQUE NOT NULL,
    hostname VARCHAR(255),
    ip VARCHAR(45),
    name VARCHAR(255),
    oui VARCHAR(100),
    is_wired BOOLEAN DEFAULT false,
    essid VARCHAR(255),
    channel INTEGER,
    signal INTEGER,
    noise INTEGER,
    tx_bytes BIGINT DEFAULT 0,
    rx_bytes BIGINT DEFAULT 0,
    tx_packets BIGINT DEFAULT 0,
    rx_packets BIGINT DEFAULT 0,
    uptime BIGINT,
    last_seen TIMESTAMP WITH TIME ZONE,
    first_seen TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Traffic stats - time-series data for network traffic
CREATE TABLE IF NOT EXISTS traffic_stats (
    id SERIAL PRIMARY KEY,
    device_mac VARCHAR(17),
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    wan_tx_bytes BIGINT DEFAULT 0,
    wan_rx_bytes BIGINT DEFAULT 0,
    lan_tx_bytes BIGINT DEFAULT 0,
    lan_rx_bytes BIGINT DEFAULT 0,
    wan_tx_packets BIGINT DEFAULT 0,
    wan_rx_packets BIGINT DEFAULT 0,
    lan_tx_packets BIGINT DEFAULT 0,
    lan_rx_packets BIGINT DEFAULT 0,
    num_clients INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (device_mac) REFERENCES devices(mac) ON DELETE CASCADE
);

-- System stats - overall system health metrics
CREATE TABLE IF NOT EXISTS system_stats (
    id SERIAL PRIMARY KEY,
    device_mac VARCHAR(17),
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    cpu_usage DECIMAL(5,2),
    mem_usage DECIMAL(5,2),
    mem_total BIGINT,
    uptime BIGINT,
    loadavg_1 DECIMAL(5,2),
    loadavg_5 DECIMAL(5,2),
    loadavg_15 DECIMAL(5,2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (device_mac) REFERENCES devices(mac) ON DELETE CASCADE
);

-- Create indexes for better query performance
CREATE INDEX idx_devices_mac ON devices(mac);
CREATE INDEX idx_devices_last_seen ON devices(last_seen);
CREATE INDEX idx_clients_mac ON clients(mac);
CREATE INDEX idx_clients_last_seen ON clients(last_seen);
CREATE INDEX idx_traffic_stats_timestamp ON traffic_stats(timestamp);
CREATE INDEX idx_traffic_stats_device_mac ON traffic_stats(device_mac);
CREATE INDEX idx_system_stats_timestamp ON system_stats(timestamp);
CREATE INDEX idx_system_stats_device_mac ON system_stats(device_mac);

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply trigger to tables with updated_at
CREATE TRIGGER update_devices_updated_at BEFORE UPDATE ON devices
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_clients_updated_at BEFORE UPDATE ON clients
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
