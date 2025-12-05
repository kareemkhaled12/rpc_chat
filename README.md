# Go RPC Chat Application

A robust, terminal-based chat application built with Go's standard `net/rpc` library. This project demonstrates a bidirectional RPC architecture where clients can send messages to a central server, and the server can asynchronously push broadcasts back to connected clients.

## 🚀 Features

- **Bidirectional Communication**: Clients call server methods, and the server calls client methods for real-time updates.
- **Chat History**: New users automatically receive the full chat history upon joining.
- **System Notifications**: Automatic announcements when users join the chat.
- **Concurrency**: Handles multiple clients simultaneously using Go routines.
- **Pure Go**: Built using only the standard library (`net`, `net/rpc`), with no external dependencies.

## 📋 Prerequisites

- **Go 1.16+** (or any recent version of Go)

## 🛠️ Installation

1. Clone the repository or download the source code.
2. Navigate to the project directory:
   ```bash
   cd rpc-chat
   ```

## 📖 Usage

To run the chat system, you need to start one server instance and one or more client instances.

### 1. Start the Server

The server listens on port `5000` by default. It manages the chat history and active client connections.

```bash
go run server.go
```

*Output:*
```text
Chat server running on port 5000...
```

### 2. Start a Client

Open a new terminal window. Run the client by specifying a **Username** and a **Local Port**. The local port is required because the client starts its own RPC server to receive incoming messages from the main server.

**Syntax:**
```bash
go run client.go <USERNAME> <LOCAL_PORT>
```

**Example:**
```bash
go run client.go Alice 6001
```

### 3. Start Another Client

Open a third terminal window to simulate a second user. Ensure you use a **different** username and a **different** local port.

**Example:**
```bash
go run client.go Bob 6002
```

### Commands

- **Send Message**: Simply type your text and press Enter.
- **Exit**: Type `/exit` to leave the chat gracefully.

## 🏗️ Architecture

This application uses a **Callback RPC Pattern**:

1. **Handshake**: When a client starts, it listens on a specified local port (e.g., `6001`) and registers a `ClientHandler`.
2. **Join**: The client connects to the main server (`:5000`) and calls `ChatServer.Join`, passing its local address.
3. **Messaging**:
   - **Client -> Server**: When a user types a message, the client calls `ChatServer.SendMessage`.
   - **Server -> Client**: The server iterates through all connected clients and dials their local address to call `ClientHandler.Receive`, effectively pushing the message to them.

## 📄 License

This project is open-source and available under the MIT License.
