FROM python:3.11-slim

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    TZ=Asia/Shanghai

RUN groupadd --system lake \
    && useradd --system --gid lake --create-home lake

WORKDIR /app

ARG PIP_INDEX_URL=https://pypi.org/simple

COPY services/chan-service/requirements.txt /app/requirements.txt
RUN --mount=type=cache,target=/root/.cache/pip \
    pip install --index-url=${PIP_INDEX_URL} -r /app/requirements.txt

COPY services/chan-service /app/services/chan-service
COPY tools/trading/chanpy_lib /app/tools/trading/chanpy_lib

RUN chown -R lake:lake /app

USER lake

WORKDIR /app/services/chan-service

EXPOSE 9081

CMD ["python", "main.py"]
