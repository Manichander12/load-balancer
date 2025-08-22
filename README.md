# Scaling Basics – Go Load Balancer

This repository is part of my **System Design Learning Series**.  
the focus is on **Scaling Basics** and building a hands-on demo of **load balancing** using Go.

---

## 📘 Concepts Covered
- **Vertical vs Horizontal Scaling**
  - *Vertical Scaling*: Add more CPU/RAM to a single machine.
  - *Horizontal Scaling*: Add more machines/instances to distribute load.

- **Stateless vs Stateful Services**
  - *Stateless*: No session stored on server; easy to scale horizontally (e.g., REST API with JWT).
  - *Stateful*: Keeps session/state on server; harder to scale (e.g., chat server with active user connections).

- **Load Balancing Algorithms**
  - *Round Robin*: Requests are distributed one by one across servers.
  - *Least Connections*: Requests go to the server with the fewest active connections.

- **Tools**
  - **NGINX** – reverse proxy/load balancer
  - **HAProxy** – high-performance load balancer
  - **Custom Go Implementation** – shown in this repo

---

## 🛠 Implementation in Go
This repo contains:
- **backend1.go** → Simple HTTP server responding from Backend 1
- **backend2.go** → Simple HTTP server responding from Backend 2
- **main.go** → Custom load balancer using Round Robin

---

## 🚀 How to Run

### 1. Clone repo
```bash
git clone https://github.com/yourusername/go-loadbalancer.git
cd go-loadbalancer
