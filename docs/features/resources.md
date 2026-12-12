# 27. Resources and pagination

<ClientOnly><ResourcesPagination/></ClientOnly>

Lanes emit the same paginator JSON as Laravel: `paginate()` (LengthAware, with the windowed `links` array), `simple_paginate()` and `cursor_paginate()`, optionally wrapped as `Resource::collection` (`data`, `links`, `meta`).

```rust
let body = laneshift::paginate(items, total, per_page, page, "/api/users", &query);
```

```go
body := laneshift.Paginate(items, total, perPage, page, "/api/users", query)
```
