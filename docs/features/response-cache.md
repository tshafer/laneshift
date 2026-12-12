# 22. Response cache with tag invalidation

<ClientOnly><ResponseCache/></ClientOnly>

The proxy can cache a route's responses and any lane (or PHP) can drop them by tag. Entry key `<prefix>laneshift:rcache:<sha1(method|host|path|sorted query|vary values)>`.
