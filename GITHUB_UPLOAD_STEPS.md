# GitHub Upload and EC2 Deployment Steps

## Step 1: Upload to GitHub

### 1.1 Initialize Git Repository (if not already done)
```bash
git init
git remote add origin https://github.com/Chinmayabs224/DAO.git
```

### 1.2 Add and Commit Files
```bash
# Add all files
git add .

# Commit changes
git commit -m "Initial commit: ProjectX DAO blockchain application"

# Push to GitHub
git push -u origin main
```

### 1.3 Verify Upload
Visit https://github.com/Chinmayabs224/DAO.git to confirm all files are uploaded.

## Step 2: EC2 Deployment Steps

### 2.1 Launch EC2 Instance

1. **Go to AWS Console** → EC2 Dashboard
2. **Click "Launch Instance"**
3. **Configure Instance:**
   - Name: `ProjectX-DAO-Node`
   - AMI: Ubuntu 22.04 LTS (Free tier eligible)
   - Instance Type: `t3.medium` (recommended) or `t2.micro` (free tier)
   - Key Pair: Create new or use existing
   - Security Group: Create with these ports:
     - SSH (22) - Your IP only
     - HTTP (80) - Anywhere
     - HTTPS (443) - Anywhere
     - Custom TCP (3000) - Anywhere (Blockchain node)
     - Custom TCP (9000) - Anywhere (API server)
   - Storage: 20GB minimum

### 2.2 Connect to EC2 Instance
```bash
# Replace with your key file and instance IP
ssh -i your-key.pem ubuntu@YOUR_INSTANCE_IP
```

### 2.3 System Setup
```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install essential tools
sudo apt install -y curl wget git unzip htop tree build-essential
```

### 2.4 Install Go
```bash
# Download and install Go 1.21
cd /tmp
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# Add to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
source ~/.bashrc

# Verify installation
go version
```

### 2.5 Install Node.js (for web components)
```bash
# Install Node.js 18.x
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs

# Verify
node --version
npm --version
```

### 2.6 Clone and Setup Project
```bash
# Create project directory
sudo mkdir -p /opt/projectx
sudo chown ubuntu:ubuntu /opt/projectx
cd /opt/projectx

# Clone your repository
git clone https://github.com/Chinmayabs224/DAO.git .

# Make scripts executable
chmod +x setup_security.sh
```

### 2.7 Build Backend Application
```bash
cd /opt/projectx/backend

# Download Go dependencies
go mod download
go mod verify

# Build the application
go build -ldflags="-s -w" -o projectx main.go

# Verify build
ls -la projectx
```

### 2.8 Install and Configure Nginx
```bash
# Install Nginx
sudo apt install -y nginx

# Create Nginx configuration
sudo tee /etc/nginx/sites-available/projectx << 'EOF'
server {
    listen 80;
    server_name _;
    
    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header X-Content-Type-Options "nosniff" always;
    
    # Serve static files (if any)
    location / {
        try_files $uri $uri/ @backend;
    }
    
    # Proxy all requests to backend
    location @backend {
        proxy_pass http://localhost:9000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
    
    # Direct API access
    location /api/ {
        proxy_pass http://localhost:9000/;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    # WebSocket support
    location /dao/events {
        proxy_pass http://localhost:9000/dao/events;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
}
EOF

# Enable the site
sudo ln -sf /etc/nginx/sites-available/projectx /etc/nginx/sites-enabled/
sudo rm -f /etc/nginx/sites-enabled/default

# Test and start Nginx
sudo nginx -t
sudo systemctl enable nginx
sudo systemctl start nginx
```

### 2.9 Create Systemd Service
```bash
# Create systemd service
sudo tee /etc/systemd/system/projectx.service << 'EOF'
[Unit]
Description=ProjectX DAO Blockchain
After=network.target

[Service]
Type=simple
User=ubuntu
Group=ubuntu
WorkingDirectory=/opt/projectx/backend
ExecStart=/opt/projectx/backend/projectx
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

# Environment
Environment=NODE_ENV=production

# Security
NoNewPrivileges=yes
PrivateTmp=yes

[Install]
WantedBy=multi-user.target
EOF

# Reload systemd and enable service
sudo systemctl daemon-reload
sudo systemctl enable projectx
```

### 2.10 Start the Application
```bash
# Start ProjectX service
sudo systemctl start projectx

# Check status
sudo systemctl status projectx

# View logs
sudo journalctl -u projectx -f
```

### 2.11 Verify Deployment
```bash
# Check if application is running
ps aux | grep projectx

# Check listening ports
sudo netstat -tlnp | grep -E ':(3000|9000)'

# Test API locally
curl http://localhost:9000/health

# Test from browser
echo "Visit: http://YOUR_INSTANCE_IP"
```

## Step 3: Testing the Deployment

### 3.1 Basic Health Checks
```bash
# Test blockchain node
curl http://YOUR_INSTANCE_IP/api/blocks

# Test DAO endpoints
curl http://YOUR_INSTANCE_IP/api/dao/proposals

# Check WebSocket (optional)
# Use browser developer tools to test WebSocket connection
```

### 3.2 Create Test Proposal
```bash
# Test proposal creation
curl -X POST http://YOUR_INSTANCE_IP/api/dao/proposals \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Proposal",
    "description": "Testing DAO functionality",
    "fee": 1000
  }'
```

## Step 4: Monitoring and Maintenance

### 4.1 Set Up Log Monitoring
```bash
# View application logs
sudo journalctl -u projectx -f

# View Nginx logs
sudo tail -f /var/log/nginx/access.log
sudo tail -f /var/log/nginx/error.log
```

### 4.2 Basic Monitoring Script
```bash
# Create monitoring script
tee /opt/projectx/monitor.sh << 'EOF'
#!/bin/bash

echo "=== ProjectX Status Check ==="
echo "Date: $(date)"
echo

# Check service status
echo "Service Status:"
sudo systemctl is-active projectx
echo

# Check processes
echo "Running Processes:"
ps aux | grep projectx | grep -v grep
echo

# Check ports
echo "Listening Ports:"
sudo netstat -tlnp | grep -E ':(3000|9000)'
echo

# Check API health
echo "API Health Check:"
curl -s http://localhost:9000/health || echo "API not responding"
echo
echo "=========================="
EOF

chmod +x /opt/projectx/monitor.sh

# Run monitoring
/opt/projectx/monitor.sh
```

### 4.3 Set Up Automatic Restart (Optional)
```bash
# Create health check script
tee /opt/projectx/health-check.sh << 'EOF'
#!/bin/bash

if ! curl -f http://localhost:9000/health > /dev/null 2>&1; then
    echo "Health check failed, restarting service..."
    sudo systemctl restart projectx
fi
EOF

chmod +x /opt/projectx/health-check.sh

# Add to crontab (check every 5 minutes)
echo "*/5 * * * * /opt/projectx/health-check.sh" | crontab -
```

## Step 5: Security Hardening (Recommended)

### 5.1 Configure Firewall
```bash
# Install and configure UFW
sudo ufw --force reset
sudo ufw default deny incoming
sudo ufw default allow outgoing

# Allow necessary ports
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS

# Enable firewall
sudo ufw --force enable
sudo ufw status
```

### 5.2 Secure SSH
```bash
# Disable password authentication (use key-based only)
sudo sed -i 's/#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config
sudo systemctl restart sshd
```

## Troubleshooting

### Common Issues:

1. **Service won't start:**
   ```bash
   sudo journalctl -u projectx -n 50
   ```

2. **Port conflicts:**
   ```bash
   sudo netstat -tlnp | grep -E ':(3000|9000)'
   sudo lsof -i :9000
   ```

3. **Permission issues:**
   ```bash
   sudo chown -R ubuntu:ubuntu /opt/projectx
   ```

4. **Build failures:**
   ```bash
   cd /opt/projectx/backend
   go clean -cache
   go mod download
   go build -v -o projectx main.go
   ```

## Success Indicators

✅ **Application is running:** `sudo systemctl status projectx` shows "active (running)"
✅ **Ports are listening:** `netstat` shows ports 3000 and 9000 are open
✅ **API responds:** `curl http://localhost:9000/health` returns success
✅ **Web access works:** Browser can access `http://YOUR_INSTANCE_IP`
✅ **Logs are clean:** No critical errors in `journalctl -u projectx`

## Next Steps

1. **Set up domain name** (optional)
2. **Configure SSL certificate** with Let's Encrypt
3. **Set up monitoring** with CloudWatch
4. **Configure backups**
5. **Scale horizontally** if needed

For detailed deployment guide, see: `AWS_EC2_DEPLOYMENT_GUIDE.md`