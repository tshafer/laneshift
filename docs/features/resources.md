# 27. API resources and pagination

A lane can answer in the JSON a Laravel `JsonResource` and the three paginators produce.

| Call | Laravel | JSON |
|---|---|---|
| `resource.make(item)` / `collection(items)` | `new Resource($x)` / `Resource::collection($xs)` | `{"data": ...}` |
| `paginate(items, total, per_page, page, path, query)` | `paginate()` | `data`, `links{first,last,prev,next}`, `meta{current_page,from,last_page,links[],path,per_page,to,total}` |
| `simple_paginate(items, per_page, page, path, query)` | `simplePaginate()` | no total; `meta` has `next_page_url`, `prev_page_url` |
| `cursor_paginate(items, per_page, path, query, cursor, params)` | `cursorPaginate()` | `meta{next_cursor,prev_cursor,path,per_page}` |

Page links keep the request's other query parameters (`appends`) and add `page` last. The cursor is URL-safe base64 of JSON, so a cursor from Laravel works in a lane and the other way around. For `simple` and `cursor`, fetch `per_page + 1` rows: the extra row tells the paginator there is a next page.

::: code-group
```php [PHP]
return ProductResource::collection(Product::paginate(5));
```
```rust [Rust]
let page = laneshift::paginate(rows, total, 5, page_no, "https://shop.test/lane/rust/products", query);
Json(page)
```
```go [Go]
page := laneshift.Paginate(rows, total, 5, pageNo, "https://shop.test/lane/go/resources",
    laneshift.QueryParams(r.URL.RawQuery, "page"))
laneshift.WriteJSON(w, 200, page)
```
:::

Try it on the demo's [Pagination](/demo/resources) page.
# 27. Resources and pagination

<ClientOnly><ResourcesPagination/></ClientOnly>

Lanes emit the same paginator JSON as Laravel: `paginate()` (LengthAware, with the windowed `links` array), `simple_paginate()` and `cursor_paginate()`, optionally wrapped as `Resource::collection` (`data`, `links`, `meta`).

```rust
let body = laneshift::paginate(items, total, per_page, page, "/api/users", &query);
```

```go
body := laneshift.Paginate(items, total, perPage, page, "/api/users", query)
```
