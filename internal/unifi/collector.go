package unifi

import (
	"log"
	"time"

	"github.com/CharlieGolfX/Netria/internal/database"
)

// Collector handles periodic data collection from UniFi
type Collector struct {
	client   *Client
	db       *database.DB
	interval time.Duration
	stopChan chan struct{}
}

// NewCollector creates a new data collector
func NewCollector(client *Client, db *database.DB, interval time.Duration) *Collector {
	return &Collector{
		client:   client,
		db:       db,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

// Start begins periodic data collection
func (co *Collector) Start() {
	log.Printf("Starting data collection with interval: %v", co.interval)
	
	// Collect immediately on start
	go co.collect()

	ticker := time.NewTicker(co.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			go co.collect()
		case <-co.stopChan:
			log.Println("Stopping data collection")
			return
		}
	}
}

// Stop halts data collection
func (co *Collector) Stop() {
	close(co.stopChan)
}

// collect performs a single collection cycle
func (co *Collector) collect() {
	log.Println("Starting data collection cycle")

	// Login to UniFi controller
	if err := co.client.Login(); err != nil {
		log.Printf("Failed to login to UniFi controller: %v", err)
		return
	}
	defer co.client.Logout()

	// Collect devices
	if err := co.collectDevices(); err != nil {
		log.Printf("Failed to collect devices: %v", err)
	}

	// Collect clients
	if err := co.collectClients(); err != nil {
		log.Printf("Failed to collect clients: %v", err)
	}

	// Collect health/stats
	if err := co.collectHealth(); err != nil {
		log.Printf("Failed to collect health data: %v", err)
	}

	log.Println("Data collection cycle completed")
}

// collectDevices fetches and stores device data
func (co *Collector) collectDevices() error {
	devices, err := co.client.GetDevices()
	if err != nil {
		return err
	}

	log.Printf("Collected %d devices", len(devices))

	for _, ud := range devices {
		device := &database.Device{
			MAC:      ud.MAC,
			Name:     ud.Name,
			Model:    ud.Model,
			Type:     ud.Type,
			IP:       ud.IP,
			Version:  ud.Version,
			Adopted:  ud.Adopted,
			State:    ud.State,
			Uptime:   ud.Uptime,
			LastSeen: time.Unix(ud.LastSeen, 0),
		}

		if err := co.db.UpsertDevice(device); err != nil {
			log.Printf("Failed to upsert device %s: %v", device.MAC, err)
		}
	}

	return nil
}

// collectClients fetches and stores client data
func (co *Collector) collectClients() error {
	clients, err := co.client.GetClients()
	if err != nil {
		return err
	}

	log.Printf("Collected %d clients", len(clients))

	for _, uc := range clients {
		client := &database.Client{
			MAC:       uc.MAC,
			Hostname:  uc.Hostname,
			IP:        uc.IP,
			Name:      uc.Name,
			OUI:       uc.OUI,
			IsWired:   uc.IsWired,
			ESSID:     uc.ESSID,
			Channel:   uc.Channel,
			Signal:    uc.Signal,
			Noise:     uc.Noise,
			TxBytes:   uc.TxBytes,
			RxBytes:   uc.RxBytes,
			TxPackets: uc.TxPackets,
			RxPackets: uc.RxPackets,
			Uptime:    uc.Uptime,
			LastSeen:  time.Unix(uc.LastSeen, 0),
			FirstSeen: time.Unix(uc.FirstSeen, 0),
		}

		if err := co.db.UpsertClient(client); err != nil {
			log.Printf("Failed to upsert client %s: %v", client.MAC, err)
		}
	}

	return nil
}

// collectHealth fetches and stores health/traffic data
func (co *Collector) collectHealth() error {
	healthData, err := co.client.GetHealth()
	if err != nil {
		return err
	}

	log.Printf("Collected %d health entries", len(healthData))

	timestamp := time.Now()

	for _, h := range healthData {
		// Store traffic stats for WAN subsystem
		if h.Subsystem == "wan" {
			trafficStat := &database.TrafficStat{
				DeviceMAC:    "", // Will be populated if we can match to a device
				Timestamp:    timestamp,
				WanTxBytes:   h.TxBytesR,
				WanRxBytes:   h.RxBytesR,
				NumClients:   h.NumUser,
			}

			if err := co.db.InsertTrafficStat(trafficStat); err != nil {
				log.Printf("Failed to insert traffic stat: %v", err)
			}
		}
	}

	return nil
}
