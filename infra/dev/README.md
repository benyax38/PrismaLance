# Desarrollo local

Coloca el archivo de variables aquí:

```text
infra/dev/.env
```

Desde esta carpeta ejecuta:

```bash
docker compose up --build
```

Si ejecutas Compose desde otra carpeta, indica explícitamente el archivo:

```bash
docker compose --env-file infra/dev/.env -f infra/dev/docker-compose.yml up --build
```

No guardes credenciales reales en `.env.example` ni las subas al repositorio.
