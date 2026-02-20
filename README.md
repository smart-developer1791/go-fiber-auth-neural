# 🧠 Neural Network Synapse Authentication

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org)
[![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)](https://gofiber.io)
[![GORM](https://img.shields.io/badge/GORM-SQLite-336791?style=for-the-badge&logo=sqlite&logoColor=white)](https://gorm.io)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind-3.x-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)](https://tailwindcss.com)
[![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)](https://alpinejs.dev)
[![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)](https://render.com)

> 🌐 Immersive brain-inspired authentication system with firing neurons, pulsing synapses, signal propagation waves, and organic neural aesthetics.

## ✨ Features

- 🧬 **Neural Network Background** — Animated neurons with synaptic connections
- ⚡ **Signal Propagation** — Visual pulses traveling along neural pathways
- 🎯 **Real-time Validation** — Async field validation without page reload
- 💪 **Password Strength Meter** — 5-level neural signal strength indicator
- 🔐 **Secure Auth** — bcrypt password hashing with session management
- 📱 **Fully Responsive** — Works on all devices
- 🚀 **Zero CGO** — Pure Go SQLite driver (Windows/Mac/Linux ready)

## 🛠️ Tech Stack

| Technology | Purpose |
|------------|---------|
| **Go Fiber** | High-performance web framework |
| **GORM** | ORM with Pure Go SQLite |
| **Alpine.js** | Reactive UI without build step |
| **Tailwind CSS** | Utility-first styling |
| **bcrypt** | Secure password hashing |

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-neural
cd go-fiber-auth-neural
```

Install dependencies and run:

```bash
go mod tidy
go run .
```

Open [http://localhost:3000](http://localhost:3000)

## 🔑 Demo Credentials

| Field | Value |
|-------|-------|
| **Phone** | `+1 (555) 987-6543` |
| **Password** | `neural123` |

## 📁 Project Structure

```text
go-fiber-auth-neural/
├── main.go              # Fiber app, routes, auth logic
├── templates/
│   ├── login.html       # Neural-themed login page
│   ├── register.html    # Neural-themed registration
│   └── dashboard.html   # Post-auth dashboard
├── render.yaml          # Render deployment config
├── .gitignore
└── README.md
```

## 🎨 Visual Effects

| Effect | Description |
|--------|-------------|
| 🔵 **Pulsing Neurons** | SVG circles with glow animations |
| ⚡ **Synaptic Lines** | Animated connection paths |
| 🌊 **Brain Waves** | Sine wave header animation |
| ✨ **Floating Particles** | CSS-animated signal dots |
| 🔮 **Glassmorphism** | Frosted glass card effects |
| 💎 **Dendrite Rings** | Expanding circle animations |

## 🔒 Security Features

- ✅ bcrypt password hashing (cost factor 10)
- ✅ HTTP-only session cookies
- ✅ CSRF protection via same-site cookies
- ✅ Input sanitization
- ✅ SQL injection prevention (GORM)

## 📡 API Endpoints

| Method | Route | Description |
|--------|-------|-------------|
| `GET` | `/login` | Login page |
| `POST` | `/login` | Authenticate user |
| `GET` | `/register` | Registration page |
| `POST` | `/register` | Create new user |
| `POST` | `/validate/email` | Real-time email check |
| `POST` | `/validate/password` | Password strength check |
| `GET` | `/dashboard` | Protected dashboard |
| `POST` | `/logout` | Terminate session |

## 🌐 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3000` | Server port |

## 📦 Dependencies

```text
github.com/glebarez/sqlite
github.com/gofiber/fiber/v2
github.com/gofiber/fiber/v2/middleware/logger
github.com/gofiber/fiber/v2/middleware/session
github.com/gofiber/template/html/v2
golang.org/x/crypto
gorm.io/gorm
```

## 🤝 Contributing

Contributions welcome! Feel free to submit issues and PRs.

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
