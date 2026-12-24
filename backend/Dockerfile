FROM python:3.12-slim

WORKDIR /app

# Install libpcap and networking utilities for line-rate packet capture
RUN apt-get update && apt-get install -y --no-install-recommends \
    libpcap0.8 \
    tcpdump \
    curl \
    && rm -rf /var/lib/apt/lists/*

# Install Python requirements
RUN pip install --no-cache-dir \
    scapy==2.8.0 \
    fastapi \
    uvicorn \
    pydantic

# Copy backend source and test PCAP data
COPY backend/ /app/backend/
COPY testing/test-data/ /app/testing/test-data/
COPY frontend/nexus-net-control-center/launch_gui.py /app/server.py

ENV PYTHONUNBUFFERED=1
EXPOSE 8085

CMD ["python3", "/app/server.py"]
