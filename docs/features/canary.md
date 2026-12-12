# 21. Canary rollout with auto-rollback

<ClientOnly><CanaryRollout/></ClientOnly>

Send a share of one route to another lane, and take it back automatically if that lane starts failing. Bucket = `crc32(<sticky key>) % 100 < percent`.
