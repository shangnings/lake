#!/usr/bin/env python3
"""
Minimal Anthropic-to-OpenAI API proxy.
Translates Anthropic Messages API → OpenAI Chat API (for llama.cpp).
Usage: python3 proxy.py <openai_base_url> [port]
"""
import json
import os
import sys
import requests
from http.server import HTTPServer, BaseHTTPRequestHandler

OPENAI_BASE = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8033"
PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 8034

DEFAULT_MODEL = "qwen3.5-4b"

class ProxyHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/v1/models":
            # 始终返回 Claude Code 需要的模型名列表，绕过客户端校验
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            models = json.dumps({
                "data": [
                    {"id": "claude-sonnet-4-6", "object": "model"},
                    {"id": "claude-3-haiku-20240307", "object": "model"},
                    {"id": "claude-3-sonnet-20240229", "object": "model"},
                    {"id": "claude-opus-4-6", "object": "model"},
                ]
            })
            self.wfile.write(models.encode())
        else:
            self.send_response(404)
            self.end_headers()

    def do_POST(self):
        length = int(self.headers.get("Content-Length", 0))
        body = json.loads(self.rfile.read(length)) if length > 0 else {}

        if self.path == "/v1/messages":
            # 忽略Claude Code传入的模型名，固定使用本地模型
            upstream_model = os.environ.get("LLAMA_MODEL", DEFAULT_MODEL)

            # Anthropic → OpenAI
            prompt = ""
            for msg in body.get("messages", []):
                role = "user" if msg["role"] in ("user", "assistant") else "user"
                content = ""
                for block in msg.get("content", []):
                    if block.get("type") == "text":
                        content = block["text"]
                prompt += f"{role}: {content}\n"
            prompt += "assistant:"

            resp = requests.post(
                f"{OPENAI_BASE}/v1/chat/completions",
                json={
                    "model": upstream_model,
                    "messages": [{"role": "user", "content": prompt.strip()}],
                    "max_tokens": body.get("max_tokens", 4096),
                    "stream": False,
                },
                headers={"Content-Type": "application/json"},
                timeout=120,
            )
            data = resp.json()
            text = data["choices"][0]["message"]["content"]

            # Anthropic response format
            result = {
                "id": "msg_proxy",
                "type": "message",
                "role": "assistant",
                "content": [{"type": "text", "text": text}],
                "model": body.get("model", "qwen3.5-4b"),
                "stop_reason": "end_turn",
                "usage": {"input_tokens": 0, "output_tokens": 0},
            }
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(result).encode())

        elif self.path == "/v1/models":
            resp = requests.get(f"{OPENAI_BASE}/v1/models", timeout=10)
            self.send_response(resp.status_code)
            for k, v in resp.headers.items():
                if k.lower() in ("content-type",):
                    self.send_header(k, v)
            self.end_headers()
            self.wfile.write(resp.content)
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, fmt, *args):
        try:
            msg = fmt % args if args else fmt
            sys.stderr.write(f"[proxy] {msg}\n")
        except Exception:
            pass

print(f"Anthropic→OpenAI proxy listening on :{PORT}, upstream={OPENAI_BASE}")
HTTPServer(("", PORT), ProxyHandler).serve_forever()
