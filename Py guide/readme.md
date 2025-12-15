# Python tutorial for D0018E

This file serves as a brief guide for the setup of a small shopping list web app using Python Flask and Nginx. The purpose of this tutorial is to facilitate the understanding and development of the initial prototype of your project.

## Tech Stack

- **Backend**: Python Flask
- **Frontend**: HTML templates
- **Production Server**: Gunicorn
- **Web Server**: Nginx (reverse proxy)

## Project Structure

```
Py guide/
├── app.py              # Main Flask application
├── requirements.txt    # Python dependencies
├── gunicorn_config.py  # Gunicorn configuration
├── templates/
│   └── index.html      # HTML template
└── README.md           # This file
```

### What is Gunicorn?

**Gunicorn** (Green Unicorn) is a WSGI (Web Server Gateway Interface) HTTP server for Python.

**Why use it?**
- ✅ **Multi-worker** - Handles multiple requests simultaneously
- ✅ **Process management** - Automatically restarts crashed workers
- ✅ **Production-ready** - Battle-tested and reliable
- ✅ **Easy integration** - Works seamlessly with Flask

Think of Gunicorn as a **manager** that runs multiple copies of your Flask app, distributing requests among them.

### What is Nginx?

**Nginx** is a high-performance web server and reverse proxy.

**Why use it?**
- ✅ **Reverse Proxy** - Forwards requests to Gunicorn, hides internal structure
- ✅ **Load Balancing** - Distributes traffic across multiple Gunicorn instances
- ✅ **Static Files** - Serves CSS/JS/images directly (much faster than Python)
- ✅ **SSL/TLS** - Handles HTTPS encryption
- ✅ **Caching** - Stores frequently requested content
- ✅ **Security** - Protects against DDoS, rate limiting, etc.
- ✅ **Compression** - Reduces bandwidth usage

Think of Nginx as a **receptionist** that efficiently handles incoming requests before passing them to your application.

## Quick Start

### Prerequisites

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install python3 python3-pip python3-venv nginx -y
```

**macOS:**
```bash
brew install python nginx
```

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/yourusername/shopping-list.git
   cd shopping-list
   ```

2. **Create and activate virtual environment:**
   ```bash
   python3 -m venv venv
   source venv/bin/activate  # On Windows: venv\Scripts\activate
   ```

3. **Install dependencies:**
   ```bash
   pip install -r requirements.txt
   ```

4. **Run the development server:**
   ```bash
   python app.py
   ```

5. **Open your browser:**
   Visit `http://localhost:5000`

## Production Deployment

### Ubuntu/Debian

#### 1. Set Up the Application

```bash
# Clone to your preferred location
cd ~
git clone https://github.com/EricChiquitoG/D0018E.git
cd Py guide

# Set up virtual environment
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
```

#### 2. Configure Nginx

Create `/etc/nginx/sites-available/shopping-list`:

```bash
sudo nano /etc/nginx/sites-available/shopping-list
```

Add this configuration:

```nginx
server {
    listen 80;
    server_name your_domain;  # Replace with your domain or use _

    location / {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }

    location /static {
        alias /home/YOUR_USERNAME/shopping-list/static;  # Update this path
    }
}
```

Enable the site:

```bash
sudo ln -s /etc/nginx/sites-available/shopping-list /etc/nginx/sites-enabled/
sudo rm /etc/nginx/sites-enabled/default  # Remove default site
sudo nginx -t  # Test configuration
sudo systemctl restart nginx
```

#### 3. Create Systemd Service

Create `/etc/systemd/system/shopping-list.service`:

```bash
sudo nano /etc/systemd/system/shopping-list.service
```

Add this content (update paths with your username):

```ini
[Unit]
Description=Shopping List Flask Application
After=network.target

[Service]
User=YOUR_USERNAME
WorkingDirectory=/home/YOUR_USERNAME/shopping-list
Environment="PATH=/home/YOUR_USERNAME/shopping-list/venv/bin"
ExecStart=/home/YOUR_USERNAME/shopping-list/venv/bin/gunicorn -c gunicorn_config.py app:app
Restart=always

[Install]
WantedBy=multi-user.target
```

Start the service:

```bash
sudo systemctl daemon-reload
sudo systemctl enable shopping-list
sudo systemctl start shopping-list
sudo systemctl status shopping-list  # Check if running
```


### macOS

#### 1. Set Up the Application

```bash
cd ~
git clone https://github.com/EricChiquitoG/D0018E.git
cd shopping-list
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
```

#### 2. Configure Nginx

Edit the Nginx configuration:

```bash
nano /opt/homebrew/etc/nginx/nginx.conf
```
Or
```bash
vim /opt/homebrew/etc/nginx/nginx.conf
```


Add inside the `http` block:

```nginx
server {
    listen 8080;
    server_name localhost;

    location / {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location /static {
        alias /Users/YOUR_USERNAME/shopping-list/static;  # Update path
    }
}
```

#### 3. Start Services

**Terminal 1 - Start Gunicorn:**
```bash
cd ~/shopping-list
source venv/bin/activate
gunicorn -c gunicorn_config.py app:app
```

**Terminal 2 - Start Nginx:**
```bash
brew services start nginx
```

Visit `http://localhost:8080`

## API Endpoints

The application includes a REST API:

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/items` | Get all items |
| POST | `/add` | Add new item (form) |
| POST | `/toggle/<id>` | Toggle completed status |
| POST | `/delete/<id>` | Delete item |
| POST | `/clear` | Clear all items |

### Example API Usage

```bash
# Get all items
curl http://localhost:5000/api/items

# Response
[
  {
    "id": 1,
    "name": "Milk",
    "quantity": "2",
    "completed": false
  }
]
```

## Management Commands

### Ubuntu

```bash
# Application management
sudo systemctl start shopping-list      # Start app
sudo systemctl stop shopping-list       # Stop app
sudo systemctl restart shopping-list    # Restart app
sudo systemctl status shopping-list     # Check status

# View logs
sudo journalctl -u shopping-list -f

# Nginx management
sudo systemctl restart nginx
sudo nginx -t  # Test configuration
sudo tail -f /var/log/nginx/error.log
```

### macOS

```bash
# Nginx management
brew services start nginx
brew services stop nginx
brew services restart nginx
nginx -t  # Test configuration

# Application - run manually in terminal
cd ~/shopping-list
source venv/bin/activate
gunicorn -c gunicorn_config.py app:app
```

