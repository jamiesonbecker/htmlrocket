# Ideas

These are the next worthwhile directions after the current dev-server work.
They look useful, but they are product choices rather than obvious baseline
implementation work.

## Watcher Coalescing

Question:
Should repeated editor events be collapsed into a short debounce window so one
save only triggers one rebuild?

Why it matters:
- reduces noisy double rebuilds from some editors
- changes dev feel more than architecture
- needs a deliberate behavior choice, not a blind implementation

## Browser Error UX

Question:
When a rebuild fails, should the browser badge only show status, or should it
also show a short visible error summary and let the last good page remain?

Why it matters:
- improves the current build-error state
- starts to define what the dev overlay should become
- easy to overbuild if this is not scoped tightly

## Server Header Policy

Question:
What header behavior should the built-in server use in dev mode versus plain
serve mode?

Candidates:
- strong no-cache in dev mode
- conservative content types and cache defaults in serve mode
- possibly explicit handling for `.html`, assets, and source maps later

Why it matters:
- affects browser behavior directly
- belongs in the server design, not as a patchwork later

## Graceful Shutdown

Question:
Do you want explicit signal handling so `Ctrl-C` shuts down the watcher and HTTP
server cleanly with a final log line?

Why it matters:
- useful polish
- not hard, but not essential to the current core

