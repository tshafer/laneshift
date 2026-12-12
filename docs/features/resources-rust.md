# 27. API resources and pagination (Rust)

Laravel's response shapes without Eloquent: `Resource::make` / `collection` wrap in `{"data": ...}`, and the three paginators produce what `JsonResource::collection($paginator)` prints (`data`, `links`, `meta`), including the `...` page window of the length-aware paginator and Laravel's cursor encoding.

::: code-group
```php [PHP]
return ProductResource::collection(Product::orderBy('id')->paginate(15)->withQueryString());
```
```rust [Rust]
use laneshift::resource::{self, Resource, Cursor};

Resource::make(json!({"id": 1}));                 // {"data": {"id": 1}}
Resource::collection(rows);                       // {"data": [...]}

// length aware: this page's rows + the total. `query` = the request's query without `page` (withQueryString)
resource::paginate(rows, total, per_page, page, "https://app.test/api/products", &query);
// simple: fetch per_page + 1 rows; the extra one only tells it there is a next page
resource::simple_paginate(rows, per_page, page, path, &query);
// cursor: rows in query order (per_page + 1), the decoded cursor from ?cursor=, and the order-by columns
resource::cursor_paginate(rows, per_page, Cursor::decode(&cursor_param).as_ref(), &["id"], path, &query);
```
```go [Go]
q := laneshift.QueryParams(r.URL.RawQuery, "page") // ordered, without `page` (withQueryString)
laneshift.Paginate(rows, total, perPage, page, path, q)
laneshift.SimplePaginate(rows, perPage, page, path, q)
laneshift.ResourceCollection(rows) // {"data": [...]}
```
:::

The output is key-for-key what Laravel 12 sends. One difference from older write-ups: each entry of `meta.links` has a `page` field next to `url`, `label` and `active` (the `...` separator has no `page`). A cursor minted by Laravel decodes in `Cursor::decode`, and the reverse.

For `previous` cursors, run the query in the opposite order (`WHERE id < ? ORDER BY id DESC LIMIT per+1`) and pass the rows as returned; `cursor_paginate` reverses them like `CursorPaginator` does.

**Demo:** <a href="/demo/resources-rust" target="_self">/demo/resources-rust</a> pages through the products API from Rust and PHP side by side and checks the two bodies are identical.
