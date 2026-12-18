# shop-pop

An agentic pipeline, and the static site it feeds, for a collection of
**products** with their offers from a whitelist of UK shops. A Claude skill reads a
product's screenshots, finds and checks its offers on the shops' own websites, and
saves it. The pipeline runs offline; no AI sits in the reader's path.

| Path                | Holds                                           |
| ------------------- | ----------------------------------------------- |
| `.claude/skills/`   | the pipeline's skills                           |
| `cmd/`, `internal/` | the Go tool: `search`, `fetch`, `add`, `export` |
| `data/`             | shops, categories and saved products            |
| `website/`          | the Astro site                                  |

```bash
just install # tools, npm packages and git hooks
just lint    # golangci-lint, eslint, astro check, prettier, shellcheck
just test    # go test and vitest
just build   # bin/shop-pop and website/dist/
just run     # run the site at http://localhost:4321
```

## Architecture

```mermaid
flowchart LR
    you([You]) -->|1. /shop-add| skill[Skill]
    you -.->|1. screenshot| skill

    skill -->|2. search| search[shop-pop search]
    search -->|3. links| skill

    skill -->|4. fetch| fetch[shop-pop fetch]
    fetch -->|5. offer| skill

    skill -->|6. add| add[shop-pop add]
    add -->|7. save| data[(data/products/*.json)]
    data -->|8. export| export[shop-pop export]
    export -->|9. JSON| site[Astro site]

    shops[(Shop websites)] --- search
    shops --- fetch
```
