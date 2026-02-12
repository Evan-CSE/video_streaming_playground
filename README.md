# Video Streaming Service

A video streaming pipeline built with Go, utilizing an event-driven architecture for efficient video processing and HLS streaming.

## 🏗 Architecture

The system follows a clean architecture pattern and relies on microservices principles for scalability.

```mermaid
graph TD
    Client[Client / Frontend] -->|Upload Video| API[Go API Server]
    Client -->|Stream HLS| API
    
    API -->|Store Raw Video| MinIO[MinIO Storage]
    API -->|Metadata| MySQL[MySQL Database]
    API -->|Publish Event| RMQ[RabbitMQ]
    
    RMQ -->|Consume Event| Worker[Go Background Worker]
    Worker -->|Fetch Raw Video| MinIO
    Worker -->|FFmpeg Chunking| FFMPEG[FFmpeg Process]
    FFMPEG -->|Generate .m3u8 & .ts| Worker
    Worker -->|Upload Chunks| MinIO
    Worker -->|Update Status| MySQL
```

### Key Components

1.  **API Server (Gin)**: Handles HTTP requests for video uploads and streaming. It acts as a proxy for the HLS content stored in MinIO.
2.  **MinIO (Object Storage)**: Stores both raw uploaded videos and processed HLS chunks (`.m3u8` playlists and `.ts` segments).
3.  **RabbitMQ (Message Broker)**: Decouples the upload API from the heavy video processing logic.
4.  **MySQL (Database)**: Stores video metadata (Title, Status, MinIO Paths).
5.  **Worker Service**: Consumes messages from RabbitMQ to process videos in the background using **FFmpeg** to generate HLS streams.

## 🚀 Features

*   **Resumable Uploads**: (Planned/Extensible)
*   **Async Processing**: Video processing happens in the background without blocking the user.
*   **HLS Streaming**: Adaptive bitrate streaming support via HTTP Live Streaming protocol.
*   **Clean Architecture**: Separation of concerns (Controller, Service, Repository).
*   **Dockerized**: Fully containerized environment for easy development and deployment.
*   **Graceful Shutdown**: Handles OS signals to safely shut down services and workers.

## 🛠 Tech Stack

*   **Language**: Go (Golang) 1.22+
*   **Web Framework**: Gin
*   **Database**: MySQL / GORM
*   **Message Queue**: RabbitMQ
*   **Storage**: MinIO
*   **Video Processing**: FFmpeg
*   **Configuration**: Viper / JSON
*   **Logging**: `log/slog` (Structured Logging)

## ⚡ Getting Started

### Prerequisites

*   Docker & Docker Compose

### Running Locally

1.  **Clone the repository**
    ```bash
    git clone https://github.com/Evan-CSE/video_streaming_playground.git
    cd video_streaming_playground
    ```

2.  **Start Infrastructure & App**
    ```bash
    docker-compose -f deployments/docker-compose-local.yml up --build
    ```
    This starts:
    *   MySQL (Port 3306)
    *   RabbitMQ (Port 5672, UI: 15672)
    *   MinIO (Port 9000, Console: 9001)
    *   Video Streaming App (Port 8080)

3.  **Configuration**
    The app reads from `config/config.json`. The docker-compose file mounts this volume automatically.

### API Endpoints

#### 1. Upload Video
*   **URL**: `POST /api/video`
*   **Body**: `multipart/form-data` with key `file`.

```bash
curl -X POST http://localhost:8080/api/video \
  -F "file=@/path/to/your/video.mp4"
```

#### 2. Stream Video
*   **URL**: `GET /api/video/:objectName/index.m3u8`
*   **Description**: Returns the HLS playlist. The player will automatically request the `.ts` chunks from the same base URL.

```bash
# Example
http://localhost:8080/api/video/my_video_object_name/index.m3u8
```

## 📂 Project Structure

```
├── config/             # Configuration loader
├── controller/         # HTTP Handlers
├── deployments/        # Docker and Compose files
├── infrastructure/     # Database, MinIO, RabbitMQ connections
├── logger/             # Slog setup
├── model/              # Database structs
├── repository/         # Data access layer
├── routes/             # Gin route definitions
├── service/            # Business logic
├── worker/             # Background video processing
└── main.go             # Entry point
```
