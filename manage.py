#!/usr/bin/env python3
"""
D3-Mail Service Management Script

Usage:
    python manage.py init              - Initialize all services (download deps, build)
    python manage.py build             - Build all Go services
    python manage.py start             - Start all services
    python manage.py stop              - Stop all services
    python manage.py restart           - Restart all services
    python manage.py status             - Show status of all services
    python manage.py start <service>    - Start specific service
    python manage.py stop <service>     - Stop specific service
    python manage.py logs <service>    - Show logs for a service
    python manage.py health             - Check health of all services
"""

import os
import sys
import subprocess
import time
import signal
import requests
from pathlib import Path

SERVICES = {
    "auth-service": {
        "port": 8081,
        "path": "services/auth-service",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8081/health"
    },
    "api-gateway": {
        "port": 8080,
        "path": "services/api-gateway",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8080/health"
    },
    "frontend": {
        "port": 3000,
        "path": "services/frontend",
        "cmd": "npm run dev",
        "health": "http://localhost:3000/health"
    },
    "smtp-service": {
        "port": 8082,
        "path": "services/smtp-service",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8082/health"
    },
    "queue-service": {
        "port": 8083,
        "path": "services/queue-service",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8083/health"
    },
    "domain-service": {
        "port": 8084,
        "path": "services/domain-service",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8084/health"
    },
    "transactional-service": {
        "port": 8085,
        "path": "services/transactional-service",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8085/health"
    },
    "marketing-service": {
        "port": 8086,
        "path": "services/marketing-service",
        "cmd": "go run ./cmd/main.go",
        "health": "http://localhost:8086/health"
    },
}

PROJECT_ROOT = Path(__file__).parent

class ServiceManager:
    def __init__(self):
        self.processes = {}
    
    def run_command(self, cmd, cwd=None, background=False):
        """Run a shell command"""
        cwd = cwd or PROJECT_ROOT
        if background:
            process = subprocess.Popen(
                cmd,
                shell=True,
                cwd=cwd,
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                start_new_session=True
            )
            return process
        else:
            result = subprocess.run(
                cmd,
                shell=True,
                cwd=cwd,
                capture_output=True,
                text=True
            )
            return result
    
    def init(self):
        """Initialize all services - install dependencies"""
        print("Initializing D3-Mail services...")
        
        # Initialize shared modules
        print("\n[1/5] Building shared modules...")
        for module in ["shared/config", "shared/models", "shared/database"]:
            mod_path = PROJECT_ROOT / module
            if mod_path.exists():
                self.run_command("go mod tidy", cwd=mod_path)
        
        # Initialize Go services
        print("\n[2/5] Initializing Go services...")
        for name, config in SERVICES.items():
            if config["path"]:
                svc_path = PROJECT_ROOT / config["path"]
                if svc_path.exists() and (svc_path / "go.mod").exists():
                    print(f"  - Initializing {name}...")
                    self.run_command("go mod tidy", cwd=svc_path)
        
        # Initialize frontend
        print("\n[3/5] Initializing frontend...")
        frontend_path = PROJECT_ROOT / "services/frontend"
        if frontend_path.exists():
            self.run_command("npm install", cwd=frontend_path)
        
        print("\n[4/5] Building services...")
        self.build()
        
        print("\n[5/5] Initialization complete!")
        print("\nTo start services, run:")
        print("  python manage.py start")
    
    def build(self):
        """Build all Go services"""
        print("Building services...")
        for name, config in SERVICES.items():
            svc_path = PROJECT_ROOT / config["path"]
            if svc_path.exists() and (svc_path / "go.mod").exists():
                output = svc_path / f"{name}.exe"
                print(f"  Building {name}...")
                self.run_command(f"go build -o {output} ./cmd/main.go", cwd=svc_path)
        print("Build complete!")
    
    def start_service(self, name):
        """Start a specific service"""
        if name not in SERVICES:
            print(f"Unknown service: {name}")
            return
        
        config = SERVICES[name]
        svc_path = PROJECT_ROOT / config["path"]
        
        print(f"Starting {name}...")
        process = self.run_command(config["cmd"], cwd=svc_path, background=True)
        self.processes[name] = process
        print(f"{name} started on port {config['port']}")
    
    def stop_service(self, name):
        """Stop a specific service"""
        if name in self.processes:
            print(f"Stopping {name}...")
            try:
                self.processes[name].terminate()
                self.processes[name].wait(timeout=5)
            except:
                self.processes[name].kill()
            del self.processes[name]
            print(f"{name} stopped")
        else:
            print(f"{name} is not running")
    
    def start(self):
        """Start all services"""
        print("Starting all services...")
        
        # Start in order: auth -> gateway -> others
        order = ["auth-service", "api-gateway", "frontend", 
                 "smtp-service", "queue-service", "domain-service",
                 "transactional-service", "marketing-service"]
        
        for name in order:
            if name in SERVICES:
                self.start_service(name)
                time.sleep(1)
        
        print("\nAll services started!")
        print("\nAccess points:")
        print("  - Frontend: http://localhost:3000")
        print("  - API Gateway: http://localhost:8080")
        print("  - Health: http://localhost:3000/health")
    
    def stop(self):
        """Stop all services"""
        print("Stopping all services...")
        for name in list(self.processes.keys()):
            self.stop_service(name)
        print("All services stopped")
    
    def status(self):
        """Show status of all services"""
        print("D3-Mail Service Status")
        print("=" * 50)
        
        for name, config in SERVICES.items():
            try:
                response = requests.get(config["health"], timeout=2)
                if response.status_code == 200:
                    status = "RUNNING"
                else:
                    status = f"ERROR ({response.status_code})"
            except:
                status = "STOPPED"
            
            print(f"{name:25} {status:15} (port {config['port']})")
    
    def health(self):
        """Check health of all services"""
        print("Checking service health...")
        
        for name, config in SERVICES.items():
            try:
                response = requests.get(config["health"], timeout=2)
                if response.status_code == 200:
                    data = response.json()
                    print(f"\n{name}:")
                    print(f"  Status: {data.get('status', 'unknown')}")
                    print(f"  Version: {data.get('version', 'unknown')}")
                    if data.get('errors'):
                        print(f"  Errors: {', '.join(data['errors'])}")
                    if data.get('warnings'):
                        print(f"  Warnings: {', '.join(data['warnings'])}")
                else:
                    print(f"\n{name}: ERROR ({response.status_code})")
            except Exception as e:
                print(f"\n{name}: NOT ACCESSIBLE")


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        sys.exit(1)
    
    manager = ServiceManager()
    command = sys.argv[1]
    
    if command == "init":
        manager.init()
    elif command == "build":
        manager.build()
    elif command == "start":
        if len(sys.argv) > 2:
            manager.start_service(sys.argv[2])
        else:
            manager.start()
    elif command == "stop":
        if len(sys.argv) > 2:
            manager.stop_service(sys.argv[2])
        else:
            manager.stop()
    elif command == "restart":
        manager.stop()
        time.sleep(2)
        manager.start()
    elif command == "status":
        manager.status()
    elif command == "health":
        manager.health()
    else:
        print(f"Unknown command: {command}")
        print(__doc__)
        sys.exit(1)


if __name__ == "__main__":
    main()
