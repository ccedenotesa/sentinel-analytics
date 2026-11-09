# Makefile para gestión y pruebas de Sentinel Analytics EC

SHELL := /usr/bin/env bash
COMPOSE_CMD = COMPOSE_API_VERSION=1.51 docker compose

.PHONY: help up down restart logs test bench simulate clean secrets rotate-secrets smoke verify verify-full doctor context check-docs check-secrets fix-perms

help:
	@echo "Comandos disponibles:"
	@echo "  make secrets      - Genera .env, certificados TLS y credenciales htpasswd si no existen"
	@echo "  make rotate-secrets - Rota token, contraseña y certificado (destructivo)"
	@echo "  make up           - Construye y levanta los servicios en segundo plano con Docker"
	@echo "  make down         - Detiene y remueve los contenedores de Docker"
	@echo "  make restart      - Reinicia los contenedores"
	@echo "  make logs         - Muestra los logs en vivo del backend"
	@echo "  make test         - Ejecuta los tests unitarios en Go"
	@echo "  make smoke        - Ejecuta los smoke tests E2E"
	@echo "  make verify       - Sensores rápidos: tests, vet, build/lint, compose y docs"
	@echo "  make verify-full  - verify + smoke E2E"
	@echo "  make fix-perms    - Restringe permisos de data/ (700/600) y logs/ (750/640)"
	@echo "  make doctor       - Valida requisitos de despliegue y configuración de la VM"
	@echo "  make context      - Genera el bundle sanitizado para ChatGPT/Claude/Gemini"
	@echo "  make bench        - Ejecuta los benchmarks de rendimiento del parser"
	@echo "  make simulate     - Ejecuta simulación de tráfico y ataques (fuerza bruta, etc.)"
	@echo "  make clean        - Detiene contenedores y limpia volúmenes"

secrets:
	@bash scripts/gen-secrets.sh

rotate-secrets:
	@bash scripts/gen-secrets.sh --rotate

up:
	@if [ ! -f .env ]; then $(MAKE) secrets; fi
	@bash scripts/fix-perms.sh
	$(COMPOSE_CMD) up -d --build

fix-perms:
	@bash scripts/fix-perms.sh

smoke:
	@bash scripts/smoke.sh

verify:
	@bash scripts/verify.sh

verify-full: verify smoke

doctor:
	@bash scripts/doctor.sh

context:
	@bash scripts/build-chat-context.sh

check-docs:
	@bash scripts/check-docs.sh

check-secrets:
	@bash scripts/check-secrets.sh

down:
	$(COMPOSE_CMD) down

restart: down up

logs:
	docker compose logs -f sentinel-backend

test:
	go test ./cmd/... ./internal/... -v -count=1

bench:
	go test -bench=. -benchmem ./internal/parser/

simulate:
	python3 scripts/simulate_attacks.py --scenario brute_force --count 20 --delay 0.05

clean:
	$(COMPOSE_CMD) down -v
