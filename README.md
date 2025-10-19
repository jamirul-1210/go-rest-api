# 🧩 Go REST API — Production-Grade Boilerplate (ServeMux + Clean Architecture)

A production-ready **Go REST API** built using the **standard `net/http` ServeMux**, following clean architecture principles.  
Includes configuration management, structured logging, middleware, and graceful shutdown — everything you need to start strong.

---

## ⚙️ Features

✅ Built with Go’s standard library — no heavy frameworks  
✅ Clean folder structure (`cmd`, `internal`)  
✅ Config management with [`envconfig`](https://github.com/kelseyhightower/envconfig)  
✅ Structured JSON logging via [`zerolog`](https://github.com/rs/zerolog)  
✅ Middleware support (request logging, response time)  
✅ Graceful shutdown on SIGINT/SIGTERM  
✅ Modular routing and handlers  
✅ Extensible foundation for databases, auth, and caching  

---

## 📂 Folder Structure

```
go-rest-api/
│
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
│
├── internal/
│   ├── app/
│   │   ├── server.go        # Server setup & graceful shutdown
│   │   └── routes.go        # Route registration
│   │
│   ├── config/
│   │   └── config.go        # Environment variables & validation
│   │
│   ├── logger/
│   │   └── logger.go        # zerolog configuration
│   │
│   ├── middleware/
│   │   └── logging.go       # Request logging middleware
│   │
│   ├── handlers/
│   │   ├── health_handler.go
│   │   └── user_handler.go
│   │
│   └── repository/
│       └── user_repo.go     # (Example placeholder for DB logic)
│
├── go.mod
└── go.sum
```

---

## 🚀 Getting Started

### 1️⃣ Clone the repository

```bash
git clone https://github.com/yourusername/go-rest-api.git
cd go-rest-api
```

### 2️⃣ Install dependencies

```bash
go mod tidy
```

### 3️⃣ Set environment variables

Create a `.env` file in the root or export variables manually.

```bash
export PORT=8080
export ENV=development
```

Defaults are:
- `PORT`: `8080`
- `ENV`: `development`

---

### 4️⃣ Run the server

```bash
go run ./cmd/server
```

Output:
```
INF Starting server on port 8080
```

Now visit 👉 [http://localhost:8080/health](http://localhost:8080/health)

Response:
```json
{ "status": "ok" }
```

---

## 🧰 Available Endpoints

| Method | Path     | Description          |
|--------|----------|----------------------|
| GET    | `/health` | Health check endpoint |

---

## 🧪 Running in Production

1. **Build binary**
   ```bash
   go build -o bin/server ./cmd/server
   ```

2. **Run**
   ```bash
   ./bin/server
   ```

3. **Logs**
   - JSON formatted in production
   - Human-readable console logs in development

---

## 🧼 Graceful Shutdown

- Handles `SIGINT` and `SIGTERM` signals
- Waits up to **10 seconds** for active connections to close before exit

---

## 🪵 Logging Example

```
INF request completed method=GET path=/health duration=200µs
```

---

## 🧱 Tech Stack

- **Go:** 1.22+
- **ServeMux:** Native router
- **envconfig:** Config validation
- **zerolog:** Structured logging

---

## 🧠 Next Steps

To evolve this API into a complete backend service:
- Add database layer (PostgreSQL, MySQL, MongoDB)
- Introduce service layer (business logic)
- Add JWT auth middleware
- Integrate Prometheus metrics
- Dockerize and deploy via CI/CD

---

## 🧑‍💻 Development Notes

- Follows [Clean Architecture](https://github.com/bxcodec/go-clean-arch) principles  
- No external HTTP router — relies purely on `net/http` for performance and simplicity  
- `internal/` structure prevents accidental imports across modules  

---

## 📜 License

MIT © 2025 [Jamirul Islam](https://github.com/jamirul-1210)

---

### 🏁 Commit Reference

```
feat(core): initialize production-grade Go REST API with ServeMux
```
