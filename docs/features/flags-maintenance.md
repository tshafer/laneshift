# 18. Feature flags and maintenance mode

<ClientOnly><FlagsMaintenance/></ClientOnly>

Two pieces of state that Laravel owns and every lane honours: `php artisan down` (the `storage/framework/down` file) and percentage feature flags stored at `<cache_prefix>laneshift:feature:<name>`, bucketed by `crc32("<name>:<user id>") % 100`.
