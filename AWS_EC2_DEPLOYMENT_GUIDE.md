# ProjectX DAO - Comprehensive AWS EC2 Deployment Guide

This guide provides step-by-step instructions for deploying the ProjectX blockchain DAO application on AWS EC2, including best practices for security, scalability, and cost optimization.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [AWS Account Setup](#aws-account-setup)
3. [EC2 Instance Configuration](#ec2-instance-configuration)
4. [Security Groups and Networking](#security-groups-and-networking)
5. [Instance Launch and Initial Setup](#instance-launch-and-initial-setup)
6. [Software Installation](#software-installation)
7. [Project Deployment](#project-deployment)
8. [Environment Configuration](#environment-configuration)
9. [Application Startup](#application-startup)
10. [Domain and SSL Setup](#domain-and-ssl-setup)
11. [Monitoring and Logging](#monitoring-and-logging)
12. [Backup and Recovery](#backup-and-recovery)
13. [Scaling and Load Balancing](#scaling-and-load-balancing)
14. [Security Best Practices](#security-best-practices)
15. [Cost Optimization](#cost-optimization)
16. [Troubleshooting](#troubleshooting)

## Prerequisites

Before starting, ensure you have:

- Basic understanding of Linux command line
- Familiarity with AWS services
- A domain name (optional but recommended)
- Credit card for AWS billing
- SSH client (PuTTY for Windows, Terminal for macOS/Linux)

## AWS Account Setup

### 1. Create AWS Account

1. Visit [aws.amazon.com](https://aws.amazon.com)
2. Click "Create an AWS Account"
3. Follow the registration process:
   - Provide email and password
   - Enter contact information
   - Add payment method
   - Verify phone number
   - Choose support plan (Basic is free)

### 2. Enable MFA (Multi-Factor Authentication)

1. Go to IAM Console
2. Click on your username → Security credentials
3. Assign MFA device
4. Use Google Authenticator or AWS Virtual MFA

### 3. Create IAM User (Recommended)

Instead of using root account:

1. Go to IAM Console
2. Create new user with programmatic access
3. Attach policies:
   - `AmazonEC2FullAccess`
   - `AmazonVPCFullAccess`
   - `AmazonRoute53FullAccess` (if using custom domain)
4. Save access keys securely

## EC2 Instance Configuration

### 1. Choose AWS Region

Select region based on:
- **Latency**: Closest to your users
- **Cost**: Some regions are cheaper
- **Services**: Ensure all needed services are available

Recommended regions:
- `us-east-1` (N. Virginia) - Cheapest, most services
- `us-west-2` (Oregon) - Good balance
- `eu-west-1` (Ireland) - For European users

### 2. Instance Type Selection

For ProjectX DAO application:

**Development/Testing:**
- `t3.micro` (1 vCPU, 1GB RAM) - Free tier eligible
- `t3.small` (2 vCPU, 2GB RAM) - Minimal production

**Production:**
- `t3.medium` (2 vCPU, 4GB RAM) - Small production
- `t3.large` (2 vCPU, 8GB RAM) - Medium production
- `c5.large` (2 vCPU, 4GB RAM) - CPU optimized
- `m5.large` (2 vCPU, 8GB RAM) - Balanced

**High Performance:**
- `c5.xlarge` (4 vCPU, 8GB RAM)
- `m5.xlarge` (4 vCPU, 16GB RAM)

### 3. Operating System Selection

**Recommended: Ubuntu 22.04 LTS**
- AMI ID: `ami-0c02fb55956c7d316` (us-east-1)
- Free tier eligible
- Long-term support
- Excellent Go support

**Alternative: Amazon Linux 2**
- AMI ID: `ami-0abcdef1234567890`
- AWS optimized
- Good performance

## Security Groups and Networking

### 1. Create VPC (Optional but Recommended)

```bash
# Using AWS CLI
aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=ProjectX-VPC}]'
```

### 2. Security Group Configuration

Create security group with these rules:

**Inbound Rules:**
```
Type            Protocol    Port Range    Source          Description
SSH             TCP         22            Your IP/32      SSH access
HTTP            TCP         80            0.0.0.0/0       Web traffic
HTTPS           TCP         443           0.0.0.0/0       Secure web traffic
Custom TCP      TCP         3000          0.0.0.0/0       Blockchain node
Custom TCP      TCP         4000          10.0.0.0/16     Peer node (internal)
Custom TCP      TCP         5000          10.0.0.0/16     Peer node (internal)
Custom TCP      TCP         6000          10.0.0.0/16     Late node (internal)
Custom TCP      TCP         9000          0.0.0.0/0       API server
```

**Outbound Rules:**
```
Type            Protocol    Port Range    Destination     Description
All traffic     All         All           0.0.0.0/0       All outbound
```

### 3. Key Pair Creation

```bash
# Create key pair
aws ec2 create-key-pair --key-name projectx-keypair --query 'KeyMaterial' --output text > projectx-keypair.pem

# Set permissions (Linux/macOS)
chmod 400 projectx-keypair.pem
```

## Instance Launch and Initial Setup

### 1. Launch EC2 Instance

Using AWS Console:

1. Go to EC2 Dashboard
2. Click "Launch Instance"
3. Configure:
   - **Name**: `ProjectX-Blockchain-Node`
   - **AMI**: Ubuntu 22.04 LTS
   - **Instance Type**: `t3.medium` (or chosen type)
   - **Key Pair**: `projectx-keypair`
   - **Security Group**: Created security group
   - **Storage**: 20GB gp3 (minimum)

Using AWS CLI:
```bash
aws ec2 run-instances \
    --image-id ami-0c02fb55956c7d316 \
    --count 1 \
    --instance-type t3.medium \
    --key-name projectx-keypair \
    --security-group-ids sg-xxxxxxxxx \
    --subnet-id subnet-xxxxxxxxx \
    --block-device-mappings '[{"DeviceName":"/dev/sda1","Ebs":{"VolumeSize":20,"VolumeType":"gp3"}}]' \
    --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=ProjectX-Blockchain-Node}]'
```

### 2. Connect to Instance

```bash
# Get instance public IP
aws ec2 describe-instances --instance-ids i-xxxxxxxxx --query 'Reservations[0].Instances[0].PublicIpAddress'

# Connect via SSH
ssh -i projectx-keypair.pem ubuntu@YOUR_INSTANCE_IP
```

### 3. Initial System Update

```bash
# Update system packages
sudo apt update && sudo apt upgrade -y

# Install essential tools
sudo apt install -y curl wget git unzip htop tree
```

## Software Installation

### 1. Install Go

```bash
# Download and install Go 1.21
cd /tmp
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# Add to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
echo 'export PATH=$PATH:$GOPATH/bin' >> ~/.bashrc
source ~/.bashrc

# Verify installation
go version
```

### 2. Install Node.js (for web components)

```bash
# Install Node.js 18.x
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs

# Verify installation
node --version
npm --version
```

### 3. Install Flutter (for mobile components)

```bash
# Download Flutter
cd /opt
sudo git clone https://github.com/flutter/flutter.git -b stable
sudo chown -R ubuntu:ubuntu /opt/flutter

# Add to PATH
echo 'export PATH="$PATH:/opt/flutter/bin"' >> ~/.bashrc
source ~/.bashrc

# Verify installation
flutter --version
flutter doctor
```

### 4. Install Docker (Optional)

```bash
# Install Docker
sudo apt-get update
sudo apt-get install -y apt-transport-https ca-certificates curl gnupg lsb-release

curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg

echo "deb [arch=amd64 signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin

# Add user to docker group
sudo usermod -aG docker ubuntu
newgrp docker

# Verify installation
docker --version
docker compose version
```

### 5. Install Nginx (Reverse Proxy)

```bash
# Install Nginx
sudo apt install -y nginx

# Start and enable Nginx
sudo systemctl start nginx
sudo systemctl enable nginx

# Verify installation
sudo systemctl status nginx
```

## Project Deployment

### 1. Clone Repository

```bash
# Create application directory
sudo mkdir -p /opt/projectx
sudo chown ubuntu:ubuntu /opt/projectx
cd /opt/projectx

# Clone the repository
git clone https://github.com/BOCK-CHAIN/BockChain.git .

# Or upload your project files
# scp -i projectx-keypair.pem -r ./your-project ubuntu@YOUR_INSTANCE_IP:/opt/projectx/
```

### 2. Build Backend Application

```bash
cd /opt/projectx/backend

# Download dependencies
go mod download
go mod verify

# Build the application
go build -ldflags="-s -w" -o projectx main.go

# Make executable
chmod +x projectx

# Verify build
./projectx --version 2>/dev/null || echo "Build successful"
```

### 3. Build Web Application

```bash
cd /opt/projectx

# Install dependencies and build
npm install
flutter pub get
flutter build web --release

# Copy web assets to Nginx directory
sudo cp -r build/web/* /var/www/html/
sudo chown -R www-data:www-data /var/www/html/
```

## Environment Configuration

### 1. Create Environment File

```bash
# Create environment configuration
sudo tee /opt/projectx/.env << EOF
# ProjectX Configuration
NODE_ENV=production
LOG_LEVEL=info

# Network Configuration
LISTEN_ADDR=:3000
API_ADDR=:9000
PEER_NODES=:4000,:5000

# Security
ENABLE_CORS=true
ALLOWED_ORIGINS=https://yourdomain.com,https://www.yourdomain.com

# Database (if applicable)
DB_HOST=localhost
DB_PORT=5432
DB_NAME=projectx
DB_USER=projectx
DB_PASSWORD=your_secure_password

# IPFS Configuration
IPFS_GATEWAY=https://ipfs.io/ipfs/
IPFS_API_URL=https://ipfs.infura.io:5001

# Monitoring
METRICS_ENABLED=true
METRICS_PORT=8080
EOF

# Set secure permissions
sudo chmod 600 /opt/projectx/.env
sudo chown ubuntu:ubuntu /opt/projectx/.env
```

### 2. Create Systemd Service

```bash
# Create systemd service file
sudo tee /etc/systemd/system/projectx.service << EOF
[Unit]
Description=ProjectX Blockchain DAO
After=network.target
Wants=network.target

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
SyslogIdentifier=projectx
KillMode=mixed
KillSignal=SIGINT
TimeoutStopSec=5

# Environment
Environment=NODE_ENV=production
EnvironmentFile=/opt/projectx/.env

# Security
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=/opt/projectx

# Resource limits
LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
EOF

# Reload systemd and enable service
sudo systemctl daemon-reload
sudo systemctl enable projectx
```

### 3. Configure Nginx Reverse Proxy

```bash
# Create Nginx configuration
sudo tee /etc/nginx/sites-available/projectx << EOF
server {
    listen 80;
    server_name YOUR_DOMAIN_OR_IP;
    
    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header Referrer-Policy "no-referrer-when-downgrade" always;
    add_header Content-Security-Policy "default-src 'self' http: https: data: blob: 'unsafe-inline'" always;
    
    # Serve static web files
    location / {
        root /var/www/html;
        try_files \$uri \$uri/ /index.html;
        
        # Cache static assets
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }
    
    # Proxy API requests to backend
    location /api/ {
        proxy_pass http://localhost:9000/;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_cache_bypass \$http_upgrade;
        
        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }
    
    # WebSocket support for real-time features
    location /dao/events {
        proxy_pass http://localhost:9000/dao/events;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
    
    # Health check endpoint
    location /health {
        proxy_pass http://localhost:9000/health;
        access_log off;
    }
}
EOF

# Enable the site
sudo ln -sf /etc/nginx/sites-available/projectx /etc/nginx/sites-enabled/
sudo rm -f /etc/nginx/sites-enabled/default

# Test and reload Nginx
sudo nginx -t
sudo systemctl reload nginx
```

## Application Startup

### 1. Start the Application

```bash
# Start ProjectX service
sudo systemctl start projectx

# Check status
sudo systemctl status projectx

# View logs
sudo journalctl -u projectx -f
```

### 2. Verify Application is Running

```bash
# Check if processes are running
ps aux | grep projectx

# Check listening ports
sudo netstat -tlnp | grep -E ':(3000|4000|5000|6000|9000)'

# Test API endpoint
curl http://localhost:9000/health

# Test from external
curl http://YOUR_INSTANCE_IP/api/health
```

### 3. Test Web Interface

Open browser and navigate to:
```
http://YOUR_INSTANCE_IP
```

You should see the ProjectX DAO web interface.

## Domain and SSL Setup

### 1. Configure Domain (Optional)

If you have a domain name:

1. **Update DNS Records:**
   ```
   Type: A
   Name: @
   Value: YOUR_INSTANCE_IP
   TTL: 300
   
   Type: A  
   Name: www
   Value: YOUR_INSTANCE_IP
   TTL: 300
   ```

2. **Update Nginx Configuration:**
   ```bash
   sudo sed -i 's/YOUR_DOMAIN_OR_IP/yourdomain.com www.yourdomain.com/g' /etc/nginx/sites-available/projectx
   sudo systemctl reload nginx
   ```

### 2. Install SSL Certificate (Let's Encrypt)

```bash
# Install Certbot
sudo apt install -y certbot python3-certbot-nginx

# Obtain SSL certificate
sudo certbot --nginx -d yourdomain.com -d www.yourdomain.com

# Test automatic renewal
sudo certbot renew --dry-run

# Set up automatic renewal
echo "0 12 * * * /usr/bin/certbot renew --quiet" | sudo crontab -
```

### 3. Update Security Group for HTTPS

Add HTTPS rule to security group:
```bash
aws ec2 authorize-security-group-ingress \
    --group-id sg-xxxxxxxxx \
    --protocol tcp \
    --port 443 \
    --cidr 0.0.0.0/0
```

## Monitoring and Logging

### 1. Set Up Log Rotation

```bash
# Create logrotate configuration
sudo tee /etc/logrotate.d/projectx << EOF
/var/log/projectx/*.log {
    daily
    missingok
    rotate 52
    compress
    delaycompress
    notifempty
    create 644 ubuntu ubuntu
    postrotate
        systemctl reload projectx
    endscript
}
EOF

# Create log directory
sudo mkdir -p /var/log/projectx
sudo chown ubuntu:ubuntu /var/log/projectx
```

### 2. Install Monitoring Tools

```bash
# Install htop for process monitoring
sudo apt install -y htop iotop nethogs

# Install CloudWatch agent (optional)
wget https://s3.amazonaws.com/amazoncloudwatch-agent/ubuntu/amd64/latest/amazon-cloudwatch-agent.deb
sudo dpkg -i amazon-cloudwatch-agent.deb
```

### 3. Set Up Health Checks

```bash
# Create health check script
tee /opt/projectx/health-check.sh << 'EOF'
#!/bin/bash

# Check if ProjectX is running
if ! pgrep -f "projectx" > /dev/null; then
    echo "ProjectX process not running"
    sudo systemctl restart projectx
    exit 1
fi

# Check API health
if ! curl -f http://localhost:9000/health > /dev/null 2>&1; then
    echo "API health check failed"
    sudo systemctl restart projectx
    exit 1
fi

echo "Health check passed"
exit 0
EOF

chmod +x /opt/projectx/health-check.sh

# Add to crontab
echo "*/5 * * * * /opt/projectx/health-check.sh >> /var/log/projectx/health-check.log 2>&1" | crontab -
```

## Backup and Recovery

### 1. Set Up Automated Backups

```bash
# Create backup script
tee /opt/projectx/backup.sh << 'EOF'
#!/bin/bash

BACKUP_DIR="/opt/backups"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="projectx_backup_$DATE.tar.gz"

# Create backup directory
mkdir -p $BACKUP_DIR

# Create backup
tar -czf $BACKUP_DIR/$BACKUP_FILE \
    --exclude='/opt/projectx/backend/projectx' \
    --exclude='/opt/projectx/node_modules' \
    --exclude='/opt/projectx/.git' \
    /opt/projectx \
    /etc/nginx/sites-available/projectx \
    /etc/systemd/system/projectx.service

# Upload to S3 (optional)
# aws s3 cp $BACKUP_DIR/$BACKUP_FILE s3://your-backup-bucket/

# Keep only last 7 backups
find $BACKUP_DIR -name "projectx_backup_*.tar.gz" -mtime +7 -delete

echo "Backup completed: $BACKUP_FILE"
EOF

chmod +x /opt/projectx/backup.sh

# Schedule daily backups
echo "0 2 * * * /opt/projectx/backup.sh >> /var/log/projectx/backup.log 2>&1" | crontab -
```

### 2. Create AMI Snapshot

```bash
# Create AMI from running instance
aws ec2 create-image \
    --instance-id i-xxxxxxxxx \
    --name "ProjectX-Backup-$(date +%Y%m%d)" \
    --description "ProjectX blockchain node backup" \
    --no-reboot
```

## Scaling and Load Balancing

### 1. Application Load Balancer Setup

```bash
# Create target group
aws elbv2 create-target-group \
    --name projectx-targets \
    --protocol HTTP \
    --port 80 \
    --vpc-id vpc-xxxxxxxxx \
    --health-check-path /health

# Create load balancer
aws elbv2 create-load-balancer \
    --name projectx-alb \
    --subnets subnet-xxxxxxxxx subnet-yyyyyyyyy \
    --security-groups sg-xxxxxxxxx
```

### 2. Auto Scaling Group

```bash
# Create launch template
aws ec2 create-launch-template \
    --launch-template-name projectx-template \
    --launch-template-data '{
        "ImageId":"ami-xxxxxxxxx",
        "InstanceType":"t3.medium",
        "KeyName":"projectx-keypair",
        "SecurityGroupIds":["sg-xxxxxxxxx"],
        "UserData":"'$(base64 -w 0 user-data.sh)'"
    }'

# Create auto scaling group
aws autoscaling create-auto-scaling-group \
    --auto-scaling-group-name projectx-asg \
    --launch-template LaunchTemplateName=projectx-template,Version=1 \
    --min-size 1 \
    --max-size 3 \
    --desired-capacity 2 \
    --target-group-arns arn:aws:elasticloadbalancing:region:account:targetgroup/projectx-targets/xxxxxxxxx \
    --vpc-zone-identifier "subnet-xxxxxxxxx,subnet-yyyyyyyyy"
```

### 3. Database Scaling (if applicable)

For production deployments, consider:

- **Amazon RDS**: Managed PostgreSQL/MySQL
- **Amazon DynamoDB**: NoSQL for high performance
- **Amazon ElastiCache**: Redis for caching

## Security Best Practices

### 1. System Hardening

```bash
# Disable root login
sudo sed -i 's/PermitRootLogin yes/PermitRootLogin no/' /etc/ssh/sshd_config

# Disable password authentication
sudo sed -i 's/#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config

# Change SSH port (optional)
sudo sed -i 's/#Port 22/Port 2222/' /etc/ssh/sshd_config

# Restart SSH service
sudo systemctl restart sshd

# Install fail2ban
sudo apt install -y fail2ban

# Configure fail2ban
sudo tee /etc/fail2ban/jail.local << EOF
[DEFAULT]
bantime = 3600
findtime = 600
maxretry = 3

[sshd]
enabled = true
port = ssh
filter = sshd
logpath = /var/log/auth.log
maxretry = 3
EOF

sudo systemctl enable fail2ban
sudo systemctl start fail2ban
```

### 2. Firewall Configuration

```bash
# Install and configure UFW
sudo ufw --force reset
sudo ufw default deny incoming
sudo ufw default allow outgoing

# Allow necessary ports
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw allow 3000/tcp  # Blockchain node
sudo ufw allow 9000/tcp  # API server

# Enable firewall
sudo ufw --force enable

# Check status
sudo ufw status verbose
```

### 3. Application Security

```bash
# Create non-root user for application
sudo useradd -r -s /bin/false projectx-app
sudo chown -R projectx-app:projectx-app /opt/projectx

# Update systemd service to use non-root user
sudo sed -i 's/User=ubuntu/User=projectx-app/' /etc/systemd/system/projectx.service
sudo sed -i 's/Group=ubuntu/Group=projectx-app/' /etc/systemd/system/projectx.service

# Reload and restart service
sudo systemctl daemon-reload
sudo systemctl restart projectx
```

### 4. Regular Security Updates

```bash
# Create update script
tee /opt/projectx/security-updates.sh << 'EOF'
#!/bin/bash

# Update package lists
apt update

# Install security updates
apt upgrade -y

# Clean up
apt autoremove -y
apt autoclean

# Restart services if needed
if [ -f /var/run/reboot-required ]; then
    echo "Reboot required after updates"
    # Optionally auto-reboot: shutdown -r +1
fi
EOF

chmod +x /opt/projectx/security-updates.sh

# Schedule weekly security updates
echo "0 3 * * 0 /opt/projectx/security-updates.sh >> /var/log/projectx/updates.log 2>&1" | sudo crontab -
```

## Cost Optimization

### 1. Instance Right-Sizing

Monitor and adjust instance types:

```bash
# Install CloudWatch agent for detailed metrics
sudo /opt/aws/amazon-cloudwatch-agent/bin/amazon-cloudwatch-agent-ctl \
    -a fetch-config -m ec2 -c file:/opt/aws/amazon-cloudwatch-agent/etc/amazon-cloudwatch-agent.json -s

# Use AWS Cost Explorer to analyze costs
# Consider Reserved Instances for long-term deployments
# Use Spot Instances for non-critical workloads
```

### 2. Storage Optimization

```bash
# Use gp3 volumes instead of gp2
aws ec2 modify-volume --volume-id vol-xxxxxxxxx --volume-type gp3

# Set up log compression and rotation
sudo apt install -y logrotate

# Clean up old logs and temporary files
find /var/log -name "*.log" -mtime +30 -delete
find /tmp -mtime +7 -delete
```

### 3. Network Cost Optimization

- Use CloudFront CDN for static assets
- Implement data compression in Nginx
- Use VPC endpoints for AWS services

### 4. Automated Cost Monitoring

```bash
# Create cost alert script
tee /opt/projectx/cost-monitor.sh << 'EOF'
#!/bin/bash

# Get current month costs
COST=$(aws ce get-cost-and-usage \
    --time-period Start=$(date -d "$(date +%Y-%m-01)" +%Y-%m-%d),End=$(date +%Y-%m-%d) \
    --granularity MONTHLY \
    --metrics BlendedCost \
    --query 'ResultsByTime[0].Total.BlendedCost.Amount' \
    --output text)

# Alert if cost exceeds threshold
THRESHOLD=100
if (( $(echo "$COST > $THRESHOLD" | bc -l) )); then
    echo "WARNING: Monthly cost $COST exceeds threshold $THRESHOLD"
    # Send notification (email, Slack, etc.)
fi
EOF

chmod +x /opt/projectx/cost-monitor.sh

# Run daily cost checks
echo "0 9 * * * /opt/projectx/cost-monitor.sh" | crontab -
```

## Troubleshooting

### 1. Common Issues and Solutions

**Issue: Application won't start**
```bash
# Check service status
sudo systemctl status projectx

# Check logs
sudo journalctl -u projectx -n 50

# Check if ports are in use
sudo netstat -tlnp | grep -E ':(3000|9000)'

# Restart service
sudo systemctl restart projectx
```

**Issue: High CPU/Memory usage**
```bash
# Monitor resources
htop
iotop
free -h

# Check application logs for errors
sudo journalctl -u projectx -f

# Consider scaling up instance type
```

**Issue: Network connectivity problems**
```bash
# Check security group rules
aws ec2 describe-security-groups --group-ids sg-xxxxxxxxx

# Test connectivity
telnet YOUR_INSTANCE_IP 3000
curl -v http://YOUR_INSTANCE_IP:9000/health

# Check firewall rules
sudo ufw status
```

### 2. Performance Tuning

```bash
# Optimize Go application
export GOGC=100
export GOMAXPROCS=$(nproc)

# Tune system parameters
echo 'net.core.somaxconn = 65535' | sudo tee -a /etc/sysctl.conf
echo 'net.ipv4.tcp_max_syn_backlog = 65535' | sudo tee -a /etc/sysctl.conf
sudo sysctl -p

# Optimize Nginx
sudo sed -i 's/worker_processes auto;/worker_processes $(nproc);/' /etc/nginx/nginx.conf
sudo systemctl reload nginx
```

### 3. Disaster Recovery

```bash
# Create recovery script
tee /opt/projectx/disaster-recovery.sh << 'EOF'
#!/bin/bash

echo "Starting disaster recovery process..."

# Stop services
sudo systemctl stop projectx nginx

# Restore from backup
LATEST_BACKUP=$(ls -t /opt/backups/projectx_backup_*.tar.gz | head -1)
if [ -n "$LATEST_BACKUP" ]; then
    echo "Restoring from: $LATEST_BACKUP"
    tar -xzf "$LATEST_BACKUP" -C /
else
    echo "No backup found!"
    exit 1
fi

# Rebuild application
cd /opt/projectx/backend
go build -o projectx main.go

# Restart services
sudo systemctl start projectx nginx

echo "Disaster recovery completed"
EOF

chmod +x /opt/projectx/disaster-recovery.sh
```

## Conclusion

This comprehensive guide covers deploying ProjectX DAO on AWS EC2 with production-ready configurations. Key points to remember:

1. **Security First**: Always implement proper security measures
2. **Monitor Everything**: Set up comprehensive monitoring and alerting
3. **Automate Operations**: Use scripts and automation for routine tasks
4. **Plan for Scale**: Design with growth in mind
5. **Cost Awareness**: Monitor and optimize costs regularly
6. **Backup Strategy**: Implement robust backup and recovery procedures

For additional support:
- AWS Documentation: https://docs.aws.amazon.com/
- ProjectX Repository: https://github.com/BOCK-CHAIN/BockChain
- AWS Support: Consider Business or Enterprise support plans

Remember to regularly update your deployment, monitor security advisories, and keep your infrastructure current with best practices.