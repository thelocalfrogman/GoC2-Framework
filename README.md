# GoC2C-Framework

A simple Command and Control (C2) framework built in Go and Vue.js for **educational purposes**. This project was developed by following [Faan Rossouw's](https://www.faanross.com/) workshop [Let's Build a Simple C2 in Golang and Vue.js](https://www.faanross.com/antisyphon/workshop/moc/), as a hands-on exercise to deeply understand how C2 frameworks and networked applications function under the hood.

> **Disclaimer:** This project is strictly for educational and security research purposes. All credit for the original workshop content and code guidance goes to [Faan Rossouw](https://www.faanross.com/). If you're interested in offensive security tooling, I highly recommend checking out his workshop.

## What is a C2 Framework?

A **Command and Control (C2) framework** is a tool used in offensive security (penetration testing, red teaming) to manage compromised systems. It consists of:

- A **server** (the operator's machine) that listens for incoming connections and issues commands.
- An **agent** (deployed on a target machine) that calls back to the server, retrieves commands, executes them, and returns results.
- An **operator interface** (web UI, CLI, etc.) that allows a human to interact with connected agents.

C2 frameworks are a core component of adversary simulation and understanding how they work is critical for both red team operators and blue team defenders.

```mermaid
graph LR
    A["Operator (Web UI)"] -->|Issues Commands| B["C2 Server :7777"]
    B -->|Sends Commands in Response| C["Agent (Target Machine)"]
    C -->|HTTP Callback with UUID| B
    B -->|Displays Results| A

    style A fill:#6272a4,stroke:#f8f8f2,color:#f8f8f2
    style B fill:#ff5555,stroke:#f8f8f2,color:#f8f8f2
    style C fill:#50fa7b,stroke:#282a36,color:#282a36
```

---

## Project Architecture

Below is a detailed breakdown of how the server, agent, and UI components interact:

```mermaid
flowchart TB
    subgraph Server ["C2 Server (Go)"]
        direction TB
        L["Listener<br/>:7777"] --> R["Chi Router"]
        R --> MW["Middleware<br/>(UUID Extraction)"]
        MW --> H["Handlers<br/>(Process Request)"]
        H --> RESP["HTTP Response<br/>(Commands)"]
    end

    subgraph Agent ["Agent (Go)"]
        direction TB
        UUID["Generate UUID"] --> CFG["Load Config"]
        CFG --> LOOP["Run Loop"]
        LOOP --> CONN["Connect()"]
        CONN --> SEND["SendRequest()<br/>+ UUID Header"]
        SEND --> PROC["Process Response"]
        PROC --> SLEEP["Sleep + Jitter"]
        SLEEP --> LOOP
    end

    subgraph UI ["Web UI (Vue.js + Vite)"]
        direction TB
        VUE["Vue 3 App"] --> WSS["WebSocket Client<br/>(Planned)"]
    end

    Agent -->|"HTTP GET + X-Agent-ID Header"| Server
    Server -->|"Response Body"| Agent
    UI -.->|"WebSocket (Planned)"| Server

    style Server fill:#44475a,stroke:#ff5555,color:#f8f8f2
    style Agent fill:#44475a,stroke:#50fa7b,color:#f8f8f2
    style UI fill:#44475a,stroke:#bd93f9,color:#f8f8f2
```
---

## How It Works

### The Server

The server is the core of the C2 framework. It binds to `127.0.0.1:7777` and waits for agents to call back.

1. **Listener** - An HTTP server (`net/http`) binds to a port and waits for incoming connections.
2. **Router** - The [Chi](https://github.com/go-chi/chi) router directs incoming requests to the correct handler based on the URL path.
3. **Middleware** - Before a request reaches a handler, the UUID middleware extracts the agent's unique identifier from the `X-Agent-ID` header and injects it into the request context.
4. **Handler** - Processes the request, logs the agent UUID and endpoint hit, and sends back a response.
5. **Graceful Shutdown** - The server listens for `SIGINT`/`SIGTERM` signals to shut down cleanly rather than crashing.

```mermaid
sequenceDiagram
    participant A as Agent
    participant L as Listener (:7777)
    participant R as Chi Router
    participant MW as UUID Middleware
    participant H as RootHandler

    A->>L: HTTP GET / (X-Agent-ID: <uuid>)
    L->>R: Route request
    R->>MW: Apply middleware
    MW->>MW: Extract UUID from header
    MW->>H: Forward request with UUID in context
    H->>H: Log agent UUID & endpoint
    H->>A: Response: "Hello World!"
```

### The Agent

The agent is a lightweight client that runs on a target machine and continuously calls back to the server.

1. **UUID Generation** - On startup, the agent generates a unique UUID (`google/uuid`) to identify itself across all requests.
2. **Configuration** - Default settings are loaded: target host/port, sleep interval (5s), jitter (50%), request timeout (30s).
3. **Callback Loop** - The agent enters an infinite loop:
   - **Connect** to the server
   - **Send a request** with the UUID in the `X-Agent-ID` header
   - **Read the response** body
   - **Sleep** for a calculated duration (base sleep + random jitter)
   - **Repeat**
4. **Sleep with Jitter** - To avoid predictable, easily-detectable traffic patterns, a random jitter factor (0–50% of the sleep duration) is added to each callback interval. This means the agent calls back every 5–7.5 seconds rather than a fixed 5 seconds.
5. **Error Resilience** - If a connection or request fails, the agent logs the error and continues the loop rather than crashing.

### The Web UI

A Vue.js 3 application (built with Vite) serves as the operator interface. Currently a scaffold with a Dracula-themed layout. The plan is to connect it to the server via WebSockets for real-time agent management.

### Step-by-Step Development Actions

| Phase | Action Taken | Outcome |
|-------|-------------|---------|
| **1. Project Init** | Initialised Go module (`go mod init`), set up `cmd/` and `internal/` directory structure following Go project layout conventions. | Clean, idiomatic Go project skeleton ready for development. |
| **2. Server & Listener** | Built the HTTP server using `net/http`, integrated the Chi router, defined the root route and handler, implemented graceful shutdown via signal channels. | A functional server listening on port 7777 that logs incoming connections and responds to agents. |
| **3. Agent Foundation** | Created the `Agent` struct with `Start()`, `Stop()`, `Connect()`, and `SendRequest()` methods. Implemented the configuration system with sensible defaults. | A modular, configurable agent capable of establishing HTTP connections to the server. |
| **4. Agent Callback Loop** | Implemented the infinite `runLoop()` with connect → request → response → sleep cycle. Added error resilience so the agent continues on failure. | A persistent agent that continuously callbacks to the server, surviving connection drops. |
| **5. UUID & Middleware** | Integrated `google/uuid` for agent identification. Built custom HTTP middleware to extract the `X-Agent-ID` header and inject it into the request context. | Each agent is uniquely identifiable across all requests, enabling the server to track and manage multiple agents. |
| **6. Sleep & Jitter** | Implemented `CalculateSleepWithJitter()` to add a random 0–50% variance to the callback interval. | Agent traffic patterns are less predictable, demonstrating a fundamental evasion technique. |
| **7. Web UI** | Scaffolded a Vue.js 3 + Vite application with a Dracula colour theme as the operator interface. | Frontend foundation in place, ready for WebSocket integration and agent management panels. |
| **8. WebSocket Scaffold** | Created the WebSocket server struct and initialisation logic using `gorilla/websocket`. | Groundwork laid for real-time bidirectional communication between the UI and server. |

---

## Features Implemented

- **HTTP Listener** - Server binds to a configurable address and port, accepting agent callbacks
- **Chi Router with Middleware Pipeline** - Clean separation of routing, middleware, and handler logic
- **UUID-Based Agent Identification** - Each agent generates a unique ID, sent via custom HTTP headers
- **Agent Callback Loop** - Persistent polling loop with automatic reconnection on failure
- **Sleep with Jitter** - Randomised callback intervals (5–7.5s) to reduce traffic predictability
- **User-Agent Spoofing** - Agent mimics a standard browser User-Agent string
- **Graceful Shutdown** - Both server and agent handle `SIGINT`/`SIGTERM` for clean termination
- **Vue.js Operator UI** - Dracula-themed frontend scaffold (Vue 3 + Vite)
- **WebSocket Server** - Scaffold in place for real-time UI ↔ server communication

---

## Getting Started

### Prerequisites

- **Go** 1.24 or later
- **Node.js** 18+ and npm (for the web UI)

### Running the Server

```bash
go run cmd/server/main.go
```

The server will start listening on `127.0.0.1:7777`.

### Running the Agent

In a separate terminal:

```bash
go run cmd/agent/main.go
```

The agent will generate a UUID, connect to the server, and begin its callback loop. You should see log output on both the server (logging the agent's UUID and endpoint hits) and the agent (logging server responses).

### Running the Web UI

```bash
cd ui
npm install
npm run dev
```

The Vite development server will start (typically on `http://localhost:5173`).

---

## Key Learnings

Building this C2 framework provided deep, practical understanding of several important concepts:

### Go Language Fundamentals
- **Goroutines and Channels** - Used extensively for concurrent operations: the server listener runs in a goroutine while the main routine waits for shutdown signals; the agent's callback loop runs concurrently with signal handling. Channels (`sigChan`, `stopChan`) enable safe cross-routine communication.
- **Structs and Methods** - The `Agent` struct with receiver methods (`Start()`, `Stop()`, `Connect()`) demonstrated Go's approach to object-oriented design without classes.
- **Go Project Layout** - Following the `cmd/` and `internal/` convention for separating entry points from internal packages.

### Network Programming
- **HTTP Client/Server Architecture** - Building both sides of the HTTP conversation: the server with `net/http.ListenAndServe` and the agent with `http.Client.Do()`.
- **Custom Headers** - Using HTTP headers (`X-Agent-ID`) as a channel for metadata between agent and server.
- **Middleware Pattern** - How middleware intercepts requests before they reach handlers, enabling cross-cutting concerns like UUID extraction.

### Offensive Security Concepts
- **Callback-Based C2 Communication** - Understanding why agents *call back* to the server (rather than the server connecting outward) to bypass firewalls and NAT.
- **Sleep and Jitter** - Why fixed-interval callbacks are a detection risk, and how adding randomised jitter makes traffic patterns harder to fingerprint.
- **User-Agent Manipulation** - How agents blend into normal browser traffic by spoofing the User-Agent header.
- **Agent Persistence and Identification** - Why UUIDs are necessary for tracking agents across reconnections, and the limitation of generating them at runtime vs. embedding them at build time.

### Software Architecture
- **Separation of Concerns** - Keeping configuration, routing, middleware, and agent logic in separate packages.
- **Graceful Shutdown** - Using OS signal handling to allow clean termination rather than abrupt crashes.
- **Error Resilience** - Designing the agent loop to survive connection failures and continue operating.

---

## Future Work

- [ ] **Command Execution** - Enable the server to send OS commands to agents and receive output
- [ ] **WebSocket Integration** - Complete the WebSocket server for real-time UI updates
- [ ] **Operator Dashboard** - Build out the Vue.js UI with agent listing, command input, and response viewing
- [ ] **Embedded UUID (Go Embed)** - Embed the agent UUID at build time so it persists across restarts
- [ ] **Encrypted Communications** - Add TLS/HTTPS between agent and server
- [ ] **File Transfer** - Upload/download files between server and agents
- [ ] **Multiple Endpoints** - Add diverse callback endpoints to further reduce traffic predictability
- [ ] **Agent Fingerprinting** - Collect and display host information (OS, hostname, privileges) on check-in

---

*Built for learning. Built for understanding. Not built for malice.*
