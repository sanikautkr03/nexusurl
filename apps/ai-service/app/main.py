from fastapi import FastAPI
from prometheus_client import CONTENT_TYPE_LATEST, generate_latest
from starlette.responses import Response


app = FastAPI(title="NexusURL AI Service", version="0.1.0")


@app.get("/health")
def health() -> dict[str, str]:
    return {"service": "ai-service", "status": "healthy"}


@app.get("/live")
def live() -> dict[str, str]:
    return {"service": "ai-service", "status": "live"}


@app.get("/ready")
def ready() -> dict[str, str]:
    return {"service": "ai-service", "status": "ready"}


@app.get("/metrics")
def metrics() -> Response:
    return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)
