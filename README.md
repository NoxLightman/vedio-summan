# Video AI Summarizer

An AI-powered video summarization tool that generates timestamped chapter summaries from videos. Upload a local file or provide a YouTube/Bilibili URL to get AI-generated key points organized by video timestamp.

## Features

- **Multiple Input Sources**: Upload local video files or submit online video URLs
- **Multi-Platform Support**: Works with YouTube, Bilibili, and 100+ other platforms via yt-dlp
- **Timestamped Chapters**: AI automatically detects topic changes and creates chapters
- **Key Points**: Extracts 3-5 key points per chapter
- **Real-Time Progress**: SSE streaming for live processing updates
- **Modern Web UI**: Clean, responsive interface built with React

## Tech Stack

- **Backend**: Python FastAPI + Celery + Redis
- **AI Services**: OpenAI Whisper (transcription) + GPT-4o (summarization)
- **Video Processing**: yt-dlp + ffmpeg
- **Frontend**: React + Vite + TypeScript + Tailwind CSS
- **Database**: SQLite (dev) / PostgreSQL (prod)

## Quick Start

### Prerequisites

- Python 3.11+
- Node.js 20+
- Redis 7+
- OpenAI API key

### Local Development

1. **Clone and setup environment**

```bash
# Create .env file
cp backend/.env.example backend/.env
# Edit .env and add your OPENAI_API_KEY

# Install backend dependencies
cd backend
pip install -r requirements.txt

# Install frontend dependencies
cd ../front
npm install
```

2. **Start Redis** (required for Celery)

```bash
redis-server
```

3. **Start Backend**

```bash
cd backend
uvicorn app.main:app --reload --port 8080
```

4. **Start Celery Worker** (in another terminal)

```bash
cd backend
celery -A app.tasks.video_tasks worker --loglevel=info
```

5. **Start Frontend**

```bash
cd front
npm run dev
```

6. **Open in browser**

```
http://localhost:5173
```

### Docker Deployment

```bash
# Set your OpenAI API key
export OPENAI_API_KEY=your_key_here

# Start all services
docker-compose up -d
```

The application will be available at `http://localhost`

## Project Structure

```
vedio-summan/
├── backend/
│   ├── app/
│   │   ├── api/v1/          # API endpoints
│   │   ├── core/             # Config, database, storage
│   │   ├── models/           # SQLAlchemy models
│   │   ├── schemas/          # Pydantic schemas
│   │   ├── services/         # Business logic (transcription, summarization)
│   │   └── tasks/           # Celery tasks
│   ├── requirements.txt
│   └── Dockerfile
│
├── front/
│   ├── src/
│   │   ├── api/             # API client
│   │   ├── components/      # React components
│   │   ├── pages/           # Page components
│   │   ├── stores/          # Zustand state
│   │   └── types/           # TypeScript types
│   ├── package.json
│   └── Dockerfile
│
├── docker-compose.yml
├── Dockerfile.backend
├── Dockerfile.frontend
└── nginx/nginx.conf
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/videos/upload` | Upload local video |
| POST | `/api/v1/videos/url` | Submit video URL |
| GET | `/api/v1/videos` | List all videos |
| GET | `/api/v1/videos/{id}` | Get video details |
| DELETE | `/api/v1/videos/{id}` | Delete video |
| GET | `/api/v1/jobs/{id}` | Get job status |
| GET | `/api/v1/jobs/{id}/stream` | SSE progress stream |
| GET | `/api/v1/summaries/{video_id}` | Get video summary |
| GET | `/api/v1/health` | Health check |

## Processing Pipeline

```
1. Upload/Download → 2. Extract Audio → 3. Whisper Transcription
                                                      ↓
                                          4. GPT Chapter Detection
                                                      ↓
                                          5. GPT Summary Generation
                                                      ↓
                                                  6. Store
```

## License

MIT
# vedio-summan
