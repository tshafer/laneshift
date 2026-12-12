# 16. SSE and WebSocket passthrough

<ClientOnly><StreamProxy/></ClientOnly>

The proxy flushes every lane write immediately, ends idle streams cleanly after `--stream-idle-timeout`, and tunnels WebSocket upgrades as raw bytes after the 101.
