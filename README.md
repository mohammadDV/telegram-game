# Telegram Game Bot

A Telegram bot built in Go that provides a concurrent quiz/trivia game platform. The bot matches players into lobbies and asks questions to all participants simultaneously. At the end of each game session, it determines the winner based on who answered the most questions correctly. The platform features intelligent matchmaking, real-time question distribution, and automatic scoring powered by Redis.

## Features

- **User Account Management**: Automatic user registration and profile management
- **Display Name Customization**: Users can set and edit their display names
- **Matchmaking System**: Redis-based matchmaking that pairs players into lobbies
- **Concurrent Question Platform**: Simultaneously asks questions to all players in a lobby
- **Real-time Scoring**: Tracks answers and determines winners based on correct responses
- **Lobby Management**: Create and manage game lobbies with participant tracking
- **Interactive UI**: Inline keyboard buttons for easy navigation
- **State Management**: Context-aware conversation handling with TelePrompt

## Architecture

The project follows a clean architecture pattern with clear separation of concerns:

```
├── cmd/              # CLI commands (serve, etc.)
├── internal/
│   ├── entity/       # Domain entities (Account, Lobby)
│   ├── repository/   # Data access layer (Redis implementations)
│   ├── service/      # Business logic layer
│   ├── telegram/     # Telegram bot handlers and middleware
│   └── machmaking/   # Matchmaking logic with Redis Lua scripts
└── pkg/              # Shared packages
```

## Prerequisites

- Go 1.25.3 or higher
- Redis server
- Docker and Docker Compose (optional, for containerized deployment)
- Telegram Bot API token (get one from [@BotFather](https://t.me/botfather))

## Installation

### Local Development

1. Clone the repository:

```bash
git clone https://github.com/mohammaddv/telegram-game.git
cd telegram-game
```

2. Install dependencies:

```bash
go mod download
```

3. Create a `.env` file in the root directory:

```env
REDIS_URL=localhost:6379
BOT_API=your_telegram_bot_token_here
```

4. Start Redis (if not already running):

```bash
# Using Docker
docker run -d -p 6379:6379 redis:latest

# Or using your system's package manager
# macOS: brew install redis && brew services start redis
# Ubuntu: sudo apt-get install redis-server && sudo systemctl start redis
```

5. Run the application:

```bash
go run main.go serve
```

### Docker Deployment

1. Create a `.env` file with your configuration:

```env
REDIS_URL=redis:6379
BOT_API=your_telegram_bot_token_here
```

2. Build and run using Docker Compose:

```bash
make run
# or
docker compose up -d --build
```

This will start both the Redis container and the application container.

## Usage

### Bot Commands

- `/start` - Start the bot and register/create your account
- Inline buttons:
  - **Edit Display Name** - Change your display name
  - **Join Matchmaking** - Join the matchmaking queue to find a game

### How It Works

1. **First Time Users**: When a user sends `/start` for the first time, they'll be prompted to enter a display name.

2. **Matchmaking**: Users can click the "Join Matchmaking" button to enter the matchmaking queue. The system will:

   - Try to find an existing lobby with available slots
   - If no lobby is available, wait for another player (with a timeout)
   - Create a new lobby when a match is found
   - Support up to 2 players per lobby (configurable)

3. **Game Session**: Once players are matched into a lobby, the game begins:

   - Questions are sent to all participants concurrently
   - Players compete to answer questions as quickly and accurately as possible
   - The system tracks each player's answers and response times
   - At the end of the time limit, the game calculates scores

4. **Results & Winner**: After the game session ends:
   - The bot displays who answered the most questions correctly
   - Shows the winner and final scores for all participants
   - Players can then join a new matchmaking queue for another game

## Configuration

### Environment Variables

- `REDIS_URL` - Redis connection string (format: `host:port`)
- `BOT_API` - Telegram Bot API token

### Matchmaking Settings

The matchmaking system can be configured in `internal/machmaking/consts.go`:

- `MaxLobbyMembers` - Maximum number of players per lobby (default: 2)

## Development

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run service tests
make test-service

# Run entity tests
make test-entity

# Run integration tests
make test-integration
```

### Project Structure

- **Entities**: Domain models (`Account`, `Lobby`)
- **Repositories**: Data persistence layer using Redis
- **Services**: Business logic and application services
- **Telegram**: Bot handlers, middleware, and state management
- **Matchmaking**: Redis-based matchmaking with Lua scripts for atomic operations

## Technology Stack

- **Go 1.25.3** - Programming language
- **Telebot v3** - Telegram Bot API framework
- **Redis/Rueidis** - Data storage and matchmaking queue
- **Cobra** - CLI framework
- **Logrus** - Structured logging
- **Docker** - Containerization

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

See the [LICENSE](LICENSE) file for details.

## Author

Mohammad DV
