# Netria

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://golang.org/dl/)

Ubiquiti UniFi data monitoring through API - A comprehensive monitoring solution for UniFi network infrastructure.

## 📋 Overview

Netria is a self-hosted monitoring application that collects and displays data from Ubiquiti UniFi network equipment. It periodically polls your UniFi Gateway/Controller for device status, connected clients, and network traffic statistics, storing the data in a PostgreSQL database for historical analysis and visualization through a clean web interface.

## ✨ Features

- 🔄 **Automated Data Collection** - Periodic polling of UniFi API for real-time network data
- 📊 **Historical Data Storage** - PostgreSQL database for long-term metrics storage
- 🖥️ **Web Dashboard** - Modern, responsive web interface for data visualization
- 🐳 **Docker Deployment** - Single-command deployment with Docker Compose
- 📈 **Network Monitoring** - Track devices, clients, traffic, and system health
- ⚡ **Real-time Updates** - Auto-refreshing dashboard with latest network status

## 🏗️ Architecture

```
┌─────────────────┐
│ UniFi Gateway   │
│   (Controller)  │
└────────┬────────┘
         │ API Calls
         │
┌────────▼────────┐      ┌──────────────┐
│  Netria (Go)    │◄────►│  PostgreSQL  │
│  - API Client   │      │   Database   │
│  - Data Collector│      └──────────────┘
│  - Web Server   │
└────────┬────────┘
         │
    ┌────▼─────┐
    │  Web UI  │
    │ Browser  │
    └──────────┘
```

## 🚀 Quick Start

### Prerequisites

- Docker and Docker Compose
- UniFi Gateway/Controller with API access
- Network access to your UniFi Controller

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/CharlieGolfX/Netria.git
   cd Netria
   ```

2. **Configure environment variables:**
   ```bash
   cp .env.example .env
   nano .env  # Edit with your UniFi credentials
   ```

3. **Start the application:**
   ```bash
   docker-compose up -d
   ```

4. **Access the web interface:**
   Open your browser to `http://localhost:8080`

## ⚙️ Configuration

Edit the `.env` file to configure your installation:

```env
# UniFi Controller Configuration
UNIFI_HOST=192.168.1.1          # Your UniFi Controller IP
UNIFI_PORT=443                   # Controller port (usually 443)
UNIFI_USERNAME=admin             # UniFi username
UNIFI_PASSWORD=your_password     # UniFi password
UNIFI_SITE=default               # Site name (usually 'default')
UNIFI_SKIP_TLS=true             # Skip TLS verification for self-signed certs

# Database Configuration
DB_USER=netria
DB_PASSWORD=netria
DB_NAME=netria

# Application Configuration
POLL_INTERVAL_SECONDS=60        # How often to poll UniFi API (seconds)
SERVER_PORT=8080                # Web interface port
```

## 📖 Usage

### Docker Commands

```bash
# Start containers
make docker-up
# or
docker-compose up -d

# View logs
make docker-logs
# or
docker-compose logs -f

# Stop containers
make docker-down
# or
docker-compose down

# Restart containers
make docker-restart
# or
docker-compose restart

# Clean everything (including volumes)
make docker-clean
# or
docker-compose down -v
```

### Development

```bash
# Install dependencies
make deps

# Build locally
make build

# Run locally (requires PostgreSQL)
make run

# Format code
make fmt

# Run tests
make test
```

## 📊 Data Collected

Netria collects and stores:

- **Devices**: Network devices (APs, switches, gateways)
  - Model, type, IP, MAC address
  - Adoption status, firmware version
  - Uptime and last seen timestamp

- **Clients**: Connected client devices
  - Hostname, IP, MAC address
  - Connection type (wired/wireless)
  - Signal strength, traffic statistics
  - Connection duration

- **Traffic Stats**: Network traffic metrics
  - WAN/LAN upload and download bytes
  - Packet counts
  - Number of connected clients

- **System Stats**: Device health metrics
  - CPU and memory usage
  - Load averages
  - System uptime

## 🖥️ Web Interface

The web dashboard provides four main views:

1. **Overview** - Quick stats and recent activity
2. **Devices** - All network devices with status
3. **Clients** - Connected clients and their details
4. **Traffic** - Network traffic visualization and statistics

## 🔧 Troubleshooting

### Connection Issues

If Netria can't connect to your UniFi Controller:

1. Verify `UNIFI_HOST` is correct and reachable
2. Check UniFi credentials are valid
3. Ensure `UNIFI_SKIP_TLS=true` if using self-signed certificates
4. Check firewall rules allow access to controller

### Database Issues

If database connection fails:

```bash
# Check database logs
docker-compose logs postgres

# Verify database is healthy
docker-compose ps

# Restart database
docker-compose restart postgres
```

### View Application Logs

```bash
docker-compose logs netria
```

## 🗂️ Project Structure

```
Netria/
├── main.go                 # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── database/          # Database models and queries
│   ├── unifi/             # UniFi API client and collector
│   └── web/               # HTTP server and handlers
├── migrations/            # Database schema migrations
├── static/                # Static web assets (CSS, JS)
├── templates/             # HTML templates
├── docker-compose.yml     # Docker orchestration
├── Dockerfile             # Container image definition
├── Makefile              # Build automation
└── README.md             # This file
```

## 🛣️ Roadmap

- [ ] Advanced traffic visualization with charts
- [ ] Alert system for device/client events
- [ ] Export data to CSV/JSON
- [ ] Multi-site support
- [ ] Custom dashboard widgets
- [ ] Email/Webhook notifications
- [ ] Performance optimization for large networks

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Ubiquiti Networks for the UniFi product line
- The Go community for excellent libraries and tools
- All contributors and users of this project

## 📧 Support

For issues, questions, or suggestions:
- Open an issue on GitHub
- Check existing issues for solutions

---

**Note**: This is an unofficial project and is not affiliated with or endorsed by Ubiquiti Networks.
