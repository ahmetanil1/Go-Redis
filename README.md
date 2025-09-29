# Task Manager with Redis (Go)

## 🇬🇧 English

This project is a **simple task manager backend** built with **Go** and **Redis**.  
It demonstrates the following concepts:

- REST API with `net/http`
- In-memory repository for tasks
- Redis caching using `SET` and `GET`
- Redis publish/subscribe mechanism
- Logging middleware
- Graceful server shutdown with `context` and `os/signal`

> Note: I intentionally avoided using ready-made frameworks for routing or caching,  
> to understand the **core concepts of Go backend programming** and Redis integration.

### Features

- Create a task (`POST /tasks`)
- Retrieve a single task by title (`GET /tasks?title=...`)
- Retrieve all tasks (`GET /tasks`)
- Redis cache hit for faster retrieval
- Redis publish/subscribe to track newly added tasks



🇹🇷 Türkçe

Bu proje, Go ve Redis ile basit bir task manager backend uygulamasıdır.
Aşağıdaki konseptleri gösterir:
	•	net/http ile REST API
	•	Tasklar için in-memory repository
	•	Redis cache kullanımı (SET ve GET)
	•	Redis publish/subscribe mekanizması
	•	Logging middleware
	•	context ve os/signal ile graceful server shutdown

Not: Hazır routing veya caching kütüphaneleri kullanmadım,
Go backend ve Redis mantığını temelden anlamak için tüm işlevleri kendim yazdım.

Özellikler
	•	Task oluşturma (POST /tasks)
	•	Başlığa göre tek bir task çekme (GET /tasks?title=...)
	•	Tüm taskları listeleme (GET /tasks)
	•	Redis cache ile hızlı veri çekme
	•	Redis publish/subscribe ile yeni task takibi


  ### Project Structure - Proje Yapısı

task-manager/
│── cmd/
│   └── api/
│       └── main.go
│── internal/
│   ├── db/
│   │   └── redis.go
│   ├── handlers/
│   │   └── task_handler.go
│   ├── models/
│   │   └── task.go
│   ├── repos/
│   │   └── task_repository.go
│   └── services/
│       └── task_service.go
│── go.mod
│── .env

### Usage

1. Start Redis locally.
2. Run the Go server:

go run cmd/api/main.go

# Create a task
curl -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Learn Go","description":"Understand goroutines and channels","completed":false}'

# Get a single task
curl "http://localhost:8080/tasks?title=Learn%20Go"

# Get all tasks
curl http://localhost:8080/tasks


  
