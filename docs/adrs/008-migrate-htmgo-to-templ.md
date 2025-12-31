# ADR-008: Migrate from htmgo to templ

## Status

Accepted

## Context

We initially chose htmgo (ADR-002) for its type-safe Go components and HTMX integration. However, we encountered several limitations:

1. **Service locator pattern** - htmgo's dependency injection via `service.Get[T](ctx)` made testing difficult and obscured dependencies
2. **Auto-generated routing** - Routes were implicitly generated in `__htmgo/`, making it hard to understand and control URL structure
3. **Limited ecosystem** - Smaller community meant fewer resources for troubleshooting and learning
4. **Magic conventions** - File-based routing and auto-registration required learning htmgo-specific patterns

We evaluated templ (templ.guide) as an alternative:

- Explicit, type-safe HTML templating that compiles to Go
- No framework opinions on routing or dependency injection
- Growing ecosystem with active development
- Compatible with standard Go patterns and any router

## Decision

We migrated from htmgo to **templ** for HTML templating, combined with:

- **chi router** (already used by htmgo internally) for explicit route definitions
- **Handler closures** for dependency injection instead of service locator
- **Standard http.Handler** patterns throughout

The migration was done incrementally, allowing both frameworks to coexist temporarily.

## Implementation

### Directory Structure

```
templates/
├── layouts/     # Root layout, navbar (from pages/root.go)
├── pages/       # Full page templates
├── partials/    # HTMX fragment templates
└── components/  # Reusable UI components

internal/handler/
├── render.go          # Templ rendering + HTMX helpers
├── pages.go           # Page handlers
├── auth_partials.go   # Auth form handlers
├── settings_partials.go
├── question_partials.go
└── trade_partials.go
```

### Dependency Injection Pattern

Before (htmgo service locator):
```go
func MyPage(ctx *h.RequestContext) *h.Page {
    auth := service.Get[*service.AuthService](ctx.ServiceLocator())
    user, _ := auth.ValidateSession(ctx.Request.Context(), token)
    // ...
}
```

After (handler closures):
```go
type PageHandler struct {
    auth *service.AuthService
}

func (h *PageHandler) MyPage(w http.ResponseWriter, r *http.Request) {
    user, _ := h.auth.ValidateSession(r.Context(), token)
    Render(w, r, pages.MyPage(user))
}
```

### Routing

Before (auto-generated):
```
pages/login.go → /login (implicit)
partials/auth/login.go → /partials/auth/login (implicit)
```

After (explicit):
```go
r := chi.NewRouter()
r.Get("/login", pageHandler.Login)
r.Post("/partials/auth/login", authPartialHandler.SubmitLogin)
```

### Template Syntax

Before (htmgo):
```go
h.Div(
    h.Class("card"),
    h.If(err != nil, h.Text(err.Error())),
    h.List(items, func(item Item) *h.Element {
        return h.Div(h.Text(item.Name))
    }),
)
```

After (templ):
```go
<div class="card">
    if err != nil {
        { err.Error() }
    }
    for _, item := range items {
        <div>{ item.Name }</div>
    }
</div>
```

## Consequences

### Positive

- **Explicit dependencies** - Handler structs clearly show what services each handler needs
- **Testable** - Easy to mock dependencies by passing test implementations
- **Standard patterns** - Uses idiomatic Go; new developers don't need to learn framework-specific conventions
- **Visible routing** - All routes defined in one place in main.go
- **Better tooling** - templ has IDE support, LSP, and formatting tools
- **Larger community** - More resources, examples, and ecosystem integrations

### Negative

- **More boilerplate** - Must explicitly define routes and wire up handlers
- **Migration effort** - Required converting all pages, partials, and components
- **Two mental models** - If incrementally migrating, team needs to know both patterns temporarily

### Neutral

- **Same runtime behavior** - Both compile to Go; no performance difference
- **Same HTMX patterns** - Dynamic UI approach unchanged

## Files Removed

- `__htmgo/` - Auto-generated routing
- `htmgo.yml` - Framework configuration
- `pages/*.go` - Old htmgo pages
- `partials/**/*.go` - Old htmgo partials
- `components/*.go` - Old htmgo components

## References

- [templ documentation](https://templ.guide/)
- [ADR-002: htmgo selection](./002-htmgo-web-framework.md)
