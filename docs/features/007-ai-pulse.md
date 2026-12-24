# AI Pulse

## Overview

AI Pulse is an alternative mode for prediction questions where probability is driven by automated AI research rather than human trading. A background worker periodically searches the web for relevant information, analyzes findings using an LLM, and updates the question's probability with reasoning and sources.

This provides "always-on" intelligence for questions where:
- Human participation may be low (cold-start problem)
- External data is more relevant than internal intuition
- Continuous monitoring is valuable (competitor tracking, market trends)

## Question Modes

Questions can operate in one of two modes:

| Mode | Probability Driver | Update Trigger | Use Case |
|------|-------------------|----------------|----------|
| **Market** | Human trades via LMSR | On-demand (each trade) | Internal milestones, culture, gut feel |
| **Pulse** | AI research agent | Scheduled (configurable interval) | Competitor moves, market trends, tech news |

## Pulse Update Cycle

The worker runs a "Sense-Analyze-Update" loop:

1. **Search**: Query Tavily API with the question title to find recent, relevant information
2. **Analyze**: Send search results + question context + previous updates to OpenAI for probability inference
3. **Store**: Save the new probability, reasoning, and sources to `pulse_updates` table
4. **Update**: Set `current_probability` on the question

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Tavily    │────▶│   OpenAI    │────▶│  Database   │────▶│  Question   │
│   Search    │     │   Analyze   │     │   Store     │     │   Update    │
└─────────────┘     └─────────────┘     └─────────────┘     └─────────────┘
```

## Technical Implementation

### Worker Architecture

The pulse worker is a **separate process** (`cmd/worker/main.go`) that:
- Runs independently of the web server
- Connects to the same database
- Executes on a configurable interval (default: 1 hour)
- Processes all open pulse-mode questions sequentially
- Handles graceful shutdown on SIGINT/SIGTERM

```go
ticker := time.NewTicker(cfg.PulseInterval)
for range ticker.C {
    questions := queries.ListOpenPulseQuestions(ctx)
    for _, q := range questions {
        pulseService.ProcessQuestion(ctx, q)
    }
}
```

### API Integrations

Both APIs are called via raw HTTP (no SDK dependencies):

**Tavily Search API**
- Endpoint: `POST https://api.tavily.com/search`
- Returns: Ranked search results with titles, URLs, content snippets
- Config: `TAVILY_API_KEY` environment variable

**OpenAI Chat API**
- Endpoint: `POST https://api.openai.com/v1/chat/completions`
- Model: `gpt-6-luna` by default, set with `OPENAI_MODEL` (cost-effective for high-frequency updates)
- Returns: JSON with `probability` (0-100) and `reasoning` (2-3 sentences)
- Config: `OPENAI_API_KEY` environment variable

### Prompt Structure

The LLM receives:
1. **System prompt**: Forecasting expert persona with calibration guidance
2. **User prompt**: Today's date, resolution deadline, question title, description, search results, previous updates

Response format:
```json
{"probability": 72, "reasoning": "Recent documentation on the competitor's dev portal suggests Q1 timeline. However, their history of delays warrants some skepticism."}
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENAI_API_KEY` | (required) | OpenAI API key |
| `OPENAI_MODEL` | `gpt-6-luna` | OpenAI model used for analysis |
| `TAVILY_API_KEY` | (required) | Tavily API key |
| `PULSE_INTERVAL` | `1h` | Time between update cycles |

## Running the Worker

### Local Development

```bash
# Terminal 1 - Database
make db-up

# Terminal 2 - Worker
export OPENAI_API_KEY=sk-...
export TAVILY_API_KEY=tvly-...
make worker
```

### Docker Compose

```bash
# Add API keys to .env file, then:
docker compose up -d
```

## Routes

No new HTTP routes - the worker operates independently. Future work may add:
- SSE endpoint for real-time UI updates
- Research log page for viewing pulse history

## Files

### Backend
- `cmd/server/main.go` - Web server entry point
- `cmd/worker/main.go` - Worker entry point with ticker loop
- `internal/service/pulse.go` - PulseService with Search, Analyze, ProcessQuestion
- `internal/config/config.go` - API key and interval configuration

### Database
- `internal/db/migrations/007_add_pulse_mode.sql` - Adds `mode` and `current_probability` to questions
- `internal/db/migrations/008_create_pulse_updates.sql` - Creates pulse_updates table
- `internal/db/queries/pulse_updates.sql` - CRUD for pulse updates
- `internal/db/queries/questions.sql` - ListOpenPulseQuestions, UpdateQuestionProbability

### Infrastructure
- `docker-compose.yml` - Worker service definition (for local dev)
- `Dockerfile.server` - Multi-stage build for web server
- `Dockerfile.worker` - Multi-stage build for worker
- `Makefile` - `worker`, `build-worker`, `up`, `down`, `logs-worker` targets

## Data Model

### Question (modified)
New columns:
- `mode` - "market" or "pulse" (default: "market")
- `current_probability` - Latest probability value (0-100, default: 50)

### PulseUpdate (new)
Immutable research log entries:
- `id` - UUID primary key
- `question_id` - Foreign key to questions
- `probability` - Probability at time of update (0-100)
- `reasoning` - 2-3 sentence explanation
- `sources` - Array of URLs from search results
- `created_at` - Timestamp

## Error Handling

The worker continues processing even if individual questions fail:
- **Search failure**: Proceeds with analysis using only question context
- **Analysis failure**: Logs error, skips to next question
- **Database failure**: Logs error, skips to next question

Rate limiting between questions (2 second delay) prevents API throttling.

## MVP Constraints

- **No UI for mode selection**: Questions default to "market" mode; pulse questions must be created via database
- **No real-time updates**: UI doesn't auto-refresh when pulse updates occur (SSE planned for V1+)
- **Fixed interval**: All pulse questions share the same update interval
- **No hybrid mode**: Questions are either fully market-driven or fully AI-driven

## Future Enhancements

1. **UI for pulse mode**: Mode selector in question creation form
2. **Research log page**: Timeline view of all pulse updates for a question
3. **SSE for live updates**: Push updates to connected clients
4. **Configurable intervals**: Per-question update frequency
5. **Hybrid mode**: Allow trading against AI-set probabilities
6. **Internal knowledge bases**: Connect to company docs, Slack, etc.
