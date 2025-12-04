package database

import (
	"database/sql"
	"time"
)

// Device represents a UniFi network device
type Device struct {
	ID        int          `json:"id"`
	MAC       string       `json:"mac"`
	Name      string       `json:"name"`
	Model     string       `json:"model"`
	Type      string       `json:"type"`
	IP        string       `json:"ip"`
	Version   string       `json:"version"`
	Adopted   bool         `json:"adopted"`
	State     int          `json:"state"`
	Uptime    int64        `json:"uptime"`
	LastSeen  time.Time    `json:"last_seen"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// Client represents a connected client device
type Client struct {
	ID        int          `json:"id"`
	MAC       string       `json:"mac"`
	Hostname  string       `json:"hostname"`
	IP        string       `json:"ip"`
	Name      string       `json:"name"`
	OUI       string       `json:"oui"`
	IsWired   bool         `json:"is_wired"`
	ESSID     string       `json:"essid"`
	Channel   int          `json:"channel"`
	Signal    int          `json:"signal"`
	Noise     int          `json:"noise"`
	TxBytes   int64        `json:"tx_bytes"`
	RxBytes   int64        `json:"rx_bytes"`
	TxPackets int64        `json:"tx_packets"`
	RxPackets int64        `json:"rx_packets"`
	Uptime    int64        `json:"uptime"`
	LastSeen  time.Time    `json:"last_seen"`
	FirstSeen time.Time    `json:"first_seen"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// TrafficStat represents network traffic statistics
type TrafficStat struct {
	ID            int       `json:"id"`
	DeviceMAC     string    `json:"device_mac"`
	Timestamp     time.Time `json:"timestamp"`
	WanTxBytes    int64     `json:"wan_tx_bytes"`
	WanRxBytes    int64     `json:"wan_rx_bytes"`
	LanTxBytes    int64     `json:"lan_tx_bytes"`
	LanRxBytes    int64     `json:"lan_rx_bytes"`
	WanTxPackets  int64     `json:"wan_tx_packets"`
	WanRxPackets  int64     `json:"wan_rx_packets"`
	LanTxPackets  int64     `json:"lan_tx_packets"`
	LanRxPackets  int64     `json:"lan_rx_packets"`
	NumClients    int       `json:"num_clients"`
	CreatedAt     time.Time `json:"created_at"`
}

// SystemStat represents system health metrics
type SystemStat struct {
	ID        int       `json:"id"`
	DeviceMAC string    `json:"device_mac"`
	Timestamp time.Time `json:"timestamp"`
	CPUUsage  float64   `json:"cpu_usage"`
	MemUsage  float64   `json:"mem_usage"`
	MemTotal  int64     `json:"mem_total"`
	Uptime    int64     `json:"uptime"`
	Loadavg1  float64   `json:"loadavg_1"`
	Loadavg5  float64   `json:"loadavg_5"`
	Loadavg15 float64   `json:"loadavg_15"`
	CreatedAt time.Time `json:"created_at"`
}

// UpsertDevice inserts or updates a device record
func (db *DB) UpsertDevice(d *Device) error {
	query := `
		INSERT INTO devices (mac, name, model, type, ip, version, adopted, state, uptime, last_seen)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (mac) 
		DO UPDATE SET 
			name = EXCLUDED.name,
			model = EXCLUDED.model,
			type = EXCLUDED.type,
			ip = EXCLUDED.ip,
			version = EXCLUDED.version,
			adopted = EXCLUDED.adopted,
			state = EXCLUDED.state,
			uptime = EXCLUDED.uptime,
			last_seen = EXCLUDED.last_seen,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at`
	
	return db.QueryRow(query, d.MAC, d.Name, d.Model, d.Type, d.IP, d.Version, 
		d.Adopted, d.State, d.Uptime, d.LastSeen).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

// UpsertClient inserts or updates a client record
func (db *DB) UpsertClient(c *Client) error {
	query := `
		INSERT INTO clients (mac, hostname, ip, name, oui, is_wired, essid, channel, 
			signal, noise, tx_bytes, rx_bytes, tx_packets, rx_packets, uptime, last_seen, first_seen)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, COALESCE($17, CURRENT_TIMESTAMP))
		ON CONFLICT (mac)
		DO UPDATE SET
			hostname = EXCLUDED.hostname,
			ip = EXCLUDED.ip,
			name = EXCLUDED.name,
			oui = EXCLUDED.oui,
			is_wired = EXCLUDED.is_wired,
			essid = EXCLUDED.essid,
			channel = EXCLUDED.channel,
			signal = EXCLUDED.signal,
			noise = EXCLUDED.noise,
			tx_bytes = EXCLUDED.tx_bytes,
			rx_bytes = EXCLUDED.rx_bytes,
			tx_packets = EXCLUDED.tx_packets,
			rx_packets = EXCLUDED.rx_packets,
			uptime = EXCLUDED.uptime,
			last_seen = EXCLUDED.last_seen,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, first_seen, created_at, updated_at`
	
	return db.QueryRow(query, c.MAC, c.Hostname, c.IP, c.Name, c.OUI, c.IsWired, c.ESSID,
		c.Channel, c.Signal, c.Noise, c.TxBytes, c.RxBytes, c.TxPackets, c.RxPackets,
		c.Uptime, c.LastSeen, c.FirstSeen).Scan(&c.ID, &c.FirstSeen, &c.CreatedAt, &c.UpdatedAt)
}

// InsertTrafficStat inserts a traffic statistics record
func (db *DB) InsertTrafficStat(t *TrafficStat) error {
	query := `
		INSERT INTO traffic_stats (device_mac, timestamp, wan_tx_bytes, wan_rx_bytes,
			lan_tx_bytes, lan_rx_bytes, wan_tx_packets, wan_rx_packets, lan_tx_packets,
			lan_rx_packets, num_clients)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at`
	
	return db.QueryRow(query, t.DeviceMAC, t.Timestamp, t.WanTxBytes, t.WanRxBytes,
		t.LanTxBytes, t.LanRxBytes, t.WanTxPackets, t.WanRxPackets, t.LanTxPackets,
		t.LanRxPackets, t.NumClients).Scan(&t.ID, &t.CreatedAt)
}

// InsertSystemStat inserts a system statistics record
func (db *DB) InsertSystemStat(s *SystemStat) error {
	query := `
		INSERT INTO system_stats (device_mac, timestamp, cpu_usage, mem_usage, mem_total,
			uptime, loadavg_1, loadavg_5, loadavg_15)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at`
	
	return db.QueryRow(query, s.DeviceMAC, s.Timestamp, s.CPUUsage, s.MemUsage,
		s.MemTotal, s.Uptime, s.Loadavg1, s.Loadavg5, s.Loadavg15).Scan(&s.ID, &s.CreatedAt)
}

// GetAllDevices retrieves all devices
func (db *DB) GetAllDevices() ([]Device, error) {
	query := `SELECT id, mac, name, model, type, ip, version, adopted, state, uptime, 
		last_seen, created_at, updated_at FROM devices ORDER BY name`
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []Device
	for rows.Next() {
		var d Device
		err := rows.Scan(&d.ID, &d.MAC, &d.Name, &d.Model, &d.Type, &d.IP, &d.Version,
			&d.Adopted, &d.State, &d.Uptime, &d.LastSeen, &d.CreatedAt, &d.UpdatedAt)
		if err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, nil
}

// GetAllClients retrieves all clients
func (db *DB) GetAllClients() ([]Client, error) {
	query := `SELECT id, mac, hostname, ip, name, oui, is_wired, essid, channel, signal,
		noise, tx_bytes, rx_bytes, tx_packets, rx_packets, uptime, last_seen, first_seen,
		created_at, updated_at FROM clients ORDER BY last_seen DESC`
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []Client
	for rows.Next() {
		var c Client
		err := rows.Scan(&c.ID, &c.MAC, &c.Hostname, &c.IP, &c.Name, &c.OUI, &c.IsWired,
			&c.ESSID, &c.Channel, &c.Signal, &c.Noise, &c.TxBytes, &c.RxBytes, &c.TxPackets,
			&c.RxPackets, &c.Uptime, &c.LastSeen, &c.FirstSeen, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		clients = append(clients, c)
	}
	return clients, nil
}

// GetRecentTrafficStats retrieves traffic stats for the last N hours
func (db *DB) GetRecentTrafficStats(hours int) ([]TrafficStat, error) {
	query := `SELECT id, device_mac, timestamp, wan_tx_bytes, wan_rx_bytes, lan_tx_bytes,
		lan_rx_bytes, wan_tx_packets, wan_rx_packets, lan_tx_packets, lan_rx_packets,
		num_clients, created_at FROM traffic_stats 
		WHERE timestamp > NOW() - INTERVAL '1 hour' * $1 
		ORDER BY timestamp DESC`
	
	rows, err := db.Query(query, hours)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []TrafficStat
	for rows.Next() {
		var t TrafficStat
		err := rows.Scan(&t.ID, &t.DeviceMAC, &t.Timestamp, &t.WanTxBytes, &t.WanRxBytes,
			&t.LanTxBytes, &t.LanRxBytes, &t.WanTxPackets, &t.WanRxPackets, &t.LanTxPackets,
			&t.LanRxPackets, &t.NumClients, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		stats = append(stats, t)
	}
	return stats, nil
}

// GetRecentSystemStats retrieves system stats for the last N hours
func (db *DB) GetRecentSystemStats(hours int) ([]SystemStat, error) {
	query := `SELECT id, device_mac, timestamp, cpu_usage, mem_usage, mem_total, uptime,
		loadavg_1, loadavg_5, loadavg_15, created_at FROM system_stats
		WHERE timestamp > NOW() - INTERVAL '1 hour' * $1
		ORDER BY timestamp DESC`
	
	rows, err := db.Query(query, hours)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []SystemStat
	for rows.Next() {
		var s SystemStat
		var cpuUsage, memUsage, loadavg1, loadavg5, loadavg15 sql.NullFloat64
		err := rows.Scan(&s.ID, &s.DeviceMAC, &s.Timestamp, &cpuUsage, &memUsage, &s.MemTotal,
			&s.Uptime, &loadavg1, &loadavg5, &loadavg15, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		if cpuUsage.Valid {
			s.CPUUsage = cpuUsage.Float64
		}
		if memUsage.Valid {
			s.MemUsage = memUsage.Float64
		}
		if loadavg1.Valid {
			s.Loadavg1 = loadavg1.Float64
		}
		if loadavg5.Valid {
			s.Loadavg5 = loadavg5.Float64
		}
		if loadavg15.Valid {
			s.Loadavg15 = loadavg15.Float64
		}
		stats = append(stats, s)
	}
	return stats, nil
}
