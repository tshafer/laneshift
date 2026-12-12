# 8. Model import

<ClientOnly><ModelImport/></ClientOnly>

```bash
php artisan laneshift:models
```

Reads your Eloquent models and database schema and writes typed structs for the lanes:

- `lanes/rust/src/models.rs`: serde + sqlx `FromRow`
- `lanes/go/models/models.go`: struct tags `db:"" json:""`

| Cast / column | Rust | Go |
|---|---|---|
| int | `i64` | `int64` |
| bool | `bool` | `bool` |
| datetime | `chrono::DateTime<Utc>` | `time.Time` |
| json / array | `serde_json::Value` | `json.RawMessage` |
| decimal | `String` | `string` |

Decimals are strings on purpose, to avoid float rounding.

::: code-group
```php [PHP model]
class Post extends Model {
    protected $casts = ['published' => 'boolean', 'meta' => 'array', 'price' => 'decimal:2'];
}
```
```rust [Rust]
#[derive(Debug, Serialize, Deserialize, sqlx::FromRow)]
pub struct Post {
    pub id: i64,
    pub published: bool,
    pub meta: serde_json::Value,
    pub price: String,
    pub created_at: chrono::DateTime<chrono::Utc>,
}
let posts = sqlx::query_as::<_, Post>("select * from posts where published").fetch_all(&pool).await?;
```
```go [Go]
type Post struct {
    ID        int64           `db:"id" json:"id"`
    Published bool            `db:"published" json:"published"`
    Meta      json.RawMessage `db:"meta" json:"meta"`
    Price     string          `db:"price" json:"price"`
    CreatedAt time.Time       `db:"created_at" json:"created_at"`
}
```
:::

Generated files are overwritten on each run. Do not edit them.
