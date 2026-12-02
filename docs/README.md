# Documentation

Read in this order when you are new to the repository:

1. [README](../README.md) — what the app does and how to build it.
2. [Feature contract](product/feature-breakdown.md) — the 62 F-IDs and their
   acceptance criteria. This is the acceptance source.
3. [Design contract](design/contract.json) — the token and geometry source the UI
   reads; `design/token-mapping.md` is its role table.
4. [Architecture](architecture.md) — the layers and the g60870 boundary.
5. [Development](development.md) — commands, test layers, screenshots and assets.
6. [Plan format](plan-format.md) — the YAML plan `iecscope run` executes.
7. [Agent conventions](../AGENTS.md) — repository rules for anyone changing this repo.

When two documents disagree, the more specific one wins:

| Question | Source |
| --- | --- |
| Is this behaviour accepted? | `product/feature-breakdown.md` |
| What colour, size or type step? | `design/contract.json` (then the canvas) |
| How is the window built? | `architecture.md` and the code it names |
| How do I run or verify it? | `development.md` |
| How do I change the repository? | `AGENTS.md` |

The design canvas lives in `artifacts/iecscope-mvp-桌面界面/project/`; it is the
visual source, and `DIRECTION.md` / `CONTRAST.md` are its evidence. A screen that
is not on the canvas is not implemented — draw it first.

The GitHub Pages landing page lives in `index.html` (English) and `zh/index.html`
(Chinese). Its design canvas is `artifacts/iecscope-落地页/project/`; `make site`
serves the page locally at `http://127.0.0.1:8000`.
