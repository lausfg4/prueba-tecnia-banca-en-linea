# 🏦 Sistema de Banca en Línea

Este proyecto es una plataforma de banca en línea diseñada con una arquitectura moderna de alta disponibilidad, integrando una base de datos distribuida inmutable para transacciones financieras y un agente de Inteligencia Artificial (LLM) nativo capaz de entender comandos financieros en lenguaje natural.

## 🚀 Tecnologías Utilizadas

- **Backend:** Go (Golang) + Gin Framework
- **Base de Datos Relacional:** PostgreSQL (Usuarios, autenticación, historial legible)
- **Base de Datos Financiera:** TigerBeetle (Motor contable distribuido e inmutable para el manejo de saldos y transacciones estrictas)
- **Frontend:** React + Vite + TailwindCSS
- **IA:** Integración con LLMs vía OpenRouter usando **Model Context Protocol (MCP)** para exposición estandarizada de herramientas (tools).
- **Infraestructura:** Docker & Docker Compose

## 🏗️ Arquitectura Dual con TigerBeetle

El núcleo del sistema emplea un diseño de "Arquitectura Dual" para garantizar seguridad transaccional a nivel bancario:

1. **PostgreSQL (Capa de Estado):** Almacena información mutable como credenciales de usuarios, emails y registros de auditoría (logs) de las transacciones.
2. **TigerBeetle (Capa de Contabilidad):** Es la fuente de la verdad para el dinero. Se encarga exclusivamente de mantener las cuentas (Ledgers) y ejecutar transferencias atómicas (Transfers). 
   - **Reglas Estrictas:** Utilizamos las banderas nativas de TigerBeetle (`DebitsMustNotExceedCredits` / `CreditsMustNotExceedDebits`) para evitar sobregiros por diseño a nivel de base de datos. Si una transacción dejaría a un usuario en saldo negativo, TigerBeetle la rechaza atómicamente antes de que toque PostgreSQL.

## ⚙️ Variables de Entorno

Antes de correr el proyecto, asegúrate de configurar tu archivo de variables de entorno. Puedes copiar el archivo de ejemplo:

```bash
cp .env.example .env
```

Las variables requeridas en `.env` son:
- `OPENROUTER_API_KEY`: Tu clave de OpenRouter para habilitar el agente de Inteligencia Artificial del chat. (Si no tienes una, el chat responderá con errores, pero el resto de la banca funcionará).

*Nota: Las credenciales de base de datos están auto-configuradas en el `docker-compose.yml` para facilitar la evaluación.*

## 🐳 Instrucciones de Ejecución (Docker)

El proyecto está completamente dockerizado. Para levantar todos los servicios (Backend, Frontend, PostgreSQL y TigerBeetle) en un solo comando:

```bash
# 1. Asegúrate de estar en la raíz del proyecto
# 2. Levanta la infraestructura
docker-compose up --build
```

- **Frontend (Web):** Disponible en [http://localhost:5173](http://localhost:5173)
- **Backend (API):** Disponible en [http://localhost:8080](http://localhost:8080)

### 🗄️ Inicializar Datos de Prueba (Seeder)

Si deseas probar la aplicación sin registrar cuentas manualmente, puedes ejecutar el Seeder que poblará PostgreSQL y TigerBeetle con cuentas pre-cargadas:

```bash
docker-compose run --rm seeder
```

## 🔐 Credenciales de Prueba

Si utilizaste el comando `seeder` mencionado arriba, puedes iniciar sesión con las siguientes cuentas de prueba:

- **Usuario 1 (Con saldo de $500.00):**
  - **Email:** user1@example.com
  - **Password:** password123

- **Usuario 2 (Con saldo de $200.00):**
  - **Email:** user2@example.com
  - **Password:** password123

## 🧠 Características Principales

- **Chatbot Inteligente (MCP):** Pregúntale a la IA *"¿Cuál es mi saldo?"*, *"Muéstrame mis últimos movimientos"*, o *"Transfiérele $50 a user2@example.com"*. El asistente preparará la transacción atómicamente para tu confirmación.
- **Seguridad Antispam & Rate Limiting:** Protección activa contra ataques de fuerza bruta en los inicios de sesión (bloqueo estricto a los 5 intentos) y detección de doble-gasto accidental.
- **Cierre por inactividad:** Sesión segura expirable automáticamente a los 5 minutos de inactividad física.
- **Exportación de Historial:** Exportación en un clic a formato CSV directamente desde el dashboard.