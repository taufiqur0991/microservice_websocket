# Chat WebSocket Microservice (Golang + NATS + Podman)

Contoh **microservice chat sederhana** menggunakan **Golang WebSocket**, **NATS** sebagai message broker, dan dijalankan menggunakan **Podman Desktop (Windows)**.

Arsitektur ini mendukung **multi-replica** (service-chat-1, service-chat-2, dst), di mana semua client dapat saling chat **meskipun terhubung ke service yang berbeda**, karena komunikasi antar service dilakukan melalui **NATS**.

---

## 🧱 Arsitektur Singkat

```
Client A ──▶ Chat Service 1 ─┐
                            ├──▶ NATS ───▶ broadcast
Client B ──▶ Chat Service 2 ─┘
```

- Client terhubung via **WebSocket**
- Semua pesan dipublish ke **NATS subject `chat.global`**
- Semua service subscribe ke subject yang sama

---

## 📁 Struktur Project

```
MICROSERVICE_WEBSOCKET/
├─ main.go
├─ go.mod
├─ go.sum
├─ Dockerfile
├─ README.md
├─ screenshoot_1.png
├─ screenshoot_2.png
└─ k8s/
   ├─ nats.yaml
   ├─ chat-1.yaml
   └─ chat-2.yaml
```

---

## ⚙️ Prasyarat

- Windows 10 / 11
- **Podman Desktop** (sudah ter-install & running)
- Go (hanya untuk development lokal)
- Postman (untuk test WebSocket)

---

## 🐳 Build Image Chat Service

Masuk ke folder project:

```bash
podman build -t chat-nats .
```

Cek image:

```bash
podman images
```

Harus muncul:

```
localhost/chat-nats   latest
```

---

## 🚀 Menjalankan Service (Podman)

Project ini dijalankan menggunakan **`podman play kube`**.

### 1️⃣ Jalankan Pod & Container

```bash
podman play kube k8s/nats.yaml
podman play kube k8s/chat-1.yaml
podman play kube k8s/chat-2.yaml
```

Container yang akan berjalan:
- `nats`
- `chat-1` (service-chat-1)
- `chat-2` (service-chat-2)

Cek status:

```bash
podman ps
```

---

## 🌐 Port yang Digunakan

| Service | URL WebSocket |
|------|-----------------------------|
| Chat Service 1 | `ws://localhost:8081/ws` |
| Chat Service 2 | `ws://localhost:8082/ws` |

---

## 🧪 Testing Menggunakan Postman

Gunakan **Postman → New → WebSocket Request**.

### ▶️ Chat Service 1

- URL:
  ```
  ws://localhost:8081/ws
  ```
- Contoh payload:
  ```json
  {"from":"client-1","text":"halo dari service 1"}
  ```

📸 Screenshot:

![Chat Service 1](screenshoot_1.png)

---

### ▶️ Chat Service 2

- URL:
  ```
  ws://localhost:8082/ws
  ```
- Contoh payload:
  ```json
  {"from":"client-2","text":"halo dari service 2"}
  ```

📸 Screenshot:

![Chat Service 2](screenshoot_2.png)

---

## ✅ Hasil yang Diharapkan

- Client di **service 1** menerima pesan dari **service 2**
- Client di **service 2** menerima pesan dari **service 1**
- WebSocket **tidak terputus** saat JSON salah (server kirim error message)

---

## 🔁 Stop & Rebuild Service

### Matikan semua pod

```bash
podman play kube --down k8s/chat-1.yaml
podman play kube --down k8s/chat-2.yaml
podman play kube --down k8s/nats.yaml
```

### Build ulang image

```bash
podman build -t chat-nats .
```

### Jalankan kembali

```bash
podman play kube k8s/nats.yaml
podman play kube k8s/chat-1.yaml
podman play kube k8s/chat-2.yaml
```

---

## 🧹 Bersihkan Image Tidak Terpakai

```bash
podman image prune
```

Akan menghapus image `<none>:<none>` (dangling images).

---

## 📌 Catatan Teknis

- WebSocket menggunakan **gorilla/websocket**
- Message broker menggunakan **NATS (pub/sub)**
- Mendukung **horizontal scaling** (multi-replica)
- Cocok untuk:
  - Chat realtime
  - Game signaling
  - Notifikasi realtime

---

## 🚀 Pengembangan Selanjutnya

- Room / channel chat
- User presence (online/offline)
- NATS JetStream (history chat)
- Kubernetes Deployment + Service
- Auth ringan (tanpa JWT)

---

## 🧑‍💻 Author

Dibuat sebagai contoh **microservice WebSocket Golang** menggunakan **Podman + NATS**.

Happy hacking 🚀

